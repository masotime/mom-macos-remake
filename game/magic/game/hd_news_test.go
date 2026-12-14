package game

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func TestNewsArtCoverage(t *testing.T) {
	seen := make(map[*ebiten.Image]string)
	check := func(label string, key skin.NewsScene) {
		art := skin.NewsArt(key)
		if art == nil || art.Bounds().Dx() < 500 || art.Bounds().Dy() < 500 {
			t.Fatalf("%s missing HD art for scene %d", label, key)
		}
		if earlier, ok := seen[art]; ok {
			t.Errorf("%s shares %s", label, earlier)
		}
		seen[art] = label
	}
	for _, e := range AllRandomEvents() {
		ill, ok := eventIllustrations[e]
		if !ok || ill.title == "" {
			t.Fatalf("missing event %d", e)
		}
		check(ill.title, ill.panel)
		switch e {
		case RandomEventBadMoon, RandomEventGoodMoon, RandomEventConjunctionChaos, RandomEventConjunctionNature, RandomEventConjunctionSorcery, RandomEventManaShort, RandomEventPlague, RandomEventPopulationBoom:
			check(ill.title+" ends", ill.ending)
		default:
			if ill.ending != skin.NewsNone {
				t.Errorf("instant event with ending %s", ill.title)
			}
		}
	}
	check("treasure", skin.NewsTreasure)
	check("empty", skin.NewsEmpty)
	check("courier", skin.NewsCourier)
	check("report", skin.NewsReport)
	if len(seen) != 30 {
		t.Errorf("review coverage of %d news pictures", len(seen))
	}
}

func TestGreatMeteorPopulationUnits(t *testing.T) {
	for _, tc := range []struct {
		citizens, units, buildings int
		want                       string
	}{
		{13, 0, 15, "13,000 residents, 0 units and 15 buildings"},
		{1, 1, 1, "1,000 residents, 1 unit and 1 building."},
		{0, 0, 0, "No lives or buildings were lost."},
	} {
		news := MakeGreatMeteorEvent(1164, "Oxenaak", tc.citizens, tc.units, tc.buildings)
		if !strings.Contains(news.Message, tc.want) {
			t.Error(news.Message)
		}
	}
}

func TestMineDepletionKeepsMineralName(t *testing.T) {
	world := maplib.Map{ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
	world.SetBonus(35, 51, data.BonusMithrilOre)
	notice := MakeDepletionEvent(1174, world.RemoveBonus(35, 51), "Liverpool")
	if !strings.Contains(notice.Message, "Mithril Ore") || world.GetBonusTile(35, 51) != data.BonusNone {
		t.Error(notice.Message)
	}
	if world.RemoveBonus(35, 51) != data.BonusNone {
		t.Fatal("removed the same mineral twice")
	}
}
