package studio

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
	"github.com/kazzmir/master-of-magic/lib/font"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Run starts before the campaign configures its application support folder.
// Launching, changing scenarios and closing these apps never touch saves.
func Run(mode, path string, sound bool, profile string) error {
	var scene Scene
	title := "Cutscene Studio"
	switch mode {
	case "cutscenes":
		scene = Discovery
	case "combat":
		scene = Combat
		title = "Combat Studio"
	case "map":
		title = "Map Studio"
	case "diplomacy":
		title = "Diplomacy Studio"
	default:
		return fmt.Errorf("unknown sandbox %q, choose cutscenes, combat, diplomacy or map", mode)
	}
	var cache *lbx.LbxCache
	if path == "" {
		// A studio bundle carries only the local files its scene needs.
		// The general data search requires a complete game installation.
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		folder := filepath.Join(filepath.Dir(exe), "..", "Resources", "GameData")
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			cache = lbx.MakeLbxCache(os.DirFS(folder))
		} else {
			path = os.Getenv("MOM_DATA")
		}
	}
	if path != "" {
		cache = lbx.CacheFromPath(path)
	}
	scale.HD = true
	scale.UpdateScale(7)
	font.EnableHD()
	if mode == "map" {
		app, err := NewMapStudio(cache, maplib.MapLibrary(filepath.Join(profile, "Maps")))
		if err != nil {
			return err
		}
		ebiten.SetWindowClosingHandled(true)
		return runWindow(title, app)
	}
	audio.Initialize()
	if mode == "diplomacy" {
		app, err := NewDiplomacyStudio(cache, sound)
		if err != nil {
			return err
		}
		defer app.Close()
		return runWindow(title, app)
	}
	app, err := New(cache, scene)
	if err != nil {
		return err
	}
	defer app.Close()
	app.audible = sound
	if scene == Combat {
		if err := app.switchTab(spellsTab); err != nil {
			return err
		}
	}
	return runWindow(title, app)
}

func runWindow(title string, app ebiten.Game) error {
	width, height := ebiten.Monitor().Size()
	size := max(1, min(120, (width-48)/16, (height-96)/9))
	ebiten.SetWindowSize(size*16, size*9)
	ebiten.SetWindowTitle(title)
	// Multiple tools can stay open. Suspend playback and the audio device
	// for the inactive studio so its loop cannot play over the other one.
	ebiten.SetRunnableOnUnfocused(false)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	options := &ebiten.RunGameOptions{}
	if runtime.GOOS == "darwin" {
		options.GraphicsLibrary = ebiten.GraphicsLibraryMetal
	}
	return ebiten.RunGameWithOptions(app, options)
}

type App struct {
	stage         *Stage
	panel         *ebiten.Image
	panelTick     int
	panelRevision uint64
	chamberView   int
	fields        []field
	ui            []control
	menu          *picker
	sound         monitor
	skip          game.DiscoverySkip
	tabs          [combatTabs]Take
	tour          bool

	tick, sub, divisor            int
	playing, loop, focus, audible bool
	cursor                        image.Point
	scrubbing, resume, started    bool
	awaitingShot                  bool
	renderError                   error
}

func New(cache *lbx.LbxCache, scene Scene) (*App, error) {
	stage, err := newStage(cache, scene)
	if err != nil {
		return nil, err
	}
	a := &App{stage: stage, playing: true, loop: true, audible: true, divisor: 1}
	a.buildUI()
	return a, nil
}

func (a *App) Stage() *Stage      { return a.stage }
func (a *App) RenderError() error { return a.renderError }

// Inspect positions the viewer at an exact, paused frame. It also lets
// local contact sheets use exactly the same controls as the native apps.
func (a *App) Inspect(t Take, tick int) error {
	a.playing = false
	a.scrubbing = false
	a.menu = nil
	a.sound.close()
	if err := a.stage.SetTake(t); err != nil {
		return err
	}
	a.buildUI()
	a.seek(tick)
	return nil
}

func (a *App) Close() {
	a.sound.close()
	if a.stage.sound.music != nil {
		a.stage.sound.music.Stop()
	}
	a.stage.closeScene()
	if a.panel != nil {
		a.panel.Deallocate()
		a.panel = nil
	}
}

func (a *App) Layout(int, int) (int, int) { return scale.HDWidth, scale.HDHeight }

