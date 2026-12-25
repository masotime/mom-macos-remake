package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
	"os"
	"slices"
	"testing"
)

func TestRivalRosters(t *testing.T) {
	stock := map[data.WizardBase]setup.WizardSlot{}
	for _, slot := range setup.DefaultWizardSlots() {
		if slot.Name != "Custom" {
			stock[slot.Base] = slot
		}
	}
	for d, budget := range []int{11, 11, 11, 13, 14, 15} {
		difficulty := data.DifficultySetting(d)
		changed := false
		for i := range 1000 {
			human := setup.WizardCustom{Base: data.WizardBase(i % 14), Banner: data.BannerType(i % 5)}
			count := 1 + i%4
			rivals := opponentRoster(human, count, difficulty)
			if len(rivals) != count {
				t.Fatalf("%d: missing rivals", d)
			}
			flags := map[data.BannerType]bool{human.Banner: true, data.BannerBrown: true}
			faces := map[data.WizardBase]bool{human.Base: true}
			myrrans := 0
			for _, w := range rivals {
				if flags[w.Banner] || faces[w.Base] {
					t.Fatal("duplicate", w)
				}
				flags[w.Banner], faces[w.Base] = true, true
				cost := profileCost(&w)
				if cost != budget && !(budget == 11 && w.Base == data.WizardLoPan && cost == 12) {
					t.Fatalf("difficulty %d, cost %d for %v", d, cost, w)
				}
				if w.TotalBooks() > 12 || w.MagicLevel(data.LifeMagic)*w.MagicLevel(data.DeathMagic) != 0 {
					t.Fatal("book or retort limits", w)
				}
				for i, r := range w.Retorts {
					if !slices.Contains(classicRetorts[:], r) || slices.Contains(w.Retorts[:i], r) {
						t.Fatal("invalid or repeated retort", w)
					}
				}
				for _, book := range w.Books {
					if book.Count < 1 || book.Count > 11 {
						t.Fatal("invalid realm", w)
					}
				}
				if !slices.Equal(w.Books, stock[w.Base].Books) {
					changed = true
				}
				if w.RetortEnabled(data.RetortMyrran) {
					myrrans++
					if !slices.Contains(data.MyrranRaces(), w.Race) {
						t.Fatal("race on Myrror", w.Race)
					}
				} else {
					if !slices.Contains(data.ArcanianRaces(), w.Race) {
						t.Fatal("race on Arcanus", w.Race)
					}
					if d > 2 && !slices.Contains([]data.Race{data.RaceHighMen, data.RaceHighElf, data.RaceKlackon, data.RaceHalfling, data.RaceNomad}, w.Race) {
						t.Fatal("hard Arcanus race", w.Race)
					}
				}
			}
			if d > 2 && count >= 3 && (myrrans == 0 || myrrans > 2) {
				t.Fatal("Myrrans", myrrans)
			}
		}
		if changed != (d >= 2) {
			t.Fatal("unexpected profile variation", difficulty)
		}
	}
}

func TestRivalTraits(t *testing.T) {
	w := setup.WizardCustom{Retorts: []data.Retort{data.RetortAlchemy, data.RetortSageMaster}}
	w.SetMagicLevel(data.SorceryMagic, 1)
	w.SetMagicLevel(data.NatureMagic, 4)
	replaceTrait(&w, 0, 5)
	replaceTrait(&w, 1, 4)
	replaceTrait(&w, 2, 3)
	if !slices.Equal(w.Retorts, []data.Retort{data.RetortSageMaster}) || w.MagicLevel(data.SorceryMagic) != 1 || w.MagicLevel(data.NatureMagic) != 3 {
		t.Fatal(w)
	}
	replaceTrait(&w, 7, 5)
	if len(w.Retorts) != 0 {
		t.Fatal("retort index order")
	}
	w.SetMagicLevel(data.ChaosMagic, 4)
	w.SetMagicLevel(data.NatureMagic, 4)
	unexpected := func(int) int {
		t.Fatal("random banner despite preference")
		return 0
	}
	if opponentBanner(&w, data.AllBanners(), unexpected) != data.BannerGreen || opponentBanner(&w, []data.BannerType{data.BannerRed, data.BannerBlue}, unexpected) != data.BannerRed {
		t.Fatal("banner priorities")
	}
}

