package diplomacy

import (
	"fmt"
	"log"

	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// A standalone audience has just two participants. In a campaign the
// original variant roll uses all wizard slots, even before meeting them.
func (m *audienceMenu) open(cache *lbx.LbxCache, world World, year int, e *Envoy) bool {
	m.context = dialogue.Context{Player: m.you.Wizard.Name, Speaker: m.rival.Wizard.Name, Year: year, Wizards: 2}
	if w, ok := world.(interface{ DiplomaticPlayers() []*player.Player }); ok {
		m.wizards = w.DiplomaticPlayers()
		m.context.Wizards = len(m.wizards)
	}
	var err error
	m.archive, err = dialogue.Read(cache)
	if err != nil {
		log.Printf("Wizard dialogue: %v", err)
	}
	m.prompts = dialogue.ReadPrompts(cache.Base)
	if e == nil {
		msg, menu := m.opening()
		if msg.Group == 0 {
			return false
		}
		if menu {
			m.pause(m.line(msg), m.main, true)
		} else {
			m.pause(m.line(msg), m.exit, true)
		}
		return true
	}
	if e.Message.Group != 0 {
		if e.Message.Group == dialogue.Bounty {
			m.pause(m.line(dialogue.Message{Group: dialogue.Warm}), func() { m.pause(m.line(e.Message), m.exit, false) }, false)
		} else {
			m.pause(m.line(e.Message), m.exit, true)
		}
	} else if e.Notice != "" {
		m.pause(e.Notice, m.exit, true)
	} else {
		// Escape advances a visiting wizard's opening like a click.
		// No agreement is made until the player chooses it explicitly.
		m.pause(m.line(dialogue.Message{Group: dialogue.Warm}), func() { m.welcome(e) }, false)
	}
	return true
}

// Leave the choice of wording attached to the page, independent of
// repaints, animation, pausing and opening a spell's help.
func (m *audienceMenu) line(msg dialogue.Message) string {
	c := m.context
	c.Treaty, c.BrokenTreaty = m.opinion.Treaty, m.opinion.Dialogue.BrokenTreaty
	if text := m.archive.Text(msg, c, dice.IntN); text != "" {
		return text
	}
	return fallback(msg, c)
}

// A click anywhere acknowledges a speech. Escape backs out of a visit
// or acknowledges an intermediate page. It never accepts a proposal.
func (m *audienceMenu) pause(text string, next func(), leave bool) {
	m.page(text)
	m.leave = leave
	m.UI.LeftClick = next
	escape := next
	if leave {
		escape = m.exit
	}
	key := &ui.UIElement{Escape: func(*ui.UIElement) { escape() }}
	m.Elements = append(m.Elements, key)
	m.UI.AddElement(key)
}

func (m *audienceMenu) reply(msg dialogue.Message) {
	m.pause(m.line(msg), m.main, false)
}

func (m *audienceMenu) dismiss() {
	m.pause(m.line(dialogue.Message{Group: dialogue.Dismiss}), m.exit, true)
}

// A question has at most two answers, leaving the rest of the panel
// available to wrap the full text of the proposal.
func (m *audienceMenu) question(text string) {
	m.page(text)
	m.prose = true
}

// Keep incomplete or modified data sets playable. This path is never
// needed for an ordinary message in an intact Classic installation.
func fallback(msg dialogue.Message, c dialogue.Context) string {
	switch msg.Group {
	case dialogue.Warm, dialogue.Grudging:
		return "Greetings, " + c.Player + "."
	case dialogue.Refused, dialogue.Dismiss:
		return "I have heard enough. Come back another time."
	case dialogue.Thanks:
		return "I thank you for your tribute."
	case dialogue.OfferPact:
		return "I propose a wizard pact."
	case dialogue.OfferAlliance:
		return "I propose an alliance."
	case dialogue.DemandBreak:
		return "First, end your alliance with " + msg.Subject + "."
	case dialogue.OfferTrade:
		return "I wish to learn " + msg.Subject + "."
	case dialogue.OfferPeace:
		return "I propose peace."
	case dialogue.AcceptPact:
		return "We have a wizard pact."
	case dialogue.AcceptAlliance:
		return "We are now allies."
	case dialogue.AcceptPeace:
		return "We are at peace."
	case dialogue.RememberGift:
		return "I accept. I remember your gift of " + msg.Subject + "."
	case dialogue.JoinWar:
		return "I have declared war on " + msg.Subject + "."
	case dialogue.DropAlly:
		return "My alliance with " + msg.Subject + " is over."
	case dialogue.Reject, dialogue.Distrust:
		return "I cannot agree to those terms."
	case dialogue.Defy:
		return "Your threats mean nothing to me."
	case dialogue.PayGold:
		return fmt.Sprintf("Take %d gold and leave my people in peace.", msg.Gold)
	case dialogue.TeachSpell:
		return "I will teach you " + msg.Subject + " in exchange for peace."
	case dialogue.NoTrade:
		return "I see no exchange that would suit us both."
	case dialogue.War, dialogue.Whim, dialogue.EndOfPeace:
		return "I declare war on you."
	case dialogue.Broken, dialogue.Withdraw:
		return "Our agreement is over."
	case dialogue.NearCity:
		return "Keep your soldiers away from my cities."
	}
	if msg.Group >= dialogue.Introduction && msg.Group < dialogue.Introduction+6 {
		return "I am " + c.Speaker + ". Greetings, " + c.Player + "."
	}
	return "Your actions have angered me."
}
