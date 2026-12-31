package diplomacy

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

type sampleWorld struct {
	World
	board *maplib.Map
	turn  uint64
}

func (w sampleWorld) GetMap(plane data.Plane) *maplib.Map   { return w.board }
func (w sampleWorld) GetDifficulty() data.DifficultySetting { return data.DifficultyAverage }
func (w sampleWorld) GetTurnNumber() uint64                 { return w.turn }

func TestBorderIncidents(t *testing.T) {
	n := bargaining()
	n.you.SignTreaty(n.rival, data.TreatyPact)
	w := sampleWorld{board: &maplib.Map{Map: terrain.MakeMap(8, 12)}}
	c := city.MakeCity("Far", 1, 2, data.RaceHighMen, nil, nil, nil, nil)
	n.rival.AddCity(c)
	nearer := city.MakeCity("Near", 0, 3, data.RaceHighMen, nil, nil, nil, nil)
	nearer.Founded = c.Founded + 1
	n.rival.AddCity(nearer)
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSettlers, 11, 4, data.PlaneArcanus))
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenEngineer, 11, 4, data.PlaneArcanus))
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 3, data.PlaneMyrror))
	if threatenedCity(w, n.rival, n.you) != nil {
		t.Error("workers or other plane counted")
	}
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 11, 4, data.PlaneArcanus))
	if threatenedCity(w, n.rival, n.you) != c {
		t.Fatal("missed wrapped diagonal")
	}
	roll := func(int) int { return 0 }
	borderIncident(w, n.rival, n.you, c, roll)
	if m := n.opinion.Dialogue.Pending; m.Group != dialogue.NearCity || m.City != "Far" {
		t.Fatal("no warning", m)
	}
	n.you.RecoverInterestWith(n.rival)
	borderIncident(w, n.rival, n.you, nil, roll)
	if n.opinion.WarningCounter != 0 {
		t.Error("withdrawing should reset warning")
	}
	for _, want := range []dialogue.Group{dialogue.NearCity, 0} {
		borderIncident(w, n.rival, n.you, c, roll)
		if n.opinion.Dialogue.Pending.Group != want {
			t.Fatal("warning sequence", n.opinion)
		}
		n.you.RecoverInterestWith(n.rival)
	}
	if !n.you.ProtectedFrom(n.rival) {
		t.Fatal("ended pact before third turn")
	}
	n.you.SignTreaty(n.rival, data.TreatyAlliance)
	if n.opinion.WarningCounter != 2 {
		t.Fatal("upgrading the pact erased ongoing border warnings")
	}
	borderIncident(w, n.rival, n.you, c, roll)
	if n.opinion.Dialogue.Pending.Group != dialogue.Broken || n.you.ProtectedFrom(n.rival) || n.opinion.Dialogue.BrokenTreaty != data.TreatyAlliance {
		t.Fatal("ignored prolonged violation")
	}
}

func TestBorderWarningKeepsStrongerReaction(t *testing.T) {
	n := bargaining()
	n.you.SignTreaty(n.rival, data.TreatyPact)
	w := sampleWorld{board: &maplib.Map{Map: terrain.MakeMap(8, 12)}}
	first := &city.City{Name: "Old", X: 2, Y: 2, Founded: 3, Plane: data.PlaneMyrror}
	n.rival.AddCity(&city.City{Name: "New", X: 1, Y: 1, Founded: 9, Plane: first.Plane})
	n.rival.AddCity(first)
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 0, first.Plane))
	if town := threatenedCity(w, n.rival, n.you); town != first {
		t.Fatal("should warn about the first town in slot order")
	}
	previous := dialogue.Message{Group: dialogue.CitySpell, City: "Elsewhere", Subject: "Curse"}
	n.opinion.SetMessage(previous)
	n.opinion.ActionStrength = -30
	borderIncident(w, n.rival, n.you, first, func(int) int { return 0 })
	if n.opinion.Dialogue.Pending != previous || n.opinion.WarningCounter != 1 {
		t.Fatal("the warning should count even if it loses to another reaction", n.opinion)
	}
}

