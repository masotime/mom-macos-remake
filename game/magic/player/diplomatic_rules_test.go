package player

import (
	"encoding/json"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func testDiplomats() (*Player, *Player) {
	return MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, true, 2, 2, nil, nil),
		MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 2, 2, nil, nil)
}

func TestOriginalStartingRelations(t *testing.T) {
	for _, tc := range []struct {
		a, b       data.MagicType
		x, y, want int
	}{
		{data.LifeMagic, data.LifeMagic, 5, 7, 34},
		{data.LifeMagic, data.DeathMagic, 3, 5, -40},
		{data.DeathMagic, data.LifeMagic, 10, 10, -90},
		{data.SorceryMagic, data.SorceryMagic, 6, 2, 4},
		{data.DeathMagic, data.DeathMagic, 5, 9, -27},
		{data.ChaosMagic, data.ChaosMagic, 8, 4, -8},
		{data.NatureMagic, data.ChaosMagic, 6, 3, -6},
	} {
		a, b := setup.WizardCustom{}, setup.WizardCustom{}
		a.SetMagicLevel(tc.a, tc.x)
		b.SetMagicLevel(tc.b, tc.y)
		if n := computeStartingRelation(a, b); n != tc.want || n != computeStartingRelation(b, a) {
			t.Errorf("%v got %d", tc, n)
		}
	}
}

func TestUnmetRelationsSurviveRewardsAndSave(t *testing.T) {
	a, b := testDiplomats()
	a.Wizard.SetMagicLevel(data.LifeMagic, 3)
	b.Wizard.SetMagicLevel(data.DeathMagic, 1)
	b.Personality = Ruthless
	b.Objective = Theurgist
	a.PrepareRelations(b)
	a.Wizard.SetMagicLevel(data.LifeMagic, 5)
	b.ReactToGlobal(a, data.EnchantmentAuraOfMajesty, false, 4, 2)
	if a.IsAwareOf(b) || b.IsAwareOf(a) {
		t.Fatal("reaction revealed a hidden rival")
	}
	bytes, err := json.Marshal(SerializePlayer(b))
	if err != nil {
		t.Fatal(err)
	}
	var s SerializedPlayer
	if err := json.Unmarshal(bytes, &s); err != nil {
		t.Fatal(err)
	}
	restored, _, _ := ReconstructPlayer(&s, nil, spellbook.Spells{}, nil, nil)
	if restored.Personality != Ruthless || restored.Objective != Theurgist || restored.IsAwareOf(a) {
		t.Fatal("unmet status or traits lost")
	}
	restored.AwarePlayer(a)
	r := restored.PlayerRelations[a]
	if r.StartingRelation != -20 || r.VisibleRelation != 0 {
		t.Fatalf("reward rerolled or save lost reaction: %+v", r)
	}
}

func TestDiplomaticReactions(t *testing.T) {
	a, b := testDiplomats()
	a.Wizard.EnableRetort(data.RetortCharismatic)
	a.AwarePlayer(b)
	b.AwarePlayer(a)
	r, back := b.PlayerRelations[a], a.PlayerRelations[b]
	b.AdjustDiplomaticRelation(a, 10)
	if r.VisibleRelation != 20 || back.VisibleRelation != 20 || r.PeaceInterest != 10 || r.StartingRelation != 0 || back.TreatyInterest != 20 {
		t.Fatalf("positive reaction %+v / %+v", r, back)
	}
	b.AdjustDiplomaticRelation(a, -7)
	if r.VisibleRelation != 13 || back.VisibleRelation != 13 || back.TradeInterest != 13 {
		t.Fatalf("bad penalty %+v", r)
	}
	b.Personality = Lawful
	b.AdjustDiplomaticRelation(a, -4)
	if r.VisibleRelation != 5 {
		t.Fatalf("lawful penalty %+v", r)
	}
	r.VisibleRelation = 50
	b.AdjustDiplomaticRelation(a, 30)
	if r.VisibleRelation != 65 {
		t.Error("non-allied cap")
	}
	r.Treaty = data.TreatyWar
	b.AdjustDiplomaticRelation(a, 10)
	if r.VisibleRelation != -25 || back.VisibleRelation != -25 {
		t.Error("war cap")
	}
	a.Subvert([]*Player{a, b})
	if r.VisibleRelation != -50 || back.VisibleRelation != -50 {
		t.Error("subversion must bypass modifiers")
	}
}

