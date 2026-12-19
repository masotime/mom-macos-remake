package cityview

import (
	"fmt"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func TestScoutRuler(t *testing.T) {
	viewer, owner := new(player.Player), new(player.Player)
	owner.Wizard.Banner = data.BannerBrown
	if ScoutOwner(viewer, owner, true) != "Neutral" || scoutTreaty(viewer, owner, true) != "Independent" || ScoutOwner(viewer, owner, false) != "" {
		t.Fatal("unseen town or neutral")
	}
	owner.Wizard.Banner = data.BannerRed
	owner.Wizard.Name = "Sera"
	if ScoutOwner(viewer, owner, true) != "Unknown wizard" || scoutRelation(viewer, owner, true) != nil || len(viewer.PlayerRelations) != 0 {
		t.Fatal("premature introduction")
	}
	r := new(player.Relationship)
	viewer.PlayerRelations = map[*player.Player]*player.Relationship{owner: r}
	for _, tc := range []struct {
		treaty data.TreatyType
		peace  int
		want   string
	}{
		{data.TreatyNone, 0, "Sera · No treaty"}, {data.TreatyPact, 0, "Sera · Pact"}, {data.TreatyWar, 0, "Sera · At war"}, {data.TreatyAlliance, 5, "Sera · Alliance"}, {data.TreatyNone, 7, "Sera · Peace (7)"},
	} {
		r.Treaty, r.PeaceCounter = tc.treaty, tc.peace
		if got := ScoutOwner(viewer, owner, true) + " · " + scoutTreaty(viewer, owner, true); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
		if scoutRelation(viewer, owner, true) != r || scoutRelation(viewer, owner, false) != nil || ScoutOwner(viewer, owner, false) != "" || scoutTreaty(viewer, owner, false) != "" {
			t.Fatal("revealed owner outside sight")
		}
	}
}

func TestAwarenessBannerDoesNotGrantScouting(t *testing.T) {
	viewer, owner := new(player.Player), new(player.Player)
	viewer.GlobalEnchantments = set.NewSet(data.EnchantmentAwareness)
	owner.Wizard.Name, owner.Wizard.Banner = "Kali", data.BannerRed
	if ScoutOwner(viewer, owner, false) != "Kali" || scoutTreaty(viewer, owner, false) != "" || len(viewer.PlayerRelations) != 0 {
		t.Fatal("Awareness should identify the ruler without creating relations")
	}
	owner.Wizard.Banner = data.BannerBrown
	if ScoutOwner(viewer, owner, false) != "Neutral" || scoutTreaty(viewer, owner, false) != "Independent" {
		t.Fatal("missed neutral takeover")
	}
	viewer.GlobalEnchantments.Clear()
	if ScoutOwner(viewer, owner, false) != "" {
		t.Fatal("banner after dispelling Awareness")
	}
}

func TestScoutOutpostGrowth(t *testing.T) {
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		c := &citylib.City{Name: "Willow", Outpost: true, Race: race}
		if c.String() != "Outpost of Willow" {
			t.Fatal(c.String())
		}
		base := BuildingNormalHouse1
		switch race.HouseType() {
		case data.HouseTypeTree:
			base = BuildingTreeHouse1
		case data.HouseTypeHut:
			base = BuildingHutHouse1
		}
		for n := 1; n <= 9; n++ {
			c.Population = n * 100
			if scoutPopulation(c, false) != "" || len(scoutBuildings(c, false)) != 0 {
				t.Fatal("outpost growth outside sight")
			}
			houses := scoutBuildings(c, true)
			if len(houses) != n || scoutPopulation(c, true) != fmt.Sprintf("%d / 1,000 residents", c.Population) {
				t.Fatalf("%v at %d residents: %d dwellings", race, c.Population, len(houses))
			}
			for _, h := range houses {
				if h.Building < base || h.Building > base+2 {
					t.Fatalf("%v: house %d", race, h.Building)
				}
			}
		}
		c.Outpost = false
		c.Population = 1000
		if c.String() != "Hamlet of Willow" || scoutPopulation(c, true) != "Population  1000" {
			t.Fatalf("growth into %s", c)
		}
	}
}

func TestScoutSeat(t *testing.T) {
	c := &citylib.City{Name: "West", Population: 3000, Buildings: set.NewSet(building.BuildingFortress)}
	if scoutTitle(c, true) != "Hamlet of West  ·  Fortress" || scoutTitle(c, false) != "Hamlet of West" {
		t.Fatal("unseen or small fortress")
	}
	c.Buildings.Insert(building.BuildingSummoningCircle)
	if scoutTitle(c, true) != "Hamlet of West  ·  Fortress  ·  Summoning Circle" {
		t.Fatal("co-located circle and fortress")
	}
	c.Population = 17000
	c.Buildings.Remove(building.BuildingFortress)
	if scoutTitle(c, true) != "Capital of West  ·  Summoning Circle" || scoutTitle(c, false) != "Capital of West" {
		t.Fatal("a large city, only a circle")
	}
}