func alliedPair(n negotiation) (*player.Player, *player.Player) {
	a := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 4, 4, nil, nil)
	b := player.MakePlayer(setup.WizardCustom{Name: "Last", Banner: data.BannerYellow}, false, 4, 4, nil, nil)
	n.you.SignTreaty(a, data.TreatyAlliance)
	n.you.SignTreaty(b, data.TreatyAlliance)
	return a, b
}

func TestEnvoyRequiresEndingAnAlliance(t *testing.T) {
	for _, accept := range []bool{false, true} {
		n := bargaining()
		first, last := alliedPair(n)
		n.rival.DeclareWar(first)
		n.rival.DeclareWar(last)
		m := testAudience(t, n)
		m.welcome(&Envoy{Rival: n.rival, wizards: []*player.Player{n.you, n.rival, first, last}, treaty: data.TreatyPact})
		if len(m.Items) != 2 || m.Items[0].Text != m.prompts.Options().Agree {
			t.Fatal("proposal skipped the alliance condition")
		}
		if accept {
			m.Items[0].Action()
			if n.you.ProtectedFrom(last) || !n.you.ProtectedFrom(first) || n.opinion.Treaty != data.TreatyNone {
				t.Fatal("should break just the last qualifying alliance")
			}
			m.Items[0].Action()
			if n.opinion.Treaty != data.TreatyPact {
				t.Fatal("lost the original offer")
			}
		} else {
			m.Items[1].Action()
			if !n.you.ProtectedFrom(last) || n.opinion.VisibleRelation != -100 || n.mirror.VisibleRelation != -100 || n.opinion.TreatyInterest != -10 {
				t.Fatalf("refusal: %+v", n.opinion)
			}
		}
	}
}

func TestAllianceConditionAndTreatyShareIncentive(t *testing.T) {
	for _, path := range []string{"refuse condition", "accept treaty", "accept repeat", "decline repeat"} {
		t.Run(path, func(t *testing.T) {
			n := bargaining()
			_, ally := alliedPair(n)
			n.rival.DeclareWar(ally)
			m := testAudience(t, n)
			m.prompts = dialogue.ReadPrompts(nil)
			exits := 0
			m.exit = func() { exits++ }
			e := &Envoy{Rival: n.rival, wizards: []*player.Player{n.you, n.rival, ally}, treaty: data.TreatyPact, gold: 75}
			m.welcome(e)
			counter := func() {
				t.Helper()
				m.Items[1].Action()
				if !strings.Contains(m.Title, "75") || exits != 0 || n.you.Gold != 0 || n.opinion.Treaty != data.TreatyNone {
					t.Fatal("missing incentive or premature agreement")
				}
			}
			counter()
			if !n.you.ProtectedFrom(ally) || m.Items[1].Text != m.prompts.Options().Cancel {
				t.Fatal("lost ally or changed prompt before accepting")
			}
			if path == "refuse condition" {
				m.Items[1].Action()
				if exits != 1 || !n.you.ProtectedFrom(ally) || n.opinion.VisibleRelation != -100 || n.you.Gold != 0 {
					t.Fatal("incorrect refusal of improved alliance condition")
				}
				return
			}
			m.Items[0].Action()
			if n.you.ProtectedFrom(ally) || m.Items[1].Text != m.prompts.Options().Reject || n.you.Gold != 0 {
				t.Fatal("expected treaty proposal before any payment")
			}
			if path != "accept treaty" {
				counter()
			}
			if path == "decline repeat" {
				m.Items[1].Action()
				if exits != 1 || n.opinion.Treaty != data.TreatyNone || n.you.Gold != 0 {
					t.Fatal("declined agreement granted an incentive")
				}
			} else {
				m.Items[0].Action()
				if exits != 1 || n.opinion.Treaty != data.TreatyPact || n.you.Gold != 75 {
					t.Fatal("expected exactly one incentive on final acceptance")
				}
			}
		})
	}
}

