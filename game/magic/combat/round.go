package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"math/rand/v2"
	"slices"
)

func (m *CombatModel) leak(army *Army) {
	// ManaPool is the wizard's available skill. Only reserve mana is lost.
	if army.Player.GetWizard().Banner != data.BannerBrown {
		army.Player.UseMana(5)
	}
	for _, u := range army.units {
		if u.GetRangedAttackDamageType() == units.DamageRangedMagical && u.RangedAttacks > 0 {
			u.RangedAttacks--
		}
		if m.IsServer() {
			u.CastingSkill = max(0, u.CastingSkill-5)
			m.RemoteUnitCastSkill(u, -5)
		}
	}
}

func (m *CombatModel) wrack(army *Army, roll func(int) int) {
	for _, u := range slices.Clone(army.units) {
		if u.HasAbility(data.AbilityDeathImmunity) || u.HasEnchantment(data.UnitEnchantmentWraithForm) {
			continue
		}
		save := GetResistanceFor(u, data.DeathMagic) + 1
		failed := 0
		for range u.Figures() {
			if roll(10)+1 > save {
				failed++
			}
		}
		// 1.31 commits the accumulated count once per failed figure. Keep that
		// result without overflowing the DOS animation's 36-entry target list.
		hurt := min(u.GetHealth(), failed*failed)
		u.TakeDamage(hurt, DamageNormal)
		m.RemoteDamage(u, DamageNormal, hurt)
		if u.GetHealth() <= 0 {
			m.KillUnit(u)
		}
	}
}

func (m *CombatModel) callLightning(opposing *Army, roll func(int) int) {
	// An attempt draws from the full deployment, including fallen units.
	// Each success resets the 30-attempt limit. The original indexes the
	// strength-8, piercing Nature record for these particular bolts.
	slots := len(m.AttackingArmy.units) + len(m.DefendingArmy.units) + len(m.AttackingArmy.KilledUnits) + len(m.DefendingArmy.KilledUnits)
	for bolts := roll(3) + 3; bolts > 0 && len(opposing.units) > 0; bolts-- {
		var target *ArmyUnit
		for range 30 {
			i := roll(slots)
			if i < len(opposing.units) && !opposing.units[i].HasEnchantment(data.UnitEnchantmentWraithForm) && roll(2) == 0 {
				target = opposing.units[i]
				break
			}
		}
		if target == nil {
			return
		}
		hurt, _ := ApplyDamage(target, []int{ComputeRoll(8, 30)}, units.DamageRangedMagical, DamageSourceSpell, DamageModifiers{ArmorPiercing: true, Magic: data.NatureMagic})
		m.RemoteCreateLightningBolt(target)
		m.RemoteDamage(target, DamageNormal, hurt)
		m.RemoteDamageIndicator(target, hurt)
		if target.GetHealth() <= 0 {
			m.KillUnit(target)
		}
		// The headless runner and full screen have identical combat results.
		select {
		case m.Events <- &CombatEventCreateLightningBolt{Target: target, Damage: hurt}:
		default:
		}
	}
}

func (m *CombatModel) NextTurn() {
	m.CurrentTurn++
	// Do not advance selection recursively if a round effect kills the last
	// unit to act. The caller chooses the first active unit after all effects.
	m.SelectedUnit = nil
	for _, v := range m.MagicVortexes {
		v.Moved = false
	}
	teams := [...]Team{TeamDefender, TeamAttacker}
	for _, team := range teams {
		a := m.GetArmyForTeam(team)
		a.Casted = false
		if m.IsEnchantmentActive(data.CombatEnchantmentManaLeak, oppositeTeam(team)) {
			m.leak(a)
		}
	}
	if m.IsServer() {
		for _, team := range teams {
			if m.IsEnchantmentActive(data.CombatEnchantmentCallLightning, oppositeTeam(team)) && m.IsTeamAlive(oppositeTeam(team)) {
				m.callLightning(m.GetArmyForTeam(team), rand.N[int])
			}
		}
		for _, team := range teams {
			if m.IsEnchantmentActive(data.CombatEnchantmentWrack, oppositeTeam(team)) {
				m.wrack(m.GetArmyForTeam(team), rand.N[int])
			}
		}
	}
	m.refreshBonuses()
	for _, team := range teams {
		army := m.GetArmyForTeam(team)
		terror := m.IsEnchantmentActive(data.CombatEnchantmentTerror, oppositeTeam(team))
		for _, u := range army.units {
			if team == TeamAttacker && m.InsideTown(u.X, u.Y) {
				m.CollateralDamage++
			}
			u.ResetTurnData(m)
			u.ProcessWeb()
			if !m.IsServer() {
				continue
			}
			// The 1.31 Terror roll adds the shared resistance bonus a second time.
			if terror && rand.N(10)+1 > effectiveResistance(u, data.DeathMagic)+u.bonuses().resistance+1 {
				u.MovesLeft = fraction.Zero()
				m.RemoteUnitMovesLeft(u, u.MovesLeft)
			}
			if u.HasAbility(data.AbilityRegeneration) {
				u.Heal(1)
				m.RemoteHeal(u, 1)
			}
		}
	}
}
