package diplomacy

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func bargaining() negotiation {
	human := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, true, 4, 4, nil, nil)
	ai := player.MakePlayer(setup.WizardCustom{Banner: data.BannerGreen}, false, 4, 4, nil, nil)
	return newNegotiation(human, ai, 1405, nil)
}

type fortressWorld struct{}

func (fortressWorld) GetTurnNumber() uint64 { return 100 }
func (fortressWorld) FindStacksOnContinent(_, _ int, _ data.Plane, p *player.Player) []*player.UnitStack {
	return p.Stacks
}

func fortressBargaining() negotiation {
	n := bargaining()
	fortress := city.MakeCity("Capital", 2, 2, data.RaceHighMen, nil, nil, nil, nil)
	fortress.AddBuilding(building.BuildingFortress)
	n.rival.AddCity(fortress)
	n.you.AddUnit(units.MakeOverworldUnit(units.WarBear, 3, 1, data.PlaneArcanus))
	n.rival.Stacks = []*player.UnitStack{player.MakeUnitStackFromUnits([]units.StackUnit{hero.MakeHeroSimple(hero.HeroTorin)})}
	return newNegotiation(n.you, n.rival, 1405, fortressWorld{})
}

func TestBargainingIncludesSummonsAndTheChosen(t *testing.T) {
	n := fortressBargaining()
	if n.invading != 70 || n.defending != 600 {
		t.Fatalf("fortress pressure %d against %d", n.invading, n.defending)
	}
}

func TestTreatyThresholdAndConsideration(t *testing.T) {
	n := bargaining()
	for _, tt := range []struct {
		kind             proposal
		threshold, price int
	}{{pact, 10, 75}, {alliance, 50, 125}} {
		n.opinion.VisibleRelation = tt.threshold
		if n.consider(tt.kind, nil).accepted || n.opinion.TreatyInterest != 0 {
			t.Fatal("threshold roll or interest changed")
		}
		n.opinion.VisibleRelation++
		if d, ok := n.difficulty(tt.kind, nil); !ok || d != tt.price {
			t.Fatalf("proposal %v %d, %v", tt.kind, d, ok)
		}
	}
	n.opinion.TreatyInterest = 100
	n.rival.Personality = player.Lawful
	n.invading, n.defending = 100, 100
	if got := n.proposalScore(125, 12); got != 128 {
		t.Errorf("proposal %d", got)
	}
	r := n.consider(alliance, nil)
	if !r.accepted || !n.sign(alliance, nil, r) || n.opinion.Treaty != data.TreatyAlliance || n.mirror.Treaty != data.TreatyAlliance {
		t.Fatal("mutual alliance")
	}
	if n.opinion.TreatyInterest < 40 || n.opinion.TreatyInterest > 69 || n.opinion.TradeInterest != -10 {
		t.Fatal("interest changes")
	}
}

func TestProposingPeace(t *testing.T) {
	for _, interest := range []int{180, -240} {
		n := bargaining()
		r := n.opinion
		r.Treaty, n.mirror.Treaty = data.TreatyWar, data.TreatyWar
		r.TreatyInterest, r.TradeInterest, r.PeaceInterest = interest, 40, -interest
		answer := n.consider(peace, nil)
		if answer.accepted != (interest > 0) {
			t.Fatalf("peace should use treaty interest (%d)", interest)
		}
		if answer.accepted && !n.sign(peace, nil, answer) {
			t.Fatal("accepted peace")
		}
		if spent := interest - r.TreatyInterest; spent < 51 || spent > 80 || r.TradeInterest != 10 || r.PeaceInterest != -interest-30 {
			t.Errorf("interest after peace proposal (%d) = %+v", interest, r)
		}
	}
}

func TestPeaceAndWar(t *testing.T) {
	n := bargaining()
	n.you.DeclareWar(n.rival)
	if !n.impatient() || n.opinion.VisibleRelation > -76 || n.opinion.VisibleRelation != n.mirror.VisibleRelation || n.mirror.Treaty != data.TreatyWar {
		t.Fatal("war state")
	}
	if _, ok := n.difficulty(alliance, nil); ok {
		t.Fatal("alliance during war")
	}
	if d, ok := n.difficulty(peace, nil); !ok || d != 60 {
		t.Fatal("peace during war")
	}
	old := n.opinion.VisibleRelation
	n.you.SignTreaty(n.rival, data.TreatyNone)
	turns := n.opinion.PeaceCounter
	if n.opinion.Treaty != data.TreatyNone || n.mirror.Treaty != data.TreatyNone || n.mirror.VisibleRelation != old+40 || turns < 8 || turns > 13 || !n.you.ProtectedFrom(n.rival) {
		t.Errorf("peace %+v", n.opinion)
	}
	for i := range turns {
		n.you.AdvanceTreatyWith(n.rival, uint64(i), 2)
		n.you.DriftWith(n.rival, uint64(i))
		n.you.RecoverInterestWith(n.rival)
		if n.opinion.PeaceCounter != turns-i-1 || n.opinion.VisibleRelation != n.mirror.VisibleRelation {
			t.Fatal("counter or drift")
		}
	}
	if n.you.ProtectedFrom(n.rival) {
		t.Fatal("truce stuck")
	}
}

