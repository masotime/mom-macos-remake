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

func (m *CombatModel) GetLeadershipBonus(u *ArmyUnit) int {
	if u.GetRace() == data.RaceFantastic {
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
func (u *ArmyUnit) commonBonus() int {
	n := 0
	if u.UnderNodeInfluence() {
		n += 2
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
			n += sign
		}
		if u.Model.IsEnchantmentActive(data.CombatEnchantmentDarkness, TeamEither) {
			n -= sign
		}
	}
	if u.blackPrayer() {
		n--
	}
	if u.HasCurse(data.UnitCurseMindStorm) {
		n -= 5
	}
	return n
}

func (u *ArmyUnit) GetResistance() int {
	if u.HasCurse(data.UnitCurseWarpCreatureResistance) {
		return 0
	}
	// The hero's own map stat already includes personal Prayermaster.
	n := u.Unit.GetResistance() + u.commonBonus() + u.bonuses().resistance - prayerMaster(u)
	if u.blackPrayer() {
		n--
	}
	if u.highPrayer() {
		n += 3
	} else if u.prayer() {
		n++
	}
	for _, e := range u.Enchantments {
		if !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += u.Unit.ResistanceEnchantmentBonus(e)
		}
	}
	// Negative resistance matters for life drain.
	return n
}

func (u *ArmyUnit) GetDefense() int {
	if u.HasEnchantment(data.UnitEnchantmentBerserk) {
		return 0
	}
	n := u.Unit.GetDefense() + u.commonBonus() + u.GetHolyBonusModifier()
	if u.Unit.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin) {
		n += 3
	}
	if u.HasCurse(data.UnitCurseVertigo) {
		n--
	}
	if u.highPrayer() {
		n += 2
	}
	for _, e := range u.Enchantments {
		if !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += u.Unit.DefenseEnchantmentBonus(e)
		}
	}
	if u.HasCurse(data.UnitCurseWarpCreatureDefense) {
		n /= 2
	}
	return max(0, n)
}

func (u *ArmyUnit) metalFires() bool {
	return u.GetRace() != data.RaceFantastic && !u.HasEnchantment(data.UnitEnchantmentFlameBlade) && u.hasBattleBonus(data.CombatEnchantmentMetalFires)
}

func (u *ArmyUnit) attackPower(n int) int {
	if u.HasCurse(data.UnitCurseShatter) {
		n = min(n, 1)
	}
	return max(0, n)
}

func (u *ArmyUnit) GetMeleeAttackPower() int {
	n := u.Unit.GetMeleeAttackPower()
	if n == 0 && !u.UnderNodeInfluence() {
		return 0
	}
	n += u.commonBonus() + u.GetHolyBonusModifier() + u.Model.GetLeadershipBonus(u)
	if u.highPrayer() {
		n += 2
	}
	if u.metalFires() {
		n++
	}
	if u.HasCurse(data.UnitCurseWeakness) {
		n -= 2
	}
	for _, e := range u.Enchantments {
		if n > 0 && !slices.Contains(u.Unit.GetEnchantments(), e) {
			n += u.Unit.MeleeEnchantmentBonus(e)
		}
	}
	if u.HasEnchantment(data.UnitEnchantmentBerserk) {
		n *= 2
	}
	if u.HasCurse(data.UnitCurseWarpCreatureMelee) {
		n /= 2
	}
	return u.attackPower(n)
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

func (u *ArmyUnit) rangedPower(n int, kind artifact.Attack) int {
	if n == 0 {
		return 0
	}
	n += u.commonBonus()
	if kind != artifact.MagicShot {
		n += u.Model.GetLeadershipBonus(u) / 2
	}
	if (kind == artifact.Missile || kind == artifact.Thrown) && u.metalFires() {
		n++
	}
	if kind == artifact.Missile && u.HasCurse(data.UnitCurseWeakness) {
		n -= 2
	}
	for _, e := range u.Enchantments {
		if slices.Contains(u.Unit.GetEnchantments(), e) {
			continue
		}
		if kind == artifact.Thrown {
			n += units.ThrownEnchantmentBonus(e)
		} else {
			n += u.Unit.RangedEnchantmentBonus(e)
		}
	}
	return u.attackPower(n)
}

func (u *ArmyUnit) GetRangedAttackPower() int {
	return u.rangedPower(u.Unit.GetRangedAttackPower(), u.shotType())
}

func (u *ArmyUnit) GetAbilityValue(a data.AbilityType) float32 {
	v := u.Unit.GetAbilityValue(a)
	switch a {
	case data.AbilityThrown:
		return float32(u.rangedPower(int(v), artifact.Thrown))
	case data.AbilityFireBreath, data.AbilityLightningBreath, data.AbilityDoomGaze:
		// The mutation is reapplied after temporary bonuses and penalties.
		if a == data.AbilityFireBreath && u.Unit.HasEnchantment(data.UnitEnchantmentChaosChannelsFireBreath) {
			return 2
		}
		if v == 0 {
			return 0
		}
		return float32(u.attackPower(int(v) + u.commonBonus() + u.Model.GetLeadershipBonus(u)/2))
	}
	return v
}
