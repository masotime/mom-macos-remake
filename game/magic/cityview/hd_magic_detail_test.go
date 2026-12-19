package cityview

import (
	"os"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestNightshadeRow(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.CatchmentProvider = oreTown{ore: data.BonusNightshade}
	l := cityMagicList{viewer: p.GetBanner()}
	for e := data.CityEnchantmentAltarOfBattle; e <= data.CityEnchantmentDarkRituals; e++ {
		c.AddEnchantment(e, p.GetBanner())
	}
	row := l.entries(c)[0]
	if row.plant == nil || row.controlledBy(l.viewer) || !strings.Contains(row.hint(), "100") || !strings.Contains(l.details(c, row)[0].Text, "Animist") {
		t.Fatal("active Nightshade must be visible, explained and independent of ownership")
	}
	c.Buildings.Remove(building.BuildingAnimistsGuild)
	row = l.entries(c)[0]
	if row.plant == nil || row.plant.Strength() != 0 || !strings.Contains(row.hint(), "Shrine") {
		t.Fatal("owner should see the missing prerequisite immediately")
	}
	l.viewer = data.BannerBrown
	if l.entries(c)[0].plant != nil {
		t.Fatal("inactive deposit exposed to rival")
	}
}

type citySpellTable struct {
	productionValley
	all spellbook.Spells
}

func (s citySpellTable) GetSpellByName(name string) spellbook.Spell { return s.all.FindByName(name) }

func TestTownEnchantmentArticles(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to check the installed spell descriptions")
	}
	cache := lbx.CacheFromPath(path)
	book, err := help.ReadHelpFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	spells, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.CityServices = citySpellTable{all: spells}
	c.Enchantments.Clear()
	for e := data.CityEnchantmentAltarOfBattle; e <= data.CityEnchantmentWallOfFire; e++ {
		c.AddEnchantment(e, p.GetBanner())
	}
	l := cityMagicList{viewer: p.GetBanner(), book: &book}
	rows := l.entries(c)
	if len(rows) != 25 {
		t.Fatalf("expected the 25 town enchantments, got %d", len(rows))
	}
	for _, r := range rows {
		a := l.details(c, r)[0]
		if a.Headline != r.label || len(a.Text) < 64 || a.RarityGems == 0 {
			t.Errorf("incomplete help for %s", r.label)
		}
		if r.spell.Enchantment.SpellName() == "Spell Ward" && !strings.Contains(a.Text, strings.TrimSuffix(r.label, " Ward")) {
			t.Errorf("missing realm for %s", r.label)
		}
		if r.spell.Enchantment == data.CityEnchantmentFamine {
			outpost := TownSnapshot(c)
			outpost.Outpost = true
			l.viewer = p.GetBanner()
			if !strings.Contains(l.details(outpost, r)[0].Text, "lose houses") || !outpost.HasEnchantment(r.spell.Enchantment) {
				t.Error("outpost preview must compare the house loss rolls without removing the curse")
			}
		}
		for _, own := range []bool{true, false} {
			l.viewer = p.GetBanner()
			want := 3 // modal, close and dismiss
			if !own {
				l.viewer = data.BannerBrown
				want = 2
			}
			l.group = ui.MakeGroup()
			l.inspect(c, r)
			list := l.group.Elements[1]
			if len(list) != want || list[0].Escape == nil {
				t.Fatalf("wrong choices for %s (own=%v)", r.label, own)
			}
			for _, button := range list[1:] {
				if !button.Rect.In(list[0].Rect) {
					t.Fatalf("%s action offscreen", r.label)
				}
			}
		}
	}
}