func TestConditionalPactPayment(t *testing.T) {
	n := bargaining()
	n.opinion.VisibleRelation = 11
	n.you.Gold = 49
	if n.sign(pact, nil, response{gold: 50}) || n.opinion.Treaty != data.TreatyNone || n.you.Gold != 49 {
		t.Fatal("invalid payment accepted")
	}
	n.you.Gold = 50
	if !n.sign(pact, nil, response{gold: 50}) || n.you.Gold != 0 || n.rival.Gold != 50 || !n.rival.ProtectedFrom(n.you) || !n.you.ProtectedFrom(n.rival) {
		t.Fatal("pact not honored")
	}
	n.you.BreakTreaty(n.rival)
	if n.you.ProtectedFrom(n.rival) || n.rival.ProtectedFrom(n.you) {
		t.Fatal("pact still in force")
	}
}

func TestTributeAndSpells(t *testing.T) {
	n := bargaining()
	n.you.Gold, n.rival.Gold = 125, 125
	n.you.Wizard.EnableRetort(data.RetortCharismatic)
	if !n.giveGold(3, 3) || n.opinion.VisibleRelation != 9 || n.mirror.VisibleRelation != 9 || n.you.Gold != 0 || n.rival.Gold != 250 {
		t.Fatalf("gold tribute %+v", n)
	}
	if n.giveGold(0, 3) {
		t.Fatal("overdraft")
	}
	n.you.Wizard.AddMagicLevel(data.NatureMagic, 1)
	n.rival.Wizard.AddMagicLevel(data.NatureMagic, 1)
	a := spellbook.Spell{Name: "Test A", Magic: data.NatureMagic, ResearchCost: 300}
	b := spellbook.Spell{Name: "Test B", Magic: data.NatureMagic, ResearchCost: 150}
	n.you.KnownSpells.AddSpell(a)
	n.rival.KnownSpells.AddSpell(b)
	if n.you.SpellTradeValue(b) != 225 {
		t.Error("unknown")
	}
	n.you.ResearchPoolSpells.AddSpell(b)
	if n.you.SpellTradeValue(b) != 150 {
		t.Error("pool")
	}
	n.you.ResearchCandidateSpells.AddSpell(b)
	if n.you.SpellTradeValue(b) != 135 {
		t.Error("candidate")
	}
	choices := n.exchanges()
	if len(choices) != 1 || len(choices[0].payments) != 1 || choices[0].receive.Name != b.Name || choices[0].payments[0].Name != a.Name {
		t.Fatal("choices reversed")
	}
	if n.exchange(choices[0], b) || !n.exchange(choices[0], a) || !n.rival.KnownSpells.Contains(a) || !n.you.KnownSpells.Contains(b) || n.exchange(choices[0], a) {
		t.Fatal("exchange validation or transfer failed")
	}
	if n.opinion.ActionStrength != 0 || n.opinion.PendingAction || n.mirror.PendingAction {
		t.Fatal("a generous payment triggered another audience")
	}
	if n.opinion.VisibleRelation != 19 {
		t.Fatalf("more valuable gift with Charismatic: %+v", n.opinion)
	}
}

func testAudience(t *testing.T, n negotiation) *audienceMenu {
	t.Helper()
	old := scale.HD
	scale.HD = true
	t.Cleanup(func() { scale.HD = old })
	return &audienceMenu{
		Talk:        &Talk{UI: &ui.UI{Elements: make(map[ui.UILayer][]*ui.UIElement)}},
		negotiation: n,
		speak:       func() {},
		exit:        func() {},
	}
}

