package game

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Order matters for Random(18), which maps a 9-bit result onto the
// DOS event numbers. Keep the native save enum stable.
var eventOrder = [...]RandomEventType{
	RandomEventGreatMeteor, RandomEventGift, RandomEventDisjunction,
	RandomEventDiplomaticMarriage, RandomEventEarthquake, RandomEventPiracy,
	RandomEventPlague, RandomEventRebellion, RandomEventDonation,
	RandomEventDepletion, RandomEventNewMinerals, RandomEventPopulationBoom,
	RandomEventGoodMoon, RandomEventBadMoon, RandomEventConjunctionChaos,
	RandomEventConjunctionNature, RandomEventConjunctionSorcery, RandomEventManaShort,
}

func (m *GameModel) eventPressure() int {
	// The first five checks after launching or reloading never trigger.
	if m.eventDelay < 5 {
		m.eventDelay++
		return 0
	}
	last := max(m.LastEventTurn, 50)
	if m.TurnNumber <= last {
		return 0
	}
	n := int(m.TurnNumber - last)
	switch m.Settings.Difficulty {
	case data.DifficultyIntro:
		return n / 2
	case data.DifficultyEasy:
		return n * 2 / 3
	case data.DifficultyAverage:
		return n * 3 / 4
	case data.DifficultyHard:
		return n * 4 / 5
	default:
		return n
	}
}

func (m *GameModel) eventVictim(kind RandomEventType, roll func(int) int) *player.Player {
	weights := make([]int, len(m.Players))
	total := 0
	for i, p := range m.Players {
		if p.IsNeutral() {
			continue
		}
		power := p.LatestWizardPower()
		w := power.TotalPower()
		if kind.IsGood() {
			w = 600 - w
		}
		weights[i] = max(0, w)
		total += weights[i]
	}
	for total > 500 {
		total = 0
		for i := range weights {
			weights[i] /= 2
			total += weights[i]
		}
	}
	if total == 0 {
		return nil
	}
	pick := roll(total)
	for i, w := range weights {
		pick -= w
		if pick < 0 {
			p := m.Players[i]
			// Test the fortress after selection. A banished wizard can
			// consume an attempt even for a world-wide event.
			if p.Defeated || p.Banished || p.Skip || p.FindFortressCity() == nil {
				return nil
			}
			return p
		}
	}
	return nil
}

func (m *GameModel) eventCity(p *player.Player, roll func(int) int) *city.City {
	if p == nil {
		return nil
	}
	cities := m.AllCities()
	if len(cities) == 0 {
		return nil
	}
	start := roll(len(cities))
	for i := range cities {
		c := cities[(start+i)%len(cities)]
		if c.ReignProvider == p && c.InteracialUnrest() <= 0.1 {
			return c
		}
	}
	return nil
}

func (m *GameModel) changeAllegiance(c *city.City, from, to *player.Player, revolt bool) bool {
	guards := c.GetGarrison()
	if revolt {
		if c.HasFortress() {
			return false
		}
		summoned := 0
		for _, u := range guards {
			if u.IsHero() {
				return false
			}
			if u.GetRawUnit().Race == data.RaceFantastic {
				summoned++
			}
		}
		if 2*summoned > len(guards) {
			return false
		}
	}
	circle := c.HasSummoningCircle()
	for _, u := range guards {
		from.RemoveUnit(u)
		if !revolt || u.GetRawUnit().Race != data.RaceFantastic {
			u.SetBusy(units.BusyStatusNone)
			to.AddUnit(to.UpdateUnit(u))
		}
	}
	if revolt {
		ChangeCityOwner(c, from, to, ChangeCityRemoveOwnerEnchantments)
		if circle {
			if home := from.FindFortressCity(); home != nil {
				home.AddBuilding(building.BuildingSummoningCircle)
			}
		}
	} else {
		ChangeCityOwner(c, from, to, ChangeCityKeepEnchantments)
		to.LiftFog(c.X, c.Y, 3, c.Plane)
	}
	c.ResetCitizens()
	from.UpdateFogVisibility()
	to.UpdateFogVisibility()
	return true
}

