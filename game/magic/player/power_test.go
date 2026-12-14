package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

func TestDistributionAndRetorts(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{Retorts: []data.Retort{data.RetortArchmage, data.RetortManaFocusing}}, true, 4, 4, nil, &NoGlobalEnchantments{})
	for power := 0; power <= 500; power++ {
		mana, skill := (power*33+50)/100, (power*33+50)/100
		if got := p.ManaFromPower(power); got != mana+mana/4 {
			t.Fatalf("mana for %d = %d", power, got)
		}
		if got := p.CastingSkillPerTurn(power); got != skill*3/2 {
			t.Fatalf("skill for %d = %d", power, got)
		}
		if got := p.SpellResearchPerTurn(power); got != float64(power-mana-skill) {
			t.Fatalf("research for %d = %g", power, got)
		}
	}
	for i := 0; i <= 100; i++ {
		for j := 0; j <= 100-i; j++ {
			d := PowerDistribution{Mana: float64(i) / 100, Skill: float64(j) / 100, Research: float64(100-j-i) / 100}
			for power := 0; power <= 100; power++ {
				m, r, s := d.Allocate(power)
				if m != (i*power+50)/100 || s != (j*power+50)/100 || m+r+s != power {
					t.Fatalf("%+v at %d gave %d/%d/%d", d, power, m, r, s)
				}
			}
		}
	}
	if got := p.ComputeCastingSkill(); got != 10 {
		t.Fatal(got)
	}
	p.CastingSkillPower = 99 // trained 10 plus 10 from Archmage
	if p.ReduceCastingSkill(1) != 1 || p.ComputeCastingSkill() != 19 || p.CastingSkillPower != 73 {
		t.Fatalf("unexpected skill %d at %d", p.ComputeCastingSkill(), p.CastingSkillPower)
	}
	if p.ReduceCastingSkill(15) != 8 || p.ComputeCastingSkill() != 11 {
		t.Fatal("lost Archmage bonus")
	}
}
