package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestBattleSettlesOverworldCity(t *testing.T) {
	m, neutral, _ := raidWorld()
	town := m.Players[0].GetCities()[0]
	ChangeCityOwner(town, m.Players[0], neutral, ChangeCityRemoveOwnerEnchantments)
	invader := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed, Race: data.RaceOrc}, false, 14, 10, nil, m)
	m.Players = append(m.Players, invader)
	g := &Game{Model: m, Cache: lbx.MakeCacheFromLbxFiles(nil), Events: make(chan GameEvent, 64)}
	// Only a ship is in port, so the battle is deterministic. The neutral
	// town is always kept and no human prompts are involved.
	army, port := monsterStack(invader, units.OrcSpearmen), monsterStack(neutral, units.Galley)
	s := g.doCombat(nil, invader, army, neutral, port, combat.ZoneType{City: town})
	if !s.IsWinner(combat.TeamAttacker) || invader.FindCity(6, 4, data.PlaneArcanus) != town || neutral.FindCity(6, 4, data.PlaneArcanus) != nil {
		t.Fatal("combat transferred a temporary battlefield copy instead of the campaign town", s)
	}
	if port.Size() != 0 || army.Units()[0].GetExperience() != 2 {
		t.Fatalf("captured harbor still has %d ships, enemy loss awarded %d XP", port.Size(), army.Units()[0].GetExperience())
	}
}

func TestBattleFameAfterLosingTown(t *testing.T) {
	for _, remaining := range []int{20, 21} {
		g, _, loser, _ := turnWorld()
		g.Cache = lbx.MakeCacheFromLbxFiles(nil)
		town := loser.GetCities()[0]
		attacker := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue, Race: data.RaceOrc}, false, 14, 10, nil, g.Model)
		g.Model.Players = append(g.Model.Players, attacker)
		loser.Fame = remaining - town.FameForCaptureOrRaze(false)
		// With no attack strength the garrison always loses in strategic combat.
		guard := units.OrcSpearmen
		guard.MeleeAttackPower = 0
		army := monsterStack(attacker, units.SkyDrake, units.GreatDrake)
		defenders := monsterStack(loser, guard, guard, guard, guard)
		state := g.doCombat(nil, attacker, army, loser, defenders, combat.ZoneType{City: town})
		if !state.IsWinner(combat.TeamAttacker) || loser.Fame != 20 {
			t.Fatal("after city deduction", remaining, "got", loser.Fame, state)
		}
	}
}
