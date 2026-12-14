package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// The last army to enter controls the passage for mercenary and AI
// decisions. It takes a garrison to actually deny passage to a rival.
func (m *GameModel) visitTower(p *player.Player, s *player.UnitStack) {
	if s == nil || s.IsEmpty() || !m.SharedTower(s.X(), s.Y()) {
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

func (m *GameModel) openPassage(x, y int) bool {
	return m.ArcanusMap != nil && m.ArcanusMap.HasOpenTower(x, y) && m.MyrrorMap != nil && m.MyrrorMap.HasOpenTower(x, y) && !m.HasEnchantment(data.EnchantmentPlanarSeal)
}

// A seal can leave unrelated armies on the two sides of a tower. When
// it ends, wait for room before sharing. Never mix banners or overflow
// the nine places just because the spell expired.
func (m *GameModel) SharedTower(x, y int) bool {
	if !m.openPassage(x, y) {
		return false
	}
	var holder *player.Player
	size := 0
	for _, p := range m.Players {
		for _, s := range p.Stacks {
			if s.IsEmpty() || s.X() != x || s.Y() != y {
				continue
			}
			size += s.Size()
			if (holder != nil && holder != p) || size > data.MaxUnitsInStack {
				return false
			}
			holder = p
		}
	}
	return true
}

func (m *GameModel) RefreshTowerSight() {
	for _, p := range m.Players {
		for _, s := range p.Stacks {
			if !s.IsEmpty() && m.GetMap(s.Plane()) != nil && m.GetMap(s.Plane()).HasOpenTower(s.X(), s.Y()) {
				p.UpdateFogVisibility()
				break
			}
		}
	}
}
