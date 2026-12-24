package game

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Both shortfalls exempt ships and native summons. Only food also
// exempts heroes. Use the original type even after Chaos Channels.
func canDismiss(u units.StackUnit) bool {
	return u.GetRawUnit().Race != data.RaceFantastic && !u.IsTransport() && !u.IsUndead()
}

func manaBill(p *player.Player, world *GameModel) int {
	return p.ManaUpkeep(p.TotalUnitUpkeepMana() + p.TotalEnchantmentUpkeep(world))
}

// combatUpkeepReserve is a forecast at battle entry. Recompute the stock
// after each spell, leaving the final bill to monthly settlement. Losses
// in battle, territorial changes and new enchantments can change the bill.
func (m *GameModel) combatUpkeepReserve(p *player.Player) int {
	if !p.IsHuman() {
		return 0
	}
	if caster := m.stoppedBy(); caster != nil {
		if p == caster {
			return data.EnchantmentTimeStop.UpkeepMana()
		}
		return 0
	}
	return max(0, -p.ManaPerTurn(m.ComputePower(p), m))
}

// Predict the shortfall before disbanding anyone. An invasion, new orders
// from other rulers or a random event can still change what is owed.
func (g *Game) upkeepShortfall(p *player.Player) (gold, food, mana int) {
	if !p.IsHuman() || p.HasEnchantment(data.EnchantmentTimeStop) {
		return
	}
	cash, reserve := afterCollection(p, g.Model.ComputePower(p))
	wages := p.TotalUnitUpkeepGold()
	netFood := p.FoodPerTurn()
	for u := range p.Units() {
		if !canDismiss(u) {
			continue
		}
		if u.GetUpkeepGold() > 0 {
			gold = max(0, wages-cash)
		}
		if !u.IsHero() && u.GetUpkeepFood() > 0 {
			food = max(0, -netFood)
		}
	}
	mana = max(0, manaBill(p, g.Model)-reserve)
	return
}

// CheckDisband includes the risk of losing enchantments without summons.
func (g *Game) CheckDisband(p *player.Player) (gold, food, mana bool) {
	gp, rations, mp := g.upkeepShortfall(p)
	return gp > 0, rations > 0, mp > 0
}

func (g *Game) upkeepWarning(p *player.Player) string {
	gp, food, mp := g.upkeepShortfall(p)
	var needs []string
	if food > 0 {
		needs = append(needs, fmt.Sprintf("%d food", food))
	}
	if gp > 0 {
		needs = append(needs, fmt.Sprintf("%d gold", gp))
	}
	if mp > 0 {
		needs = append(needs, fmt.Sprintf("%d mana", mp))
	}
	if len(needs) == 0 {
		return ""
	}
	msg := "Upkeep may fall short by " + strings.Join(needs, ", ") + "."
	if gp+food > 0 {
		msg += " The newest eligible troops disband first."
	}
	if gp > 0 {
		for _, h := range p.Heroes {
			if h != nil && h.GetUpkeepGold() > 0 {
				msg += " Unpaid heroes leave with their equipment."
				break
			}
		}
	}
	if mp > 0 {
		msg += " Spells or summons may be lost."
	}
	return msg + " End the turn anyway?"
}

func recruitmentList(p *player.Player) []units.StackUnit {
	roster := slices.Collect(p.Units())
	slices.SortStableFunc(roster, func(a, b units.StackUnit) int { return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder()) })
	return roster
}

// The roster can have several identical units. Report which garrison or
// field army needs replacing, even after a loss midway through the month.
func upkeepUnit(p *player.Player, u units.StackUnit) string {
	x, y, plane := u.GetX(), u.GetY(), u.GetPlane()
	if c := p.FindCity(x, y, plane); c != nil {
		return units.DisplayName(u) + " in " + c.Name
	}
	return fmt.Sprintf("%s on %s (%d, %d)", units.DisplayName(u), plane, x, y)
}

// Freeze production and food sales before removing anything. The two
// reserve counters temporarily allow 32,000 until after this month's debits.
func collectIncome(p *player.Player, power int) {
	p.Gold, p.Mana = afterCollection(p, power)
}

func afterCollection(p *player.Player, power int) (int, int) {
	return max(0, min(player.CollectionLimit, p.Gold+p.GoldIncome())), min(player.CollectionLimit, p.Mana+p.ManaFromPower(power))
}

// Random events intervene between collection and maintenance.
func (g *Game) payUpkeep(p *player.Player, roll func(int) int) []string {
	var notices []string
	wages := p.TotalUnitUpkeepGold()
	if p.IsHuman() {
		shortage := -p.FoodPerTurn()
		if shortage > 0 || p.Gold < wages {
			roster := recruitmentList(p)
			for _, u := range slices.Backward(roster) {
				if shortage <= 0 {
					break
				}
				if u.IsHero() || !canDismiss(u) || u.GetUpkeepFood() <= 0 {
					continue
				}
				shortage -= u.GetUpkeepFood()
				notices = append(notices, upkeepUnit(p, u)+" disbanded for lack of food.")
				p.RemoveUnit(u)
			}
			// Assess Fame after food losses. Losing a Legendary hero
			// only changes the discount on future bills.
			wages = p.TotalUnitUpkeepGold()
			for _, u := range slices.Backward(roster) {
				if p.Gold >= wages {
					break
				}
				if !canDismiss(u) || u.GetUpkeepGold() <= 0 || p.FindStackByUnit(u) == nil {
					continue
				}
				wages = max(0, wages-u.GetUpkeepGold())
				notices = append(notices, upkeepUnit(p, u)+" disbanded for lack of gold.")
				p.DismissUnit(u)
			}
		}
	}
	p.Gold = max(0, p.Gold-wages)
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
// spells. Re-evaluate the combined bill after each loss for both discounts.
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
					notices = append(notices, "Enchantments on "+upkeepUnit(p, u)+" expired.")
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
				if u.GetRawUnit().Race != data.RaceFantastic || u.GetUpkeepMana() <= 0 {
					continue
				}
				notices = append(notices, upkeepUnit(p, u)+" vanished for lack of mana.")
				p.RemoveUnit(u)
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
		for _, u := range g.Model.drown(p, s.X(), s.Y(), s.Plane()) {
			notices = append(notices, upkeepUnit(p, u)+" stranded at sea.")
		}
	}
	return notices
}
