// Package cinema plays the independently lit wizards and companions exported
// by macos/art/stage. The game clock, effect layers and music stay
// live. The studio can address any exposure directly, including in reverse.
package cinema

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"golang.org/x/image/webp"
)

type Role string

const (
	Study     Role = "study"
	Cast      Role = "cast"
	Defend    Role = "defend"
	Surrender Role = "surrender"
	Vision    Role = "vision"
	Reply     Role = "reply"
	Vortex    Role = "vortex"
	Summon    Role = "summon"
	familiar  Role = "familiar"
)

// Each take starts on its own music cue, one exposure per two game ticks.
type Timeline struct {
	Start, Count, Width, Height int
	// Number of trailing exposures to repeat once the opening gesture is over.
	Loop int
}

func (r Role) Timeline() Timeline {
	switch r {
	case Study:
		return Timeline{14, 206, 672, 672, 0}
	case familiar:
		t := Study.Timeline()
		t.Width, t.Height = 224, 224
		return t
	case Cast:
		return Timeline{53, 198, 896, 1092, 0}
	case Defend:
		return Timeline{0, 172, 560, 756, 0}
	case Surrender:
		return Timeline{186, 131, 560, 756, 0}
	case Vision:
		return Timeline{0, 126, 512, 512, 84}
	case Reply:
		// A single spoken phrase returns to rest and holds there.
		return Timeline{0, 84, 512, 512, 0}
	case Vortex:
		return Timeline{0, 270, 672, 672, 270}
	case Summon:
		return Timeline{0, 201, 784, 784, 0}
	}
	return Timeline{}
}

func (t Timeline) Index(tick int) int {
	n := (tick - t.Start) / 2
	if t.Loop > 0 && n >= t.Count {
		return t.Count - t.Loop + (n-t.Count)%t.Loop
	}
	return max(0, min(t.Count-1, n))
}

type index struct {
	Role Role
	// Reels use numeric IDs for both subjects. Campaign MagicType JSON uses names.
	Wizard, Realm      *int
	Count              int
	FPS, Width, Height int
	Start              int `json:"first_tick"`
	Hand               [][2]float64
}

// A take owns either a seekable development archive or a native movie.
// They share the same timeline, cue validation and prefetch contract.
type movie interface {
	io.Closer
	read(int, []byte) error
}

var openMovie func(path string, timeline Timeline) (movie, error)

type reel struct {
	Timeline
	src    io.Closer
	frames []*zip.File
	hand   [][2]float64
}

func readReel(art fs.FS, role Role, wizard data.WizardBase) (*reel, error) {
	if role == familiar || role.Timeline().Count == 0 || wizard < data.WizardMerlin || wizard > data.WizardKali {
		return nil, fmt.Errorf("invalid performance %q %d", role, wizard)
	}
	return readTake(art, role, int(wizard))
}

func readFamiliar(art fs.FS, realm data.MagicType) (*reel, error) {
	if realm < data.LifeMagic || realm > data.ChaosMagic {
		return nil, fmt.Errorf("invalid familiar realm %d", realm)
	}
	return readTake(art, familiar, int(realm))
}