func TestOneWayComputerMeeting(t *testing.T) {
	n := bargaining()
	a, b := alliedPair(n)
	for _, p := range []*player.Player{a, b} {
		fort := city.MakeCity("Capital", 2, 2, data.RaceHighMen, nil, nil, nil, nil)
		fort.AddBuilding(building.BuildingFortress)
		p.AddCity(fort)
	}
	a.AwarePlayer(b)
	r := a.PlayerRelations[b]
	r.TreatyInterest, r.TradeInterest = -100, 0
	world := sampleWorld{World: fortressWorld{}, turn: 100}
	meetings := 0
	computerDiplomacy(world, []*player.Player{n.you, a, b}, func(sides int) int {
		if sides == 100 {
			meetings++
		}
		// Trigger the military evaluation but no friendly incident.
		if sides == 20 && r.TradeInterest == 0 {
			return 1
		}
		return 0
	})
	if meetings != 1 || r.TradeInterest != -30 || b.IsAwareOf(a) {
		t.Fatalf("meetings %d, trade %d, disclosed %t", meetings, r.TradeInterest, b.IsAwareOf(a))
	}
}

func TestConflictingComputerAlliances(t *testing.T) {
	for _, lower := range []bool{false, true} {
		n := bargaining()
		a, b := alliedPair(n)
		a.DeclareWar(b)
		n.rival.SignTreaty(a, data.TreatyAlliance)
		n.rival.SignTreaty(b, data.TreatyAlliance)
		order := []*player.Player{n.you, n.rival, a, b}
		if lower {
			order[1], order[2] = order[2], order[1]
		}
		breakConflictingAlliances(order)
		for _, ally := range []*player.Player{a, b} {
			if !n.you.ProtectedFrom(ally) || n.rival.ProtectedFrom(ally) != lower {
				t.Errorf("unexpected treaty, lower ally = %v", lower)
			}
		}
	}
}

func TestIncomingProposalCosts(t *testing.T) {
	for _, path := range []string{"notice", "bounty", "decline", "incentive", "trade", "reject peace", "accept peace", "friendly peace"} {
		t.Run(path, func(t *testing.T) {
			n := bargaining()
			r := n.opinion
			e := &Envoy{Rival: n.rival, treaty: data.TreatyPact}
			m := testAudience(t, n)
			exits := 0
			m.exit = func() { exits++ }
			switch path {
			case "notice":
				e.Message.Group = dialogue.Introduction
			case "bounty":
				e.Message = dialogue.Message{Group: dialogue.Bounty, Subject: "Third", Gold: 25}
			case "trade":
				e.wanted = spellbook.Spell{Name: "A", Magic: data.ArcaneMagic}
				e.payments = []spellbook.Spell{{Name: "B", Magic: data.ArcaneMagic}}
			case "incentive":
				e.gold, n.rival.Gold = 25, 50
			case "reject peace", "accept peace", "friendly peace":
				r.Treaty, n.mirror.Treaty = data.TreatyWar, data.TreatyWar
				r.VisibleRelation = -70
				if path == "friendly peace" {
					r.VisibleRelation = 40
				}
				e.treaty = data.TreatyNone
			}
			m.welcome(e)
			if path == "trade" {
				m.UI.LeftClick()
			}
			if path == "incentive" {
				m.Items[1].Action() // ask for more
				if exits != 0 || r.TreatyInterest != 0 {
					t.Fatal("charged before the final answer")
				}
			}
			if path == "notice" || path == "bounty" {
				m.UI.LeftClick()
			} else if path == "decline" || path == "trade" || path == "reject peace" {
				m.Items[1].Action()
			} else {
				m.Items[0].Action()
			}
			if exits != 1 {
				t.Fatalf("%d exits", exits)
			}
			a, b, c := r.TreatyInterest, r.TradeInterest, r.PeaceInterest
			switch path {
			case "notice":
				if a != 0 || b != 0 || c != 0 {
					t.Fatal("charged for a notice")
				}
			case "bounty":
				if a != -10 || b != -10 || c != -10 || n.opinion.Treaty != data.TreatyNone {
					t.Fatal("wrong cost or action for a bounty")
				}
			case "trade":
				if a != -10 || b < -60 || b > -31 || c != -10 {
					t.Errorf("trade: %+v", r)
				}
			case "decline", "incentive":
				if a < -60 || a > -31 || b != -10 || c != -10 {
					t.Errorf("pact: %+v", r)
				}
			case "reject peace":
				if a != -10 || b != -10 || c < -110 || c > -61 || r.VisibleRelation != -70 {
					t.Errorf("refusal: %+v", r)
				}
			default:
				want := -10
				if path == "friendly peace" {
					want = 80
				}
				if a != -30 || b != -30 || c < -130 || c > -81 || r.VisibleRelation != want || n.mirror.VisibleRelation != want {
					t.Errorf("peace: %+v", r)
				}
			}
		})
	}
}

