package ai

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
)

type treatyWorld struct{ *stubAIServices }

func (w treatyWorld) FindCity(x, y int, p data.Plane) (*city.City, *player.Player) {
	for _, other := range w.enemies {
		if c := other.FindCity(x, y, p); c != nil {
			return c, other
		}
	}
	return nil, nil
}

func TestPactProtectsRememberedCity(t *testing.T) {
	self, enemy := testPlayer(), testPlayer()
	self.Wizard.Banner = data.BannerBlue
	enemy.Wizard.Banner = data.BannerRed
	for range 4 {
		self.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 1, data.PlaneArcanus))
	}
	enemy.AddCity(testCity("Hamlet", 8, 8))
	world := treatyWorld{&stubAIServices{difficulty: data.DifficultyAverage, enemies: []*player.Player{enemy}}}
	ai := MakeEnemy2AI()
	self.LiftFogSquare(8, 8, 1, data.PlaneArcanus)
	ai.updateScoutMemory(self, world)
	if len(ai.KnownEnemyCities) != 1 {
		t.Fatal("missing city memory")
	}
	self.SignTreaty(enemy, data.TreatyPact)
	for _, visible := range []bool{true, false} {
		if !visible {
			self.ArcanusFog[8][8] = data.FogTypeExplored
		}
		ds, _ := ai.GoalDecisions(self, world, EnemyGoal{Goal: GoalDefeatEnemies, Weight: 0.9}, set.MakeSet[GoalType](), &AIData{FoodPerTurn: func() int { return 1 }, GoldPerTurn: func() int { return 1 }})
		if countMoveDecisions(ds) > 0 {
			t.Fatalf("marched against treaty partner, visible=%v", visible)
		}
	}
}
