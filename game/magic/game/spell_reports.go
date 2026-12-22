package game

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func (g *Game) reportSpellEvents(title string, lines []string) {
	if len(lines) == 0 {
		return
	}
	// Keep each scroll readable even when several cities or stacks suffer.
	for group := range slices.Chunk(lines, 5) {
		select {
		case g.Events <- &GameEventScroll{Title: title, Text: strings.Join(group, "\n")}:
		default:
		}
	}
}

// "Enemy Spells" applies to selected reports. It never dispels Detect Magic,
// hides an attack on our town or changes the effects of a completed spell.
func (g *Game) enemySpells() bool {
	return g.Settings == nil || g.Settings.EnemySpells
}

func (g *Game) spellObserver() *player.Player {
	if g.WatchMode || len(g.Model.Players) == 0 {
		return nil
	}
	h := g.Model.GetHumanPlayer()
	if !h.IsHuman() {
		return nil
	}
	return h
}

// Summoning is observed through contact with a wizard. Never expose the
// summoning circle's coordinates. Town magic uses exploration instead.
func (g *Game) CastingDetectableByHuman(caster *player.Player) bool {
	h := g.spellObserver()
	return h != nil && g.enemySpells() && h.IsAwareOf(caster) && h.GlobalEnchantments.Contains(data.EnchantmentDetectMagic)
}

func observedCaster(h, caster *player.Player) string {
	if (h == caster || h.IsAwareOf(caster)) && caster.Wizard.Name != "" {
		return caster.Wizard.Name
	}
	return "An unknown wizard"
}

func (g *Game) reportForeignSpell(h, caster *player.Player, spell spellbook.Spell, where string) {
	g.reportSpellEvents(spell.DisplayName(), []string{fmt.Sprintf("%s cast %s %s.", observedCaster(h, caster), spell.DisplayName(), where)})
}

// Copy only what the observer can see at cast time. A successful spell
// can relocate, transform or hide the unit before the event plays.
type GameEventUnitSpell struct {
	Pos            data.PlanePoint
	Spell          spellbook.Spell
	Animation      int
	Caster, Target string
	Portrait       units.UnitId
}

func (g *Game) observeUnitSpell(caster *player.Player, target units.StackUnit, spell spellbook.Spell, animation int) *GameEventUnitSpell {
	h := g.spellObserver()
	if h == nil || h == caster || !g.enemySpells() || !h.HasEnchantment(data.EnchantmentDetectMagic) {
		return nil
	}
	seen := h.ObserveEnemyOn(caster.FindStackByUnit(target), target.GetPlane())
	if seen == nil || !seen.ContainsUnit(target) {
		return nil
	}
	return &GameEventUnitSpell{
		Pos:   data.PlanePoint{X: target.GetX(), Y: target.GetY(), Plane: target.GetPlane()},
		Spell: spell, Animation: animation, Caster: observedCaster(h, caster), Target: units.DisplayName(target),
		Portrait: target.GetRawUnit().GetId(),
	}
}

func (g *Game) canDetectTown(h *player.Player, spell spellbook.Spell, town *city.City) bool {
	return h.IsTileExplored(town.X, town.Y, town.Plane) &&
		(spell.Name == "Call the Void" || (g.enemySpells() && h.HasEnchantment(data.EnchantmentDetectMagic)))
}

func (g *Game) reportTownSpell(caster *player.Player, spell spellbook.Spell, town *city.City) {
	h := g.spellObserver()
	if h == nil || caster == h || town.GetBanner() == h.GetBanner() || !g.canDetectTown(h, spell, town) {
		return
	}
	g.reportForeignSpell(h, caster, spell, fmt.Sprintf("on %s in %s", town.Name, town.Plane))
}

