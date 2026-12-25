package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func (g *Game) worldEnchantments() {
	for _, p := range g.Model.Players {
		if p.Defeated {
			continue
		}
		if p.HasEnchantment(data.EnchantmentGreatWasting) {
			g.Model.spoilLand(p, false, dice.IntN)
		}
		if p.HasEnchantment(data.EnchantmentMeteorStorm) {
			g.meteorStorm(p, dice.IntN)
		}
		if p.HasEnchantment(data.EnchantmentArmageddon) {
			g.Model.spoilLand(p, true, dice.IntN)
		}
	}
}

// A 5x5 exclusion square (including its four corners) protects only the
// caster's towns. Wards on other cities do not affect these terrain rolls.
func vulnerableLand(w *maplib.Map, x, y int, p *player.Player, volcano bool) bool {
	t := terrain.GetTile(w.Map.Terrain[x][y])
	if t.IsWater() {
		return false
	}
	if volcano {
		if t.IsRiver() || t.IsMagic() || t.TerrainType() == terrain.Volcano || w.HasMagicNode(x, y) || w.HasVolcano(x, y) {
			return false
		}
	} else if w.HasCorruption(x, y) {
		return false
	}
	for _, c := range p.Cities {
		if c.Plane != w.Plane || y < c.Y-2 || y > c.Y+2 {
			continue
		}
		if dx := w.XDistance(x, c.X); dx >= -2 && dx <= 2 {
			return false
		}
	}
	return true
}

// Every attempt expires after 50 misses. Near saturation the effect may
// produce fewer than four changes or none at all.
func (m *GameModel) spoilLand(p *player.Player, volcano bool, roll func(int) int) {
	for range 4 + roll(3) {
		for range 50 {
			x, y := roll(m.ArcanusMap.Width()), roll(m.ArcanusMap.Height())
			w := m.GetMap(data.Plane(roll(2)))
			if w == nil || x >= w.Width() || y >= w.Height() || !vulnerableLand(w, x, y, p, volcano) {
				continue
			}
			if volcano {
				w.SetVolcano(x, y, p)
			} else {
				w.SetCorruption(x, y)
			}
			break
		}
	}
}

func (m *GameModel) coolVolcanoes(roll func(int) int) {
	for _, w := range []*maplib.Map{m.ArcanusMap, m.MyrrorMap} {
		if w == nil {
			continue
		}
		for x, col := range w.Map.Terrain {
			for y, index := range col {
				if terrain.GetTile(index).TerrainType() == terrain.Volcano && roll(100) < 2 {
					w.RemoveVolcano(x, y)
				}
			}
		}
	}
}

// The old project is still available when the town sends the notice.
func (m *GameModel) ReportLostProduction(c *city.City) {
	if m.Events == nil || len(m.Players) == 0 || m.GetHumanPlayer().FindCity(c.X, c.Y, c.Plane) != c {
		return
	}
	product := c.ProducingString()
	if product == "" {
		product = "the current project"
	}
	message := fmt.Sprintf("%s lost a required building and can no longer produce %s. Production has switched to Housing.", c.Name, product)
	select {
	case m.Events <- &GameEventNotice{Message: message}:
	default:
	}
}

func (g *Game) stormBuildings(c *city.City, percent int, roll func(int) int, human bool, lost *[]string) {
	for _, b := range c.DamageBuildings(percent, roll) {
		if human {
			*lost = append(*lost, fmt.Sprintf("%s lost its %s.", c.Name, g.Model.BuildingInfo.Name(b)))
		}
	}
}

// Resolve each town in order. Nightshade gets its chance after the
// current month's lightning. It cannot prevent a bolt retroactively.
func (g *Game) citySpellTurn(p *player.Player, c *city.City, roll func(int) int, lost *[]string) {
	world := g.GetMap(c.Plane)
	if c.HasEnchantment(data.CityEnchantmentConsecration) {
		c.Consecrate(world)
	}
	if c.HasEnchantment(data.CityEnchantmentStreamOfLife) {
		for _, u := range c.GetGarrison() {
			recoverHits(u, 1, false, roll)
		}
	}
	if c.HasEnchantment(data.CityEnchantmentChaosRift) {
		var recovery spellRecovery
		for range 5 {
			// A dead target is removed before the next lightning bolt.
			defenders := c.GetGarrison()
			if len(defenders) == 0 {
				break
			}
			u := defenders[roll(len(defenders))]
			strikeUnit(u, "Chaos Rift", roll)
			if u.GetHealth() <= 0 {
				if p.IsHuman() {
					*lost = append(*lost, fmt.Sprintf("%s fell at %s.", units.DisplayName(u), c.Name))
				}
				recovery.kill(p, u)
			}
		}
		recovery.returnItems(g.Model, p)
		g.stormBuildings(c, 5, roll, p.IsHuman(), lost)
	}
	if c.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
		c.RestoreLand(world, roll)
	}
	c.MaybeDispelNightshade()
}

