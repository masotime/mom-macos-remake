package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

// DOS counts built and upgraded projects. The circle, fortress and
// visible spell effects share the HD cityscape, but add no buildings.
func townProjects(c *city.City) int {
	n := 0
	for _, b := range c.Buildings.Values() {
		if b.IsTownBuilding() {
			n++
		}
	}
	return n
}

func townValue(c *city.City, fortress int) int {
	v := c.Citizens()
	switch c.Race {
	case data.RaceBeastmen, data.RaceDarkElf, data.RaceDraconian, data.RaceDwarf:
		v *= 2
	}
	v += 2 * townProjects(c)
	if c.HasFortress() {
		v += fortress
	}
	return v
}

func EnemyTown(p *player.Player, world player.AIServices, s spellbook.Spell) *city.City {
	enchant := data.GetCityEnchantmentByName(s.Name)
	// The classic AI checks Chaos Ward for Earthquake, even though
	// the spell is Nature and ignores automatic counters during resolution.
	ward := s.Magic
	if s.Name == "Earthquake" {
		ward = data.ChaosMagic
	}
	best := 0
	var target *city.City
	for _, victim := range hostileWizards(p, world.GetEnemies(p)) {
		// Inverted in 1.31. Only the human selector rejects a ruler with Death books.
		if s.Name == "Evil Presence" && victim.Wizard.MagicLevel(data.DeathMagic) == 0 {
			continue
		}
		for _, c := range victim.GetCities() {
			if !p.KnowsTown(c) || c.HasEnchantment(data.CityEnchantmentConsecration) || c.IsProtectedAgainst(ward) || enchant != data.CityEnchantmentNone && c.HasEnchantment(enchant) {
				continue
			}
			score := townValue(c, 200)
			if victim.IsHuman() {
				score *= 2
			}
			if score > best {
				target, best = c, score
			}
		}
	}
	return target
}

func garrison(p *player.Player, c *city.City) int {
	if c == nil {
		return 0
	}
	guards := p.GetUnits(c.X, c.Y, c.Plane)
	orderByRecruitment(guards)
	return ownStrength(guards)
}

// FortressDestination serves both Move Fortress and Spell of Return.
// Keep the first match in founding order on ties. During exile there is
// no old fortress to beat. Allow a return even with no defenders anywhere.
func FortressDestination(p *player.Player) *city.City {
	home := p.FindFortressCity()
	best := garrison(p, home)
	if home == nil {
		best = -1
	}
	var target *city.City
	for _, c := range p.GetCities() {
		if c != home {
			if score := garrison(p, c); score > best {
				target, best = c, score
			}
		}
	}
	return target
}

func ward(c *city.City, first, second data.MagicType, roll func(int) int) data.CityEnchantment {
	for _, r := range []data.MagicType{first, second} {
		if r >= data.LifeMagic && r <= data.ChaosMagic && !c.IsProtectedAgainst(r) {
			return data.CityEnchantmentLifeWard + data.CityEnchantment(r-data.LifeMagic)
		}
	}
	if roll(10) == 0 {
		var options []data.CityEnchantment
		for e := data.CityEnchantmentLifeWard; e <= data.CityEnchantmentChaosWard; e++ {
			if !c.HasEnchantment(e) {
				options = append(options, e)
			}
		}
		if len(options) > 0 {
			return options[roll(len(options))]
		}
	}
	return data.CityEnchantmentNone
}

// circleDestination is a preview. Re-evaluate the island and its towns
// on completion, after any intervening conquests or changes of fortress.
func circleDestination(p *player.Player, world player.AIServices) *city.City {
	home := p.FindFortressCity()
	if home == nil || !home.HasSummoningCircle() {
		return home
	}
	if len(p.Cities) < 2 {
		return nil
	}

	// Rank continents by foreign (including neutral) minus friendly towns.
	// As elsewhere in the HD planner, only count known foreign settlements.
	land := indexContinents(world)
	pressure := make(map[*landBalance]int)
	for _, c := range world.AllCities() {
		b := land[c.GetPlanePoint()]
		if b != nil {
			if p.FindCity(c.X, c.Y, c.Plane) == c {
				pressure[b]--
			} else if p.IsExplored(c.X, c.Y, c.Plane) {
				pressure[b]++
			}
		}
	}

	var island *landBalance
	towns := p.GetCities()
	for _, c := range towns {
		b := land[c.GetPlanePoint()]
		if b != nil && (island == nil || pressure[b] > pressure[island]) {
			island = b
		}
	}
	if island == nil {
		return nil
	}
	var target *city.City
	best := 0
	for _, c := range towns {
		if c != home && land[c.GetPlanePoint()] == island && c.Citizens() > best {
			target, best = c, c.Citizens()
		}
	}
	return target
}

// FriendlyTown is called again at completion. A city that changed hands
// while the wizard was casting must never receive the spell.
func FriendlyTown(p *player.Player, world player.AIServices, s spellbook.Spell, roll func(int) int) (*city.City, data.CityEnchantment) {
	best := 0
	var target *city.City
	var effect data.CityEnchantment
	var first, second data.MagicType
	switch s.Name {
	case "Move Fortress":
		return FortressDestination(p), effect
	case "Summoning Circle":
		if home := p.FindFortressCity(); home != nil {
			if home.HasSummoningCircle() {
				p.AIMagic.CircleTimer = 21 + roll(30)
			} else {
				p.AIMagic.CircleTimer = 2 + roll(50) + roll(50)
			}
		}
		return circleDestination(p, world), effect
	case "Spell Ward", "Consecration":
		for _, other := range world.GetEnemies(p) {
			if other.IsHuman() {
				first, second = spellRealms(other)
				break
			}
		}
		if s.Name == "Consecration" && first != data.DeathMagic && second != data.DeathMagic && first != data.ChaosMagic && second != data.ChaosMagic && roll(10) != 0 {
			return nil, effect
		}
	}
	enchant := data.GetCityEnchantmentByName(s.Name)
	for _, c := range p.GetCities() {
		if enchant != data.CityEnchantmentNone && c.HasEnchantment(enchant) {
			continue
		}
		value := townValue(c, 2*int(world.GetTurnNumber()))
		choice := enchant
		switch s.Name {
		case "Wall of Stone":
			if c.Buildings.Contains(building.BuildingCityWalls) {
				continue
			}
		case "Dark Rituals":
			if !c.Buildings.Contains(building.BuildingTemple) {
				continue
			}
		case "Spell Ward":
			if value <= best {
				continue
			}
			choice = ward(c, first, second, roll)
			if choice == data.CityEnchantmentNone {
				continue
			}
		default:
			if enchant == data.CityEnchantmentNone {
				continue
			}
		}
		if value > best {
			best, target, effect = value, c, choice
		}
	}
	return target, effect
}
