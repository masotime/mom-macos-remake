package studio

import (
	"encoding/binary"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// A small synthetic cast script exercises the controls even without a
// Classic installation, recordings, audio device or GPU.
func rehearsal(t *testing.T) *DiplomacyStudio {
	t.Helper()
	t.Setenv("MOM_VOICES", t.TempDir())
	table := func(rows, size int) []byte {
		buf := make([]byte, 4+rows*size)
		binary.LittleEndian.PutUint16(buf, uint16(rows))
		binary.LittleEndian.PutUint16(buf[2:], uint16(size))
		return buf
	}
	headers, items := table(74, 6), table(74*15, 200)
	for g, lines := range map[int][]string{
		39: {"Alpha", "Bravo", "Charlie"},
		42: {"\x81 to \x80", "Forward", "Third"},
		43: {"\x80 again"},
	} {
		headers[8+g*6] = byte(len(lines))
		for i, line := range lines {
			copy(items[4+(g*15+i)*200:], line)
		}
	}
	cache := lbx.MakeCacheFromLbxFiles(map[string]*lbx.LbxFile{"diplomsg.lbx": {Data: [][]byte{headers, items}}})
	a, err := NewDiplomacyStudio(cache, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	return a
}

func TestDiplomacySelections(t *testing.T) {
	a := rehearsal(t)
	for i, c := range a.controls {
		if c.box.Empty() || !c.box.In(image.Rect(0, 0, 2560, 1440)) || c.box.Overlaps(picture) {
			t.Fatal("invalid control", c)
		}
		for _, other := range a.controls[:i] {
			if c.box.Overlaps(other.box) {
				t.Fatal("overlap", c, other)
			}
		}
	}
	send := func(in input) {
		t.Helper()
		if err := a.handle(in); err != nil {
			t.Fatal(err)
		}
	}
	click := func(x, y int) { send(input{click: true, pointer: image.Pt(x, y)}) }
	pick := func(y int, q string) {
		t.Helper()
		click(2200, y)
		if a.menu == nil {
			t.Fatalf("no menu at %d", y)
		}
		send(input{text: q})
		send(input{enter: true})
		if a.menu != nil {
			t.Fatal("no match", q)
		}
	}
	start := a.take
	cue := a.page().Cue
	if a.page().Text != "Merlin to Tlaloc" || a.playing || a.reduction != 0 || len(a.fields[themeField].items) != 30 {
		t.Fatal("default scene or missing voice", a.take)
	}
	send(input{saveTake: true})
	pick(190, "Freya")
	pick(330, "Sss’ra")
	pick(730, "Rjak host")
	if a.page().Text != "Freya to Sss'ra" || a.page().Cue != cue || a.song() != music.SongRjakMad {
		t.Fatal("selection rerolled the page", a.take)
	}
	send(input{swap: true})
	if a.page().Text != "Sss'ra to Freya" || a.song() != music.SongRjakMad {
		t.Fatal("swap changed theme")
	}
	send(input{step: 1})
	if a.page().Text != "Tauron to Freya" || a.song() != music.SongRjakMad {
		t.Fatal("speaker changed fixed theme")
	}
	pick(330, "Aster")
	send(input{swap: true})
	if a.page().Text != "Tauron to Aster" || a.take.player >= 0 {
		t.Fatal("invalid custom name")
	}
	click(2240, 920)
	click(2098, 1030)
	send(input{mute: true})
	if a.score.GetVoiceVolume() != .5 || a.score.GetVolume() != 0 {
		t.Fatal("independent mix")
	}
	send(input{mute: true})
	if a.score.GetVolume() != .25 {
		t.Fatal("mute lost level")
	}
	send(input{full: true})
	if !a.take.mix.sync || !a.restartMusic {
		t.Fatal("missing score restart")
	}
	b := a.take
	send(input{compare: true})
	if a.take != start || *a.saved != b || a.score.GetVolume() != 1 || a.song() != music.SongMerlin {
		t.Fatal("switch to A")
	}
	send(input{compare: true})
	if a.take != b || *a.saved != start || a.score.GetVolume() != .25 || a.song() != music.SongRjakMad {
		t.Fatal("switch to B")
	}
	pick(465, "addresses")
	pick(595, "43.01")
	send(input{vertical: 1})
	if a.page().Cue != cue {
		t.Fatal("cycle escaped the current filter")
	}
	send(input{nextName: true})
	if a.listener() != "Merlin" {
		t.Fatal("cycle past custom name")
	}
	send(input{tour: true})
	if a.tour != noTour || a.playing {
		t.Fatal("missing bank started autoplay")
	}
}

func TestLineSearchPreview(t *testing.T) {
	a := rehearsal(t)
	start := a.take
	a.open(lineField, true)
	point := image.Pt(list.Min.X+40, list.Min.Y+2*rowHeight+20)
	a.browse(input{text: "war!", pointer: point})
	if len(a.menu.matches) != 3 {
		t.Fatal("matched the middle of a word")
	}
	a.browse(input{vertical: 1, pointer: point})
	a.browse(input{pointer: point})
	p, _ := a.caption()
	if p.Text != "Bravo" || a.take != start {
		t.Fatal("keyboard preview", p)
	}
	a.browse(input{enter: true, pointer: point})
	if a.page() != p || a.take.situation != pressure {
		t.Fatal("selection did not match preview")
	}
	a.open(lineField, false)
	a.browse(input{pointer: point})
	if page, _ := a.caption(); page.Text != "Charlie" {
		t.Fatal("mouse preview", page)
	}
	a.browse(input{cancel: true})
	if a.page() != p {
		t.Fatal("cancel changed the cue")
	}
	a.open(lineField, true)
	a.browse(input{text: "42.03", enter: true})
	if a.page().Text != "Third" || a.take.situation != greetings {
		t.Fatal("unreachable final variant")
	}
}

type testSpeech struct {
	pos             time.Duration
	playing, closed bool
	gain            float64
}

func (p *testSpeech) Play()                               { p.playing = true }
func (p *testSpeech) Pause()                              { p.playing = false }
func (p *testSpeech) Close() error                        { p.closed = true; return nil }
func (p *testSpeech) IsPlaying() bool                     { return p.playing }
func (p *testSpeech) SetVolume(v float64)                 { p.gain = v }
func (p *testSpeech) Position() time.Duration             { return p.pos }
func (p *testSpeech) SetPosition(pos time.Duration) error { p.pos = pos; return nil }

func TestSpeechTransport(t *testing.T) {
	a := rehearsal(t)
	p := &testSpeech{}
	a.track = speechTrack{duration: 10 * time.Second, player: p}
	a.playing = true
	a.applyMix()
	send := func(in input) {
		t.Helper()
		if err := a.handle(in); err != nil {
			t.Fatal(err)
		}
	}
	send(input{})
	if p.playing {
		t.Fatal("started before first draw")
	}
	a.ready = true
	for range 180 {
		send(input{})
	}
	if a.reduction != .58 || !p.playing || a.track.position != 0 {
		t.Fatal("advanced without a device clock or missing fade")
	}
	p.pos = time.Second
	send(input{find: true})
	if p.playing {
		t.Fatal("overlapping speech during search")
	}
	send(input{cancel: true})
	if !p.playing || a.track.position != time.Second {
		t.Fatal("cancel lost the playhead")
	}
	send(input{click: true, down: true, pointer: image.Pt(960, 1290)})
	if p.playing || p.pos < 5*time.Second || p.pos > 5010*time.Millisecond {
		t.Fatal("seek", p.pos)
	}
	send(input{pointer: image.Pt(960, 1290)})
	if !p.playing {
		t.Fatal("seek lost playback state")
	}
	send(input{space: true})
	for range 30 {
		send(input{})
	}
	if p.playing || a.reduction != 0 {
		t.Fatal("pause did not restore score")
	}
	send(input{replay: true})
	if !p.playing || p.pos != 0 {
		t.Fatal("replay")
	}
	send(input{click: true, pointer: image.Pt(1956, 920)})
	for range 25 {
		send(input{})
	}
	if !p.playing || p.gain != 0 || a.reduction != 0 {
		t.Fatal("silent voice ducked the score or moved the playhead")
	}
	send(input{click: true, pointer: image.Pt(2350, 1120)})
	if p.gain != 1 || a.take.mix != gameMix() {
		t.Fatal("game mix was not restored")
	}
	send(input{tour: true})
	p.playing = false
	for range 47 {
		send(input{})
	}
	if a.take.speaker != data.WizardMerlin || a.reduction != 0 {
		t.Fatal("lost recovery gap")
	}
	send(input{})
	if a.take.speaker != data.WizardRaven || !p.closed || a.listener() != "Tlaloc" || !strings.HasPrefix(a.page().Cue, "42.01-") {
		t.Fatal("tour failed to stop and replace just the wizard")
	}
}

func TestSpeechEndAndReplay(t *testing.T) {
	a := rehearsal(t)
	p := &testSpeech{}
	a.track = speechTrack{duration: time.Second, player: p}
	a.playing, a.ready = true, true
	send := func(in input) {
		t.Helper()
		if err := a.handle(in); err != nil {
			t.Fatal(err)
		}
	}
	send(input{})
	p.playing = false
	send(input{})
	if a.playing || a.track.position != a.track.duration {
		t.Fatal("single take ran on")
	}
	send(input{loop: true})
	if !a.loop || !p.playing {
		t.Fatal("loop did not restart a completed take")
	}
	p.playing = false
	send(input{})
	send(input{space: true})
	for range 60 {
		send(input{})
	}
	if a.playing || p.playing || a.track.position != time.Second {
		t.Fatal("could not pause between loops")
	}
	send(input{space: true})
	for range 48 {
		send(input{})
	}
	if !a.playing || !p.playing || p.pos != 0 {
		t.Fatal("loop lost voice after pause")
	}
}

func TestLocalDiplomacyCatalogue(t *testing.T) {
	cache := classic(t)
	db, err := dialogue.Read(cache)
	if err != nil {
		t.Fatal(err)
	}
	s := speechScript{db, dialogue.ReadPrompts(cache.Base)}
	pages := s.pages("Merlin", "Traveller")
	if s.prompts.Heading(s.prompts.Main).Cue == "" {
		t.Skip("set MOM_DATA to the English 1.31 installation with prompts")
	}
	all := map[string]bool{}
	counts := [allLines + 1]int{}
	for i, p := range pages {
		if p.Text == "" || p.Cue == "" || strings.TrimSpace(p.title) == "" || all[p.Cue] {
			t.Fatal("invalid or duplicate page", i)
		}
		all[p.Cue] = true
		for k := range situations {
			if p.matches(k) {
				counts[k]++
			}
		}
		if p.AddressesPlayer {
			for who := range 14 {
				all[fmt.Sprintf("%s-%02d", p.Cue, who)] = true
			}
		}
	}
	if counts[allLines] != 400 || counts[legacy] != 112 || counts[addressed] != 102 || counts[questions] != 9 || counts[bargaining] != 8 || len(all) != 1828 {
		t.Fatalf("missing choices: %v, %d unique takes", counts, len(all))
	}
	for g := dialogue.Group(1); g <= dialogue.NearCity; g++ {
		if _, name := groupName(g); name == "" {
			t.Fatal("unlabelled group", g)
		}
	}
	for _, wizard := range []string{"Raven", "Kali", "Horus", "Freya"} {
		for i, p := range s.pages(wizard, "Raven") {
			if p.Cue != pages[i].Cue || p.title != pages[i].title {
				t.Fatal("cast changed line order", wizard, i)
			}
		}
	}
}