func (g *Game) meteorStorm(caster *player.Player, roll func(int) int) {
	m := g.Model
	human := m.GetHumanPlayer()
	cost := 0
	if human.CastingSpell.Valid() {
		cost = human.CastingSpell.CounterCost(human.CastingCost)
	}
	spell := spellbook.Spell{Name: "Meteor Storm", Magic: data.ChaosMagic}
	// Mark garrisons before destroying any outposts. A town's defenders
	// remain sheltered on the turn it is destroyed.
	info := m.ComputeCityStackInfo()
	var lost []string
	for _, p := range m.Players {
		if p.Defeated || p == caster {
			continue
		}
		for _, c := range p.GetCities() {
			if c.Counters(spell, cost, &human.Wizard) {
				continue
			}
			if c.Outpost {
				if p.IsHuman() {
					lost = append(lost, "The outpost of "+c.Name+" was destroyed.")
				}
				m.afterTownAttack(p, c)
				continue
			}
			g.stormBuildings(c, 1, roll, p.IsHuman(), &lost)
		}
	}
	for _, p := range m.Players {
		if p.Defeated {
			continue
		}
		// Resolve each square once, even when a group has separate
		// orders or a tower is occupied from both planes.
		done := make(map[*player.UnitStack]bool)
		for _, stack := range slices.Clone(p.Stacks) {
			if done[stack] || stack.IsEmpty() || info.FindCity(stack.X(), stack.Y(), stack.Plane()) != nil {
				continue
			}
			groups := p.FindAllStacks(stack.X(), stack.Y(), stack.Plane())
			for _, group := range groups {
				done[group] = true
			}
			army := player.CombinedArmy(groups)
			before := army.Units()
			m.strikeArmy(p, army, "Meteor Storm", roll)
			if p.IsHuman() {
				for _, u := range before {
					if u.GetHealth() <= 0 {
						lost = append(lost, units.DisplayName(u)+" perished in the storm.")
					}
				}
			}
		}
	}
	g.reportSpellEvents(spell.Name, lost)
}

// Both casters use the same resolution. Natural disasters have their own
// announcements and call the model directly.
func (g *Game) strikeTown(caster, owner *player.Player, town *city.City, spell spellbook.Spell) []building.Building {
	scouting := caster.IsHuman() && caster.IsVisible(town.X, town.Y, town.Plane)
	visible := func() int {
		n := 0
		for _, s := range owner.FindAllStacks(town.X, town.Y, town.Plane) {
			if view := s.EnemyView(); view != nil {
				n += len(view.Units())
			}
		}
		return n
	}
	before := 0
	if scouting {
		before = visible()
	}
	var citizens, troops int
	var lost []building.Building
	switch spell.Name {
	case "Earthquake":
		var scene *GameEventTownSpell
		if scale.HD {
			scene = g.observeTownSpell(caster, town, spell)
		}
		citizens, troops, lost = g.Model.DoEarthquake(town, owner)
		g.queueTownSpell(scene, town)
	case "Call the Void":
		citizens, troops, lost = g.Model.doCallTheVoid(town, owner)
	default:
		return nil
	}
	if (!scale.HD || spell.Name == "Call the Void") && !owner.IsHuman() && !caster.IsHuman() {
		g.reportTownSpell(caster, spell, town)
	}
	if !g.WatchMode && (owner.IsHuman() || caster.IsHuman()) {
		title := spell.DisplayName() + " · " + town.Name
		var lines []string
		if owner.IsHuman() {
			lines = append(lines, fmt.Sprintf("%s cast %s on %s.", caster.Wizard.Name, spell.DisplayName(), town.Name))
		} else if !scouting {
			troops = 0
		} else {
			troops = max(0, before-visible())
		}
		if town.Outpost {
			lines = append(lines, "The outpost was destroyed.")
		}
		if citizens+troops+len(lost) > 0 {
			lines = append(lines, townLosses(citizens*1000, troops, len(lost)))
		} else if !town.Outpost {
			if owner.IsHuman() {
				lines = append(lines, townLosses(0, 0, 0))
			} else {
				lines = append(lines, "No losses were observed.")
			}
		}
		if len(lost) > 0 {
			var names []string
			for _, b := range lost {
				names = append(names, g.Model.BuildingInfo.Name(b))
			}
			lines = append(lines, "Destroyed · "+strings.Join(names, ", "))
		}
		if !owner.IsHuman() && !scouting {
			lines = append(lines, "Garrison outside scouting range.")
		}
		g.Events <- &GameEventScroll{Title: title, Text: strings.Join(lines, "\n")}
	}
	g.completedMagic(caster, spell)
	return lost
}
