package music

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
)

func TestMusicDiagnostics(t *testing.T) {
	var output bytes.Buffer
	original := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(original)

	now := time.Unix(0, 0)
	d := playbackLog{song: SongBackground3, meter: &signalMeter{}, lastCheck: now}
	var p PlaybackProgress
	tick := func(frames int, rms float64, advance bool, volume float64, want string) {
		t.Helper()
		now = now.Add(time.Second)
		d.meter.add(frames, 2*float64(frames)*rms*rms)
		if advance {
			p.Total += time.Second
		}
		d.check(now, p, true, true, volume)
		if d.state != want {
			t.Fatalf("at %v state = %s, want %s", p.Total, d.state, want)
		}
	}
	const rate = audio.SampleRate
	tick(rate, 0.1, true, 1, "active")
	// Ebitengine can still advance its clock while nothing calls Read.
	for range 12 {
		tick(0, 0, true, 1, "no-reads")
	}
	tick(rate, 0.1, true, 1, "active")
	tick(rate, 0.1, false, 1, "clock-stalled")
	tick(rate, 0.1, true, 0, "muted")
	// An ordinary musical rest, then a sustained loss of signal.
	tick(rate, 0, true, 1, "active")
	tick(rate, 0, true, 1, "active")
	tick(rate, 0.01, true, 1, "active")
	tick(rate, 0, true, 1, "active")
	tick(rate, 0, true, 1, "active")
	for range 10 {
		tick(rate, 0.0001, true, 1, "quiet")
	}
	tick(rate, 0.01, true, 1, "active")

	for _, want := range []string{
		"song=101 state=active", "rms_dBFS=[-20]", "rms_dBFS=[-]",
		"state=clock-stalled", "state=muted", "rms_dBFS=[zero]",
		"state=quiet", "rms_dBFS=[zero -40 zero zero -80]",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("missing %q in log\n%s", want, output.String())
		}
	}
	if strings.Count(output.String(), "state=no-reads") != 1 || strings.Count(output.String(), "state=quiet") != 1 {
		t.Fatal("a sustained gap should not log every second")
	}
}

func TestMusicLogCadence(t *testing.T) {
	var output bytes.Buffer
	original := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(original)

	d := playbackLog{song: SongBackground2, meter: &signalMeter{}}
	advance := func(delta time.Duration, loops int64, playing, ready bool, want string) {
		t.Helper()
		output.Reset()
		d.meter.add(audio.SampleRate, 10)
		d.check(d.lastCheck.Add(delta), PlaybackProgress{Total: d.last.Total + time.Second, Loops: loops}, playing, ready, 1)
		if want == "" && output.Len() != 0 || !strings.Contains(output.String(), want) {
			t.Fatalf("got %q, expected %q", output.String(), want)
		}
	}
	advance(time.Second, 0, true, true, "state=active")
	for range len(d.levels) - 1 {
		advance(time.Second, 0, true, true, "")
	}
	advance(time.Second, 0, true, true, "state=active")
	advance(time.Second, 1, true, true, "loop=1")
	advance(12*time.Second, 1, true, true, "check=12s")
	advance(time.Second, 1, false, true, "state=paused")
	advance(time.Second, 1, false, false, "state=not-ready")
	advance(time.Second, 1, true, true, "state=active")
	advance(time.Second, 1, true, true, "")
	d.meter.add(audio.SampleRate/10, 0)
	d.stop(d.last.Total)
	if !strings.Contains(output.String(), "state=stop") || !strings.Contains(output.String(), "rms_dBFS=[-39] tail_dBFS=zero") {
		t.Fatalf("lost tail of last history window on stop: %s", output.String())
	}
}
