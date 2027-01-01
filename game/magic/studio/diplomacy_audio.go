package studio

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/music"
)

type speechPlayer interface {
	Play()
	Pause()
	Close() error
	Position() time.Duration
	SetPosition(time.Duration) error
	IsPlaying() bool
	SetVolume(float64)
}

type speechTrack struct {
	player             speechPlayer
	position, duration time.Duration
	peaks              [230]int
	running, named     bool
}

func (t *speechTrack) close() {
	if t.player != nil {
		t.player.Pause()
		t.player.Close()
	}
	*t = speechTrack{}
}

// The waveform, duration and seekable player all use the same stereo s16
// buffer. Only this take is retained, even during a tour of the full cast.
func (t *speechTrack) load(pcm []byte, named bool) {
	frames := len(pcm) / 4
	if frames == 0 {
		return
	}
	t.named = named
	t.duration = time.Duration(frames) * time.Second / audio.SampleRate
	for i := range frames {
		sample := int(int16(binary.LittleEndian.Uint16(pcm[4*i:])))
		bin := i * len(t.peaks) / frames
		t.peaks[bin] = max(t.peaks[bin], sample, -sample)
	}
	for i, peak := range t.peaks {
		t.peaks[i] = max(1, int(29*math.Sqrt(float64(peak)/32768)))
	}
	if audio.Context != nil {
		t.player = audio.Context.NewPlayerFromBytes(pcm)
	}
}

func (t *speechTrack) pause() {
	if t.running {
		t.player.Pause()
		t.running = false
	}
}

func (t *speechTrack) seek(pos time.Duration) error {
	t.pause()
	t.position = max(0, min(t.duration, pos))
	if t.player != nil && t.position < t.duration {
		return t.player.SetPosition(t.position)
	}
	return nil
}

// Use the device clock. A held frame, background suspension or delayed
// first buffer must not cut a long line short or start the next one early.
func (t *speechTrack) tick(play bool) {
	if !play {
		t.pause()
		return
	}
	if t.player == nil || t.position == t.duration && !t.running {
		return
	}
	if !t.running {
		t.player.Play()
		t.running = true
	}
	if !t.player.IsPlaying() {
		t.running = false
		t.position = t.duration
		return
	}
	t.position = min(t.player.Position(), t.duration)
}

type audienceMix struct {
	voice, music      int
	muted, duck, sync bool
}

func gameMix() audienceMix { return audienceMix{voice: 100, music: 100, duck: true} }

const (
	followNormal  music.Song = -2
	followHostile music.Song = -3
)

func (a *DiplomacyStudio) song() music.Song {
	theme := a.take.theme
	if theme == followNormal || theme == followHostile {
		return diplomacy.Theme(a.take.speaker, theme == followHostile)
	}
	return theme
}

// The score continues between lines, as it does when paging through the
// campaign's menus. Muting it or changing the voice gain never rewinds it.
func (a *DiplomacyStudio) applyMix() {
	mix := a.take.mix
	gain := float64(mix.music) / 100
	if mix.muted {
		gain = 0
	}
	if gain != a.score.GetVolume() {
		a.score.SetVolume(gain)
	}
	a.score.SetVoiceVolume(float64(mix.voice) / 100)
	if a.track.player != nil {
		a.track.player.SetVolume(a.score.GetVoiceVolume())
	}
}

func (a *DiplomacyStudio) syncScore() {
	song := a.song()
	restart := a.restartMusic
	a.restartMusic = false
	if (song == a.currentSong && !restart) || audio.Context == nil {
		return
	}
	a.musicError = false
	if a.score.GetVolume() == 0 {
		if a.currentSong != music.SongNone {
			a.score.Stop()
			a.currentSong = music.SongNone
		}
		return
	}
	a.score.Stop()
	a.reduction = 0
	a.score.SetSpeechReduction(0)
	a.currentSong = song
	if _, err := a.score.LoadSong(song); err != nil {
		a.musicError = true
		return
	}
	if _, err := a.score.LoadSoundFont(); err != nil {
		a.musicError = true
		return
	}
	a.score.PlaySong(song)
}

func (a *DiplomacyStudio) updateMix() {
	mix := a.take.mix
	a.reduction = diplomacy.SpeechReduction(a.reduction, a.track.running && mix.voice > 0 && mix.duck)
	a.score.SetSpeechReduction(a.reduction)
	a.score.Update()
}
