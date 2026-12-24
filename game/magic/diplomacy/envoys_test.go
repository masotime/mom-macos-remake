package diplomacy

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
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
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSettlers, 11, 4, data.PlaneArcanus))
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenEngineer, 11, 4, data.PlaneArcanus))
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 3, data.PlaneMyrror))
	if trespassing(w, n.rival, n.you) {
		t.Error("workers or other plane counted")
	}
	n.you.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 11, 4, data.PlaneArcanus))
	if !trespassing(w, n.rival, n.you) {
		t.Fatal("missed wrapped diagonal")
	}
	if borderIncident(w, n.rival, n.you, true) == "" {
		t.Fatal("no warning")
	}
	borderIncident(w, n.rival, n.you, false)
	if n.opinion.WarningCounter != 0 {
		t.Error("withdrawing should reset warning")
	}
	for range 2 {
		borderIncident(w, n.rival, n.you, true)
	}
	if !n.you.ProtectedFrom(n.rival) {
		t.Fatal("ended pact before third turn")
	}
	n.you.SignTreaty(n.rival, data.TreatyAlliance)
	if n.opinion.WarningCounter != 2 {
		t.Fatal("upgrading the pact erased ongoing border warnings")
	}
	if borderIncident(w, n.rival, n.you, true) == "" || n.you.ProtectedFrom(n.rival) {
		t.Fatal("ignored prolonged violation")
	}
}

func TestAIProposalThresholds(t *testing.T) {
	if computerTreaty(data.TreatyNone, 150) != data.TreatyNone || computerTreaty(data.TreatyNone, 151) != data.TreatyAlliance || computerTreaty(data.TreatyAlliance, 151) != data.TreatyPact {
		t.Fatal("DOS computer treaty thresholds")
	}
	n := bargaining()
	n.opinion.VisibleRelation = 65
	n.opinion.TreatyInterest = 100
	e := positiveEnvoy(n.you, n.rival)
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
		responseToPlayer(n.you, n.rival, 10+i)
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
	responseToPlayer(n.you, n.rival, 10)
	if r.Treaty == data.TreatyWar || r.Threats != 3 {
		t.Fatalf("failed war roll: treaty %v, threats %d", r.Treaty, r.Threats)
	}
	r.VisibleRelation, r.ActionStrength, r.Threats = -75, -130, 0
	responseToPlayer(n.you, n.rival, 11)
	if r.Treaty != data.TreatyWar {
		t.Fatal("an already hostile wizard waited for another warning")
	}
}

func TestPeaceAfterIncident(t *testing.T) {
	r := &player.Relationship{Treaty: data.TreatyWar, VisibleRelation: -50, PeaceInterest: 20}
	best := func(n int) int {
		if n == 100 {
			return 99
		}
		return 0
	}
	if !considerPeace(r, 0, -1, best) {
		t.Fatal("an offense can prompt peace even below the ordinary willingness cutoff")
	}
	if considerPeace(r, 0, 1, best) || considerPeace(r, 0, 0, best) {
		t.Fatal("positive and absent incidents must not bypass peace interest")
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
