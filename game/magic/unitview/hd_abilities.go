package unitview

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Keep presentation, help and removal attached to the same row. No lookup
// of a legacy sprite is required for an ability to exist on an HD page.
type cardEntry struct {
	name      string
	art       *ebiten.Image
	topics    []help.HelpEntry
	item      *artifact.Artifact
	effect    data.UnitEnchantment
	removable bool
	rank      int
}

// ShowEffectHelp opens the same topics as the paged ability rows. A compact
// combat summary can represent several curses, including ones behind "+N".
func ShowEffectHelp(group *ui.UIElementGroup, cache *lbx.LbxCache, images *util.ImageCache, layer ui.UILayer, effects []data.UnitEnchantment) {
	book, _ := help.ReadHelpFromCache(cache)
	var topics []help.HelpEntry
	var art *ebiten.Image
	for _, e := range effects {
		entries := effectHelp(&book, e)
		if len(entries) == 0 {
			continue
		}
		if len(topics) == 0 {
			art = skin.UnitEffect(e)
		}
		entries[0].Headline = skin.EffectLabel(e)
		topics = append(topics, entries...)
	}
	if len(topics) != 0 {
		group.AddElement(ui.MakeHelpWithArt(group, cache, images, layer+1, art, topics[0], topics[1:]...))
	}
}

func cardEntries(unit UnitAbilities, abilitiesOnly bool, book *help.Help) []cardEntry {
	var rows []cardEntry
	if !abilitiesOnly {
		if HasRank(unit) {
			level := unit.GetExperienceData()
			rows = append(rows, cardEntry{name: fmt.Sprintf("%s  ·  Rank %d  ·  %d XP", level.Name(), level.ToInt(), unit.GetExperience()), rank: level.ToInt(), art: rankArt(level), topics: rankHelp(book, level)})
		}
		gear := unit.GetArtifacts()
		for i, slot := range unit.GetArtifactSlots() {
			if i < len(gear) && gear[i] != nil {
				rows = append(rows, cardEntry{name: gear[i].Name, art: artifact.Artwork(*gear[i]), item: gear[i]})
			} else {
				name, icon := artifact.SlotArt(slot)
				row := cardEntry{name: "Empty · " + name, art: icon}
				for idx, topic := range book.Entries {
					if topic.LbxIndex == slot.ImageIndex() && strings.EqualFold(topic.Lbx, "itemisc.lbx") {
						row.topics = book.GetEntries(idx)
						break
					}
				}
				rows = append(rows, row)
			}
		}
	}
	if unit.IsUndead() {
		rows = append(rows, cardEntry{name: "Undead", art: skin.Symbol("Undead"), topics: book.GetEntriesByName("Undead")})
	}
	for _, ability := range unit.GetAbilities() {
		rows = append(rows, cardEntry{name: AbilityLabel(ability), art: skin.Symbol(ability.Name()), topics: AbilityHelp(book, ability)})
	}
	for _, e := range unit.GetEnchantments() {
		rows = append(rows, cardEntry{name: skin.EffectLabel(e), art: skin.UnitEffect(e), topics: effectHelp(book, e), effect: e, removable: removable(unit, e)})
	}
	return rows
}

func hdAbilities(group *ui.UIElementGroup, cache *lbx.LbxCache, images *util.ImageCache, unit UnitAbilities, x, y int, layer ui.UILayer, opacity *util.AlphaFadeFunc, abilitiesOnly bool, first int, allowDismiss bool) []*ui.UIElement {
	book, _ := help.ReadHelpFromCache(cache)
	rows := cardEntries(unit, abilitiesOnly, &book)
	const perPage = 4
	pageCount := func() int { return max(1, (len(rows)+perPage-1)/perPage) }
	page := first % pageCount()
	lookup := func(n int) *cardEntry {
		index := page*perPage + n
		if index >= len(rows) {
			return nil
		}
		return &rows[index]
	}
	var elements []*ui.UIElement
	for n := range min(perPage, len(rows)) {
		rect := image.Rect(x, y+17*n, x+189, y+17*n+16)
		remove := image.Rect(rect.Max.X-36, rect.Min.Y+1, rect.Max.X, rect.Max.Y-1)
		overRow, overRemove := false, false
		explain := func(*ui.UIElement) {
			row := lookup(n)
			if row == nil {
				return
			}
			if row.item != nil {
				group.AddElement(makeItemPopup(group, cache, images, layer, row.item))
				return
			}
			if len(row.topics) > 0 {
				topic := row.topics[0]
				topic.Headline = row.name
				group.AddElement(ui.MakeHelpWithArt(group, cache, images, layer+1, row.art, topic, row.topics[1:]...))
			}
		}
		elements = append(elements, &ui.UIElement{
			Layer: layer, Rect: rect,
			Inside: func(e *ui.UIElement, dx, dy int) {
				row := lookup(n)
				overRemove = row != nil && allowDismiss && row.removable && image.Pt(dx, dy).Add(e.Rect.Min).In(remove)
				overRow = row != nil && !overRemove
			},
			NotInside: func(*ui.UIElement) { overRow, overRemove = false, false },
			Draw: func(e *ui.UIElement, dst *ebiten.Image) {
				if row := lookup(n); row != nil {
					r, a := e.Rect, (*opacity)()
					if allowDismiss && row.removable {
						r.Max.X = remove.Min.X - 2
						ui.DrawHDButton(dst, remove, "Remove", overRemove, a)
					}
					if overRow {
						skin.Fill(dst, r, skin.Selected, .6*a)
					}
					if row.rank > 0 {
						box := scale.ScaleRect(image.Rect(r.Max.X-30, r.Min.Y+4, r.Max.X, r.Min.Y+12))
						skin.DrawRank(dst, box.Min.X, box.Min.Y, box.Dy(), row.rank, a)
						r.Max.X -= 32
					}
					drawHDAbility(dst, r, row.name, row.art, a)
				}
			},
			RightClick: explain,
			LeftClick: func(e *ui.UIElement) {
				row := lookup(n)
				if !overRemove || row == nil || !allowDismiss || !row.removable {
					explain(e)
					return
				}
				message := cancelPrompt(unit, row.effect, row.name)
				if message == "" {
					return
				}
				group.AddElements(ui.MakeConfirmDialogWithLayer(group, cache, images, layer+1, message, false, func() {
					unit.RemoveEnchantment(row.effect)
					rows = cardEntries(unit, abilitiesOnly, &book)
					page = min(page, pageCount()-1)
				}, func() {}))
			},
		})
	}
	if pageCount() > 1 {
		for i, dir := range []int{-1, 1} {
			y0 := y + 52*i
			pressed := false
			elements = append(elements, &ui.UIElement{
				Layer: layer, Rect: image.Rect(x+190, y0, x+205, y0+15),
				LeftClick: func(*ui.UIElement) { pressed = true },
				LeftClickRelease: func(*ui.UIElement) {
					pressed = false
					page = (page + dir + pageCount()) % pageCount()
				},
				Draw: func(e *ui.UIElement, dst *ebiten.Image) {
					if pageCount() <= 1 {
						return
					}
					a := (*opacity)()
					ui.DrawHDButton(dst, e.Rect, "", pressed, a)
					skin.Image(dst, skin.Symbol([2]string{"Page Back", "Page Forward"}[i]), e.Rect.Inset(2), a)
					if i == 0 {
						skin.Center(dst, fmt.Sprintf("%d/%d", page+1, pageCount()), image.Rect(x+190, y+25, x+205, y+42), 6.4, skin.Gold, a)
					}
				},
			})
		}
	}
	return elements
}
