package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestReviewRivalForces(t *testing.T) {
	g, h, r, n := turnWorld()
	m := g.Model
	r.Mana, r.Gold = 30000, 30000
	r.PowerDistribution.Mana = 0
	r.PowerDistribution.Research = 1
	r.PowerDistribution.Skill = 0
	u := armyMember(r, units.GreatDrake, 2)
	armyMember(h, units.GreatDrake, 6)
	armyMember(n, units.GreatDrake, 3)
	if cuts := ai.ReviewForces(r, m, data.MagicSettingNormal); len(cuts) != 1 || cuts[0] != u {
		t.Fatalf("reserve postponed dismissal %v", cuts)
	}
	if len(ai.ReviewForces(h, m, data.MagicSettingNormal))+len(ai.ReviewForces(n, m, data.MagicSettingNormal)) != 0 {
		t.Fatal("human or neutral uses rival ledger")
	}
	m.IsAggressiveAI = func() bool { return true }
	if len(ai.ReviewForces(r, m, data.MagicSettingNormal)) != 0 {
		t.Fatal("optional AI uses classic cuts")
	}
}

func TestRivalStasisReview(t *testing.T) {
	g, h, r, n := turnWorld()
	weak, strong := units.OrcSpearmen, units.OrcSwordsmen
	weak.Resistance, strong.Resistance = 6, 7
	lost := armyMember(r, weak, 2)
	lost.AddExperience(120)
	saved := armyMember(r, strong, 2)
	armyMember(h, weak, 6)
	armyMember(n, weak, 3)
	applyStasis(r.FindStackByUnit(lost))
	applyStasis(h.Stacks[0])
	applyStasis(n.Stacks[0])
	g.Model.releaseFrozenRivals()
	if h.UnitCount() != 1 || n.UnitCount() != 0 || r.UnitCount() != 1 || r.FindStackByUnit(saved) == nil {
		t.Fatal("stasis should use raw record and exclude humans")
	}
}
