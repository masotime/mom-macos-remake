package data

// EconomicModifiers are percentages. Scale whole amounts at each settlement
// boundary, not constituent bonuses or the final empire net.
type EconomicModifiers struct {
	Growth, Outpost, Output, Research, Maintenance, Wages int
	NeutralCap                                            int
}

func (d DifficultySetting) Economy(human, neutral bool) EconomicModifiers {
	unmodified := EconomicModifiers{100, 100, 100, 100, 100, 100, 0}
	factors := unmodified
	switch d {
	case DifficultyEasy:
		factors = EconomicModifiers{100, 100, 125, 100, 90, 100, 0}
	case DifficultyAverage:
		factors = EconomicModifiers{150, 150, 150, 100, 75, 100, 0}
	case DifficultyHard:
		factors = EconomicModifiers{200, 200, 200, 110, 60, 75, 0}
	case DifficultyExtreme:
		factors = EconomicModifiers{300, 300, 300, 130, 45, 62, 0}
	case DifficultyImpossible:
		factors = EconomicModifiers{400, 400, 400, 150, 30, 50, 0}
	}
	if human || neutral {
		// The 1.31 outpost modifier applies even to the human.
		unmodified.Outpost = factors.Outpost
		if neutral {
			unmodified.Growth = 50
			unmodified.NeutralCap = 2 * (1 + min(int(d), 4))
		}
		return unmodified
	}
	return factors
}

func (m EconomicModifiers) Production(total int) int { return total * m.Output / 100 }
func (m EconomicModifiers) Upkeep(total int) int     { return total * m.Maintenance / 100 }
