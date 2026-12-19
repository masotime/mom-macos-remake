package studio

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
)

const frameBytes = 8 * audio.SampleRate / 60

type score struct {
	music    *music.Music
	cues     map[music.Song][]byte
	complete map[music.Song]bool
	last     sample
}

type sample struct {
	file  string
	index int
	pcm   []byte
}

// Measuring and playing a sound use the same decoded stereo sample.
// Retain only the most recent one as the player browses.
func (s *Stage) effectSound(file string, index int) ([]byte, error) {
	if last := s.sound.last; last.pcm != nil && last.file == file && last.index == index {
		return last.pcm, nil
	}
	lb, err := s.cache.GetLbxFile(file)
	if err != nil {
		return nil, err
	}
	pcm, err := audio.SoundPCM(lb, index)
	if err == nil {
		s.sound.last = sample{file, index, pcm}
	}
	return pcm, err
}

// Keep the whole cue. A ward can ring for over four seconds.
// Keep the visual take available when the local audio files are absent.
func (s *Stage) effectEnd(index, start int) int {
	if index < 0 || s.cache == nil || s.cache.Base == nil {
		return 0
	}
	pcm, err := s.effectSound(audio.SoundLbxPath, index)
	if err != nil {
		return 0
	}
	const pcmBytesPerTick = 4 * audio.SampleRate / 60 // stereo s16
	return start + (len(pcm)+pcmBytesPerTick-1)/pcmBytesPerTick
}

// Keep the short loop responsive. Synthesize the release and the later
// bars only if someone asks to hear the entire cue.
func (s *Stage) cue() ([]byte, error) {
	song := music.SongLearnSpell
	if s.take.Scene == TownMagic {
		song = game.TownSong(s.townCast.spell)
	} else if s.take.Scene == Outpost {
		song = music.SongNewOutpost
	} else if s.take.Scene == Summoning {
		tier, _ := s.summoningTier(s.take.Guest)
		song = summon.Score(tier)
	} else if s.take.Scene == Mastery {
		switch s.take.Sequence {
		case Invocation:
			song = music.SongSpellOfMastery
		case Victory:
			song = music.SongYouWin
		case Defeat:
			song = music.SongYouLose
		}
	} else if s.take.Scene == Banishment {
		song = banish.Score(s.take.Duel.HumanLoss)
	}
	if s.sound.music == nil {
		s.sound.music = music.MakeMusic(s.cache)
		s.sound.cues = make(map[music.Song][]byte)
		s.sound.complete = make(map[music.Song]bool)
	}
	buf := s.sound.cues[song]
	if len(buf) < s.length*frameBytes || (s.take.FullMusic && !s.sound.complete[song]) {
		ticks := max(s.length, 420)
		if s.take.FullMusic {
			ticks = 0
		}
		var err error
		buf, err = s.sound.music.RenderCue(song, ticks)
		if err != nil {
			return nil, err
		}
		s.sound.cues[song] = buf
		s.sound.complete[song] = s.take.FullMusic
	}
	return buf, nil
}

func (s *Stage) musicClip() ([]byte, error) {
	buf, err := s.cue()
	if err != nil {
		return nil, err
	}
	count := s.length * frameBytes
	// After the last image the live game has a naming prompt or an
	// interactive page. Soften the loop boundary in a finite preview.
	out := make([]byte, count)
	copy(out, buf)
	const fade = frameBytes * 9
	for i := max(0, count-fade); i < count; i += 4 {
		x := math.Float32frombits(binary.LittleEndian.Uint32(out[i:]))
		binary.LittleEndian.PutUint32(out[i:], math.Float32bits(x*float32(count-i)/fade))
	}
	return out, nil
}

