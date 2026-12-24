package combat

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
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
	canRun := false
	assess := func(u *ArmyUnit, die int) {
		canRun = canRun || die != 1
		switch die {
		case 0:
			return
		case 1:
			trapped++
			name = units.DisplayName(u.Unit)
		default:
			if u.Unit.IsHero() {
				heroes = 100 / die
			} else {
				troops = 100 / die
			}
		}
	}
	for _, u := range army.units {
		assess(u, escapeDie(u, protected))
	}
	for _, u := range army.deployed {
		if !u.uninvolved {
			continue
		}
		if army.Player.IsHuman() {
			assess(u, escapeDie(u, protected))
		} else {
			assess(u, 1)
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
	} else if m.Landscape == CombatLandscapeWater && canRun && slices.ContainsFunc(army.deployed, func(u *ArmyUnit) bool {
		return u.uninvolved && u.Unit.IsLandWalker()
	}) {
		message += " Passengers still need a way to cross water."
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
	// Active units contribute to strength. The risk check also includes
	// passengers and docked ships that never occupied a tactical tile.
	opponents := m.controlledUnits(other)
	hero, workers := false, true
	countRisk := func(u *ArmyUnit) {
		hero = hero || u.Unit.IsHero()
		workers = workers && (u.HasAbility(data.AbilityCreateOutpost) || u.HasAbility(data.AbilityConstruction))
	}
	for _, u := range opponents {
		countRisk(u)
	}
	for _, u := range other.deployed {
		if u.uninvolved {
			countRisk(u)
		}
	}
	if !hero && !workers {
		return
	}
	// Wounds, curses and spent ammunition can change the result without
	// a casualty or a round change. Use the spell planner's live strength.
	own := m.engagedStrength(other, opponents)
	if own == 0 || battleMode(own, m.engagedStrength(human, m.controlledUnits(human))) == 0 {
		other.Fled = true
	}
}
