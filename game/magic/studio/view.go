package studio

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

var (
	picture   = image.Rect(40, 110, 1880, 1260)
	rail      = image.Rect(1920, 0, 2560, 1440)
	trackbar  = image.Rect(40, 1268, 1880, 1332)
	closeList = image.Rect(2390, 24, 2524, 90)
	list      = image.Rect(1954, 208, 2494, 208+visible*rowHeight)
	scrollBar = image.Rect(2495, list.Min.Y, 2536, list.Max.Y)
	ink       = color.NRGBA{5, 16, 22, 255}
	sea       = color.NRGBA{11, 38, 43, 255}
	teal      = color.NRGBA{13, 55, 59, 255}
	rule      = color.NRGBA{57, 91, 89, 255}
	accent    = color.NRGBA{119, 220, 198, 255}
)

const rowHeight = 86

type action int

const (
	play action = iota
	restart
	step
	repeat
	speed
	mute
	focus
	swap
	jump
	scenario
	fullMusic
	skipBook
	mode
	findItem
	playTour
	closeUp
	selectItem
	seekSpeech
	voiceGain
	musicGain
	toggleDuck
	resetMix
	storeTake
	compareTake
	syncMusic
)

const (
	handView = iota
	defenderView
	feetView
)

type control struct {
	box          image.Rectangle
	action       action
	index, delta int
	title        string
}

