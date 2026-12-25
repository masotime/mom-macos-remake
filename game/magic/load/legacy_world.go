package load

import (
	"encoding/binary"
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

// The sixth slot owns independent settlements and wandering monsters,
// even if fewer than five wizards started the game.
const neutralSlot = NumPlayers - 1

// The DOS AI stores signed words in the neutral wizard's unused spell slots.
func (save *SaveGame) circleTimer(wizard int) int {
	if wizard <= 0 || wizard >= neutralSlot || len(save.PlayerData) <= neutralSlot {
		return 0
	}
	slots := save.PlayerData[neutralSlot].SpellsList
	offset := 0xe0 + 2*wizard
	if offset+2 > len(slots) {
		return 0
	}
	return int(int16(binary.LittleEndian.Uint16(slots[offset:])))
}

func (save *SaveGame) restoreNeutral(g *game.Game, wizards []setup.WizardCustom) {
	m := g.Model
	p := player.MakePlayer(setup.WizardCustom{Name: "Raiders", Base: data.WizardMerlin, Race: data.RaceBarbarian, Banner: data.BannerBrown}, false, WorldWidth, WorldHeight, nil, m)
	p.StrategicCombat = true
	neutral := ai.MakeRaiderAI()
	if len(save.PlayerData) > neutralSlot {
		// In slot six these wizard fields hold progress toward the
		// next band, not unit and spell prices.
		record := save.PlayerData[neutralSlot]
		neutral.Schedule = ai.RaidSchedule{
			Monsters: int(int16(record.AverageUnitCost)),
			Raiders:  int(int16(record.CastingCostOriginal)),
		}
	}
	p.AIBehavior = neutral
	m.Players = append(m.Players, p)
	save.restoreArmy(p, neutralSlot, nil)
	for _, c := range save.convertCities(p, neutralSlot, wizards, g, m.ArcanusMap, m.MyrrorMap) {
		p.AddCity(c)
	}
}

func importRatings(turn uint64, d PlayerData) []player.WizardPower {
	if turn == 0 {
		return nil
	}
	// DOS shifts the most recent 288 months down by one after turn 287.
	// Keep absolute month numbers for the HD plot and following turns.
	out := make([]player.WizardPower, turn)
	n := min(len(out), len(d.Historian))
	for i, v := range d.Historian[:n] {
		value := int(v)
		out[len(out)-n+i].History = &value
	}
	last := &out[len(out)-1]
	last.Magic = int(d.Astrology.MagicPower)
	last.Army = int(d.Astrology.ArmyStrength)
	last.SpellResearch = int(d.Astrology.SpellResearch)
	return out
}

func (save *SaveGame) restoreEvents(m *game.GameModel) {
	e := save.Events
	m.LastEventTurn = uint64(max(0, e.LastEvent))
	start := func(duration int16) uint64 {
		// An event begins with duration 0 before the month increments.
		return m.TurnNumber - min(m.TurnNumber, 1+uint64(max(0, duration)))
	}
	worldwide := func(status, duration int16, makeEvent func(uint64) *game.RandomEvent) {
		if status == 2 {
			m.RandomEvents = append(m.RandomEvents, makeEvent(start(duration)))
		}
	}
	worldwide(e.GoodMoonStatus, e.GoodMoonDuration, game.MakeGoodMoonEvent)
	worldwide(e.BadMoonStatus, e.BadMoonDuration, game.MakeBadMoonEvent)
	worldwide(e.ConjunctionChaosStatus, e.ConjunctionChaosDuration, game.MakeConjunctionChaosEvent)
	worldwide(e.ConjunctionNatureStatus, e.ConjunctionNatureDuration, game.MakeConjunctionNatureEvent)
	worldwide(e.ConjunctionSorceryStatus, e.ConjunctionSorceryDuration, game.MakeConjunctionSorceryEvent)
	worldwide(e.ManaShortageStatus, e.ManaShortageDuration, game.MakeManaShortEvent)
	town := func(status, duration, index, owner int16, makeEvent func(uint64, *city.City) *game.RandomEvent) {
		if status != 2 || index < 0 || index >= save.NumCities || int(index) >= len(save.Cities) {
			return
		}
		r := save.Cities[index]
		c, p := m.FindCity(int(r.X), int(r.Y), data.Plane(r.Plane))
		if c == nil {
			return
		}
		event := makeEvent(start(duration), c)
		event.TargetPlayer = p
		if owner >= 0 && owner < save.NumPlayers && int(owner) < len(m.Players) {
			event.TargetPlayer = m.Players[owner]
		}
		m.RandomEvents = append(m.RandomEvents, event)
	}
	town(e.PlagueStatus, e.PlagueDuration, e.PlagueData, e.PlaguePlayer, game.MakePlagueEvent)
	town(e.PopulationBoomStatus, e.PopulationBoomDuration, e.PopulationBoomData, e.PopulationBoomPlayer, game.MakePopulationBoomEvent)
}
