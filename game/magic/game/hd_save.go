package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/camera"
)

// SavedMapView is optional. The model already saves the active plane,
// stack order and which members of each army have been selected.
type SavedMapView struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Zoom int `json:"zoom"`
	// One-based, reserving zero for an explicitly idle turn.
	Stack      int  `json:"stack"`
	CenterTile bool `json:"centerTile,omitempty"`
}

func (game *Game) saveMapView() *SavedMapView {
	if game.Model == nil || len(game.Model.Players) == 0 {
		return nil
	}
	p := game.Model.GetHumanPlayer()
	if p == nil {
		return nil
	}
	return &SavedMapView{
		X: game.Camera.GetX(), Y: game.Camera.GetY(), Zoom: game.hd.zoomLevel(),
		Stack:      slices.Index(p.Stacks, p.SelectedStack) + 1,
		CenterTile: game.Camera.DX == 0.5 && game.Camera.DY == 0.5,
	}
}

func (game *Game) restoreMapView(v *SavedMapView) {
	if game.Model == nil || len(game.Model.Players) == 0 || v == nil || v.Zoom < hdMinZoom || v.Zoom > camera.ZoomMax {
		return
	}
	p := game.Model.GetHumanPlayer()
	world := game.Model.GetMap(game.Model.Plane)
	if p == nil || world == nil || world.Map == nil || world.Width() == 0 {
		return
	}
	if v.Stack < 0 || v.Stack > len(p.Stacks) || v.Y < 0 || v.Y >= world.Height() {
		return
	}
	game.Camera.Center(world.WrapX(v.X%world.Width()), v.Y)
	if v.CenterTile {
		game.Camera.SetOffset(0.5, 0.5)
	}
	game.hd.setZoom(v.Zoom)
	p.SelectedStack = nil
	if v.Stack > 0 {
		p.SelectedStack = p.Stacks[v.Stack-1]
	}
	game.hd.restored = true
}

func (game *Game) HasSavedMapView() bool { return game.hd.restored }
