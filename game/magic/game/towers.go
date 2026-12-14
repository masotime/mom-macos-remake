package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// The last army to enter controls the passage for mercenary and AI
// decisions. It takes a garrison to actually deny passage to a rival.
func (m *GameModel) visitTower(p *player.Player, s *player.UnitStack) {
	if s == nil || s.IsEmpty() || !m.GetMap(s.Plane()).HasOpenTower(s.X(), s.Y()) || m.HasEnchantment(data.EnchantmentPlanarSeal) {
		return
	}
	owner := p.GetBanner()
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if w := m.GetMap(z); w != nil {
			if tower := w.OpenTower(s.X(), s.Y()); tower != nil {
				tower.Owner = &owner
				p.LiftFogSquare(s.X(), s.Y(), s.GetSightRange(), z)
			}
		}
	}
}
