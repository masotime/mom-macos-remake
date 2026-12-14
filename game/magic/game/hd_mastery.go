package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/mastery"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Only the ending has a view of both complete planes. Build its textures
// once, outside the normal fog and minimap caches. The game is over.
func (game *Game) masteryEnd(p *playerlib.Player) (coroutine.AcceptYieldFunc, func(*ebiten.Image)) {
	if !scale.HD {
		return mastery.SpellOfMasteryEndScreen(game.Cache, p.Wizard.Base)
	}
	ending := &mastery.Reign{Name: p.Wizard.Name, Human: p.IsHuman()}
	// Supersample the relief, coast and cloud cover once per plane. A
	// single scratch texture is shared and released before the film runs.
	const width, height = 2048, 1024
	large := ebiten.NewImage(2*width, 2*height)
	defer large.Deallocate()
	down := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	down.GeoM.Scale(.5, .5)
	for i, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := game.GetMap(plane)
		if m == nil || m.Width() == 0 || m.Height() == 0 {
			continue
		}
		large.Clear()
		texture := ebiten.NewImage(width, height)
		m.DrawPlanet(large)
		texture.DrawImage(large, &down)
		ending.Worlds[i] = texture
	}
	run, draw := mastery.EndScreen(game.Cache, p.Wizard.Base, ending)
	return func(yield coroutine.YieldFunc) error {
		defer func() {
			for _, surface := range ending.Worlds {
				if surface != nil {
					surface.Deallocate()
				}
			}
		}()
		return run(yield)
	}, draw
}
