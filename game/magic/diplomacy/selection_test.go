package diplomacy

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func TestAudienceOpening(t *testing.T) {
	n := bargaining()
	for p := player.Maniacal; p <= player.Peaceful; p++ {
		n.rival.Personality = p
		for _, tc := range []struct {
			interest, visible int
			want              dialogue.Group
			menu              bool
		}{
			{-100, 100, dialogue.Refused, false},
			{-99, 49, dialogue.Grudging, true},
			{-99, 50, dialogue.Warm, true},
			{0, -50, dialogue.Grudging, true},
			{0, -49, dialogue.Warm, true},
		} {
			for i := range 3 {
				r := n.opinion
				*r = player.Relationship{VisibleRelation: tc.visible, HiddenRelation: -p.Modifier(), Treaty: data.TreatyWar}
				*[3]*int{&r.TradeInterest, &r.TreatyInterest, &r.PeaceInterest}[i] = tc.interest
				got, menu := n.opening()
				if got.Group != tc.want || menu != tc.menu {
					t.Fatalf("personality %v, %+v: %v, menu %v", p, *r, got, menu)
				}
			}
		}
	}
	r := n.opinion
	r.TradeInterest = -101
	r.HiddenRelation = 0
	if m, menu := n.opening(); m.Group != dialogue.Grudging || !menu || !n.impatient() {
		t.Fatal("a greeting can be followed by dismissal")
	}
	r.Dialogue.Pending = dialogue.Message{Group: dialogue.CitySpell, City: "Harbor", Subject: "Curse"}
	before := *r
	if m, menu := n.opening(); m != before.Dialogue.Pending || menu || *r != before {
		t.Fatal("complaint must take priority without consuming it")
	}
	r.Dialogue.FinalWar = true
	if m, menu := n.opening(); m.Group != 0 || menu {
		t.Fatal("final war")
	}
}

func TestProposalMemories(t *testing.T) {
	n := bargaining()
	state := &n.opinion.Dialogue
	state.SpellGift = "Gift"
	state.BrokenTreaty = data.TreatyPact
	state.Reply = dialogue.Message{Group: 61, City: "Harbor"}
	first := func(int) int { return 0 }
	last := func(n int) int { return n - 1 }
	if m := n.proposalReply(pact, nil, false, last); m.Group != dialogue.Reject || state.Reply.Group == 0 || state.BrokenTreaty == data.TreatyNone {
		t.Fatal("forgot unused memories", m)
	}
	if m := n.proposalReply(pact, nil, false, first); m.Group != 61 || m.City != "Harbor" || state.Reply.Group != 0 || state.BrokenTreaty == data.TreatyNone {
		t.Fatal("stored refusal first", m)
	}
	if m := n.proposalReply(peace, nil, false, first); m.Group != dialogue.Distrust || state.BrokenTreaty != data.TreatyNone {
		t.Fatal("broken treaty", m)
	}
	n.rival.Wizard.Name = "Target"
	for kind, group := range []dialogue.Group{dialogue.AcceptPact, dialogue.AcceptAlliance, dialogue.AcceptPeace, dialogue.JoinWar, dialogue.DropAlly} {
		var target *player.Player
		if proposal(kind) == attackRival || proposal(kind) == breakAlliance {
			target = n.rival
		}
		if m := n.proposalReply(proposal(kind), target, true, last); m.Group != group || (target != nil && m.Subject != "Target") {
			t.Fatal(kind, m)
		}
	}
	if m := n.proposalReply(alliance, nil, true, first); m.Group != dialogue.RememberGift || m.Subject != "Gift" || state.SpellGift != "" {
		t.Fatal("spell tribute", m)
	}
	if m := n.proposalReply(alliance, nil, true, first); m.Group != dialogue.AcceptAlliance {
		t.Fatal("repeated memory", m)
	}
}
