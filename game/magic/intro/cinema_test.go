package intro

import (
	"context"
	"encoding/binary"
	"image"
	"math"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type sampleMovie struct {
	fail    int
	stopped chan struct{}
}

func (m sampleMovie) read(pix []byte, i int) bool {
	if m.fail == i {
		return false
	}
	binary.LittleEndian.PutUint32(pix, uint32(i))
	return true
}

func (m sampleMovie) close() {
	close(m.stopped)
}

func TestFirstDrawAndPacing(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 1)
	display := ebiten.NewImage(2, 1)
	defer display.Deallocate()
	muted := &music.Music{}
	now := time.Unix(123, 0)
	makePlayer := func() *Intro {
		frames := make(chan frame, 12)
		for i := range cap(frames) {
			frames <- frame{index: i / picturesPerExposure, count: 15, picture: image.NewRGBA(bounds), rendered: true}
		}
		close(frames)
		player := &Intro{frames: frames, cancel: func() {}, AnimationSpeed: DefaultAnimationSpeed, rendered: true}
		t.Cleanup(player.Close)
		return player
	}
	player := makePlayer()
	player.Play(muted, now)
	player.Play(muted, now.Add(650*time.Millisecond))
	if !player.started.IsZero() || player.Pictures != 1 {
		t.Fatal("a slow first draw ate the start of the film")
	}
	player.Draw(display)
	start := now.Add(700 * time.Millisecond)
	player.Play(muted, start)
	if player.started != start || player.Pictures != 1 {
		t.Fatalf("expected playback to start with the first picture, got %d", player.Pictures)
	}

	// Two updates came in before a draw. The second picture must
	// survive until Draw even if it is already time for the third.
	player.Play(muted, start.Add(45*time.Millisecond))
	player.Play(muted, start.Add(76*time.Millisecond))
	if player.Pictures != 2 {
		t.Fatal("overwrote an undrawn picture")
	}
	player.Draw(display)
	player.Play(muted, start.Add(84*time.Millisecond))
	if player.Pictures != 3 {
		t.Fatal("failed to resume")
	}
	player.Play(muted, start.Add(2*time.Second))
	if player.Pictures != 3+picturesPerExposure {
		t.Fatal("failed to catch up a full exposure")
	}
	player.Close()
	if player.Play(muted, start) != IntroStateDone {
		t.Fatal("restarted closed player")
	}

	// A window hidden before the first Draw must not wedge startup.
	hidden := makePlayer()
	hidden.Play(muted, now)
	hidden.Play(muted, now.Add(time.Second))
	hidden.Play(muted, now.Add(3*time.Second))
	if hidden.started.IsZero() || hidden.Pictures <= 1 {
		t.Fatal("waited forever for Draw")
	}
}

func TestPictureClockAndBuffers(t *testing.T) {
	if pictureCount() != 55*30 || pictureFPS != 30 {
		t.Fatal("wrong picture timing")
	}
	bounds := image.Rect(0, 0, 2, 1)
	ctx, cancel := context.WithCancel(context.Background())
	frames := make(chan frame, 2)
	stream := sampleMovie{-1, make(chan struct{})}
	go func() {
		streamPicture(ctx, stream, frames, bounds)
		close(frames)
	}()
	player := &Intro{frames: frames, cancel: cancel, AnimationSpeed: DefaultAnimationSpeed,
		Muted: true, MaxScene: SceneFinale + 1}
	defer player.Close()
	buffers := make(map[*image.RGBA]bool)
	for tick := 0; tick < 55*60; tick++ {
		if player.Update() != IntroStateRunning {
			t.Fatalf("early stop at %d", tick)
		}
		pixels := player.active.picture
		buffers[pixels] = true
		if n := binary.LittleEndian.Uint32(pixels.Pix); int(n) != tick/2 || player.Pictures != tick/2+1 ||
			player.FramesShown != tick/10+1 || player.Restored != player.FramesShown ||
			exposure(player.CurrentScene, player.CurrentIndex) != tick/10 || player.brightness() != 1 {
			t.Fatalf("at %d saw picture %d, exposure %d of scene %d", tick, n, player.CurrentIndex, player.CurrentScene)
		}
	}
	if len(buffers) != 4 || player.Update() != IntroStateDone || player.Pictures != 1650 || player.FramesShown != 330 {
		t.Fatal("wrong buffer count or end of film")
	}
	<-stream.stopped
}

