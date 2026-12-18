package combat

import (
	"fmt"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func (combat *CombatScreen) drawHDLandmark(dst *ebiten.Image, x, y int, extra TileTop, position func(float64, float64) (float64, float64)) bool {
	if city := combat.Model.Zone.City; city != nil && extra.Lbx == "cmbtcity.lbx" {
		var art *ebiten.Image
		width := 17.
		switch {
		case extra.Index == 17:
			art, width = cityview.BattleFortress(), 24
		case extra.Index >= 2 && extra.Index <= 6:
			art = cityview.BattleDwelling(city.Race, extra.Index-2)
		}
		if art != nil {
			tx, ty := position(float64(x), float64(y))
			ratio := width * combat.CameraScale / float64(art.Bounds().Dx())
			op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(-float64(art.Bounds().Dx())/2, -float64(art.Bounds().Dy()))
			op.GeoM.Scale(ratio, ratio)
			op.GeoM.Translate(tx, ty+3*combat.CameraScale)
			scale.DrawScaled(dst, art, &op)
			return true
		}
	}
	if x != TownCenterX || (y != TownCenterY && y != TownCenterY-1) || (extra.Lbx != "cmbtcity.lbx" && extra.Drawer == nil) {
		return false
	}
	var site maplib.EncounterType
	switch combat.Model.Zone.Encounter {
	case ZoneFallenTemple:
		site = maplib.EncounterTypeFallenTemple
	case ZoneAncientTemple:
		site = maplib.EncounterTypeAncientTemple
	case ZoneTower:
		site = maplib.EncounterTypePlaneTower
	case ZoneAbandonedKeep:
		site = maplib.EncounterTypeAbandonedKeep
	case ZoneCave:
		site = maplib.EncounterTypeCave
	case ZoneDungeon:
		site = maplib.EncounterTypeDungeon
	case ZoneRuins:
		site = maplib.EncounterTypeRuins
	case ZoneLair:
		site = maplib.EncounterTypeLair
	case ZoneNatureNode:
		site = maplib.EncounterTypeNatureNode
	case ZoneChaosNode:
		site = maplib.EncounterTypeChaosNode
	case ZoneSorceryNode:
		site = maplib.EncounterTypeSorceryNode
	default:
		return false
	}
	art := maplib.EncounterArtOn(combat.Model.Plane, site)
	if art == nil {
		return false
	}
	tx, ty := position(float64(x), float64(y))
	ratio := 32 * combat.CameraScale / float64(max(art.Bounds().Dx(), art.Bounds().Dy()))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(art.Bounds().Dx())/2, -float64(art.Bounds().Dy()))
	op.GeoM.Scale(ratio, ratio)
	op.GeoM.Translate(tx, ty+4*combat.CameraScale)
	scale.DrawScaled(dst, art, &op)
	return true
}

// Keep the spell key separate from the label. Names can contain punctuation,
// and the two wizards can maintain independent copies of the same spell.
type battleEffect struct {
	name, source, detail string
}

func (m *CombatModel) battleEffects(effects []battleEffect) []battleEffect {
	if m.InsideMagicNode() {
		realm := m.Zone.GetMagic()
		effects = append(effects, battleEffect{
			name:   fmt.Sprintf("Dispels non-%v", realm),
			detail: fmt.Sprintf("This node tries to dispel spells from outside the %v realm at strength 50. Node Mastery protects the caster from the node.", realm),
		})
	}
	if m.Influence != data.MagicNone {
		effects = append(effects, battleEffect{
			name:   fmt.Sprintf("%v node aura", m.Influence),
			detail: fmt.Sprintf("%v creatures on either side gain 2 melee, defense and resistance, plus 2 ranged strength if they have a ranged attack.", m.Influence),
		})
	}
	for _, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		for _, e := range army.Enchantments {
			x := battleEffect{name: e.Name(), source: army.Player.GetWizard().Name}
			switch e {
			case data.CombatEnchantmentTrueLight:
				x.detail = "On both sides, Life creatures (including Torin) gain 1 melee, defense and resistance. Death creatures lose 1 of each. Existing ranged attacks also gain or lose 1 strength."
			case data.CombatEnchantmentDarkness:
				x.detail = "On both sides, Death creatures gain 1 melee, defense and resistance. Life creatures (including Torin) lose 1 of each. Existing ranged attacks also gain or lose 1 strength."
			case data.CombatEnchantmentCounterMagic:
				x.detail = fmt.Sprintf("%s can counter opposing spells at a current dispel strength of %d.", x.source, army.CounterMagic)
			}
			effects = append(effects, x)
		}
	}
	return effects
}

