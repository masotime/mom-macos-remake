package ui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

var helpRed = color.NRGBA{101, 29, 15, 255}

// HelpPicture uses a topic's native identifier where the same name covers
// several races or buildings. Many spells carry no illustration reference.
// In particular, figure11. is a truncated archive name in one edition.
func HelpPicture(entry help.HelpEntry) *ebiten.Image {
	// An article about casting can refer to an icon for just one result
	// (Warp Creature) or the building created (Summoning Circle).
	if strings.HasPrefix(entry.Text, "Effects:") {
		if pic := skin.Charm(entry.Headline, nil); pic != nil {
			return pic
		}
	}
	file := strings.ToLower(strings.TrimSpace(entry.Lbx))
	if pic := hdart.Picture(file, entry.LbxIndex); pic != nil {
		return pic
	}
	if pic := skin.PortraitFor(file, entry.LbxIndex); pic != nil {
		return pic
	}
	if file == "special.lbx" && entry.LbxIndex == 106 && strings.EqualFold(entry.Headline, "Champion") {
		return skin.Symbol("Hero Champion")
	}
	if file == "special2.lbx" && strings.EqualFold(entry.Headline, "Warp Creature") && entry.LbxIndex >= 11 && entry.LbxIndex <= 13 {
		return skin.Symbol([3]string{"Warp Attack", "Warp Defense", "Warp Resistance"}[entry.LbxIndex-11])
	}
	if file == "special.lbx" && strings.EqualFold(entry.Headline, "Chaos channel") {
		switch entry.LbxIndex {
		case 62:
			return skin.Symbol("Demon Skin")
		case 63:
			return skin.Symbol("Demon Wings")
		case 64:
			return skin.Symbol("Fire Breath")
		}
	}
	if file != "" {
		return skin.Symbol(entry.Headline)
	}
	return topicPicture(entry.Headline)
}

type helpLine struct {
	label string
	gems  int
	art   *ebiten.Image
	box   image.Rectangle
	size  float64
	ink   color.NRGBA
}
type helpLayout struct {
	box      image.Rectangle
	lines    []helpLine
	overflow int
	footer   int
}

// Values are logical pixels. Wrap and draw with the same font metrics. The
// opaque page begins ten units inside the edge of the painted binding.
func layoutHelp(entries []help.HelpEntry, art *ebiten.Image) helpLayout {
	return layoutHelpPage(entries, art, 0)
}

func layoutHelpPage(entries []help.HelpEntry, art *ebiten.Image, footer int) helpLayout {
	const height = 190
	var page helpLayout
	for _, config := range []struct {
		width, step int
		size        float64
	}{{239, 10, 8.15}, {268, 10, 8.15}, {268, 9, 7.55}, {276, 8, 6.95}} {
		step, size := config.step, config.size
		w := config.width - 32
		top := 0
		lines := []helpLine{}
		add := func(str string, x, y, width, h int, sz float64, ink color.NRGBA) {
			lines = append(lines, helpLine{label: str, box: image.Rect(x, y, x+width, y+h), size: sz, ink: ink})
		}
		for n := 0; n < len(entries); n++ {
			entry := entries[n]
			if n > 0 {
				top += 5
			}
			// Movement, melee and range link to a legend of pictures with no
			// body text. Keep them together in two columns instead of treating
			// each entry as another article.
			if entry.Text == "" && len(entries)-n > 1 && (n > 0 || art == nil) {
				end := n
				for end < len(entries) && entries[end].Text == "" {
					end++
				}
				if end-n > 1 {
					column := (w - 6) / 2
					for i, row := range entries[n:end] {
						x, y := (i%2)*(column+6), top+(i/2)*22
						lines = append(lines, helpLine{art: HelpPicture(row), box: image.Rect(x, y, x+19, y+19)})
						add(strings.TrimSuffix(row.Headline, " delete"), x+21, y, column-21, 19, 8.5, helpRed)
					}
					top += ((end - n + 1) / 2) * 22
					n = end - 1
					continue
				}
			}
			pic := art
			if n != 0 || pic == nil {
				pic = HelpPicture(entry)
			}
			entry = hdInstructions(entry)
			// Short descriptions such as the difficulty levels form a list.
			if n > 0 && len(entries) >= 4 && entry.Text != "" {
				wrap := skin.Lines(strings.ReplaceAll(entry.Text, "\x14", "\n"), w-62, size)
				x := 0
				h := max(step, step*len(wrap))
				if pic != nil {
					edge := min(h, 13)
					lines = append(lines, helpLine{art: pic, box: image.Rect(0, top, edge, top+edge)})
					x = 15
				}
				add(entry.Headline, x, top, 59-x, min(h, 13), 8.7, helpRed)
				for _, line := range wrap {
					add(line, 62, top, w-62, step, size, skin.Ink)
					top += step
				}
				continue
			}
			x, head := 0, 15
			if pic != nil {
				head = 23
				if step == 8 {
					head = 17
				}
				x = head + 4
				lines = append(lines, helpLine{art: pic, box: image.Rect(0, top, head, top+head)})
			}
			title := strings.TrimSpace(strings.TrimSuffix(entry.Headline, " delete"))
			titleWidth := w - x
			if entry.RarityGems > 0 {
				titleWidth -= 73
				mid := top + head/2
				lines = append(lines, helpLine{gems: entry.RarityGems, box: image.Rect(w-71, mid-4, w-45, mid+4)})
				add(entry.Rarity, w-43, top, 43, head, 8.6, helpRed)
			}
			add(title, x, top, titleWidth, head, 11.65, helpRed)
			top += head + 2
			// HELP uses 0x14 for a paragraph boundary. The first four records
			// of a spell are short facts. A few spells omit upkeep entirely.
			body := strings.ReplaceAll(entry.Text, "\x14", "\n")
			parts := strings.Split(strings.TrimSpace(body), "\n")
			if len(parts) > 1 && (strings.HasPrefix(parts[0], "Effects:") || strings.HasPrefix(parts[0], "Maintenance:")) {
				facts := 1
				if strings.HasPrefix(parts[0], "Effects:") {
					facts = min(len(parts)-1, 3)
					if len(parts) > facts+1 && strings.HasPrefix(parts[facts], "Upkeep") {
						facts++
					}
				}
				gap := 8
				column := (w - gap) / 2
				for i := 0; i < facts; i += 2 {
					length := 0
					for j := 0; j < min(2, facts-i); j++ {
						width := column
						if i+1 == facts {
							width = w
						}
						wrap := skin.Lines(strings.TrimSpace(parts[i+j]), width, size-.5)
						for k, line := range wrap {
							add(line, j*(column+gap), top+k*step, width, step, size-.5, helpRed)
						}
						length = max(length, len(wrap))
					}
					top += step * length
				}
				top += 3
				parts = parts[facts:]
			}
			for i, part := range parts {
				if i > 0 {
					top += 2
				}
				for _, line := range skin.Lines(strings.TrimSpace(part), w, size) {
					add(line, 0, top, w, step, size, skin.Ink)
					top += step
				}
			}
		}
		total := top + 32 + footer
		h := min(height, total)
		left, y := (320-config.width)/2, (200-h)/2
		page = helpLayout{box: image.Rect(left, y, left+config.width, y+h), lines: lines, overflow: total - h, footer: footer}
		if page.overflow == 0 {
			break
		}
	}
	return page
}

