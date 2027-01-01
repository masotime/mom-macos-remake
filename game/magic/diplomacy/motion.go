package diplomacy

import (
	"encoding/binary"
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The original 30 fps reply gestures start and finish in repose. Each digit
// is one exposure's jaw opening, normalized to that actor's widest vowel.
// Sampled from macos/art/stage/conquest/portrait/reply.py (controls and
// address). The blink is separate so a breath never freezes closed eyes.
const replyFrames = 84

type replyGesture struct {
	blink int
	jaw   string
}

var gestures = [...]replyGesture{
	data.WizardMerlin: {47, "012234455654222233210125789852124566532134654210011234568998531223333333322245655420"},
	data.WizardRaven:  {30, "012345789864212356542234666421001233322123578987531112456543222233445666421223332210"},
	data.WizardSharee: {49, "011223345565422245789863100122345666642122233321100125789864211223455666421245655420"},
	data.WizardLoPan:  {39, "012234566654211233210013565422358987421000112233322123456542234666554445689986432100"},
	data.WizardJafar:  {31, "035789987644455654211134666421001122233457898753212233332222356654211245655543322110"},
	data.WizardOberic: {62, "012234455666653222233322110013689875311122345565443212356664210012345654222233332210"},
	data.WizardRjak:   {34, "012345667889999875432223456665431000134565443212468998876544332222345678999764211000"},
	data.WizardSssra:  {37, "000111112223334565421223345679997542000011123456665543222233332221234689986421123320"},
	data.WizardTauron: {42, "001123578987532124565321134666421222333210002356664323478987531112456542123566665420"},
	data.WizardFreya:  {31, "023556554333222346665321223321001257898521123456543212233445666653223478986432211100"},
	data.WizardHorus:  {62, "001123467898532234565421112234556653100123332212345666666653200011234568999876654210"},
	data.WizardAriel:  {64, "024565432223566654321222333211001368985322456543212223456665431000134565422223332210"},
	data.WizardTlaloc: {41, "024566665322245789864211234565421223332100011234455666643111245654322358987643221000"},
	data.WizardKali:   {44, "012344555565421124566532122233322235899754200013456665432124565433322223566654322110"},
}

func (g replyGesture) rest(i int) bool {
	if i == replyFrames-1 {
		return true
	}
	return i > 0 && (i <= g.blink-6 || i >= g.blink+6) &&
		g.jaw[i] <= '1' && g.jaw[i] <= g.jaw[i-1] && g.jaw[i] <= g.jaw[i+1]
}

// Read one channel of the decoded, dual-mono s16 speech. A 50 ms window
// smooths individual wave cycles. Scale from this recording before any
// volume changes, so the same gesture survives a change of mix.
func speechEnvelope(pcm []byte) []float64 {
	const stride = audio.SampleRate / 60 * 4
	levels := make([]float64, 0, (len(pcm)+stride-1)/stride)
	var total, peak float64
	for i := 0; i < len(pcm); i += stride {
		var power int64
		for j := i; j+3 < min(i+stride, len(pcm)); j += 4 {
			v := int64(int16(binary.LittleEndian.Uint16(pcm[j:])))
			power += v * v
		}
		total += float64(power)
		levels = append(levels, math.Sqrt(float64(power)))
	}
	var prev float64
	for i, v := range levels {
		next := 0.0
		if i+1 < len(levels) {
			next = levels[i+1]
		}
		levels[i] = (prev + v + next) / 3
		peak = max(peak, levels[i])
		prev = v
	}
	if peak > 0 {
		scale := min(2.5*math.Sqrt(total/float64(len(levels))), .88*peak)
		for i, v := range levels {
			levels[i] = math.Sqrt(max(0, min(1, v/scale-.026)))
		}
	}
	return levels
}

// replyMotion is a seekable exposure per 60 Hz audio tick. Keep only this
// small table after decoding. A nil table selects the original silent gesture.
type replyMotion []uint8

// A page without speech keeps its original animation. A finished recording
// stays at rest until the page changes, even for a very short voice line.
type playback struct {
	frames replyMotion
	tick   uint64
}

func (p playback) exposure() int {
	if len(p.frames) == 0 {
		return replyFrames - 1
	}
	// The last pose is a rest. Keep it on screen without a head jump.
	return int(p.frames[min(p.tick, uint64(len(p.frames)-1))])
}

// The standard edition has different sprites and cadence for each wizard.
// Loop those at their original rate. Use the listening portrait at a held
// breath or after playback, including when a line ends before the first loop.
func (p playback) sprite(count int) int {
	if count <= 0 || p.tick >= uint64(len(p.frames)) {
		return -1
	}
	i := int(p.tick)
	if p.frames[max(0, i-2)] == p.frames[min(len(p.frames)-1, i+2)] {
		return -1
	}
	return i / 7 % count
}

// Match the shape of the speech to the existing performance. Traverse the
// reel in order, wrapping at its closed-mouth seam. An exposure normally
// occupies two ticks. Allow one to three to align stresses, and longer
// stillness only at an open-eyed rest during a pause.
func planReply(actor data.WizardBase, pcm []byte) replyMotion {
	if actor < 0 || int(actor) >= len(gestures) || len(pcm) == 0 {
		return nil
	}
	g := gestures[actor]
	levels := speechEnvelope(pcm)
	const (
		changeSpeed = .12
		partial     = .6 // prefer the full gesture but allow a short utterance
		quiet       = .08
		moveInPause = .5
	)
	// cost[t][f] is the best fit ending on frame f after t ticks. Only
	// the previous three rows are needed. Save durations to retrace it.
	var cost [4][replyFrames]float64
	var rest [replyFrames]bool
	for f := range replyFrames {
		rest[f] = g.rest(f)
		cost[0][f] = math.Inf(1)
		if rest[f] {
			cost[0][f] = partial
		}
	}
	cost[0][replyFrames-1] = 0
	span := make([][replyFrames]uint8, len(levels))
	for i, level := range levels {
		for f := range replyFrames {
			open := float64(g.jaw[f]-'0') / 9
			best, duration := math.Inf(1), 0
			if rest[f] && level <= quiet {
				best = cost[i%4][f] // keep resting
			}
			prev := (f + replyFrames - 1) % replyFrames
			var errorSum float64
			for n := 1; n <= min(3, i+1); n++ {
				target := levels[i+1-n]
				delta := target - open
				errorSum += delta * delta
				if target <= quiet {
					// A slightly better match on the next vowel shouldn't
					// send the actor through another syllable in a gap.
					errorSum += moveInPause
				}
				c := cost[(i+1-n)%4][prev] + errorSum
				if n != 2 {
					c += changeSpeed
				}
				if c < best {
					best, duration = c, n
				}
			}
			cost[(i+1)%4][f] = best
			span[i][f] = uint8(duration)
		}
	}
	// Finish at a rest even if the sample was cut off mid-word.
	last := cost[len(levels)%4]
	frame := replyFrames - 1
	best := last[frame]
	for f, c := range last {
		if rest[f] && c+partial < best {
			best, frame = c+partial, f
		}
	}
	path := make(replyMotion, len(levels))
	if math.IsInf(best, 1) {
		return path // too short to reach another rest
	}
	for i := len(path); i > 0; {
		n := int(span[i-1][frame])
		for range max(1, n) {
			i--
			path[i] = uint8(frame)
		}
		if n > 0 {
			frame = (frame + replyFrames - 1) % replyFrames
		}
	}
	return path
}