func (x battleEffect) entries(m *CombatModel, book *help.Help) []help.HelpEntry {
	sp := m.AllSpells.FindByName(x.name)
	var entries []help.HelpEntry
	if sp.Valid() {
		entries = sp.HelpEntries(book)
	} else {
		entries = book.GetEntriesByName(x.name)
	}
	if len(entries) == 0 {
		entries = []help.HelpEntry{{Headline: x.name, Text: "No description is available in this spellbook."}}
	}
	if x.detail != "" {
		entries[0].Text = x.detail
	}
	return entries
}

func (combat *CombatScreen) addHDEffects(group *uilib.UIElementGroup, effects []battleEffect, remove func()) {
	effects = combat.Model.battleEffects(effects)
	var book help.Help
	if combat.Cache != nil {
		book, _ = help.ReadHelpFromCache(combat.Cache)
	}
	a := group.MakeFadeIn(7)
	closing := false
	dismiss := func(*uilib.UIElement) {
		if closing {
			return
		}
		closing = true
		a = group.MakeFadeOut(7)
		group.AddDelay(7, remove)
	}
	const perPage = 12
	page, last := 0, max(0, len(effects)-1)/perPage
	count := min(perPage, len(effects))
	height := 52 + 20*max(1, (count+1)/2)
	y := (200 - height) / 2
	group.AddElement(&uilib.UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: dismiss, Escape: dismiss,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			alpha := a()
			skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 6, 12, 94}, alpha)
			uilib.DrawHDPanel(dst, image.Rect(27, y, 293, y+height), alpha)
			skin.Center(dst, "Battlefield effects", image.Rect(40, y+4, 280, y+22), 11, skin.Gold, alpha)
			skin.Line(dst, 43, y+23, 234, alpha)
			hint := "Select an effect for details  ·  Esc to return"
			if count == 0 {
				skin.Center(dst, "No active battlefield effects", image.Rect(40, y+27, 280, y+46), 8, skin.Cream, alpha)
				hint = "Click or Esc to return"
			} else if last > 0 {
				hint = fmt.Sprintf("Page %d of %d  ·  Esc to return", page+1, last+1)
			}
			skin.Center(dst, hint, image.Rect(47, y+height-21, 273, y+height-5), 6.5, skin.Quiet, alpha)
		},
	})
	for i := range count {
		left, top := 37+i%2*125, y+27+i/2*20
		if count == 1 {
			left = 100
		}
		box := image.Rect(left, top, left+121, top+17)
		hover := false
		show := func(*uilib.UIElement) {
			j := page*perPage + i
			if closing || j >= len(effects) {
				return
			}
			x := effects[j]
			entries := x.entries(combat.Model, &book)
			group.AddElement(uilib.MakeHelpWithArt(group, combat.Cache, &combat.ImageCache, 2, skin.Symbol(x.name), entries[0], entries[1:]...))
		}
		group.AddElement(&uilib.UIElement{
			Layer: 1, Rect: box, LeftClick: show, RightClick: show,
			Inside:    func(*uilib.UIElement, int, int) { hover = true },
			NotInside: func(*uilib.UIElement) { hover = false },
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				j := page*perPage + i
				if j >= len(effects) {
					return
				}
				x := effects[j]
				alpha := a()
				skin.Inset(dst, box, hover, alpha)
				skin.Icon(dst, skin.Symbol(x.name), left+2, top+1, 15, alpha)
				label := image.Rect(left+20, top+1, left+118, top+16)
				if x.source != "" {
					label.Max.Y = top + 10
					skin.Text(dst, x.source, image.Rect(left+20, top+10, left+118, top+16), 5.5, skin.Gold, alpha)
				}
				skin.Text(dst, x.name, label, 8, skin.Cream, alpha)
			},
		})
	}
	if last > 0 {
		for i, label := range []string{"Previous", "Next"} {
			step := []int{-1, 1}[i]
			pages := last + 1
			x, top := 38+194*i, y+height-20
			box := image.Rect(x, top, x+50, top+14)
			group.AddElement(&uilib.UIElement{Layer: 1, Rect: box,
				LeftClick: func(*uilib.UIElement) { page = (page + step + pages) % pages },
				Draw:      func(_ *uilib.UIElement, dst *ebiten.Image) { uilib.DrawHDButton(dst, box, label, false, a()) },
			})
		}
	}
}

