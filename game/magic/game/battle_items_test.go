package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func TestCombatEquipmentPool(t *testing.T) {
	for _, tt := range []struct {
		state     combat.CombatState
		strategic bool
		banner    data.BannerType
		count     int
		message   string
	}{
		{combat.CombatStateAttackerWin, false, data.BannerBlue, 2, "2 artifacts recovered"},
		{combat.CombatStateAttackerFlee, false, data.BannerRed, 2, "1 artifact lost"},
		{combat.CombatStateDefenderFlee, false, data.BannerBlue, 2, "2 artifacts recovered"},
		{combat.CombatStateAttackerWin, true, data.BannerBrown, 0, "1 artifact lost"},
		{combat.CombatStateMutualLoss, true, data.BannerBrown, 0, "1 artifact lost"},
	} {
		m, red, _ := raidWorld()
		red.Wizard.Banner = data.BannerRed
		blue := m.Players[0]
		add := func(p *player.Player) *hero.Hero {
			h := p.HeroPool[hero.HeroBrax]
			p.AddHero(h, 2, 4, data.PlaneArcanus)
			h.SetStatus(hero.StatusEmployed)
			h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 100}
			h.AdjustHealth(-h.GetHealth())
			return h
		}
		a, b := add(blue), add(red)
		got := gatherItems(tt.state, tt.strategic, blue, red, blue.FindStackByUnit(a), red.FindStackByUnit(b))
		if len(got.pool) != tt.count || got.report() != tt.message || tt.count > 0 && got.recipient.GetBanner() != tt.banner || a.Equipment[0] != nil || b.Equipment[0] != nil {
			t.Errorf("got %v %q for %v", got, got.report(), tt)
		}
	}
}