// A nil event rejects this attempt. Commit changes only once the
// rolled event, wizard and (where required) town are all eligible.
func (g *Game) tryEvent(kind RandomEventType, p *player.Player, roll func(int) int) (*RandomEvent, GameEvent) {
	m := g.Model
	turn := m.TurnNumber
	for _, e := range m.RandomEvents {
		if e.Type == kind || e.IsConjunction && kind.conjunction() {
			return nil, nil
		}
	}
	switch kind {
	case RandomEventGoodMoon:
		return MakeGoodMoonEvent(turn), nil
	case RandomEventBadMoon:
		return MakeBadMoonEvent(turn), nil
	case RandomEventConjunctionChaos:
		return MakeConjunctionChaosEvent(turn), nil
	case RandomEventConjunctionNature:
		return MakeConjunctionNatureEvent(turn), nil
	case RandomEventConjunctionSorcery:
		return MakeConjunctionSorceryEvent(turn), nil
	case RandomEventManaShort:
		return MakeManaShortEvent(turn), nil
	case RandomEventDisjunction:
		if !slices.ContainsFunc(m.Players, func(other *player.Player) bool {
			return other.GlobalEnchantments != nil && other.GlobalEnchantments.Size() > 0
		}) {
			return nil, nil
		}
		for _, other := range m.Players {
			if other.GlobalEnchantments != nil {
				other.ClearEnchantments()
			}
		}
		return MakeDisjunctionEvent(turn), nil
	case RandomEventDonation:
		gold := 105 + 5*roll(100)
		p.Gold += gold
		return MakeDonationEvent(turn, gold, p), nil
	case RandomEventPiracy:
		if p.Gold < 100 {
			return nil, nil
		}
		gold := p.Gold * (30 + roll(21)) / 100
		gold -= gold % 10 // Pirates take whole tens after calculating their share.
		p.Gold -= gold
		return MakePiracyEvent(turn, gold, p), nil
	case RandomEventGift:
		item := g.rollArtifact(p.Wizard, 0, "Create Artifact")
		if item == nil {
			return nil, nil
		}
		var vault GameEvent
		// Event_Twiddle sends the item to the human vault only.
		if p.IsHuman() {
			vault = &GameEventVault{CreatedArtifact: item, Player: p}
		}
		return MakeGiftEvent(turn, item.Name, p), vault
	case RandomEventDepletion, RandomEventNewMinerals:
		// Both DOS 1.31 mineral searches start at -1 and require
		// zero to enter the loop. They always use up one attempt.
		return nil, nil
	}
	town := m.eventCity(p, roll)
	if town == nil {
		return nil, nil
	}
	var e *RandomEvent
	switch kind {
	case RandomEventGreatMeteor:
		if turn < 150 {
			return nil, nil
		}
		people, troops, buildings := m.callTheVoid(town, p, roll)
		e = MakeGreatMeteorEvent(turn, town.Name, people, troops, len(buildings))
	case RandomEventEarthquake:
		people, troops, buildings := m.earthquake(town, p, roll)
		e = MakeEarthquakeEvent(turn, town.Name, people, troops, len(buildings))
		e.silent = people+troops+len(buildings) == 0
	case RandomEventDiplomaticMarriage:
		neutral := m.GetNeutralPlayer()
		town = m.eventCity(neutral, roll)
		if town == nil || turn < 150 {
			return nil, nil
		}
		m.changeAllegiance(town, neutral, p, false)
		e = MakeDiplomaticMarriageEvent(turn, town)
	case RandomEventRebellion:
		circle := town.HasSummoningCircle()
		neutral := m.GetNeutralPlayer()
		if neutral == nil || !m.changeAllegiance(town, p, neutral, true) {
			return nil, nil
		}
		e = MakeRebellionEvent(turn, town)
		if circle {
			e.Message += circleReturnNotice(p)
		}
	case RandomEventPlague:
		if m.PopulationBoomActive(town) {
			return nil, nil
		}
		e = MakePlagueEvent(turn, town)
	case RandomEventPopulationBoom:
		if m.PlagueActive(town) {
			return nil, nil
		}
		e = MakePopulationBoomEvent(turn, town)
	default:
		return nil, nil
	}
	e.TargetCity, e.TargetPlayer = town, p
	return e, nil
}

