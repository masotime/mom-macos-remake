package intro

import (
	"encoding/binary"
	"fmt"
	"math"
)

// The scream, three flybys and explosion are a single recording. Moving
// the whole take to match the final chord puts the scream 41 frames late.
// Instead bridge the two gaps with the same sound's quiet wind. All the
// passages play at their recorded rate. Offsets are pictures into the take.
func finale(pcm []byte) ([]byte, error) {
	const stride = 4 * samplesPerPicture // signed 16-bit stereo
	if len(pcm) < 220*stride {
		return nil, fmt.Errorf("short closing effect")
	}
	out := make([]byte, len(pcm)+41*stride)
	// At each splice, dissolve from the current passage to a new one.
	// In particular, entering the wind at picture 150 avoids repeating
	// either the voice or the noise of the first pass.
	cursor, delay := 0, 0
	for _, cut := range []struct{ from, until, shift int }{
		{124, 132, -26}, // voice and first pass into wind
		{144, 152, 22},  // second pass
		{191, 197, 41},  // final rush and impact
	} {
		start, end, next := cut.from*stride, cut.until*stride, cut.shift*stride
		copy(out[cursor:start], pcm[cursor-delay:start-delay])
		for i := start; i < end; i += 4 {
			w := smooth(float64(i-start) / float64(end-start-4))
			for j := i; j < i+4; j += 2 {
				a := int16(binary.LittleEndian.Uint16(pcm[j-delay:]))
				b := int16(binary.LittleEndian.Uint16(pcm[j-next:]))
				v := (1-w)*float64(a) + w*float64(b)
				binary.LittleEndian.PutUint16(out[j:], uint16(int16(math.Round(v))))
			}
		}
		cursor, delay = end, next
	}
	copy(out[cursor:], pcm[cursor-delay:])
	return out, nil
}