func box(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (f field) controls(index, x, y, width int) []control {
	var out []control
	r := box(x, y+40, width, 82)
	if width > 400 && len(f.items) > 1 {
		out = append(out,
			control{box: box(x, r.Min.Y, 60, 82), action: selectItem, index: index, delta: -1},
			control{box: box(x+width-60, r.Min.Y, 60, 82), action: selectItem, index: index, delta: 1})
		r.Min.X += 60
		r.Max.X -= 60
	}
	return append(out, control{box: r, action: selectItem, index: index})
}

func (a *App) buildUI() {
	a.fields = a.stage.fields()
	a.ui = a.ui[:0]
	add := func(r image.Rectangle, act action, k int, title string) {
		a.ui = append(a.ui, control{box: r, action: act, index: k, title: title})
	}
	fieldAt := func(index, x, y, width int) {
		a.ui = append(a.ui, a.fields[index].controls(index, x, y, width)...)
	}
	if a.stage.take.Scene == Combat {
		t := a.stage.take
		add(box(480, 24, 133, 64), mode, unitsTab, "Units  1")
		add(box(623, 24, 143, 64), mode, spellsTab, "Spells  2")
		add(box(776, 24, 186, 64), mode, abilitiesTab, "Abilities  3")
		add(box(972, 24, 145, 64), mode, statusTab, "Status  4")
		add(box(1127, 24, 245, 64), findItem, 0, "Find "+strings.ToLower(a.fields[0].label)+"   /")
		add(box(1382, 24, 188, 64), playTour, 0, "Tour   T")
		// Six rows. Give portraits and effect names the full row width.
		wide := 12 - len(a.fields)
		for i := range a.fields {
			if i < wide {
				fieldAt(i, 1956, 113+138*i, 568)
			} else {
				fieldAt(i, 1956+((i-wide)%2)*294, 113+138*(wide+(i-wide)/2), 274)
			}
		}
		if t.canSwap() {
			add(box(2358, 25, 166, 64), swap, 0, "Swap   X")
		}
	} else {
		add(box(389, 24, 169, 64), scenario, int(Summoning), "Summoning")
		add(box(568, 24, 176, 64), scenario, int(Discovery), "Discovery")
		add(box(754, 24, 143, 64), scenario, int(TownMagic), "Town spells")
		add(box(907, 24, 117, 64), scenario, int(Outpost), "Outpost")
		add(box(1034, 24, 170, 64), scenario, int(Banishment), "Banishment")
		add(box(1214, 24, 132, 64), scenario, int(Mastery), "Mastery")
		add(box(1356, 24, 174, 64), fullMusic, 0, "Full music   C")
		if a.stage.take.Scene == Discovery {
			add(box(1540, 24, 340, 64), skipBook, 0, "Skip to book   Enter")
		}
		for i := range a.fields {
			fieldAt(i, 1956, 113+138*i, 568)
		}
	}
	x := 40
	for _, v := range []struct {
		act   action
		w, k  int
		title string
	}{
		{play, 172, 0, "Play"}, {step, 78, -1, ""}, {step, 78, 1, ""}, {restart, 158, 0, "Replay"},
		{repeat, 132, 0, "Loop"}, {speed, 116, 0, ""}, {mute, 185, 0, "Sound"}, {focus, 188, 0, "Focus   F"},
	} {
		add(box(x, 1340, v.w, 72), v.act, v.k, v.title)
		x += v.w + 12
	}
	start := a.chapterTop() + 66
	for i, m := range a.stage.marks {
		add(box(1956+294*(i%2), start+72*(i/2), 274, 62), jump, m.tick, m.name)
	}
	if a.stage.take.Scene == Banishment {
		if a.stage.take.Duel.Raiders {
			add(box(1956, 953, 274, 49), closeUp, defenderView, "Defender")
			add(box(2250, 953, 274, 49), closeUp, feetView, "Feet")
		} else {
			add(box(1956, 953, 181, 49), closeUp, handView, "Hand")
			add(box(2149, 953, 182, 49), closeUp, defenderView, "Defender")
			add(box(2343, 953, 181, 49), closeUp, feetView, "Feet")
		}
	}
}

func fill(dst *ebiten.Image, r image.Rectangle, c color.NRGBA) {
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}
func frame(dst *ebiten.Image, r image.Rectangle, c color.NRGBA) {
	vector.StrokeRect(dst, float32(r.Min.X+1), float32(r.Min.Y+1), float32(r.Dx()-2), float32(r.Dy()-2), 2, c, false)
}
func text(dst *ebiten.Image, r image.Rectangle, s string, size int, c color.NRGBA, center bool) {
	skin.PixelLabel(dst, s, r, float64(size)/scale.ScaleAmount, c, 1, center)
}
func paint(dst, src *ebiten.Image, r image.Rectangle) {
	if src == nil {
		return
	}
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawImage(src, &op)
}

func arrow(dst *ebiten.Image, r image.Rectangle, delta int, c color.NRGBA) {
	x, y := float32(r.Min.X+r.Dx()/2), float32(r.Min.Y+r.Dy()/2)
	d := float32(delta) * 5
	vector.StrokeLine(dst, x-d, y-10, x+d, y, 3, c, true)
	vector.StrokeLine(dst, x-d, y+10, x+d, y, 3, c, true)
}

func (a *App) Draw(dst *ebiten.Image) {
	// Painting the inspector should never require running the storm or
	// re-tessellating a page while paused. A changed take can have the
	// same frame number, especially when comparing wizards or rarities.
	if a.panel == nil || a.panelTick != a.tick || a.panelRevision != a.stage.revision {
		if a.panel == nil {
			a.panel = ebiten.NewImage(2240, 1400)
		}
		if err := a.stage.drawFrame(a.panel, a.tick, a.skip); err != nil {
			a.renderError = err
			return
		}
		a.panelTick, a.panelRevision = a.tick, a.stage.revision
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
	app, group := "Cutscene Studio", "Cast & spell"
	if a.stage.take.Scene == TownMagic {
		group = "Town magic"
	} else if a.stage.take.Scene == Outpost {
		group = "Founding party"
	} else if a.stage.take.Scene == Banishment {
		group = "Fortress siege"
	} else if a.stage.take.Scene == Mastery {
		group = "Spell of Mastery"
	} else if a.stage.take.Scene == Summoning {
		group = "Summoning"
	}
	if a.stage.take.Scene == Combat {
		app, group = "Combat Studio", "Combatants"
		if f := a.fields[0]; a.stage.take.tab() != unitsTab {
			group = fmt.Sprintf("%s  %d / %d", f.label, f.selected+1, len(f.items))
		}
	}
	header := box(40, 8, 339, 92)
	if a.stage.take.Scene == Combat {
		header = box(40, 8, 438, 92)
	}
	text(dst, header, app, 58, skin.Cream, false)
	if a.menu == nil {
		text(dst, box(1956, 8, 400, 90), group, 47, skin.Gold, false)
		fill(dst, box(1956, 100, 568, 2), rule)
		a.drawDetails(dst)
	}
	if !a.canSkip() {
		text(dst, box(1592, 20, 288, 72), a.stage.phase(a.tick), 37, accent, true)
	}
	for _, c := range a.ui {
		if c.action == skipBook && !a.canSkip() {
			continue
		}
		if a.menu == nil || c.box.Min.X < rail.Min.X {
			a.drawControl(dst, c)
		}
	}
	a.drawTimeline(dst)
	if a.menu != nil {
		a.menu.draw(dst, a.cursor, a.drawItem)
	}
}

func (a *App) chapterTop() int {
	if a.stage.take.Scene == TownMagic {
		return 810
	}
	if a.stage.take.Scene == Combat && len(a.fields) < 6 {
		return 956 - (6-len(a.fields))*138
	}
	if a.stage.take.Scene == Mastery || a.stage.take.Scene == Summoning {
		return 540
	}
	if a.stage.take.Scene == Outpost || a.stage.take.Scene == Banishment {
		return 672
	}
	return 956
}

func (a *App) chamberDetail() (int, image.Rectangle) {
	raiders := a.stage.take.Duel.Raiders
	switch {
	case a.chamberView == feetView:
		return feetView, image.Rect(78, 145, 144, 179)
	case a.chamberView == defenderView || raiders:
		return defenderView, banish.DefenderDetail(a.tick, raiders)
	default:
		return handView, image.Rect(175, 70, 260, 114)
	}
}

func (a *App) drawDetails(dst *ebiten.Image) {
	y := a.chapterTop()
	if a.stage.take.Scene == Mastery || a.stage.take.Scene == Summoning {
		area := box(1956, 857, 568, 450)
		inset := image.Rect(5, 63, 111, 147)
		if a.stage.take.Scene == Summoning {
			inset = image.Rect(43, 51, 134, 123)
		} else if a.stage.take.Sequence != Invocation {
			inset = image.Rect(97, 32, 223, 132)
		}
		text(dst, box(1956, 822, 568, 31), "Wizard detail", 29, skin.Gold, false)
		paint(dst, a.panel.SubImage(scale.ScaleRect(inset)).(*ebiten.Image), area)
		frame(dst, area.Inset(-2), skin.Brass)
	}
	if a.stage.take.Scene == Banishment {
		_, inset := a.chamberDetail()
		area := box(1956, 1012, 568, 294)
		paint(dst, a.panel.SubImage(scale.ScaleRect(inset)).(*ebiten.Image), area)
		frame(dst, area.Inset(-2), skin.Brass)
	}
	if a.stage.take.Scene == Outpost {
		text(dst, box(1956, 950, 568, 56), "Wagon detail", 36, skin.Gold, false)
		area := box(1956, 1012, 568, 294)
		inset := scale.ScaleRect(game.FoundingDetail(a.tick))
		paint(dst, a.panel.SubImage(inset).(*ebiten.Image), area)
		frame(dst, area.Inset(-2), skin.Brass)
	}
	fill(dst, box(1956, y-7, 568, 2), rule)
	text(dst, box(1956, y, 568, 57), "Jump to frame", 36, skin.Gold, false)
	fill(dst, box(1956, 1332, 568, 2), rule)
	keys := "Space   Play / pause      ·      Arrows   Step"
	if a.stage.take.Scene == Combat {
		keys = "Space   Play / pause    ·    Up / down   Browse"
		if hint := a.stage.take.hint(); hint != "" && len(a.stage.marks) <= 6 {
			text(dst, box(1956, y+66+72*((len(a.stage.marks)+1)/2)+14, 568, 44), hint, 27, accent, false)
		}
	}
	text(dst, box(1956, 1346, 568, 37), keys, 27, skin.Quiet, false)
	text(dst, box(1956, 1385, 568, 37), "R   Replay     L   Loop     S   Speed     M   Sound", 26, skin.Quiet, false)
}

func (a *App) drawTimeline(dst *ebiten.Image) {
	s := a.stage
	x := func(frame int) int {
		return trackbar.Min.X + int(math.Round(float64(frame)*float64(trackbar.Dx())/float64(s.length-1)))
	}
	head := x(a.tick)
	fill(dst, box(trackbar.Min.X, 1296, trackbar.Dx(), 8), rule)
	fill(dst, box(trackbar.Min.X, 1296, head-trackbar.Min.X, 8), accent)
	for _, m := range s.marks {
		fill(dst, box(x(m.tick)-1, 1288, 3, 24), skin.Brass)
	}
	vector.FillCircle(dst, float32(head), 1300, 13, skin.Gold, true)
	label := fmt.Sprintf("%.2f / %.2f s", float64(a.tick)/60, float64(s.length)/60)
	info := fmt.Sprintf("Frame %03d / %03d", a.tick, s.length-1)
	if s.take.Scene == Combat && s.take.tab() == unitsTab {
		pose, facing := s.battle.Pose(s.take.View, a.tick)
		label = fmt.Sprintf("Pose %02d   ·   %s", pose, directions[facing])
	}
	text(dst, box(1270, 1340, 298, 72), label, 32, skin.Quiet, true)
	text(dst, box(1580, 1340, 300, 72), info, 33, skin.Cream, true)
}

func (a *App) drawControl(dst *ebiten.Image, c control) {
	r := c.box
	active := false
	hover := a.menu == nil && a.cursor.In(r)
	s := a.stage
	label := c.title
	switch c.action {
	case scenario:
		active = Scene(c.index) == s.take.Scene
	case mode:
		active = c.index == s.take.tab()
	case playTour:
		active = a.tour
		if active {
			label = "Stop tour   T"
		}
	case selectItem:
		if len(a.fields[c.index].items) <= 1 {
			hover = false
		}
	case play:
		if a.playing {
			label = "Pause"
		}
		active = true
	case repeat:
		active = a.loop && !a.tour
	case fullMusic:
		active = s.take.FullMusic
	case speed:
		label = fmt.Sprintf("%g×", 1/float64(a.divisor))
		active = a.divisor != 1
	case mute:
		active = a.audible && a.divisor == 1
		if a.sound.err != nil {
			label = "No audio"
			active = false
		} else if !a.audible {
			label = "Muted"
		} else if a.divisor != 1 {
			label = "Audio at 1×"
		}
	case jump:
		active = c.title == s.phase(a.tick)
	case closeUp:
		view, _ := a.chamberDetail()
		active = c.index == view
	}
	fg := controlFace(dst, r, active, hover)
	switch c.action {
	case step:
		arrow(dst, r, c.index, fg)
	case selectItem:
		a.fields[c.index].draw(dst, c, a.drawItem)
	case jump:
		text(dst, box(r.Min.X+13, r.Min.Y, 177, r.Dy()), label, 29, fg, false)
		text(dst, box(r.Max.X-75, r.Min.Y, 66, r.Dy()), fmt.Sprintf("%03d", c.index), 24, skin.Quiet, true)
	default:
		text(dst, r.Inset(8), label, 34, fg, true)
	}
}

func controlFace(dst *ebiten.Image, r image.Rectangle, active, hover bool) color.NRGBA {
	bg, stroke, fg := sea, rule, skin.Cream
	if active {
		bg, stroke, fg = skin.Selected, skin.Brass, skin.Gold
	}
	if hover {
		bg, stroke = teal, skin.Gold
	}
	fill(dst, r, bg)
	frame(dst, r, stroke)
	return fg
}

type drawItemFunc func(*ebiten.Image, string, item, image.Rectangle, bool)

func (f field) draw(dst *ebiten.Image, c control, drawItem drawItemFunc) {
	r := c.box
	if c.delta != 0 {
		arrow(dst, r, c.delta, skin.Gold)
		return
	}
	offset := 0
	if r.Dx() > 300 && len(f.items) > 1 {
		offset = 60
	}
	text(dst, box(r.Min.X-offset, r.Min.Y-44, r.Dx(), 42), f.label, 29, skin.Quiet, false)
	drawItem(dst, f.label, f.items[f.selected], r, len(f.items) > 1)
}

func (a *App) drawItem(dst *ebiten.Image, label string, v item, r image.Rectangle, caret bool) {
	var pic *ebiten.Image
	switch label {
	case "Town spell":
		pic = skin.Symbol(v.title)
	case "Caster":
		if v.key >= 0 {
			pic = skin.Wizard(v.key)
		}
	case "Wizard", "Invader", "Defender", "Rival":
		if v.key < 0 {
			pic = skin.RaiderCaptain()
		} else {
			pic = skin.Wizard(v.key)
		}
	case "Familiar":
		realm := data.MagicType(v.key)
		if v.key == 0 {
			realm = a.stage.wizard.FamiliarRealm()
		}
		if realm == data.LifeMagic {
			pic = skin.Watcher()
		} else {
			pic = skin.Familiar(realm)
		}
	case "Guest":
		pic = skin.Arrival(v.key)
	case "Realm":
		pic = skin.School(data.MagicType(v.key))
	case "Status":
		pic = skin.UnitEffect(statusEffects[v.key].Status)
	case "Combine with":
		if v.key != 0 {
			pic = skin.UnitEffect(data.UnitEnchantment(v.key))
		}
	case "Unit", "Opponent", "Allies", "Enemies":
		u := units.AllUnits[v.key]
		pic = skin.RosterPortrait(u.LbxFile, u.Index)
	case "Spell":
		if a.stage.take.Scene == Combat {
			pic = skin.School(spellEffects[v.key].Realm)
		} else {
			pic = skin.School(a.stage.spells.Spells[v.key].Magic)
		}
	}
	drawChoiceItem(dst, v, r, pic, caret, strings.Contains(strings.ToLower(label), "banner"))
}

func drawChoiceItem(dst *ebiten.Image, v item, r image.Rectangle, pic *ebiten.Image, caret, banner bool) {
	area := r.Inset(12)
	if pic != nil {
		icon := box(r.Min.X+10, r.Min.Y+10, r.Dy()-20, r.Dy()-20)
		scale := math.Min(float64(icon.Dx())/float64(pic.Bounds().Dx()), float64(icon.Dy())/float64(pic.Bounds().Dy()))
		w, h := int(float64(pic.Bounds().Dx())*scale), int(float64(pic.Bounds().Dy())*scale)
		paint(dst, pic, box(icon.Min.X+(icon.Dx()-w)/2, icon.Min.Y+(icon.Dy()-h)/2, w, h))
		area.Min.X = icon.Max.X + 15
	}
	if banner {
		tint := data.BannerType(v.key).Color()
		fill(dst, box(area.Min.X+2, area.Min.Y+5, 17, area.Dy()-10), color.NRGBA{tint.R, tint.G, tint.B, 255})
		area.Min.X += 34
	}
	if caret {
		x, y := float32(r.Max.X-26), float32(r.Min.Y+r.Dy()/2)
		vector.StrokeLine(dst, x-9, y-5, x, y+5, 3, skin.Gold, true)
		vector.StrokeLine(dst, x+9, y-5, x, y+5, 3, skin.Gold, true)
		area.Max.X -= 36
	}
	if v.detail != "" {
		text(dst, box(area.Min.X, r.Min.Y+2, area.Dx(), 43), v.title, 34, skin.Cream, false)
		text(dst, box(area.Min.X, r.Min.Y+43, area.Dx(), 34), v.detail, 26, skin.Quiet, false)
	} else {
		text(dst, area, v.title, 35, skin.Cream, false)
	}
}

func (p *picker) draw(dst *ebiten.Image, cursor image.Point, drawItem drawItemFunc) {
	text(dst, box(1956, 12, 414, 85), p.field.label, 45, skin.Gold, false)
	frame(dst, closeList, rule)
	text(dst, closeList, "Back", 32, skin.Cream, true)
	search := box(1954, 104, 570, 80)
	fill(dst, search, ink)
	frame(dst, search, accent)
	q, c := p.query+"|", skin.Cream
	if p.query == "" {
		q, c = "Type to filter…", skin.Quiet
		if p.freeText {
			q = "Find or type a custom name…"
		} else if p.preview {
			q = "Search words or line number…"
		}
	}
	text(dst, search.Inset(14), q, 34, c, false)
	n := len(p.matches)
	if n == 0 {
		text(dst, box(1954, 265, 570, 80), "No matches", 38, skin.Quiet, true)
	}
	for i := p.first; i < min(n, p.first+visible); i++ {
		r := box(list.Min.X, list.Min.Y+(i-p.first)*rowHeight, list.Dx(), rowHeight-4)
		k := p.matches[i]
		shade := sea
		if k == p.field.selected {
			shade = skin.Selected
		}
		hover := cursor.In(r) && !p.preview
		if hover {
			shade = teal
		}
		fill(dst, r, shade)
		if i == p.cur || hover {
			frame(dst, r, skin.Gold)
		}
		drawItem(dst, p.field.label, p.field.items[k], r, false)
	}
	if n > visible {
		u := float64(scrollBar.Dy()) / float64(n)
		fill(dst, box(2509, scrollBar.Min.Y, 11, scrollBar.Dy()), rule)
		fill(dst, box(2507, scrollBar.Min.Y+int(u*float64(p.first)), 15, int(u*visible)), skin.Brass)
	}
	count := fmt.Sprintf("%d results", n)
	if n == 1 {
		count = "1 result"
	}
	text(dst, box(1954, 1348, 570, 70), count+"    ·    Enter to select    ·    Esc to close", 28, skin.Quiet, true)
}