func (kind RandomEventType) conjunction() bool {
	switch kind {
	case RandomEventGoodMoon, RandomEventBadMoon, RandomEventConjunctionChaos, RandomEventConjunctionNature, RandomEventConjunctionSorcery, RandomEventManaShort:
		return true
	}
	return false
}

func (g *Game) rollEvent(roll func(int) int) (*RandomEvent, GameEvent) {
	m := g.Model
	pressure := m.eventPressure()
	if roll(512) >= pressure {
		return nil, nil
	}
	for range 5 {
		kind := eventOrder[roll(len(eventOrder))]
		p := m.eventVictim(kind, roll)
		if p == nil {
			continue
		}
		e, extra := g.tryEvent(kind, p, roll)
		if e == nil {
			continue
		}
		m.LastEventTurn, m.eventDelay = m.TurnNumber, 0
		return e, extra
	}
	return nil, nil
}

// Apply the first plague check immediately. The fifth follow-up check
// sees a duration counter of four, the first allowed ending roll.
func (e *RandomEvent) expires(turn uint64, roll func(int) int) bool {
	if e.Type == RandomEventPlague {
		c := e.TargetCity
		if c == nil {
			return true
		}
		if roll(10) < c.PlagueLossFaces() {
			c.Population -= 1000
			c.ResetCitizens()
		}
		// DOS also checks the floor after the first month, even
		// when the town was already smaller before it fell ill.
		if turn > e.BirthYear && c.Citizens() < 2 {
			c.Population = 2000 + c.Population%1000
			c.ResetCitizens()
			return true
		}
	}
	if turn <= e.BirthYear {
		return false
	}
	age := int(turn - e.BirthYear)
	n := roll(20)
	if age < 5 {
		return false
	}
	if e.IsConjunction {
		return n < age-3
	}
	return n == 0
}

func (g *Game) advanceEvents(enabled bool, roll func(int) int) {
	m := g.Model
	changed := false
	if enabled {
		if e, extra := g.rollEvent(roll); e != nil {
			changed = true
			if !e.Instant {
				m.RandomEvents = append(m.RandomEvents, e)
			}
			if m.Events != nil {
				if !e.silent {
					m.Events <- &GameEventShowRandomEvent{Event: e, Starting: true}
				}
				if extra != nil {
					m.Events <- extra
				}
			}
		}
	}
	m.RandomEvents = slices.DeleteFunc(m.RandomEvents, func(e *RandomEvent) bool {
		if e.TargetCity != nil {
			c := e.TargetCity
			if town, _ := m.FindCity(c.X, c.Y, c.Plane); town != c {
				return true
			}
		}
		if !e.expires(m.TurnNumber, roll) {
			return false
		}
		changed = true
		if m.Events != nil {
			m.Events <- &GameEventShowRandomEvent{Event: e, Starting: false}
		}
		return true
	})
	if changed {
		for _, p := range m.Players {
			p.UpdateUnrest()
		}
		m.RefreshUI()
	}
}

// The third-party reports require prior diplomatic contact. Don't
// announce a rival's windfall as money arriving in the human treasury.
func (msg *GameEventShowRandomEvent) noticeFor(human *player.Player) *RandomEvent {
	e := msg.Event
	if e == nil || e.silent {
		return nil
	}
	owner := e.TargetPlayer
	if owner == nil || owner == human {
		return e
	}
	if _, met := human.GetDiplomaticRelation(owner); !msg.Starting || !met {
		return nil
	}
	other := *e
	name := owner.Wizard.Name
	switch e.Type {
	case RandomEventDonation:
		other.Message = fmt.Sprintf("A wealthy merchant has donated gold to %s.", name)
	case RandomEventPiracy:
		other.Message = fmt.Sprintf("Pirates have plundered the treasury of %s.", name)
	case RandomEventGift:
		other.Message = fmt.Sprintf("An ancient god has bestowed a relic upon %s.", name)
	case RandomEventDiplomaticMarriage:
		other.Message = fmt.Sprintf("A diplomatic marriage has brought %s into the empire of %s.", e.TargetCity.Name, name)
	default:
		other.Message = fmt.Sprintf("News from %s\n%s", name, e.Message)
	}
	return &other
}
