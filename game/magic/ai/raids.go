package ai

import (
	"cmp"
	"image"
	"math/rand/v2"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Both counters belong to the neutral player and advance after its
// movements. A reload must not postpone the next group.
type RaidSchedule struct {
	Raiders  int `json:"raiders"`
	Monsters int `json:"monsters"`
}

func tickRaid(counter *int, threshold, difficulty int, roll func(int) int) bool {
	*counter += 1 + roll(difficulty+1)
	if *counter < threshold {
		return false
	}
	*counter = 0
	return true
}

func rampageSource(record maplib.EncounterRecord) bool {
	e := record.Site
	if e == nil || len(e.Units) == 0 {
		return false
	}
	// The first roster entry doubles as the DOS empty-guard marker.
	first := e.Units[0]
	return !first.Equals(units.HeroBrax) && (first.Race != data.RaceFantastic || first.Realm != data.LifeMagic)
}

func monsterSource(table []maplib.EncounterRecord, regions map[data.PlanePoint]occupiedRegion, home data.Plane, roll func(int) int) *maplib.EncounterRecord {
	// The original die cannot address very large Studio maps. Keep all
	// their sites eligible, independently of Go's map iteration order.
	if len(table) > maplib.EncounterSlots {
		var candidates []int
		for i, record := range table {
			if rampageSource(record) && regions[record.Point].settled {
				candidates = append(candidates, i)
			}
		}
		if len(candidates) == 0 {
			return nil
		}
		return &table[candidates[rand.IntN(len(candidates))]]
	}
	for attempt := 1; attempt <= 1000; attempt++ {
		record := &table[roll(len(table))]
		if !rampageSource(*record) || !regions[record.Point].settled {
			continue
		}
		// The 1.31 plane retry rolls again without clearing the chosen
		// site. Bound it for fixed dice. Attempt 1,000 is too late.
		for range 1000 {
			if roll(3) == 0 || record.Point.Plane == home {
				break
			}
		}
		if attempt == 1000 {
			return nil
		}
		return record
	}
	return nil
}

func (s *RaidSchedule) advance(self *player.Player, services player.AIServices, roll func(int) int) {
	difficulty := min(4, int(services.GetDifficulty()))
	turn := services.GetTurnNumber()
	if len(self.Cities) > 0 && tickRaid(&s.Raiders, 30, difficulty, roll) {
		if !launchRaid(self, services, difficulty, turn, roll) {
			s.Monsters += 15
		}
	}
	table := maplib.IndexEncounters(services.GetMap(data.PlaneArcanus), services.GetMap(data.PlaneMyrror))
	if !slices.ContainsFunc(table, rampageSource) || !tickRaid(&s.Monsters, 50-5*difficulty, difficulty, roll) || turn < 50 {
		return
	}
	enemies := services.GetEnemies(self)
	regions := wizardRegions(services, enemies)
	home := data.PlaneArcanus
	for _, p := range enemies {
		if p.IsHuman() {
			if c := p.FindFortressCity(); c != nil {
				home = c.Plane
			}
			break
		}
	}
	chosen := monsterSource(table, regions, home, roll)
	if chosen == nil {
		return
	}
	region := regions[chosen.Point]
	first := chosen.Site.Units[0]
	realm := first.Realm
	if first.Race != data.RaceFantastic {
		realm = data.DeathMagic
	}
	dest, ok := raidExit(chosen.Point, services)
	if !ok {
		return
	}
	budget := (roll(difficulty+1) + roll(difficulty+1) + 2) * int(turn) / 5
	if region.rivalFortress && !region.humanFortress {
		budget /= 2
	}
	for _, monster := range rampage(realm, budget, roll) {
		if !deployBandMember(self, dest, monster, 0) {
			break
		}
	}
}

type occupiedRegion struct {
	settled, humanFortress, rivalFortress bool
}

// Build this index only when one of the counters matures. Land can
// change between months, including across the map seam.
func wizardRegions(services player.AIServices, enemies []*player.Player) map[data.PlanePoint]occupiedRegion {
	regions := make(map[data.PlanePoint]occupiedRegion)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		world := services.GetMap(plane)
		if world == nil {
			continue
		}
		for _, land := range world.GetContinents() {
			var region occupiedRegion
			for _, enemy := range enemies {
				for _, town := range enemy.Cities {
					if town.Plane != plane || !land.Contains(image.Pt(town.X, town.Y)) {
						continue
					}
					region.settled = true
					if town.HasFortress() {
						if enemy.IsHuman() {
							region.humanFortress = true
						} else {
							region.rivalFortress = true
						}
					}
				}
			}
			if region.settled {
				for _, p := range land.Values() {
					regions[data.PlanePoint{X: p.X, Y: p.Y, Plane: plane}] = region
				}
			}
		}
	}
	return regions
}

