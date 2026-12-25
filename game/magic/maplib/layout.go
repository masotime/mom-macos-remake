package maplib

import (
	"fmt"
	"image"
	"maps"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// WorldLayout is an independent, reusable pair of planes. Keep the resolved
// tile variants and actual node footprints. Guard rolls, loot, ownership,
// fog, towns, roads and player state belong to each new campaign.
type WorldLayout struct {
	Version, LandSize int
	Arcanus, Myrror   PlaneLayout
}

const layoutVersion = 1

type PlaneLayout struct {
	Tiles    []int // row-major, without the plane offset
	Deposits []LayoutDeposit
	Sites    []LayoutSite
	Starts   []image.Point
}

type LayoutDeposit struct {
	At    image.Point
	Bonus data.BonusType
}

type LayoutSite struct {
	At   image.Point
	Kind EncounterType
	Weak bool          `json:",omitempty"`
	Zone []image.Point `json:",omitempty"`
}

func (w *WorldLayout) Plane(p data.Plane) *PlaneLayout {
	if p == data.PlaneMyrror {
		return &w.Myrror
	}
	return &w.Arcanus
}

func nodeTerrain(k EncounterType) (terrain.TerrainType, MagicNode) {
	switch k {
	case EncounterTypeNatureNode:
		return terrain.NatureNode, MagicNodeNature
	case EncounterTypeSorceryNode:
		return terrain.SorceryNode, MagicNodeSorcery
	case EncounterTypeChaosNode:
		return terrain.ChaosNode, MagicNodeChaos
	}
	return terrain.Unknown, MagicNodeNone
}

var worldBounds = image.Rect(0, 0, classicWidth, classicHeight)

// Use the same margins as MakeCityValidArea. A marker may override the
// usual food and distance preferences, never the bounds or occupancy rules.
func startInside(p image.Point) bool {
	return p.In(image.Rect(3, 3, classicWidth-2, classicHeight-2))
}

func (l *PlaneLayout) tile(p image.Point) terrain.Tile {
	return terrain.GetTile(l.Tiles[p.Y*classicWidth+p.X])
}

func (l *PlaneLayout) validate(plane data.Plane) (map[image.Point]bool, error) {
	if len(l.Tiles) != classicWidth*classicHeight {
		return nil, fmt.Errorf("expected a 60 × 40 plane")
	}
	missing := make(map[image.Point]bool)
	for i, index := range l.Tiles {
		if index < 0 || index >= terrain.MyrrorStart || index == terrain.IndexBugGrass ||
			terrain.GetTile(index).Index(data.PlaneArcanus) != index || terrain.GetTile(index).TerrainType() == terrain.Unknown {
			return nil, fmt.Errorf("invalid terrain at %v", image.Pt(i%classicWidth, i/classicWidth))
		}
		if terrain.GetTile(index).IsMagic() {
			missing[image.Pt(i%classicWidth, i/classicWidth)] = true
		}
	}
	used := make(map[image.Point]bool)
	available := func(p image.Point) bool {
		return p.In(worldBounds) && !used[p] && l.tile(p).IsLand()
	}
	for _, d := range l.Deposits {
		if !available(d.At) || d.Bonus <= data.BonusNone || d.Bonus > data.BonusCrysxCrystal {
			return nil, fmt.Errorf("invalid resource at %v", d.At)
		}
		used[d.At] = true
	}
	for _, p := range l.Starts {
		if !startInside(p) || !available(p) {
			return nil, fmt.Errorf("invalid start at %v", p)
		}
		used[p] = true
	}
	towers := make(map[image.Point]bool)
	influence := make(map[image.Point]bool)
	for _, site := range l.Sites {
		p := site.At
		if !available(p) || site.Kind < EncounterTypeLair || site.Kind > EncounterTypeSorceryNode {
			return nil, fmt.Errorf("invalid site at %v", p)
		}
		used[p] = true
		if site.Kind == EncounterTypePlaneTower {
			towers[p] = true
		}
		ground, node := nodeTerrain(site.Kind)
		if node == MagicNodeNone {
			if len(site.Zone) > 0 {
				return nil, fmt.Errorf("unexpected node aura at %v", p)
			}
			continue
		}
		minSize, maxSize := 5, 10
		if plane == data.PlaneMyrror {
			minSize, maxSize = 10, 20
		}
		if ground != l.tile(p).TerrainType() || len(site.Zone) < minSize || len(site.Zone) > maxSize || !slices.Contains(site.Zone, image.Point{}) {
			return nil, fmt.Errorf("invalid node at %v", p)
		}
		for _, d := range site.Zone {
			q := p.Add(d)
			if !d.In(image.Rect(-2, -2, 3, 3)) || !q.In(worldBounds) || influence[q] {
				return nil, fmt.Errorf("invalid or overlapping node aura at %v", p)
			}
			influence[q] = true
		}
		delete(missing, p)
	}
	if len(missing) != 0 {
		return nil, fmt.Errorf("node terrain without a matching node")
	}
	return towers, nil
}

func (w *WorldLayout) Validate() error {
	if w == nil || w.Version != layoutVersion || w.LandSize < 0 || w.LandSize > 2 {
		return fmt.Errorf("unsupported map format or land size")
	}
	a, err := w.Arcanus.validate(data.PlaneArcanus)
	if err != nil {
		return fmt.Errorf("Arcanus: %w", err)
	}
	b, err := w.Myrror.validate(data.PlaneMyrror)
	if err != nil {
		return fmt.Errorf("Myrror: %w", err)
	}
	if !maps.Equal(a, b) {
		return fmt.Errorf("each tower needs an entrance on both planes")
	}
	return nil
}

// MapDraft holds live maps for the studio's renderer. Each snapshot owns
// all of its slices so paint, undo and campaign creation cannot alias them.
type MapDraft struct {
	LandSize int
	Maps     [2]*Map
	Starts   [2][]image.Point
}

func GenerateDraft(td *terrain.TerrainData, size int) *MapDraft {
	a, b := GenerateWorlds(td, size, data.MagicSettingNormal, data.DifficultyAverage, nil)
	a.FinishWorld(nil)
	b.FinishWorld(nil)
	return &MapDraft{LandSize: size, Maps: [2]*Map{a, b}}
}

// BlankDraft gives artists a clean field to compare adjacent features.
func BlankDraft(td *terrain.TerrainData, water bool) *MapDraft {
	d := &MapDraft{LandSize: 1}
	for i := range d.Maps {
		m := blankPlane(td, data.Plane(i), nil)
		d.Maps[i] = m
		if !water {
			for _, col := range m.Map.Terrain {
				for y := range col {
					col[y] = terrain.TileGrasslands1.Index(m.Plane)
				}
			}
		}
	}
	return d
}

func (d *MapDraft) Snapshot() *WorldLayout {
	w := &WorldLayout{Version: layoutVersion, LandSize: d.LandSize}
	for i, m := range d.Maps {
		l := w.Plane(m.Plane)
		l.Starts = slices.Clone(d.Starts[i])
		l.Tiles = make([]int, 0, classicWidth*classicHeight)
		for y := range classicHeight {
			for x := range classicWidth {
				p := image.Pt(x, y)
				l.Tiles = append(l.Tiles, m.Map.Terrain[x][y]%terrain.MyrrorStart)
				if b := m.GetBonusTile(x, y); b != data.BonusNone {
					l.Deposits = append(l.Deposits, LayoutDeposit{p, b})
				}
				if e := m.GetEncounter(x, y); e != nil {
					site := LayoutSite{At: p, Kind: e.Type, Weak: e.weak}
					if n := m.GetMagicNode(x, y); n != nil {
						site.Zone = slices.Clone(n.Zone)
					}
					l.Sites = append(l.Sites, site)
				}
			}
		}
	}
	return w
}

// RestoreDraft and BuildWorlds consume validated layouts. Browsing and
// undoing edits must never roll new encounters or shuffle node footprints.
func (w *WorldLayout) RestoreDraft(td *terrain.TerrainData) *MapDraft {
	d := &MapDraft{LandSize: w.LandSize}
	for i := range d.Maps {
		plane := data.Plane(i)
		l := w.Plane(plane)
		m := blankPlane(td, plane, nil)
		d.Maps[i], d.Starts[i] = m, slices.Clone(l.Starts)
		for j, index := range l.Tiles {
			m.Map.Terrain[j%classicWidth][j/classicWidth] = terrain.GetTile(index).Index(plane)
		}
		for _, b := range l.Deposits {
			m.SetBonus(b.At.X, b.At.Y, b.Bonus)
		}
		for _, site := range l.Sites {
			extras := m.ExtraMap[site.At]
			extras[ExtraKindEncounter] = &ExtraEncounter{Type: site.Kind, weak: site.Weak}
			if _, node := nodeTerrain(site.Kind); node != MagicNodeNone {
				extras[ExtraKindMagicNode] = &ExtraMagicNode{Kind: node, Zone: slices.Clone(site.Zone)}
			}
		}
	}
	return d
}

func (w *WorldLayout) BuildWorlds(td *terrain.TerrainData, magic data.MagicSetting, difficulty data.DifficultySetting, cities CityProvider) (*Map, *Map) {
	d := w.RestoreDraft(td)
	for _, m := range d.Maps {
		m.CityProvider = cities
		for _, site := range w.Plane(m.Plane).Sites {
			extras := m.ExtraMap[site.At]
			if n := m.GetMagicNode(site.At.X, site.At.Y); n != nil {
				node, guards := guardedNode(n.Kind, n.Zone, magic, difficulty, m.Plane)
				extras[ExtraKindMagicNode], extras[ExtraKindEncounter] = node, guards
			} else {
				extras[ExtraKindEncounter] = makeEncounter(site.Kind, difficulty, site.Weak, m.Plane)
			}
		}
	}
	MatchTowers(d.Maps[0], d.Maps[1])
	IndexEncounters(d.Maps[0], d.Maps[1])
	return d.Maps[0], d.Maps[1]
}
