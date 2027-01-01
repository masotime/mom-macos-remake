package diplomacy

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

type audienceMenu struct {
	*Talk
	negotiation
	speak   func()
	exit    func()
	archive dialogue.Archive
	prompts dialogue.Prompts
	current dialogue.Line
	context dialogue.Context
	wizards []*player.Player
}

func (m *audienceMenu) page(title string) {
	m.present(m.prompts.Heading(title))
}

func (m *audienceMenu) present(line dialogue.Line) {
	m.current = line
	m.speak()
	m.Clear()
	m.SetTitle(line.Text)
}

func (m *audienceMenu) main() {
	// DOS makes a fresh draw here, before the patience check. The
	// actual tribute submenu makes a separate draw with its own price.
	gifts := hasOffer(m.you, m.rival)
	if m.impatient() {
		m.dismiss()
		return
	}
	m.page(m.prompts.Main)
	menu := m.prompts.Options().Main
	war := m.opinion.Treaty == data.TreatyWar
	m.AddItem(menu[0], true, m.treaties)
	m.AddItem(menu[1], !war, m.pressure)
	m.AddItem(menu[2], gifts || m.you.Gold >= 25, m.tribute)
	m.AddItem(menu[3], !war, m.trade)
	m.addExit(menu[4], m.exit)
}

func (m *audienceMenu) treaties() {
	m.page(m.prompts.Treaty)
	options := m.prompts.Options()
	for kind, label := range options.Treaties[:3] {
		treaty := proposal(kind)
		allowed := m.opinion.Treaty == data.TreatyNone
		if treaty == alliance {
			allowed = allowed || m.opinion.Treaty == data.TreatyPact
		}
		if treaty == peace {
			allowed = m.opinion.Treaty == data.TreatyWar
		}
		m.AddItem(label, allowed, func() { m.propose(treaty, nil) })
	}
	for _, kind := range []proposal{attackRival, breakAlliance} {
		var targets []*player.Player
		players := m.wizards
		if players == nil {
			players = m.you.GetKnownPlayers()
		}
		for _, p := range players {
			if p == m.rival || p == m.you {
				continue
			}
			// The opinion threshold for dropping an ally is a
			// refusal at the audience, not a disabled target.
			if kind == breakAlliance && !p.Defeated && !p.Banished && m.you.IsAwareOf(p) && hasTreaty(m.rival, p, data.TreatyAlliance) {
				targets = append(targets, p)
			} else if _, ok := m.difficulty(kind, p); ok {
				targets = append(targets, p)
			}
		}
		m.AddItem(options.Treaties[kind], len(targets) > 0, func() {
			if kind == breakAlliance {
				m.page(m.prompts.AllyTarget)
			} else {
				m.page(m.prompts.WarTarget)
			}
			for _, target := range targets {
				m.AddItem(target.Wizard.Name, true, func() { m.propose(kind, target) })
			}
			m.addExit(options.Cancel, m.main)
		})
	}
	m.addExit(options.Cancel, m.main)
}

func (m *audienceMenu) propose(kind proposal, target *player.Player) {
	answer := m.consider(kind, target)
	commit := func() {
		if !m.sign(kind, target, answer) {
			m.pause(dialogue.Line{Text: "Our terms are no longer valid."}, m.main, false)
			return
		}
		m.reply(m.proposalReply(kind, target, true, dice.IntN))
	}
	switch {
	case answer.accepted:
		commit()
	case answer.gold > 0 || answer.spell.Valid():
		m.question(m.prompts.RequestLine(answer.gold, answer.spell.Name, dice.IntN))
		options := m.prompts.Options()
		m.AddItem(options.Agree, true, commit)
		if answer.spell.Valid() && scale.HD {
			m.Elements[len(m.Elements)-1].RightClick = m.describe(answer.spell)
		}
		m.addExit(options.Cancel, m.main)
	default:
		m.reply(m.proposalReply(kind, target, false, dice.IntN))
	}
}

func (m *audienceMenu) pressure() {
	m.page(m.prompts.Actions)
	options := m.prompts.Options()
	confirmBreak := func() {
		m.page("End your agreement with " + m.rival.Wizard.Name + "?")
		m.AddItem("Break treaty", true, func() {
			m.endAgreement()
			m.reply(dialogue.Message{Group: dialogue.Broken})
		})
		m.addExit("Back", m.pressure)
	}
	m.AddItem(options.BreakPact, m.opinion.Treaty == data.TreatyPact, confirmBreak)
	m.AddItem(options.BreakAlliance, m.opinion.Treaty == data.TreatyAlliance, confirmBreak)
	m.AddItem(options.Threaten, true, func() {
		m.page("A threat may provoke war.")
		m.AddItem("Make the demand", true, func() { m.reply(m.threaten(dice.IntN)) })
		m.addExit("Back", m.pressure)
	})
	m.addExit(options.Cancel, func() {
		// The DOS penalty is for leaving this menu, even via Escape
		// or Forget It. A cancelled HD confirmation stays in the menu.
		m.adjustInterests(100)
		m.main()
	})
}

func (m *audienceMenu) tribute() {
	m.page(m.prompts.Tribute)
	amounts := tributeAmounts(m.rival.Gold)
	for i, gold := range amounts {
		m.AddItem(fmt.Sprintf("%d gold", gold), gold <= m.you.Gold, func() {
			if m.giveGold(i, dice.IntN(3)+1) {
				m.reply(dialogue.Message{Group: dialogue.Thanks})
			} else {
				m.main()
			}
		})
	}
	options := m.prompts.Options()
	m.AddItem(options.Spells, true, func() {
		// WIZARDS.EXE 0x66df4 uses the loop index left after listing
		// gold amounts. A previous exchange can therefore cause reply 71.
		minimum := int(m.you.ExchangePrices[len(amounts)])
		spells := offers(m.you, m.rival, minimum, 4)
		if len(spells) == 0 {
			m.dismiss()
			return
		}
		m.page(m.prompts.Tribute)
		for _, s := range spells {
			m.addSpell(s, func() {
				if m.giveSpell(s) {
					m.reply(dialogue.Message{Group: dialogue.Thanks})
				} else {
					m.main()
				}
			})
		}
		m.addExit(options.Cancel, m.main)
	})
	m.addExit(options.Cancel, m.main)
}

func (m *audienceMenu) trade() {
	choices := m.exchanges()
	if len(choices) == 0 {
		m.finishExchange()
		m.reply(dialogue.Message{Group: dialogue.NoTrade})
		return
	}
	cancel := m.prompts.Options().Cancel
	finish := func() {
		m.finishExchange()
		m.main()
	}
	var choose func()
	choose = func() {
		m.page(m.prompts.Learn)
		for _, choice := range choices {
			m.addSpell(choice.receive, func() {
				m.page(m.prompts.Pay)
				for _, give := range choice.payments {
					m.addSpell(give, func() {
						m.page("Trade " + give.DisplayName() + " for " + choice.receive.DisplayName() + "?")
						if scale.HD {
							m.showOffer(give, choice.receive)
						}
						m.AddItem("Yes", true, func() {
							traded := m.exchange(choice, give)
							m.finishExchange()
							if traded {
								m.main()
							} else {
								m.pause(dialogue.Line{Text: "That exchange is no longer possible."}, m.main, false)
							}
						})
						m.addExit("Decline", choose)
					})
				}
				m.addExit(cancel, finish)
			})
		}
		m.addExit(cancel, finish)
	}
	choose()
}
