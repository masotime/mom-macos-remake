package setup

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestBannerShader(t *testing.T) {
	shader, err := ebiten.NewShader(bannerSource)
	if err != nil {
		t.Fatal(err)
	}
	shader.Deallocate()
}

func TestChoiceBounds(t *testing.T) {
	check := func(name string, boxes []image.Rectangle) {
		t.Helper()
		for i, r := range boxes {
			if r.Empty() || !r.In(image.Rect(0, 0, 320, 200)) {
				t.Errorf("%s %d outside canvas: %v", name, i, r)
			}
			for j, old := range boxes[:i] {
				if r.Overlaps(old) {
					t.Errorf("%s %d overlaps %d: %v and %v", name, i, j, r, old)
				}
			}
		}
	}
	common, advanced := []image.Rectangle{leftBack, nextBox}, []image.Rectangle{leftBack, nextBox}
	for i := range 10 {
		common = append(common, spellRect(i, false, false))
		advanced = append(advanced, spellRect(i, false, true), spellRect(i, true, true))
	}
	check("common", common)
	check("advanced", advanced)
	shelves := []image.Rectangle{leftBack, nextBox}
	for i := range 18 {
		shelves = append(shelves, retortRect(i))
	}
	for i := range 5 {
		shelves = append(shelves, image.Rect(122, shelfTop(i), 310, shelfTop(i)+15))
	}
	check("books", shelves)
	races := []image.Rectangle{leftBack}
	for i := range data.ArcanianRaces() {
		races = append(races, raceRect(i, false))
	}
	for i := range data.MyrranRaces() {
		races = append(races, raceRect(i, true))
	}
	check("races", races)
	empty := raceRect(len(data.MyrranRaces()), true)
	for _, r := range races {
		if r.Overlaps(empty) {
			t.Fatalf("unexpected selection below Myrror: %v", r)
		}
	}
	flags := []image.Rectangle{leftBack}
	for i := range 5 {
		flags = append(flags, bannerRect(i))
	}
	check("flags", flags)
}

func TestSchoolDefaultsKeepManualChoices(t *testing.T) {
	var all spellbook.Spells
	for _, r := range []spellbook.SpellRarity{spellbook.SpellRarityCommon, spellbook.SpellRarityUncommon, spellbook.SpellRarityRare} {
		for i := range 10 {
			all.AddSpell(spellbook.Spell{Name: fmt.Sprintf("%d-%d", r, i), Magic: data.LifeMagic, Rarity: r})
		}
	}
	other := spellbook.Spell{Name: "Nature", Magic: data.NatureMagic, Rarity: spellbook.SpellRarityCommon}
	var w WizardCustom
	w.StartingSpells.AddSpell(other)
	choose := func(n int) {
		w.SetMagicLevel(data.LifeMagic, n)
		w.hdSchoolDefaults(data.LifeMagic, MakeChooseSpellInfo(all, data.LifeMagic, n))
		if !w.StartingSpells.HasSpell(other) {
			t.Fatal("unrelated spell lost")
		}
	}
	// Match the backtracking session with six explicitly chosen commons.
	for _, s := range all.Spells[4:10] {
		w.StartingSpells.AddSpell(s)
	}
	choose(7)
	if w.StartingSpells.HasSpell(all.Spells[0]) {
		t.Fatal("unexpected spell after Back")
	}
	for _, s := range all.Spells[4:10] {
		if !w.StartingSpells.HasSpell(s) {
			t.Fatalf("lost %s", s.Name)
		}
	}
	choose(9)
	for _, s := range all.Spells[4:10] {
		if !w.StartingSpells.HasSpell(s) {
			t.Fatalf("lost %s when increasing book count", s.Name)
		}
	}
	choose(11)
	got := w.StartingSpells.GetSpellsByMagic(data.LifeMagic)
	if len(got.Spells) != 13 || len(got.GetSpellsByRarity(spellbook.SpellRarityUncommon).Spells) != 2 || len(got.GetSpellsByRarity(spellbook.SpellRarityRare).Spells) != 1 {
		t.Fatal("expected ten common, two uncommon, and one rare spell")
	}
	choose(11)
	for _, s := range got.Spells {
		if !w.StartingSpells.HasSpell(s) {
			t.Fatalf("lost advanced choice %s", s.Name)
		}
	}
	choose(10)
	got = w.StartingSpells.GetSpellsByMagic(data.LifeMagic)
	if len(got.Spells) != 9 || len(got.GetSpellsByRarity(spellbook.SpellRarityCommon).Spells) != 9 {
		t.Fatal("stale or missing spell after changing level")
	}
	choose(0)
	if len(w.StartingSpells.Spells) != 1 {
		t.Fatal("stale choices after removing all Life books")
	}
}

