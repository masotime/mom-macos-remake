package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// Free treasure and items recovered from a casualty use the same placement rules.
func placeItem(p *player.Player, item *artifact.Artifact, cost int) bool {
	if item == nil || cost < 0 || p.Gold < cost {
		return false
	}
	for _, h := range p.Heroes {
		if h == nil || h.Status != hero.StatusEmployed {
			continue
		}
		for i, slot := range h.GetArtifactSlots() {
			if h.Equipment[i] == nil && slot.CompatibleWith(item.Type) {
				h.Equipment[i] = item
				p.Gold -= cost
				return true
			}
		}
	}
	for i, stored := range p.VaultEquipment {
		if stored == nil {
			p.VaultEquipment[i] = item
			p.Gold -= cost
			return true
		}
	}
	return false
}
