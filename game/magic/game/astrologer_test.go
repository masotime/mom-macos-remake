package game

import (
	"encoding/json"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestAstrologerUsesCollectedPower(t *testing.T) {
	g, p, _, _ := turnWorld()
	m := g.Model
	m.Settings.Magic = data.MagicSettingNormal
	m.ArcanusMap.ExtraMap[image.Pt(1, 1)] = map[maplib.ExtraKind]maplib.ExtraTile{
		maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{Kind: maplib.MagicNodeNature, Zone: make([]image.Point, 16), MeldingWizard: p},
	}
	c := p.GetCities()[0]
	c.ProducingBuilding, c.ProducingUnit = building.BuildingShrine, units.UnitNone
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding)].ConstructionCost = 10
	p.ResearchingSpell = spellbook.Spell{Index: 40, Name: "Nature's Wrath", Magic: data.NatureMagic, ResearchCost: 1}
	if got := m.ComputePower(p); got != 16 {
		t.Fatalf("initial power %d", got)
	}
	g.EndOfTurn()
	if got := m.ComputePower(p); got != 17 {
		t.Fatalf("expected completed shrine, power %d", got)
	}
	// The research rating includes this month's discovery. The new shrine
	// will contribute to magic on the next collection.
	if s := p.LatestWizardPower(); s.Magic != 6 || s.SpellResearch != 5 {
		t.Errorf("construction month %+v", s)
	}
	g.EndOfTurn()
	if got := p.LatestWizardPower().Magic; got != 7 {
		t.Errorf("next month magic %d", got)
	}
}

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
	m.recordHistory(nil)
	got := p.LatestWizardPower()
	if p.TotalUnitUpkeepGold() != 0 || got.Army != 3 || got.Magic != 10 || got.SpellResearch != 7 || got.TotalPower() != 20 || got.HistoryValue() != 3 || len(neutral.PowerHistory) != 0 {
		t.Fatalf("bars %+v history %d", got, got.HistoryValue())
	}
	p.Defeated = true
	m.recordHistory(nil)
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
