package game

import (
	"fmt"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Area spells return all equipment from one affected square together.
// A rival must not take off a later defender's protective item mid-spell.
type spellRecovery struct {
	site  data.PlanePoint
	items []*artifact.Artifact
}

func (r *spellRecovery) collect(h *hero.Hero) {
	r.site = h.GetPlanePoint()
	for i, item := range h.Equipment {
		if item != nil {
			r.items = append(r.items, item)
			h.Equipment[i] = nil
		}
	}
}

// RemoveUnit alone releases a living hero for hire. Record the death first.
func (r *spellRecovery) kill(p *player.Player, u units.StackUnit) {
	u.AdjustHealth(-u.GetHealth())
	if h, ok := u.(*hero.Hero); ok {
		r.collect(h)
	}
	p.RemoveUnit(u)
}

func (r *spellRecovery) returnItems(m *GameModel, p *player.Player) {
	if len(r.items) == 0 {
		return
	}
	if p.IsHuman() {
		if m.Events != nil {
			site := r.site
			m.Events <- &GameEventVault{Player: p, Award: &site, CreatedArtifact: r.items[0], Additional: r.items[1:]}
		}
	} else {
		ai.DistributeItems(p, r.items...)
	}
	r.items = nil
}

func (m *GameModel) spellCasualty(p *player.Player, u units.StackUnit) {
	var recovery spellRecovery
	recovery.kill(p, u)
	recovery.returnItems(m, p)
}

// Separate orders on one ocean square share all surviving carriers. Keep
// the square, as the destroyed carrier may have been its group's last unit.
func (m *GameModel) drown(p *player.Player, x, y int, z data.Plane) []units.StackUnit {
	w := m.GetMap(z)
	if w == nil || w.Data == nil || !w.IsWater(x, y) {
		return nil
	}
	army := p.ArmyAt(x, y, z)
	if army == nil {
		return nil
	}
	lost := army.Stranded()
	var recovery spellRecovery
	for _, u := range lost {
		recovery.kill(p, u)
	}
	recovery.returnItems(m, p)
	return lost
}

func strikeUnit(u units.StackUnit, name string, roll func(int) int) {
	target := &UnitDamageWrapper{StackUnit: u}
	if name == "Black Wind" {
		// Like Death Wish, this calls the realm save directly. There is
		// no separate gate for Death Immunity on the overland square.
		damage := 0
		for range target.Figures() {
			if combat.FailsResistance(u, data.DeathMagic, -1, roll) {
				damage += u.GetMaxHealth() / u.GetCount()
			}
		}
		u.AdjustHealth(-damage)
		return
	}
	if u.HasAbility(data.AbilityMagicImmunity) || u.HasAbility(data.AbilityRegeneration) {
		return
	}
	switch name {
	case "Call the Void":
		if !u.HasEnchantment(data.UnitEnchantmentRighteousness) {
			u.AdjustHealth(-10)
		}
	case "Fire Storm", "Ice Storm", "Meteor Storm", "Chaos Rift":
		u.AdjustHealth(-combat.StormDamage(target, name, roll))
	}
}

func (m *GameModel) strikeArmy(p *player.Player, stack *player.UnitStack, name string, roll func(int) int) int {
	if stack == nil || stack.IsEmpty() {
		return 0
	}
	if name == "Nature's Cures" {
		stack.NaturalHeal(1)
		return 0
	}
	x, y, z := stack.X(), stack.Y(), stack.Plane()
	before := len(p.GetUnits(x, y, z))
	var recovery spellRecovery
	for _, u := range stack.Units() {
		strikeUnit(u, name, roll)
		if u.GetHealth() <= 0 {
			recovery.kill(p, u)
			// Meteor Storm handles each exposed unit separately.
			if name == "Meteor Storm" {
				recovery.returnItems(m, p)
			}
		}
	}
	recovery.returnItems(m, p)
	m.drown(p, x, y, z)
	return before - len(p.GetUnits(x, y, z))
}

// A square can have several formations with separate orders. The stack
// index used to draw a single icon can point at an invisible formation.
func (m *GameModel) visibleEnemyArmy(p *player.Player, x, y int, plane data.Plane) *player.UnitStack {
	_, owner := m.FindStack(x, y, plane)
	if owner == nil || owner == p || !p.IsVisible(x, y, plane) {
		return nil
	}
	return owner.ArmyAt(x, y, plane).EnemyView()
}

func (m *GameModel) canTargetEnemyArmy(p *player.Player, spell string, x, y int, z data.Plane) bool {
	army := m.visibleEnemyArmy(p, x, y, z)
	if army == nil || spell != "Stasis" {
		return army != nil
	}
	// Stasis has two phases. Neither can be refreshed by targeting
	// an already frozen army. Hidden units must not give away a target.
	for _, u := range army.Units() {
		if u.GetBusy() != units.BusyStatusStasis {
			return true
		}
	}
	return false
}

// Measure actual lost hits, including a wounded figure and passengers
// stranded by a sunken ship. Snapshot sight before removing any units.
type armyObservation struct {
	units []units.StackUnit
	hits  int
}

func observeArmy(s *player.UnitStack) armyObservation {
	var a armyObservation
	if s != nil {
		a.units = s.Units()
		for _, u := range a.units {
			a.hits += u.GetHealth()
		}
	}
	return a
}

func (a armyObservation) result(name string) string {
	hits := 0
	var fallen []string
	for _, u := range a.units {
		if u.GetHealth() <= 0 {
			fallen = append(fallen, units.DisplayName(u))
		} else {
			hits += u.GetHealth()
		}
	}
	switch name {
	case "Nature's Cures":
		return fmt.Sprintf("%d HP restored.", max(0, hits-a.hits))
	case "Stasis":
		if len(a.units) == 1 {
			return "1 unit immobilized."
		}
		return fmt.Sprintf("%d units immobilized.", len(a.units))
	}
	if hits >= a.hits && len(fallen) == 0 {
		return "No visible damage."
	}
	first := fmt.Sprintf("%d HP damage", max(0, a.hits-hits))
	if len(fallen) == 1 {
		return first + " · 1 unit lost\n" + fallen[0]
	}
	if len(fallen) > 1 {
		return fmt.Sprintf("%s · %d units lost\n%s", first, len(fallen), strings.Join(fallen, ", "))
	}
	return first + " · No units lost."
}

func (g *Game) castArmy(p *player.Player, s spellbook.Spell, blocked func(*city.City) bool) {
	friendly := s.Name == "Nature's Cures"
	strike := func(yield coroutine.YieldFunc, x, y int, plane data.Plane) {
		stack, owner := g.Model.FindStack(x, y, plane)
		if stack == nil || (owner == p) != friendly {
			return
		}
		if !friendly {
			town, _ := g.Model.FindCity(x, y, plane)
			if blocked(town) {
				return
			}
		}
		if p.IsHuman() {
			index := map[string]int{"Nature's Cures": 0, "Fire Storm": 6, "Ice Storm": 10, "Black Wind": 14, "Stasis": 53}[s.Name]
			g.doCastOnMap(yield, x, y, index, s.Sound, s.Name, func(int, int, int) {})
		}
		if p.IsAI() && !owner.IsHuman() {
			g.reportMapSpell(p, s, data.PlanePoint{X: x, Y: y, Plane: plane})
		}
		formations := owner.FindAllStacks(x, y, plane)
		army := player.CombinedArmy(formations)
		var observed armyObservation
		if !g.WatchMode {
			if owner.IsHuman() {
				observed = observeArmy(army)
			} else if p.IsHuman() {
				observed = observeArmy(g.Model.visibleEnemyArmy(p, x, y, plane))
			}
		}
		if s.Name == "Stasis" {
			// Clear the orders on the real groups, never a combined view.
			for _, group := range formations {
				applyStasis(group)
			}
		} else {
			// Resolve every strike before testing transport capacity.
			g.Model.strikeArmy(owner, army, s.Name, dice.IntN)
		}
		g.completedMagic(p, s)
		g.Model.armySpellReaction(p, owner, s.Name)
		if len(observed.units) > 0 {
			result := observed.result(s.Name)
			if p.IsHuman() {
				place := fmt.Sprintf("%s (%d, %d)", plane, x, y)
				if town, _ := g.Model.FindCity(x, y, plane); town != nil {
					place = town.Name
				}
				g.Events <- &GameEventScroll{Title: s.DisplayName() + " · " + place, Text: result}
			} else {
				msg := fmt.Sprintf("%s cast %s on your army at (%d, %d) on %s.\n%s", p.Wizard.Name, s.DisplayName(), x, y, plane, result)
				g.Events <- &GameEventNotice{Message: msg}
			}
		}
		g.RefreshUI()
	}
	if p.IsAI() {
		var target *player.UnitStack
		if friendly {
			target = ai.CureTarget(p)
		} else {
			target = ai.EnemyArmy(p, g.Model, s.Name == "Stasis")
		}
		if target != nil {
			strike(nil, target.X(), target.Y(), target.Plane())
		}
		return
	}
	location := LocationTypeEnemyUnit
	if friendly {
		location = LocationTypeFriendlyUnit
	}
	g.Events <- &GameEventSelectLocationForSpell{Spell: s, Player: p, LocationType: location, SelectedFunc: func(yield coroutine.YieldFunc, x, y int) { strike(yield, x, y, g.Model.Plane) }}
}

func (m *GameModel) attackedTroops(attacker, owner *player.Player, loss int) {
	owner.ReactToIncident(attacker, dialogue.Message{Group: dialogue.Attack}, -loss, m.TurnNumber, int(m.GetDifficulty()))
}

func (m *GameModel) armySpellReaction(caster, owner *player.Player, name string) {
	switch name {
	case "Fire Storm", "Ice Storm", "Black Wind":
		// Use the owner of the target for Black Wind as well. DOS confused
		// the map column with a unit index and could blame a bystander.
		m.attackedTroops(caster, owner, 3)
	}
}

// Diplomatic response to a successful attack, independent of casualties.
func (g *Game) townReaction(p *player.Player, c *city.City, s spellbook.Spell) {
	cost := map[string]int{"Earthquake": 9, "Corruption": 25, "Raise Volcano": 50, "Chaos Rift": 5, "Call the Void": 20, "Evil Presence": 5, "Famine": 5, "Cursed Lands": 5, "Pestilence": 8}[s.Name]
	if c != nil && cost > 0 {
		if owner := g.GetPlayerByBanner(c.GetBanner()); owner != nil {
			message := dialogue.Message{Group: dialogue.CitySpell, Subject: s.Name, City: c.Name}
			owner.ReactToIncident(p, message, -cost, g.Model.TurnNumber, int(g.Model.GetDifficulty()))
		}
	}
}

func (m *GameModel) afterTownAttack(p *player.Player, c *city.City) {
	if c.Outpost || c.Citizens() == 0 {
		p.RemoveCity(c)
		if world := m.GetMap(c.Plane); world != nil {
			world.RemoveRoad(c.X, c.Y)
		}
	} else {
		c.ResetCitizens()
	}
}
