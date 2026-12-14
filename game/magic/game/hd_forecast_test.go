package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func TestHDOverlandForecast(t *testing.T) {
	for _, tc := range []struct {
		desc                                string
		skill, available, stock, net, price int
		active                              bool
		turns                               int
		funding                             bool
	}{
		{"instant", 12, 10, 10, 0, 10, false, 0, false},
		{"depleted skill", 12, 9, 10, 0, 10, false, 1, false},
		{"already ordered", 12, 10, 10, 0, 10, true, 1, false},
		{"finish on new turn budget", 20, 20, 350, 0, 60, false, 2, false},
		{"final study", 109, 109, 26499, 12, 39285, false, 1066, true},
		{"good moon", 112, 112, 25154, 31, 37740, true, 406, true},
		{"insufficient mana", 100, 100, 10, 0, 50, false, -1, true},
		{"declining reserve", 10, 10, 20, -1, 20, false, -1, true},
		{"limited by skill", 5, 5, 1, 10, 24, false, 4, false},
		{"no skill", 0, 0, 123, 10, 22, false, -1, false},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			c := CastPlayer{castingSkill: tc.skill, remainingCastingSkill: tc.available, mana: tc.stock, manaPerTurn: tc.net}
			got, funding := c.CastEstimate(tc.price, tc.active)
			if got != tc.turns || funding != tc.funding {
				t.Fatalf("got %d turns funding %t, want %d turns funding %t", got, funding, tc.turns, tc.funding)
			}
		})
	}
}

func TestProjectionMatchesCastingWithTraining(t *testing.T) {
	for _, price := range []int{12, 13, 25, 26, 40, 100, 655} {
		for _, stock := range []int{0, 75, 900} {
			for _, net := range []int{-4, 0, 4, 50} {
				for _, available := range []int{0, 5, 12} {
					for _, training := range []int{0, 1, 25} {
						p := &player.Player{Human: true, Mana: stock, CastingSkillPower: 133, RemainingCastingSkill: available}
						p.OrderSpell(spellbook.Spell{Name: "Estimate", OverrideCost: price})
						c := CastPlayer{player: p, mana: p.Mana, manaPerTurn: net, castingSkill: p.ComputeCastingSkill(), remainingCastingSkill: available, training: training}
						estimate, _ := c.CastEstimate(price, true)
						actual := -1
						for turn := 1; turn <= 200; turn++ {
							p.Mana = max(0, p.Mana+net)
							p.CastingSkillPower += training
							if p.AdvanceCasting() {
								actual = turn
								break
							}
							if p.Mana == 0 && net <= 0 {
								break
							}
						}
						if estimate != actual {
							t.Fatalf("cost %d %+v forecast %d actual %d", price, c, estimate, actual)
						}
					}
				}
			}
		}
	}
}