func TestPictureSkipAndRecovery(t *testing.T) {
	bounds := image.Rect(0, 0, 1, 1)
	ch := make(chan frame, 2)
	stop := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go streamPicture(ctx, sampleMovie{-1, stop}, ch, bounds)
	<-ch
	cancel()
	select {
	case <-stop:
	case <-time.After(2 * time.Second):
		t.Fatal("skip blocked on a full channel")
	}

	want := cue{SceneLightningHitsTower, 9}
	at := exposure(want.scene, want.index)*picturesPerExposure + 2
	all := make(chan frame, at)
	resume := streamPicture(t.Context(), sampleMovie{at, make(chan struct{})}, all, bounds)
	if resume != want || len(all) != at {
		t.Fatalf("wrong recovery point %+v after %d", resume, len(all))
	}
	// The first restored frame continues a partially shown exposure.
	cancelled := func() {}
	ch = make(chan frame, 2)
	ch <- frame{scene: want.scene, index: want.index, picture: image.NewRGBA(bounds), count: 30}
	ch <- frame{scene: want.scene, index: want.index + 1, picture: image.NewRGBA(bounds), count: 30}
	m := &Intro{frames: ch, cancel: cancelled, AnimationSpeed: DefaultAnimationSpeed,
		active: frame{rendered: true}, Counter: uint64(at * 2), Muted: true}
	defer m.Close()
	for i := 0; i < 6; i++ {
		m.Update()
		if m.CurrentIndex != want.index || m.FramesShown != 0 {
			t.Fatal("partial exposure replayed its audio cue")
		}
	}
	m.Update()
	if m.CurrentIndex != want.index+1 || m.FramesShown != 1 {
		t.Fatal("lost time after switching back to the restoration")
	}
}

func TestNoFilmForAnotherEdit(t *testing.T) {
	if matchCut(fstest.MapFS{"INTRO.LBX": &fstest.MapFile{Data: []byte("alternate edit")}}) ||
		picture(nil) != nil || picture(fstest.MapFS{}) != nil {
		t.Fatal("unmatched data should play its own frames")
	}
}

func TestTruncatedTrack(t *testing.T) {
	if _, err := readMix(fstest.MapFS{"Opening.f32": &fstest.MapFile{Data: []byte("partial")}}); err == nil {
		t.Fatal("truncated soundtrack accepted")
	}
}

func TestMixBoundaries(t *testing.T) {
	const second = audio.SampleRate
	fx := make([]byte, second*4)
	for i := 0; i < len(fx); i += 4 {
		binary.LittleEndian.PutUint16(fx[i:], 32767)
		binary.LittleEndian.PutUint16(fx[i+2:], 16384)
	}
	pcm := make([]byte, second*2*8)
	mix(pcm, []effect{{second / 2, 1, fx}, {second, .5, fx}})
	at := func(i, channel int) float32 {
		return math.Float32frombits(binary.LittleEndian.Uint32(pcm[8*i+4*channel:]))
	}
	if at(second/2-1, 0) != 0 || math.Abs(float64(at(second/2, 0))-.88) > .00001 ||
		at(second-1, 0) != 0 || at(second, 0) != .5*at(second/2, 0) ||
		math.Abs(float64(at(second, 1))-.22) > .0001 || at(2*second-1, 1) != 0 {
		t.Fatal("incorrect mix timing, headroom, stereo balance or fades")
	}
}

func TestOpeningAudio(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to mix the original nine cues")
	}
	cache := lbx.MakeLbxCache(os.DirFS(dir))
	track, err := Soundtrack(music.MakeMusic(cache))
	if err != nil {
		t.Fatal(err)
	}
	if len(track) != 55*audio.SampleRate*8 || len(sounds) != 9 {
		t.Fatalf("wrong score duration or cue count")
	}
	var peak float64
	for i := 0; i < len(track); i += 4 {
		peak = max(peak, math.Abs(float64(math.Float32frombits(binary.LittleEndian.Uint32(track[i:])))))
	}
	if math.IsNaN(peak) || peak < .01 || peak > .88001 {
		t.Fatalf("incorrect peak %f", peak)
	}
	if matchCut(cache.Base) {
		checkRecordedCues(t, cache, track)
	}
}

