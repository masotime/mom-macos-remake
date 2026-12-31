package diplomacy

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func lowestInterest(r *player.Relationship) int {
	return min(r.PeaceInterest, r.TradeInterest, r.TreatyInterest)
}

// 1.31 uses the same mood for a visit and a turn-end message, but
// subtracts visible relations in the first test and adds them in the second.
func mood(r *player.Relationship, personality player.Personality) int {
	return r.HiddenRelation + r.VisibleRelation + lowestInterest(r) + personality.Modifier()
}

// The bool indicates whether this page opens the negotiation menu. Calling
// on a wizard with an outstanding complaint shows only that complaint.
// The monthly pass still needs the original message and reaction.
func (n negotiation) opening() (dialogue.Message, bool) {
	r := n.opinion
	if r.Dialogue.FinalWar {
		return dialogue.Message{}, false
	}
	switch r.Dialogue.Pending.Group {
	case dialogue.Thanks, dialogue.RememberGift:
		return dialogue.Message{}, false
	case 0:
	default:
		return r.Dialogue.Pending, false
	}
	score := mood(r, n.rival.Personality)
	if score-r.VisibleRelation <= -100 {
		return dialogue.Message{Group: dialogue.Refused}, false
	}
	if score <= -50 {
		return dialogue.Message{Group: dialogue.Grudging}, true
	}
	return dialogue.Message{Group: dialogue.Warm}, true
}

// Only a proposal can spend a memory. Accepting terms can recall a
// previous spell gift, even if the new offer concerns a different wizard.
func (n negotiation) proposalReply(kind proposal, target *player.Player, accepted bool, roll func(int) int) dialogue.Message {
	state := &n.opinion.Dialogue
	if !accepted {
		if state.Reply.Group != 0 && roll(2) == 0 {
			reply := state.Reply
			state.Reply = dialogue.Message{}
			return reply
		}
		if state.BrokenTreaty != data.TreatyNone && roll(4) == 0 {
			state.BrokenTreaty = data.TreatyNone
			return dialogue.Message{Group: dialogue.Distrust}
		}
		return dialogue.Message{Group: dialogue.Reject}
	}
	if roll(4) == 0 && state.SpellGift != "" {
		gift := state.SpellGift
		state.SpellGift = ""
		return dialogue.Message{Group: dialogue.RememberGift, Subject: gift}
	}
	reply := dialogue.Message{Group: [...]dialogue.Group{
		pact: dialogue.AcceptPact, alliance: dialogue.AcceptAlliance, peace: dialogue.AcceptPeace,
		attackRival: dialogue.JoinWar, breakAlliance: dialogue.DropAlly,
	}[kind]}
	if target != nil {
		reply.Subject = target.Wizard.Name
	}
	return reply
}
