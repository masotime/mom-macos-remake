package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The original refreshes these three army maxima on deployment and at
// the turn boundary. A casualty doesn't undo an aura mid-exchange.
type armyBonuses struct{ holy, resistance, leadership int }

func prayerMaster(u *ArmyUnit) int {
	if h, ok := u.Unit.(interface{ GetAbilityResistance() int }); ok {
		return h.GetAbilityResistance()
	}
	return 0
}

func (m *CombatModel) armyBonuses(army *Army) armyBonuses {
	var best armyBonuses
	for _, u := range m.controlledUnits(army) {
		if u.Unit.GetHealth() <= 0 {
			continue
		}
		best.holy = max(best.holy, int(u.Unit.GetAbilityValue(data.AbilityHolyBonus)))
		best.resistance = max(best.resistance, int(u.Unit.GetAbilityValue(data.AbilityResistanceToAll)), prayerMaster(u))
		best.leadership = max(best.leadership, int(u.Unit.GetAbilityValue(data.AbilityLeadership)), int(u.Unit.GetAbilityValue(data.AbilitySuperLeadership)))
	}
	if army.Player != nil && army.Player.GetWizard().Banner != data.BannerBrown {
		best.resistance += best.holy
	}
	return best
}

func (m *CombatModel) refreshBonuses() {
	m.refreshLighting()
	m.bonuses[TeamDefender] = m.armyBonuses(m.DefendingArmy)
	m.bonuses[TeamAttacker] = m.armyBonuses(m.AttackingArmy)
	m.bonusesReady = true
}

// Begin_Combat_Turn applies special stats before rolling Confusion. A
// spell that refreshes a target uses its controller at that instant.
// The node aura is immediate. Other field bonuses wait for a refresh.
func (u *ArmyUnit) refreshBattleStats() {
	u.awaitingStats = false
	u.statsReversed = u.controller() != u.Team
	// Metal Fires sets the same battle flag as an enchanted weapon.
	// Refreshes can remove the extra damage but cannot reset this flag.
	if u.Model != nil && u.Model.GetArmyForTeam(u.statsTeam()) != nil && u.metalFires() {
		u.retained.magical = true
	}
}

func (m *CombatModel) refreshBattleStats() {
	for _, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		for _, u := range army.units {
			u.refreshBattleStats()
		}
	}
}

func (u *ArmyUnit) statsTeam() Team {
	if u.statsReversed {
		return oppositeTeam(u.Team)
	}
	return u.Team
}
func (u *ArmyUnit) hasBattleBonus(e data.CombatEnchantment) bool {
	return !u.awaitingStats && u.Model.IsEnchantmentActive(e, u.statsTeam())
}
func (u *ArmyUnit) bonuses() armyBonuses {
	if u.awaitingStats {
		return armyBonuses{}
	}
	side := u.statsTeam()
	if u.Model.bonusesReady {
		return u.Model.bonuses[side]
	}
	// Pre-deployment strength estimates don't call Initialize.
	return u.Model.armyBonuses(u.Model.GetArmyForTeam(side))
}

// 1.31 uses the battle race for targeting and Leadership. The Chosen
// has Life race, but his base unit lacks the fantastic flag. Keep the
// latter distinction for equipment, experience and weapon enchantments.
func (u *ArmyUnit) hasFantasticRace() bool {
	switch u.GetRace() {
	case data.RaceFantastic:
		return true
	case data.RaceHero:
		return u.GetRealm() == data.LifeMagic // Torin
	}
	return false
}

func (m *CombatModel) GetLeadershipBonus(u *ArmyUnit) int {
	if u.hasFantasticRace() {
		return 0
	}
	return u.bonuses().leadership
}

func (u *ArmyUnit) GetHolyBonusModifier() int { return u.bonuses().holy }

