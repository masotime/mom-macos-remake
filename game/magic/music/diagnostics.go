package music

import (
	"log"
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
)

// Ebitengine can extrapolate Position while the output buffer isn't moving.
// Measure the samples actually requested from the synth independently. Only
// the audio reader writes these counters. No logging or audio storage there.
type signalMeter struct {
	frames atomic.Int64
	energy atomic.Uint64
}

// Fixed-point sum of squared samples since the previous check. One unit is
// well below the energy of one second of music at -100 dBFS.
const energyScale = 1 << 30

func (m *signalMeter) add(frames int, energy float64) {
	m.energy.Add(uint64(energy * energyScale))
	m.frames.Add(int64(frames))
}

type playbackLog struct {
	song      Song
	meter     *signalMeter
	lastCheck time.Time
	last      PlaybackProgress
	frames    int64
	quiet     int64
	volume    float64
	state     string
	levels    [15]string
	count     int
}

func (d *playbackLog) sample(n int64) string {
	if n == 0 {
		return "-"
	}
	energy := float64(d.meter.energy.Swap(0)) / energyScale
	power := energy / (2 * float64(n))
	if power < 1e-7 { // -70 dBFS, before the user's volume control
		d.quiet += n
	} else {
		d.quiet = 0
	}
	if power == 0 {
		return "zero"
	}
	return strconv.Itoa(int(math.Round(10 * math.Log10(power))))
}

// check runs on the existing playback worker once a second. Emit a compact
// history even for healthy playback, so a reported gap has positive evidence
// of what the game was producing. State changes and loop boundaries flush it.
func (d *playbackLog) check(now time.Time, p PlaybackProgress, playing, ready bool, volume float64) {
	elapsed := now.Sub(d.lastCheck)
	frames := d.meter.frames.Load()
	n := frames - d.frames
	d.levels[d.count] = d.sample(n)
	d.count++

	state := "active"
	switch {
	case !ready:
		state = "not-ready"
	case !playing:
		state = "paused"
	case volume == 0:
		state = "muted"
	case n == 0:
		state = "no-reads"
	case p.Total <= d.last.Total:
		state = "clock-stalled"
	case d.quiet >= 3*audio.SampleRate:
		state = "quiet"
	}

	if state != d.state || volume != d.volume || p.Loops != d.last.Loops || d.count == len(d.levels) || elapsed >= 2*time.Second {
		log.Printf("Music song=%d state=%s playing=%t ready=%t volume=%.3f pos=%v loop=%d clock=%v rendered=%d check=%v rms_dBFS=%v",
			d.song, state, playing, ready, volume, p.Position.Round(time.Millisecond), p.Loops, p.Total.Round(time.Millisecond),
			frames, elapsed.Round(time.Millisecond), d.levels[:d.count])
		d.count = 0
	}
	d.lastCheck, d.last, d.frames, d.volume, d.state = now, p, frames, volume, state
}

func (d *playbackLog) stop(position time.Duration) {
	frames := d.meter.frames.Load()
	log.Printf("Music song=%d state=stop clock=%v rendered=%d rms_dBFS=%v tail_dBFS=%s",
		d.song, position.Round(time.Millisecond), frames, d.levels[:d.count], d.sample(frames-d.frames))
}