// These absolute Classic edit points are independent of the mixer's
// scene lengths and cue table. Compare the local recordings with the
// actual mix so a correct running time cannot hide a silent or late cue.
func checkRecordedCues(t *testing.T, cache *lbx.LbxCache, track []byte) {
	t.Helper()
	fx, err := cache.GetLbxFile("soundfx.lbx")
	if err != nil {
		t.Fatal(err)
	}
	cues := [...]struct{ start, recording int }{
		{75, 115}, {110, 4}, {132, 116}, {158, 1}, {191, 27}, {197, 27},
		{218, 118}, {257, 27}, {287, 3}, {330, 0}, // end of the film
	}
	const frame = audio.SampleRate / 30
	for i, at := range cues[:len(cues)-1] {
		raw, err := audio.SoundPCM(fx, at.recording)
		if err != nil {
			t.Fatal(err)
		}
		start := at.start * samplesPerExposure
		// Leave room to probe either side of the expected start and
		// exclude the fade into the next sound on the shared channel.
		n := min(len(raw)/4, cues[i+1].start*samplesPerExposure-start-frame)
		match := func(ch, offset int) float64 {
			var xx, yy, xy float64
			for j := range n {
				x := float64(int16(binary.LittleEndian.Uint16(raw[j*4+2*ch:])))
				y := float64(math.Float32frombits(binary.LittleEndian.Uint32(track[(start+offset+j)*8+4*ch:])))
				xx += x * x
				yy += y * y
				xy += x * y
			}
			return xy / math.Sqrt(xx*yy)
		}
		// The original voice/effect is still recognisable over the music.
		// Verify both single-sample alignment and a whole picture of drift.
		for ch := range 2 {
			peak := match(ch, 0)
			off := max(match(ch, -frame), match(ch, -1), match(ch, 1), match(ch, frame))
			if !(peak > .55 && peak > off) {
				t.Errorf("sound %d at exposure %d channel %d: match %.5f, displaced %.5f", at.recording, at.start, ch, peak, off)
			}
		}
	}
}

func TestPackagedSoundtrack(t *testing.T) {
	dir := os.Getenv("MOM_CINEMA_DATA")
	if dir == "" {
		t.Skip("requires the packaged Mac opening")
	}
	base := os.DirFS(dir)
	track, err := readMix(base)
	if err != nil {
		t.Fatal(err)
	}
	checkRecordedCues(t, lbx.MakeLbxCache(base), track)
}

// Set MOM_CINEMA_DATA to the private packaged GameData directory to decode
// the actual stream, including PTS, frame dimensions and a mid-film skip.
func TestNativeOpening(t *testing.T) {
	dir := os.Getenv("MOM_CINEMA_DATA")
	if dir == "" || openPicture == nil {
		t.Skip("requires the packaged Mac opening")
	}
	base := os.DirFS(dir)
	source := picture(base)
	if source == nil {
		t.Fatal("native reader did not accept the packaged cut")
	}
	begin := time.Now()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ch := make(chan frame, 2)
	go func() {
		streamPicture(ctx, source, ch, image.Rect(0, 0, pictureWidth, pictureHeight))
		close(ch)
	}()
	total := 0
	for f := range ch {
		if exposure(f.scene, f.index) != total/picturesPerExposure || !f.rendered ||
			f.picture.Pix[len(f.picture.Pix)/2+3] != 255 {
			t.Fatalf("invalid picture %d", total)
		}
		total++
	}
	if total != pictureCount() {
		t.Fatalf("only %d native frames decoded", total)
	}
	t.Logf("read %d RGBA frames in %v", total, time.Since(begin))

	source = picture(base)
	if source == nil {
		t.Fatal("could not replay the movie")
	}
	ch = make(chan frame, 2)
	done := make(chan struct{})
	go func() {
		streamPicture(ctx, source, ch, image.Rect(0, 0, pictureWidth, pictureHeight))
		close(done)
	}()
	for range 6 {
		select {
		case <-ch:
		case <-done:
			t.Fatal("movie stopped before the skip")
		case <-time.After(3 * time.Second):
			t.Fatal("timed out before the skip")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("native reader did not stop on skip")
	}
}