func (u *ArmyUnit) highPrayer() bool {
	return u.hasBattleBonus(data.CombatEnchantmentHighPrayer)
}
func (u *ArmyUnit) prayer() bool {
	return u.highPrayer() || u.hasBattleBonus(data.CombatEnchantmentPrayer)
}
func (u *ArmyUnit) blackPrayer() bool {
	return !u.awaitingStats && u.Model.IsEnchantmentActive(data.CombatEnchantmentBlackPrayer, oppositeTeam(u.statsTeam()))
}

// The four strengths all respond to nodes, light and Mind Storm.
// Black Prayer affects resistance twice as much as the other three.
func (u *ArmyUnit) commonBonus(t *units.StatTrace) int {
	n := 0
	if u.UnderNodeInfluence() {
		n += t.Add("Node", 2)
	}
	if u.awaitingStats {
		return n
	}
	if u.GetRealm() == data.DeathMagic || u.GetRealm() == data.LifeMagic {
		sign := 1
		if u.GetRealm() == data.DeathMagic {
			sign = -1
		}
		if u.Model.IsEnchantmentActive(data.CombatEnchantmentTrueLight, TeamEither) {
			n += t.Add("True Light", sign)
		}
		if u.Model.IsEnchantmentActive(data.CombatEnchantmentDarkness, TeamEither) {
			n += t.Add("Darkness", -sign)
		}
	}
	if u.blackPrayer() {
		n += t.Add("Black Prayer", -1)
	}
	if u.HasCurse(data.UnitCurseMindStorm) {
		n += t.Add("Mind Storm", -5)
	}
	return n
}

func (u *ArmyUnit) GetResistance() int        { return u.StatValue(units.Resist, nil) }
func (u *ArmyUnit) GetDefense() int           { return u.StatValue(units.Armor, nil) }
func (u *ArmyUnit) GetMeleeAttackPower() int  { return u.StatValue(units.Melee, nil) }
func (u *ArmyUnit) GetRangedAttackPower() int { return u.StatValue(units.Ranged, nil) }

// Apply battle effects in their original order. Multipliers and caps record
// their actual change after rounding, so each column sums to the card.
func (u *ArmyUnit) StatValue(k units.Stat, t *units.StatTrace) int {
	n := u.Unit.StatValue(k, t)
	switch k {
	case units.Melee:
		return u.meleePower(n, t)
	case units.Ranged:
		return u.rangedPower(n, u.shotType(), t)
	case units.Armor:
		return u.armorPower(n, t)
	case units.Resist:
		return u.resistPower(n, t)
	}
	return n
}

func (u *ArmyUnit) resistPower(n int, t *units.StatTrace) int {
	if u.HasCurse(data.UnitCurseWarpCreatureResistance) {
		t.Add("Warp Creature", -n)
		return 0
	}
	// The hero's own map stat already includes personal Prayermaster.
	n += u.commonBonus(t) + t.Add("Army resistance", u.bonuses().resistance-prayerMaster(u))
	if u.blackPrayer() {
		n += t.Add("Black Prayer", -1)
	}
	if u.highPrayer() {
		n += t.Add("High Prayer", 3)
	} else if u.prayer() {
		n += t.Add("Prayer", 1)
	}
	for _, e := range u.Enchantments {
		if !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += t.Spell(e, u.Unit.ResistanceEnchantmentBonus(e))
		}
	}
	// Negative resistance matters for life drain.
	return n
}

func (u *ArmyUnit) armorPower(n int, t *units.StatTrace) int {
	if u.HasEnchantment(data.UnitEnchantmentBerserk) {
		t.Add("Berserk", -n)
		return 0
	}
	n += u.commonBonus(t) + t.Add("Holy Bonus", u.GetHolyBonusModifier())
	if u.HasCurse(data.UnitCurseVertigo) {
		n += t.Add("Vertigo", -1)
	}
	if u.highPrayer() {
		n += t.Add("High Prayer", 2)
	}
	for _, e := range u.Enchantments {
		if !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += t.Spell(e, u.Unit.DefenseEnchantmentBonus(e))
		}
	}
	if u.HasCurse(data.UnitCurseWarpCreatureDefense) {
		n += t.Add("Warp Creature", n/2-n)
	}
	return n + t.Add("Minimum", max(0, -n))
}

