package music

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCueSizeLimit(t *testing.T) {
	// Reject bad lengths before looking for a song or allocating any audio.
	for _, ticks := range []int{-1, 90*60 + 1} {
		if _, err := new(Music).RenderCue(SongIntro, ticks); err == nil {
			t.Fatalf("unexpectedly accepted %d ticks", ticks)
		}
	}
}

func TestOpeningPlaysOnce(t *testing.T) {
	if SongIntro.repeat() || !SongTitle.repeat() {
		t.Fatal("the intro must end naturally and only the menu should loop")
	}
}

func TestOpeningRelease(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to render the installed opening score")
	}
	m := MakeMusic(lbx.MakeLbxCache(os.DirFS(dir)))
	defer m.Stop()
	pcm, err := m.RenderCue(SongIntro, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The last note ends at 8319/120 s. Round up to a game tick, then
	// allow 150 more ticks for sustained voices and reverb to die away.
	const end = (8319 + 1) / 2
	if len(pcm) != (end+150)*bytesPerTick {
		t.Fatalf("expected 4310 ticks including release, got %d bytes", len(pcm))
	}
	energy := func(tick int) float64 {
		block := pcm[tick*bytesPerTick : (tick+15)*bytesPerTick]
		var sum float64
		for len(block) > 0 {
			v := float64(math.Float32frombits(binary.LittleEndian.Uint32(block)))
			sum += v * v
			block = block[4:]
		}
		return sum
	}
	attack, ring, tail := energy(4116), energy(end), energy(end+135)
	if !(attack > 0 && ring > 0 && tail < ring && tail < attack/100) {
		t.Fatalf("incomplete ending, energies %g, %g, %g", attack, ring, tail)
	}
}

func TestDiscoverySplice(t *testing.T) {
	// Two distinct stereo signals, with an asymmetric first read to check
	// that a skip cannot split a channel pair or move a sample boundary.
	const ticks, beat, overlap = 50, 32, 14
	original := make([]byte, ticks*bytesPerTick)
	for i := 0; i < len(original); i += 8 {
		v := float32(.48 * math.Sin(.029*float64(i/8)))
		binary.LittleEndian.PutUint32(original[i:], math.Float32bits(v))
		binary.LittleEndian.PutUint32(original[i+4:], math.Float32bits(-v))
	}
	for _, cursor := range []int{0, 3, bytesPerTick*6 + 182, (beat-overlap)*bytesPerTick - 8, (beat - overlap) * bytesPerTick, beat*bytesPerTick + 400} {
		s := newCueStream(bytes.Clone(original))
		a := make([]byte, cursor)
		if _, err := io.ReadFull(s, a); err != nil {
			t.Fatal(err)
		}
		s.skipTo(beat, overlap)
		s.skipTo(beat, overlap)
		var tail bytes.Buffer
		// Deliberately irregular callback sizes over the whole blend.
		buf := make([]byte, 1021)
		for {
			n, err := s.Read(buf)
			tail.Write(buf[:n])
			if err == io.EOF {
				break
			}
			if err != nil || n == 0 {
				t.Fatal(n, err)
			}
		}
		song := append(a, tail.Bytes()...)
		start := (cursor + 7) / 8 * 8
		jump := max(0, (beat-overlap)*bytesPerTick-start)
		if len(song) != len(original)-jump || !bytes.Equal(song[:start+8], original[:start+8]) ||
			!bytes.Equal(song[beat*bytesPerTick-jump-8:], original[beat*bytesPerTick-8:]) {
			t.Fatalf("skip at %d: discontinuous boundary", cursor)
		}
		if jump == 0 && !bytes.Equal(song, original) {
			t.Fatal("late input rewound the cue")
		}
		if jump > 0 {
			played := time.Duration(len(song)-(ticks-beat)*bytesPerTick) * time.Second / (audio.SampleRate * stereoBytes)
			if f := s.nextFrame(beat-1, played); f != beat {
				t.Fatal("beat", f)
			}
			for i := start; i < start+overlap*bytesPerTick; i += 8 {
				l := math.Float32frombits(binary.LittleEndian.Uint32(song[i:]))
				r := math.Float32frombits(binary.LittleEndian.Uint32(song[i+4:]))
				if l != -r || math.Abs(float64(l)) > 1 {
					t.Fatal("stereo", i, l, r)
				}
			}
		}
		if _, err := s.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		again, err := io.ReadAll(s)
		if err != nil || !bytes.Equal(again, original) || s.nextFrame(2, 50*time.Millisecond) != 3 {
			t.Fatal("replay must use the original take", err)
		}
	}
}

