package game

import (
	"errors"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func leftBehind(stack, party *player.UnitStack) *player.UnitStack {
	left := player.MakeUnitStack()
	for _, u := range stack.Units() {
		if !party.ContainsUnit(u) {
			left.AddUnit(u)
		}
	}
	return left
}

func (game *Game) checkPlaneShift(party *player.UnitStack, owner *player.Player) error {
	if game.IsGlobalEnchantmentActive(data.EnchantmentPlanarSeal) {
		return errors.New("Planar Seal prevents travel between planes.")
	}
	x, y, dst := party.X(), party.Y(), party.Plane().Opposite()
	world := game.GetMap(dst)
	info := game.Model.ComputeCityStackInfo()
	blocked := errors.New("The selected units cannot cross planes at this location.")
	if party.IsEmpty() || world == nil || info.ContainsEnemy(x, y, dst, owner) || world.GetEncounter(x, y) != nil {
		return blocked
	}
	tile := world.GetTile(x, y)
	travel := party.Travel()
	if !tile.Valid() || tile.Tile.IsWater() && len(party.Stranded()) > 0 || tile.Tile.IsLand() && travel.Sailing && !travel.Flying {
		return blocked
	}
	if other := player.CombinedArmy(owner.RegisteredAt(x, y, dst)); other != nil && !travel.CanMerge(other.Travel()) {
		return errors.New("There is no room for the whole army on the other plane.")
	}
	if c := owner.FindCity(x, y, dst); c != nil {
		for _, u := range party.Units() {
			if !c.CanEnter(u) {
				return blocked
			}
		}
	}
	return nil
}

func (game *Game) crossPlanes(stack *player.UnitStack, owner *player.Player) {
	x, y, src := stack.X(), stack.Y(), stack.Plane()
	other := owner.StationaryStack(x, y, src.Opposite(), nil)
	stack.CurrentPath = nil
	stack.SetBuildRoadPath(nil)
	stack.SetPlane(src.Opposite())
	if other != nil {
		owner.MergeStacks(stack, other)
	}
	owner.RefreshGarrison(x, y, src)
	owner.RefreshGarrison(x, y, src.Opposite())
	owner.UpdateFogVisibility()
	game.discoverWizards(nil)
}

// The Plane Shift spell targets the entire stack, regardless of selection.
func (game *Game) PlaneShift(stack *player.UnitStack, owner *player.Player) error {
	if err := game.checkPlaneShift(stack, owner); err != nil {
		return err
	}
	game.crossPlanes(stack, owner)
	return nil
}

func (game *Game) travelBetweenPlanes() {
	owner := game.Model.GetHumanPlayer()
	stack := owner.SelectedStack
	if stack == nil || stack.Plane() == game.Model.Plane {
		return
	}
	party := player.MakeUnitStackFromUnits(stack.ActiveUnits())
	if party.IsEmpty() {
		return
	}

	x, y := party.X(), party.Y()
	portal := game.Model.CurrentMap().HasOpenTower(x, y)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if c := owner.FindCity(x, y, plane); c != nil && c.HasEnchantment(data.CityEnchantmentAstralGate) {
			portal = true
		}
	}
	for _, u := range party.Units() {
		if u.GetMovesLeft(true).IsZero() || (!portal && !u.HasAbility(data.AbilityPlaneShift)) {
			return
		}
	}
	if game.OnWaterTile(stack) && len(leftBehind(stack, party).Stranded()) != 0 {
		return
	}
	if err := game.checkPlaneShift(party, owner); err != nil {
		select {
		case game.Events <- &GameEventNotice{Message: err.Error()}:
		default:
		}
		return
	}
	// Only split once the entire selection can travel. A view switch alone
	// must not reorder troops or cancel the original overland route.
	moved := owner.SplitActiveStack(stack)
	game.crossPlanes(moved, owner)
	owner.SelectedStack = moved
}
