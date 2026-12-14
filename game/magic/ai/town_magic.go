package ai

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func townValue(c *city.City, fortress int) int {
	v := c.Citizens()
	switch c.Race {
	case data.RaceBeastmen, data.RaceDarkElf, data.RaceDraconian, data.RaceDwarf:
		v *= 2
	}
	v += 2 * c.Buildings.Size()
	if c.HasFortress() {
		v += fortress
	}
	return v
}

func EnemyTown(p *player.Player, world player.AIServices, s spellbook.Spell) *city.City {
	enchant := data.GetCityEnchantmentByName(s.Name)
	best := 0
	var target *city.City
	for _, victim := range hostileWizards(p, world.GetEnemies(p)) {
		if s.Name == "Evil Presence" && victim.Wizard.MagicLevel(data.DeathMagic) == 0 {
			continue
		}
		for _, c := range victim.GetCities() {
			if !p.IsTileExplored(c.X, c.Y, c.Plane) || c.HasEnchantment(data.CityEnchantmentConsecration) || !c.CanTarget(s) || enchant != data.CityEnchantmentNone && c.HasEnchantment(enchant) {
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

// 1.31 builds one strength total per town, including troops under
// separate orders. The first unit opens the record. Later units below
// the Barbarian Swordsmen index take a one-third reduction, even the
// Catapult and Barbarian Spearmen. Transports already contribute zero.
func garrison(p *player.Player, c *city.City) int {
	if c == nil {
		return 0
	}
	guards := p.GetUnits(c.X, c.Y, c.Plane)
	slices.SortStableFunc(guards, func(a, b units.StackUnit) int {
		return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder())
	})
	total := 0
	for i, u := range guards {
		n := militaryValue(u)
		id := u.GetRawUnit().GetId()
		if i > 0 && (u.IsHero() || id == units.Catapult.GetId() || id == units.BarbarianSpearmen.GetId()) {
			n = 2 * n / 3
		}
		total += n
	}
	return total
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
		case "Summoning Circle":
			if c.Buildings.Contains(building.BuildingSummoningCircle) {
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
