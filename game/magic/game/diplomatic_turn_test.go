package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestInterestAfterLastAudience(t *testing.T) {
	for _, capacity := range []int{0, 1, 2} {
		g, human, rival, _ := conquestFixture()
		human.AwarePlayer(rival)
		r := human.PlayerRelations[rival]
		r.TreatyInterest = 100
		r.PendingAction, r.ActionStrength = true, -13
		r.TradeInterest = 50
		g.Model.Events = make(chan GameEvent, capacity)
		g.Model.deliverEnvoys([]*diplomacy.Envoy{{Rival: rival}, {Rival: rival}})
		for i := range capacity {
			if !r.PendingAction || r.ActionStrength != -13 {
				t.Fatal("lost the incident before the final audience")
			}
			if r.TradeInterest != 50 {
				t.Fatal("interest recovered before the last reply")
			}
			e := (<-g.Model.Events).(*GameEventDiplomacy)
			if i == 0 {
				r.TreatyInterest -= 30
			}
			if e.afterAudience == nil {
				t.Fatal("missing continuation")
			}
			e.afterAudience()
		}
		if r.PendingAction || r.ActionStrength != 0 {
			t.Fatal("incident persisted after diplomacy")
		}
		if r.TradeInterest != 60 || (capacity > 0 && r.TreatyInterest != 80) {
			t.Errorf("capacity %d: %+v", capacity, r)
		}
		r.TradeInterest = 50
		g.Model.deliverEnvoys(nil)
		if r.TradeInterest != 60 {
			t.Fatal("quiet month skipped recovery")
		}
	}
}

func TestMasteryOrderAndMaintenance(t *testing.T) {
	for _, tc := range []struct {
		turn         uint64
		level        data.DifficultySetting
		charisma     bool
		start, month int
	}{
		{200, data.DifficultyAverage, false, -50, -25},
		{201, data.DifficultyAverage, false, -25, -12},
		{201, data.DifficultyIntro, true, -25, -12},
		{201, data.DifficultyAverage, true, -12, -6},
		{201, data.DifficultyImpossible, true, -8, -4},
	} {
		g, caster, observer, _ := conquestFixture()
		caster.Human = false
		caster.AwarePlayer(observer)
		if tc.charisma {
			caster.Wizard.EnableRetort(data.RetortCharismatic)
		}
		m := g.Model
		m.TurnNumber, m.Settings.Difficulty = tc.turn, tc.level
		if tc.level == data.DifficultyIntro {
			g.Events = nil
		}
		s := spellbook.Spell{Name: "Spell of Mastery", Magic: data.ArcaneMagic, CastCost: 5000}
		g.orderRivalSpell(caster, s)
		g.orderRivalSpell(caster, s)
		if !caster.CastingSpell.IsSpellOfMastery() || g.Events != nil && len(g.Events) != 1 || observer.IsAwareOf(caster) {
			t.Fatal("unexpected order, duplicate warning or premature contact")
		}
		observer.AwarePlayer(caster)
		r, back := observer.PlayerRelations[caster], caster.PlayerRelations[observer]
		if r.VisibleRelation != tc.start || r.TradeInterest != tc.start || r.PeaceInterest != -12 {
			t.Errorf("order %+v, got %+v", tc, r)
		}
		// Reset opinion so the monthly trigger can be tested at neutral
		// relations independently of the first order's diminishing returns.
		r.VisibleRelation, back.VisibleRelation = 0, 0
		m.reactToMaintainedMagic()
		if r.VisibleRelation != tc.month || back.VisibleRelation != tc.month || r.TradeInterest != tc.start+tc.month || r.PeaceInterest != -18 {
			t.Errorf("maintenance %+v, got %+v", tc, r)
		}
		caster.InterruptCastingSpell()
		m.reactToMaintainedMagic()
		if r.VisibleRelation != tc.month {
			t.Fatal("continued after interruption")
		}
	}
}

func TestUnknownMasteryCasterStillWarns(t *testing.T) {
	g, caster, observer, _ := conquestFixture()
	caster.Human = false
	g.orderRivalSpell(caster, spellbook.Spell{Name: "Spell of Mastery", Magic: data.ArcaneMagic, CastCost: 5000})
	g.Model.reactToMaintainedMagic()
	if len(g.Events) != 1 || caster.IsAwareOf(observer) || observer.IsAwareOf(caster) {
		t.Fatal("a Mastery warning must not create contact")
	}
	caster.AwarePlayer(observer)
	observer.AwarePlayer(caster)
	r := observer.PlayerRelations[caster]
	if r.VisibleRelation != 0 || r.TradeInterest != 0 || r.PeaceInterest != 0 {
		t.Fatalf("got pre-contact penalty %+v", r)
	}
	g.Model.reactToMaintainedMagic()
	if r.VisibleRelation != -25 {
		t.Errorf("monthly penalty after contact %d, want -25", r.VisibleRelation)
	}
}

