package game

import (
	"errors"
	"slices"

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

// A landing failure occurs after the spell reaches the other plane.
// Planar Seal stops the spell before that point.
type landingFailure string

func (e landingFailure) Error() string { return string(e) }

func (game *Game) checkPlaneShift(party *player.UnitStack, owner *player.Player) error {
	if game.IsGlobalEnchantmentActive(data.EnchantmentPlanarSeal) {
		return errors.New("Planar Seal prevents travel between planes.")
	}
	x, y, dst := party.X(), party.Y(), party.Plane().Opposite()
	world := game.GetMap(dst)
	blocked := errors.New("The selected units cannot cross planes at this location.")
	if party.IsEmpty() || world == nil {
		return blocked
	}
	tile := world.GetTile(x, y)
	if !tile.Valid() {
		return blocked
	}
	if game.Model.ComputeCityStackInfo().ContainsEnemy(x, y, dst, owner) || world.GetEncounter(x, y) != nil {
		return landingFailure("The destination is occupied.")
	}
	travel := party.Travel()
	if other := player.CombinedArmy(owner.RegisteredAt(x, y, dst)); other != nil && !travel.CanMerge(other.Travel()) {
		return landingFailure("There is no room for the whole army on the other plane.")
	}
	if tile.Tile.IsWater() && len(party.Stranded()) > 0 {
		return landingFailure("The destination is water. Some units would drown.")
	}
	if tile.Tile.IsLand() && travel.Sailing && !travel.Flying {
		return landingFailure("The destination is land. Ships cannot land there.")
	}
	if c := owner.FindCity(x, y, dst); c != nil {
		for _, u := range party.Units() {
			if !c.CanEnter(u) {
				return landingFailure("The city's wards prevent entry.")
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
	game.Model.scoutTowns(owner, stack)
	game.discoverWizards(nil)
}

// The spell selects a square. One square may have several groups with
// different orders. Check all of them before changing anyone's orders.
func (game *Game) PlaneShift(stack *player.UnitStack, owner *player.Player) error {
	if stack == nil || stack.IsEmpty() {
		return errors.New("There are no units to shift.")
	}
	groups := owner.RegisteredAt(stack.X(), stack.Y(), stack.Plane())
	if !slices.Contains(groups, stack) {
		return errors.New("The selected army is no longer here.")
	}
	if err := game.checkPlaneShift(player.CombinedArmy(groups), owner); err != nil {
		if _, reached := err.(landingFailure); reached && owner.IsHuman() {
			// 1.31 briefly shows the far side even on a failed cast.
			// Set_Square_Explored_Flags only marks the center on row zero.
			radius := 1
			if stack.Y() == 0 {
				radius = 0
			}
			owner.ExploreFogSquare(stack.X(), stack.Y(), radius, stack.Plane().Opposite())
		}
		return err
	}
	for _, other := range groups {
		if other != stack {
			owner.MergeStacks(stack, other)
		}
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
		// A free plane toggle must not probe an unexplored destination.
		if _, reached := err.(landingFailure); reached && !owner.IsVisible(x, y, party.Plane().Opposite()) {
			err = errors.New("The selected units cannot cross planes at this location.")
		}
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
