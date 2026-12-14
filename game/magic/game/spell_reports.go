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

// Report foreign casts without panning to another plane, opening the town
// or giving the observer contact, sight or any information about losses.
func (g *Game) reportForeignSpell(h, caster *player.Player, spell spellbook.Spell, where string) {
	who := "An unknown wizard"
	if h.IsAwareOf(caster) {
		who = caster.Wizard.Name
	}
	g.reportSpellEvents(spell.DisplayName(), []string{fmt.Sprintf("%s cast %s %s.", who, spell.DisplayName(), where)})
}

func (g *Game) reportTownSpell(caster *player.Player, spell spellbook.Spell, town *city.City) {
	h := g.spellObserver()
	if h == nil || caster == h || town.GetBanner() == h.GetBanner() || !h.IsTileExplored(town.X, town.Y, town.Plane) {
		return
	}
	if spell.Name != "Call the Void" && (!g.enemySpells() || !h.GlobalEnchantments.Contains(data.EnchantmentDetectMagic)) {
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
