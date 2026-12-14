package combat

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
)

func (m *CombatModel) protectedRetreat(army *Army) bool {
	return m.CampaignDifficulty != nil && *m.CampaignDifficulty <= data.DifficultyEasy && army.Player.IsHuman()
}

// One losing face on a die of this size. Zero skips the roll entirely.
func escapeDie(u *ArmyUnit, protected bool) int {
	if u.IsWebbed() || u.IsAsleep() || u.HasCurse(data.UnitCurseConfusion) {
		return 1
	}
	if protected {
		return 0
	}
	if u.Unit.IsHero() {
		return 4
	}
	return 2
}

func canEscape(u *ArmyUnit, protected bool, roll func(int) int) bool {
	die := escapeDie(u, protected)
	return die == 0 || die > 1 && roll(die) != 0
}

// Preview the very same risks without consuming any rolls. A defending
// army must also find space on the overland map after combat.
func (m *CombatModel) retreatPrompt(army *Army) string {
	message := "Flee the battle?"
	protected := m.protectedRetreat(army)
	var trapped, heroes, troops int
	var name string
	for _, u := range army.units {
		switch die := escapeDie(u, protected); die {
		case 0:
			continue
		case 1:
			trapped++
			name = u.Unit.GetName()
		default:
			if u.Unit.IsHero() {
				heroes = 100 / die
			} else {
				troops = 100 / die
			}
		}
	}
	canRun := trapped < len(army.units)
	for _, u := range army.deployed {
		if u.uninvolved {
			trapped++
			name = u.Unit.GetName()
		}
	}
	if trapped == 1 {
		message += fmt.Sprintf(" The trapped unit (%s) will die.", name)
	} else if trapped > 1 {
		message += fmt.Sprintf(" %d trapped units will die.", trapped)
	}
	if heroes > 0 {
		message += fmt.Sprintf(" Each fleeing hero has a %d%% chance of dying.", heroes)
	}
	if troops > 0 {
		message += fmt.Sprintf(" Each fleeing non-hero unit has a %d%% chance of dying.", troops)
	}
	if protected && canRun {
		message += " Your difficulty prevents random losses."
	}
	if army == m.DefendingArmy && m.CampaignDifficulty != nil && canRun {
		message += " Defenders also need a safe nearby tile to survive."
	}
	return message
}

func (m *CombatModel) flee(army *Army) {
	protected := m.protectedRetreat(army)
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
	// or control or the round has changed.
	opponents, allies := m.controlledUnits(other), m.controlledUnits(human)
	mark := [3]int{m.CurrentTurn, len(opponents), len(allies)}
	if mark == m.retreatCheck {
		return
	}
	m.retreatCheck = mark
	hero, workers := false, true
	for _, u := range opponents {
		hero = hero || u.Unit.IsHero()
		workers = workers && (u.HasAbility(data.AbilityCreateOutpost) || u.HasAbility(data.AbilityConstruction))
	}
	if !hero && !workers {
		return
	}
	strength := func(roster []*ArmyUnit, needsTarget bool) int {
		value, power := 0, 0
		for _, u := range roster {
			if needsTarget && !slices.ContainsFunc(allies, func(v *ArmyUnit) bool {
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
	own := strength(opponents, true)
	if own == 0 || strength(allies, false) >= 4*own {
		other.Fled = true
	}
}
