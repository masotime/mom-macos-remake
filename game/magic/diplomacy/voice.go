package diplomacy

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

// Banks are optional. Only the current speaker's directory and current
// compressed recording are read. No network or speech service is involved.
type voiceBank struct {
	fs.FS
	io.Closer
}

func openVoiceBank(base fs.FS, actor data.WizardBase) *voiceBank {
	if actor < data.WizardMerlin || actor > data.WizardKali {
		return nil
	}
	name := fmt.Sprintf("%02d.zip", actor)
	if dir := os.Getenv("MOM_VOICES"); dir != "" {
		base = os.DirFS(dir)
	} else {
		name = "WizardVoices/" + name
	}
	if base == nil {
		return nil
	}
	file, err := base.Open(name)
	if err != nil {
		return nil
	}
	reader, ok := file.(io.ReaderAt)
	info, err := file.Stat()
	if !ok || err != nil || info.Size() <= 0 || info.Size() > 512<<20 {
		file.Close()
		return nil
	}
	bank, err := zip.NewReader(reader, info.Size())
	if err != nil {
		file.Close()
		return nil
	}
	return &voiceBank{bank, file}
}

func stockName(name string) data.WizardBase {
	name = strings.ReplaceAll(strings.TrimSpace(name), "’", "'")
	for _, slot := range setup.DefaultWizardSlots() {
		if slot.Name != "Custom" && strings.EqualFold(slot.Name, name) {
			return slot.Base
		}
	}
	return -1
}

func (b *voiceBank) read(cue string) []byte {
	const maxCompressed = 2 << 20
	f, err := b.Open(cue + ".ogg")
	if err != nil {
		return nil
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxCompressed+1))
	if err != nil || len(raw) > maxCompressed {
		return nil
	}
	return raw
}

func decodeSpeech(raw []byte) (pcm []byte) {
	// Damaged optional media must not take the game down with the decoder.
	defer func() {
		if recover() != nil {
			pcm = nil
		}
	}()
	stream, err := vorbis.DecodeWithoutResampling(bytes.NewReader(raw))
	if err != nil || stream.SampleRate() != audio.SampleRate {
		return nil
	}
	const limit = audio.SampleRate * 4 * 30 // stereo 16-bit, at most 30 seconds
	pcm, err = io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil || len(pcm) > limit || len(pcm)%4 != 0 {
		return nil
	}
	return pcm
}

type voicePlayer interface {
	SetVolume(float64)
	Play()
	IsPlaying() bool
	Pause()
	Close() error
}

type audienceVoice struct {
	bank         *voiceBank
	listener     data.WizardBase
	namedSpeaker bool
	score        *music.Music
	reduction    float64
	pending      <-chan []byte
	playing      voicePlayer
	makePlayer   func([]byte) voicePlayer
}

func newAudienceVoice(base fs.FS, actor data.WizardBase, names dialogue.Context, score *music.Music) *audienceVoice {
	v := &audienceVoice{score: score, listener: stockName(names.Player), namedSpeaker: stockName(names.Speaker) == actor}
	if audio.Context != nil && v.volume() > 0 {
		v.bank = openVoiceBank(base, actor)
		v.makePlayer = func(pcm []byte) voicePlayer { return audio.Context.NewPlayerFromBytes(pcm) }
	}
	return v
}

func (v *audienceVoice) volume() float64 {
	if v.score == nil {
		return 1
	}
	return v.score.GetVoiceVolume()
}

func (v *audienceVoice) stop() {
	v.pending = nil
	if v.playing != nil {
		v.playing.Pause()
		v.playing.Close()
		v.playing = nil
	}
}

func (v *audienceVoice) close() {
	v.stop()
	if v.bank != nil {
		v.bank.Close()
		v.bank = nil
	}
	if v.score != nil && v.reduction != 0 {
		v.score.SetSpeechReduction(0)
		v.reduction = 0
	}
}

// Never use an entered player name as a filename. If a named take is absent
// the unsuffixed one has been written to work for an arbitrary addressee.
func (v *audienceVoice) recording(line dialogue.Line) []byte {
	if (line.NamesSpeaker && !v.namedSpeaker) || v.volume() == 0 {
		return nil
	}
	raw, _ := v.bank.take(line, v.listener)
	return raw
}

func (b *voiceBank) take(line dialogue.Line, listener data.WizardBase) ([]byte, bool) {
	if b == nil || line.Cue == "" {
		return nil, false
	}
	if line.AddressesPlayer && listener >= 0 {
		if raw := b.read(fmt.Sprintf("%s-%02d", line.Cue, listener)); len(raw) > 0 {
			return raw, true
		}
	}
	return b.read(line.Cue), false
}

func (v *audienceVoice) say(line dialogue.Line) {
	v.stop()
	raw := v.recording(line)
	if len(raw) == 0 {
		return
	}
	// The worker only owns a copy of this page's bytes. Replacing its
	// buffered result channel cancels playback even if a click races decode.
	ready := make(chan []byte, 1)
	v.pending = ready
	go func() { ready <- decodeSpeech(raw) }()
}

func (v *audienceVoice) update() {
	select {
	case pcm := <-v.pending:
		v.pending = nil
		if gain := v.volume(); gain > 0 && len(pcm) > 0 {
			v.playing = v.makePlayer(pcm)
			v.playing.SetVolume(gain)
			v.playing.Play()
		}
	default:
	}
	if v.playing != nil && !v.playing.IsPlaying() {
		v.stop()
	}
	if v.score == nil {
		return
	}
	if next := SpeechReduction(v.reduction, v.playing != nil); next != v.reduction {
		v.reduction = next
		v.score.SetSpeechReduction(next)
	}
}

// SpeechReduction is the audience mix at 60 ticks/sec. Ease down over
// five ticks and recover over twenty, including after a pause or mute.
func SpeechReduction(current float64, speaking bool) float64 {
	const depth = 0.58
	if speaking {
		return min(depth, current+depth/5)
	}
	return max(0, current-depth/20)
}
