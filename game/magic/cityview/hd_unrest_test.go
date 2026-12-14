package cityview

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestUnrestGarrisonHint(t *testing.T) {
	town := city.Unrest{Citizens: 5, TaxPercent: 30, RacePercent: 20, Guards: 1, Fantastic: 2}
	rows := unrestRows(town)
	if rows[0].rebels != 2 || rows[2].rebels != 0 || !strings.Contains(rows[2].detail, "2 fantastic") || !strings.HasPrefix(unrestHint(town), "One more") {
		t.Fatal(rows, unrestHint(town))
	}
	town.Guards++
	if unrestRows(town)[2].rebels != -1 || town.Rebels() != 1 || strings.HasPrefix(unrestHint(town), "One more") {
		t.Fatal(town)
	}
	town.Guards = 1
	town.Fantastic = 8
	if strings.HasPrefix(unrestHint(town), "One more") {
		t.Fatal("stack full")
	}
	town.Fantastic = 0
	town.TaxPercent = 75
	town.Pestilence = 2
	town.CursedLands = 1
	if strings.HasPrefix(unrestHint(town), "One more") {
		t.Fatal("would still be at population cap")
	}
}

func TestUnrestLineItems(t *testing.T) {
	town := city.Unrest{Citizens: 15, TaxPercent: 45, RacePercent: 20, FaminePercent: 25,
		Religious: 3, PowerBonus: 1, OtherBuildings: 3, CursedLands: 1, Pestilence: 2,
		DarkRituals: 1, GaiasBlessing: 2, JustCause: 1, Guards: 9}
	for _, effect := range []data.Enchantment{data.EnchantmentNone, data.EnchantmentGreatWasting, data.EnchantmentArmageddon} {
		town.Disaster = effect
		rows := unrestRows(town)
		total := 0
		for _, row := range rows {
			total += row.rebels
		}
		if len(rows) != 8 || total != town.Rebels() || rows[7].rebels != -4 {
			t.Fatal(effect, rows, total)
		}
	}
	town.StreamOfLife = true
	if rows := unrestRows(town); len(rows) != 1 || rows[0].rebels != 0 || town.Rebels() != 0 {
		t.Fatal(rows)
	}
}
