package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
)

// On Intro and Easy the human avoids the random losses. Even then a
// unit under magical restraint cannot leave the battlefield.
func canEscape(u *ArmyUnit, protected bool, roll func(int) int) bool {
	if u.IsWebbed() || u.IsAsleep() || u.HasCurse(data.UnitCurseConfusion) {
		return false
	}
	if protected {
		return true
	}
	if u.Unit.IsHero() {
		return roll(4) != 0
	}
	return roll(2) != 0
}

func (m *CombatModel) flee(army *Army) {
	protected := m.CampaignDifficulty != nil && *m.CampaignDifficulty <= data.DifficultyEasy && army.Player.IsHuman()
	for _, u := range slices.Clone(army.units) {
		if !canEscape(u, protected, dice.IntN) {
			u.TakeDamage(u.GetHealth(), DamageNormal)
			m.RemoveUnit(u)
			m.DiedWhileFleeing++
		}
	}
}

func (m *CombatModel) checkRetreat() {
	if m.CampaignDifficulty == nil || m.CurrentTurn < 2 || m.Remote != nil || m.AttackingArmy.Player.IsHuman() == m.DefendingArmy.Player.IsHuman() {
		return
	}
	other, human := m.AttackingArmy, m.DefendingArmy
	if other.Player.IsHuman() {
		other, human = human, other
	}
	if other.Player.GetWizard().Banner == data.BannerBrown || (m.Zone.City != nil && m.DefendingArmy.Player.GetWizard().Banner != data.BannerBrown) {
		return
	}
	// FinalState is polled every frame. Reconsider when a unit has fallen
	// or the round has changed.
	mark := [3]int{m.CurrentTurn, len(other.units), len(human.units)}
	if mark == m.retreatCheck {
		return
	}
	m.retreatCheck = mark
	hero, workers := false, true
	for _, u := range other.units {
		hero = hero || u.Unit.IsHero()
		workers = workers && (u.HasAbility(data.AbilityCreateOutpost) || u.HasAbility(data.AbilityConstruction))
	}
	if !hero && !workers {
		return
	}
	strength := func(army *Army, needsTarget bool) int {
		value, power := 0, 0
		for _, u := range army.units {
			if needsTarget && !slices.ContainsFunc(human.units, func(v *ArmyUnit) bool {
				if v.IsInvisible() && !u.HasAbility(data.AbilityIllusionsImmunity) && !m.IsAdjacentToEnemy(u) {
					return false
				}
				return !v.IsFlying() || u.IsFlying() || u.CanRangeAttack() || u.HasAbility(data.AbilityThrown) || u.HasAbility(data.AbilityFireBreath) || u.HasAbility(data.AbilityLightningBreath)
			}) {
				continue
			}
			melee, shots := u.strategicStrength(false), u.strategicStrength(true)
			power += melee + shots
			value += effectiveHits(u.GetHealth(), u.GetDefense()) + melee + shots
		}
		if power == 0 {
			return 0
		}
		return value
	}
	own := strength(other, true)
	if own == 0 || strength(human, false) >= 4*own {
		other.Fled = true
	}
}