// Map spells have different sight checks in 1.31. Check at cast time,
// Use the origin of a recall or plane shift, never its hidden destination.
func (g *Game) reportMapSpell(caster *player.Player, spell spellbook.Spell, pos data.PlanePoint) {
	h := g.spellObserver()
	if h == nil || h == caster {
		return
	}
	x, y, z := pos.X, pos.Y, pos.Plane
	explored := h.IsTileExplored(x, y, z)
	scouted := h.IsVisible(x, y, z)
	detect := g.enemySpells() && h.GlobalEnchantments.Contains(data.EnchantmentDetectMagic)
	var show bool
	switch spell.Name {
	case "Fire Storm", "Ice Storm":
		show = scouted && g.enemySpells()
	case "Nature's Cures", "Black Wind", "Stasis", "Floating Island", "Lycanthropy", "Word of Recall", "Plane Shift":
		show = scouted
	case "Enchant Road":
		show = explored && g.enemySpells()
	case "Change Terrain":
		show = explored
	case "Raise Volcano", "Corruption":
		for _, c := range h.GetCities() {
			if c.Plane != z || g.Model.GetMap(z).WrapDistance(image.Pt(c.X, c.Y), image.Pt(x, y)) > 2 {
				continue
			}
			where := fmt.Sprintf("near %s at (%d, %d) on %s", c.Name, x, y, z)
			if c.X == x && c.Y == y {
				where = "on " + c.Name
			}
			g.reportForeignSpell(h, caster, spell, where)
			return
		}
		show = explored && (spell.Name == "Raise Volcano" || detect)
	case "Transmute":
		show = explored && detect
	case "Warp Node":
		node := g.Model.GetMap(z).GetMagicNode(x, y)
		show = (explored && detect) || (node != nil && node.MeldingWizard == h)
	case "Disenchant Area", "Disenchant True":
		town, owner := g.Model.FindCity(x, y, z)
		show = (town != nil && (owner == h || (explored && detect))) || h.FindStack(x, y, z) != nil || (scouted && detect && g.Model.visibleEnemyArmy(h, x, y, z) != nil)
	}
	if show {
		g.reportForeignSpell(h, caster, spell, fmt.Sprintf("at (%d, %d) on %s", x, y, z))
	}
}

// Town counters resolve after committing a targeted spell. World-wide
// effects use the same rolls silently, once per town, in globalAttack.
func (g *Game) townBlocksSpell(caster *player.Player, c *city.City, s spellbook.Spell, power int) bool {
	if c == nil {
		return false
	}
	counters := c.CheckSpellCounters(s, power, &caster.Wizard)
	if !counters.Blocked() {
		return false
	}
	h := g.spellObserver()
	if h == nil {
		return true
	}
	ownTown := c.GetBanner() == h.GetBanner()
	if h != caster {
		if !ownTown {
			return true
		}
		// Only some spells request fizzle feedback for the defender.
		switch s.Name {
		case "Stasis", "Black Wind", "Corruption", "Raise Volcano", "Call the Void":
		default:
			return true
		}
	}
	if !ownTown && !h.IsVisible(c.X, c.Y, c.Plane) {
		g.ShowFizzleSpell(s, caster)
		return true
	}
	var causes []string
	if counters.Consecration {
		causes = append(causes, "Consecration")
	}
	if counters.Ward {
		causes = append(causes, s.Magic.String()+" Ward")
	}
	if counters.Nightshade {
		known := ownTown
		if !known {
			for _, tile := range c.GetCatchmentArea() {
				if tile.GetBonus() == data.BonusNightshade && h.IsVisible(tile.X, tile.Y, c.Plane) {
					known = true
					break
				}
			}
		}
		if known {
			causes = append(causes, "Nightshade")
		}
	}
	if len(causes) == 0 {
		causes = append(causes, "Local defenses")
	}
	cause := causes[0]
	if last := len(causes) - 1; last > 0 {
		cause = strings.Join(causes[:last], ", ") + " and " + causes[last]
	}
	g.Events <- &GameEventNotice{Message: fmt.Sprintf("%s stopped %s at %s.", cause, s.DisplayName(), c.Name)}
	return true
}
