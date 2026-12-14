package game

// CastEstimate projects the overland casting menu at today's skill and net
// income. The only way to spend mana immediately is to finish a new spell.
// An unfinished order first receives mana at the start of the next turn.
// Return a negative time if no completion is possible without changes.
// The second result flags a treasury constraint.
func (c *CastPlayer) CastEstimate(cost int, active bool) (int, bool) {
	if cost <= 0 || (!active && cost <= c.remainingCastingSkill && cost <= c.mana) {
		return 0, false
	}
	if c.castingSkill <= 0 {
		return -1, false
	}
	bySkill := (cost-1)/c.castingSkill + 1
	if c.mana+bySkill*c.manaPerTurn >= cost {
		return bySkill, false
	}
	if c.manaPerTurn <= 0 {
		return -1, true
	}
	return (cost-c.mana-1)/c.manaPerTurn + 1, true
}
