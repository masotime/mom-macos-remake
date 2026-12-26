package game

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/font"
)

func targetButton(group *ui.UIElementGroup, layer ui.UILayer, box image.Rectangle, label string, fader *util.AlphaFadeFunc, enabled func() bool, act func()) *ui.UIElement {
	pressed := false
	button := &ui.UIElement{
		Layer: layer, Rect: box,
		LeftClick: func(*ui.UIElement) { pressed = enabled() },
		LeftClickRelease: func(*ui.UIElement) {
			pressed = false
			if enabled() {
				act()
			}
		},
		Draw: func(e *ui.UIElement, dst *ebiten.Image) {
			a := (*fader)()
			if !enabled() {
				a *= .42
			}
			ui.DrawHDButton(dst, e.Rect, label, pressed, a)
		},
	}
	group.AddElement(button)
	return button
}

func targetCancel(group *ui.UIElementGroup, layer ui.UILayer, box image.Rectangle, fader *util.AlphaFadeFunc, enabled func() bool, cancel func()) {
	button := targetButton(group, layer, box, "Cancel", fader, enabled, cancel)
	button.Escape = button.LeftClickRelease
}

// Use the selected portrait's actual bounds. Glowing arcs travel in opposite
// directions while individual embers rise past the edge of the medallion.
func hdTargetFlare(group *ui.UIElementGroup, layer ui.UILayer, face image.Rectangle, effect int, fader *util.AlphaFadeFunc) *ui.UIElement {
	start := group.Counter
	ink := map[int]color.NRGBA{
		40: {106, 217, 255, 255}, 41: {234, 155, 255, 255}, 42: {250, 112, 79, 255}, 43: {137, 245, 147, 255},
	}[effect]
	return &ui.UIElement{Layer: layer, Draw: func(e *ui.UIElement, dst *ebiten.Image) {
		a := (*fader)()
		if a <= 0 {
			return
		}
		t := float64(group.Counter - start)
		box := scale.ScaleRect(face)
		c := box.Min.Add(box.Max).Div(2)
		r := float64(box.Dx()) * .5
		skin.Motes(dst, c.Add(image.Pt(0, int(.9*r))), box.Dx()+16, box.Dy(), t, ink, a)
		for i := range 4 {
			dir := 1 - 2*float64(i%2)
			for j := range 30 {
				u := float64(j) / 29
				theta := dir*(.083*t+u*1.62) + float64(i)*math.Pi/2
				y, x := math.Sincos(theta)
				radius := r * (1.09 + .09*math.Sin(2*theta+.16*t))
				px, py := float32(c.X)+float32(x*radius), float32(c.Y)+float32(y*radius)
				glow := ink
				glow.A = uint8(42 * a * float32(u))
				size := float32(r * .046 * (u + .4))
				vector.FillCircle(dst, px, py, size*2.6, glow, true)
				glow.A = uint8(255 * a * float32(u))
				vector.FillCircle(dst, px, py, size, glow, true)
				if j == 29 {
					vector.FillCircle(dst, px, py, size*.68, color.NRGBA{255, 255, 237, glow.A}, true)
				}
			}
		}
	}}
}

var wizardTargetPanel = image.Rect(20, 9, 300, 191)

