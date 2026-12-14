package city

import (
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// One calculation for the city, tax preview and monthly settlement.
// Keep the rate terms separate from whole citizens until after truncation.
type Unrest struct {
	Citizens, TaxPercent, RacePercent, FaminePercent               int
	Religious, PowerBonus, OtherBuildings                          int
	EvilPresence, StreamOfLife                                     bool
	Disaster                                                       data.Enchantment
	CursedLands, Pestilence, DarkRituals, GaiasBlessing, JustCause int
	Guards, Fantastic                                              int
}

func TaxUnrest(rate fraction.Fraction) int {
	for halves, percent := range [...]int{0, 10, 20, 30, 45, 60, 75} {
		if rate.Equals(fraction.Make(halves, 2)) {
			return percent
		}
	}
	return 0
}

func (u Unrest) Percent() int { return u.TaxPercent + u.RacePercent + u.FaminePercent }
func (u Unrest) Base() int    { return u.Citizens * u.Percent() / 100 }
func (u Unrest) Pairs() int   { return min(4, u.Guards/2) }

func (u Unrest) BuildingRelief() int {
	// 1.31 overwrites the entire building subtotal in these two cases.
	switch u.Disaster {
	case data.EnchantmentArmageddon:
		return -2
	case data.EnchantmentGreatWasting:
		return -1
	}
	return u.Religious + u.PowerBonus + u.OtherBuildings
}

func (u Unrest) Rebels() int {
	if u.StreamOfLife {
		return 0
	}
	total := u.Base() + u.CursedLands + u.Pestilence + u.DarkRituals
	total -= u.BuildingRelief() + u.Pairs() + u.GaiasBlessing + u.JustCause
	return min(u.Citizens, max(0, total))
}

// Classic 1.31 City_Rebel_Count rounds the percentages, religious bonus
// and garrison separately. A single guard cannot complete a religious half.
func (city *City) ComputeUnrest() int { return city.Unrest().Rebels() }

func (city *City) Unrest() Unrest {
	u := Unrest{Citizens: city.Citizens(), StreamOfLife: city.HasEnchantment(data.CityEnchantmentStreamOfLife)}
	if u.StreamOfLife {
		return u
	}
	owner := city.ReignProvider
	u.TaxPercent = TaxUnrest(owner.GetTaxRate())
	u.RacePercent = int(math.Round(100 * city.InteracialUnrest()))
	if city.HasEnchantment(data.CityEnchantmentFamine) {
		u.FaminePercent = 25
	}

	u.EvilPresence = city.HasEnchantment(data.CityEnchantmentEvilPresence) && !owner.HasDeathBooks()
	if !u.EvilPresence {
		for _, b := range [...]building.Building{building.BuildingShrine, building.BuildingTemple, building.BuildingParthenon, building.BuildingCathedral} {
			if city.Buildings.Contains(b) {
				u.Religious++
			}
		}
		if owner.HasDivinePower() || owner.HasInfernalPower() {
			u.PowerBonus = u.Religious / 2
		}
	}
	if city.Buildings.Contains(building.BuildingOracle) {
		u.OtherBuildings += 2
	}
	if city.Buildings.Contains(building.BuildingAnimistsGuild) {
		u.OtherBuildings++
	}
	for banner, globals := range city.CityServices.GetAllGlobalEnchantments() {
		if banner == owner.GetBanner() {
			continue
		}
		if globals.Contains(data.EnchantmentArmageddon) {
			u.Disaster = data.EnchantmentArmageddon
			break
		}
		if globals.Contains(data.EnchantmentGreatWasting) {
			u.Disaster = data.EnchantmentGreatWasting
		}
	}
	if city.HasEnchantment(data.CityEnchantmentCursedLands) {
		u.CursedLands = 1
	}
	if city.HasEnchantment(data.CityEnchantmentPestilence) {
		u.Pestilence = 2
	}
	if city.HasEnchantment(data.CityEnchantmentDarkRituals) {
		u.DarkRituals = 1
	}
	if city.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
		u.GaiasBlessing = 2
	}
	if owner.GetGlobalEnchantments().Contains(data.EnchantmentJustCause) {
		u.JustCause = 1
	}
	for _, unit := range city.GetGarrison() {
		// Heroes and normal units count even after Chaos Channels or reanimation.
		if unit.GetRawUnit().Race == data.RaceFantastic {
			u.Fantastic++
		} else {
			u.Guards++
		}
	}
	return u
}
