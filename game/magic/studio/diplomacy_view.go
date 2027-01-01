package studio

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

var (
	voiceSlider = box(1956, 902, 568, 54)
	musicSlider = box(1956, 1008, 568, 54)
)

func (a *DiplomacyStudio) lines(category int) field {
	f := field{label: "Line"}
	for i, p := range a.pages {
		if p.matches(category) {
			f.add(p.title, p.Text, i, i == a.take.line)
		}
	}
	return f
}

func (a *DiplomacyStudio) choices() []field {
	t := a.take
	wizard, player := field{label: "Speaker"}, field{label: "Player name"}
	situation, theme := field{label: "Situation"}, field{label: "Background music"}
	theme.add("Follow speaker", "Normal", int(followNormal), t.theme == followNormal)
	theme.add("Follow speaker", "Hostile", int(followHostile), t.theme == followHostile)
	for _, w := range a.cast {
		wizard.add(w.Name, "", int(w.Base), t.speaker == w.Base)
		player.add(w.Name, "", int(w.Base), t.player == int(w.Base))
		for _, hostile := range []bool{false, true} {
			song := diplomacy.Theme(w.Base, hostile)
			mode := "Normal"
			if hostile {
				mode = "Hostile"
			}
			theme.add(w.Name, mode+"   ·   Fixed", int(song), t.theme == song)
		}
	}
	player.add(t.custom, "Custom name", -1, t.player < 0)
	for k, label := range situations {
		n := 0
		for _, p := range a.pages {
			if p.matches(k) {
				n++
			}
		}
		if n > 0 {
			situation.add(label, fmt.Sprintf("%d lines", n), k, t.situation == k)
		}
	}
	return []field{wizard, player, situation, a.lines(t.situation), theme}
}

func (a *DiplomacyStudio) buildUI() {
	a.fields = a.choices()
	a.controls = a.controls[:0]
	for k, f := range a.fields {
		a.controls = append(a.controls, f.controls(k, 1956, 113+138*k, 568)...)
	}
	add := func(r image.Rectangle, act action, k int, label string) {
		a.controls = append(a.controls, control{box: r, action: act, index: k, title: label})
	}
	add(box(555, 24, 217, 64), findItem, 0, "Find line   /")
	add(box(784, 24, 292, 64), playTour, speakerField, "Tour wizards   T")
	add(box(1088, 24, 233, 64), playTour, lineField, "Tour lines")
	add(box(1333, 24, 246, 64), playTour, playerField, "Tour names")
	add(box(1591, 24, 289, 64), swap, 0, "Swap roles   X")
	add(trackbar, seekSpeech, 0, "")
	add(box(2124, 814, 400, 54), syncMusic, 0, "Sync music to replay   C")
	add(voiceSlider, voiceGain, 0, "")
	add(musicSlider, musicGain, 0, "")
	add(box(1956, 1085, 278, 65), toggleDuck, 0, "Duck music")
	add(box(2246, 1085, 278, 65), resetMix, 0, "Game mix")
	add(box(40, 1340, 224, 72), play, 0, "Play voice")
	add(box(276, 1340, 181, 72), restart, 0, "Replay   R")
	add(box(469, 1340, 150, 72), repeat, 0, "Loop   L")
	add(box(631, 1340, 226, 72), mute, 0, "Music on   M")
	add(box(869, 1340, 174, 72), focus, 0, "Focus   F")
	add(box(1055, 1340, 200, 72), storeTake, 0, "Save A")
	add(box(1267, 1340, 266, 72), compareTake, 0, "Compare   B")
}

func (a *DiplomacyStudio) item(dst *ebiten.Image, label string, v item, r image.Rectangle, caret bool) {
	var pic *ebiten.Image
	switch label {
	case "Speaker", "Player name":
		if v.key >= 0 {
			pic = skin.Wizard(v.key)
		} else if !caret && a.menu != nil {
			v.detail = "Custom   ·   Type any name"
			if name := strings.TrimSpace(a.menu.query); name != "" {
				v.title = "Use “" + name + "”"
			}
		}
	case "Line":
		// Filter the complete sentence. Keep the list legible and show
		// the full highlighted line in the chamber as the user browses.
		length := 32
		if !caret {
			length = 41
		}
		if s := []rune(v.detail); len(s) > length {
			v.detail = strings.TrimSpace(string(s[:length])) + "…"
		}
	}
	drawChoiceItem(dst, v, r, pic, caret, false)
}

