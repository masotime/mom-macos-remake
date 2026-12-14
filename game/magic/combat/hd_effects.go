package combat

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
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

func (combat *CombatScreen) addHDEffects(group *uilib.UIElementGroup, effects []string, remove func()) {
	for _, army := range []*Army{combat.Model.AttackingArmy, combat.Model.DefendingArmy} {
		for _, e := range army.Enchantments {
			effects = append(effects, fmt.Sprintf("%s  ·  %s", army.Player.GetWizard().Name, e.Name()))
		}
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
	group.AddElement(&uilib.UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: dismiss, Escape: dismiss,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			alpha := a()
			height := max(69, min(156, 44+((len(effects)+1)/2)*15))
			y := 87 - height/2
			skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 6, 12, 94}, alpha)
			uilib.DrawHDPanel(dst, image.Rect(31, y, 289, y+height), alpha)
			skin.Center(dst, "Battlefield effects", image.Rect(40, y+4, 280, y+23), 10.8, skin.Gold, alpha)
			skin.Line(dst, 49, y+24, 222, alpha)
			if len(effects) == 0 {
				skin.Center(dst, "No active battlefield effects", image.Rect(44, y+28, 276, y+46), 8, skin.Cream, alpha)
			}
			rows := max(1, (len(effects)+1)/2)
			for i, effect := range effects {
				xx := 43 + i%2*119
				if len(effects) == 1 {
					xx = 103
				}
				dy := min(15, (height-44)/rows)
				yy := y + 27 + i/2*dy
				name := effect
				if _, enchantment, ok := strings.Cut(effect, "  ·  "); ok {
					name = enchantment
				}
				skin.Icon(dst, skin.Symbol(name), xx, yy, dy-1, alpha)
				skin.Text(dst, effect, image.Rect(xx+dy+2, yy, xx+116, yy+dy), min(8, float64(dy)), skin.Cream, alpha)
			}
			skin.Center(dst, "Click or Esc to return", image.Rect(45, y+height-16, 275, y+height-4), 6, skin.Quiet, alpha)
		},
	})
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
		label(dst, u.GetName(), name, 6.75, skin.Cream, a)
	}
}

// A single animation supplies the timing of several different spells.
// Store the name per projectile, since frame identity cannot distinguish
// two effects that happen to use the same SPEC-FX entry.
func (combat *CombatScreen) createAura(target *ArmyUnit, spell string, timing int, effect ProjectileEffect) *Projectile {
	frames, _ := combat.ImageCache.GetImages("specfx.lbx", timing)
	p := combat.createUnitProjectile(target, frames, UnitPositionMiddle, effect)
	p.aura = spell
	return p
}

func auraTint(spell string) color.NRGBA {
	switch spell {
	case "Elemental Armor", "Giant Strength", "Iron Skin", "Regeneration", "Resist Elements", "Stone Skin":
		return color.NRGBA{146, 243, 139, 255}
	case "Creature Binding", "Flight", "Guardian Wind", "Haste", "Invisibility", "Magic Immunity", "Resist Magic", "Spell Lock", "Word of Recall", "Recall Hero":
		return color.NRGBA{108, 214, 255, 255}
	case "Death Spell", "Word of Death", "Berserk", "Cloak of Fear", "Wraith Form", "Weakness", "Black Sleep":
		return color.NRGBA{196, 129, 255, 255}
	case "Chaos Channels", "Eldritch Weapon", "Flame Blade", "Immolation":
		return color.NRGBA{252, 107, 68, 255}
	}
	return color.NRGBA{255, 228, 154, 255}
}

func (combat *CombatScreen) drawSpellAura(dst *ebiten.Image, p *Projectile) {
	c := auraTint(p.aura)
	t := (float64(p.Explode.CurrentFrame) + .5) / float64(len(p.Explode.Frames))
	a := math.Sin(math.Pi * t)
	s := scale.ScaleAmount * combat.CameraScale
	center := combat.impactCenter(p, false)
	cx, cy := center.x, center.y
	for k := range 3 {
		var path vector.Path
		phase := math.Mod(t+float64(k)/3, 1)
		radius := (7 + phase*8) * s
		for j := 0; j <= 64; j++ {
			angle := float64(j) * math.Pi / 32
			px := float32(cx + math.Cos(angle)*radius)
			py := float32(cy + (6-11*phase)*s + math.Sin(angle)*radius*.397)
			if j == 0 {
				path.MoveTo(px, py)
			} else {
				path.LineTo(px, py)
			}
		}
		for i := range 2 {
			c.A = uint8([]float64{41, 231}[i] * a * math.Sin(phase*math.Pi))
			option := vector.DrawPathOptions{AntiAlias: true}
			option.ColorScale.ScaleWithColor(c)
			vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(s) * []float32{1.53, .4}[i]}, &option)
		}
	}
	c.A = 255
	skin.Motes(dst, image.Pt(int(cx), int(cy+5*s)), int(31*s), int(34*s), t*102, c, float32(a))
	center.dst = dst
	center.sigil(p.aura, c, t)
}
