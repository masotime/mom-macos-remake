package ai

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// A field order names the individuals chosen at planning time. A garrison
// may send out a settler and an engineer on different errands in one month.
type FieldAction int

const (
	March FieldAction = iota
	FoundTown
	ClaimNode
	Cleanse
	LayRoad
	Disembark
	DisbandRaid
	LostAtSea
)

type FieldOrder struct {
	From    data.PlanePoint
	Members []units.StackUnit
	Action  FieldAction
	Target  image.Point
	Route   pathfinding.Path
}

type fieldPlan struct {
	ai        *Enemy2AI
	p         *player.Player
	w         CampaignWorld
	roll      func(int) int
	land      continents
	assigned  map[units.StackUnit]bool
	orders    []player.AIDecision
	blocked   map[data.PlanePoint]bool
	claimed   map[data.PlanePoint]bool
	inbound   map[data.PlanePoint]int
	sites     []data.PlanePoint
	colonists []force
	spirits   []force
}

// CampaignWorld adds the properties the strategic map needs. Isolated
// scenario tools can still exercise individual goals with AIServices.
type CampaignWorld interface {
	player.AIServices
	HasEnchantment(data.Enchantment) bool
	IsCityRoadConnected(*city.City, *city.City) bool
	WorldMagic() data.MagicSetting
}

func newFieldPlan(ai *Enemy2AI, p *player.Player, w CampaignWorld, roll func(int) int) *fieldPlan {
	f := &fieldPlan{ai: ai, p: p, w: w, roll: roll, land: surveyLand(p, w, w.WorldMagic()), assigned: make(map[units.StackUnit]bool), blocked: make(map[data.PlanePoint]bool), claimed: make(map[data.PlanePoint]bool)}
	f.inbound = make(map[data.PlanePoint]int)
	for _, other := range w.GetEnemies(p) {
		for s, z := range p.ObservedPositions(other) {
			f.blocked[square(at(s), z)] = true
		}
	}
	for u := range p.Units() {
		if (u.GetBusy() != units.BusyStatusNone && u.GetBusy() != units.BusyStatusPatrol) || u.GetMovesLeft(true).IsZero() || len(u.GetBuildRoadPath()) > 0 {
			f.assigned[u] = true
		}
	}
	return f
}

func at(s *player.UnitStack) image.Point { return image.Pt(s.X(), s.Y()) }
func square(pt image.Point, z data.Plane) data.PlanePoint {
	return data.PlanePoint{X: pt.X, Y: pt.Y, Plane: z}
}
func (f *fieldPlan) free(s *player.UnitStack) []units.StackUnit {
	var party []units.StackUnit
	for _, u := range s.Units() {
		if !f.assigned[u] {
			party = append(party, u)
		}
	}
	return party
}
func (f *fieldPlan) order(s *player.UnitStack, party []units.StackUnit, task FieldAction, target image.Point, path pathfinding.Path, name string) bool {
	if len(party) == 0 {
		return false
	}
	for _, u := range party {
		if f.assigned[u] {
			return false
		}
	}
	for _, u := range party {
		f.assigned[u] = true
	}
	f.orders = append(f.orders, &FieldOrder{From: square(at(s), s.Plane()), Members: slices.Clone(party), Action: task, Target: target, Route: path})
	f.ai.setActivity(s, fmt.Sprintf("%s at (%d,%d)", name, target.X, target.Y))
	return true
}

// Between landmass reviews, a Go To counts towards the army but its
// members cannot be drafted for other tasks. Keep the destination and
// search again with today's terrain, movement abilities and obstacles.
func (f *fieldPlan) continueMarches() {
	for _, s := range f.p.Stacks {
		if s.IsEmpty() || len(s.CurrentPath) == 0 {
			continue
		}
		party := f.free(s)
		if len(party) != s.Size() {
			continue
		}
		dest := s.CurrentPath[len(s.CurrentPath)-1]
		if f.send(s, party, dest, "Continue march") {
			loc := square(dest, s.Plane())
			f.claimed[loc] = true
			if f.land[loc] != nil && f.land[loc] == f.land.army(party[0]) {
				f.inbound[loc] += len(party)
			}
			if slices.ContainsFunc(party, func(u units.StackUnit) bool { return u.HasAbility(data.AbilityCreateOutpost) }) &&
				f.w.IsSettlableLocation(loc.X, loc.Y, loc.Plane) {
				f.sites = append(f.sites, loc)
			}
		}
	}
}

func (f *fieldPlan) route(s *player.UnitStack, party []units.StackUnit, dest image.Point) pathfinding.Path {
	path, ok := f.w.FindPath(s.X(), s.Y(), dest.X, dest.Y, f.p, player.MakeUnitStackFromUnits(party), f.p.GetFog(s.Plane()))
	if !ok {
		return nil
	}
	return path
}
func (f *fieldPlan) send(s *player.UnitStack, party []units.StackUnit, dest image.Point, name string) bool {
	path := f.route(s, party, dest)
	return len(path) > 0 && f.order(s, party, March, dest, path, name)
}
func nearestFirst(m *maplib.Map, here image.Point, a, b image.Point) int {
	return cmp.Or(cmp.Compare(m.WrapDistance(here, a), m.WrapDistance(here, b)), cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
}
func (f *fieldPlan) eligible(pt image.Point, z data.Plane) bool {
	return f.p.IsExplored(pt.X, pt.Y, z) && !f.blocked[square(pt, z)] && f.w.GetMap(z).GetEncounter(pt.X, pt.Y) == nil
}