func TestExchangeInterestOnExit(t *testing.T) {
	for _, path := range []string{"none", "back", "even", "generous"} {
		t.Run(path, func(t *testing.T) {
			n := bargaining()
			n.rival.Personality = player.Lawful
			r := n.opinion
			cost := 100
			if path == "generous" {
				cost = 200
				n.mirror.TradeInterest = 120
			}
			if path == "none" {
				r.TradeInterest = 120
			} else {
				n.you.KnownSpells.AddSpell(spellbook.Spell{Name: "A", Magic: data.ArcaneMagic, ResearchCost: cost})
				n.rival.KnownSpells.AddSpell(spellbook.Spell{Name: "B", Magic: data.ArcaneMagic, ResearchCost: 100})
			}
			m := testAudience(t, n)
			m.trade()
			if path == "none" {
				if r.TradeInterest != 50 || r.TreatyInterest != -30 || r.PeaceInterest != -30 {
					t.Fatalf("no matches: %+v", r)
				}
				return
			}
			if len(m.Items) != 2 {
				t.Fatal("expected a single pair of spells")
			}
			if path == "back" {
				back := m.Elements[len(m.Elements)-1]
				back.Escape(back)
			} else {
				m.Items[0].Action() // receive
				m.Items[0].Action() // pay
				m.Items[0].Action() // confirm
			}
			if path == "generous" {
				// The reaction copies the partner's two interests before the final charge.
				if r.TradeInterest != 50 || r.TreatyInterest != -25 || r.PeaceInterest != -60 {
					t.Fatalf("generous offer: %+v", r)
				}
			} else if r.TradeInterest < -110 || r.TradeInterest > -61 || r.TreatyInterest != -40 || r.PeaceInterest != -40 {
				t.Fatalf("closing the exchange: %+v", r)
			}
		})
	}
}

func TestTributeAboveReserveLimit(t *testing.T) {
	// Imported treasuries can still contain the headroom above 30,000.
	for _, tc := range []struct {
		reserve int
		want    []int
	}{
		{24, nil},
		{75, []int{25, 50, 75}},
		{30256, []int{7550, 15125, 22675, 30250}},
		{32767, []int{8000, 16000, 24000, 32000}},
	} {
		if got := tributeAmounts(tc.reserve); !slices.Equal(got, tc.want) {
			t.Errorf("treasury %d offers %v, want %v", tc.reserve, got, tc.want)
		}
	}
}

func TestThirdPartyRequests(t *testing.T) {
	n := bargaining()
	n.opinion.VisibleRelation = 65
	other := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 4, 4, nil, nil)
	n.rival.SignTreaty(other, data.TreatyAlliance)
	if _, ok := n.difficulty(breakAlliance, other); ok {
		t.Error("revealed unknown third party")
	}
	n.you.AwarePlayer(other)
	if !n.sign(breakAlliance, other, response{accepted: true}) || n.rival.ProtectedFrom(other) {
		t.Fatal("alliance not broken")
	}
	if !n.sign(attackRival, other, response{accepted: true}) || other.PlayerRelations[n.rival].Treaty != data.TreatyWar {
		t.Fatal("third party war")
	}
}

func TestBothWizardsNeedBooksToOfferRealmSpells(t *testing.T) {
	n := bargaining()
	s := spellbook.Spell{Name: "Gift", Magic: data.NatureMagic, ResearchCost: 30}
	n.you.KnownSpells.AddSpell(s)
	n.rival.Wizard.AddMagicLevel(s.Magic, 2)
	if hasOffer(n.you, n.rival) || len(offers(n.you, n.rival, 0, 1)) != 0 || n.giveSpell(s) || n.rival.KnownSpells.Contains(s) {
		t.Fatal("offered a spell from a realm with no books on the giver's side")
	}
	n.you.Wizard.AddMagicLevel(s.Magic, 1)
	if !hasOffer(n.you, n.rival) || !n.giveSpell(s) || !n.rival.KnownSpells.Contains(s) {
		t.Fatal("shared realm did not enable tribute")
	}
}

func TestThreatStartsWarBeforeInterestLoss(t *testing.T) {
	n := bargaining()
	n.invading, n.defending = 75, 240
	r := n.opinion
	r.ActionStrength = -3
	if msg := n.threaten(func(die int) int { return die - 1 }); msg.Group != dialogue.War {
		t.Fatal("wrong response to provocation", msg)
	}
	if r.ActionStrength != -8 || r.Threats != 1 || r.Treaty != data.TreatyWar {
		t.Fatal("missing threat reaction", r)
	}
	if r.TreatyInterest != -300 || r.PeaceInterest != -230 || r.TradeInterest != -300 {
		t.Fatal("lost audience cost when war started", r)
	}
	if n.mirror.TreatyInterest != -200 || n.mirror.PeaceInterest != -130 || n.mirror.TradeInterest != -200 {
		t.Fatal("charged both parties for the demand", n.mirror)
	}
}

