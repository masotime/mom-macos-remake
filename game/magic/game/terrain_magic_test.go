package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestEarthLoreSeamAndPoles(t *testing.T) {
	for _, cy := range []int{0, 10, 19} {
		g, w := navigationWorld()
		p := g.Model.Players[0]
		p.ArcanusFog = w.Fog
		w.Fog[1][cy] = data.FogTypeVisible
		g.applyTerrainMagic(p, spellbook.Spell{Name: "Earth Lore"}, data.PlanePoint{Y: cy})
		for x, col := range w.Fog {
			for y, tile := range col {
				want := data.FogTypeUnexplored
				if (x < 7 || x >= 23) && y >= max(0, min(8, cy-6)) && y < max(12, min(20, cy+6)) {
					want = data.FogTypeExplored
				}
				if x == 1 && y == cy {
					want = data.FogTypeVisible
				}
				if tile != want {
					t.Fatalf("center %d, (%d,%d) got %d want %d", cy, x, y, tile, want)
				}
			}
		}
	}
}

func TestRemoteTerrainOrder(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	c := p.GetCities()[0]
	c.Plane = data.PlaneMyrror
	world := m.MyrrorMap
	g := &Game{Model: m, Events: make(chan GameEvent, 5)}
	s := spellbook.Spell{Name: "Transmute"}
	world.SetBonus(12, 2, data.BonusIronOre)
	g.doCastSpell(p, s)
	if world.GetBonusTile(12, 2) != data.BonusIronOre {
		t.Fatal("revealed unknown deposit")
	}
	p.ExploreFogSquare(0, 4, 2, c.Plane)
	g.doCastSpell(p, s)
	if world.GetBonusTile(12, 2) != data.BonusGoldOre || m.Plane != data.PlaneArcanus {
		t.Fatal("wrong plane or seam")
	}
	if _, ok := ai.TileTarget(p, m, s, nil); ok {
		t.Fatal("would undo own improvement")
	}
	for len(g.Events) > 0 {
		if _, ok := (<-g.Events).(*GameEventRefreshUI); !ok {
			t.Fatal("human input requested")
		}
	}
}

func TestWarpAndRepairNode(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	h := m.Players[0]
	g := &Game{Model: m}
	p.DeclareWar(h)
	node := func(x, n int) *maplib.ExtraMagicNode {
		v := &maplib.ExtraMagicNode{MeldingWizard: h, Zone: make([]image.Point, n)}
		m.MyrrorMap.ExtraMap[image.Pt(x, 5)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: v}
		return v
	}
	small, big, remote := node(1, 1), node(2, 5), node(10, 9)
	p.ExploreFogSquare(1, 5, 1, data.PlaneMyrror)
	g.doCastSpell(p, spellbook.Spell{Name: "Warp Node"})
	if !big.Warped || big.WarpedOwner != p || small.Warped || remote.Warped {
		t.Fatal("expected strongest known hostile node")
	}
	pos, ok := ai.TileTarget(h, m, spellbook.Spell{Name: "Disenchant True"}, nil)
	if !ok || pos.X != 2 || pos.Y != 5 || pos.Plane != data.PlaneMyrror {
		t.Fatal("failed to repair node", pos)
	}
}

func TestAttackTerrainAndCooling(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	h := m.Players[0]
	p.AwarePlayer(h)
	h.AwarePlayer(p)
	world := m.ArcanusMap
	ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range ts {
		ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	world.Data = terrain.MakeTerrainData(nil, ts)
	g := &Game{Model: m}
	point := data.PlanePoint{X: 13, Y: 4}
	r, _ := p.GetDiplomaticRelation(h)
	before := r.VisibleRelation
	g.applyTerrainMagic(h, spellbook.Spell{Name: "Corruption"}, point)
	if !world.HasCorruption(13, 4) || r.VisibleRelation >= before {
		t.Fatal("missing damage or reaction across seam", before, r)
	}
	for range 100 {
		world.SetBonus(12, 3, data.BonusGem)
		world.SetVolcano(12, 3, h)
		if world.GetBonusTile(12, 3) != data.BonusNone {
			t.Fatal("deposit survived eruption")
		}
		world.RemoveVolcano(12, 3)
		if world.GetTile(12, 3).Tile.TerrainType() != terrain.Mountain || world.GetBonusTile(12, 3) != data.BonusNone {
			t.Fatal("cooled volcano")
		}
	}
}

func TestLoreFrameAndFog(t *testing.T) {
	for _, tc := range []image.Point{{0, 0}, {29, 19}, {10, 8}} {
		g, w := navigationWorld()
		p := g.Model.Players[0]
		p.ArcanusFog = w.Fog
		cam := g.Camera
		cam.X, cam.Y = tc.X, tc.Y
		w.Fog[tc.X][tc.Y] = data.FogTypeVisible
		w.Fog[(tc.X+1)%30][tc.Y] = data.FogTypeExplored
		if got := loreUnknown(cam, w); got != 166 {
			t.Fatal(tc, got)
		}
		for level := hdMinZoom; level <= 12; level++ {
			v := &g.hd
			v.setZoom(level)
			box := v.loreFrame(v.project(cam, w.Map.Height()), w.Map.Height())
			inner := box.Intersect(v.mapRect())
			if !v.confirmLore(cam, w, inner.Min) || !v.confirmLore(cam, w, inner.Max.Sub(image.Pt(1, 1))) || v.confirmLore(cam, w, box.Min.Sub(image.Pt(1, 0))) || v.confirmLore(cam, w, box.Max) {
				t.Fatal(tc, level, box)
			}
		}
		g.applyTerrainMagic(p, spellbook.Spell{Name: "Earth Lore"}, data.PlanePoint{X: tc.X, Y: tc.Y})
		if loreUnknown(cam, w) != 0 || g.hd.confirmLore(cam, w, image.Pt(1050, 765)) {
			t.Fatal("duplicate reveal", tc)
		}
	}
}
