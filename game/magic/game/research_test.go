package game

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func newResearchModel(all spellbook.Spells) *GameModel {
	return &GameModel{allSpells: all, Plane: data.PlaneArcanus, ArcanusMap: &maplib.Map{Map: terrain.MakeMap(4, 4)}}
}

// Exercise the actual player, treasure and save paths without needing LBX files.
func researchGame(books int) (*Game, *player.Player) {
	var all spellbook.Spells
	for _, m := range []data.MagicType{data.NatureMagic, data.LifeMagic} {
		for r := spellbook.SpellRarityCommon; r <= spellbook.SpellRarityVeryRare; r++ {
			for i := range 10 {
				all.AddSpell(spellbook.Spell{Name: fmt.Sprintf("%s %s %d", m, r, i), Magic: m, Rarity: r})
			}
		}
	}
	for _, name := range []string{"Magic Spirit", "Spell of Return"} {
		all.AddSpell(spellbook.Spell{Name: name, Magic: data.ArcaneMagic})
	}
	model := newResearchModel(all)
	w := setup.WizardCustom{Books: []data.WizardBook{{Magic: data.NatureMagic, Count: books}}}
	w.StartingSpells = setup.GetStartingSpells(&w, all)
	return &Game{Model: model}, model.AddPlayer(w, true)
}

// Check the spells actually offered for research, including the last few
// very rares after all lower-rarity offers have been taken.
func TestTenBookResearchOffers(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for retail wizard spells")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.MakeLbxCache(os.DirFS(path)))
	if err != nil {
		t.Fatal(err)
	}
	for realm := data.LifeMagic; realm <= data.ChaosMagic; realm++ {
		t.Run(realm.String(), func(t *testing.T) {
			w := setup.WizardCustom{Books: []data.WizardBook{{Magic: realm, Count: 10}}, Retorts: []data.Retort{data.RetortArchmage}}
			w.StartingSpells = setup.GetStartingSpells(&w, all)
			w.StartingResearch.FillResearchPool(all, w.StartingSpells, w.Books)
			p := newResearchModel(all).AddPlayer(w, true)
			if len(p.KnownSpells.GetSpellsByMagic(realm).Spells) != 9 {
				t.Fatal("expected nine starting spells")
			}
			learned := 0
			for len(p.ResearchCandidateSpells.Spells) > 0 {
				sp := p.ResearchCandidateSpells.Spells[0]
				if p.KnownSpells.HasSpell(sp) {
					t.Fatalf("duplicate offer for %s", sp.Name)
				}
				if sp.Magic == realm {
					learned++
				}
				p.LearnSpell(sp)
			}
			if learned != 31 {
				t.Fatalf("learned %d further spells, want 31", learned)
			}
			for _, sp := range all.GetSpellsByMagic(realm).Spells {
				if !p.KnownSpells.HasSpell(sp) {
					t.Fatalf("never offered %s", sp.Name)
				}
			}
		})
	}
}

func TestStartingAndFoundBooks(t *testing.T) {
	for _, c := range []struct{ start, found, known, accessible int }{
		{9, 0, 8, 36}, {10, 0, 9, 40}, {11, 0, 13, 40},
		{1, 1, 0, 9}, {1, 9, 0, 39}, {2, 8, 1, 38},
		{9, 1, 8, 38}, {8, 2, 7, 38}, {10, 1, 9, 40},
	} {
		t.Run(fmt.Sprintf("%d+%d", c.start, c.found), func(t *testing.T) {
			game, p := researchGame(c.start)
			before := p.ResearchPoolSpells.Copy()
			award := func(realm data.MagicType, count int) {
				game.ApplyTreasure(nil, p, Treasure{Treasures: []TreasureItem{&TreasureSpellbook{Magic: realm, Count: count}}})
			}
			if c.found > 0 {
				award(data.NatureMagic, c.found)
			}
			// A different realm must not silently top up an earned tenth book.
			award(data.LifeMagic, 1)
			for _, sp := range before.Spells {
				if !p.ResearchPoolSpells.HasSpell(sp) {
					t.Fatalf("lost %s", sp.Name)
				}
			}
			check := func(w *player.Player) {
				t.Helper()
				known := w.KnownSpells.GetSpellsByMagic(data.NatureMagic)
				total := w.ResearchPoolSpells.GetSpellsByMagic(data.NatureMagic)
				if len(known.Spells) != c.known || len(total.Spells) != c.accessible {
					t.Fatalf("got %d known and %d accessible, want %d and %d", len(known.Spells), len(total.Spells), c.known, c.accessible)
				}
			}
			check(p)
			saved := player.SerializePlayer(p)
			restored, _, _ := player.ReconstructPlayer(&saved, game.Model, game.Model.allSpells, nil, game.Model)
			check(restored)
		})
	}
}

