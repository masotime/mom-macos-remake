package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

type researchWorld struct {
	NoGlobalEnchantments
	power int
}

func (w *researchWorld) ComputePower(*Player) int { return w.power }

func TestResearchOfferOrder(t *testing.T) {
	w := &researchWorld{power: 10}
	p := MakePlayer(setup.WizardCustom{Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 10}}}, true, 4, 4, nil, w)
	p.PowerDistribution = PowerDistribution{Research: 1}
	p.ResearchCandidateSpells.Spells = []spellbook.Spell{
		{Name: "Slow", Magic: data.LifeMagic, ResearchCost: 40},
		{Name: "First", Magic: data.LifeMagic, ResearchCost: 39, Rarity: spellbook.SpellRarityRare},
		{Name: "Second", Magic: data.LifeMagic, ResearchCost: 30, Rarity: spellbook.SpellRarityUncommon},
		{Name: "Fast", Magic: data.NatureMagic, ResearchCost: 35, Rarity: spellbook.SpellRarityVeryRare},
	}
	check := func(want ...string) {
		t.Helper()
		p.UpdateResearchCandidates()
		for i, name := range want {
			if got := p.ResearchCandidateSpells.Spells[i].Name; got != name {
				t.Fatalf("offer %d = %s, want %s", i, got, name)
			}
		}
	}
	// Whole turns at 13 RP for Nature and 10 for Life. Ties keep their order.
	check("Fast", "First", "Second", "Slow")
	w.power = 0
	check("Second", "Fast", "First", "Slow")
	p.SpellOfMasteryCost = 1
	p.ResearchPoolSpells.AddSpell(spellbook.SpellOfMastery)
	check("Second", "Fast", "First", "Slow", "Spell of Mastery")
	if p.ResearchCandidateSpells.Spells[4].ResearchCost != 1 {
		t.Fatal("sorting changed the actual Mastery price")
	}
}

func TestConjurerSlotEstimateOnly(t *testing.T) {
	world := &researchWorld{power: 20}
	p := MakePlayer(setup.WizardCustom{Retorts: []data.Retort{data.RetortConjurer}}, false, 4, 4, nil, world)
	p.PowerDistribution = PowerDistribution{Research: 1}
	summon := spellbook.Spell{Name: "Summon", Magic: data.NatureMagic, Section: spellbook.SectionSummoning, ResearchCost: 100}
	ordinary := spellbook.Spell{Name: "Ordinary", Magic: data.DeathMagic, Section: spellbook.SectionSpecial, ResearchCost: 110}
	p.ResearchCandidateSpells.Spells = []spellbook.Spell{summon, ordinary}
	p.UpdateResearchCandidates()
	if p.ResearchCandidateSpells.Spells[0] != ordinary || p.ComputeEffectiveResearchPerTurn(20, summon) != 25 || p.ComputeEffectiveResearchPerTurn(20, ordinary) != 20 {
		t.Fatal("the realm estimate must stay separate from actual research")
	}
}
