// Command effects exercises the real Combat Studio. It can render every
// frame and writes only compact inspection thumbnails, never game data.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/studio"
	"github.com/kazzmir/master-of-magic/lib/font"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

var (
	out      = flag.String("out", "", "fresh directory for the local gallery and a tab-separated index")
	controls = flag.Bool("controls", false, "also save a 1280x720 Studio view per entry")
	every    = flag.Bool("every-frame", false, "draw intermediate frames too")
	data     = flag.String("data", os.Getenv("MOM_DATA"), "Classic DOS directory or Combat Studio's GameData")
	match    = flag.String("match", "", "only effects with this substring in the name")
	roster   = flag.Bool("roster", false, "check the complete unit roster and its attack frames")
	zoom     = flag.Float64("zoom", 3, "camera limit, from 1 to 5")
	layout   = flag.Int("view", -1, "override the initial view (0-2)")
)

type audit struct {
	app                         *studio.App
	panel, viewer, thumb, small *ebiten.Image
	index                       *os.File
	takes                       []studio.Take
	at, tick, frames, photos    int
	original                    []byte
	changed                     bool
	issues                      int
	ranged                      int
}

func (a *audit) Layout(w, h int) (int, int) { return 384, 240 }
func (a *audit) Draw(dst *ebiten.Image)     { dst.DrawImage(a.thumb, nil) }
func sample(from, to *ebiten.Image) *image.RGBA {
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(float64(to.Bounds().Dx())/float64(from.Bounds().Dx()), float64(to.Bounds().Dy())/float64(from.Bounds().Dy()))
	to.Clear()
	to.DrawImage(from, &op)
	pic := image.NewRGBA(to.Bounds())
	to.ReadPixels(pic.Pix)
	return pic
}
func save(path string, img image.Image) error {
	f, err := os.OpenFile(filepath.Join(*out, path), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
	closed := f.Close()
	if err != nil {
		return err
	}
	return closed
}

func (a *audit) Update() error {
	if *roster {
		return a.units()
	}
	// Bound outstanding GPU commands even on the all-frame pass.
	limit := 6
	if *every {
		limit = 24
	}
	for i := 0; i < limit; i++ {
		if a.at == len(a.takes) {
			fmt.Printf("Checked %d takes, %d rendered frames, %d inspection thumbnails\n", a.at, a.frames, a.photos)
			if a.issues > 0 {
				return fmt.Errorf("%d visual errors", a.issues)
			}
			return ebiten.Termination
		}
		t := a.takes[a.at]
		p := t.Preview
		s := a.app.Stage()
		if a.tick == 0 {
			if err := s.SetTake(t); err != nil {
				return err
			}
			// Check the same audio data the bundle can actually open.
			if _, err := s.Soundtrack(); err != nil {
				return fmt.Errorf("take %d %s audio: %w", a.at, p.Name, err)
			}
			a.changed = false
		}
		stop := -1
		marks := p.Moments()
		for j, m := range marks {
			if a.tick == m.Frame {
				stop = j
				break
			}
		}
		if *every || stop != -1 {
			if err := s.DrawFrame(a.panel, a.tick); err != nil {
				return fmt.Errorf("take %d %s: %w", a.at, p.Name, err)
			}
			a.frames++
		}
		if stop != -1 {
			pic := sample(a.panel, a.thumb)
			if stop == 0 {
				a.original = pic.Pix
			} else if !bytes.Equal(a.original, pic.Pix) {
				a.changed = true
			}
			if *out != "" {
				base := frameKey(a.at, stop)
				if err := save(base+".jpg", pic); err != nil {
					return err
				}
				if _, err := fmt.Fprintf(a.index, "%s\t%s\t%s\t%s\t%s\t%d\n", base, p.Scope, p.Name, p.Variants()[p.Variant], marks[stop].Label, a.tick); err != nil {
					return err
				}
				a.photos++
			}
			if stop == 1 && p.Variant == 0 {
				if err := a.app.Inspect(t, a.tick); err != nil {
					return err
				}
				a.app.Draw(a.viewer)
				if err := a.app.RenderError(); err != nil {
					return err
				}
				if *out != "" && *controls {
					if err := save(fmt.Sprintf("%03d-view.jpg", a.at), sample(a.viewer, a.small)); err != nil {
						return err
					}
					a.photos++
				}
			}
		}
		a.tick++
		if !*every {
			a.tick = s.Duration()
			if stop >= 0 && stop+1 < len(marks) {
				a.tick = marks[stop+1].Frame
			}
		}
		if a.tick == s.Duration() {
			if !a.changed {
				a.issues++
				log.Printf("no visible change for %s variant %d", p.Name, p.Variant)
			}
			if err := s.DrawFrame(a.panel, 0); err != nil {
				return err
			}
			now := sample(a.panel, a.thumb)
			// A Metal atlas move can round bilinear samples differently.
			// Check actual channel differences so a leaked outline, casualty
			// or company from another take will still fail the rewind.
			if !bytes.Equal(now.Pix, a.original) {
				delta, high, n := 0, 0, 0
				for i, v := range now.Pix {
					d := int(v) - int(a.original[i])
					d = max(d, -d)
					high = max(high, d)
					delta += d
					if d > 2 {
						n++
					}
				}
				if n > 0 {
					log.Printf("rewind for %s variant %d: %d channels >2, max %d, total %d", p.Name, p.Variant, n, high, delta)
					a.issues++
					if *out != "" {
						if err := save(fmt.Sprintf("%03d-rewind.jpg", a.at), now); err != nil {
							return err
						}
					}
				}
			}
			if a.at%20 == 0 {
				fmt.Printf("%d / %d   %s\n", a.at+1, len(a.takes), p.Name)
			}
			a.tick = 0
			a.at++
		}
	}
	return nil
}

func run() error {
	flag.Parse()
	if *data == "" {
		return fmt.Errorf("pass -data or set MOM_DATA")
	}
	if *zoom < 1 || *zoom > 5 {
		return fmt.Errorf("zoom must be between 1 and 5")
	}
	if *layout < -1 || *layout > 2 {
		return fmt.Errorf("view must be 0, 1 or 2")
	}
	scale.HD = true
	scale.UpdateScale(7)
	font.EnableHD()
	app, err := studio.New(lbx.MakeLbxCache(os.DirFS(*data)), studio.Combat)
	if err != nil {
		return err
	}
	defer app.Close()
	a := &audit{app: app, panel: ebiten.NewImage(2240, 1400), thumb: ebiten.NewImage(384, 240), viewer: ebiten.NewImage(2560, 1440), small: ebiten.NewImage(1280, 720)}
	for _, e := range append(append(combat.SpellsForPreview(), combat.Abilities()...), combat.Statuses()...) {
		if !strings.Contains(strings.ToLower(e.Name), strings.ToLower(*match)) {
			continue
		}
		t := app.Stage().Take()
		t.ChooseEffect(e)
		t.View.Zoom = *zoom
		if *layout >= 0 {
			t.View.Framing = combat.Framing(*layout)
		}
		for i := range e.Variants() {
			t.Preview.Variant = i
			a.takes = append(a.takes, t)
		}
	}
	if len(a.takes) == 0 {
		return fmt.Errorf("no matching effects")
	}
	if *out != "" && !*roster {
		if err := os.MkdirAll(*out, 0700); err != nil {
			return err
		}
		entries, err := os.ReadDir(*out)
		if err != nil {
			return err
		}
		if len(entries) != 0 {
			return fmt.Errorf("choose an empty output directory for the gallery")
		}
		a.index, err = os.OpenFile(filepath.Join(*out, "index.tsv"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer a.index.Close()
	}
	ebiten.SetWindowSize(384, 240)
	ebiten.SetWindowTitle("Combat Studio · Checking effects")
	ebiten.SetVsyncEnabled(false)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetRunnableOnUnfocused(true)
	options := &ebiten.RunGameOptions{InitUnfocused: true}
	if runtime.GOOS == "darwin" {
		options.GraphicsLibrary = ebiten.GraphicsLibraryMetal
	}
	if err := ebiten.RunGameWithOptions(a, options); err != nil {
		return err
	}
	if a.index != nil {
		return publish(*out, a.takes)
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