func TestSuppressionAndWindRelations(t *testing.T) {
	for _, tc := range []struct {
		spell         data.Enchantment
		cast, monthly int
	}{
		{data.EnchantmentSuppressMagic, -25, -2},
		{data.EnchantmentWindMastery, -4, 0},
	} {
		g, caster, rival, _ := conquestFixture()
		caster.AwarePlayer(rival)
		rival.AwarePlayer(caster)
		caster.AddEnchantment(tc.spell)
		g.ApplyGlobalEnchantment(tc.spell, caster)
		r := rival.PlayerRelations[caster]
		if r.VisibleRelation != tc.cast {
			t.Errorf("%v cast changed neutral opinion to %d, want %d", tc.spell, r.VisibleRelation, tc.cast)
		}
		// Compare each base change at the same starting opinion.
		r.VisibleRelation = 0
		g.Model.reactToMaintainedMagic()
		if r.VisibleRelation != tc.monthly {
			t.Errorf("%v upkeep changed neutral opinion to %d, want %d", tc.spell, r.VisibleRelation, tc.monthly)
		}
	}
}

func TestPassiveDiplomacyInExile(t *testing.T) {
	for _, humanAway := range []bool{false, true} {
		g, human, rival, _ := conquestFixture()
		human.Banished, rival.Banished = humanAway, !humanAway
		human.AwarePlayer(rival)
		rival.AwarePlayer(human)
		a, b := human.PlayerRelations[rival], rival.PlayerRelations[human]
		a.PeaceCounter = 1
		a.VisibleRelation, b.VisibleRelation = 0, 0
		a.StartingRelation, b.StartingRelation = 20, 20
		a.TreatyInterest, b.TradeInterest = 80, 80
		g.Model.AdvanceDiplomacy()
		if a.PeaceCounter != 0 || a.VisibleRelation < 1 || a.VisibleRelation > 2 || b.VisibleRelation != a.VisibleRelation ||
			a.TreatyInterest != 90 || b.TradeInterest != 90 || len(g.Events) > 0 {
			t.Fatalf("human in exile %t, relations %+v %+v, events %d", humanAway, a, b, len(g.Events))
		}
	}
}

func TestMaintainedOpinionDuringBanishment(t *testing.T) {
	for _, tc := range []struct {
		casterAway, observerAway, contact, defeated bool
		want                                        int
	}{
		{true, false, true, false, -2},
		{false, true, true, false, -2},
		{true, true, true, false, -2},
		{true, true, false, false, 0},
		{true, false, true, true, 0},
	} {
		g, caster, observer, _ := conquestFixture()
		if tc.contact {
			caster.AwarePlayer(observer)
		}
		observer.AwarePlayer(caster)
		caster.AddEnchantment(data.EnchantmentSuppressMagic)
		caster.Banished = tc.casterAway
		observer.Banished, observer.Defeated = tc.observerAway, tc.defeated
		g.Model.reactToMaintainedMagic()
		if got := observer.PlayerRelations[caster].VisibleRelation; got != tc.want {
			t.Errorf("monthly opinion %d for %+v", got, tc)
		}
	}
}

func TestGlobalOpinionOrder(t *testing.T) {
	g, caster, rival, _ := conquestFixture()
	caster.AwarePlayer(rival)
	rival.AwarePlayer(caster)
	caster.AddEnchantment(data.EnchantmentAuraOfMajesty)
	caster.AddEnchantment(data.EnchantmentEternalNight)
	g.Model.reactToMaintainedMagic()
	// Eternal Night takes opinion to -1, then the positive Aura doubles.
	if got := rival.PlayerRelations[caster].VisibleRelation; got != 1 {
		t.Error("monthly global order", got)
	}
	if r := caster.PlayerRelations[rival]; r.ActionStrength != -1 || !r.PendingAction || rival.PlayerRelations[caster].PendingAction {
		t.Errorf("passive spell changed audience response %+v", r)
	}
}

func TestDefendedTownIncident(t *testing.T) {
	for _, tc := range []struct {
		capital, outpost, war bool
		score, interest       int
	}{
		{true, false, false, -60, -15},
		{false, false, false, -20, -5},
		{false, true, false, 0, 0},
		{true, false, true, -25, -7},
	} {
		g, a, b, _ := conquestFixture()
		c := conquestTown(b, 2, tc.capital)
		c.Outpost = tc.outpost
		a.AwarePlayer(b)
		b.AwarePlayer(a)
		r := b.PlayerRelations[a]
		if tc.war {
			r.Treaty = data.TreatyWar
			r.VisibleRelation = -25
		}
		g.Model.defendedTown(a, b, c)
		if r.VisibleRelation != tc.score || r.PeaceInterest != tc.interest || !b.OwnsCity(c) || a.OwnsCity(c) {
			t.Errorf("town %+v reaction %+v", tc, r)
		}
	}
}
