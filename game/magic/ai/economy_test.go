package ai

import (
	"fmt"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRivalReserves(t *testing.T) {
	for _, x := range []struct {
		gold, mana, turn, draw int
		alchemy, banished      bool
		wantG, wantM           int
	}{
		{150, 0, 1, 9, false, false, 75, 37},
		{150, 0, 1, 9, true, false, 135, 15},
		{151, 0, 149, 1, true, false, 135, 16},
		{151, 0, 150, 1, true, false, 46, 105},
		{30000, 30000, 99, 0, false, false, 30000, 15000},
		{30000, 30000, 100, 0, false, false, 30000, 30000},
		{30000, 30000, 100, 0, true, false, 30000, 30000},
		{30000, 30000, 150, 0, true, false, 30000, 30000},
		{105, 204, 100, 0, true, true, 0, 105},
		{105, 204, 100, 0, false, true, 0, 52},
		{103, 15, 70, 0, false, false, 52, 40},
		{20, 103, 130, 0, false, false, 45, 52},
		{90, 51, 99, 0, false, false, 102, 26},
		{90, 51, 100, 0, false, false, 90, 51},
		{90, 51, 30, 1, false, false, 90, 51},
	} {
		p := &player.Player{Gold: x.gold, Mana: x.mana}
		if x.alchemy {
			p.Wizard.Retorts = []data.Retort{data.RetortAlchemy}
		}
		if x.banished {
			p.CastingSpell.Name = "Spell of Return"
		}
		balanceReserves(p, x.turn, func(n int) int {
			if n != 10 {
				t.Fatal(n)
			}
			return x.draw
		})
		if p.Gold != x.wantG || p.Mana != x.wantM {
			t.Errorf("%+v got %d gold, %d mana", x, p.Gold, p.Mana)
		}
	}
}

func TestRivalPowerReview(t *testing.T) {
	p := &player.Player{Mana: 500}
	p.ResearchPoolSpells.AddSpell(spellbook.Spell{Name: "Fire Elemental", Index: 90})
	high := func(n int) int { return n - 1 }
	review := func(turn int) {
		ReviewMagicStrategy(p, &stubAIServices{}, high)
		reviewShares(p, turn, high)
	}
	review(29)
	check := func(mana, skill, research float64) {
		t.Helper()
		if d := p.PowerDistribution; d.Mana != mana || d.Research != research || d.Skill != skill {
			t.Fatal(d)
		}
	}
	check(.40, .25, .35)
	if p.AIMagic.ReviewStrategy != 25 || p.AIMagic.ReviewShares != 25 || p.AIMagic.Strategy != favorResearch {
		t.Fatal(p.AIMagic)
	}
	p.ResearchingSpell.Name = "Fire Elemental"
	for i := 30; i < 54; i++ {
		review(i)
	}
	check(.40, .25, .35)
	review(54)
	check(.20, .10, .70)
	p.CastingSpell = spellbook.SpellOfMastery
	p.AIMagic.ReviewShares = 1
	review(55)
	check(.90, .10, 0)
	p.CastingSpell = spellbook.Spell{}
	p.ResearchingSpell = spellbook.Spell{}
	p.AIMagic.ReviewShares = 1
	p.Mana = 1001
	review(56)
	check(.30, .60, .10)
	p.ResearchPoolSpells = spellbook.Spells{}
	p.AIMagic.ReviewShares = 1
	review(57)
	check(.95, .05, 0)
	p.AIMagic.ReviewShares = 1
	review(58)
	check(1, 0, 0)
}
func TestAIInvestmentBias(t *testing.T) {
	for _, r := range []bool{true, false} {
		p := &player.Player{Mana: 500, Objective: player.Militarist, AIMagic: player.AIMagicPlan{ReviewStrategy: 2, Strategy: hostileMagic}}
		p.ResearchPoolSpells.AddSpell(spellbook.Spell{Name: "Earth Lore", Index: 1})
		if r {
			p.Wizard.Retorts = []data.Retort{data.RetortAlchemy}
		}
		reviewShares(p, 80, func(n int) int { return 0 })
		if (p.PowerDistribution.Mana == .80) != r || (p.PowerDistribution.Skill == .60) == r {
			t.Fatal("retort", r, p.PowerDistribution)
		}
	}
}

func TestStrategyPriorities(t *testing.T) {
	p, human, other := testPlayer(), testPlayer(), testPlayer()
	p.Wizard.Banner, human.Wizard.Banner, other.Wizard.Banner = data.BannerGreen, data.BannerBlue, data.BannerRed
	human.Human = true
	human.CastingSkillPower = 21*20 + 1
	p.CastingSkillPower = 30*29 + 1
	world := &stubAIServices{enemies: []*player.Player{human, other}}
	for i := 1; i < 20; i++ {
		p.KnownSpells.AddSpell(spellbook.Spell{Name: fmt.Sprint(i), Index: i})
	}
	check := func(want int) {
		t.Helper()
		if got := magicStrategy(p, world); got != want {
			t.Errorf("strategy %d, want %d", got, want)
		}
	}
	check(favorResearch)
	p.KnownSpells.AddSpell(spellbook.Spell{Name: "Spell Blast", Index: 58})
	check(favorSkill)
	p.CastingSkillPower = 31*30 + 1
	check(0)
	human.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 2, 2, data.PlaneArcanus))
	check(favorSummons)
	plan := spellPlan{p: p, human: human, others: world.enemies, turn: 100}
	base := plan.groups()[summon]
	ReviewMagicStrategy(p, world, func(int) int { return 0 })
	if got := plan.groups()[summon]; got != base+30 {
		t.Fatalf("low upkeep should raise summon weight from %d to %d, got %d", base, base+30, got)
	}
	p.PlayerRelations[other] = &player.Relationship{Hostility: player.HostilityWarlike}
	check(hostileMagic)
	p.PlayerRelations[human] = &player.Relationship{Hostility: player.HostilityWarlike}
	p.CastingSpell = spellbook.Spell{Name: "Cruel Unminding", Index: 191, CastCost: 250}
	check(disruptWizard)
	p.CastingSpell.CastCost--
	check(hostileMagic)
	human.CastingSpell = spellbook.SpellOfMastery
	check(disruptWizard)
}

func TestExpiredReviewsAfterLegacyImport(t *testing.T) {
	// The old converter widened signed DOS timers as unsigned words.
	for _, tc := range []struct{ before, after int }{{65328, 16}, {-208, 16}, {0, 16}, {1, 16}, {22, 21}} {
		raw := player.SerializedPlayer{AIMagic: player.AIMagicPlan{ReviewStrategy: tc.before, ReviewShares: tc.before}}
		rival, _, _ := player.ReconstructPlayer(&raw, &player.NoGlobalEnchantments{}, spellbook.Spells{}, nil, nil)
		low := func(int) int { return 0 }
		ReviewMagicStrategy(rival, &stubAIServices{}, low)
		reviewShares(rival, 210, low)
		if rival.AIMagic.ReviewStrategy != tc.after || rival.AIMagic.ReviewShares != tc.after {
			t.Fatalf("after loading timer %d expected %d, got %+v", tc.before, tc.after, rival.AIMagic)
		}
	}
}

func TestRivalFoodProjection(t *testing.T) {
	p := testPlayer()
	p.Fame = 20
	for n := 0; n <= 5; n++ {
		gold, food := projectedIncome(p)
		if gold != -n/2 || food != -n || p.GoldPerTurn() != 0 {
			t.Errorf("%d rations short, forecast %d gold %d food, actual gold %d", n, gold, food, p.GoldPerTurn())
		}
		p.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus))
	}
}
