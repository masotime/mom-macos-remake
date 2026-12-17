package units

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// A unit stores one total damage value on the map. During battle a wound
// belongs to the front figure, and each missing figure costs a full bar.
// When a temporary bonus expires, consume its hits before natural hits.
func RestoreFigureDamage(u StackUnit, oldHits int) {
	hits := u.GetFullHitPoints()
	damage := u.GetDamage()
	if oldHits <= 0 || hits == oldHits || damage <= 0 {
		return
	}
	lost, front := min(u.GetCount(), damage/oldHits), damage%oldHits
	if hits < oldHits {
		front = max(0, front-(oldHits-hits))
	}
	next := min(lost*hits+front, hits*u.GetCount())
	if next != damage {
		u.AdjustHealth(damage - next)
	}
}

// Recompute all figure bonuses together so the battle model and the
// underlying unit agree on the damage cap, including heroes.
func (unit *OverworldUnit) GetFullHitPoints() int { return unit.FigureHits(nil) }

func (unit *OverworldUnit) FigureHits(trace *StatTrace) int {
	var u StackUnit = unit
	if unit.Parent != nil {
		u = unit.Parent
	}
	combat := unit.ExtraEnchantments != nil
	level := int(u.GetExperienceLevel())
	if u.IsHero() {
		level = int(u.GetHeroExperienceLevel())
	}
	// The PC tactical hit calculation tests Crusade again using the base
	// type. Other stats use the stored level, including its normal cap.
	if combat && unit.Unit.Race != data.RaceFantastic && unit.ExperienceInfo != nil && unit.ExperienceInfo.Crusade() {
		level++
	}
	hits := unit.Unit.GetHitPoints()
	if u.IsHero() {
		hits += min(level, 8)
		if trace != nil {
			trace.Add("Crusade in battle", hits-u.GetBaseHitPoints())
		}
		if u.HasAbility(data.AbilitySuperConstitution) {
			hits += trace.Add("Super Constitution", 3*(level+1)/2)
		} else if u.HasAbility(data.AbilityConstitution) {
			hits += trace.Add("Constitution", level+1)
		}
	} else {
		if level >= 3 {
			hits++
		}
		if level >= 5 {
			hits++
		}
		if level >= 6 {
			hits++
		}
		if trace != nil {
			trace.Add("Crusade in battle", hits-u.GetBaseHitPoints())
		}
	}
	if u.HasEnchantment(data.UnitEnchantmentBlackChannels) {
		hits += trace.Spell(data.UnitEnchantmentBlackChannels, 1)
	}
	// 1.31 only includes Lion Heart from an item in battle.
	if slices.Contains(unit.Enchantments, data.UnitEnchantmentLionHeart) || combat && u.HasEnchantment(data.UnitEnchantmentLionHeart) {
		hits += trace.Spell(data.UnitEnchantmentLionHeart, 3)
	}
	if unit.GlobalEnchantments != nil && unit.GlobalEnchantments.HasFriendlyEnchantment(data.EnchantmentCharmOfLife) {
		hits += trace.Add("Charm of Life", max(1, hits/4))
	}
	if combat {
		hits += trace.Add("Life Steal", unit.ExtraEnchantments.ExtraHitPoints())
	}
	return hits
}
