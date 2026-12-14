package game

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The ordinary troops who can be dismissed for food or wages. Check
// the original type because Chaos Channels does not waive upkeep.
func canDismiss(u units.StackUnit) bool {
	return !u.IsHero() && u.GetRawUnit().Race != data.RaceFantastic && !u.IsTransport() && !u.IsUndead()
}

func manaBill(p *player.Player, world *GameModel) int {
	return p.ManaUpkeep(p.TotalUnitUpkeepMana() + p.TotalEnchantmentUpkeep(world))
}

// CheckDisband uses the same priorities as settlement. A projected mana
// shortfall can destroy spells even when the player has no summons.
func (g *Game) CheckDisband(p *player.Player) (gold, food, mana bool) {
	if !p.IsHuman() || p.HasEnchantment(data.EnchantmentTimeStop) {
		return
	}
	cash := max(0, p.Gold+p.GoldIncome())
	wages := p.TotalUnitUpkeepGold()
	for u := range p.Units() {
		if !canDismiss(u) {
			continue
		}
		gold = gold || wages > cash && u.GetUpkeepGold() > 0
		food = food || u.GetUpkeepFood() > 0
	}
	food = food && p.FoodPerTurn() < 0
	mana = p.Mana+p.ManaFromPower(g.Model.ComputePower(p)) < manaBill(p, g.Model)
	return
}

func recruitmentList(p *player.Player) []units.StackUnit {
	roster := slices.Collect(p.Units())
	slices.SortStableFunc(roster, func(a, b units.StackUnit) int { return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder()) })
	return roster
}

// Freeze production and food sales before removing anything. The two
// reserve counters temporarily allow 32,000 until after this month's debits.
func (g *Game) settleUpkeep(p *player.Player, power int, roll func(int) int) []string {
	if p.HasEnchantment(data.EnchantmentTimeStop) {
		return nil
	}
	p.Gold = max(0, min(32000, p.Gold+p.GoldIncome()))
	p.Mana = min(32000, p.Mana+p.ManaFromPower(power))
	var notices []string
	if p.IsHuman() {
		shortage := -p.FoodPerTurn()
		if shortage > 0 || p.Gold < p.TotalUnitUpkeepGold() {
			roster := recruitmentList(p)
			for _, u := range slices.Backward(roster) {
				if shortage <= 0 {
					break
				}
				if !canDismiss(u) || u.GetUpkeepFood() <= 0 {
					continue
				}
				shortage -= u.GetUpkeepFood()
				notices = append(notices, u.GetName()+" disbanded for lack of food.")
				p.RemoveUnit(u)
			}
			for _, u := range slices.Backward(roster) {
				if p.Gold >= p.TotalUnitUpkeepGold() {
					break
				}
				if !canDismiss(u) || u.GetUpkeepGold() <= 0 || p.FindStackByUnit(u) == nil {
					continue
				}
				notices = append(notices, u.GetName()+" disbanded for lack of gold.")
				p.RemoveUnit(u)
			}
		}
	}
	p.Gold = min(player.ReserveLimit, max(0, p.Gold-p.TotalUnitUpkeepGold()))
	if p.IsHuman() && p.Mana < manaBill(p, g.Model) {
		notices = append(notices, g.loseMagic(p, roll)...)
	}
	if len(notices) > 0 {
		notices = append(notices, g.lostTransport(p)...)
	}
	p.Mana = max(0, p.Mana-manaBill(p, g.Model))
	return notices
}

// Pick a category, advancing cyclically past any already tried. The
// original groups losses by subject, rather than peeling off individual
// spells. Re-evaluate the combined bill so Channeler rounding stays exact.
func (g *Game) loseMagic(p *player.Player, roll func(int) int) []string {
	var notices []string
	roster := recruitmentList(p)
	var tried [4]bool
	short := func() bool { return p.Mana < manaBill(p, g.Model) }
	for i := 0; i < len(tried) && short(); i++ {
		choice := roll(len(tried))
		for tried[choice] {
			choice = (choice + 1) % len(tried)
		}
		tried[choice] = true
		switch choice {
		case 0:
			for _, u := range roster {
				if !short() {
					break
				}
				if p.FindStackByUnit(u) == nil {
					continue
				}
				lost := false
				for _, e := range u.GetUpkeepEnchantments() {
					// Permanent mutations occupy flags, not enchantment slots, in DOS.
					if e.UpkeepMana() > 0 {
						u.RemoveEnchantment(e)
						lost = true
					}
				}
				if lost {
					notices = append(notices, "Enchantments on "+u.GetName()+" expired.")
				}
			}
		case 1:
			towns := g.Model.AllCities()
			slices.SortFunc(towns, func(i, j *city.City) int {
				// Stable tie break for older saves without founding order.
				return cmp.Or(cmp.Compare(i.Founded, j.Founded), cmp.Compare(i.Plane, j.Plane), cmp.Compare(i.Y, j.Y), cmp.Compare(i.X, j.X))
			})
			for _, town := range towns {
				if !short() {
					break
				}
				paid := false
				for _, e := range town.GetEnchantmentsCastBy(p.GetBanner()) {
					paid = paid || e.Enchantment.UpkeepMana() > 0
				}
				if paid {
					town.RemoveAllEnchantmentsByOwner(p.GetBanner())
					town.ResetCitizens()
					notices = append(notices, "Your enchantments on "+town.Name+" expired.")
				}
			}
		case 2:
			paid := false
			for _, e := range p.GlobalEnchantments.Values() {
				paid = paid || e.UpkeepMana() > 0
			}
			if paid {
				for _, e := range p.GlobalEnchantments.Values() {
					p.RemoveEnchantment(e)
				}
				for _, c := range g.Model.AllCities() {
					c.ResetCitizens()
				}
				notices = append(notices, "Your global enchantments expired.")
			}
		case 3:
			for _, u := range slices.Backward(roster) {
				if !short() {
					break
				}
				if u.GetRawUnit().Race != data.RaceFantastic || p.UnitManaUpkeep(u) <= 0 {
					continue
				}
				p.RemoveUnit(u)
				notices = append(notices, fmt.Sprintf("%s vanished for lack of mana.", u.GetName()))
			}
		}
	}
	return notices
}

// Only remove dependants actually stranded at sea. Losing Flight on a
// land square must never kill an unrelated unit. Include inactive carriers.
func (g *Game) lostTransport(p *player.Player) []string {
	var notices []string
	for _, s := range slices.Clone(p.Stacks) {
		if s.IsEmpty() {
			continue
		}
		m := g.GetMap(s.Plane())
		if m == nil || m.Data == nil || !m.GetTile(s.X(), s.Y()).Tile.IsWater() {
			continue
		}
		capacity := 0
		for _, u := range s.Units() {
			if u.HasAbility(data.AbilityWindWalking) {
				capacity = s.Size()
				break
			}
			capacity += int(u.GetAbilityValue(data.AbilityTransport))
		}
		for _, u := range slices.Clone(s.Units()) {
			if !u.IsLandWalker() {
				continue
			}
			if capacity > 0 {
				capacity--
				continue
			}
			p.RemoveUnit(u)
			notices = append(notices, u.GetName()+" was stranded at sea.")
		}
	}
	return notices
}
