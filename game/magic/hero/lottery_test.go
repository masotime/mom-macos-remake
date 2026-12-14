package hero

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"testing"
)

func TestAbilityLottery(t *testing.T) {
	for _, test := range []struct {
		name  string
		kind  abilityChoice
		draws []int
		have  []data.AbilityType
		want  []data.AbilityType
	}{
		{"fighter redraw", abilityChoiceFighter, []int{6, 7, 8, 13, 0}, nil, []data.AbilityType{data.AbilityLeadership}},
		{"mage redraw", abilityChoiceMage, []int{0, 1, 2, 3, 4, 5, 12, 13}, nil, []data.AbilityType{data.AbilitySage}},
		{"two picks", abilityChoiceFighter, []int{11}, nil, []data.AbilityType{data.AbilityLucky, data.AbilityAgility}},
		{"any picks", abilityChoiceAny, []int{11}, []data.AbilityType{data.AbilityAgility}, []data.AbilityType{data.AbilityLucky, data.AbilitySuperAgility}},
		{"already lucky", abilityChoiceFighter, []int{11}, []data.AbilityType{data.AbilityLucky}, []data.AbilityType{data.AbilityAgility}},
		{"last pick", abilityChoiceFighter, []int{11}, nil, []data.AbilityType{data.AbilityLucky}},
		{"mage lucky", abilityChoiceMage, []int{11, 7}, nil, []data.AbilityType{data.AbilityLucky, data.AbilityPrayermaster}},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := MakeHeroSimple(HeroBrax)
			clear(h.Abilities)
			for _, a := range test.have {
				h.AddAbility(a)
			}
			draws := test.draws
			h.rollAbilities(test.kind, len(test.want), func(n int) int {
				if n != 14 || len(draws) == 0 {
					t.Fatalf("unexpected draw %d", n)
				}
				x := draws[0]
				draws = draws[1:]
				return x
			})
			if len(draws) != 0 {
				t.Fatal("unused draws", draws)
			}
			for _, a := range test.want {
				if !h.HasAbility(a) {
					t.Error("missing", a, h.Abilities)
				}
			}
			if len(test.want) == 1 && len(test.have) == 0 && len(h.Abilities) != 1 {
				t.Error("spent extra pick", h.Abilities)
			}
		})
	}
}
