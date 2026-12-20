package game

import "github.com/kazzmir/master-of-magic/game/magic/player"

// Project the same two payments as the turn runner, keeping this turn's
// allocation and fortress garrison. A queued order cannot finish mid-turn.
// The second result means mana delays (or prevents) completion.
func (c *CastPlayer) CastEstimate(cost int, active bool) (int, bool) {
	if cost <= 0 || (!active && cost <= c.remainingCastingSkill && cost <= c.mana) {
		return 0, false
	}
	if c.castingSkill+c.fortressSkill == 0 && c.training == 0 && cost > c.remainingCastingSkill {
		return -1, false
	}
	mana, remaining := c.mana, c.remainingCastingSkill
	unrestricted := cost
	// With positive income and at least one skill or training point, the
	// budget advances at least one point per turn after the first.
	limit := cost + 2
	for t := 1; t <= limit; t++ {
		next := c.castingSkill
		if c.player != nil && c.training > 0 {
			next = c.player.SkillAfterTraining(t * c.training)
		}
		mana = player.CastingFunds(mana, c.manaIncome, c.manaPerTurn)
		if mana <= 0 && c.manaPerTurn <= 0 {
			return -1, true
		}
		if unrestricted > 0 {
			paid, _ := player.CastingPayment(unrestricted, unrestricted, remaining, c.fortressSkill, next)
			unrestricted -= paid
		}
		paid, available := player.CastingPayment(cost, mana, remaining, c.fortressSkill, next)
		if paid == cost {
			return t, unrestricted < 0
		}
		if unrestricted == 0 {
			if c.manaPerTurn <= 0 {
				return -1, true
			}
			// The remaining skill is sufficient but the reserve is not.
			// Continue for reserve caps and rounding, marking the delay.
			unrestricted = -1
		}
		remaining = available
		mana = min(player.ReserveLimit, max(0, mana-paid))
		cost -= paid
	}
	return -1, unrestricted < 0
}
