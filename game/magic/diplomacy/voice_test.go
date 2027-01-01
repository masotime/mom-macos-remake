package diplomacy

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestSpeechRouting(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "WizardVoices"), 0755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, value := range map[string]string{"line.ogg": "general", "line-07.ogg": "addressed", "other.ogg": "other"} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(value)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "WizardVoices")
	if err := os.WriteFile(filepath.Join(folder, "00.zip"), buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOM_VOICES", "")
	base := os.DirFS(dir)
	if openVoiceBank(base, data.WizardHorus) != nil || openVoiceBank(base, -1) != nil {
		t.Fatal("opened missing bank")
	}
	for _, test := range []struct {
		actor, player, want string
		address, self       bool
	}{
		{"Merlin", "  SSS’RA ", "addressed", true, true},
		{"Merlin", "SSS'RA", "general", false, true},
		{"Merlin", "Lo Pan", "general", true, false},
		{"Merlin", "../../other", "general", true, true},
		{"Merlin", "Custom", "general", true, true},
		{"Renamed", "Sss'ra", "", true, true},
		{"Renamed", "Sss'ra", "addressed", true, false},
	} {
		v := newAudienceVoice(nil, data.WizardMerlin, dialogue.Context{Speaker: test.actor, Player: test.player}, nil)
		v.bank = openVoiceBank(base, data.WizardMerlin)
		if v.bank == nil {
			t.Fatal("bank not found")
		}
		line := dialogue.Line{Cue: "line", AddressesPlayer: test.address, NamesSpeaker: test.self}
		if got := string(v.recording(line)); got != test.want {
			t.Errorf("%+v got %q", test, got)
		}
		v.close()
	}
	t.Setenv("MOM_VOICES", folder)
	if b := openVoiceBank(nil, data.WizardMerlin); b == nil {
		t.Error("external bank not found")
	} else {
		b.Close()
	}
	if err := os.WriteFile(filepath.Join(folder, "00.zip"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if openVoiceBank(base, data.WizardMerlin) != nil {
		t.Error("opened damaged bank")
	}
	if len(decodeSpeech([]byte("broken"))) != 0 {
		t.Error("played corrupt audio")
	}
}

type fakeVoice struct {
	playing, closed bool
	gain            float64
	starts          int
}

func (p *fakeVoice) SetVolume(g float64) { p.gain = g }
func (p *fakeVoice) Play()               { p.starts++; p.playing = true }
func (p *fakeVoice) IsPlaying() bool     { return p.playing }
func (p *fakeVoice) Pause()              { p.playing = false }
func (p *fakeVoice) Close() error        { p.closed = true; return nil }

func TestSpeechPageLifetime(t *testing.T) {
	m := music.MakeMusic(nil)
	defer m.Stop()
	m.MusicEvents = make(chan music.MusicEvent, 1)
	m.SetVoiceVolume(.7)
	m.SetVolume(.8)
	v := &audienceVoice{score: m}
	p := &fakeVoice{}
	v.makePlayer = func([]byte) voicePlayer { return p }
	defer v.close()
	queue := func() { ready := make(chan []byte, 1); ready <- []byte{1, 1, 1, 1}; v.pending = ready }
	queue()
	v.say(dialogue.Line{Text: "Silent confirmation"})
	v.update()
	if p.starts != 0 || v.reduction != 0 {
		t.Fatal("stale decode reached silent page")
	}
	queue()
	for range 10 {
		v.update()
	}
	if p.starts != 1 || p.gain != .7 || !p.playing || v.reduction != .58 || m.GetVolume() != .8 {
		t.Fatalf("first page %+v reduction %g", p, v.reduction)
	}
	v.say(dialogue.Line{})
	if p.playing || !p.closed {
		t.Fatal("next page did not stop voice")
	}
	for range 22 {
		v.update()
	}
	if v.reduction != 0 || p.starts != 1 {
		t.Fatal("music did not recover on silent page")
	}
	m.SetVoiceVolume(0)
	queue()
	v.update()
	if p.starts != 1 || v.reduction != 0 {
		t.Fatal("mute failed")
	}
	m.SetVoiceVolume(1)
	queue()
	v.update()
	p.playing = false
	v.update()
	if v.playing != nil {
		t.Fatal("player held after natural end")
	}
	queue()
	v.update()
	v.close()
	if p.playing || v.pending != nil || v.reduction != 0 {
		t.Fatal("cancel did not release speech")
	}
	select {
	case e := <-m.MusicEvents:
		if e != (music.MusicEventSetVolume{Volume: .8}) {
			t.Fatalf("volume after cancel %v", e)
		}
	default:
		t.Fatal("no music update")
	}
}

// Optional end-to-end check of privately recorded speech. Enumerate each
// actual roll with the retail reader, independently of the packing tool.
func TestLocalWizardVoices(t *testing.T) {
	dir, source := os.Getenv("MOM_VOICES"), os.Getenv("MOM_DATA")
	if dir == "" || source == "" {
		t.Skip("set MOM_VOICES and MOM_DATA for a local bank check")
	}
	cache := lbx.CacheFromPath(source)
	archive, err := dialogue.Read(cache)
	if err != nil {
		t.Fatal(err)
	}
	ctx := dialogue.Context{Player: "Oak", Speaker: "Sol", Year: 1400, Wizards: 5}
	expected := map[string]bool{}
	for g := dialogue.Group(1); g <= dialogue.NearCity; g++ {
		if g == dialogue.Bounty || g == 3 || g == 4 || g == 6 || g == 11 || g == 50 || g == 68 || (g >= 21 && g <= 29) || (g >= 31 && g <= 38) || (g >= 59 && g <= 66) {
			continue
		}
		msg := dialogue.Message{Group: g, Subject: "Rain", City: "Port", CitySize: "Town", Gold: 50}
		for i, count := 0, 1; i < count; i++ {
			line := archive.Choose(msg, ctx, func(n int) int { count = n; return i })
			if line.Cue == "" {
				t.Fatalf("missing record %d/%d", g, i)
			}
			expected[line.Cue] = true
			if line.AddressesPlayer {
				for name := data.WizardMerlin; name <= data.WizardKali; name++ {
					expected[fmt.Sprintf("%s-%02d", line.Cue, name)] = true
				}
			}
		}
	}
	p := dialogue.ReadPrompts(cache.Base)
	for _, s := range []string{p.Main, p.Treaty, p.Actions, p.WarTarget, p.AllyTarget, p.Tribute, p.Learn, p.Pay, p.Receive} {
		expected[p.Heading(s).Cue] = true
	}
	for i := range 2 {
		for _, spell := range []string{"", "Rain"} {
			roll := func(int) int { return i }
			expected[p.RequestLine(5, spell, roll).Cue] = true
			expected[p.IncentiveLine(5, spell, roll).Cue] = true
		}
	}
	if len(expected) != 1380 || expected[""] {
		t.Fatalf("wrong number of playable takes %d", len(expected))
	}
	checked := 0
	for _, slot := range setup.DefaultWizardSlots() {
		if slot.Name == "Custom" {
			continue
		}
		if stockName(slot.Name) != slot.Base {
			t.Fatalf("bad role mapping %s", slot.Name)
		}
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("%02d.zip", slot.Base))); os.IsNotExist(err) {
			continue
		}
		t.Run(slot.Name, func(t *testing.T) {
			b := openVoiceBank(nil, slot.Base)
			if b == nil {
				t.Fatal("cannot open voice bank")
			}
			defer b.Close()
			entries, err := fs.ReadDir(b, ".")
			if err != nil || len(entries) != len(expected) {
				t.Fatalf("file count %d, error %v", len(entries), err)
			}
			for cue := range expected {
				if _, err := fs.Stat(b, cue+".ogg"); err != nil {
					t.Fatal(err)
				}
				if os.Getenv("MOM_DECODE_ALL_VOICES") != "" || cue == "main" {
					if len(decodeSpeech(b.read(cue))) < audio.SampleRate {
						t.Errorf("missing, short or invalid speech %s", cue)
					}
				}
			}
			v := &audienceVoice{bank: b, listener: data.WizardSssra, namedSpeaker: true}
			p := &fakeVoice{}
			v.makePlayer = func([]byte) voicePlayer { return p }
			v.say(archive.Choose(dialogue.Message{Group: dialogue.Warm}, ctx, func(int) int { return 0 }))
			deadline := time.Now().Add(3 * time.Second)
			for v.pending != nil && time.Now().Before(deadline) {
				v.update()
				time.Sleep(time.Millisecond)
			}
			if !p.playing || p.starts != 1 {
				t.Fatal("greeting failed to start")
			}
			v.stop()
			if !p.closed {
				t.Fatal("greeting failed to stop")
			}
		})
		checked++
	}
	if checked == 0 {
		t.Fatal("no voice banks found")
	}
	t.Logf("checked %d banks, %d playable takes", checked, len(expected)*checked)
}
