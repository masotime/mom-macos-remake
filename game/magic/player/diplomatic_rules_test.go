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

func TestUnmetRelationsKeepBaselineThroughRewardsAndSave(t *testing.T) {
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
	if r.StartingRelation != -20 || r.VisibleRelation != -20 || r.PeaceInterest != 0 || r.TradeInterest != 0 {
		t.Fatalf("pre-contact spell or book reward changed the saved baseline: %+v", r)
	}
}

func TestReactionChecksActorsContact(t *testing.T) {
	for _, contacted := range []bool{false, true} {
		actor, observer := testDiplomats()
		if contacted {
			actor.AwarePlayer(observer)
		} else {
			observer.AwarePlayer(actor)
		}
		observer.AdjustDiplomaticRelation(actor, -20, 50, 2)
		if actor.IsAwareOf(observer) != contacted || observer.IsAwareOf(actor) == contacted {
			t.Fatal("incident created reciprocal contact")
		}
		r := observer.reaction(actor)
		want := 0
		if contacted {
			want = -20
		}
		if r.VisibleRelation != want || r.TradeInterest != want || actor.reaction(observer).VisibleRelation != want {
			t.Errorf("actor has contact %v, got %+v", contacted, r)
		}
	}
}

func TestDiplomaticReactions(t *testing.T) {
	a, b := testDiplomats()
	a.Wizard.EnableRetort(data.RetortCharismatic)
	a.AwarePlayer(b)
	b.AwarePlayer(a)
	r, back := b.PlayerRelations[a], a.PlayerRelations[b]
	b.AdjustDiplomaticRelation(a, 10, 0, 0)
	if r.VisibleRelation != 20 || back.VisibleRelation != 20 || r.PeaceInterest != 10 || r.StartingRelation != 0 || back.TreatyInterest != 20 {
		t.Fatalf("positive reaction %+v / %+v", r, back)
	}
	b.AdjustDiplomaticRelation(a, -7, 0, 0)
	if r.VisibleRelation != 13 || back.VisibleRelation != 13 || back.TradeInterest != 13 {
		t.Fatalf("bad penalty %+v", r)
	}
	b.Personality = Lawful
	b.AdjustDiplomaticRelation(a, -4, 0, 0)
	if r.VisibleRelation != 5 {
		t.Fatalf("lawful penalty %+v", r)
	}
	r.VisibleRelation = 50
	b.AdjustDiplomaticRelation(a, 30, 0, 0)
	if r.VisibleRelation != 65 {
		t.Error("non-allied cap")
	}
	r.Treaty = data.TreatyWar
	b.AdjustDiplomaticRelation(a, 10, 0, 0)
	if r.VisibleRelation != -25 || back.VisibleRelation != -25 {
		t.Error("war cap")
	}
	a.Subvert([]*Player{a, b})
	if r.VisibleRelation != -50 || back.VisibleRelation != -50 {
		t.Error("subversion must bypass modifiers")
	}
}

func TestRelationDrift(t *testing.T) {
	highest := func(n int) int { return n - 1 }
	r := Relationship{StartingRelation: 10, VisibleRelation: 9}
	if r.drift(5, highest) != 10 || r.drift(5, func(n int) int {
		if n != 105 {
			t.Fatal("a failed drift check spent a second roll")
		}
		return 8
	}) != 9 {
		t.Error("pull to baseline")
	}
	r.VisibleRelation = 11
	if r.drift(9, highest) != 11 || r.drift(10, highest) != 10 {
		t.Error("positive excess should decay only on tenth turn")
	}
	r.PendingAction = true
	if r.drift(10, highest) != 10 {
		t.Error("message with no reaction blocked drift")
	}
	r.PendingAction = false
	for _, amount := range []int{-9, 13} {
		r.ActionStrength = amount
		if r.drift(10, highest) != 11 {
			t.Errorf("pending amount %d should suspend drift without a message", amount)
		}
	}
}