func raidExit(origin data.PlanePoint, services player.AIServices) (data.PlanePoint, bool) {
	world := services.GetMap(origin.Plane)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			x, y := world.WrapX(origin.X+dx), origin.Y+dy
			if y < 0 || y >= world.Height() || !world.GetTile(x, y).Tile.IsLand() || world.GetEncounter(x, y) != nil {
				continue
			}
			if town, _ := services.FindCity(x, y, origin.Plane); town != nil {
				continue
			}
			if s, _ := services.FindStack(x, y, origin.Plane); s != nil {
				continue
			}
			return data.PlanePoint{X: x, Y: y, Plane: origin.Plane}, true
		}
	}
	return data.PlanePoint{}, false
}

func raidSize(defenders, difficulty int, rivalFortress bool, plane data.Plane, turn uint64) int {
	count := defenders * difficulty / 6
	if rivalFortress {
		count = count * 2 / 3
	}
	if plane == data.PlaneMyrror && turn < 200 {
		count /= 2
	}
	return min(data.MaxUnitsInStack, max(1, count))
}

func raidExperience(turn uint64) int {
	level := units.ExperienceRecruit
	switch {
	case turn > 250:
		level = units.ExperienceElite
	case turn > 120:
		level = units.ExperienceVeteran
	case turn > 40:
		level = units.ExperienceRegular
	}
	return level.ExperienceRequired(false, false)
}

func launchRaid(self *player.Player, services player.AIServices, difficulty int, turn uint64, roll func(int) int) bool {
	regions := wizardRegions(services, services.GetEnemies(self))
	// The die includes wizard towns and previously rejected towns. A
	// successful last roll counts here, unlike the lair search. Cache
	// rejections so a remote island doesn't require 1,000 exit scans.
	cities := services.AllCities()
	if len(cities) == 0 {
		return false
	}
	draw := roll
	if len(cities) > 512 {
		draw = rand.IntN // expanded maps can exceed the nine-bit die
	}
	tried := make([]bool, len(cities))
	for range 1000 {
		i := draw(len(cities))
		if tried[i] {
			continue
		}
		tried[i] = true
		town := cities[i]
		if self.FindCity(town.X, town.Y, town.Plane) != town {
			continue
		}
		region := regions[town.GetPlanePoint()]
		if !region.settled {
			continue
		}
		guards := self.GetUnits(town.X, town.Y, town.Plane)
		if len(guards) == 0 {
			continue
		}
		dest, ok := raidExit(town.GetPlanePoint(), services)
		if !ok {
			continue
		}
		slices.SortStableFunc(guards, func(a, b units.StackUnit) int { return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder()) })
		guards = guards[:min(len(guards), data.MaxUnitsInStack)]
		formed := 0
		for range raidSize(len(guards), difficulty, region.rivalFortress, town.Plane, turn) {
			u := guards[roll(len(guards))].GetRawUnit()
			// 1.31 discards a draw through the Barbarian Swordsmen slot,
			// as well as settlers and transports. It does not draw again.
			if u.LbxFile == units.BarbarianSwordsmen.LbxFile && u.Index <= units.BarbarianSwordsmen.Index || u.IsSettlers() || u.HasAbility(data.AbilityTransport) {
				continue
			}
			if !deployBandMember(self, dest, u, raidExperience(turn)) {
				break
			}
			formed++
		}
		for _, unit := range guards[:formed/3] {
			self.RemoveUnit(unit)
		}
		return true
	}
	return false
}

func deployBandMember(self *player.Player, dest data.PlanePoint, u units.Unit, xp int) bool {
	member := units.MakeOverworldUnitFromUnit(u, dest.X, dest.Y, dest.Plane, self.GetBanner(), self.MakeExperienceInfo(), self.MakeUnitEnchantmentProvider())
	member.AddExperience(xp)
	return self.CreateUnit(member) != nil
}

// Keep every die face in roster order. The nine-bit die favors the
// first 42 faces slightly. Zero cost marks a rejected face.
const firstMonsterRoll = 151

type monsterFace struct {
	realm data.MagicType
	cost  int
}

var monsterRolls = func() [47]monsterFace {
	var rolls [47]monsterFace
	for i := range rolls {
		u := units.FromRoster(firstMonsterRoll + i)
		if u.Race == data.RaceFantastic && !u.HasAbility(data.AbilityTransport) {
			rolls[i].realm, rolls[i].cost = u.Realm, u.StrategicCost()
		}
	}
	return rolls
}()

func rampage(realm data.MagicType, budget int, roll func(int) int) []units.Unit {
	var out []units.Unit
	// Rejections still consume rolls after the ninth monster, as long
	// as enough of the budget remains.
	for attempt := 0; budget >= 25 && attempt < 2000; attempt++ {
		i := roll(len(monsterRolls))
		pick := monsterRolls[i]
		if pick.realm == realm && pick.cost > 0 && pick.cost <= budget && len(out) < data.MaxUnitsInStack {
			out = append(out, units.FromRoster(firstMonsterRoll+i))
			budget -= pick.cost
		}
	}
	return out
}
