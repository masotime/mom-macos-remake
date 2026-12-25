package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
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

type raidSite struct {
	pos   data.PlanePoint
	realm data.MagicType
}

func (s *RaidSchedule) advance(self *player.Player, services player.AIServices, roll func(int) int) {
	difficulty := min(4, int(services.GetDifficulty()))
	turn := services.GetTurnNumber()
	if len(self.Cities) > 0 && tickRaid(&s.Raiders, 30, difficulty, roll) {
		if !launchRaid(self, services, difficulty, turn, roll) {
			s.Monsters += 15
		}
	}
	var sites []raidSite
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		world := services.GetMap(plane)
		if world == nil {
			continue
		}
		for _, p := range world.GetEncounterLocations() {
			site := world.GetEncounter(p.X, p.Y)
			if site == nil || len(site.Units) == 0 {
				continue
			}
			first := site.Units[0]
			realm := first.Realm
			if first.Race != data.RaceFantastic {
				realm = data.DeathMagic
			}
			if realm == data.LifeMagic {
				continue
			}
			sites = append(sites, raidSite{data.PlanePoint{X: p.X, Y: p.Y, Plane: plane}, realm})
		}
	}
	if len(sites) == 0 || !tickRaid(&s.Monsters, 50-5*difficulty, difficulty, roll) || turn < 50 {
		return
	}
	// A monster site needs a wizard town on its own landmass. Choose
	// uniformly among eligible sites, then test the exit square once.
	var chosen raidSite
	count := 0
	var halve bool
	regions := wizardRegions(services, self)
	for _, site := range sites {
		region := regions[site.pos]
		if !region.settled {
			continue
		}
		count++
		if roll(count) == 0 {
			chosen = site
			halve = region.rivalFortress && !region.humanFortress
		}
	}
	if count == 0 {
		return
	}
	dest, ok := raidExit(chosen.pos, services)
	if !ok {
		return
	}
	budget := (roll(difficulty+1) + roll(difficulty+1) + 2) * int(turn) / 5
	if halve {
		budget /= 2
	}
	for _, monster := range rampage(chosen.realm, budget, roll) {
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
func wizardRegions(services player.AIServices, self *player.Player) map[data.PlanePoint]occupiedRegion {
	regions := make(map[data.PlanePoint]occupiedRegion)
	enemies := services.GetEnemies(self)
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
	regions := wizardRegions(services, self)
	cities := self.GetCities()
	// Sample without replacement instead of repeatedly drawing ineligible
	// towns. A failed city search advances the monster clock.
	for len(cities) > 0 {
		i := roll(len(cities))
		town := cities[i]
		cities[i] = cities[len(cities)-1]
		cities = cities[:len(cities)-1]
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
