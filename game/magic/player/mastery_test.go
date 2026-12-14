package player

import (
	"fmt"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestMasteryPricesAndOffers(t *testing.T) {
	for _, runemaster := range []bool{false, true} {
		w := setup.WizardCustom{Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 11}}}
		want, price := 57000, 5000
		if runemaster {
			w.Books = []data.WizardBook{{Magic: data.NatureMagic, Count: 4}, {Magic: data.LifeMagic, Count: 4}, {Magic: data.SorceryMagic, Count: 2}}
			w.EnableRetort(data.RetortRunemaster)
			want, price = 60000, 3750
		}
		p := MakePlayer(w, true, 5, 5, nil, nil)
		var all spellbook.Spells
		for i := 0; i < 8; i++ {
			all.AddSpell(spellbook.Spell{Name: fmt.Sprint(i), Magic: data.NatureMagic, ResearchCost: 200})
		}
		s := spellbook.Spell{Name: "Spell of Mastery", Magic: data.ArcaneMagic, Rarity: spellbook.SpellRarityVeryRare, CastCost: 5000, ResearchCost: 60000, Eligibility: spellbook.EligibilityOverlandOnly}
		all.AddSpell(s)
		p.ResearchPoolSpells = all.Copy()
		p.UpdateResearchCandidates()
		if p.ResearchCandidateSpells.HasSpell(s) {
			t.Fatal("Mastery before ordinary spells")
		}
		p.LearnSpell(all.Spells[0])
		p.LearnSpell(all.Spells[0])
		p.ResearchingSpell = p.ResearchCandidateSpells.FindByName(s.Name)
		p.ResearchProgress = 123
		p.LearnSpell(all.Spells[1])
		saved := SerializePlayer(p)
		restored, _, _ := ReconstructPlayer(&saved, nil, all, nil, nil)
		for _, who := range []*Player{p, restored} {
			if who.ResearchingSpell.ResearchCost != want-200 || who.ResearchCandidateSpells.FindByName(s.Name).ResearchCost != want-200 || who.ResearchProgress != 123 || who.ComputeEffectiveSpellCost(s, true) != price {
				t.Fatalf("wrong mastery research or casting cost %v %v", who.ResearchingSpell, who.ComputeEffectiveSpellCost(s, true))
			}
		}
		if all.FindByName(s.Name).ResearchCost != 60000 {
			t.Fatal("shared catalog changed")
		}
	}
}