func (a *App) syncAudio() {
	active := a.playing && a.audible && a.divisor == 1 && a.menu == nil && !a.scrubbing
	// Wait for the first frame on a cold city or battlefield load.
	waitForFrame := a.stage.take.rangedAttack() || a.stage.take.Scene == TownMagic
	a.awaitingShot = active && audio.Context != nil && waitForFrame && a.panelRevision != a.stage.revision
	a.sound.sync(a.stage, a.tick, active && !a.awaitingShot)
}

func (a *App) canSkip() bool {
	return a.stage.take.Scene == Discovery && a.tick < game.DiscoveryTicks
}

func (a *App) seek(frame int) {
	if a.skip != (game.DiscoverySkip{}) {
		a.skip = game.DiscoverySkip{}
		a.panelTick = -1
	}
	a.tick = max(0, min(a.stage.length-1, frame))
	a.sub = 0
	a.syncAudio()
}

func (a *App) change(t Take) error {
	play, tick := a.playing, a.tick
	switch {
	case play:
		tick = 0
	case t.Preview.Name != "" && a.stage.take.Preview.Effect != t.Preview.Effect:
		tick = t.Preview.Moments()[1].Frame
	case a.stage.take.Scene != t.Scene:
		tick = 69
		switch t.Scene {
		case Outpost:
			tick = 182
		case Banishment:
			tick = 221
		case Mastery:
			tick = 263
		case Summoning:
			tick = 145
			if t.Short {
				tick = 0
			}
		}
	case t.Scene == Summoning && t.Short != a.stage.take.Short:
		if t.Short {
			tick = max(0, tick-summon.ShortStart)
		} else {
			tick += summon.ShortStart
		}
	case t.Scene == Mastery && t.Sequence != a.stage.take.Sequence:
		tick = 144
		if t.Sequence == Invocation {
			tick = 263
		}
	case t.Scene == Discovery && t.Treasure && !a.stage.take.Treasure && tick > game.DiscoveryTicks+110:
		tick = game.DiscoveryTicks + 82
	}
	if err := a.Inspect(t, tick); err != nil {
		return err
	}
	a.playing = play
	a.syncAudio()
	return nil
}

func (a *App) pick(f field, index int) error {
	t := a.stage.take
	f.set(&t, f.items[index].key)
	return a.change(t)
}

type input struct {
	pointer                                                 image.Point
	click, down, cancel, enter, space, home, end, backspace bool
	step, vertical, scroll                                  int
	replay, loop, focus, mute, speed, swap, full            bool
	tab                                                     int
	find, tour                                              bool
	nextName, saveTake, compare                             bool
	text                                                    string
}

func readInput() input {
	hit := inpututil.IsKeyJustPressed
	repeating := func(k ebiten.Key) int {
		held := inpututil.KeyPressDuration(k)
		if held == 1 || (held > 20 && held%3 == 0) {
			return 1
		}
		return 0
	}
	_, dy := ebiten.Wheel()
	tab := 0
	for i, k := range []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4} {
		if hit(k) {
			tab = i + 1
		}
	}
	return input{
		pointer: image.Pt(ebiten.CursorPosition()),
		tab:     tab, find: hit(ebiten.KeySlash), tour: hit(ebiten.KeyT),
		nextName: hit(ebiten.KeyN), saveTake: hit(ebiten.KeyA), compare: hit(ebiten.KeyB),
		click:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		down:   ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		cancel: hit(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		enter:  hit(ebiten.KeyEnter) || hit(ebiten.KeyNumpadEnter), space: hit(ebiten.KeySpace),
		home: hit(ebiten.KeyHome), end: hit(ebiten.KeyEnd), backspace: repeating(ebiten.KeyBackspace) > 0,
		step:     repeating(ebiten.KeyRight) - repeating(ebiten.KeyLeft),
		vertical: repeating(ebiten.KeyDown) - repeating(ebiten.KeyUp),
		scroll:   int(math.Copysign(math.Ceil(math.Min(4, math.Abs(dy))), -dy)),
		replay:   hit(ebiten.KeyR), loop: hit(ebiten.KeyL), focus: hit(ebiten.KeyF),
		mute: hit(ebiten.KeyM), speed: hit(ebiten.KeyS), swap: hit(ebiten.KeyX), full: hit(ebiten.KeyC),
		text: string(ebiten.AppendInputChars(nil)),
	}
}

func (a *App) Update() error {
	if a.renderError != nil {
		return a.renderError
	}
	return a.handle(readInput())
}

