package game

import (
	"bytes"
	"compress/gzip"
	"errors"
	"image"
	"io"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/keybinds"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

func TestAdvisorMenu(t *testing.T) {
	g := &Game{Settings: settings.MakeSettings(nil)}
	g.Settings.Keybindings.Set(keybinds.ActionSurveyor, ebiten.KeyF11)
	g.Settings.Keybindings.Set(keybinds.ActionMirror, keybinds.Unbound)
	menu := make([]ui.Selection, 9)
	menu[8].Hotkey = "(F9)"
	g.decorateAdvisors(menu)
	if menu[0].Hotkey != "F11" || menu[8].Hotkey != "" {
		t.Fatalf("loaded bindings do not match hints: %q %q", menu[0].Hotkey, menu[8].Hotkey)
	}
	seen := make(map[*ebiten.Image]bool)
	for i, m := range menu {
		if m.Icon == nil || m.Icon.Bounds().Dx() < 300 || m.Icon.Bounds().Dy() < 300 || seen[m.Icon] {
			t.Fatalf("missing or duplicated advisor %d", i)
		}
		seen[m.Icon] = true
	}
	rates := []ui.Selection{{Name: "One*"}, {Name: "Two"}}
	decorateRates(rates)
	if !rates[0].Selected || rates[1].Selected || rates[0].Name != "One" || rates[0].Icon != menu[6].Icon {
		t.Fatalf("incorrect tax selection: %+v", rates)
	}
}

type testSaveStream struct {
	bytes.Buffer
	write, close error
	closed       bool
}

func (s *testSaveStream) Write(p []byte) (int, error) {
	if s.write != nil {
		return 0, s.write
	}
	return s.Buffer.Write(p)
}
func (s *testSaveStream) Close() error { s.closed = true; return s.close }

func TestSaveStream(t *testing.T) {
	disk := errors.New("disk write")
	finish := errors.New("close")
	early := errors.New("serialize")
	for _, tt := range []struct {
		name                       string
		encode, write, close, want error
	}{
		{"success", nil, nil, nil, nil},
		{"late write", nil, disk, finish, disk},
		{"close", nil, nil, finish, finish},
		{"first failure", early, disk, finish, early},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dst := &testSaveStream{write: tt.write, close: tt.close}
			const sample = "Alderkeep"
			got := writeSaveStream(dst, func(w io.Writer) error {
				if _, err := io.WriteString(w, sample); err != nil {
					return err
				}
				return tt.encode
			})
			if !dst.closed || got != tt.want {
				t.Fatalf("closed %t, got %v, want %v", dst.closed, got, tt.want)
			}
			if tt.want != nil {
				return
			}
			z, err := gzip.NewReader(dst)
			if err != nil {
				t.Fatal(err)
			}
			defer z.Close()
			payload, err := io.ReadAll(z)
			if err != nil || string(payload) != sample {
				t.Fatalf("round trip: %q, %v", payload, err)
			}
		})
	}
}

func TestAtlasCoordinates(t *testing.T) {
	b := scale.ScaleRect(atlasBox)
	for _, d := range []image.Point{{60, 40}, {96, 48}, {73, 59}} {
		for i := range d.X {
			for j := range d.Y {
				target := image.Pt(i, j)
				r := atlasCell(target, d.X, d.Y)
				if r.Empty() || !r.In(b) {
					t.Fatalf("%v not drawn in %v", target, b)
				}
				for _, p := range []image.Point{r.Min, r.Max.Sub(image.Pt(1, 1)), r.Min.Add(r.Max).Div(2)} {
					if got, ok := atlasTile(p, d.X, d.Y); !ok || got != target {
						t.Fatalf("tile %v hit %v at %v", target, got, p)
					}
				}
			}
		}
		for _, p := range []image.Point{b.Max, b.Min.Sub(image.Pt(1, 0)), b.Min.Sub(image.Pt(0, 1))} {
			if _, ok := atlasTile(p, d.X, d.Y); ok {
				t.Fatal("atlas hit outside drawn map")
			}
		}
	}
}

func TestTaxPreviewDoesNotChangeWorkforce(t *testing.T) {
	towns := []city.Unrest{
		{Citizens: 6, Guards: 1, Fantastic: 2, RacePercent: 20, TaxPercent: 30},
		{Citizens: 5, Guards: 2, TaxPercent: 30},
		{Citizens: 10, StreamOfLife: true},
	}
	for pct, label := range map[int]string{0: "1 rebel", 10: "1 rebel", 20: "2 rebels", 30: "3 rebels", 45: "4 rebels", 60: "6 rebels", 75: "7 rebels"} {
		if got := taxPreview("Rate", towns, pct); got != "Rate · "+label {
			t.Errorf("rate %d gave %q", pct, got)
		}
	}
	if towns[0].TaxPercent != 30 || towns[1].TaxPercent != 30 || towns[2].TaxPercent != 0 {
		t.Fatal(towns)
	}
}
