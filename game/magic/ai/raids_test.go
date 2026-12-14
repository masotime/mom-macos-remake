package ai

import (
	"math/rand/v2"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestRaidStrength(t *testing.T) {
	for turn, want := range map[uint64]int{0: 0, 40: 0, 41: 20, 120: 20, 121: 60, 250: 60, 251: 120} {
		if got := raidExperience(turn); got != want {
			t.Errorf("turn %d = %d XP want %d", turn, got, want)
		}
	}
	if raidSize(9, 2, false, data.PlaneArcanus, 100) != 3 ||
		raidSize(9, 2, true, data.PlaneArcanus, 100) != 2 ||
		raidSize(9, 2, true, data.PlaneMyrror, 199) != 1 ||
		raidSize(9, 2, true, data.PlaneMyrror, 200) != 2 ||
		raidSize(9, 0, false, data.PlaneMyrror, 1) != 1 {
		t.Fatal("garrison scaling")
	}
	if targetScore(raidTarget{defenders: 4, human: true}, 3, 2) != 3 ||
		targetScore(raidTarget{defenders: 4, human: true}, 3, 4) != 13 {
		t.Fatal("average should not bias attacks toward the human")
	}
}

func TestMonsterBudget(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 131))
	for _, realm := range []data.MagicType{data.NatureMagic, data.ChaosMagic, data.DeathMagic, data.SorceryMagic} {
		for _, budget := range []int{0, 24, 50, 140, 999, 20000} {
			for range 40 {
				group := rampage(realm, budget, rng.IntN)
				spent := 0
				for _, u := range group {
					if u.Realm != realm || u.HasAbility(data.AbilityTransport) {
						t.Fatalf("invalid selection %v", u)
					}
					spent += u.StrategicCost()
				}
				if spent > budget || len(group) > 9 || budget >= 999 && len(group) == 0 || budget < 25 && len(group) > 0 {
					t.Fatalf("%s spending %d of %d on %d", realm, spent, budget, len(group))
				}
			}
		}
	}
}

func TestSpawnClock(t *testing.T) {
	counter := 0
	for i := 1; i <= 11; i++ {
		due := tickRaid(&counter, 30, 2, func(n int) int { return n - 1 })
		if due != (i == 10) {
			t.Errorf("spawn trigger at %d", i)
		}
	}
	if counter != 3 {
		t.Errorf("unexpected carry %d", counter)
	}
}
