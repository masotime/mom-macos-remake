package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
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
		got := gatherItems(&combat.CombatModel{FinishState: tt.state}, tt.strategic, blue, red, blue.FindStackByUnit(a), red.FindStackByUnit(b))
		if len(got.pool) != tt.count || got.report() != tt.message || tt.count > 0 && got.recipient.GetBanner() != tt.banner || a.Equipment[0] != nil || b.Equipment[0] != nil {
			t.Errorf("got %v %q for %v", got, got.report(), tt)
		}
	}
}
func TestDisappearedHero(t *testing.T) {
	m, red, _ := raidWorld()
	red.Wizard.Banner = data.BannerRed
	blue := m.Players[0]
	h := red.HeroPool[hero.HeroBrax]
	red.AddHero(h, 2, 4, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 100}
	h.AdjustHealth(-h.GetHealth())
	b := &combat.CombatModel{FinishState: combat.CombatStateAttackerWin, Erased: map[units.StackUnit]bool{h: true}}
	loot := gatherItems(b, false, blue, red, player.MakeUnitStack(), red.FindStackByUnit(h))
	red.LoseUnit(h)
	if h.Status != hero.StatusUnavailable || h.Equipment[0] != nil || len(loot.pool) != 0 {
		t.Fatal("disappeared hero can return or equipment survived")
	}
}

func TestRecallAnimatedEnemy(t *testing.T) {
	for _, won := range []bool{false, true} {
		m, red, _ := raidWorld()
		red.Wizard.Banner = data.BannerRed
		blue := m.Players[0]
		home := blue.GetCities()[0]
		home.AddBuilding(building.BuildingSummoningCircle)
		stack := blue.FindStackByUnit(armyMember(blue, units.HighMenSpearmen, 2))
		u := armyMember(red, units.GreatDrake, 2)
		u.SetUndead()
		other := red.FindStackByUnit(u)
		a := &combat.Army{Player: blue, RecalledUnits: []*combat.ArmyUnit{{Unit: u}}}
		fight := &combat.CombatModel{AttackingArmy: a, DefendingArmy: &combat.Army{Player: red}}
		if won {
			fight.Captured = a.RecalledUnits
			joinBattleRecruits(fight, blue, red, stack, other)
		} else {
			a.EscapedUndead = []units.StackUnit{u}
			joinBattleRecruits(fight, red, blue, other, stack)
		}
		g := &Game{Model: m}
		for _, target := range a.RecalledUnits {
			g.RelocateUnit(blue, target.Unit)
		}
		if red.FindStackByUnit(u) != nil || blue.FindStackByUnit(u) == nil || stack.Size() != 1 {
			t.Fatalf("victory %t: recalled enemy left in a battle stack", won)
		}
		saved := roundTripFieldwork(t, m)
		count := 0
		for _, p := range saved.Players {
			for unit := range p.Units() {
				if unit.IsUndead() {
					count++
					atHome := unit.GetX() == home.X && unit.GetY() == home.Y && unit.GetPlane() == home.Plane
					if p.GetBanner() != data.BannerBlue || unit.GetBanner() != p.GetBanner() || !atHome || unit.GetHealth() <= 0 {
						t.Errorf("victory %t: wrong owner, destination or health after recall", won)
					}
				}
			}
		}
		if count != 1 {
			t.Errorf("victory %t: found %d copies after reload", won, count)
		}
	}
}

func TestAnimatedEnemiesSwapCompanies(t *testing.T) {
	m, red, _ := raidWorld()
	blue := m.Players[0]
	a, b := armyMember(blue, units.GreatDrake, 2), armyMember(red, units.Warlocks, 2)
	a.SetUndead()
	b.SetUndead()
	holding, withdrawing := blue.FindStackByUnit(a), red.FindStackByUnit(b)
	fight := &combat.CombatModel{
		AttackingArmy: &combat.Army{Player: blue},
		DefendingArmy: &combat.Army{Player: red, EscapedUndead: []units.StackUnit{a}},
		Captured:      []*combat.ArmyUnit{{Unit: b}},
	}
	raised := joinBattleRecruits(fight, blue, red, holding, withdrawing)
	if len(raised) != 1 || raised[0].Unit != b || blue.FindStackByUnit(b) != holding || red.FindStackByUnit(a) != withdrawing ||
		holding.Size() != 1 || withdrawing.Size() != 1 || a.GetX() != 2 || b.GetX() != 2 {
		t.Fatal("lost a company or credited the wrong animator")
	}
}

func TestUndeadJoinCorrectStack(t *testing.T) {
	m, red, _ := raidWorld()
	red.Wizard.Banner = data.BannerRed
	blue := m.Players[0]
	other := blue.FindStackByUnit(armyMember(blue, units.HighMenSpearmen, 2))
	stack := blue.AddStack(player.MakeUnitStack())
	blue.AddUnitToStack(stack, blue.UpdateUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 2, 4, data.PlaneArcanus)))
	target := armyMember(red, units.HighMenSwordsmen, 3)
	target.SetUndead()
	corpse := armyMember(red, units.HighMenSpearmen, 3)
	corpse.AdjustHealth(-corpse.GetHealth())
	joinRaised(&combat.CombatModel{UndeadUnits: []*combat.ArmyUnit{{Unit: target}}, ZombieSources: []units.StackUnit{corpse}}, blue, red, stack)
	if len(stack.Units()) != 3 || len(other.Units()) != 1 || target.GetBanner() != blue.GetBanner() || target.GetX() != 2 || red.FindStackByUnit(target) != nil || blue.FindStackByUnit(target) != stack || stack.Units()[2].GetExperience() != 0 {
		t.Fatal("raised troops in wrong company or duplicate ownership")
	}
}
