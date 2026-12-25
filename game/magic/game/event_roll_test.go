package game

import (
	"encoding/json"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
	"strings"
	"testing"
)

func eventFixture() (*Game, *player.Player, *player.Player) {
	m, n, _ := raidWorld()
	m.Events = make(chan GameEvent, 80)
	m.TurnNumber = 150
	p := m.GetHumanPlayer()
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.AddPowerHistory(player.WizardPower{Army: 100, Magic: 100, SpellResearch: 100})
	return &Game{Model: m, Events: m.Events}, p, n
}
func firstEvent(int) int  { return 0 }
func lastEvent(n int) int { return n - 1 }

func TestEventPressureAndRetries(t *testing.T) {
	g, p, _ := eventFixture()
	m := g.Model
	for range 5 {
		if m.eventPressure() != 0 {
			t.Fatal("load delay")
		}
	}
	for _, tc := range []struct {
		diff data.DifficultySetting
		want int
	}{
		{data.DifficultyIntro, 50}, {data.DifficultyEasy, 66}, {data.DifficultyAverage, 75},
		{data.DifficultyHard, 80}, {data.DifficultyImpossible, 100},
	} {
		m.Settings.Difficulty = tc.diff
		if got := m.eventPressure(); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	m.Settings.Difficulty = data.DifficultyAverage
	m.TurnNumber = 51
	if m.eventPressure() != 0 {
		t.Fatal("first roll is measured from 50")
	}
	m.TurnNumber = 150
	pulls := 0
	roll := func(n int) int {
		if n == 18 {
			pulls++
			if pulls == 5 {
				return 8
			}
			return 9
		} // four mineral misses and a donation
		if n == 100 {
			return 99
		}
		return 0
	}
	e, _ := g.rollEvent(roll)
	if e == nil || e.Type != RandomEventDonation || p.Gold != 600 || pulls != 5 || m.LastEventTurn != 150 {
		t.Fatal(e, p.Gold, pulls)
	}
	for range 5 {
		m.TurnNumber++
		if m.eventPressure() != 0 {
			t.Fatal("cooldown")
		}
	}
	m.TurnNumber++
	if m.eventPressure() != 4 {
		t.Fatal("sixth roll")
	}
	pulls = 0
	e, _ = g.rollEvent(func(n int) int {
		if n == 18 {
			pulls++
			return 10
		}
		return 0
	})
	if e != nil || pulls != 5 || m.LastEventTurn != 150 {
		t.Fatal("rejected all", e, pulls)
	}
}

func TestEventVictimAndMessages(t *testing.T) {
	g, p, _ := eventFixture()
	m := g.Model
	other := player.MakePlayer(setup.WizardCustom{Name: "Neighbor", Banner: data.BannerRed, Race: data.RaceOrc}, false, 14, 10, nil, m)
	m.Players = append(m.Players, other)
	c := city.MakeCity("Other", 11, 4, data.RaceOrc, m.BuildingInfo, m.ArcanusMap, m, other)
	c.Population = 4000
	c.AddBuilding(building.BuildingFortress)
	other.AddCity(c)
	other.AddPowerHistory(player.WizardPower{Army: 190, Magic: 101, SpellResearch: 124})
	for _, tc := range []struct {
		k          RandomEventType
		total, cut int
	}{
		{RandomEventEarthquake, 357, 150}, // 300 + 415 halved separately
		{RandomEventDisjunction, 485, 300},
		{RandomEventBadMoon, 485, 300},
		{RandomEventManaShort, 357, 150},
	} {
		for _, pick := range []int{tc.cut - 1, tc.cut} {
			chosen := m.eventVictim(tc.k, func(n int) int {
				if n != tc.total {
					t.Fatalf("total=%d wanted=%d", n, tc.total)
				}
				return pick
			})
			if chosen == nil || (chosen == p) != (pick < tc.cut) {
				t.Fatal(tc, pick)
			}
		}
	}
	other.Banished = true
	if m.eventVictim(RandomEventDonation, lastEvent) != nil {
		t.Fatal("banished recipient")
	}
	other.Banished = false
	e, _ := g.tryEvent(RandomEventDonation, other, firstEvent)
	msg := GameEventShowRandomEvent{Event: e, Starting: true}
	if other.Gold != 105 || msg.noticeFor(p) != nil {
		t.Fatal("unmet rival", other.Gold)
	}
	p.AwarePlayer(other)
	if msg.noticeFor(p) == nil || msg.noticeFor(p).Message == e.Message {
		t.Fatal("rival notice")
	}
	e, _ = g.tryEvent(RandomEventPiracy, other, lastEvent)
	if e == nil || other.Gold != 55 || !strings.Contains(e.Message, "50 gold") {
		t.Fatal("pirates take half the gold rounded down to tens")
	}
	if e, _ = g.tryEvent(RandomEventPiracy, other, firstEvent); e != nil {
		t.Fatal("broke")
	}
}

func TestPiracyLoot(t *testing.T) {
	g, p, _ := eventFixture()
	for _, tc := range []struct{ gold, face, loot int }{
		{100, 0, 30}, {133, 0, 30}, {134, 0, 40}, {198, 20, 90}, {999, 10, 390}, {32000, 20, 16000},
	} {
		p.Gold = tc.gold
		e, _ := g.tryEvent(RandomEventPiracy, p, func(n int) int {
			if n != 21 {
				t.Fatal("expected 30–50%")
			}
			return tc.face
		})
		if e == nil || p.Gold != tc.gold-tc.loot {
			t.Errorf("at %d%% of %d, lost %d, want %d", 30+tc.face, tc.gold, tc.gold-p.Gold, tc.loot)
		}
	}
}

func TestEventTownAndChangeOfAllegiance(t *testing.T) {
	g, p, n := eventFixture()
	m := g.Model
	home := p.FindFortressCity()
	bad := city.MakeCity("Unrest", 10, 4, data.RaceDwarf, m.BuildingInfo, m.ArcanusMap, m, p)
	bad.Population = 4000
	p.AddCity(bad)
	if m.eventCity(p, lastEvent) != home || m.eventCity(n, firstEvent) != n.GetCities()[0] {
		t.Fatal("owner, racial check and wrap")
	}
	c := n.GetCities()[0]
	guard := armyMember(n, units.OrcSwordsmen, c.X)
	m.TurnNumber = 149
	if e, _ := g.tryEvent(RandomEventDiplomaticMarriage, p, firstEvent); e != nil {
		t.Fatal("early marriage")
	}
	m.TurnNumber++
	e, _ := g.tryEvent(RandomEventDiplomaticMarriage, p, firstEvent)
	if e == nil || e.TargetCity != c || len(n.Cities) != 0 || p.FindStackByUnit(guard) == nil || guard.GetBanner() != p.GetBanner() || len(c.GetGarrison()) != 1 {
		t.Fatal("marriage")
	}
	if m.changeAllegiance(home, p, n, true) {
		t.Fatal("fortress revolt")
	}
	home.RemoveBuilding(building.BuildingSummoningCircle)
	c.AddBuilding(building.BuildingSummoningCircle)
	armyMember(p, units.HellHounds, c.X)
	extra := armyMember(p, units.HellHounds, c.X)
	if m.changeAllegiance(c, p, n, true) {
		t.Fatal("fantastic majority")
	}
	p.RemoveUnit(extra)
	index := slices.Index(m.AllCities(), c)
	event, _ := g.tryEvent(RandomEventRebellion, p, func(int) int { return index })
	if event == nil || event.TargetCity != c || !strings.Contains(event.Message, "Summoning Circle moved to "+home.Name) {
		t.Fatalf("revolt missed the circle move: %#v", event)
	}
	if n.FindStackByUnit(guard) == nil || len(c.GetGarrison()) != 1 || !home.HasSummoningCircle() || c.HasSummoningCircle() {
		t.Fatal("revolt or circle")
	}
}

func TestEventDurationAndSave(t *testing.T) {
	g, p, _ := eventFixture()
	m := g.Model
	c := p.FindFortressCity()
	e, _ := g.tryEvent(RandomEventPlague, p, firstEvent)
	if e == nil {
		t.Fatal("plague")
	}
	m.RandomEvents = []*RandomEvent{e, MakeGoodMoonEvent(150)}
	if b, _ := g.tryEvent(RandomEventPopulationBoom, p, firstEvent); b != nil {
		t.Fatal("same town")
	}
	if b, _ := g.tryEvent(RandomEventManaShort, p, firstEvent); b != nil {
		t.Fatal("two conjunctions")
	}
	g.advanceEvents(false, firstEvent)
	if c.Citizens() != 8 {
		t.Fatal("first month")
	}
	m.TurnNumber++
	g.advanceEvents(false, lastEvent)
	if c.Citizens() != 8 {
		t.Fatal("plague chance")
	}
	raw, err := json.Marshal(SerializeModel(m, "test", nil))
	if err != nil {
		t.Fatal(err)
	}
	var save SerializedGame
	if err = json.Unmarshal(raw, &save); err != nil {
		t.Fatal(err)
	}
	m = MakeModelFromSerialized(&save, nil, nil, spellbook.Spells{}, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)
	g.Model = m
	p = m.GetHumanPlayer()
	c = p.FindFortressCity()
	if !m.PlagueActive(c) || !m.GoodMoonActive() || m.RandomEvents[0].TargetPlayer != p {
		t.Fatal("targets")
	}
	m.TurnNumber = 154
	g.advanceEvents(false, firstEvent)
	if len(m.RandomEvents) != 2 {
		t.Fatal("expired too early")
	}
	m.TurnNumber++
	g.advanceEvents(false, func(n int) int { return 1 })
	if !m.PlagueActive(c) || m.GoodMoonActive() {
		t.Fatal("second face only ends the moon")
	}
	c.Population = 2000
	m.TurnNumber += 20
	g.advanceEvents(false, func(n int) int { return 1 })
	if !m.PlagueActive(c) || c.Citizens() != 2 {
		t.Fatal("flat chance, population floor")
	}
	m.TurnNumber++
	g.advanceEvents(false, firstEvent)
	if len(m.RandomEvents) > 0 {
		t.Fatal("disabled settings froze event")
	}
	p.RemoveCity(c)
	if len(reconstructRandomEvents(save.Events, m)) != 1 {
		t.Fatal("orphan survived")
	}
}

func TestEventConjunctionTimers(t *testing.T) {
	g, p, _ := eventFixture()
	for _, kind := range eventOrder {
		if !kind.conjunction() {
			continue
		}
		e, _ := g.tryEvent(kind, p, firstEvent)
		if e == nil || e.Instant || !e.IsConjunction {
			t.Fatalf("event %v must persist", kind)
		}
		g.Model.RandomEvents = []*RandomEvent{e}
		for _, other := range eventOrder {
			if other.conjunction() {
				if next, _ := g.tryEvent(other, p, firstEvent); next != nil {
					t.Fatalf("allowed %v during %v", other, kind)
				}
			}
		}
		g.Model.RandomEvents = nil
		for _, c := range []struct {
			age   uint64
			faces int
		}{{0, 0}, {4, 0}, {5, 2}, {6, 3}, {22, 19}, {23, 20}, {24, 20}} {
			for face := range 20 {
				ends := e.expires(e.BirthYear+c.age, func(n int) int {
					if n != 20 {
						t.Fatalf("expected d20, got d%d", n)
					}
					return face
				})
				if ends != (face < c.faces) {
					t.Fatalf("event %v age %d die %d ended %t", kind, c.age, face+1, ends)
				}
			}
		}
	}
}

func TestEventPlagueFollowsSmallTown(t *testing.T) {
	// The DOS follow-up check writes a minimum of two even if the
	// population was already lower. The first month skips this check.
	g, p, _ := eventFixture()
	c := p.GetCities()[0]
	c.Population = 1257
	ev := MakePlagueEvent(g.Model.TurnNumber, c)
	if ev.expires(ev.BirthYear, lastEvent) || c.Population != 1257 {
		t.Fatal("changed population on arrival")
	}
	if !ev.expires(ev.BirthYear+1, lastEvent) || c.Population != 2257 {
		t.Fatalf("unexpected follow-up population %d", c.Population)
	}
}