func (game *Game) hdWizardSelection(finish context.CancelFunc, header string, effect, sound int, caster *player.Player, playersInGame int, cast func(*player.Player) (bool, string)) *ui.UIElementGroup {
	group := ui.MakeGroup()
	fader := group.MakeFadeIn(7)
	ready := true
	const layer = 3
	if title, ok := map[int]string{40: "Spell Blast", 41: "Cruel Unminding", 42: "Drain Power", 43: "Subversion"}[effect]; ok {
		header = title
	}
	known := caster.GetKnownPlayers()
	selectable := func(p *player.Player) bool {
		return p != nil && !p.Defeated && !p.Banished && (effect != 40 || p.CastingSpell.Valid() && p.SpellBlastPrice(false) <= caster.Mana)
	}
	available := slices.ContainsFunc(known, selectable)
	group.AddElement(&ui.UIElement{Layer: layer - 1, Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
		a := fader()
		ui.DrawHDPanel(dst, wizardTargetPanel, a)
		skin.Center(dst, header, image.Rect(35, 13, 285, 32), 12, skin.Gold, a)
		skin.Line(dst, 32, 33, 256, a)
		if ready {
			msg := "Choose a wizard"
			if !available {
				msg = "No eligible wizards"
			}
			if effect == 40 {
				msg += fmt.Sprintf("   ·   %d MP available", caster.Mana)
			} else if available && effect == 43 {
				skin.Text(dst, "Lowers rivals’ opinions of the target", image.Rect(33, 163, 230, 174), 7.8, skin.Cream, a)
				skin.Text(dst, "by up to 25 and ends their truces.", image.Rect(33, 174, 230, 185), 7.8, skin.Cream, a)
				return
			}
			skin.Text(dst, msg, image.Rect(33, 164, 230, 184), 8, skin.Cream, a)
		}
	}})
	for i := range 4 {
		var p *player.Player
		if i < len(known) {
			p = known[i]
		}
		x, y := 32+(i%2)*130, 39+(i/2)*62
		r := image.Rect(x, y, x+126, y+58)
		face := image.Rect(x+7, y+9, x+47, y+49)
		hover, chosen := false, false
		group.AddElement(&ui.UIElement{
			Rect: r, Layer: layer,
			Inside:    func(*ui.UIElement, int, int) { hover = true },
			NotInside: func(*ui.UIElement) { hover = false },
			RightClick: func(e *ui.UIElement) {
				if ready {
					game.inspectWizardTarget(caster, p, e.Layer)
				}
			},
			Tooltip: func(*ui.UIElement) (string, *font.Font) {
				if ready && p != nil && !p.Defeated && !p.Banished {
					return "Right-click to view " + p.Wizard.Name + " in the Mirror.", nil
				}
				return "", nil
			},
			LeftClickRelease: func(*ui.UIElement) {
				if !ready || !selectable(p) {
					return
				}
				ready = false
				ok, title := cast(p)
				if !ok {
					ready = true
					return
				}
				chosen = true
				group.AddElement(hdTargetFlare(group, layer+1, face, effect, &fader))
				if s, err := audio.LoadSound(game.Cache, sound); err == nil {
					s.Play()
				}
				group.AddDelay(60, func() {
					header = title
					group.AddDelay(113, func() {
						fader = group.MakeFadeOut(7)
						group.AddDelay(7, finish)
					})
				})
			},
			Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
				a := fader()
				enabled := selectable(p)
				skin.Inset(dst, r, chosen || ready && hover && enabled, a)
				base, name, note, price := -1, "Unknown", "Unmet wizard", ""
				priceInk := skin.Positive
				if p != nil {
					base, name = int(p.Wizard.Base), p.Wizard.Name
					switch {
					case p.Defeated:
						note = "Defeated"
					case p.Banished:
						note = "Banished"
					case effect == 40:
						note = "No spell in progress"
						if p.CastingSpell.Valid() {
							note = p.CastingSpell.DisplayName()
							price = fmt.Sprintf("%d MP", p.SpellBlastPrice(false))
							if !enabled {
								priceInk = skin.Negative
								price += " needed"
							}
						}
					default:
						note = ""
						if rel, ok := p.GetDiplomaticRelation(caster); ok {
							note = rel.Description()
						}
					}
				} else if i >= playersInGame-2 {
					name, note = "Vacant", ""
				}
				opacity := a
				if !chosen && (!enabled || !ready) {
					opacity *= .44
				}
				skin.Orb(dst, skin.WizardMedallion(base), face.Min.Add(face.Max).Div(2), 20, group.Counter, opacity)
				skin.Text(dst, name, image.Rect(x+55, y+8, x+121, y+25), 10, skin.Gold, a)
				skin.Text(dst, note, image.Rect(x+55, y+25, x+121, y+38), 7.8, skin.Cream, a)
				skin.Text(dst, price, image.Rect(x+55, y+39, x+121, y+51), 7.5, priceInk, a)
			},
		})
	}
	targetCancel(group, layer, image.Rect(238, 166, 287, 182), &fader, func() bool { return ready }, func() { ready = false; finish() })
	return group
}