func TestCueClock(t *testing.T) {
	s := newCueStream(make([]byte, 60*bytesPerTick))
	if n := s.nextFrame(12, time.Second/2); n != 30 {
		t.Fatalf("failed to catch up after a missed frame: %d", n)
	}
	if n := s.nextFrame(30, time.Second/2-time.Second/60); n != 30 {
		t.Fatalf("ran backward: %d", n)
	}
	n := 30
	for range 22 {
		n = s.nextFrame(n, time.Second/2)
	}
	if n <= 30 {
		t.Fatal("stopped hardware stalled a film")
	}
	// Seeking during the blend must drop the remaining transition audio.
	s.skipTo(50, 14)
	if _, err := s.Seek(9*bytesPerTick, io.SeekStart); err != nil || len(s.blend) != 0 || s.advance != 0 {
		t.Fatal("scrub", err)
	}
}

func TestDiscoveryQueueWithoutMusic(t *testing.T) {
	m := MakeMusic(nil)
	m.SetMusicEnabled(false)
	m.PushSong(SongBackground1)
	defer m.Stop()
	cue := m.PushDiscovery()
	if cue != nil || len(m.songQueue) != 2 || m.songQueue[1].Choose() != SongLearnSpell {
		t.Fatal("silent discovery lost its queue slot")
	}
	if cue.SkipTo(9, 32, 14) != 18 {
		t.Fatal("silent skip")
	}
	if cue.NextFrame(29) != 30 {
		t.Fatal("silent animation froze")
	}
	m.PopSong()
	if len(m.songQueue) != 1 || m.songQueue[0].Choose() != SongBackground1 || m.Enabled {
		t.Fatal("background music or mute state lost")
	}
}

func TestDiscoveryGainAndConcurrentPlayback(t *testing.T) {
	const beat, overlap = 40, 14
	raw := make([]byte, 60*bytesPerTick)
	// Separate left and right inputs make the total power measurable.
	for i := 0; i < len(raw); i += stereoBytes {
		channel := 0
		if i >= (beat-overlap)*bytesPerTick {
			channel = 4
		}
		binary.LittleEndian.PutUint32(raw[i+channel:], math.Float32bits(.5))
	}
	s := newCueStream(raw)
	s.skipTo(beat, overlap)
	buf := make([]byte, overlap*bytesPerTick)
	if _, err := io.ReadFull(s, buf); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(buf); i += stereoBytes {
		l := math.Float32frombits(binary.LittleEndian.Uint32(buf[i:]))
		r := math.Float32frombits(binary.LittleEndian.Uint32(buf[i+4:]))
		if math.Abs(float64(l*l+r*r)-.25) > 1e-6 {
			t.Fatalf("dip or spike at sample %d", i/stereoBytes)
		}
	}
	if _, err := s.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	// Model an audio callback racing a skip or a seek on the UI thread.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			s.Read(buf[:4096])
		}
	}()
	s.skipTo(beat, overlap)
	s.nextFrame(4, 70*time.Millisecond)
	if _, err := s.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	<-done
}

func TestOutputQueue(t *testing.T) {
	// The macOS AudioQueue callback consumes 1536 stereo frames. Smaller
	// buffers pad each callback with silence and stretch the crescendo.
	if cueBuffer*audio.SampleRate < 1536*time.Second {
		t.Fatal("the source cannot fill one device callback")
	}
	s := newCueStream(nil)
	current := 0
	for frame := 0; frame < 500; frame++ {
		played := time.Second*time.Duration(frame)/60 - outputLead()
		current = s.nextFrame(current, played)
		want := max(0, frame-int((outputLead()*60+time.Second/2)/time.Second))
		if current != want {
			t.Fatalf("frame %d during playback: want %d got %d", frame, want, current)
		}
	}
}