func TestLimitWizardName(t *testing.T) {
	for _, name := range []string{strings.Repeat("é", MaxNameLength), strings.Repeat("x", MaxNameLength-1) + "月"} {
		if got := limitWizardName(name + "x"); got != name {
			t.Fatalf("name cut mid-rune: %q", got)
		}
	}
	if got := limitWizardName("Béa"); got != "Béa" {
		t.Fatal(got)
	}
}

func TestPortraitShader(t *testing.T) {
	shader, err := ebiten.NewShader(portraitSource)
	if err != nil {
		t.Fatal(err)
	}
	shader.Deallocate()
}

func TestChoosePortrait(t *testing.T) {
	s := &NewWizardScreen{WizardSlots: DefaultWizardSlots()}
	s.choosePortrait(10)
	if s.CustomWizard.Name != "Horus" || s.portraitIndex() != 10 {
		t.Fatalf("wrong initial portrait: %+v", s.CustomWizard)
	}
	s.choosePortrait(9)
	if s.CustomWizard.Name != "Freya" || s.CustomWizard.Base != data.WizardFreya {
		t.Fatal("changing an untouched default should change its name")
	}
	w := &s.CustomWizard
	w.Name = "Melisande"
	w.SetMagicLevel(data.NatureMagic, 8)
	w.Retorts = []data.Retort{data.RetortMyrran}
	w.StartingSpells.AddSpell(spellbook.Spell{Name: "Sprites", Magic: data.NatureMagic})
	s.choosePortrait(1)
	if s.portraitIndex() != 1 || w.Name != "Melisande" || w.MagicLevel(data.NatureMagic) != 8 ||
		!w.RetortEnabled(data.RetortMyrran) || len(w.StartingSpells.Spells) != 1 {
		t.Fatalf("changed the draft while switching portraits: %+v", *w)
	}
}

func TestShelfHelp(t *testing.T) {
	s := &NewWizardScreen{}
	for _, tt := range []struct {
		n                     int
		picks, library, bonus string
	}{
		{0, "No Death books", "Ten books", ""},
		{1, "No starting spells", "4 spells", ""},
		{2, "1 common starting spell", "8 spells", ""},
		{7, "6 common starting spells", "29 spells", ""},
		{8, "7 common starting spells", "33 spells", "10%"},
		{10, "9 common starting spells", "All 40 spells", "30%"},
		{11, "2 uncommon spells and 1 rare spell", "All 40 spells", "40%"},
	} {
		s.CustomWizard.SetMagicLevel(data.DeathMagic, tt.n)
		e := s.shelfHelp(data.DeathMagic)
		if !strings.Contains(e.Headline+e.Text, tt.picks) || !strings.Contains(e.Text, tt.library) || !strings.Contains(e.Text, tt.bonus) {
			t.Error(tt, e)
		}
	}
	s.CustomWizard.SetMagicLevel(data.DeathMagic, 0)
	s.CustomWizard.SetMagicLevel(data.NatureMagic, 8)
	s.CustomWizard.Retorts = []data.Retort{data.RetortNatureMastery, data.RetortConjurer}
	e := s.shelfHelp(data.NatureMagic)
	for _, expected := range []string{"discount 25%", "bonus 25%", "50% less", "50% more"} {
		if !strings.Contains(e.Text, expected) {
			t.Error(e, expected)
		}
	}
	if s.CustomWizard.TotalBooks() != 8 || len(s.CustomWizard.StartingSpells.Spells) > 0 {
		t.Fatal("help modified the wizard")
	}
}
