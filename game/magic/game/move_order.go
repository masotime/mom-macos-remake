package game

import (
	"fmt"
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Preview a split or embarkation using a private selection. Units remain in
// their original stacks with their current orders until the player agrees.
func movingParty(stack *player.UnitStack) (*player.UnitStack, bool) {
	active := stack.ActiveUnits()
	if len(active) > 0 && !stack.HasSailingUnits(true) {
		return player.MakeUnitStackFromUnits(active), true
	}
	party := player.MakeUnitStackFromUnits(stack.Units())
	if len(active) > 0 {
		for _, unit := range stack.Units() {
			party.SetActive(unit, stack.IsActive(unit))
		}
	}
	party.DisableNonTransport()
	return party, len(active) > 0
}

func (game *Game) orderMove(yield coroutine.YieldFunc, owner *player.Player, target image.Point, ask bool) {
	stack := owner.SelectedStack
	plane := stack.Plane()
	if target.Y < 0 || target.Y >= game.GetMap(plane).Height() {
		return
	}
	party, now := movingParty(stack)
	from := owner.FindCity(stack.X(), stack.Y(), plane)
	to := owner.FindCity(target.X, target.Y, plane)
	gate := now && from != nil && to != nil && from != to && from.HasEnchantment(data.CityEnchantmentEarthGate) && to.HasEnchantment(data.CityEnchantmentEarthGate) && party.GetRemainingMoves().GreaterThan(fraction.Zero())

	var path pathfinding.Path
	if gate {
		if other := owner.FindStack(target.X, target.Y, plane); other != nil && other != stack && other.Size()+party.Size() > data.MaxUnitsInStack {
			game.Events <- &GameEventNotice{Message: "There is no room for the whole army at the destination."}
			return
		}
		for _, unit := range party.ActiveUnits() {
			if !to.CanEnter(unit) {
				game.Events <- &GameEventNotice{Message: fmt.Sprintf("%v can not enter the city of %v", unit.GetRawUnit().Name, to.Name)}
				return
			}
		}
	} else {
		var ok bool
		path, ok = game.Model.FindPath(stack.X(), stack.Y(), target.X, target.Y, owner, party, owner.GetFog(plane))
		if !ok {
			game.blinkRed(yield)
			return
		}
		if ask && len(path) > 0 {
			order := game.Model.travelPlan(owner, party, path, now)
			// A road or fast unit can cross many squares in one turn. Only
			// a single step that can happen immediately skips confirmation.
			if (len(path) > 1 || order.today == 0) && !game.confirmRoute(yield, order) {
				return
			}
		}
	}

	if now {
		if game.wouldStrandPassengers(stack, party) {
			game.Events <- &GameEventNotice{Message: "Some units would be left at sea without a transport."}
			return
		}
		if stack.HasSailingUnits(true) {
			stack.DisableNonTransport()
		} else if inactive := stack.InactiveUnits(); len(inactive) > 0 {
			stack.RemoveUnits(inactive)
			left := owner.AddStack(player.MakeUnitStackFromUnits(inactive))
			left.CurrentPath = stack.CurrentPath
			game.RefreshUI()
		}
	}
	stack.SetBuildRoadPath(nil)
	if gate {
		x, y := stack.X(), stack.Y()
		stack.CurrentPath = nil
		stack.UseMovement(fraction.FromInt(1))
		other := owner.FindStack(target.X, target.Y, plane)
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
		case game.Events <- &GameEventMoveUnit{Player: owner}:
		default:
		}
	}
}

type travelOrder struct {
	path         pathfinding.Path
	today, turns int
	uncertain    bool
}

// Movement checks for points before each step, so even half a point
// suffices to enter a mountain as the last step of the turn.
func (model *GameModel) travelPlan(owner *player.Player, party *player.UnitStack, path pathfinding.Path, now bool) travelOrder {
	order := travelOrder{path: path, turns: 1}
	m := model.GetMap(party.Plane())
	fog := owner.GetFog(party.Plane())
	here := image.Pt(party.X(), party.Y())
	remaining := party.GetRemainingMoves()
	if !now || party.AnyOutOfMoves() {
		remaining = fraction.Zero()
	}
	speed := party.TravelSpeed()
	getStack := func(x, y int) (player.PathStack, bool) {
		s := owner.FindStack(m.WrapX(x), y, party.Plane())
		return s, s != nil
	}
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
		if fog.GetFog(next.X, next.Y) == data.FogTypeUnexplored || fog.GetFog(here.X, here.Y) == data.FogTypeUnexplored {
			order.uncertain = true
		} else if c, ok := model.ComputeTerrainCost(party, here.X, here.Y, next.X, next.Y, m, getStack); ok {
			cost = c
		} else {
			order.uncertain = true
		}
		remaining = remaining.Subtract(cost)
		here = next
	}
	return order
}
