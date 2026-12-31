package diplomacy

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func TestMessagePriority(t *testing.T) {
	r := &player.Relationship{Dialogue: player.DialogueState{
		FinalWar: true, Greeting: player.GreetingDue, Bounty: dialogue.Message{Group: dialogue.Bounty},
	}}
	check := func(want monthlyAction) {
		t.Helper()
		if got := chooseAction(r, player.Maniacal, func(int) int { t.Fatal("unexpected die"); return 0 }); got != want {
			t.Fatal(got, want)
		}
	}
	r.SetMessage(dialogue.Message{Group: dialogue.War})
	check(silent)
	r.Dialogue.FinalWar = false
	check(introduce)
	r.Dialogue.Greeting = player.GreetingDone
	check(reward)
	r.Dialogue.Bounty = dialogue.Message{}
	for _, group := range []dialogue.Group{dialogue.Withdraw, dialogue.War, dialogue.Whim, dialogue.EndOfPeace} {
		r.SetMessage(dialogue.Message{Group: group})
		check(keepMessage)
	}
	r.SetMessage(dialogue.Message{Group: dialogue.CityAttack})
	r.VisibleRelation, r.ActionStrength = -50, -3
	check(silent)
	r.HiddenRelation = -1
	for _, d := range []int{5, 6} {
		got := chooseAction(r, player.Maniacal, func(die int) int {
			if die != 75 {
				t.Fatal(die)
			}
			return d - 1
		})
		if (got == weighWarOrPeace) != (d == 5) {
			t.Fatal("d75 cutoff", d, got)
		}
	}
	r.Threats = 1
	check(weighWarOrPeace)
}

func TestMonthlyProposals(t *testing.T) {
	n := bargaining()
	r := n.opinion
	n.rival.Personality = player.Maniacal
	r.VisibleRelation, r.TradeInterest, r.TreatyInterest = 16, -132, 100
	first := func(int) int { return 0 }
	if offer := responseToPlayer(n.you, n.rival, 110, first); offer != nil {
		t.Fatal("wrong mood cutoff")
	}
	r.TradeInterest--
	if offer := responseToPlayer(n.you, n.rival, 110, first); offer == nil || offer.Message.Group != dialogue.OfferPact || r.Treaty != data.TreatyNone {
		t.Fatal("missing or prematurely accepted pact", offer)
	}
	r.SetMessage(dialogue.Message{Group: dialogue.Attack})
	r.ActionStrength = 100
	r.Threats = 1
	if offer := responseToPlayer(n.you, n.rival, 110, first); offer == nil || offer.Message.Group != dialogue.Attack || r.Threats != 0 {
		t.Fatal("forgiving a threat discarded the original notice", offer)
	}
	r.VisibleRelation = -70
	r.Treaty = data.TreatyWar
	r.PeaceInterest = 200
	r.ActionStrength = 0
	if offer := responseToPlayer(n.you, n.rival, 110, first); offer != nil {
		t.Fatal("peace without a reaction", offer)
	}
	r.ActionStrength = -50
	if offer := responseToPlayer(n.you, n.rival, 110, first); offer == nil || offer.Message.Group != dialogue.OfferPeace || offer.gold != 0 {
		t.Fatal("peace with no population", offer)
	}
	n.you.AddCity(&city.City{Population: 10000})
	n.rival.AddCity(&city.City{Population: 25000})
	n.rival.Gold = 0 // the offered amount depends on population and date
	if offer := responseToPlayer(n.you, n.rival, 174, func(d int) int {
		if d == 4 {
			return 1
		}
		return 0
	}); offer == nil || offer.Message.Group != dialogue.OfferPeace || offer.gold != 175 {
		t.Fatal("wrong population scale", offer)
	}
}

func TestDeclarationWording(t *testing.T) {
	for _, tc := range []struct {
		visible int
		treaty  data.TreatyType
		want    dialogue.Group
	}{
		{-1, data.TreatyNone, dialogue.War}, {0, data.TreatyNone, dialogue.EndOfPeace}, {20, data.TreatyPact, dialogue.Withdraw},
	} {
		n := bargaining()
		n.opinion.VisibleRelation, n.mirror.VisibleRelation = tc.visible, tc.visible
		n.opinion.Treaty, n.mirror.Treaty = tc.treaty, tc.treaty
		moveTowardsWar(n.you, n.rival, 2, func(int) int { return 0 })
		if n.opinion.Dialogue.Pending.Group != tc.want || n.opinion.ActionStrength != 10000 {
			t.Fatal(tc, n.opinion)
		}
	}
	n := bargaining()
	n.rival.Personality = player.Chaotic
	needForWar(sampleWorld{turn: 100}, n.you, n.you, n.rival, func(d int) int {
		if d == 300 {
			return 0
		}
		return d - 1
	})
	if n.opinion.Dialogue.Pending.Group != dialogue.Whim || n.opinion.ActionStrength != 2000 {
		t.Fatal(n.opinion)
	}
}