type companyReport struct {
	ready  bool
	fame   int
	fallen []units.StackUnit
}

func (end *CombatEndScreen) ReportCompany(company []units.StackUnit, fame int, raised []*ArmyUnit) {
	end.report = companyReport{ready: true, fame: fame}
	for _, u := range company {
		// FinishCombat restores the health of troops raised by the enemy.
		// They leave their original company just as other casualties do.
		if u.GetHealth() <= 0 || slices.ContainsFunc(raised, func(r *ArmyUnit) bool { return r.Unit == u }) {
			end.report.fallen = append(end.report.fallen, u)
		}
	}
}

// Keep names together. Reserve up to three lines even if a whole company
// fell. Center fits any unusually long names to the available line width.
func destructionRows(names []string) []string {
	var rows []string
	for remaining := min(3, (len(names)+2)/3); remaining > 0; remaining-- {
		n := (len(names) + remaining - 1) / remaining
		rows = append(rows, strings.Join(names[:n], "  ·  "))
		names = names[n:]
	}
	return rows
}

func (end *CombatEndScreen) drawHDBattleEnd(dst *ebiten.Image, detail, lost string, a float32) {
	result := end.Result
	if end.report.ready {
		switch d := end.report.fame; {
		case d > 0:
			detail = fmt.Sprintf("You gained %d fame", d)
		case d < 0:
			detail = fmt.Sprintf("You lost %d fame", -d)
		default:
			detail = "Fame unchanged"
		}
		if result == CombatEndScreenResultRetreat && end.UnitsLost > 0 {
			clause := "unit"
			if end.UnitsLost != 1 {
				clause = "units"
			}
			detail += fmt.Sprintf("  ·  %d %s lost while fleeing", end.UnitsLost, clause)
		}
	}
	if end.Items != "" {
		if lost != "" {
			lost += " · "
		}
		lost += end.Items
	}
	title := "Your army was defeated"
	emblem := skin.Badge(skin.Armor)
	switch result {
	case CombatEndScreenResultStalemate:
		title = "Stalemate"
		explanation := fmt.Sprintf("Defenders hold after %d rounds", MAX_TURNS)
		if detail != "" {
			explanation += "  ·  " + detail
		}
		detail = explanation
	case CombatEndScreenResultMutualLoss:
		title = "Both armies were lost"
	case CombatEndScreenResultWin, CombatEndScreenResultEnemyRetreat:
		title = "Victory"
		if result == CombatEndScreenResultEnemyRetreat {
			detail = strings.TrimSuffix("Enemy retreated · "+detail, " · ")
		}
		emblem = skin.Emblem(0)
	case CombatEndScreenResultRetreat:
		title = "Your army retreated"
		emblem = skin.Emblem(10)
	}
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 7, 14, 105}, a)
	fallen := end.report.fallen
	top, bottom := 31, 158
	rows := destructionRows(end.Destroyed)
	if len(rows) > 0 {
		top = 42
		bottom = top + 92 + 11*len(rows)
	}
	if len(fallen) > 0 {
		top, bottom = 10, 190
	}
	uilib.DrawHDPanel(dst, image.Rect(44, top, 276, bottom), a)
	if len(end.Destroyed) > 0 {
		skin.Icon(dst, emblem, 52, top+7, 29, a)
		skin.Center(dst, end.Location, image.Rect(83, top+5, 237, top+18), 9, skin.Cream, a)
	} else if end.Location == "" {
		skin.Icon(dst, emblem, 138, top+6, 44, a)
	} else {
		skin.Icon(dst, emblem, 144, top+5, 32, a)
		skin.Center(dst, end.Location, image.Rect(52, top+37, 268, top+51), 9, skin.Cream, a)
	}
	headingTop, margin := top, 49
	if len(end.Destroyed) > 0 {
		headingTop, margin = top-33, 83
	}
	skin.Center(dst, title, image.Rect(margin, headingTop+51, 320-margin, headingTop+72), 13, skin.Gold, a)
	skin.Line(dst, 70, headingTop+74, 180, a)
	skin.Center(dst, detail, image.Rect(52, headingTop+77, 268, headingTop+90), 8, skin.Cream, a)
	skin.Center(dst, lost, image.Rect(52, headingTop+91, 268, headingTop+102), 7.2, skin.Cream, a)
	for i, row := range rows {
		y := top + 70 + i*11
		skin.Center(dst, row, image.Rect(52, y, 268, y+11), 7, skin.Quiet, a)
	}
	if len(fallen) > 0 {
		heading := "Fallen in battle"
		if result == CombatEndScreenResultRetreat {
			heading = "Your losses"
		}
		skin.Center(dst, heading, image.Rect(52, top+104, 268, top+117), 8.7, skin.Gold, a)
		drawCasualties(dst, fallen, top+119, a)
	}
	skin.Center(dst, "Click or Esc to continue", image.Rect(50, bottom-18, 270, bottom-6), 6.7, skin.Quiet, a)
}