func (page helpLayout) draw(dst *ebiten.Image, alpha float32, offset int) {
	DrawHDHelpPanel(dst, page.box, alpha)
	inner := page.box.Inset(16)
	inner.Max.Y -= page.footer
	visible := dst.SubImage(scale.ScaleRect(inner.Inset(-2))).(*ebiten.Image)
	for _, line := range page.lines {
		r := line.box.Add(inner.Min).Sub(image.Pt(0, offset))
		if !r.Overlaps(inner) {
			continue
		}
		if line.gems > 0 {
			skin.SpellGems(visible, r, line.gems, alpha)
		} else if line.art != nil {
			skin.Image(visible, line.art, r, alpha)
		} else {
			skin.Text(visible, line.label, r, line.size, line.ink, alpha)
		}
	}
	if page.overflow > 0 {
		// Custom / extended topic chains can outgrow even the wide page.
		y := inner.Min.Y + (inner.Dy()-12)*offset/page.overflow
		skin.Fill(dst, image.Rect(inner.Max.X+3, y, inner.Max.X+4, y+12), helpRed, alpha)
	}
}

// MakeHDHelpWithActions keeps the action buttons on the parchment even if
// the article needs to scroll. It uses the normal decision release guards.
func MakeHDHelpWithActions(c UIContainer, layer UILayer, art *ebiten.Image, entries []help.HelpEntry, choices ...Selection) []*UIElement {
	page := layoutHelpPage(entries, art, 22)
	var offset float64
	elements := decisionControls(c, layer, page.box.Max.Y-32, func(dst *ebiten.Image, alpha float32) {
		page.draw(dst, alpha, int(math.Round(offset)))
	}, choices)
	elements[0].Scroll = func(_ *UIElement, _, dy float64) {
		offset = min(float64(page.overflow), max(0, offset-9*dy))
	}
	elements[0].RightClick = elements[0].Escape
	return elements
}

func makeHDHelp(container UIContainer, layer UILayer, art *ebiten.Image, first help.HelpEntry, rest ...help.HelpEntry) *UIElement {
	const fade = 7
	page := layoutHelp(append([]help.HelpEntry{first}, rest...), art)
	opacity := container.MakeFadeIn(fade)
	closing := false
	var offset float64
	closePage := func(element *UIElement) {
		if closing {
			return
		}
		closing = true
		opacity = container.MakeFadeOut(fade)
		container.AddDelay(fade, func() { container.RemoveElement(element) })
	}
	return &UIElement{
		Layer: layer, Rect: image.Rect(0, 0, 320, 200),
		Draw:       func(_ *UIElement, dst *ebiten.Image) { page.draw(dst, opacity(), int(math.Round(offset))) },
		LeftClick:  closePage,
		RightClick: closePage,
		Escape:     closePage,
		Scroll:     func(_ *UIElement, _, dy float64) { offset = min(float64(page.overflow), max(0, offset-9*dy)) },
	}
}