func (a *DiplomacyStudio) caption() (speechPage, string) {
	if p := a.menu; p != nil && a.menuField == lineField && len(p.matches) > 0 {
		page := a.pages[p.field.items[p.matches[p.cur]].key]
		return page, "Preview   ·   Select to play"
	}
	page := a.page()
	switch {
	case a.track.duration == 0:
		return page, "Recording unavailable"
	case a.track.named:
		return page, "Addressed to " + a.listener()
	case page.AddressesPlayer:
		return page, "Neutral address   ·   " + a.listener()
	default:
		return page, "Same recording for every player"
	}
}

func (a *DiplomacyStudio) Draw(dst *ebiten.Image) {
	if a.panel == nil {
		a.panel = ebiten.NewImage(2240, 1400)
	}
	page, hint := a.caption()
	tick := uint64(a.track.position * 60 / time.Second)
	if !a.ready || a.panelTick != tick || a.panelPage != page || a.panelHint != hint {
		a.panel.Clear()
		a.preview.Draw(a.panel, tick, page.Text, page.title, hint)
		a.panelTick, a.panelPage, a.panelHint = tick, page, hint
		a.ready = true
	}
	if a.focus {
		game.FramePanel(dst, a.panel)
		return
	}
	dst.Fill(ink)
	paint(dst, a.panel, picture)
	frame(dst, picture.Inset(-2), skin.Brass)
	paint(dst, skin.Leather(), rail)
	fill(dst, rail, color.NRGBA{2, 21, 26, 192})
	fill(dst, box(1920, 0, 2, 1440), skin.Brass)
	text(dst, box(40, 8, 490, 92), "Diplomacy Studio", 58, skin.Cream, false)
	for _, c := range a.controls {
		if a.menu == nil || c.box.Min.X < rail.Min.X {
			a.drawControl(dst, c)
		}
	}
	a.timeline(dst)
	if a.menu != nil {
		a.menu.draw(dst, a.cursor, a.item)
		return
	}
	text(dst, box(1956, 8, 328, 90), "Audience", 47, skin.Gold, false)
	text(dst, box(2310, 21, 214, 66), fmt.Sprintf("Wizard  %d / %d", a.fields[speakerField].selected+1, len(a.cast)), 30, accent, true)
	fill(dst, box(1956, 100, 568, 2), rule)
	f := a.fields[lineField]
	text(dst, box(2326, 520, 198, 42), fmt.Sprintf("%d / %d", f.selected+1, len(f.items)), 28, accent, true)
	a.drawMix(dst)
}

func (a *DiplomacyStudio) drawControl(dst *ebiten.Image, c control) {
	label := c.title
	active, disabled := false, false
	switch c.action {
	case seekSpeech, voiceGain, musicGain:
		return
	case play:
		active = true
		if a.playing {
			label = "Pause voice"
		}
		disabled = a.track.duration == 0
	case restart, repeat:
		active = c.action == repeat && a.loop
		disabled = a.track.duration == 0
	case playTour:
		active = a.tour == c.index
		disabled = a.track.duration == 0 || len(a.fields[c.index].items) < 2 || c.index == playerField && !a.page().AddressesPlayer
		if active {
			total := len(a.fields[c.index].items)
			label = fmt.Sprintf("Stop   %d / %d", total-a.remaining+1, total)
		}
	case mute:
		active = !a.take.mix.muted && a.take.mix.music > 0
		if !active {
			label = "Music off   M"
		}
		if a.musicError {
			label = "No score"
		}
	case swap:
		disabled = a.take.player < 0
	case toggleDuck:
		active = a.take.mix.duck
	case syncMusic:
		active = a.take.mix.sync
	case compareTake:
		disabled = a.saved == nil
	case selectItem:
		disabled = len(a.fields[c.index].items) < 2
	}
	hover := !disabled && a.menu == nil && a.cursor.In(c.box)
	fg := controlFace(dst, c.box, active && !disabled, hover)
	if c.action == selectItem {
		a.fields[c.index].draw(dst, c, a.item)
		return
	}
	if disabled {
		fg = rule
	}
	text(dst, c.box.Inset(9), label, 34, fg, true)
}

