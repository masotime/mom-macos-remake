package ai

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func TestFastExpansion(t *testing.T) {
	for o, success := range map[player.Objective]int{player.Expansionist: 4, player.Militarist: 2, player.Pragmatist: 2, player.Theurgist: 3, player.Perfectionist: 1} {
		for _, test := range []struct {
			turn   uint64
			near   bool
			factor int
		}{{99, true, 5}, {100, false, 5}, {100, true, 1}} {
			count := 0
			for a := range 5 {
				for b := range 5 {
					rolls := []int{a, b}
					roll := func(n int) int {
						if n != 5 {
							t.Fatalf("d%d", n)
						}
						v := rolls[0]
						rolls = rolls[1:]
						return v
					}
					if fastExpansion(o, test.turn, test.near, roll) {
						count++
					}
				}
			}
			if count != success*test.factor {
				t.Errorf("%v %v got %d", o, test, count)
			}
		}
	}
}
