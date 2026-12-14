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
		needForWar(sampleWorld{turn: 99}, n.you, n.you, n.rival)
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
		needForWar(sampleWorld{turn: 112}, n.you, n.you, n.rival)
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
