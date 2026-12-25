package game

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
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
	tick            uint64
	stack           *player.UnitStack
	unit            units.StackUnit
	active          []units.StackUnit
	busy            units.BusyStatus
	work            int
	road            pathfinding.Path
	waiting, edited bool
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
		unit.SetWorkTurns(last.work)
		unit.SetBuildRoadPath(last.road)
		unit.SetWaiting(last.waiting)
		stack.SelectionEdited = last.edited
		game.RefreshUI()
		game.centerOnUnit(stack)
		return
	}

	// Give immediate single-click feedback. Changing membership must never
	// dispatch a move event, which would also execute a queued route.
	game.hd.portrait = &portraitClick{
		tick: game.Counter, stack: stack, unit: unit,
		active: stack.ActiveUnits(), busy: unit.GetBusy(),
		work: unit.WorkTurns(), road: unit.GetBuildRoadPath(),
		waiting: unit.Waiting(), edited: stack.SelectionEdited,
	}
	// A separate company can be here with its own pending march. Select
	// that company first so commands never go to the wrong formation.
	if p := game.Model.GetHumanPlayer(); p.SelectedStack != stack && p.OwnsStack(stack) {
		p.SetSelectedStack(stack)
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

// On a loaded ship, isolate the mobile passengers without requiring the
// player to toggle portraits in a particular order. Keep land controls
// unchanged and never dispatch a move or alter the saved route here.
type fleetSelection struct {
	center, toggle image.Rectangle
	title, hint    string
	members        []units.StackUnit
}

func (v *hdView) focusControls(stack *player.UnitStack, inPort bool) fleetSelection {
	r := fleetSelection{center: v.centerUnit()}
	if inPort || stack == nil || !stack.HasSailingUnits(false) {
		return r
	}
	var ships, passengers []units.StackUnit
	hasPassenger, selectedShip := false, false
	for _, u := range stack.Units() {
		ship := u.IsSailing()
		if ship && stack.IsActive(u) {
			selectedShip = true
		}
		if u.IsLandWalker() {
			hasPassenger = true
		}
		idle := u.GetBusy() == units.BusyStatusNone || u.GetBusy() == units.BusyStatusPatrol
		if !idle || !u.GetMovesLeft(true).GreaterThan(fraction.Zero()) {
			continue
		}
		if ship {
			ships = append(ships, u)
		} else if u.IsLandWalker() {
			passengers = append(passengers, u)
		}
	}
	if !hasPassenger {
		return r
	}
	r.toggle = r.center
	r.center.Max.X = v.center() - 6
	r.toggle.Min.X = v.center() + 6
	if selectedShip || len(stack.ActiveUnits()) == 0 && len(passengers) > 0 {
		r.members, r.title, r.hint = passengers, "Passengers", "Select passengers with moves"
	} else {
		r.members, r.title, r.hint = ships, "Ships", "Select ships with moves"
	}
	if len(r.members) == 0 {
		r.hint = r.title + " unavailable this turn"
	}
	return r
}

func (r fleetSelection) apply(s *player.UnitStack) bool {
	if len(r.members) == 0 {
		return false
	}
	s.SelectionEdited = true
	for _, u := range s.Units() {
		active := slices.Contains(r.members, u)
		if active && u.GetBusy() == units.BusyStatusPatrol {
			u.SetBusy(units.BusyStatusNone)
		}
		s.SetActive(u, active)
	}
	return true
}
