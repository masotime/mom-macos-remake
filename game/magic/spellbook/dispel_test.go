package spellbook

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"testing"
)

func TestGlobalCounterFormulas(t *testing.T) {
	owner := &testWizard{Retorts: []data.Retort{data.RetortSorceryMastery, data.RetortArchmage}}
	runner := &testWizard{Retorts: []data.Retort{data.RetortRunemaster}}
	spell := Spell{Magic: data.SorceryMagic, CastCost: 1000}
	if DispelDifficulty(100, spell.Magic, owner) != 300 || ComputeDispelChance(100, 100, data.LifeMagic, owner) != 83 || ComputeDispelChance(100, 100, data.ChaosMagic, nil) != 125 {
		t.Fatal("resistance")
	}
	for _, tc := range []struct {
		name                string
		realm               data.MagicType
		strength, human, ai int
	}{
		{"Disjunction", data.ArcaneMagic, 200, 82, 29},
		{"Disjunction True", data.SorceryMagic, 200, 250, 71},
		{"Spell Binding", data.SorceryMagic, 1000, 250, 62},
	} {
		action := Spell{Name: tc.name, Magic: tc.realm}
		for _, human := range []bool{true, false} {
			want := tc.ai
			if human {
				want = tc.human
			}
			if got := GlobalDispelChance(action, tc.strength, human, runner, spell, owner); got != want {
				t.Fatal(tc.name, human, got, want)
			}
		}
	}
	if spell.CounterCost(700) != 1000 || spell.CounterCost(1500) != 1500 {
		t.Fatal("recorded order price")
	}
	spell.OverrideCost = 3200
	if spell.CounterCost(2400) != 3200 {
		t.Fatal("infusion lost to discount")
	}
}
