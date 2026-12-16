package intro

import (
	"context"
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	audiolib "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type IntroState int

const (
	IntroStateRunning IntroState = iota
	IntroStateDone
)

// Six exposures per second at the game's normal 60 updates per second.
const DefaultAnimationSpeed = 10

type Scene int

const (
	SceneSimtex Scene = iota
	SceneMicroProse
	SceneTitleGraphics
	SceneMarching
	SceneEvilWizardIntro
	SceneGoodWizardWalk
	SceneGoodWizardIntro
	SceneWorkMustStop
	SceneLightningHitsTower
	SceneGoodWizardCast
	SceneLightningHitsShield
	SceneEvilScream
	SceneFinale
)

// Use the actual dialogue and lightning cues from SOUNDFX.LBX. Offsets are
// zero-based movie frames, so a skip never leaves a delayed sound pending.
type cue struct {
	scene Scene
	index int
}

var sounds = map[cue]int{
	{SceneEvilWizardIntro, 0}:     115,
	{SceneGoodWizardWalk, 10}:     4,
	{SceneGoodWizardIntro, 0}:     116,
	{SceneWorkMustStop, 2}:        1,
	{SceneLightningHitsTower, 3}:  27,
	{SceneLightningHitsTower, 9}:  27,
	{SceneGoodWizardCast, 0}:      118,
	{SceneLightningHitsShield, 2}: 27,
	{SceneEvilScream, 2}:          3,
}

type Intro struct {
	Counter        uint64
	CurrentScene   Scene
	MaxScene       Scene
	CurrentIndex   int
	AnimationSpeed uint64
	FramesShown    int
	Restored       int
	Pictures       int
	Muted          bool

	cache    *lbx.LbxCache
	frames   <-chan frame
	cancel   context.CancelFunc
	active   frame
	image    *ebiten.Image
	player   *audiolib.Player
	rendered bool
	score    *music.CuePlayer
	preroll  time.Time
	started  time.Time
	drawn    int
}

func MakeIntro(cache *lbx.LbxCache, speed uint64) (*Intro, error) {
	movie, err := cache.GetLbxFile("intro.lbx")
	if err != nil {
		return nil, err
	}
	if movie.TotalEntries() == 0 || speed == 0 {
		return nil, fmt.Errorf("invalid opening with %d scenes and speed %d", movie.TotalEntries(), speed)
	}
	var reader decoder
	if scale.HD && speed == DefaultAnimationSpeed && movie.TotalEntries() == len(exposures) {
		reader = picture(cache.Base)
	}
	ctx, cancel := context.WithCancel(context.Background())
	frames := make(chan frame, 2)
	go stream(ctx, movie, cache.Base, scale.HD, reader, frames)
	return &Intro{
		MaxScene:       Scene(movie.TotalEntries()),
		rendered:       reader != nil,
		AnimationSpeed: speed,
		cache:          cache,
		frames:         frames,
		cancel:         cancel,
	}, nil
}

func (intro *Intro) stopSound() {
	if intro.player != nil {
		intro.player.Pause()
		intro.player.Close()
		intro.player = nil
	}
}

// Close is also used on a skip, a window close and an interrupted test.
func (intro *Intro) Close() {
	if intro.cancel == nil {
		return
	}
	intro.cancel()
	intro.cancel = nil
	intro.stopSound()
	if intro.score != nil {
		intro.score.Pause()
		intro.score.Close()
		intro.score = nil
	}
	if intro.image != nil {
		intro.image.Deallocate()
		intro.image = nil
	}
	intro.active = frame{}
}

// Play primes the first picture before starting either clock. The first
// Metal draw on a cold launch can take longer than the whole logo fade.
// An obscured window might not get any draws, so bound the wait and keep
// yielding to the usual input and cancellation checks.
func (intro *Intro) Play(m *music.Music, now time.Time) IntroState {
	if intro.cancel == nil {
		return IntroStateDone
	}
	if intro.started.IsZero() {
		if intro.rendered && intro.drawn == 0 && (intro.Counter == 0 || intro.active.rendered) {
			if intro.preroll.IsZero() {
				intro.preroll = now
				intro.Muted = !m.Enabled
			}
			if now.Sub(intro.preroll) < time.Second {
				return intro.Advance(0)
			}
		}
		intro.StartSoundtrack(m)
		intro.started = now
	}
	return intro.Advance(now.Sub(intro.started))
}

// Advance uses the same time base as the soundtrack, including on a Mac
// throttling a hidden window. Limit catch-up to one exposure per call so
// a long pause cannot trap input behind a backlog of frame decodes.
func (intro *Intro) Advance(elapsed time.Duration) IntroState {
	target := uint64(max(0, elapsed)*ebiten.DefaultTPS/time.Second) + 1
	if intro.score != nil && audio.IsReady() && intro.score.IsPlaying() {
		target = uint64(intro.score.NextFrame(max(0, int(intro.Counter)-1))) + 1
	}
	stop := min(target, intro.Counter+intro.AnimationSpeed)
	// An audio callback or several updates before the next Draw can
	// otherwise upload and immediately overwrite a picture. For small
	// corrections defer that second upload to the next displayed frame.
	// Still catch up a full exposure at a time after a long suspension.
	if intro.active.rendered && target <= intro.Counter+intro.AnimationSpeed {
		stop = min(stop, uint64(intro.drawn+1)*(DefaultAnimationSpeed/picturesPerExposure))
	}
	for intro.Counter < stop {
		if intro.Update() == IntroStateDone {
			return IntroStateDone
		}
	}
	if intro.cancel == nil {
		return IntroStateDone
	}
	return IntroStateRunning
}

// Update advances a single fixed update tick for deterministic previews.
func (intro *Intro) Update() IntroState {
	if intro.cancel == nil {
		return IntroStateDone
	}
	first := intro.Counter%intro.AnimationSpeed == 0
	if first || (intro.active.rendered && intro.Counter%(DefaultAnimationSpeed/picturesPerExposure) == 0) {
		next, ok := <-intro.frames
		if !ok {
			intro.Close()
			return IntroStateDone
		}
		if first && next.index == 0 {
			log.Printf("Opening scene %d of %d (%d frames)", next.scene+1, intro.MaxScene, next.count)
		}
		if next.picture != intro.active.picture {
			if intro.image == nil || intro.image.Bounds() != next.picture.Bounds() {
				if intro.image != nil {
					intro.image.Deallocate()
				}
				intro.image = ebiten.NewImage(next.picture.Bounds().Dx(), next.picture.Bounds().Dy())
			}
			intro.image.WritePixels(next.picture.Pix)
		}
		intro.active = next
		intro.CurrentScene, intro.CurrentIndex = next.scene, next.index
		if next.rendered {
			intro.Pictures++
		}
		if first {
			intro.FramesShown++
			if next.restored {
				intro.Restored++
			}
		}
		if id, play := sounds[cue{next.scene, next.index}]; first && play && intro.score == nil && !intro.Muted && audio.Context != nil {
			player, err := audio.LoadSound(intro.cache, id)
			if err != nil {
				log.Printf("Unable to load opening sound %d: %v", id, err)
			} else {
				intro.stopSound()
				intro.player = player
				player.Play()
			}
		}
	}
	intro.Counter++
	return IntroStateRunning
}

func (intro *Intro) brightness() float32 {
	if intro.active.rendered {
		return 1 // The CG cut includes the same fades as the standalone preview.
	}
	// Fade the two logos and title in and out. Keep the dramatic cuts
	// between later shots, then fade the last flash into the title screen.
	duration := uint64(intro.active.count) * intro.AnimationSpeed
	tick := uint64(intro.CurrentIndex)*intro.AnimationSpeed + (intro.Counter-1)%intro.AnimationSpeed
	if intro.CurrentScene <= SceneTitleGraphics {
		return min(1, float32(min(tick+1, duration-tick))/float32(min(26, duration/3+1)))
	}
	if intro.CurrentScene == intro.MaxScene-1 {
		return min(1, float32(duration-tick)/float32(min(17, duration)))
	}
	return 1
}

func (intro *Intro) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	if intro.image == nil {
		return
	}
	b, r := screen.Bounds(), intro.image.Bounds()
	k := min(float64(b.Dx())/float64(r.Dx()), float64(b.Dy())/float64(r.Dy()))
	var op ebiten.DrawImageOptions
	if scale.HD {
		op.Filter = ebiten.FilterLinear
	}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(float64(b.Min.X)+(float64(b.Dx())-k*float64(r.Dx()))/2,
		float64(b.Min.Y)+(float64(b.Dy())-k*float64(r.Dy()))/2)
	op.ColorScale.ScaleAlpha(intro.brightness())
	screen.DrawImage(intro.image, &op)
	intro.drawn = intro.Pictures
}
