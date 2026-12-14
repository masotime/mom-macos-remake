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
