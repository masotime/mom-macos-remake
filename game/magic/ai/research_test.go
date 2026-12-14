package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func TestResearchAssessment(t *testing.T) {
	p := &player.Player{}
	a := spellbook.Spell{Magic: data.NatureMagic, Name: "A", ResearchCost: 1000, AiGroup: 16}
	for _, test := range []struct {
		group      int
		known      bool
		rate, want int
	}{
		{0, false, 50, 0}, {16, false, 50, 2}, {35, false, 50, 2}, {59, false, 50, 4}, {81, false, 50, 6},
		{31, false, 50, 200}, {31, true, 50, 12000}, {20, false, 50, 1000}, {20, false, 49, 2000}, {20, false, 20, 2000}, {20, false, 19, 10000},
	} {
		a.AiGroup = test.group
		if got := researchPenalty(p, a, test.known, data.MagicNone, test.rate); got != test.want {
			t.Errorf("%+v got %d", test, got)
		}
	}
	p.Wizard.Retorts = []data.Retort{data.RetortNatureMastery, data.RetortSageMaster}
	p.Wizard.Books = []data.WizardBook{{Magic: data.NatureMagic, Count: 8}}
	for _, realm := range []data.MagicType{data.NatureMagic, data.SorceryMagic} {
		a.Magic = realm
		estimated := researchEstimate(p, a)
		real := p.ComputeEffectiveResearchPerTurn(100, a)
		if realm == data.NatureMagic && (estimated != 800 || real != 150) || realm == data.SorceryMagic && (estimated != 666 || real != 125) {
			t.Fatal("estimate and actual rate", realm, estimated, real)
		}
	}
}
func TestResearchChoiceOdds(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{}, false, 3, 3, nil, nil)
	p.PowerDistribution = player.PowerDistribution{Research: 1}
	p.ResearchCandidateSpells.Spells = []spellbook.Spell{
		{Name: "Ignored", AiGroup: 0, ResearchCost: 1},
		{Name: "Low", AiGroup: 20, ResearchCost: 100},
		{Name: "High", AiGroup: 21, ResearchCost: 500},
	}
	for i := range 44 {
		chooseResearch(p, nil, 50, func(n int) int {
			if n != 44 {
				t.Fatal(n)
			}
			return i
		})
		want := "Low"
		if i >= 42 {
			want = "High"
		}
		if p.ResearchingSpell.Name != want {
			t.Fatal(i, p.ResearchingSpell)
		}
	}
	p.ResearchCandidateSpells.Spells = p.ResearchCandidateSpells.Spells[:1]
	chooseResearch(p, nil, 50, func(n int) int { t.Fatal(n); return 0 })
	if p.ResearchingSpell.Name != "Ignored" {
		t.Fatal(p.ResearchingSpell)
	}
}
