package unitview

import (
	"os"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestAllRanksAndEffects(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	cache := lbx.MakeLbxCache(os.DirFS(path))
	topics, err := help.ReadHelpFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[*ebiten.Image]string{}
	check := func(level units.ExperienceData, idx int) {
		rows := rankHelp(&topics, level)
		pic := rankArt(level)
		if len(rows) == 0 || rows[0] != topics.Entries[idx] || ui.HelpPicture(rows[0]) != pic {
			t.Errorf("rank mismatch %d %s", idx, level.Name())
		}
		if pic == nil || pic == skin.Badge(skin.Staff) || seen[pic] != "" {
			t.Errorf("rank %s shares art with %v", level.Name(), seen[pic])
		}
		seen[pic] = level.Name()
	}
	for l := units.ExperienceRecruit; l <= units.ExperienceChampionNormal; l++ {
		check(&l, 527+int(l))
	}
	for l := units.ExperienceHero; l <= units.ExperienceDemiGod; l++ {
		check(&l, 533+int(l))
	}
	for e := data.UnitEnchantmentNone + 1; e <= data.UnitCurseWeb; e++ {
		rows := effectHelp(&topics, e)
		pic := skin.UnitEffect(e)
		if len(rows) == 0 || pic == nil || pic == skin.Badge(skin.Staff) || ui.HelpPicture(rows[0]) != pic {
			t.Errorf("effect %v %s does not match %s %d", int(e), e.Name(), e.LbxFile(), e.LbxIndex())
		}
	}
	checkCard := func(u UnitView) {
		rows := cardEntries(u, false, &topics)
		want := len(u.GetAbilities()) + len(u.GetEnchantments()) + len(u.GetArtifactSlots())
		if u.GetRawUnit().Race != data.RaceFantastic {
			want++
		}
		if u.IsUndead() {
			want++
		}
		if len(rows) != want {
			t.Errorf("%s got %d of %d abilities", u.GetName(), len(rows), want)
		}
		for _, r := range rows {
			if len(r.topics) == 0 || r.art == nil || r.art == skin.Badge(skin.Staff) {
				t.Errorf("%s lacks help or artwork for %s", u.GetName(), r.name)
			}
			if strings.HasPrefix(r.name, "Empty") && len(r.topics) > 0 && ui.HelpPicture(r.topics[0]) != r.art {
				t.Errorf("%s wrong empty slot image for %s", u.GetName(), r.name)
			}
		}
	}
	for _, u := range units.AllUnits {
		if u.Race != data.RaceHero {
			checkCard(units.MakeOverworldUnit(u, 0, 0, data.PlaneArcanus))
		}
	}
	for _, undead := range []bool{true, false} {
		u := units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 0, data.PlaneArcanus)
		u.Experience = 60
		if undead {
			u.SetUndead()
			checkCard(u)
			before := len(cardEntries(u, false, &topics))
			u.AddEnchantment(data.UnitEnchantmentBlackChannels)
			if len(cardEntries(u, false, &topics)) != before+4 {
				t.Fatal("expected Black Channels and three additional immunities")
			}
		} else {
			u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
		}
		checkCard(u)
		if rows := cardEntries(u, false, &topics); len(rows) == 0 || !strings.Contains(rows[0].name, "60 XP") {
			t.Errorf("missing rank after transformation, undead %v", undead)
		}
	}
	for typ := hero.HeroTorin; typ < hero.HeroNone; typ++ {
		checkCard(hero.MakeHeroSimple(typ))
	}
}

func TestCardPager(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	cache := lbx.MakeLbxCache(os.DirFS(path))
	u := units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 0, data.PlaneArcanus)
	for i := data.UnitEnchantmentNone + 1; i <= data.UnitEnchantmentWindWalking; i++ {
		u.AddEnchantment(i)
	}
	group := ui.MakeGroup()
	images := util.MakeImageCache(cache)
	fade := group.MakeFadeIn(7)
	elements := hdAbilities(group, cache, &images, u, 40, 114, 1, &fade, false, 0, true)
	group.AddElements(elements)
	if len(elements) != 6 {
		t.Fatal("missing controls")
	}
	for i := range 14 {
		button := elements[5]
		if i > 9 {
			button = elements[4]
		}
		button.LeftClick(button)
		button.LeftClickRelease(button)
		row := elements[0]
		if i%2 == 0 {
			row.Inside(row, 2, 5)
			row.LeftClick(row)
		} else {
			row.RightClick(row)
		}
		if len(group.Elements[2]) != 1 {
			t.Fatalf("help missing on pass %d", i)
		}
		group.RemoveElement(group.Elements[2][0])
	}
}

func TestEnchantmentHelpAndRemovalAreSeparate(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	cache := lbx.MakeLbxCache(os.DirFS(path))
	u := units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
	u.AddEnchantment(data.UnitEnchantmentGuardianWind)
	group := ui.MakeGroup()
	images := util.MakeImageCache(cache)
	fade := group.MakeFadeIn(7)
	rows := hdAbilities(group, cache, &images, u, 40, 114, 1, &fade, true, 0, true)
	group.AddElements(rows)
	e := rows[len(u.GetAbilities())]
	e.Inside(e, 5, 5)
	e.LeftClick(e)
	if len(group.Elements[2]) != 1 || len(u.GetEnchantments()) != 1 {
		t.Fatal("left-click must show help without removing the spell")
	}
	group.RemoveElement(group.Elements[2][0])
	e.Inside(e, e.Rect.Dx()-5, 5)
	e.LeftClick(e)
	if len(group.Elements[2]) < 2 || len(u.GetEnchantments()) != 1 {
		t.Fatal("Remove must ask for confirmation")
	}
}