func (a *App) handle(in input) error {
	a.cursor = in.pointer
	if !a.started {
		a.started = true
		a.syncAudio()
		return nil
	}
	if a.menu != nil {
		return a.browse(in)
	}
	if a.scrubbing {
		a.seek(int(math.Round(float64(in.pointer.X-trackbar.Min.X) * float64(a.stage.length-1) / float64(trackbar.Dx()))))
		if !in.down {
			a.scrubbing = false
			a.playing = a.resume
			a.syncAudio()
		}
		return nil
	}
	if in.cancel || in.focus {
		a.focus = !a.focus && in.focus
		return nil
	}
	if a.stage.take.Scene == Combat {
		switch {
		case in.tab != 0:
			return a.switchTab(in.tab - 1)
		case in.find:
			a.focus = false
			return a.activate(control{action: findItem})
		case in.tour:
			return a.activate(control{action: playTour})
		case in.vertical != 0:
			a.tour = false
			return a.advance(in.vertical)
		}
	}
	if in.home || in.end || in.step != 0 {
		a.playing = false
		switch {
		case in.home:
			a.seek(0)
		case in.end:
			a.seek(a.stage.length - 1)
		default:
			a.seek(a.tick + in.step)
		}
		return nil
	}
	if in.click && a.focus {
		in.space = true
	}
	if !a.focus {
		if in.click && in.pointer.In(trackbar) {
			a.resume = a.playing
			a.playing = false
			a.scrubbing = true
			return a.handle(in)
		}
		if in.click && in.pointer.In(picture) {
			in.space = true
		}
		if in.click {
			for _, c := range a.ui {
				if (c.action != skipBook || a.canSkip()) && in.pointer.In(c.box) {
					return a.activate(c)
				}
			}
		}
	}
	switch {
	case in.enter && a.canSkip():
		return a.activate(control{action: skipBook})
	case in.space:
		return a.activate(control{action: play})
	case in.replay:
		return a.activate(control{action: restart})
	case in.loop:
		return a.activate(control{action: repeat})
	case in.mute:
		return a.activate(control{action: mute})
	case in.speed:
		return a.activate(control{action: speed})
	case in.full && a.stage.take.Scene != Combat:
		return a.activate(control{action: fullMusic})
	case in.swap && a.stage.take.Scene == Combat:
		return a.activate(control{action: swap})
	}
	if a.playing {
		if a.awaitingShot {
			if a.panelRevision == a.stage.revision {
				a.syncAudio()
			}
			return nil
		}
		a.sub++
		if a.sub >= a.divisor {
			a.sub = 0
			next := a.score().NextFrame(a.tick)
			if next >= a.stage.length {
				if a.tour {
					return a.advance(1)
				}
				if a.loop {
					a.seek(0)
				} else {
					a.playing = false
					a.syncAudio()
				}
			} else {
				a.tick = next
			}
		}
	}
	return nil
}

func (a *App) activate(c control) error {
	t := a.stage.take
	switch c.action {
	case closeUp:
		a.chamberView = c.index
		return nil
	case skipBook:
		if a.canSkip() {
			if a.playing {
				// Do not seek the audio device. The running cue supplies
				// both sides of the crossfade, just as it does in game.
				a.tick = a.skip.Advance(a.score(), a.tick, true)
				a.sub = 0
			} else {
				a.seek(game.DiscoveryTicks)
			}
		}
		return nil
	case play:
		a.playing = !a.playing
		if a.playing && a.tick >= a.stage.length-1 {
			a.seek(0)
			return nil
		}
	case restart:
		a.playing = true
		a.seek(0)
		return nil
	case repeat:
		if a.tour {
			a.tour = false
			a.loop = true
		} else {
			a.loop = !a.loop
		}
		return nil
	case fullMusic:
		// Extending a take never restarts the action. If shortening it
		// would land past the end, cue the last useful inspection frame.
		t.FullMusic = !t.FullMusic
		a.sound.close()
		if err := a.stage.SetTake(t); err != nil {
			return err
		}
		a.buildUI()
		tick := a.tick
		if tick >= a.stage.length {
			tick = a.stage.marks[len(a.stage.marks)-1].tick
		}
		a.seek(tick)
		return nil
	case mute:
		a.audible = !a.audible
	case speed:
		a.divisor = a.divisor * 2
		if a.divisor > 4 {
			a.divisor = 1
		}
		a.sub = 0
	case focus:
		a.focus = true
		return nil
	case jump:
		a.playing = false
		a.seek(c.index)
		return nil
	case step:
		a.playing = false
		a.seek(a.tick + c.index)
		return nil
	case scenario:
		t.Scene = Scene(c.index)
		return a.change(t)
	case mode:
		return a.switchTab(c.index)
	case findItem:
		return a.activate(control{action: selectItem, index: 0})
	case playTour:
		a.tour = !a.tour
		if a.tour {
			a.playing = true
			a.seek(0)
			return nil
		}
	case swap:
		if !t.canSwap() {
			return nil
		}
		t.base = nil
		old := t.Actor
		chooseActor(&t, t.Target)
		t.Target = old
		t.Banner, t.Other = t.Other, t.Banner
		t.View.Facing = (t.View.Facing + 4) % 8
		return a.change(t)
	case selectItem:
		f := a.fields[c.index]
		if c.index == 0 {
			a.tour = false
		}
		if len(f.items) < 2 {
			return nil
		}
		if c.delta != 0 {
			return a.pick(f, f.next(c.delta))
		}
		a.menu = &picker{field: f}
		a.menu.filter("", f.selected)
	}
	a.syncAudio()
	return nil
}