func TestRivalSpellChoices(t *testing.T) {
	n := bargaining()
	n.rival.Personality = player.Maniacal
	want := spellbook.Spell{Name: "Wanted", Magic: data.ArcaneMagic, Index: 1, ResearchCost: 100}
	n.you.KnownSpells.AddSpell(want)
	var counter []spellbook.Spell
	for i, price := range []int{50, 51, 306, 50, 50, 50, 50} {
		s := spellbook.Spell{Name: string(rune('A' + i)), Magic: data.ArcaneMagic, Index: i + 2, ResearchCost: price}
		n.you.ResearchPoolSpells.AddSpell(s)
		n.rival.KnownSpells.AddSpell(s)
		counter = append(counter, s)
	}

	// A mood roll of 25 permits trade. At a price roll of 50 the wanted
	// spell is valued at 150 / 3. The last comparison uses only a byte.
	offer := func(mood int) *Envoy {
		index := 0
		return positiveEnvoy(n.you, n.rival, func(size int) int {
			if size == 100 {
				value := mood
				mood = 50
				return value - 1
			}
			if size == 1 {
				return 0
			}
			i := index % size
			index++
			return i
		})
	}
	if e := offer(24); e != nil {
		t.Fatal("offered a trade below the mood threshold")
	}
	e := offer(25)
	if e == nil || n.you.ExchangePrices[0] != 50 || len(e.payments) != 4 || e.payments[1].Name != counter[2].Name || e.payments[3].Name != counter[4].Name {
		t.Fatalf("trade options: %+v", e)
	}

	m := testAudience(t, n)
	m.welcome(e)
	m.UI.LeftClick()
	if len(m.Items) != 5 {
		t.Fatalf("choices and decline: %d", len(m.Items))
	}
	m.Items[0].Action()
	m.Items[1].Action() // back from comparison
	if n.opinion.TradeInterest != 0 || len(m.Items) != 5 {
		t.Fatal("changing selection settled the trade")
	}
	m.Items[2].Action()
	m.Items[0].Action() // accept
	if !n.you.KnownSpells.Contains(counter[3]) || n.you.KnownSpells.Contains(counter[0]) || !n.rival.KnownSpells.Contains(want) || n.opinion.TreatyInterest != -10 {
		t.Fatal("expected only the selected pair to be exchanged once")
	}
}

func TestAIProposalThresholds(t *testing.T) {
	if computerTreaty(data.TreatyNone, 150) != data.TreatyNone || computerTreaty(data.TreatyNone, 151) != data.TreatyAlliance || computerTreaty(data.TreatyAlliance, 151) != data.TreatyPact {
		t.Fatal("DOS computer treaty thresholds")
	}
	n := bargaining()
	n.opinion.VisibleRelation = 65
	n.opinion.TreatyInterest = 100
	e := positiveEnvoy(n.you, n.rival, func(int) int { return 0 })
	if e == nil || e.treaty != data.TreatyAlliance || n.opinion.Treaty != data.TreatyNone {
		t.Fatal("proposal or premature commitment")
	}
	n.opinion.VisibleRelation = -80
	n.rival.Personality = player.Chaotic
	for range 100 {
		needForWar(sampleWorld{turn: 99}, n.you, n.you, n.rival, func(int) int { return 0 })
	}
	if n.opinion.Treaty != data.TreatyNone {
		t.Fatal("premature war check")
	}
	n.opinion.PeaceCounter = 2
	n.you.AdvanceTreatyWith(n.rival, 112, 2)
	n.you.DriftWith(n.rival, 112)
	if n.opinion.PeaceCounter != 1 {
		t.Fatal("incorrect truce countdown")
	}
	for range 100 {
		needForWar(sampleWorld{turn: 112}, n.you, n.you, n.rival, func(int) int { return 0 })
	}
	if n.opinion.Treaty != data.TreatyNone {
		t.Fatal("war during peace")
	}
	n.you.RecoverInterestWith(n.rival)
	if n.opinion.PeaceCounter != 1 {
		t.Fatal("interest recovery shortened the truce")
	}
	n.you.AdvanceTreatyWith(n.rival, 113, 2)
	n.you.DriftWith(n.rival, 113)
	if n.opinion.PeaceCounter != 0 {
		t.Fatal("truce did not expire")
	}
}

