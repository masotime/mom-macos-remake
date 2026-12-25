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
			if who.SpellOfMasteryCost != want-200 || who.ResearchPoolSpells.FindByName(s.Name).ResearchCost != want-200 {
				t.Fatal("missing library discount", who.SpellOfMasteryCost)
			}
			if who.ResearchingSpell.ResearchCost != want-100 || who.ResearchCandidateSpells.FindByName(s.Name).ResearchCost != want-100 || who.ResearchProgress != 123 || who.ComputeEffectiveSpellCost(s, true) != price {
				t.Fatalf("wrong mastery research or casting cost %v %v", who.ResearchingSpell, who.ComputeEffectiveSpellCost(s, true))
			}
		}
		if all.FindByName(s.Name).ResearchCost != 60000 {
			t.Fatal("shared catalog changed")
		}
	}
}

func TestMasteryTowerRewardDuringResearch(t *testing.T) {
	// Native games before the study price was saved separately.
	const name = "Spell of Mastery"
	var catalog spellbook.Spells
	catalog.AddSpell(spellbook.Spell{Name: name, Magic: data.ArcaneMagic, ResearchCost: 60000})
	reward := spellbook.Spell{Name: "Awareness", Magic: data.ArcaneMagic, ResearchCost: 700}
	catalog.AddSpell(reward)
	old := SerializedPlayer{
		SpellOfMasteryCost: 52545, ResearchingSpell: name, ResearchProgress: 206,
		ResearchPoolSpells: []string{name, reward.Name}, ResearchCandidateSpells: []string{name, reward.Name},
	}
	p, _, _ := ReconstructPlayer(&old, nil, catalog, nil, nil)
	if p.ResearchingSpell.ResearchCost != 52545 || SerializePlayer(p).MasteryStudyCost != 0 {
		t.Fatal("legacy price lost", p.ResearchingSpell)
	}
	p.LearnSpell(reward)
	save := SerializePlayer(p)
	reloaded, _, _ := ReconstructPlayer(&save, nil, catalog, nil, nil)
	for _, who := range []*Player{p, reloaded} {
		if who.SpellOfMasteryCost != 52195 || who.ResearchingSpell.ResearchCost-who.ResearchProgress != 52339 {
			t.Fatal(who.SpellOfMasteryCost, who.ResearchingSpell, who.ResearchProgress)
		}
		if who.ResearchCandidateSpells.FindByName(name).ResearchCost != 52545 || who.ResearchCandidateSpells.HasSpell(reward) {
			t.Fatal("wrong spellbook after treasure", who.ResearchCandidateSpells)
		}
		who.LearnSpell(who.ResearchingSpell)
		if who.ResearchingSpell.Valid() || who.ResearchProgress != 0 || SerializePlayer(who).MasteryStudyCost != 0 {
			t.Fatal("study survived completion")
		}
	}
}

func TestOpeningRealmsAfterReload(t *testing.T) {
	// Legacy native saves can only establish the pair on their first load.
	old := SerializedPlayer{Wizard: SerializedWizard{Books: []data.WizardBook{
		{Magic: data.LifeMagic, Count: 3},
		{Magic: data.ChaosMagic, Count: 4},
		{Magic: data.NatureMagic, Count: 3},
	}}}
	p, _, _ := ReconstructPlayer(&old, nil, spellbook.Spells{}, nil, nil)
	want := [2]data.MagicType{data.ChaosMagic, data.NatureMagic}
	if p.OpeningRealms != want {
		t.Fatal("legacy realm order", p.OpeningRealms)
	}
	p.Wizard.AddMagicLevel(data.NatureMagic, 1)
	saved := SerializePlayer(p)
	r, _, _ := ReconstructPlayer(&saved, nil, spellbook.Spells{}, nil, nil)
	if r.OpeningRealms != want || r.Wizard.MagicLevel(data.NatureMagic) != 4 {
		t.Fatal("lost original preferences or new books", r.OpeningRealms, r.Wizard.Books)
	}
	// The 1.31 Nature-first quirk only applies to a fresh evaluation.
	if got := InitialRealms(r.Wizard); got != [2]data.MagicType{data.NatureMagic, data.NatureMagic} {
		t.Fatal("unexpected Nature tie break", got)
	}
}
