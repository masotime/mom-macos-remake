// Command poses builds a private, offline comparison. Only the user-supplied
// Classic archives can provide the reference column. Never check in its output.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/lib/font"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

//go:embed poses.html
var source string

// The phases correspond by action. Classic does not run on the HD clock.
var ticks = [...]int{26, 174, 221, 294, 303, 312}

type actor struct {
	Name    string
	Classic [5][]byte
	HD      [len(ticks)][]byte
}

type comparison struct {
	Cast  []actor
	Ticks []int
	Film  bool
}

func (c comparison) write(name string) error {
	page, err := template.New("poses").Parse(source)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	renderErr := page.Execute(out, c)
	closeErr := out.Close()
	if renderErr != nil || closeErr != nil {
		os.Remove(name)
		if renderErr != nil {
			return renderErr
		}
	}
	return closeErr
}

func frames(cache *lbx.LbxCache, name string, entry int) ([]*image.Paletted, error) {
	arc, err := cache.GetLbxFile(name)
	if err != nil {
		return nil, err
	}
	// The effect borrows the laboratory palette. Its default palette
	// gives the stonework and robes the wrong colours.
	palette, err := lbx.GetPaletteOverrideMap(cache, arc, name)
	if err != nil {
		return nil, err
	}
	return arc.ReadImagesWithPalette(entry, palette[-1], true)
}

const width, height = 102, 174

// The two drawing origins follow CONQUEST.C. The standing image is
// used for both arrival and charge. Keep all four distortion stages.
func (a *actor) reference(cache *lbx.LbxCache, room image.Image, id int) error {
	stand, err := frames(cache, "wizlab.lbx", id)
	if err != nil {
		return err
	}
	rise, err := frames(cache, "conquest.lbx", 18+id)
	if err != nil {
		return err
	}
	if len(stand) != 1 || len(rise) != 4 {
		return fmt.Errorf("%s: expected one standing pose and four effect frames, found %d and %d", a.Name, len(stand), len(rise))
	}
	for i, im := range append(stand, rise...) {
		bg := image.NewRGBA(image.Rect(0, 0, width, height))
		origin := image.Pt(59, 14)
		draw.Draw(bg, bg.Bounds(), room, origin, draw.Src)
		at := image.Pt(66, 16)
		if i == 0 {
			at = image.Pt(69, 75)
		}
		draw.Draw(bg, im.Bounds().Add(at.Sub(origin)), im, image.Point{}, draw.Over)
		var b bytes.Buffer
		if err := png.Encode(&b, bg); err != nil {
			return err
		}
		a.Classic[i] = b.Bytes()
	}
	return nil
}

type session struct {
	cache  *lbx.LbxCache
	folder string
}

func (*session) Layout(w, h int) (int, int) { return 320, 200 }
func (*session) Draw(*ebiten.Image)         {}
func (s *session) Update() error {
	room, err := frames(s.cache, "wizlab.lbx", 19)
	if err != nil {
		return err
	}
	if len(room) == 0 {
		return fmt.Errorf("missing laboratory")
	}
	var scene banish.Scene
	defer scene.Close()
	dst := ebiten.NewImage(320*7, 200*7)
	defer dst.Deallocate()
	crop := dst.SubImage(scale.ScaleRect(image.Rect(64, 14, 64+width, 14+height))).(*ebiten.Image)
	img := image.NewRGBA(image.Rect(0, 0, crop.Bounds().Dx(), crop.Bounds().Dy()))
	film, err := os.Stat(filepath.Join(s.folder, "Banishment.mp4"))
	c := comparison{Ticks: ticks[:], Film: err == nil && film.Mode().IsRegular()}
	for _, slot := range setup.DefaultWizardSlots() {
		if len(slot.Books) == 0 {
			continue
		}
		a := actor{Name: slot.Name}
		if err := a.reference(s.cache, room[0], int(slot.Base)); err != nil {
			return err
		}
		e := banish.Encounter{Defender: slot.Base, Attacker: data.WizardMerlin, Result: banish.Exiled}
		if slot.Base == e.Attacker {
			e.Attacker = data.WizardRaven
		}
		if err := scene.Prepare(e); err != nil {
			return err
		}
		for i, tick := range ticks {
			scene.Draw(dst, tick)
			crop.ReadPixels(img.Pix)
			var b bytes.Buffer
			if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 91}); err != nil {
				return err
			}
			a.HD[i] = b.Bytes()
		}
		c.Cast = append(c.Cast, a)
	}
	name := filepath.Join(s.folder, "Banishment-poses.html")
	if err := c.write(name); err != nil {
		return err
	}
	fmt.Printf("%d wizards across %d phases at %s\n", len(c.Cast), len(ticks), name)
	return ebiten.Termination
}

func main() {
	dataDir := flag.String("data", os.Getenv("MOM_DATA"), "Classic DOS game directory")
	out := flag.String("out", "", "private output directory")
	flag.Parse()
	if *dataDir == "" || *out == "" {
		log.Fatal("supply --data (or MOM_DATA) and --out")
	}
	if err := os.MkdirAll(*out, 0700); err != nil {
		log.Fatal(err)
	}
	scale.HD = true
	scale.UpdateScale(7)
	font.EnableHD()
	ebiten.SetWindowSize(320, 200)
	ebiten.SetWindowTitle("Banishment comparison")
	ebiten.SetRunnableOnUnfocused(true)
	s := session{cache: lbx.MakeLbxCache(os.DirFS(*dataDir)), folder: *out}
	if err := ebiten.RunGameWithOptions(&s, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		log.Fatal(err)
	}
}