// Place names beside their portraits when the full company is lost.
// A nine-wide row forced the longest names below half the normal type size.
func drawCasualties(dst *ebiten.Image, fallen []units.StackUnit, top int, a float32) {
	step := min(44, 210/len(fallen))
	size := min(29, step-3)
	for i, u := range fallen {
		x := 160 - step*len(fallen)/2 + i*step
		box := image.Rect(x+(step-size)/2, top+2, x+(step-size)/2+size, top+2+size)
		name := image.Rect(x+1, box.Max.Y+2, x+step-1, box.Max.Y+11)
		label := skin.Center
		if len(fallen) > 5 {
			rows := (len(fallen) + 2) / 3
			h := 43 / rows
			x = 54 + i%3*71
			y := top + i/3*h
			box = image.Rect(x, y, x+h-2, y+h-2)
			name = image.Rect(x+h+1, y, x+68, y+h-2)
			label = skin.Text
		}
		skin.Image(dst, skin.UnitPortrait(u), box, a)
		skin.Outline(dst, box, skin.Brass, a)
		label(dst, units.DisplayName(u), name, 6.75, skin.Cream, a)
	}
}

// Several classic casts share a SPEC-FX entry. HD uses the spell itself.
func (combat *CombatScreen) createAura(target *ArmyUnit, spell string, timing int, effect ProjectileEffect) *Projectile {
	if scale.HD {
		return hdCast(spell, target, effect)
	}
	frames, _ := combat.ImageCache.GetImages("specfx.lbx", timing)
	return combat.createUnitProjectile(target, frames, UnitPositionMiddle, effect)
}