func readTake(art fs.FS, role Role, number int) (*reel, error) {
	name := fmt.Sprintf("%s-%02d", role, number)
	r := &reel{Timeline: role.Timeline()}
	f, err := art.Open(name + ".reel")
	if errors.Is(err, fs.ErrNotExist) && openMovie != nil {
		meta, err := art.Open(name + ".json")
		if err != nil {
			return nil, err
		}
		defer meta.Close()
		if err := r.cues(meta, role, number); err != nil {
			return nil, err
		}
		file, err := art.Open(name + ".mov")
		if err != nil {
			return nil, err
		}
		defer file.Close()
		disk, ok := file.(*os.File)
		if !ok {
			return nil, fmt.Errorf("%s needs a local movie", name)
		}
		r.src, err = openMovie(disk.Name(), r.Timeline)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	r.src = f
	if err := r.parse(f, role, number); err != nil {
		f.Close()
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return r, nil
}

func (r *reel) parse(src fs.File, role Role, number int) error {
	info, err := src.Stat()
	if err != nil {
		return err
	}
	reader, ok := src.(io.ReaderAt)
	if !ok {
		return fmt.Errorf("performance needs a seekable file")
	}
	z, err := zip.NewReader(reader, info.Size())
	if err != nil {
		return err
	}
	if len(z.File) != r.Count+1 {
		return fmt.Errorf("expected %d frames and a cue sheet", r.Count)
	}
	file, err := z.Open("take.json")
	if err != nil {
		return err
	}
	defer file.Close()
	r.frames = z.File[:r.Count]
	for i, f := range r.frames {
		if f.Name != fmt.Sprintf("%03d.webp", i) || f.Method != zip.Store ||
			f.UncompressedSize64 == 0 || f.UncompressedSize64 > 4<<20 {
			return fmt.Errorf("invalid frame %d", i)
		}
	}
	return r.cues(file, role, number)
}

func (r *reel) cues(file io.Reader, role Role, number int) error {
	var m index
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&m); err != nil {
		return err
	}
	if m.Role != role || m.FPS != 30 || m.Start != r.Start || m.Width != r.Width || m.Height != r.Height {
		return fmt.Errorf("wrong role, cue timing or dimensions")
	}
	if role == familiar {
		if m.Realm == nil || *m.Realm != number || m.Wizard != nil || m.Count != r.Count || len(m.Hand) != 0 {
			return fmt.Errorf("wrong familiar or exposure count")
		}
	} else if m.Wizard == nil || *m.Wizard != number || m.Realm != nil || len(m.Hand) != r.Count {
		return fmt.Errorf("wrong wizard or hand track")
	}
	r.hand = m.Hand
	for i, hand := range r.hand {
		for _, a := range hand {
			if math.Abs(a) > 2 {
				return fmt.Errorf("invalid hand position at %d", i)
			}
		}
	}
	return nil
}

func (r *reel) read(n int, dst []byte) error {
	if n < 0 || n >= r.Count || len(dst) != r.Width*r.Height*4 {
		return fmt.Errorf("invalid image buffer or exposure %d", n)
	}
	if decoder, ok := r.src.(movie); ok {
		return decoder.read(n, dst)
	}
	file, err := r.frames[n].Open()
	if err != nil {
		return err
	}
	defer file.Close()
	img, err := webp.Decode(file)
	if err != nil {
		return fmt.Errorf("%s: %w", r.frames[n].Name, err)
	}
	p, ok := img.(*image.NYCbCrA)
	if !ok || p.SubsampleRatio != image.YCbCrSubsampleRatio420 || p.Bounds() != image.Rect(0, 0, r.Width, r.Height) {
		return fmt.Errorf("unexpected image at %d: %T %v", n, img, img.Bounds())
	}
	premultiply(p, dst)
	return nil
}

// VP8 uses studio-range YCbCr. Mapping the video levels as full-range RGB
// turns navy into grey and dulls the highlights. Write premultiplied bytes
// straight into the next upload buffer, skipping fully transparent pixels.
func premultiply(src *image.NYCbCrA, dst []byte) {
	premultiply420(src, dst, 1)
}

func premultiply420(src *image.NYCbCrA, dst []byte, step int) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	for y := 0; y < h; y++ {
		ast := y * src.AStride
		alpha := src.A[ast : ast+w]
		ys := src.Y[y*src.YStride : y*src.YStride+w]
		at := (y / 2) * src.CStride
		row := dst[4*y*w : 4*(y+1)*w]
		for x, a := range alpha {
			p := row[4*x : 4*x+4]
			if a == 0 {
				clear(p)
				continue
			}
			yy := 298 * (int(ys[x]) - 16)
			u := int(src.Cb[at+x/2*step]) - 128
			v := int(src.Cr[at+x/2*step]) - 128
			r, g, b := clip(yy+409*v), clip(yy-100*u-208*v), clip(yy+516*u)
			if a < 255 {
				r = byte((uint16(r)*uint16(a) + 127) / 255)
				g = byte((uint16(g)*uint16(a) + 127) / 255)
				b = byte((uint16(b)*uint16(a) + 127) / 255)
			}
			p[0], p[1], p[2], p[3] = r, g, b, a
		}
	}
}

func clip(x int) byte {
	return byte(min(max((x+128)>>8, 0), 255))
}

// Actor retains one GPU texture and one reusable upload buffer. A single
// decode can run ahead while the previous image is on screen. Only the
// drawing thread touches Ebitengine and the decoder never outlives Close.
type Actor struct {
	reel             *reel
	image            *ebiten.Image
	upload           []byte
	current, pending int
	lastTick         int
	ready            chan error
}

func Open(role Role, wizard data.WizardBase) (*Actor, error) {
	return openActor(readReel(files, role, wizard))
}

// OpenFamiliar uses the dominant realm of the wizard's books. It has
// its own texture so every performance can share the same five animals.
func OpenFamiliar(realm data.MagicType) (*Actor, error) {
	return openActor(readFamiliar(files, realm))
}

func openActor(r *reel, err error) (*Actor, error) {
	if err != nil {
		return nil, err
	}
	a := &Actor{reel: r, current: -1, pending: -1, ready: make(chan error, 1), upload: make([]byte, 4*r.Width*r.Height)}
	if err := r.read(0, a.upload); err != nil {
		r.src.Close()
		return nil, err
	}
	a.image = ebiten.NewImageWithOptions(image.Rect(0, 0, r.Width, r.Height), &ebiten.NewImageOptions{Unmanaged: true})
	a.image.WritePixels(a.upload)
	a.current = 0
	a.prefetch(1)
	return a, nil
}

func (a *Actor) prefetch(n int) {
	if n < 0 || n >= a.reel.Count {
		return
	}
	a.pending = n
	go func() { a.ready <- a.reel.read(n, a.upload) }()
}

// At supplies the image and the projected fingertips (head pivot for
// Vision and Reply, zero for companions) in normalized image space. Draw the image
// before asking this actor for another exposure.
func (a *Actor) At(tick int) (*ebiten.Image, float64, float64) {
	n := a.reel.Index(tick)
	if n != a.current {
		var err error
		if a.pending >= 0 {
			err = <-a.ready
		}
		if a.pending != n {
			err = a.reel.read(n, a.upload)
		}
		a.pending = -1
		if err != nil {
			panic(err)
		}
		a.image.WritePixels(a.upload)
		// Infer direction from the clock. The exposure number runs
		// backwards at the end of a forward breathing cycle.
		step := 2
		if tick < a.lastTick && n != 0 {
			step = -2
		}
		a.current = n
		next := a.reel.Index(tick + step)
		if next != n {
			a.prefetch(next)
		}
	}
	a.lastTick = tick
	if len(a.reel.hand) == 0 {
		return a.image, 0, 0
	}
	hand := a.reel.hand[n]
	return a.image, hand[0], hand[1]
}

func (a *Actor) Close() {
	if a == nil || a.reel == nil {
		return
	}
	if a.pending >= 0 {
		<-a.ready
	}
	a.reel.src.Close()
	a.image.Deallocate()
	*a = Actor{}
}
