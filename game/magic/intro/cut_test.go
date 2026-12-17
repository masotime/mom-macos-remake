package intro

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestLiveOpeningPreparation(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to check live opening sounds")
	}
	cache := lbx.MakeLbxCache(os.DirFS(dir))
	if !matchCut(cache.Base) {
		t.Skip("other editions keep their own live sound cues")
	}
	fx, err := cache.GetLbxFile("soundfx.lbx")
	if err != nil {
		t.Fatal(err)
	}
	takes := prepareTakes(fx, t.Context().Done())
	for at := range sounds {
		load := takes[at]
		take, err := load()
		if err != nil || take.start != at.picture()*samplesPerPicture || len(take.pcm) == 0 {
			t.Fatalf("bad live take at %+v: %v", at, err)
		}
		if again, err := load(); err != nil || &take.pcm[0] != &again.pcm[0] {
			t.Fatalf("redecoded %+v at playback", at)
		}
	}
	closing, _ := takes[cue{SceneEvilScream, 2}]()
	original, err := audio.SoundPCM(fx, 3)
	if err != nil {
		t.Fatal(err)
	}
	const stride = 4 * samplesPerPicture
	if closing.start != 1828*samplesPerPicture || len(closing.pcm) != len(original)+41*stride ||
		!bytes.Equal(closing.pcm[215*stride:], original[174*stride:]) {
		t.Fatal("live closing impact missed the final chord")
	}
}

func TestEditAndRestorationClock(t *testing.T) {
	// The long hold at the top and the music release at the end must not
	// consume additional archive frames, even with no movie decoder.
	frames := make(chan frame, 330)
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for scene, start := range [...]int{0, 194, 357, 616, 719, 849, 1024, 1149, 1314, 1481, 1662, 1818, 1883} {
		s := cut.Shots[scene]
		if s.Start != start {
			t.Errorf("scene %d at %d, want %d", scene, s.Start, start)
		}
		for i := range s.Exposures {
			frames <- frame{scene: Scene(scene), index: i, count: len(s.Exposures), picture: pixels, restored: true}
		}
	}
	close(frames)
	m := &Intro{frames: frames, cancel: func() {}, AnimationSpeed: DefaultAnimationSpeed,
		Muted: true, timed: true, MaxScene: SceneFinale + 1}
	defer m.Close()
	checks := map[int]float32{
		0: 0, 42: .5, 84: 1, 174: .5, 191: 0, 194: 0, 275: 1, 350: 0,
		357: 0, 396: .5, 435: 1, 613: 0, 616: 1, 2058: 1, 2117: .5, 2154: 0,
	}
	for n, want := range cut.timeline {
		for range ticksPerPicture {
			if m.Update() != IntroStateRunning || m.CurrentIndex != want.index || m.CurrentScene != want.scene {
				t.Fatalf("lost sync at picture %d, expected %+v", n, want)
			}
			if alpha, ok := checks[n]; ok && m.brightness() != alpha {
				t.Errorf("at picture %d got opacity %f, want %f", n, m.brightness(), alpha)
			}
		}
	}
	if m.Update() != IntroStateDone || m.FramesShown != 330 || m.Restored != 330 || m.Pictures != 0 {
		t.Fatal("wrong duration of restored cut")
	}
}

func TestFinaleOnlyExtendsWind(t *testing.T) {
	if _, err := finale(nil); err == nil {
		t.Fatal("accepted truncated effect")
	}
	const stride = samplesPerPicture * 4
	pcm := make([]byte, 220*stride)
	for i := range len(pcm) / 4 {
		v := int16(17321 * math.Sin(float64(i)*2*math.Pi*247/audio.SampleRate))
		binary.LittleEndian.PutUint16(pcm[4*i:], uint16(v))
		binary.LittleEndian.PutUint16(pcm[4*i+2:], uint16(-v))
	}
	got, err := finale(pcm)
	if err != nil || len(got) != 261*stride {
		t.Fatalf("wrong finale length %d (%v)", len(got), err)
	}
	for _, part := range [][3]int{{0, 124, 0}, {158, 170, -26}, {130, 169, 22}, {156, 220, 41}} {
		lo, hi, delay := part[0]*stride, part[1]*stride, part[2]*stride
		if !bytes.Equal(got[lo+delay:hi+delay], pcm[lo:hi]) {
			t.Fatalf("altered protected passage %v", part)
		}
	}
	for _, part := range [][2]int{{115, 153}, {173, 213}} {
		edges := 0
		var last int16
		for i := part[0] * stride; i < part[1]*stride; i += 4 {
			a := int16(binary.LittleEndian.Uint16(got[i:]))
			b := int16(binary.LittleEndian.Uint16(got[i+2:]))
			if a != -b {
				t.Fatalf("lost stereo pairing at sample %d", i/4)
			}
			if last < 0 && a >= 0 {
				edges++
			}
			last = a
		}
		want := float64(part[1]-part[0]) * 247 / pictureFPS
		if math.Abs(float64(edges)-want) > 2 {
			t.Errorf("pitch drift across %v, got %d cycles, expected %.1f", part, edges, want)
		}
	}
}
