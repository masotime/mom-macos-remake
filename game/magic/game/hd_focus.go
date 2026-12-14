package game

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Space, the sidebar button and a double-click all move just the camera.
// The camera event handles plane changes and horizontal world wrap.
func (game *Game) centerOnUnit(stack *player.UnitStack) {
	if stack == nil || stack.IsEmpty() {
		return
	}
	select {
	case game.Events <- &GameEventMoveCamera{
		Plane: stack.Plane(), X: stack.X(), Y: stack.Y(),
		CenterTile: scale.Wide, Instant: scale.Wide && game.Model.Plane != stack.Plane(),
	}:
	default:
	}
}

// The HUD rebuilds its UI elements when the active group changes. Match
// consecutive clicks by unit identity across that rebuild.
type portraitClick struct {
	tick   uint64
	stack  *player.UnitStack
	unit   units.StackUnit
	active []units.StackUnit
	busy   units.BusyStatus
}

func (game *Game) clickPortrait(stack *player.UnitStack, unit units.StackUnit) {
	last := game.hd.portrait
	if last != nil && last.stack == stack && last.unit == unit && game.Counter-last.tick < uilib.DoubleClickThreshold {
		// A first click can isolate one member of a full group or wake a
		// patrolling unit. A second toggle wouldn't undo either operation.
		game.hd.portrait = nil
		for _, u := range stack.Units() {
			stack.SetActive(u, slices.Contains(last.active, u))
		}
		unit.SetBusy(last.busy)
		game.RefreshUI()
		game.centerOnUnit(stack)
		return
	}

	// Give immediate single-click feedback. Changing membership must never
	// dispatch a move event, which would also execute a queued route.
	game.hd.portrait = &portraitClick{
		tick: game.Counter, stack: stack, unit: unit,
		active: stack.ActiveUnits(), busy: unit.GetBusy(),
	}
	// A separate company can be here with its own pending march. Select
	// that company first so commands never go to the wrong formation.
	if p := game.Model.GetHumanPlayer(); p.SelectedStack != stack && p.OwnsStack(stack) {
		p.SelectedStack = stack
		game.RefreshUI()
		return
	}
	if unit.GetBusy() != units.BusyStatusStasis {
		stack.ToggleActive(unit)
		game.RefreshUI()
	}
}

// Called after HUD dispatch. A click anywhere else leaves the old timestamp.
func (game *Game) expirePortraitClick() {
	last := game.hd.portrait
	if game.Counter-last.tick >= uilib.DoubleClickThreshold ||
		(inputmanager.LeftClick() && last.tick != game.Counter) ||
		inputmanager.RightClick() || len(inpututil.AppendJustPressedKeys(nil)) > 0 {
		game.hd.portrait = nil
	}
}
