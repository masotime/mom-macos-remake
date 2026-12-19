package music

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/lib/lbx"
	"github.com/kazzmir/master-of-magic/lib/meltysynth"
)

var fanfares = []Song{SongNewOutpost, SongLearnSpell, SongSummoningCircle,
	SongWallOfFire, SongDarkRituals, SongHeavenlyLight, SongWallOfStone, SongSpellWard, SongChaosRift, SongEvilPresence,
	SongCommonSummoningSpell, SongUncommonSummoningSpell, SongRareSummoningSpell, SongVeryRareSummoningSpell}

func TestFanfareQueue(t *testing.T) {
	m := MakeMusic(nil)
	m.SetMusicEnabled(false)
	defer m.Stop()
	m.PushSong(SongTitle)
	for _, cue := range fanfares {
		m.PushSong(cue)
		if len(m.songQueue) != 2 || m.songQueue[1].Choose() != cue || cue.repeat() {
			t.Fatalf("wrong one-shot cue %v", cue)
		}
		m.PopSong()
		if len(m.songQueue) != 1 || m.songQueue[0].Choose() != SongTitle || !SongTitle.repeat() || m.Enabled {
			t.Fatal("lost the underlying music or mute state")
		}
	}
}

// Use installed data only. No music or rendered samples are test fixtures.
func TestLocalCelebrationMusic(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to check the installed game music")
	}
	cache := lbx.CacheFromPath(path)
	if cache == nil {
		t.Fatal("cannot open MOM_DATA")
	}
	m := MakeMusic(cache)
	defer m.Stop()
	font, err := m.LoadSoundFont()
	if err != nil {
		t.Fatal(err)
	}
	for _, cue := range fanfares {
		song, err := m.LoadSong(cue)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := song.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		midi, err := meltysynth.NewMidiFile(&buf)
		if err != nil {
			t.Fatal(err)
		}
		length := meltysynth.NewXMIDIPlayback(midi, false).Duration()
		if length < time.Second {
			t.Fatalf("short cue %v: %v", cue, length)
		}
		synth, err := newMusicSynthesizer(font, nil)
		if err != nil {
			t.Fatal(err)
		}
		seq := meltysynth.NewMidiFileSequencer(synth)
		seq.PlayXMI(midi, cue.repeat())
		reader := MidiPlayer{Sequencer: seq}
		pcm := make([]byte, 4096*8)
		peak := 0.
		for n := 0; n < int(synth.SampleRate)*4; n += 4096 {
			if _, err := reader.Read(pcm); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(pcm); i += 4 {
				peak = max(peak, math.Abs(float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[i:])))))
			}
		}
		if math.IsNaN(peak) || peak <= .001 || peak > 1 {
			t.Fatalf("invalid output for cue %v, peak %v", cue, peak)
		}
		t.Logf("cue %v lasts %v, peak %.3f in the first four seconds", cue, length, peak)
	}
}
