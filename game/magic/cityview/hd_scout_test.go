package cityview

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"testing"
)

func TestScoutRuler(t *testing.T) {
	viewer, owner := new(player.Player), new(player.Player)
	owner.Wizard.Banner = data.BannerBrown
	if scoutRuler(viewer, owner, true) != "Independent" || scoutRuler(viewer, owner, false) != "" {
		t.Fatal("unseen town or neutral")
	}
	owner.Wizard.Banner = data.BannerRed
	owner.Wizard.Name = "Sera"
	if scoutRuler(viewer, owner, true) != "Unknown wizard" || len(viewer.PlayerRelations) != 0 {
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
		if got := scoutRuler(viewer, owner, true); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
		if scoutRuler(viewer, owner, false) != "" {
			t.Fatal("revealed owner outside sight")
		}
	}
}
