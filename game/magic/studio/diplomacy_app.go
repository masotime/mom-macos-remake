package studio

import (
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

const (
	speakerField = iota
	playerField
	situationField
	lineField
	themeField
	noTour = -1
)

type audienceTake struct {
	speaker         data.WizardBase
	player          int
	custom          string
	situation, line int
	theme           music.Song
	mix             audienceMix
}

// DiplomacyStudio auditions one page at a time. Its state, including the
// saved comparison, stays local to the window and never enters a save.
type DiplomacyStudio struct {
	cache  *lbx.LbxCache
	cast   []setup.WizardSlot
	script speechScript
	pages  []speechPage
	take   audienceTake
	saved  *audienceTake

	preview      diplomacy.Preview
	panel        *ebiten.Image
	panelTick    uint64
	panelPage    speechPage
	panelHint    string
	score        *music.Music
	track        speechTrack
	reduction    float64
	currentSong  music.Song
	musicError   bool
	restartMusic bool

	fields                      []field
	controls                    []control
	menu                        *picker
	menuField                   int
	cursor                      image.Point
	focus, ready, playing, loop bool
	tour, remaining, gap        int
	drag                        action
}

func NewDiplomacyStudio(cache *lbx.LbxCache, background bool) (*DiplomacyStudio, error) {
	if cache == nil {
		return nil, fmt.Errorf("Diplomacy Studio needs the Classic directory or bundled GameData")
	}
	archive, err := dialogue.Read(cache)
	if err != nil {
		return nil, err
	}
	a := &DiplomacyStudio{
		cache: cache, script: speechScript{archive, dialogue.ReadPrompts(cache.Base)},
		currentSong: music.SongNone, tour: noTour,
		take: audienceTake{speaker: data.WizardMerlin, player: int(data.WizardTlaloc), custom: "Traveller", theme: followNormal, mix: gameMix()},
	}
	for _, slot := range setup.DefaultWizardSlots() {
		if slot.Name != "Custom" {
			a.cast = append(a.cast, slot)
		}
	}
	a.take.mix.muted = !background
	a.expand()
	if len(a.pages) == 0 {
		return nil, fmt.Errorf("no dialogue found in DIPLOMSG.LBX")
	}
	a.score = music.MakeMusic(cache)
	a.selectSituation(greetings)
	a.load()
	return a, nil
}

func (a *DiplomacyStudio) Close() {
	a.track.close()
	a.preview.Close()
	a.score.Stop()
	if a.panel != nil {
		a.panel.Deallocate()
		a.panel = nil
	}
}

func (a *DiplomacyStudio) Layout(int, int) (int, int) { return scale.HDWidth, scale.HDHeight }

func (a *DiplomacyStudio) listener() string {
	return a.take.listener(a.cast)
}

func (t audienceTake) listener(cast []setup.WizardSlot) string {
	if t.player < 0 {
		return t.custom
	}
	return cast[t.player].Name
}

func (a *DiplomacyStudio) page() speechPage { return a.pages[a.take.line] }

func (a *DiplomacyStudio) expand() {
	a.pages = a.script.pages(a.cast[a.take.speaker].Name, a.listener())
}

func (a *DiplomacyStudio) selectSituation(category int) {
	a.take.situation = category
	if a.page().matches(category) {
		return
	}
	for i, page := range a.pages {
		if page.matches(category) {
			a.take.line = i
			return
		}
	}
	a.take.situation = allLines
}

func (a *DiplomacyStudio) load() {
	a.track.close()
	t := a.take
	a.track.load(a.preview.Load(a.cache.Base, a.cast[t.speaker], a.listener(), a.page().Line))
	a.applyMix()
	a.playing = a.track.duration > 0
	a.restartMusic = t.mix.sync
	if !a.playing {
		a.tour = noTour
	}
	a.ready, a.gap = false, 0
	a.buildUI()
}

func (a *DiplomacyStudio) replay() error {
	a.playing = a.track.duration > 0
	a.restartMusic = a.take.mix.sync
	a.gap = 0
	return a.track.seek(0)
}

func (a *DiplomacyStudio) pick(k, key int) {
	switch k {
	case speakerField:
		a.take.speaker = data.WizardBase(key)
		a.expand()
	case playerField:
		a.take.player = key
		a.expand()
	case situationField:
		a.selectSituation(key)
	case lineField:
		a.take.line = key
		if !a.page().matches(a.take.situation) {
			a.take.situation = a.page().category
		}
	case themeField:
		a.take.theme = music.Song(key)
	}
	a.load()
}

func (a *DiplomacyStudio) cycle(k, delta int) {
	f := a.fields[k]
	if len(f.items) > 1 {
		a.pick(k, f.items[f.next(delta)].key)
	}
}

func (a *DiplomacyStudio) open(k int, global bool) {
	f := a.fields[k]
	if global {
		f = a.lines(allLines)
	}
	if len(f.items) < 2 {
		return
	}
	a.menuField = k
	a.menu = &picker{field: f, freeText: k == playerField, preview: k == lineField, pointer: a.cursor}
	a.menu.filter("", f.selected)
	a.focus = false
}

func (a *DiplomacyStudio) browse(in input) {
	p := a.menu
	index, done := p.browse(in)
	if !done {
		return
	}
	a.menu = nil
	if index < 0 {
		return
	}
	key := p.field.items[index].key
	if a.menuField == playerField && key < 0 {
		if name := strings.TrimSpace(p.query); name != "" {
			for _, w := range a.cast {
				if strings.EqualFold(w.Name, strings.ReplaceAll(name, "’", "'")) {
					key = int(w.Base)
					break
				}
			}
			if key < 0 {
				a.take.custom = name
			}
		}
	}
	a.tour = noTour
	a.pick(a.menuField, key)
}

func (a *DiplomacyStudio) startTour(k int) error {
	if k == a.tour {
		a.tour = noTour
		return nil
	}
	if a.track.duration == 0 || k == playerField && !a.page().AddressesPlayer || len(a.fields[k].items) < 2 {
		return nil
	}
	a.tour = k
	a.remaining = len(a.fields[k].items)
	return a.replay()
}

// Allow the music to recover fully between performances. One pass stops
// at the last take unless the user asks to loop the tour.
func (a *DiplomacyStudio) advance() error {
	if a.tour == noTour && !a.loop {
		a.gap = 0
		a.playing = false
		return nil
	}
	a.gap++
	if a.gap < 48 {
		return nil
	}
	if a.tour == noTour {
		return a.replay()
	}
	a.remaining--
	if a.remaining == 0 {
		if !a.loop {
			a.tour, a.playing = noTour, false
			a.gap = 0
			return nil
		}
		a.remaining = len(a.fields[a.tour].items)
	}
	a.cycle(a.tour, 1)
	return nil
}

func (a *DiplomacyStudio) Update() error {
	return a.handle(readInput())
}

func (a *DiplomacyStudio) handle(in input) error {
	a.cursor = in.pointer
	if err := a.input(in); err != nil {
		return err
	}
	// Wait for the first visible portrait before starting either sound.
	if !a.ready {
		return nil
	}
	a.syncScore()
	active := a.playing && a.menu == nil && a.drag != seekSpeech
	a.track.tick(active)
	a.updateMix()
	if active && !a.track.running && a.track.position == a.track.duration {
		return a.advance()
	}
	return nil
}

func (a *DiplomacyStudio) input(in input) error {
	if a.menu != nil {
		a.browse(in)
		return nil
	}
	if a.drag != 0 {
		return a.dragTo(in)
	}
	if in.cancel || in.focus {
		a.focus = !a.focus && in.focus
		return nil
	}
	if in.click {
		if a.focus || in.pointer.In(picture) {
			in.space = true
		} else {
			for _, c := range a.controls {
				if in.pointer.In(c.box) {
					return a.activate(c, in)
				}
			}
		}
	}
	switch {
	case in.space:
		return a.activate(control{action: play}, in)
	case in.replay:
		return a.replay()
	case in.loop:
		return a.activate(control{action: repeat}, in)
	case in.mute:
		return a.activate(control{action: mute}, in)
	case in.full:
		return a.activate(control{action: syncMusic}, in)
	case in.saveTake:
		a.save()
	case in.compare:
		a.compare()
	case in.nextName:
		a.tour = noTour
		a.cycle(playerField, 1)
	case in.swap:
		a.swap()
	case in.find:
		a.open(lineField, true)
	case in.tour:
		return a.startTour(speakerField)
	case in.step != 0:
		a.tour = noTour
		a.cycle(speakerField, in.step)
	case in.vertical != 0:
		a.tour = noTour
		a.cycle(lineField, in.vertical)
	case in.home || in.end:
		a.playing = false
		a.gap = 0
		if in.end {
			return a.track.seek(a.track.duration)
		}
		return a.track.seek(0)
	}
	return nil
}

func (a *DiplomacyStudio) save() {
	snapshot := a.take
	a.saved = &snapshot
}

func (a *DiplomacyStudio) compare() {
	if a.saved == nil {
		return
	}
	a.take, *a.saved = *a.saved, a.take
	a.tour = noTour
	a.expand()
	a.load()
}

func (a *DiplomacyStudio) swap() {
	if a.take.player < 0 {
		return
	}
	a.take.speaker, a.take.player = data.WizardBase(a.take.player), int(a.take.speaker)
	a.tour = noTour
	a.expand()
	a.load()
}

func (a *DiplomacyStudio) activate(c control, in input) error {
	switch c.action {
	case selectItem:
		if c.delta == 0 {
			a.open(c.index, false)
		} else {
			a.tour = noTour
			a.cycle(c.index, c.delta)
		}
	case play:
		if !a.playing && a.track.position >= a.track.duration && a.gap == 0 {
			return a.replay()
		}
		a.playing = !a.playing
	case restart:
		return a.replay()
	case repeat:
		if a.track.duration == 0 {
			return nil
		}
		a.loop = !a.loop
		if a.loop && !a.playing && a.track.position == a.track.duration {
			return a.replay()
		}
	case mute:
		if a.take.mix.music == 0 {
			a.take.mix.music = 100
			a.take.mix.muted = false
		} else {
			a.take.mix.muted = !a.take.mix.muted
		}
		a.applyMix()
	case focus:
		a.focus = true
	case swap:
		a.swap()
	case findItem:
		a.open(lineField, true)
	case playTour:
		return a.startTour(c.index)
	case storeTake:
		a.save()
	case compareTake:
		a.compare()
	case toggleDuck:
		a.take.mix.duck = !a.take.mix.duck
	case syncMusic:
		a.take.mix.sync = !a.take.mix.sync
		if a.take.mix.sync {
			return a.replay()
		}
	case resetMix:
		a.take.mix = gameMix()
		a.applyMix()
	case seekSpeech, voiceGain, musicGain:
		a.drag = c.action
		return a.dragTo(in)
	}
	return nil
}

func (a *DiplomacyStudio) dragTo(in input) error {
	r := voiceSlider
	switch a.drag {
	case seekSpeech:
		r = trackbar
	case musicGain:
		r = musicSlider
	}
	value := math.Max(0, math.Min(1, float64(in.pointer.X-r.Min.X)/float64(r.Dx()-1)))
	act := a.drag
	if !in.down {
		a.drag = 0
	}
	switch act {
	case seekSpeech:
		a.gap = 0
		return a.track.seek(time.Duration(value * float64(a.track.duration)))
	case voiceGain:
		a.take.mix.voice = int(math.Round(value * 100))
	case musicGain:
		a.take.mix.music = int(math.Round(value * 100))
		a.take.mix.muted = false
	}
	a.applyMix()
	return nil
}
