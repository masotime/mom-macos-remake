package combat

func (u *ArmyUnit) Heal(n int) { u.heal(n, false) }

func (u *ArmyUnit) heal(n int, drain bool) {
	if n <= 0 {
		return
	}
	damage := u.GetDamage()
	restored := min(n, max(0, damage-u.IrreversableDamage))
	// Heal normal wounds before life-drained points. Destruction and
	// petrification cannot be healed during this battle.
	normal := min(restored, u.NormalDamage)
	u.NormalDamage -= normal
	u.UndeadDamage = max(0, u.UndeadDamage-(restored-normal))
	u.Unit.AdjustHealth(restored)
	if drain && n > damage && u.GetCount() > 0 {
		u.extraHits += (n - damage) / u.GetCount()
	}
}
func (m *CombatModel) drainHealing(u *ArmyUnit, n int) {
	u.heal(n, true)
	m.remoteHealing(u, n, true)
}