const visible = 13

type picker struct {
	field      field
	query      string
	matches    []int
	first, cur int
	dragging   bool
	freeText   bool // the last item accepts the typed text
	preview    bool // follow the highlighted line in a text search
	pointer    image.Point
}

func (p *picker) filter(q string, preferred int) {
	p.query = q
	p.matches = p.matches[:0]
	p.first, p.cur = 0, 0
	words := strings.Fields(strings.ToLower(strings.ReplaceAll(q, "’", "'")))
	if p.preview && len(words) > 0 {
		p.matches = searchLines(p.field.items, words)
		return
	}
	for i, x := range p.field.items {
		// With a race and a unit in the same query, "men" must not
		// accidentally select High Elf Spearmen ahead of High Men.
		name := " " + strings.ToLower(strings.ReplaceAll(x.title+" "+x.detail, "’", "'"))
		valid := true
		for _, w := range words {
			if len(words) > 1 {
				w = " " + w
			}
			if !strings.Contains(name, w) {
				valid = false
				break
			}
		}
		if valid || p.freeText && i == len(p.field.items)-1 {
			if preferred == i {
				p.cur = len(p.matches)
			}
			p.matches = append(p.matches, i)
		}
	}
	p.first = max(0, min(len(p.matches)-visible, p.cur-visible/2))
}

func (a *App) browse(in input) error {
	index, done := a.menu.browse(in)
	if !done {
		return nil
	}
	if index >= 0 {
		return a.pick(a.menu.field, index)
	}
	a.menu = nil
	a.syncAudio()
	return nil
}

// browse returns the selected item, or -1 when dismissed. Each studio
// decides how to resume its own playback after the list closes.
func (p *picker) browse(in input) (index int, done bool) {
	moved := p.pointer != in.pointer || in.scroll != 0
	p.pointer = in.pointer
	var q = []rune(p.query)
	if in.backspace && len(q) > 0 {
		q = q[:len(q)-1]
	}
	for _, r := range in.text {
		if unicode.IsPrint(r) && len(q) < 40 {
			q = append(q, r)
		}
	}
	if p.query != string(q) {
		p.filter(string(q), -1)
		moved = false
	}
	n := len(p.matches)
	if in.cancel || (in.click && (!in.pointer.In(rail) || in.pointer.In(closeList))) {
		return -1, true
	}
	if in.click && in.pointer.In(scrollBar) && n > visible {
		p.dragging = true
	}
	if p.dragging {
		p.dragging = in.down
		p.first = max(0, min(n-visible, (in.pointer.Y-scrollBar.Min.Y)*n/scrollBar.Dy()-visible/2))
		p.cur = max(p.first, min(p.cur, p.first+visible-1))
		return -1, false
	}
	if in.scroll != 0 {
		p.first = max(0, min(n-visible, p.first+in.scroll))
		p.cur = max(p.first, min(p.cur, p.first+visible-1))
	}
	if in.vertical != 0 || in.home || in.end {
		p.cur = max(0, min(n-1, p.cur+in.vertical))
		if in.home {
			p.cur = 0
		}
		if in.end {
			p.cur = max(0, n-1)
		}
		p.first = max(0, min(max(p.cur-visible+1, p.first), p.cur))
	}
	// A stationary pointer must not override the result being previewed
	// after a keystroke. Return always confirms the highlighted row.
	if (in.click || p.preview && moved && in.vertical == 0 && !in.home && !in.end) && in.pointer.In(list) {
		i := p.first + (in.pointer.Y-list.Min.Y)/rowHeight
		if i < n {
			p.cur = i
			if in.click {
				return p.matches[i], true
			}
		}
	}
	if in.enter && n > 0 {
		return p.matches[p.cur], true
	}
	return -1, false
}
