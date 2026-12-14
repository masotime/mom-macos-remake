package game

import (
	"encoding/json"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestAstrologer(t *testing.T) {
	m, neutral, _ := raidWorld()
	p := m.Players[0]
	p.Mana, p.Fame = 30000, 100
	p.GetCities()[0].Population = 20000
	for i := range 20 {
		m.ArcanusMap.ExtraMap[image.Pt(i%10, i/10)] = map[maplib.ExtraKind]maplib.ExtraTile{
			maplib.ExtraKindVolcano: &maplib.ExtraVolcano{CastingWizard: p},
		}
	}
	normal, monster := units.HighMenSwordsmen, units.GreatDrake
	normal.UpkeepGold, monster.UpkeepMana = 6, 5
	armyMember(p, normal, 5)
	armyMember(p, monster, 5)
	for _, idx := range []int{1, 40, 41, 214, 0, 214} {
		p.KnownSpells.Spells = append(p.KnownSpells.Spells, spellbook.Spell{Index: idx, ResearchCost: 2000})
	}
	m.recordHistory()
	got := p.LatestWizardPower()
	if p.TotalUnitUpkeepGold() != 0 || got.Army != 3 || got.Magic != 10 || got.SpellResearch != 7 || got.TotalPower() != 20 || got.HistoryValue() != 3 || len(neutral.PowerHistory) != 0 {
		t.Fatalf("bars %+v history %d", got, got.HistoryValue())
	}
	p.Defeated = true
	m.recordHistory()
	b, err := json.Marshal(p.PowerHistory)
	if err != nil {
		t.Fatal(err)
	}
	var history []player.WizardPower
	if err := json.Unmarshal(b, &history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].HistoryValue() != 3 || history[1].HistoryValue() != 0 || (player.WizardPower{Army: 4}).HistoryValue() != 4 {
		t.Fatal(string(b))
	}
}

func TestIndependentRatingScales(t *testing.T) {
	a, b := 161, 80
	scores := []player.WizardPower{
		{Magic: 400, Army: 37, SpellResearch: 199, History: &a},
		{Magic: 101, Army: 300, SpellResearch: 120, History: &b},
	}
	scaleRatings(scores)
	if scores[0].Magic != 200 || scores[1].Magic != 50 || scores[0].Army != 24 || scores[1].Army != 200 || scores[0].SpellResearch != 199 || a != 160 || b != 79 {
		t.Fatal(scores, a, b)
	}
}
