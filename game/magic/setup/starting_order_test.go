package setup

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestDefaultSpellsAndManualChoice(t *testing.T) {
	for _, file := range []string{"START131.DAT", "magic.exe"} {
		c := lbx.MakeLbxCache(fstest.MapFS{file: &fstest.MapFile{Data: make([]byte, 130)}})
		if ReadStartingOrder(c) != nil {
			t.Fatal("accepted wrong edition", file)
		}
	}
	w := WizardCustom{}
	w.SetMagicLevel(data.LifeMagic, 3)
	var all spellbook.Spells
	for i, name := range []string{"A", "B", "C", "D"} {
		all.AddSpell(spellbook.Spell{Name: name, Index: i + 1, Magic: data.LifeMagic, Rarity: spellbook.SpellRarityCommon})
	}
	order := StartingOrder{4, 3, 2, 1}
	got := order.StartingSpells(&w, all)
	if !slices.Equal(got.Spells, []spellbook.Spell{all.Spells[3], all.Spells[2]}) {
		t.Fatalf("wrong preferences %v", got.Spells)
	}
	w.StartingSpells.AddSpell(all.Spells[0])
	info := MakeChooseSpellInfo(all, data.LifeMagic, 3)
	info.order = order
	w.hdSchoolDefaults(data.LifeMagic, info)
	if !slices.Equal(w.StartingSpells.Spells, []spellbook.Spell{all.Spells[0], all.Spells[3]}) {
		t.Fatal("replaced manual picks")
	}
}

func TestClassicStartingOrder(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("optional Classic installation")
	}
	cache := lbx.CacheFromPath(path)
	order := ReadStartingOrder(cache)
	if len(order) == 0 {
		if _, err := os.Stat(path + "/MAGIC.EXE"); os.IsNotExist(err) {
			t.Skip("archive-only installation")
		}
		t.Fatal("missing 1.31 ordering")
	}
	all, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		row := order[i*13 : i*13+13]
		w := WizardCustom{}
		for n := 1; n <= 11; n++ {
			w.SetMagicLevel(all.FindById(row[0]).Magic, n)
			picks := order.StartingSpells(&w, all)
			want := n - 1
			if n == 11 {
				want = 13
			}
			if len(picks.Spells) != want {
				t.Fatalf("realm %d books %d, got %d spells", i, n, len(picks.Spells))
			}
			for _, id := range row[:want] {
				if !picks.HasSpell(all.FindById(id)) {
					t.Fatalf("realm %d books %d missing preferred spell", i, n)
				}
			}
		}
	}
}

func TestFamiliarRealm(t *testing.T) {
	var w WizardCustom
	if w.FamiliarRealm() != data.NatureMagic {
		t.Fatal("wrong default familiar")
	}
	for _, m := range []data.MagicType{data.DeathMagic, data.LifeMagic, data.ChaosMagic, data.SorceryMagic, data.NatureMagic} {
		w.SetMagicLevel(m, 2)
		if w.FamiliarRealm() != m {
			t.Fatalf("wrong tie order for %v", m)
		}
	}
	w.SetMagicLevel(data.SorceryMagic, 3)
	if w.FamiliarRealm() != data.SorceryMagic {
		t.Fatal("did not use dominant school")
	}
}