func TestRivalSummons(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("optional Classic spell catalog")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []data.MagicType{data.LifeMagic, data.NatureMagic, data.DeathMagic, data.ChaosMagic, data.SorceryMagic} {
		p := player.Player{}
		p.Wizard.SetMagicLevel(m, 1)
		addRivalSummons(&p, all, data.DifficultyAverage)
		if len(p.KnownSpells.Spells) != 1 || len(p.ResearchPoolSpells.Spells) != 1 || p.KnownSpells.Spells[0].Magic != m {
			t.Fatalf("common summon for %s", m)
		}
		addRivalSummons(&p, all, data.DifficultyHard)
		if len(p.KnownSpells.Spells) != 1 || len(p.ResearchPoolSpells.Spells) != 2 || p.ResearchPoolSpells.Spells[1].Magic != m {
			t.Fatalf("summon research for %s", m)
		}
		p.ResearchPoolSpells = spellbook.Spells{}
		p.ResearchPoolSpells.AddSpell(all.FindByName("Basilisk"))
		p.ResearchPoolSpells.AddSpell(all.FindByName("Path Finding"))
		addRivalSummons(&p, all, data.DifficultyHard)
		if len(p.ResearchPoolSpells.Spells) != 3 {
			t.Fatal("ignored 1.31 Nature test", m)
		}
	}
}

func TestClassicRivalDraws(t *testing.T) {
	slots := setup.DefaultWizardSlots()
	rolls := []int{0, 4, 4, 13, 0, 1}
	rivals := rivalPortraits(slots[:14], data.WizardMerlin, 3, func(n int) int {
		if n != 14 || len(rolls) == 0 {
			t.Fatalf("portrait die %d, rolls %v", n, rolls)
		}
		v := rolls[0]
		rolls = rolls[1:]
		return v
	})
	if len(rolls) != 0 || rivals[0].Base != data.WizardJafar || rivals[1].Base != data.WizardKali || rivals[2].Base != data.WizardRaven {
		t.Fatalf("repeats accepted or incorrect order %v", rivals)
	}

	// One Nature and two Sorcery books. The random mastery field selects
	// an eligible realm using book counts, even below human prerequisites.
	for index, want := range []data.Retort{data.RetortNatureMastery, data.RetortSorceryMastery, data.RetortSorceryMastery} {
		var w setup.WizardCustom
		w.SetMagicLevel(data.NatureMagic, 1)
		w.SetMagicLevel(data.SorceryMagic, 2)
		var sizes []int
		rollProfileRetort(&w, 1, func(n int) int {
			sizes = append(sizes, n)
			if n == 18 {
				return 2
			}
			return index
		})
		if !slices.Equal(sizes, []int{18, 3}) || !slices.Equal(w.Retorts, []data.Retort{want}) {
			t.Fatalf("index %d, rolls %v gave %v", index, sizes, w.Retorts)
		}
	}
}

func TestRivalBookConsolidation(t *testing.T) {
	for face, want := range []data.MagicType{data.DeathMagic, data.NatureMagic} {
		w := setup.WizardCustom{}
		w.SetMagicLevel(data.DeathMagic, 5)
		w.SetMagicLevel(data.NatureMagic, 4)
		consolidateBooks(&w, func(int) int { return face })
		if w.MagicLevel(want) != 9 || w.TotalBooks() != 9 {
			t.Fatalf("face %d gave %v", face+1, w.Books)
		}
	}
}

func TestRivalRetortLimit(t *testing.T) {
	// A high-difficulty rival can refill a build with more than the
	// six flags allowed on the human setup and treasure screens.
	w := setup.WizardCustom{Retorts: []data.Retort{
		data.RetortAlchemy, data.RetortSageMaster, data.RetortArchmage,
		data.RetortManaFocusing, data.RetortNodeMastery, data.RetortRunemaster,
	}}
	w.SetMagicLevel(data.SorceryMagic, 6)
	add := func(r data.Retort) {
		rollProfileRetort(&w, 15-profileCost(&w), func(n int) int {
			if n != len(classicRetorts) {
				t.Fatal("unexpected roll", n)
			}
			return slices.Index(classicRetorts[:], r)
		})
	}
	add(data.RetortWarlord)
	add(data.RetortWarlord)
	add(data.RetortFamous) // costs two with one pick left
	add(data.RetortArtificer)
	if len(w.Retorts) != 8 || !w.RetortEnabled(data.RetortWarlord) || !w.RetortEnabled(data.RetortArtificer) || w.RetortEnabled(data.RetortFamous) || profileCost(&w) != 15 {
		t.Fatal(w.Retorts, profileCost(&w))
	}
}
