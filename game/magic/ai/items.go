package ai

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// Paid offers are used by optional controllers. Classic loot and crafted
// items instead cause a fresh assignment of all the wizard's equipment.
func placeItem(p *player.Player, item *artifact.Artifact, cost int) bool {
	if item == nil || cost < 0 || (cost > 0 && p.Gold < cost) {
		return false
	}
	if cost == 0 {
		DistributeItems(p, item)
		return true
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

// DistributeItems takes the entire pool in one pass. Otherwise a less
// valuable item might have been salvaged before the best owner is found.
func DistributeItems(p *player.Player, items ...*artifact.Artifact) {
	if len(items) == 0 || p.IsNeutral() {
		return
	}
	pool := slices.Clone(items)
	var heroes []*hero.Hero
	for _, h := range p.Heroes {
		if h == nil || h.Status != hero.StatusEmployed {
			continue
		}
		heroes = append(heroes, h)
		for i, item := range h.Equipment {
			if item != nil {
				pool = append(pool, item)
				h.Equipment[i] = nil
			}
		}
	}
	slices.SortStableFunc(heroes, func(a, b *hero.Hero) int { return b.GetRawUnit().Index - a.GetRawUnit().Index })
	for pass := range 2 {
		for _, h := range heroes {
			for index, slot := range h.GetArtifactSlots() {
				if h.Equipment[index] != nil {
					continue
				}
				best, value := -1, 0
				for i, it := range pool {
					if it == nil || !slot.CompatibleWith(it.Type) {
						continue
					}
					score := it.Cost
					if pass == 0 {
						raw := h.GetRawUnit()
						if it.Type == artifact.ArtifactTypeAxe && !raw.HasAbility(data.AbilityThrown) {
							continue
						}
						if slot == artifact.ArtifactSlotRangedWeapon && it.Type == artifact.ArtifactTypeBow {
							score += 2000
						}
						switch slot {
						case artifact.ArtifactSlotMeleeWeapon, artifact.ArtifactSlotRangedWeapon, artifact.ArtifactSlotJewelry:
							if h.GetCasterValue() == 0 && (it.SpellSkillBonus() > 0 || it.SpellSaveBonus() > 0) {
								continue
							}
						}
					}
					if score > value {
						best, value = i, score
					}
				}
				if best >= 0 {
					h.Equipment[index], pool[best] = pool[best], nil
				}
			}
		}
	}
	for _, it := range pool {
		if it != nil {
			p.Mana = min(30000, p.Mana+it.Cost/2)
		}
	}
}