func TestReactionClearedAfterAudiences(t *testing.T) {
	human, rival := testDiplomats()
	a, b := human.reaction(rival), rival.reaction(human)
	a.PendingAction, a.ActionStrength = true, -12
	b.VisibleRelation, b.StartingRelation, b.ActionStrength = -30, 0, 7
	human.DriftWith(rival, 20)
	if a.VisibleRelation != -30 || b.VisibleRelation != -30 || !a.PendingAction || a.ActionStrength != -12 || b.ActionStrength != 7 {
		t.Fatalf("pending audience lost before negotiation: %+v, %+v", a, b)
	}
	human.RecoverInterestWith(rival)
	if a.PendingAction || b.PendingAction || a.ActionStrength != 0 || b.ActionStrength != 0 {
		t.Fatal("reaction carried over to another month")
	}
	rival.Banished = true
	a.ActionStrength, b.PendingAction = -3, true
	human.RecoverInterestWith(rival)
	if a.ActionStrength != 0 || b.PendingAction {
		t.Fatal("no audience in exile should still clear old reactions")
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
	a.AwarePlayer(b)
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

func TestWartimePenalties(t *testing.T) {
	for _, tc := range []struct {
		human, charisma bool
		peace           int
	}{
		{true, false, -6}, {true, true, -3}, {false, false, 0}, {false, true, 0},
	} {
		a, b := testDiplomats()
		a.Human = tc.human
		if tc.charisma {
			a.Wizard.EnableRetort(data.RetortCharismatic)
		}
		a.AwarePlayer(b)
		b.AwarePlayer(a)
		r, back := b.PlayerRelations[a], a.PlayerRelations[b]
		for _, side := range []*Relationship{r, back} {
			side.Treaty = data.TreatyWar
			side.VisibleRelation = -25
		}
		b.ReactToMastery(a, false, 220, 2)
		if r.VisibleRelation != -25 || back.VisibleRelation != -25 || r.TradeInterest != 0 || r.TreatyInterest != 0 || r.PeaceInterest != tc.peace || back.PeaceInterest != -tc.peace || back.ActionStrength != 0 || r.Hostility != HostilityWarlike {
			t.Errorf("wartime Mastery %+v, observer %+v actor %+v", tc, r, back)
		}
	}
}

func TestPassiveTreatyGains(t *testing.T) {
	for _, tc := range []struct {
		treaty data.TreatyType
		amount int
	}{{data.TreatyPact, 3}, {data.TreatyAlliance, 6}} {
		a, b := testDiplomats()
		a.Wizard.EnableRetort(data.RetortCharismatic)
		a.AwarePlayer(b)
		b.AwarePlayer(a)
		r, back := b.PlayerRelations[a], a.PlayerRelations[b]
		r.Treaty, back.Treaty = tc.treaty, tc.treaty
		a.advanceTreatyWith(b, 201, 2, func(n int) int {
			if n == 2 {
				return 0
			}
			return n - 1
		})
		if r.VisibleRelation != 2*tc.amount || back.VisibleRelation != r.VisibleRelation || r.PeaceInterest != tc.amount || r.PendingAction || back.PendingAction || back.ActionStrength != 0 {
			t.Errorf("spontaneous treaty gain %+v %+v", r, back)
		}
	}
}

func TestInterestRegrowthDependsOnColumn(t *testing.T) {
	human, rival := testDiplomats()
	for _, reversed := range []bool{false, true} {
		a, b := human.reaction(rival), rival.reaction(human)
		for _, r := range []*Relationship{a, b} {
			r.TreatyInterest, r.TradeInterest, r.PeaceInterest = -40, 35, -240
		}
		if reversed {
			rival.RecoverInterestWith(human)
		} else {
			human.RecoverInterestWith(rival)
		}
		if b.TreatyInterest != -30 || b.TradeInterest != 45 || b.PeaceInterest != -230 {
			t.Errorf("human column got extra recovery: %d, %d, %d", b.TreatyInterest, b.TradeInterest, b.PeaceInterest)
		}
		if a.TreatyInterest < -28 || a.TreatyInterest > -20 || a.TradeInterest < 46 || a.TradeInterest > 50 || a.PeaceInterest != -200 {
			t.Errorf("rival column recovery: %d, %d, %d", a.TreatyInterest, a.TradeInterest, a.PeaceInterest)
		}
		if human.IsAwareOf(rival) || rival.IsAwareOf(human) {
			t.Fatal("recovery made contact")
		}
	}
}

func TestTreatyClampPrecedesRecovery(t *testing.T) {
	human, rival := testDiplomats()
	human.AwarePlayer(rival)
	a, b := human.reaction(rival), rival.reaction(human)
	a.TreatyInterest, b.TreatyInterest, a.TradeInterest = 135, -220, 135
	ClampTreatyInterests([]*Player{human, rival})
	if a.TreatyInterest != 120 || b.TreatyInterest != -200 || a.TradeInterest != 135 || rival.IsAwareOf(human) {
		t.Fatal("treaty clamp affected other fields or missed one-way contact")
	}
	human.RecoverInterestWith(rival)
	if b.TreatyInterest != -190 {
		t.Fatalf("lower bound must be applied before monthly recovery, got %d", b.TreatyInterest)
	}
}

func TestTruceOutlivesTreatyChanges(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		human, rival := testDiplomats()
		human.SignTreaty(rival, data.TreatyNone)
		counter := human.PlayerRelations[rival].PeaceCounter
		first, second := human, rival
		if reverse {
			first, second = second, first
		}
		for _, treaty := range []data.TreatyType{data.TreatyPact, data.TreatyAlliance} {
			first.SignTreaty(second, treaty)
			first.BreakTreaty(second)
			if human.PlayerRelations[rival].Treaty != data.TreatyNone || human.PlayerRelations[rival].PeaceCounter != counter {
				t.Fatal("treaty break changed the peace countdown", reverse, treaty)
			}
		}
		first.DeclareWar(second)
		if human.PlayerRelations[rival].Treaty != data.TreatyWar || human.PlayerRelations[rival].PeaceCounter != counter ||
			!human.ProtectedFrom(rival) || rival.ProtectedFrom(human) {
			t.Fatal("declaration reversed or reset truce protection", reverse)
		}
	}
}