func TestRelationDrift(t *testing.T) {
	r := Relationship{StartingRelation: 10, VisibleRelation: 9}
	if r.drift(5, 105, 2) != 10 || r.drift(5, 9, 2) != 9 {
		t.Error("pull to baseline")
	}
	r.VisibleRelation = 11
	if r.drift(9, 105, 2) != 11 || r.drift(10, 105, 2) != 10 {
		t.Error("positive excess should decay only on tenth turn")
	}
	r.PendingAction = true
	if r.drift(10, 105, 2) != 11 {
		t.Error("pending action did not suspend drift")
	}
}

func TestRealmAndRetortPersonality(t *testing.T) {
	w := setup.WizardCustom{Retorts: []data.Retort{data.RetortWarlord, data.RetortAlchemy, data.RetortNatureMastery}}
	w.SetMagicLevel(data.LifeMagic, 4)
	w.SetMagicLevel(data.NatureMagic, 4)
	if PrimaryRealm(w) != data.NatureMagic {
		t.Fatal("tie ignored DOS order")
	}
	ps, os := traitWeights(w)
	if ps[Ruthless] != 3 || ps[Lawful] != 8 || ps[Aggressive] != 4 || os[Expansionist] != 5 || os[Theurgist] != 3 || os[Perfectionist] != 6 {
		t.Errorf("weights %v %v", ps, os)
	}
	if Maniacal.Modifier() != 0 || Peaceful.Modifier() != 50 {
		t.Fatal("personality scale")
	}
}

func TestRealmSpecificReaction(t *testing.T) {
	a, b := testDiplomats()
	if b.GlobalReaction(data.EnchantmentEvilOmens) != 0 || b.GlobalReaction(data.EnchantmentTranquility) != 0 {
		t.Fatal("wrong realm")
	}
	b.Wizard.SetMagicLevel(data.ChaosMagic, 1)
	if b.GlobalReaction(data.EnchantmentTranquility) != -20 || b.GlobalReaction(data.EnchantmentChaosSurge) != 0 {
		t.Fatal("chaos reactions")
	}
	b.ReactToGlobal(a, data.EnchantmentTranquility, true, 40, 2)
	if b.reaction(a).VisibleRelation != -4 {
		t.Errorf("maintenance penalty %+v", b.reaction(a))
	}
}

func TestSubversionUsesComputerContact(t *testing.T) {
	target, rival := testDiplomats()
	rival.AwarePlayer(target)
	r := rival.PlayerRelations[target]
	r.VisibleRelation, r.PeaceCounter = -86, 7
	players := []*Player{target, rival}
	if changes := target.Subvert(players); len(changes) != 0 || r.VisibleRelation != -100 || r.PeaceCounter != 0 || target.IsAwareOf(rival) {
		t.Fatal("a rival's private contact was ignored or revealed", changes, r)
	}
	target.AwarePlayer(rival)
	if target.PlayerRelations[rival].VisibleRelation != -100 {
		t.Fatal("hidden relation was not mirrored")
	}
	target.PlayerRelations[rival].VisibleRelation = 60
	r.VisibleRelation = 10
	target.PlayerRelations[rival].PeaceCounter = 4
	changes := target.Subvert(players)
	if len(changes) != 1 || changes[0] != (SubvertedRelation{rival, 10, -15, true}) || r.VisibleRelation != -15 || target.PlayerRelations[rival].VisibleRelation != -15 || target.PlayerRelations[rival].PeaceCounter != 0 {
		t.Fatal(changes)
	}
	delete(rival.PlayerRelations, target)
	if len(target.Subvert(players)) != 0 || target.PlayerRelations[rival].VisibleRelation != -15 || rival.IsAwareOf(target) {
		t.Fatal("used target's direction for contact")
	}
}