func (a *DiplomacyStudio) drawMix(dst *ebiten.Image) {
	m := a.take.mix
	fill(dst, box(1956, 805, 568, 2), rule)
	text(dst, box(1956, 810, 300, 60), "Mix", 40, skin.Gold, false)
	slider := func(r image.Rectangle, label string, level int, muted bool) {
		shade := accent
		if muted {
			shade = rule
		}
		text(dst, box(r.Min.X, r.Min.Y-40, 390, 44), label, 32, skin.Cream, false)
		text(dst, box(r.Max.X-107, r.Min.Y-40, 107, 44), fmt.Sprintf("%d%%", level), 31, shade, true)
		x := r.Min.X + level*(r.Dx()-1)/100
		y := r.Min.Y + r.Dy()/2
		fill(dst, box(r.Min.X, y-4, r.Dx(), 8), rule)
		fill(dst, box(r.Min.X, y-4, x-r.Min.X, 8), shade)
		vector.FillCircle(dst, float32(x), float32(y), 12, skin.Gold, true)
	}
	slider(voiceSlider, "Voice", m.voice, false)
	label := "Music"
	if a.musicError {
		label = "Music unavailable"
	} else if m.muted {
		label = "Music   ·   Muted"
	} else if a.reduction > 0 {
		label = fmt.Sprintf("Music   ·   Playing at %.0f%%", float64(m.music)*(1-a.reduction))
	}
	slider(musicSlider, label, m.music, m.muted)
	fill(dst, box(1956, 1176, 568, 2), rule)
	if a.saved == nil {
		text(dst, box(1956, 1194, 568, 54), "A   Save this take to compare", 31, skin.Quiet, false)
	} else {
		t := a.saved
		page := a.pages[t.line]
		title := page.title
		if page.category != questions && page.category != bargaining {
			title, _, _ = strings.Cut(title, " ")
		}
		label := fmt.Sprintf("A    %s to %s    ·    %s", a.cast[t.speaker].Name, t.listener(a.cast), title)
		text(dst, box(1956, 1181, 568, 39), label, 30, accent, false)
		level := t.mix.music
		if t.mix.muted {
			level = 0
		}
		label = fmt.Sprintf("Voice %d%%    ·    Music %d%%", t.mix.voice, level)
		text(dst, box(1956, 1217, 568, 36), label, 26, skin.Quiet, false)
	}
	text(dst, box(1956, 1256, 568, 44), "Left / right   Wizard      Up / down   Line", 28, skin.Quiet, false)
	text(dst, box(1956, 1305, 568, 44), "N   Next name       Space   Play / pause", 28, skin.Quiet, false)
	text(dst, box(1956, 1354, 568, 44), "B   Compare takes       Esc   Back", 28, skin.Quiet, false)
}

func (a *DiplomacyStudio) timeline(dst *ebiten.Image) {
	t := &a.track
	x, y := trackbar.Min.X, trackbar.Min.Y+trackbar.Dy()/2
	if t.duration == 0 {
		fill(dst, box(x, y-2, trackbar.Dx(), 4), rule)
		text(dst, box(1545, 1340, 335, 72), "No recording", 32, skin.Quiet, true)
		return
	}
	head := x + int(math.Round(float64(t.position)*float64(trackbar.Dx())/float64(t.duration)))
	for i, h := range t.peaks {
		left := x + i*trackbar.Dx()/len(t.peaks)
		c := rule
		if left < head {
			c = accent
		}
		fill(dst, box(left, y-h, 5, h*2), c)
	}
	fill(dst, box(head-2, y-29, 4, 58), skin.Gold)
	vector.FillCircle(dst, float32(head), float32(y), 8, skin.Gold, true)
	text(dst, box(1545, 1340, 335, 72), fmt.Sprintf("%.2f / %.2f s", t.position.Seconds(), t.duration.Seconds()), 33, skin.Cream, true)
}
