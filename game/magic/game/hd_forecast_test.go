package game

import "testing"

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
		{"incomplete order waits until next turn", 20, 20, 350, 0, 60, false, 3, false},
		{"final study", 109, 109, 26499, 12, 39285, false, 1066, true},
		{"good moon", 112, 112, 25154, 31, 37740, true, 406, true},
		{"insufficient mana", 100, 100, 10, 0, 50, false, -1, true},
		{"declining reserve", 10, 10, 20, -1, 20, false, -1, true},
		{"limited by skill", 5, 5, 1, 10, 24, false, 5, false},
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