// Soundtrack returns interleaved stereo f32 at 44.1 kHz, one sample-accurate
// buffer for the complete take. A silent action returns nil.
func (s *Stage) Soundtrack() ([]byte, error) {
	t := s.take
	switch t.Scene {
	case TownMagic:
		out, err := s.musicClip()
		if err == nil {
			err = s.mix(out, audio.SoundLbxPath, s.townCast.spell.Sound, cityview.TownSpellCue, false)
		}
		return out, err
	case Discovery, Outpost, Mastery, Summoning:
		return s.musicClip()
	case Banishment:
		out, err := s.musicClip()
		if sound := t.Duel.Scream(); err == nil && sound >= 0 {
			err = s.mix(out, audio.SoundLbxPath, sound, banish.Strike, false)
		}
		return out, err
	}
	if s.cache == nil || s.cache.Base == nil {
		return nil, nil
	}
	if t.Preview.Scope == combat.Persistent {
		return nil, nil
	}
	if t.Preview.Name != "" {
		return s.effectClip()
	}
	name := audio.SoundLbxPath
	var index, start int
	switch t.View.Motion {
	case combat.Walk:
		index = t.Actor.MovementSound.LbxIndex()
	case combat.Strike:
		name, index, start = "cmbtsnd.lbx", t.Actor.AttackSound.LbxIndex(), 9
	case combat.Guard:
		name, index, start = "cmbtsnd.lbx", t.Target.AttackSound.LbxIndex(), 9
	case combat.Shoot:
		index, start = t.Actor.Missile.SoundIndex(), combat.RangedRelease
	default:
		return nil, nil
	}
	if index < 0 {
		return nil, nil
	}
	out := make([]byte, s.length*frameBytes)
	return out, s.mix(out, name, index, start, t.View.Motion == combat.Walk)
}

func (s *Stage) effectClip() ([]byte, error) {
	t := s.take
	out := make([]byte, s.length*frameBytes)
	for i, start := range t.Preview.SoundTicks() {
		name := audio.SoundLbxPath
		var index int
		switch {
		case t.Preview.Scope == combat.Technique:
			if strings.HasPrefix(t.Preview.Name, "Vortex ") {
				index = combat.LightningBoltSound
			} else {
				name, index = "cmbtsnd.lbx", t.Actor.AttackSound.LbxIndex()
			}
		case i > 0:
			index = combat.LightningBoltSound
		default:
			var ok bool
			index, ok = t.Preview.SpellSound(s.spells)
			if !ok {
				return nil, fmt.Errorf("missing cue for %s", t.Preview.Name)
			}
			if index > 230 {
				name, index = audio.NewSoundLbxPath, 256-index
			}
		}
		if index < 0 {
			continue
		}
		if err := s.mix(out, name, index, start, false); err != nil {
			return nil, fmt.Errorf("%s (%s %d): %w", t.Preview.Name, name, index, err)
		}
	}
	return out, nil
}

// Add a stereo s16 sample at an exact tick. Consecutive bolts can ring
// together, as they do on the battlefield. Limit the sum, never wrap it.
func (s *Stage) mix(out []byte, name string, index, start int, loop bool) error {
	pcm, err := s.effectSound(name, index)
	if err != nil || len(pcm) < 4 {
		return err
	}
	gain := float32(1. / 32768)
	if s.take.Scene == Banishment {
		gain *= banish.VoiceGain
	}
	for i := start * frameBytes; i < len(out); i += 4 {
		offset := (i - start*frameBytes) / 2
		if offset >= len(pcm) && !loop {
			break
		}
		sample := int16(binary.LittleEndian.Uint16(pcm[offset%len(pcm):]))
		prev := math.Float32frombits(binary.LittleEndian.Uint32(out[i:]))
		x := max(-1, min(1, prev+float32(sample)*gain))
		binary.LittleEndian.PutUint32(out[i:], math.Float32bits(x))
	}
	return nil
}

type monitor struct {
	player *music.CuePlayer
	err    error
}

func (a *App) score() *music.CuePlayer {
	take := a.stage.take
	if (take.Scene != Discovery && take.Scene != TownMagic && !take.rangedAttack()) || !a.audible || a.divisor != 1 || a.sound.err != nil {
		return nil
	}
	return a.sound.player
}

func (m *monitor) close() {
	if m.player != nil {
		m.player.Close()
		m.player = nil
	}
	m.err = nil
}

func (m *monitor) sync(s *Stage, tick int, active bool) {
	if audio.Context == nil {
		return
	}
	if !active {
		if m.player != nil {
			m.player.Pause()
		}
		return
	}
	if m.player == nil {
		buf, err := s.Soundtrack()
		m.err = err
		if err != nil || len(buf) == 0 {
			return
		}
		m.player, m.err = music.NewCuePlayer(buf)
		if m.err != nil {
			return
		}
		m.player.SetVolume(.55)
	}
	m.player.Pause()
	m.err = m.player.SetPosition(time.Duration(tick) * time.Second / 60)
	if m.err == nil {
		m.player.Play()
	}
}
