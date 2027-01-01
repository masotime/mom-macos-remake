package diplomacy

import (
	"encoding/binary"
	"slices"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
)

// Synthetic dual-mono samples with two runs of speech separated by a breath.
func testPhrases() []byte {
	const samples = audio.SampleRate / 60
	pcm := make([]byte, 420*samples*4)
	for tick := range 420 {
		if tick < 6 || (tick >= 120 && tick < 156) || tick >= 410 {
			continue
		}
		level := []uint16{4000, 10000, 2400, 750}[tick/5%4]
		for i := range samples {
			j := 4 * (tick*samples + i)
			binary.LittleEndian.PutUint16(pcm[j:], level)
			binary.LittleEndian.PutUint16(pcm[j+2:], level)
		}
	}
	return pcm
}

func TestVoicedReplyTiming(t *testing.T) {
	pcm := testPhrases()
	reel := cinema.Reply.Timeline()
	if reel.Count != replyFrames || len(gestures) != int(data.WizardKali)+1 {
		t.Fatal("mouth cues need to match the cast and reply reels")
	}
	for actor := data.WizardMerlin; actor <= data.WizardKali; actor++ {
		g := gestures[actor]
		if len(g.jaw) != reel.Count || g.jaw[0] != '0' || g.jaw[reel.Count-1] != '0' {
			t.Fatal("invalid jaw cues", actor)
		}
		frames := planReply(actor, pcm)
		if len(frames) != 420 || !g.rest(int(frames[len(frames)-1])) {
			t.Fatal("missing final rest", actor)
		}
		for i, f := range frames {
			if int(f) >= reel.Count || (i > 0 && f != frames[i-1] && int(f) != (int(frames[i-1])+1)%reel.Count) {
				t.Fatalf("%v skipped an exposure at %d", actor, i)
			}
		}
		s := speaker{speech: playback{frames: frames}}
		s.answer(10)
		for i := 132; i < 144; i++ {
			s.speech.tick = uint64(i)
			if !g.rest(reel.Index(s.tick(300))) || s.speech.sprite(25) != -1 {
				t.Fatalf("%v talking or holding a blink during the breath at %d", actor, i)
			}
		}
		// Include the last word after the old 2.8 second limit, then seek
		// backwards and repeat. A wall clock or page counter would be wrong.
		for _, start := range []int{360, 180, 12, 360} {
			var openings, sprites []int
			for i := start; i < start+48; i++ {
				s.speech.tick = uint64(i)
				pose := reel.Index(s.tick(1 << 32))
				if pose != int(frames[i]) {
					t.Fatal("wrong playhead", actor, i)
				}
				openings = append(openings, int(g.jaw[pose]-'0'))
				sprites = append(sprites, s.speech.sprite(25))
			}
			if slices.Max(openings)-slices.Min(openings) < 3 || slices.Max(sprites) == slices.Min(sprites) {
				t.Fatal("frozen speech", actor, start)
			}
		}
		s.speech.tick = 1 << 42
		if reel.Index(s.tick(0)) != int(frames[len(frames)-1]) || s.speech.sprite(26) != -1 {
			t.Fatal("failed to settle after playback", actor)
		}
	}
}

func TestReplyFollowsPlayer(t *testing.T) {
	pcm := testPhrases()
	p := &fakeVoice{}
	v := audienceVoice{makePlayer: func([]byte) voicePlayer { return p }}
	defer v.close()
	queue := func(raw []byte) {
		ch := make(chan recordedReply, 1)
		ch <- recordedReply{raw, planReply(data.WizardMerlin, raw)}
		v.pending = ch
		v.update()
	}
	queue(pcm)
	for _, tick := range []int{0, 18, 240, 240, 372} {
		p.position = time.Duration(tick) * time.Second / 60
		for range 30 {
			v.update()
			if v.motion.tick != uint64(tick) || v.motion.exposure() != int(v.motion.frames[tick]) {
				t.Fatal("position advanced without the player", tick)
			}
		}
	}
	v.say(dialogue.Line{})
	if !p.closed || len(v.motion.frames) != 0 {
		t.Fatal("silent page retained speech")
	}
	queue(pcm[:audio.SampleRate*4])
	p.playing = false
	v.update()
	if len(v.motion.frames) != 60 || v.motion.tick != 60 || !gestures[0].rest(v.motion.exposure()) {
		t.Fatal("speech ended before the silent gesture")
	}
}

func TestSilentSpeech(t *testing.T) {
	if planReply(0, nil) != nil || planReply(-1, []byte{0, 0, 0, 0}) != nil {
		t.Fatal("invalid speech overrode the original gesture")
	}
	for _, size := range []int{4, 4*audio.SampleRate + 4} {
		frames := planReply(data.WizardMerlin, make([]byte, size))
		if len(frames) != (size/4*60+audio.SampleRate-1)/audio.SampleRate ||
			slices.Min(frames) != slices.Max(frames) || !gestures[0].rest(int(frames[0])) {
			t.Fatal("motion on silent samples", size)
		}
	}
}

// Run on the installed banks in TestLocalWizardVoices. Check the audio
// independently of the computed poses so that a long quiet tail is allowed.
func checkRecordedMotion(t *testing.T, actor data.WizardBase, cue string, take recordedReply) {
	t.Helper()
	frames := take.motion
	samples := len(take.pcm) / 4
	if len(frames) != (samples*60+audio.SampleRate-1)/audio.SampleRate || len(frames) == 0 {
		t.Fatalf("%s has %d samples and %d motion ticks", cue, samples, len(frames))
	}
	if !gestures[actor].rest(int(frames[len(frames)-1])) {
		t.Errorf("%s ended mid-gesture", cue)
	}
	// In the old player the last frame held from 2.8s until the end.
	// Test every later burst of speech rather than just the first wrap.
	held := 0
	for i, level := range speechEnvelope(take.pcm) {
		if level > .12 && i > 0 && frames[i] == frames[i-1] {
			held++
			if held >= 4 {
				t.Fatalf("%s held frame %d during speech at tick %d", cue, frames[i], i)
			}
		} else {
			held = 0
		}
	}
}
