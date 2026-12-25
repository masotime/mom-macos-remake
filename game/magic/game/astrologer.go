package game

import "github.com/kazzmir/master-of-magic/game/magic/player"

// The "spell research" rating values a known spell by its position in
// its realm, including the final, shorter Arcane list. It counts each
// slot once regardless of price, eligibility or how it was learned.
func (m *GameModel) rawPower(p *player.Player, collected map[*player.Player]int) player.WizardPower {
	if p.Defeated || p.IsNeutral() {
		return player.WizardPower{}
	}
	// The magic bar uses this month's receipts, before events, building
	// completions and cooling volcanoes. Other ratings use the closing
	// roster. During Time Stop there is no collection.
	power, ok := collected[p]
	if !ok {
		power = m.powerBase(p, nil)
	}
	var seen [6*40 + 1]bool
	research := 0
	for _, spell := range p.KnownSpells.Spells {
		i := spell.Index
		if i > 0 && i < len(seen) && !seen[i] {
			research += 1 + (i-1)%40
			seen[i] = true
		}
	}
	return player.WizardPower{
		Army:          (p.ArmyWages() + 2*p.TotalUnitUpkeepMana()) / 5,
		Magic:         max(0, power-10),
		SpellResearch: research / 8,
	}
}

func (m *GameModel) recordHistory(collected map[*player.Player]int) {
	scores := make([]player.WizardPower, len(m.Players))
	for i, p := range m.Players {
		s := m.rawPower(p, collected)
		population := 0
		if !p.Defeated && !p.IsNeutral() {
			for _, c := range p.Cities {
				population += c.Citizens()
			}
		}
		value := (s.TotalPower() + population/10) / 7
		s.History = &value
		scores[i] = s
	}
	scaleRatings(scores)
	for i, p := range m.Players {
		if !p.IsNeutral() {
			p.AddPowerHistory(scores[i])
		}
	}
}

// Each column is scaled independently across all wizards, including
// those the human hasn't met. Save data retains the entire timeline.
func scaleRatings(scores []player.WizardPower) {
	army, magic, research, history := 200, 200, 200, 160
	for _, s := range scores {
		army = max(army, s.Army)
		magic = max(magic, s.Magic)
		research = max(research, s.SpellResearch)
		history = max(history, *s.History)
	}
	for i := range scores {
		s := &scores[i]
		s.Army = s.Army * 200 / army
		s.Magic = s.Magic * 200 / magic
		s.SpellResearch = s.SpellResearch * 200 / research
		*s.History = *s.History * 160 / history
	}
}