func TestOldTenBookCampaign(t *testing.T) {
	for _, missing := range []int{1, 2} {
		t.Run(fmt.Sprintf("missing_%d", missing), func(t *testing.T) {
			game, p := researchGame(10)
			all := game.Model.allSpells
			// Reproduce the old library, with a full set of active research choices.
			veryRare := all.GetSpellsByMagic(data.NatureMagic).GetSpellsByRarity(spellbook.SpellRarityVeryRare)
			p.ResearchPoolSpells.RemoveSpells(veryRare.Sub(0, missing))
			p.ResearchCandidateSpells = spellbook.Spells{}
			p.UpdateResearchCandidates()
			p.KnownSpells.AddSpell(all.FindByName("Nature Rare 1"))
			p.ResearchingSpell = p.ResearchCandidateSpells.Spells[0]
			p.ResearchProgress = 17
			for range 2 {
				saved := player.SerializePlayer(p)
				loaded, _, _ := player.ReconstructPlayer(&saved, game.Model, all, nil, game.Model)
				if !slices.Equal(loaded.KnownSpells.Spells, p.KnownSpells.Spells) ||
					!slices.Equal(loaded.ResearchCandidateSpells.Spells, p.ResearchCandidateSpells.Spells) ||
					loaded.ResearchProgress != 17 || loaded.ResearchingSpell != p.ResearchingSpell {
					t.Fatal("restoring the missing spells disturbed existing research")
				}
				if got := len(loaded.ResearchPoolSpells.GetSpellsByMagic(data.NatureMagic).Spells); got != 40 {
					t.Fatalf("got %d accessible spells after loading, want 40", got)
				}
				p = loaded
			}
		})
	}
}

func TestExhaustedTenBookLibrary(t *testing.T) {
	// Both players have ten books, have learned all 38 spells in the
	// old pool, and have no active offers. Only the first started with ten.
	for _, start := range []int{10, 9} {
		game, p := researchGame(start)
		all := game.Model.allSpells
		want := 0
		if start == 10 {
			veryRare := all.GetSpellsByMagic(data.NatureMagic).GetSpellsByRarity(spellbook.SpellRarityVeryRare)
			p.ResearchPoolSpells.RemoveSpells(veryRare.Sub(0, 2))
			want = 2
		} else {
			game.ApplyTreasure(nil, p, Treasure{Treasures: []TreasureItem{&TreasureSpellbook{Magic: data.NatureMagic, Count: 1}}})
		}
		p.KnownSpells.AddAllSpells(p.ResearchPoolSpells)
		p.ResearchCandidateSpells = spellbook.Spells{}
		saved := player.SerializePlayer(p)
		loaded, _, _ := player.ReconstructPlayer(&saved, game.Model, all, nil, game.Model)
		if len(loaded.KnownSpells.GetSpellsByMagic(data.NatureMagic).Spells) != 38 ||
			len(loaded.ResearchCandidateSpells.Spells) != want {
			t.Fatalf("started with %d books, expected 38 known spells and %d new offers", start, want)
		}
		for _, sp := range loaded.ResearchCandidateSpells.Spells {
			if sp.Rarity != spellbook.SpellRarityVeryRare || p.KnownSpells.HasSpell(sp) {
				t.Fatalf("unexpected offer %s", sp.Name)
			}
		}
	}
}

func TestInitialWizardTraining(t *testing.T) {
	for _, tt := range []struct {
		books, skill, power, fame int
		retorts                   []data.Retort
	}{
		{0, 0, 0, 0, nil},
		{1, 2, 3, 0, nil},
		{4, 18, 57, 10, []data.Retort{data.RetortArchmage, data.RetortFamous}},
		{10, 30, 381, 0, []data.Retort{data.RetortArchmage}},
		{11, 22, 463, 0, nil},
	} {
		m := newResearchModel(spellbook.Spells{})
		p := m.AddPlayer(setup.WizardCustom{
			Books:   []data.WizardBook{{Magic: data.NatureMagic, Count: tt.books}},
			Retorts: tt.retorts,
		}, true)
		if p.ComputeCastingSkill() != tt.skill || p.CastingSkillPower != tt.power || p.Fame != tt.fame {
			t.Errorf("%d books: skill %d, training %d, fame %d", tt.books, p.ComputeCastingSkill(), p.CastingSkillPower, p.Fame)
		}
		if p.Mana != 0 || p.PowerDistribution != (player.PowerDistribution{Mana: 0.33, Research: 0.34, Skill: 0.33}) {
			t.Errorf("%d books: mana %d, allocation %+v", tt.books, p.Mana, p.PowerDistribution)
		}
	}
}