func TestEndingAgreementAtAudience(t *testing.T) {
	for _, kind := range []data.TreatyType{data.TreatyPact, data.TreatyAlliance} {
		n := bargaining()
		n.you.SignTreaty(n.rival, kind)
		n.endAgreement()
		r := n.opinion
		if r.Treaty != data.TreatyNone || r.Threats != 0 || r.TreatyInterest != -300 || r.TradeInterest != -300 || r.PeaceInterest != -300 || n.mirror.TreatyInterest != -200 {
			t.Fatal(kind, r, n.mirror)
		}
	}
}

func TestThreatTributeAndTruce(t *testing.T) {
	// Equal forces and a Maniacal ruler give a score of 50 + the two d100s.
	// On turn 60 the lowest d8 asks for 180 gold rounded down to 175.
	for _, tc := range []struct {
		die, treasury int
		available     bool
		gold, peace   int
		learn         bool
	}{
		{19, 175, true, 0, 0, false},
		{20, 175, true, 175, 6, false},
		{20, 174, false, 43, 6, false},
		{20, 3, true, 0, 0, false},
		{74, 175, true, 175, 6, false},
		{75, 175, false, 0, 0, false}, // B53 has no fallback to gold.
		{75, 0, true, 0, 6, true},
	} {
		n := bargaining()
		n.rival.Personality = player.Maniacal
		n.invading, n.defending = 100, 100
		n.you.Gold, n.rival.Gold = 0, tc.treasury
		n.opinion.HiddenRelation = 0
		s := spellbook.Spell{Name: "Gift", Magic: data.ArcaneMagic, ResearchCost: 50}
		if tc.available {
			n.rival.KnownSpells.AddSpell(s)
		}
		msg := n.threaten(func(size int) int {
			if size == 100 {
				return tc.die - 1
			}
			return 0
		})
		want := dialogue.Message{Group: dialogue.Defy}
		if tc.learn {
			want = dialogue.Message{Group: dialogue.TeachSpell, Subject: s.Name}
		} else if tc.gold > 0 {
			want = dialogue.Message{Group: dialogue.PayGold, Gold: tc.gold}
		}
		if msg != want {
			t.Errorf("%+v: got %+v, want %+v", tc, msg, want)
		}
		// B49 credits the recipient without debiting the rival.
		if n.you.Gold != tc.gold || n.rival.Gold != tc.treasury || n.opinion.PeaceCounter != tc.peace || n.you.KnownSpells.Contains(s) != tc.learn {
			t.Errorf("%+v gave balances %d/%d, truce %d, learned %t", tc, n.you.Gold, n.rival.Gold, n.opinion.PeaceCounter, n.you.KnownSpells.Contains(s))
		}
	}
}

func TestTributeAfterExchange(t *testing.T) {
	n := bargaining()
	gift := spellbook.Spell{Name: "Gift", Magic: data.ArcaneMagic, ResearchCost: 10}
	asked := spellbook.Spell{Name: "Asked", Magic: data.ArcaneMagic, ResearchCost: 100}
	n.you.KnownSpells.AddSpell(gift)
	n.rival.KnownSpells.AddSpell(asked)
	if len(n.exchanges()) != 0 || n.you.ExchangePrices[0] != 150 {
		t.Fatal("the failed exchange did not record its price")
	}
	// The shared list survives leaving one audience and visiting another.
	other := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 4, 4, nil, nil)
	m := testAudience(t, newNegotiation(n.you, other, 1405, nil))
	n.you.Gold, other.Gold = 0, 0
	m.main()
	m.Elements[2].LeftClick(m.Elements[2])
	if len(m.Items) != 2 {
		t.Fatal("the old price disabled the tribute menu itself")
	}
	m.Items[0].Action()
	if !m.leave || m.Title != m.line(dialogue.Message{Group: dialogue.Dismiss}).Text {
		t.Fatal("the previous price should rule out the cheap tribute")
	}
	other.Gold = 25
	m.tribute()
	m.Items[1].Action()
	if len(m.Items) != 2 || m.Items[0].Text != gift.Name {
		t.Fatal("one gold amount should use the next price slot")
	}
	if bargaining().you.ExchangePrices[0] != 0 {
		t.Fatal("prices leaked to another campaign")
	}
}

func TestUnusedWarRequest(t *testing.T) {
	n := bargaining()
	n.rival.Personality = player.Maniacal
	foe := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 4, 4, nil, nil)
	n.rival.DeclareWar(foe)
	for _, expected := range [][]int{{10, 3, 100}, {100}} {
		var dice []int
		e := positiveEnvoy(n.you, n.rival, func(d int) int { dice = append(dice, d); return 0 })
		if e != nil || !slices.Equal(dice, expected) {
			t.Fatal("discarded request changed the next roll", e, dice)
		}
		n.you.AwarePlayer(foe)
	}
}