func hdResurrection(group *ui.UIElementGroup, heroes []*hero.Hero, choose func(*hero.Hero), cancel context.CancelFunc) {
	sorted := slices.SortedFunc(slices.Values(heroes), func(a, b *hero.Hero) int { return cmp.Compare(a.Name, b.Name) })
	selected := sorted[0]
	fade := group.MakeFadeIn(7)
	const layer = 1
	columns := min(6, len(sorted))
	rows := (len(sorted) + columns - 1) / columns
	step := min(50, 146/max(rows, columns))
	group.AddElement(&ui.UIElement{Layer: layer, Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
		a := fade()
		ui.DrawHDPanel(dst, image.Rect(24, 8, 296, 192), a)
		skin.Center(dst, "Select a hero to resurrect", image.Rect(35, 13, 285, 32), 11, skin.Gold, a)
		skin.Line(dst, 36, 32, 248, a)
		skin.Orb(dst, skin.UnitPortrait(selected), image.Pt(85, 88), 42, group.Counter, a)
		skin.Center(dst, selected.GetName(), image.Rect(36, 135, 134, 150), 10, skin.Gold, a)
		skin.Center(dst, "the "+selected.GetTitle(), image.Rect(36, 150, 134, 161), 8, skin.Cream, a)
	}})
	for i, h := range sorted {
		x, y := 212-columns*step/2+i%columns*step, 110-rows*step/2+i/columns*step
		r := image.Rect(x, y, x+step-2, y+step-2)
		group.AddElement(&ui.UIElement{
			Layer: layer, Order: 1, Rect: r,
			Inside:    func(*ui.UIElement, int, int) { selected = h },
			LeftClick: func(*ui.UIElement) { choose(h) },
			Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
				a := fade()
				skin.Cover(dst, skin.UnitPortrait(h), r, a)
				edge := skin.Brass
				if h == selected {
					edge = skin.Gold
					skin.Outline(dst, r.Inset(-1), edge, a)
				}
				skin.Outline(dst, r, edge, a)
			},
		})
	}
	targetCancel(group, layer, image.Rect(59, 166, 111, 182), &fade, func() bool { return true }, cancel)
}

type globalChoice struct {
	spell data.Enchantment
	owner *player.Player
}

func (game *Game) hdEnchantmentSelection(caster *player.Player, spell spellbook.Spell, selectSpell SelectedEnchantmentFunc) (*ui.UIElementGroup, context.Context, context.CancelFunc, error) {
	quit, cancel := context.WithCancel(context.Background())
	// Keep the list stable while a successful selection animates. Removing a
	// spell from its owner must not move the next target under the pointer.
	var list []globalChoice
	for _, other := range caster.EnchantmentRivals(game.Model.Players) {
		for _, e := range slices.SortedFunc(slices.Values(other.GlobalEnchantments.Values()), cmp.Compare) {
			list = append(list, globalChoice{e, other})
		}
	}
	if len(list) == 0 {
		cancel()
		return nil, quit, cancel, errors.New("There are no global spells to target")
	}
	group := ui.MakeGroup()
	fade := group.MakeFadeIn(7)
	ready := true
	header := spell.DisplayName()
	const layer = 1
	const perPage = 6
	page, last := 0, (len(list)-1)/perPage
	selected := -1
	move := func(dir int) {
		if ready {
			page = min(last, max(0, page+dir))
		}
	}
	group.AddElement(&ui.UIElement{
		Layer: layer, Rect: image.Rect(30, 32, 290, 164),
		Scroll: func(_ *ui.UIElement, _, dy float64) {
			if dy < 0 {
				move(1)
			} else if dy > 0 {
				move(-1)
			}
		},
		Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			a := fade()
			ui.DrawHDPanel(dst, image.Rect(20, 7, 300, 193), a)
			skin.Center(dst, header, image.Rect(34, 11, 286, 30), 11, skin.Gold, a)
			skin.Line(dst, 32, 31, 256, a)
			if last > 0 {
				skin.Center(dst, fmt.Sprintf("%d / %d", page+1, last+1), image.Rect(85, 165, 124, 185), 8, skin.Gold, a)
			} else if ready {
				skin.Text(dst, "Choose a global enchantment", image.Rect(33, 165, 218, 185), 8, skin.Cream, a)
			}
		},
	})
	for i := range min(perPage, len(list)) {
		x, y := 32+i%2*130, 36+i/2*43
		r := image.Rect(x, y, x+126, y+40)
		face := image.Rect(x+5, y+5, x+35, y+35)
		hover := false
		current := func() (globalChoice, bool) {
			k := page*perPage + i
			if k >= len(list) {
				return globalChoice{}, false
			}
			return list[k], true
		}
		group.AddElement(&ui.UIElement{
			Layer: layer, Order: 1, Rect: r,
			Inside:    func(*ui.UIElement, int, int) { hover = true },
			NotInside: func(*ui.UIElement) { hover = false },
			RightClick: func(*ui.UIElement) {
				if item, ok := current(); ok && ready {
					entries := game.Help.GetEntriesByName(item.spell.String())
					if len(entries) > 0 {
						group.AddElement(ui.MakeHelpWithArt(group, game.Cache, &game.ImageCache, layer+1, skin.Vision(item.spell), entries[0], entries[1:]...))
					}
				}
			},
			LeftClick: func(*ui.UIElement) {
				if item, ok := current(); ok && ready {
					ready = false
					selected = i
					selectSpell(item.spell, item.owner, &header, face, &fade)
				}
			},
			Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
				item, ok := current()
				if !ok {
					return
				}
				a := fade()
				skin.Inset(dst, r, ready && hover || i == selected, a)
				skin.Orb(dst, skin.Vision(item.spell), image.Pt(x+20, y+20), 15, group.Counter, a)
				skin.Text(dst, item.spell.String(), image.Rect(x+42, y+4, x+122, y+19), 8.2, skin.Gold, a)
				skin.Circle(dst, skin.WizardMedallion(int(item.owner.Wizard.Base)), image.Pt(x+49, y+28), 7, a)
				skin.Text(dst, item.owner.Wizard.Name, image.Rect(x+59, y+20, x+122, y+36), 7.4, skin.Cream, a)
			},
		})
	}
	if last > 0 {
		targetButton(group, layer, image.Rect(33, 167, 84, 183), "Previous", &fade, func() bool { return ready && page > 0 }, func() { move(-1) })
		targetButton(group, layer, image.Rect(125, 167, 176, 183), "Next", &fade, func() bool { return ready && page < last }, func() { move(1) })
	}
	targetCancel(group, layer, image.Rect(235, 167, 286, 183), &fade, func() bool { return ready }, func() { ready = false; cancel() })
	return group, quit, cancel, nil
}

