package game

import (
	"fmt"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Preview a split or embarkation using a private selection. Units remain in
// their original stacks with their current orders until the player agrees.
func movingParty(stack *player.UnitStack, inPort bool) (*player.UnitStack, bool) {
	active := stack.ActiveUnits()
	now := len(active) != 0
	if !stack.HasSailingUnits(now) {
		if now {
			return player.MakeUnitStackFromUnits(active), true
		}
		return player.MakeUnitStackFromUnits(stack.Units()), false
	}

	// UNITSTK.Build_Moveable_Stack leaves the garrison in the city.
	// At sea, include passengers even when out of moves, but a second
	// ship must be selected to join the voyage.
	party := player.MakeUnitStack()
	for _, u := range stack.Units() {
		if u.IsTransport() {
			if !now || stack.IsActive(u) {
				party.AddUnit(u)
			}
		} else if !inPort {
			party.AddUnit(u)
			party.SetActive(u, false)
		}
	}
	return party, now
}

// Preview a departure through a tower without moving the actual troops
// or changing their existing orders until the route is accepted.
type departingParty struct {
	*player.UnitStack
	plane data.Plane
}

func (p departingParty) Plane() data.Plane { return p.plane }

func (game *Game) orderMove(yield coroutine.YieldFunc, owner *player.Player, target image.Point, ask bool) {
	stack := owner.SelectedStack
	plane := game.Model.Plane
	if !owner.PresentOn(stack, plane) {
		return
	}
	if target.Y < 0 || target.Y >= game.GetMap(plane).Height() {
		return
	}
	from := owner.FindCity(stack.X(), stack.Y(), plane)
	party, now := movingParty(stack, from != nil)
	to := owner.FindCity(target.X, target.Y, plane)
	gate := now && from != nil && to != nil && from != to && from.HasEnchantment(data.CityEnchantmentEarthGate) && to.HasEnchantment(data.CityEnchantmentEarthGate) && party.GetRemainingMoves().GreaterThan(fraction.Zero())

	var path pathfinding.Path
	if gate {
		if other := owner.ArmyAt(target.X, target.Y, plane); other != nil && other != stack && other.Size()+party.Size() > data.MaxUnitsInStack {
			game.Events <- &GameEventNotice{Message: "There is no room for the whole army at the destination."}
			return
		}
		for _, unit := range party.ActiveUnits() {
			if !to.CanEnter(unit) {
				game.Events <- &GameEventNotice{Message: fmt.Sprintf("%v can not enter the city of %v", units.DisplayName(unit), to.Name)}
				return
			}
		}
	} else {
		var ok bool
		path, ok = game.Model.findPath(stack.X(), stack.Y(), target.X, target.Y, owner, departingParty{party, plane}, owner.GetFog(plane), true)
		if !ok {
			game.blinkRed(yield)
			return
		}
		if len(path) > 0 {
			order := game.Model.travelPlanOn(owner, party, path, now, plane)
			if order.crowded && order.today == len(path) {
				game.blinkRed(yield)
				return
			}
			// Use the same estimate as the route display, including roads,
			// party speed and the movement points left this turn.
			if ask && order.today < len(path) && !game.confirmRoute(yield, order) {
				return
			}
		}
	}

	if stack.Size() != party.Size() {
		left := leftBehind(stack, party)
		if game.OnWaterTile(stack) && len(left.Stranded()) != 0 {
			game.Events <- &GameEventNotice{Message: "Some units would be left at sea without a transport."}
			return
		}
		stack.RemoveUnits(left.Units())
		left.EnableMovers()
		left.DisableNonTransport()
		left.CurrentPath = stack.CurrentPath
		owner.AddStack(left)
		game.RefreshUI()
	}
	if now {
		stack.DisableNonTransport()
	}
	if stack.Plane() != plane {
		stack.SetPlane(plane)
	}
	stack.SetBuildRoadPath(nil)
	if gate {
		x, y := stack.X(), stack.Y()
		stack.CurrentPath = nil
		stack.UseMovement(fraction.FromInt(1))
		other := owner.StationaryStack(target.X, target.Y, plane, nil)
		stack.SetX(target.X)
		stack.SetY(target.Y)
		stack.EnableMovers()
		if other != nil {
			owner.SelectedStack = owner.MergeStacks(other, stack)
		}
		owner.RefreshGarrison(x, y, plane)
		owner.RefreshGarrison(target.X, target.Y, plane)
		owner.UpdateFogVisibility()
		game.discoverWizards(yield)
		game.RefreshUI()
		return
	}
	stack.CurrentPath = path
	if now {
		select {
		case game.Events <- &GameEventMoveUnit{Player: owner, Direct: true}:
		default:
		}
	}
}

type travelOrder struct {
	party        *player.UnitStack
	path         pathfinding.Path
	today, turns int
	uncertain    bool
	crowded      bool
	destination  string
	attack       bool
}

// Label only what can be seen on the map. A remembered city is a valid
// destination even when its current defenders can no longer be observed.
func (model *GameModel) describeDestination(owner *player.Player, pos image.Point, plane data.Plane) (string, bool) {
	x, y := pos.X, pos.Y
	if owner.GetFog(plane).GetFog(x, y) != data.FogTypeUnexplored {
		if town, ruler := model.FindCity(x, y, plane); town != nil {
			return town.Name, ruler != owner
		}
		for _, other := range model.Players {
			if other != owner && owner.ObserveEnemyOn(other.ArmyAt(x, y, plane), plane) != nil {
				return "Enemy army", true
			}
		}
		if site := model.GetMap(plane).GetEncounter(x, y); site != nil {
			return site.Type.Name(), false
		}
	}
	return "Destination", false
}

// Movement checks for points before each step, so even half a point
// suffices to enter a mountain as the last step of the turn.
func (model *GameModel) travelPlan(owner *player.Player, party *player.UnitStack, path pathfinding.Path, now bool) travelOrder {
	return model.travelPlanOn(owner, party, path, now, party.Plane())
}

func (model *GameModel) travelPlanOn(owner *player.Player, party *player.UnitStack, path pathfinding.Path, now bool, plane data.Plane) travelOrder {
	order := travelOrder{party: party, path: path, turns: 1}
	m := model.GetMap(plane)
	fog := owner.GetFog(plane)
	here := image.Pt(party.X(), party.Y())
	remaining := party.GetRemainingMoves()
	if !now || party.AnyOutOfMoves() {
		remaining = fraction.Zero()
	}
	speed := party.TravelSpeed()
	mode := party.Travel()
	for i, next := range path {
		if remaining.LessThanEqual(fraction.Zero()) {
			order.turns++
			remaining = speed
		}
		if order.turns == 1 {
			order.today = i + 1
		}
		// Never reveal the cost of unexplored terrain through an ETA.
		cost := fraction.FromInt(1)
		var other player.TravelMode
		if resident := owner.ArmyAt(m.WrapX(next.X), next.Y, plane); resident != nil {
			other = resident.Travel()
			if i == len(path)-1 {
				order.crowded = !mode.CanMerge(other)
				other.Count = 0
			}
		}
		if fog.GetFog(next.X, next.Y) == data.FogTypeUnexplored || fog.GetFog(here.X, here.Y) == data.FogTypeUnexplored {
			// Estimate ordinary passable terrain without looking behind fog.
			// A newly combined group already has the half-step discount.
			if mode.Pathfinding && !mode.Flying && !mode.Sailing {
				cost = fraction.Make(1, 2)
			}
			order.uncertain = true
		} else if c, ok := stepCost(mode, other, m, m.WrapX(next.X), next.Y); ok {
			cost = c
		} else {
			order.uncertain = true
		}
		remaining = remaining.Subtract(cost)
		here = next
	}
	if len(path) > 0 {
		order.destination, order.attack = model.describeDestination(owner, here, plane)
	}
	return order
}

// Track the party that actually has the order, even if another stack is
// selected or no one can move this month. A spell can change a single
// rider without making the whole party able to cross water.
func (m *GameModel) watchTravel(owner *player.Player, u units.StackUnit) func() {
	stack := owner.FindStackByUnit(u)
	if stack == nil || len(stack.CurrentPath) < 2 {
		return func() {}
	}
	before := stack.Travel()
	return func() {
		if owner.OwnsStack(stack) && !stack.IsEmpty() && len(stack.CurrentPath) > 1 && stack.Travel() != before {
			// If the destination has become unreachable, retain the order
			// until the normal movement check can report the blockage.
			m.replanMarch(owner, stack, 0)
		}
	}
}

// Keep the destination, the already walked prefix and the original
// arrival rules. Planning never spends movement or starts a battle.
func (m *GameModel) replanMarch(owner *player.Player, s *player.UnitStack, i int) bool {
	// Road crews have a fixed construction line, not a Go To order.
	if slices.ContainsFunc(s.Units(), func(u units.StackUnit) bool { return len(u.GetBuildRoadPath()) > 0 }) {
		return true
	}
	end := s.CurrentPath[len(s.CurrentPath)-1]
	path, ok := m.findPath(s.X(), s.Y(), end.X, end.Y, owner, s, owner.GetFog(s.Plane()), true)
	if !ok || len(path) == 0 {
		return false
	}
	if i == 0 {
		s.CurrentPath = path
	} else {
		s.CurrentPath = append(s.CurrentPath[:i:i], path...)
	}
	return true
}

// The classic Go To order stores a destination. A resumed order, including
// one from an older save, may predate movement spells, dispels or a split.
// Once underway recheck just the next step as sight expands.
func (m *GameModel) checkMarch(owner *player.Player, s *player.UnitStack, i int, info player.CityStackInfo) bool {
	if len(s.CurrentPath)-i < 2 {
		return true // an explicit destination is allowed to start a fight
	}
	if i == 0 {
		return m.replanMarch(owner, s, i)
	}
	plane := s.Plane()
	world := m.GetMap(plane)
	fog := owner.GetFog(plane)
	pt := s.CurrentPath[i]
	x, y := world.WrapX(pt.X), pt.Y
	if fog.GetFog(x, y) == data.FogTypeUnexplored {
		return true
	}
	if world.GetEncounter(x, y) != nil || (info.ContainsEnemy(x, y, plane, owner) &&
		m.marchBlockers(owner, plane, fog, s.Size())[image.Pt(x, y)]) {
		return m.replanMarch(owner, s, i)
	}
	return true
}

// Movement has already been charged per troop. Keep a continuing order
// together at the end of a turn, but allow fast troops to leave on arrival.
func (game *Game) finishMarch(p *player.Player, s *player.UnitStack) {
	if !s.IsEmpty() && p.OwnsStack(s) {
		x, y, plane := s.X(), s.Y(), s.Plane()
		if len(s.CurrentPath) == 0 {
			other := p.StationaryStack(x, y, plane, s)
			if game.GetMap(plane).GetTile(x, y).Tile.IsWater() && len(s.Stranded()) > 0 {
				// Boarding is explicit. Keep the passengers with the supporting
				// fleet even if it was in the middle of a voyage.
				for _, fleet := range p.FindAllStacks(x, y, plane) {
					if fleet != s && p.OwnsStack(fleet) && fleet.Travel().Capacity > 0 {
						s = p.MergeStacks(fleet, s)
						if len(s.Stranded()) == 0 {
							break
						}
					}
				}
			} else if other != nil {
				s = p.MergeStacks(other, s)
			}
			s.EnableMovers()
			s.DisableNonTransport()
		}
		p.RefreshGarrison(x, y, plane)
	}
	if s.OutOfMoves() || !p.OwnsStack(s) {
		game.DoNextUnit(p)
	}
	game.RefreshUI()
}

func stopMarch(p *player.Player, s *player.UnitStack) {
	s.CurrentPath = nil
	s.SetBuildRoadPath(nil)
	// A passing company was deliberately kept separate while it had
	// orders. Once stopped, it must share travel skills immediately.
	// Never pull in another march or a guard on the other plane.
	if other := p.StationaryStack(s.X(), s.Y(), s.Plane(), s); other != nil {
		s = p.MergeStacks(other, s)
	}
	s.EnableMovers()
	s.DisableNonTransport()
}

// Done applies to the selection. Go To belongs to the entire marching
// party, while Purify belongs to the individual unit.
func (game *Game) doneSelection(p *player.Player) {
	if s := p.SelectedStack; s != nil && len(s.CurrentPath) == 0 {
		for _, u := range s.ActiveUnits() {
			if u.GetBusy() == units.BusyStatusPurify || u.GetBusy() == units.BusyStatusStasis {
				continue
			}
			u.SetBuildRoadPath(nil)
			u.SetBusy(units.BusyStatusNone)
			u.SetMovesLeft(true, fraction.Zero())
			s.SetActive(u, false)
		}
	}
	game.DoNextUnit(p)
}
