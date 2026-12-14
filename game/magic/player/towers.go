package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
)

// ControlsTower is a record of the last visitor. HD saves made before
// tower ownership was recorded can still use an existing garrison.
func (p *Player) ControlsTower(world *maplib.Map, x, y int) bool {
	tower := world.OpenTower(x, y)
	if tower == nil {
		return false
	}
	if tower.Owner != nil {
		return *tower.Owner == p.GetBanner()
	}
	if p.GlobalEnchantmentsProvider != nil && p.GlobalEnchantmentsProvider.HasEnchantment(data.EnchantmentPlanarSeal) {
		return false
	}
	return p.FindStack(x, y, data.PlaneArcanus) != nil || p.FindStack(x, y, data.PlaneMyrror) != nil
}

// A company has one registered plane for orders, upkeep and saves.
// While the tower links the maps it occupies a single square on both.
func (p *Player) SharedTower(x, y int) bool {
	w, ok := p.GlobalEnchantmentsProvider.(interface{ SharedTower(int, int) bool })
	return ok && w.SharedTower(x, y)
}

func (p *Player) PresentOn(s *UnitStack, z data.Plane) bool {
	return s != nil && !s.IsEmpty() && (s.Plane() == z || p.SharedTower(s.X(), s.Y()))
}

func (p *Player) sealChanged() {
	if world, ok := p.GlobalEnchantmentsProvider.(interface{ RefreshTowerSight() }); ok {
		world.RefreshTowerSight()
	}
}

// A plane change must count only armies physically registered at the
// destination. Otherwise an army in the tower counts against itself.
func (p *Player) RegisteredAt(x, y int, z data.Plane) []*UnitStack {
	var groups []*UnitStack
	for _, s := range p.Stacks {
		if !s.IsEmpty() && s.X() == x && s.Y() == y && s.Plane() == z {
			groups = append(groups, s)
		}
	}
	return groups
}