// Layer zero belongs to the map HUD. An intercepted spell needs a visible
// modal even when the reason belongs to the human player's opponent.
func (game *Game) hdFizzle(reason FizzleReason, caster *player.Player, spell spellbook.Spell) (*ui.UIElementGroup, context.Context) {
	group := ui.MakeGroup()
	quit, cancel := context.WithCancel(context.Background())
	fade := group.MakeFadeIn(7)
	person := func(w *player.Player) string {
		if w == game.Model.GetHumanPlayer() {
			return "Your"
		}
		return w.Wizard.Name + "'s"
	}
	owner := person(reason.Owner)
	cause := reason.Enchantment.String()
	interrupted := person(caster) + " " + spell.DisplayName() + " fizzled."
	caption := owner + " " + cause + " blocked the spell."
	closing := false
	dismiss := func(*ui.UIElement) {
		if closing {
			return
		}
		closing = true
		fade = group.MakeFadeOut(7)
		group.AddDelay(7, cancel)
	}
	group.AddElement(&ui.UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: dismiss, Escape: dismiss,
		Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			a := fade()
			ui.DrawHDPanel(dst, image.Rect(22, 51, 298, 149), a)
			skin.Orb(dst, skin.Vision(reason.Enchantment), image.Pt(67, 98), 31, group.Counter, a)
			skin.Icon(dst, skin.Familiar(reason.Owner.Wizard.FamiliarRealm()), 78, 103, 33, a)
			skin.Text(dst, cause, image.Rect(117, 62, 238, 83), 12, skin.Gold, a)
			skin.Line(dst, 117, 85, 138, a)
			skin.Text(dst, interrupted, image.Rect(117, 89, 285, 106), 9, skin.Cream, a)
			skin.Text(dst, caption, image.Rect(117, 107, 285, 121), 8, skin.Cream, a)
			skin.Text(dst, "Click or Esc to continue", image.Rect(117, 125, 273, 139), 7.3, skin.Quiet, a)
			skin.Icon(dst, skin.BrokenWand(), 251, 57, 31, a)
			skin.Motes(dst, image.Pt(scale.Scale(266), scale.Scale(81)), scale.Scale(24), scale.Scale(20), float64(group.Counter), color.NRGBA{192, 126, 248, 255}, a)
		},
	})
	return group, quit
}
