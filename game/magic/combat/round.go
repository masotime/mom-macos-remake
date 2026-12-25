package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"slices"
)

func (m *CombatModel) leak(army *Army) {
	// ManaPool is the wizard's available skill. Only reserve mana is lost.
	if army.Player.GetWizard().Banner != data.BannerBrown {
		army.Player.UseMana(5)
	}
	for _, u := range m.controlledUnits(army) {
		ammunition, skill := u.RangedAttacks, u.CastingSkill
		if u.GetRangedAttackDamageType() == units.DamageRangedMagical && u.RangedAttacks > 0 {
			u.RangedAttacks--
		}
		if m.IsServer() {
			u.CastingSkill = max(0, u.CastingSkill-5)
			m.RemoteUnitCastSkill(u, -5)
		}
		if ammunition != u.RangedAttacks || skill != u.CastingSkill {
			m.cues.show("Mana Leak", u, -1)
		}
	}
}

func (m *CombatModel) wrack(army *Army, roll func(int) int) {
	for _, u := range slices.Clone(m.controlledUnits(army)) {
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
		if hurt > 0 {
			m.cues.show("Wrack", u, hurt)
		}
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
	slots := m.battleSlots()
	for bolts := roll(3) + 3; bolts > 0 && len(slots) > 0; bolts-- {
		var target *ArmyUnit
		enemies := m.controlledUnits(opposing)
		if len(enemies) == 0 {
			return
		}
		for range 30 {
			u := slots[roll(len(slots))]
			if slices.Contains(enemies, u) && !u.HasEnchantment(data.UnitEnchantmentWraithForm) && roll(2) == 0 {
				target = u
				break
			}
		}
		if target == nil {
			return
		}
		damage := lightning(8, data.NatureMagic).damage(target, ComputeRoll)
		hurt := min(damage, target.GetHealth())
		m.cues.show("Lightning Bolt", target, hurt)
		target.TakeDamage(damage, DamageNormal)
		m.RemoteCreateLightningBolt(target)
		m.RemoteDamage(target, DamageNormal, damage)
		m.RemoteDamageIndicator(target, hurt)
		if target.GetHealth() <= 0 {
			m.KillUnit(target)
		}
		if m.cues != nil {
			continue
		}
		// Preserve the classic renderer and event-based headless observers.
		select {
		case m.Events <- &CombatEventCreateLightningBolt{Target: target, Damage: hurt}:
		default:
		}
	}
}

func (m *CombatModel) NextTurn() {
	m.nextTurn(dice.IntN)
}

func (m *CombatModel) nextTurn(roll func(int) int) {
	m.CurrentTurn++
	m.aiImmobile++
	m.siegeOrdersSet = false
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
		a.considered = false
		a.heroes = heroOrders{}
		if m.IsEnchantmentActive(data.CombatEnchantmentManaLeak, oppositeTeam(team)) {
			m.leak(a)
		}
	}
	if m.IsServer() {
		// Resolve both enchantments before checking victory. The defender's
		// bolts still fire if the first volley killed its last unit.
		for _, team := range teams {
			if m.IsEnchantmentActive(data.CombatEnchantmentCallLightning, oppositeTeam(team)) {
				m.callLightning(m.GetArmyForTeam(team), roll)
			}
		}
		for _, team := range teams {
			if m.IsEnchantmentActive(data.CombatEnchantmentWrack, oppositeTeam(team)) {
				m.wrack(m.GetArmyForTeam(team), roll)
			}
		}
	}
	// Lightning and Wrack precede vortexes. A lethal hit must resolve
	// before checking town occupancy, refreshing bonuses or regenerating.
	if len(m.MagicVortexes) != 0 {
		if m.moveRoundVortices != nil {
			m.moveRoundVortices()
		} else if m.Remote == nil {
			actions := &ProxyActions{Model: m}
			for _, v := range m.MagicVortexes {
				m.MoveMagicVortex(v, actions, &FakeDamageIndicators{}, false, 0, 0)
				v.Moved = true
			}
		}
	}
	m.refreshBonuses()
	for _, team := range teams {
		army := m.GetArmyForTeam(team)
		for _, u := range army.units {
			side := u.controller()
			terror := m.IsEnchantmentActive(data.CombatEnchantmentTerror, oppositeTeam(side))
			if side == TeamAttacker && m.InsideTown(u.X, u.Y) {
				m.CollateralDamage++
			}
			u.resetTurnStats()
			// The 1.31 Terror roll adds the shared resistance bonus a second time.
			if m.IsServer() && terror && roll(10)+1 > effectiveResistance(u, data.DeathMagic)+u.bonuses().resistance+1 {
				m.cues.show("Terror", u, -1)
				u.MovesLeft = fraction.Zero()
				m.RemoteUnitMovesLeft(u, u.MovesLeft)
			}
			u.ProcessWeb()
			u.rollConfusion(m, roll)
			if m.IsServer() && u.HasAbility(data.AbilityRegeneration) {
				before := u.GetHealth()
				u.Heal(1)
				if before < u.GetHealth() {
					m.cues.show("Regeneration", u, -1)
				}
				m.RemoteHeal(u, 1)
			}
		}
	}
}