func (u *ArmyUnit) metalFires() bool {
	return u.hasBattleBonus(data.CombatEnchantmentMetalFires) && units.ReceivesArmyWeapons(u.Unit) && !u.HasEnchantment(data.UnitEnchantmentFlameBlade)
}

func (u *ArmyUnit) attackPower(n int, t *units.StatTrace) int {
	if u.HasCurse(data.UnitCurseShatter) {
		n += t.Add("Shatter", min(n, 1)-n)
	}
	return n + t.Add("Minimum", max(0, -n))
}

func (u *ArmyUnit) meleePower(n int, t *units.StatTrace) int {
	if n == 0 && !u.UnderNodeInfluence() {
		return 0
	}
	n += u.commonBonus(t) + t.Add("Holy Bonus", u.GetHolyBonusModifier()) + t.Add("Leadership", u.Model.GetLeadershipBonus(u))
	if u.highPrayer() {
		n += t.Add("High Prayer", 2)
	}
	if u.metalFires() {
		n += t.Add("Metal Fires", 1)
	}
	if u.HasCurse(data.UnitCurseWeakness) {
		n += t.Add("Weakness", -2)
	}
	for _, e := range u.Enchantments {
		if n > 0 && !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += t.Spell(e, u.Unit.MeleeEnchantmentBonus(e))
		}
	}
	if u.HasEnchantment(data.UnitEnchantmentBerserk) {
		n += t.Add("Berserk", n)
	}
	if u.HasCurse(data.UnitCurseWarpCreatureMelee) {
		n += t.Add("Warp Creature", n/2-n)
	}
	return u.attackPower(n, t)
}

func (u *ArmyUnit) shotType() artifact.Attack {
	switch u.GetRangedAttackDamageType() {
	case units.DamageRangedMagical:
		return artifact.MagicShot
	case units.DamageRangedPhysical:
		return artifact.Missile
	}
	return artifact.OtherRanged
}

func (u *ArmyUnit) rangedPower(n int, kind artifact.Attack, t *units.StatTrace) int {
	if n == 0 {
		return 0
	}
	n += u.commonBonus(t)
	if kind != artifact.MagicShot {
		n += t.Add("Leadership", u.Model.GetLeadershipBonus(u)/2)
	}
	if (kind == artifact.Missile || kind == artifact.Thrown) && u.metalFires() {
		n += t.Add("Metal Fires", 1)
	}
	if kind == artifact.Missile && u.HasCurse(data.UnitCurseWeakness) {
		n += t.Add("Weakness", -2)
	}
	for _, e := range u.Enchantments {
		if slices.Contains(u.Unit.GetEnchantments(), e) {
			continue
		}
		if kind == artifact.Thrown {
			n += t.Spell(e, units.ThrownEnchantmentBonus(e))
		} else {
			n += t.Spell(e, u.Unit.RangedEnchantmentBonus(e))
		}
	}
	return u.attackPower(n, t)
}

func (u *ArmyUnit) GetAbilityValue(a data.AbilityType) float32 {
	v := u.Unit.GetAbilityValue(a)
	switch a {
	case data.AbilityThrown:
		return float32(u.rangedPower(int(v), artifact.Thrown, nil))
	case data.AbilityFireBreath, data.AbilityLightningBreath, data.AbilityDoomGaze:
		// The mutation is reapplied after temporary bonuses and penalties.
		if a == data.AbilityFireBreath && u.Unit.HasEnchantment(data.UnitEnchantmentChaosChannelsFireBreath) {
			return 2
		}
		if v == 0 {
			return 0
		}
		return float32(u.attackPower(int(v)+u.commonBonus(nil)+u.Model.GetLeadershipBonus(u)/2, nil))
	}
	return v
}
