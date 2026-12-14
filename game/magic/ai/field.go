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
	EnterTower
)

type FieldOrder struct {
	From    data.PlanePoint
	Members []units.StackUnit
	Action  FieldAction
	Target  image.Point
	Route   pathfinding.Path
}

type fieldPlan struct {
	ai       *Enemy2AI
	p        *player.Player
	w        CampaignWorld
	roll     func(int) int
	land     continents
	assigned map[units.StackUnit]bool
	orders   []player.AIDecision
	blocked  map[data.PlanePoint]bool
	claimed  map[data.PlanePoint]bool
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
	for _, other := range w.GetEnemies(p) {
		for _, s := range other.Stacks {
			if !s.IsEmpty() && p.ObserveEnemy(s) != nil {
				f.blocked[square(at(s), s.Plane())] = true
			}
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

// Keep later goals from assigning a second route to a detached worker or
// overriding a defender who has already been given orders.
func (f *fieldPlan) followUp(requests []player.AIDecision) []player.AIDecision {
	for _, request := range requests {
		switch d := request.(type) {
		case *player.AIMoveStackDecision:
			if len(d.Path) == 0 || d.Stack == nil || d.Stack.IsEmpty() {
				continue
			}
			party := d.Units
			if len(party) == 0 {
				party = d.Stack.Units()
			}
			// The requested party was evaluated as a whole. Dropping one
			// member can change transport, movement or combat eligibility.
			if slices.ContainsFunc(party, func(u units.StackUnit) bool { return f.assigned[u] }) {
				continue
			}
			route := d.Path
			if f.ai.Attacking[d.Stack] {
				route = route[:1]
			}
			f.order(d.Stack, party, March, d.Path[len(d.Path)-1], route, "March")
		case *player.AIPlaneShiftDecision:
			if d.Stack != nil && !d.Stack.IsEmpty() {
				f.order(d.Stack, d.Stack.Units(), EnterTower, at(d.Stack), nil, "Cross tower")
			}
		}
	}
	clear(f.ai.Attacking)
	return f.orders
}