func TestOffenseEscalatesFromWarningToBrokenPactToWar(t *testing.T) {
	n := bargaining()
	n.you.SignTreaty(n.rival, data.TreatyPact)
	r := n.opinion
	r.TreatyInterest = -200
	for i, want := range []data.TreatyType{data.TreatyPact, data.TreatyNone, data.TreatyWar} {
		r.ActionStrength = -130 // guarantee the reaction and any war roll
		responseToPlayer(n.you, n.rival, 10+i, func(int) int { return 0 })
		if r.Treaty != want || r.Threats != []int{1, 2, 1}[i] {
			t.Fatalf("incident %d: treaty %v, threats %d", i+1, r.Treaty, r.Threats)
		}
	}
}

func TestOffenseCountsEvenWhenWarRollFails(t *testing.T) {
	n := bargaining()
	n.rival.Personality = player.Peaceful
	r := n.opinion
	r.TreatyInterest, r.VisibleRelation = -200, -74
	r.ActionStrength, r.Threats = -1, 2
	responseToPlayer(n.you, n.rival, 10, func(int) int { return 0 })
	if r.Treaty == data.TreatyWar || r.Threats != 3 {
		t.Fatalf("failed war roll: treaty %v, threats %d", r.Treaty, r.Threats)
	}
	r.VisibleRelation, r.ActionStrength, r.Threats = -75, -130, 0
	responseToPlayer(n.you, n.rival, 11, func(int) int { return 0 })
	if r.Treaty != data.TreatyWar {
		t.Fatal("an already hostile wizard waited for another warning")
	}
}

func TestPeaceAfterIncident(t *testing.T) {
	n := bargaining()
	n.rival.Personality = player.Maniacal
	r := n.opinion
	*r = player.Relationship{Treaty: data.TreatyWar, VisibleRelation: -50, PeaceInterest: 20, TradeInterest: -1}
	best := func(size int) int {
		if size == 100 {
			return 99
		}
		return 0
	}
	for _, strength := range []int{-1, 0, 1} {
		r.ActionStrength = strength
		offer := responseToPlayer(n.you, n.rival, 100, best)
		if (offer != nil) != (strength < 0) || offer != nil && offer.treaty != data.TreatyNone {
			t.Fatalf("peace after reaction %d: %+v", strength, offer)
		}
	}
}

func TestIndependentMilitaryChecks(t *testing.T) {
	for _, tc := range []struct {
		turn  uint64
		peace int
		aim   player.Objective
		want  data.TreatyType
	}{
		{99, 0, player.Militarist, data.TreatyPact},
		{100, 1, player.Militarist, data.TreatyPact},
		{100, 0, player.Pragmatist, data.TreatyNone},
		{100, 0, player.Militarist, data.TreatyWar},
	} {
		n := fortressBargaining()
		n.you.SignTreaty(n.rival, data.TreatyPact)
		n.rival.Personality, n.rival.Objective = player.Maniacal, tc.aim
		n.opinion.VisibleRelation, n.mirror.VisibleRelation = -10, -10
		n.opinion.PeaceCounter = tc.peace
		w := sampleWorld{World: fortressWorld{}, turn: tc.turn}
		needForWar(w, n.you, n.you, n.rival, func(int) int { return 0 })
		if n.opinion.Treaty != tc.want {
			t.Fatalf("%+v got %v", tc, n.opinion.Treaty)
		}
	}
}
