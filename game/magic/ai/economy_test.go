package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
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
	reviewMagic(p, 29, nil, high)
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
		reviewMagic(p, i, nil, high)
	}
	check(.40, .25, .35)
	reviewMagic(p, 54, nil, high)
	check(.20, .10, .70)
	p.CastingSpell = spellbook.SpellOfMastery
	p.AIMagic.ReviewShares = 1
	reviewMagic(p, 55, nil, high)
	check(.90, .10, 0)
	p.CastingSpell = spellbook.Spell{}
	p.ResearchingSpell = spellbook.Spell{}
	p.AIMagic.ReviewShares = 1
	p.Mana = 1001
	reviewMagic(p, 56, nil, high)
	check(.30, .60, .10)
	p.ResearchPoolSpells = spellbook.Spells{}
	p.AIMagic.ReviewShares = 1
	reviewMagic(p, 57, nil, high)
	check(.95, .05, 0)
	p.AIMagic.ReviewShares = 1
	reviewMagic(p, 58, nil, high)
	check(1, 0, 0)
}
func TestAIInvestmentBias(t *testing.T) {
	for _, r := range []bool{true, false} {
		p := &player.Player{Mana: 500, Objective: player.Militarist, AIMagic: player.AIMagicPlan{ReviewStrategy: 2, Strategy: hostileMagic}}
		p.ResearchPoolSpells.AddSpell(spellbook.Spell{Name: "Earth Lore", Index: 1})
		if r {
			p.Wizard.Retorts = []data.Retort{data.RetortAlchemy}
		}
		reviewMagic(p, 80, nil, func(n int) int { return 0 })
		if (p.PowerDistribution.Mana == .80) != r || (p.PowerDistribution.Skill == .60) == r {
			t.Fatal("retort", r, p.PowerDistribution)
		}
	}
}
