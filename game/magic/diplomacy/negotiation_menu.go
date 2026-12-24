package diplomacy

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

type audienceMenu struct {
	*Talk
	negotiation
	speak func()
	exit  func()
}

func (m *audienceMenu) page(title string) {
	m.speak()
	m.Clear()
	m.SetTitle(title)
}

func (m *audienceMenu) reply(text string) {
	m.page(text)
	m.addExit("Continue", m.main)
}

func (m *audienceMenu) main() {
	if m.impatient() {
		m.page("I have heard enough. Come back another time.")
		m.addExit("Good Bye", m.exit)
		return
	}
	m.page("How may I serve you?")
	war := m.opinion.Treaty == data.TreatyWar
	m.AddItem("Propose Treaty", true, m.treaties)
	m.AddItem("Threaten/Break Treaty", !war, m.pressure)
	give, receive := hasOffer(m.you, m.rival), hasOffer(m.rival, m.you)
	m.AddItem("Offer Tribute", give || (m.you.Gold >= 25 && m.rival.Gold >= 25), m.tribute)
	if give && receive {
		m.AddItem("Exchange spells", !war, m.trade)
	} else {
		m.AddItem("No spells to exchange", false, nil)
	}
	m.addExit("Good Bye", m.exit)
}

func (m *audienceMenu) treaties() {
	m.page("Which treaty do you propose?")
	for kind, label := range []string{"Wizard Pact", "Alliance", "Peace Treaty"} {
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
		for _, p := range m.you.GetKnownPlayers() {
			if p == m.rival || p == m.you {
				continue
			}
			if _, ok := m.difficulty(kind, p); ok {
				targets = append(targets, p)
			}
		}
		label := "Declare war on another wizard"
		if kind == breakAlliance {
			label = "Break another alliance"
		}
		m.AddItem(label, len(targets) > 0, func() {
			m.page("Which wizard?")
			for _, target := range targets {
				m.AddItem(target.Wizard.Name, true, func() { m.propose(kind, target) })
			}
			m.addExit("Back", m.treaties)
		})
	}
	m.addExit("Back", m.main)
}

func (m *audienceMenu) propose(kind proposal, target *player.Player) {
	answer := m.consider(kind, target)
	commit := func() {
		if !m.sign(kind, target, answer) {
			m.reply("Our terms are no longer valid.")
			return
		}
		switch kind {
		case pact:
			m.reply("We have a wizard pact.")
		case alliance:
			m.reply("We are now allies.")
		case peace:
			m.reply(fmt.Sprintf("We are at peace. Our truce lasts %d turns.", m.opinion.PeaceCounter))
		case attackRival:
			m.reply("I have declared war on " + target.Wizard.Name + ".")
		case breakAlliance:
			m.reply("My alliance with " + target.Wizard.Name + " is over.")
		}
	}
	switch {
	case answer.accepted:
		commit()
	case answer.gold > 0 || answer.spell.Valid():
		if answer.spell.Valid() {
			m.page("I will agree if you teach me this spell.")
			m.addSpell(answer.spell, commit)
		} else {
			m.page("I will agree on one condition.")
			m.AddItem(fmt.Sprintf("Pay %d gold", answer.gold), true, commit)
		}
		m.addExit("Decline", m.main)
	default:
		m.reply("I cannot agree to those terms.")
	}
}

func (m *audienceMenu) pressure() {
	m.page("What do you intend to do?")
	m.AddItem("Demand tribute", true, func() {
		m.page("A threat may provoke war.")
		m.AddItem("Make the demand", true, func() { m.reply(m.threaten(dice.IntN)) })
		m.addExit("Back", m.pressure)
	})
	if m.opinion.Treaty == data.TreatyPact || m.opinion.Treaty == data.TreatyAlliance {
		m.AddItem("Break our treaty", true, func() {
			m.page("End your agreement with " + m.rival.Wizard.Name + "?")
			m.AddItem("Break treaty", true, func() {
				m.endAgreement()
				m.reply("Our agreement is over.")
			})
			m.addExit("Back", m.pressure)
		})
	}
	m.addExit("Back", m.main)
}

func (m *audienceMenu) tribute() {
	m.page("What do you offer as tribute?")
	for i, gold := range tributeAmounts(m.rival.Gold) {
		m.AddItem(fmt.Sprintf("%d gold", gold), gold <= m.you.Gold, func() {
			if m.giveGold(i, dice.IntN(3)+1) {
				m.reply("I thank you for your gold.")
			} else {
				m.main()
			}
		})
	}
	m.AddItem("Spells", hasOffer(m.you, m.rival), func() {
		m.page("Which spell will you offer?")
		for _, s := range offers(m.you, m.rival, 0, 4) {
			m.addSpell(s, func() {
				if m.giveSpell(s) {
					m.reply("I thank you for sharing your knowledge.")
				} else {
					m.main()
				}
			})
		}
		m.addExit("Back", m.tribute)
	})
	m.addExit("Back", m.main)
}

func (m *audienceMenu) trade() {
	choices := m.exchanges()
	if len(choices) == 0 {
		m.finishExchange()
		m.reply("I see no exchange that would suit us both.")
		return
	}
	var choose func()
	choose = func() {
		m.page("Which spell do you wish to learn?")
		for _, choice := range choices {
			m.addSpell(choice.receive, func() {
				m.page("What will you teach me for " + choice.receive.DisplayName() + "?")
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
								m.reply("We have an agreement.")
							} else {
								m.reply("That exchange is no longer possible.")
							}
						})
						m.addExit("Decline", choose)
					})
				}
				m.addExit("Back", choose)
			})
		}
		m.addExit("Back", func() {
			m.finishExchange()
			m.main()
		})
	}
	choose()
}
