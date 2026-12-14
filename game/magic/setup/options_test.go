package setup

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestRememberNewGameOptions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Master of Magic HD")
	if got, err := ReadGameOptions(dir); err != nil || got != defaultGameSettings() {
		t.Fatal(got, err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("Reading created a preferences directory")
	}
	for d := data.DifficultyIntro; d <= data.DifficultyImpossible; d++ {
		for n := 1; n <= OpponentsMax; n++ {
			for land := 0; land <= LandSizeMax; land++ {
				for power := data.MagicSettingWeak; power <= data.MagicSettingPowerful; power++ {
					want := NewGameSettings{Difficulty: d, Opponents: n, LandSize: land, Magic: power, DisableRaiders: true}
					if err := WriteGameOptions(dir, want); err != nil {
						t.Fatal(err)
					}
					want.DisableRaiders = false
					if got, err := ReadGameOptions(dir); err != nil || got != want {
						t.Fatalf("want %+v, got %+v err %v", want, got, err)
					}
				}
			}
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != "NewGame.json" {
		t.Fatal(files, err)
	}
	if err := WriteGameOptions(dir, NewGameSettings{Opponents: 0}); err == nil {
		t.Fatal("Invalid setting overwrote valid prefs")
	}
	last, err := ReadGameOptions(dir)
	if err != nil || last.DifficultyString() != "Impossible" || last.OpponentsString() != "Four" || last.LandSizeString() != "Large" || last.MagicString() != "Powerful" {
		t.Fatal(last, err)
	}
}

func TestPartialNewGameOptions(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "NewGame.json")
	if err := os.WriteFile(p, []byte(`{"difficulty":"Hard","magic":false,"landSize":"Huge","opponents":"One","DisableRaiders":true,"version":42}`), 0600); err != nil {
		t.Fatal(err)
	}
	want := defaultGameSettings()
	want.Difficulty = data.DifficultyHard
	want.Opponents = 1
	if got, err := ReadGameOptions(dir); err != nil || got != want {
		t.Fatal(got, err)
	}
	if err := os.WriteFile(p, []byte(`{"difficulty":`), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadGameOptions(dir); err == nil || got != defaultGameSettings() {
		t.Fatal(got, err)
	}
}

func TestDropdownTargets(t *testing.T) {
	for i, o := range campaignOptions {
		r := optionList(i)
		if !r.In(image.Rect(120, 26, 310, 166)) || r.Overlaps(optionField(i)) {
			t.Fatal("menu outside usable space", o.caption, r)
		}
		for j := range campaignOptions {
			f := optionField(j)
			if f.Overlaps(r) && !f.In(r) {
				t.Errorf("%v cuts through %v", r, f)
			}
		}
		if optionRowAt(i, r.Max) != -1 || optionRowAt(i, r.Min.Sub(image.Pt(1, 0))) != -1 {
			t.Fatal("Selection outside menu")
		}
		for j := range o.choices {
			for _, y := range []int{0, optionRowHeight(i) - 1} {
				for _, x := range []int{r.Min.X, r.Max.X - 1} {
					if got := optionRowAt(i, image.Pt(x, r.Min.Y+j*optionRowHeight(i)+y)); got != j {
						t.Fatalf("%s row %d selected %d", o.caption, j, got)
					}
				}
			}
		}
	}
}

func TestDropdownKeyboard(t *testing.T) {
	s := &NewGameScreen{Settings: defaultGameSettings()}
	u := s.hdOptions()
	keys := func(k ...ebiten.Key) { u.HandleKeys(k) }
	keys(ebiten.KeySpace)
	keys(ebiten.KeyEnd)
	if s.Settings.Difficulty != data.DifficultyIntro {
		t.Fatal("Highlight changed a choice")
	}
	if u.GetHighestLayerValue() != 1 || s.Settings != defaultGameSettings() {
		t.Fatal("Navigation applied an uncommitted choice")
	}
	keys(ebiten.KeyEscape)
	if s.State != NewGameStateRunning || u.GetHighestLayerValue() != 0 || s.Settings != defaultGameSettings() {
		t.Fatal("Escape did not dismiss only the menu")
	}
	keys(ebiten.KeyEnd, ebiten.KeyEnter)
	if s.Settings.Difficulty != data.DifficultyImpossible {
		t.Fatal(s.Settings)
	}
	keys(ebiten.KeyTab, ebiten.KeyHome, ebiten.KeyArrowDown, ebiten.KeyEnter)
	keys(ebiten.KeyTab, ebiten.KeyArrowDown, ebiten.KeyEnter)
	keys(ebiten.KeyTab, ebiten.KeyArrowUp, ebiten.KeySpace)
	if s.Settings.Opponents != 2 || s.Settings.LandSize != 2 || s.Settings.Magic != data.MagicSettingWeak {
		t.Fatal(s.Settings)
	}
	keys(ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyNumpadEnter)
	if s.State != NewGameStateOk {
		t.Fatal(s.State)
	}
}

func TestBookShelfEdges(t *testing.T) {
	for row := range 5 {
		for level := 0; level <= MaxPicks; level++ {
			r := shelfSlot(row, level)
			if r.Empty() || !r.In(image.Rect(182, shelfTop(row), 279, shelfTop(row)+15)) {
				t.Fatal(r)
			}
			for x := r.Min.X; x < r.Max.X; x++ {
				for y := r.Min.Y; y < r.Max.Y; y++ {
					p := image.Pt(x, y)
					if got := shelfLevel(row, p); got != level {
						t.Fatal(p, got, level)
					}
				}
			}
		}
		r := shelfSlot(row, 0).Union(shelfSlot(row, MaxPicks))
		for _, p := range []image.Point{r.Max, r.Min.Sub(image.Pt(1, 0)), r.Min.Sub(image.Pt(0, 1)), image.Pt(r.Max.X, r.Min.Y)} {
			if shelfLevel(row, p) != -1 {
				t.Fatal("Outside", p)
			}
		}
	}
}

func TestBookProposals(t *testing.T) {
	w := WizardCustom{Retorts: []data.Retort{data.RetortMyrran}}
	w.SetMagicLevel(data.LifeMagic, 4)
	if n, why := w.bookChoice(data.NatureMagic, 11); n != 4 || why != "" {
		t.Fatal(n, why)
	}
	if n, why := w.bookChoice(data.DeathMagic, 2); n != 0 || why == "" {
		t.Fatal(n, why)
	}
	if w.TotalBooks() != 4 || w.remainingPicks() != 4 {
		t.Fatal("preview made changes")
	}
	w.SetMagicLevel(data.NatureMagic, 4)
	if n, why := w.bookChoice(data.LifeMagic, 5); n != 4 || why == "" {
		t.Fatal(n, why)
	}
	if n, why := w.bookChoice(data.LifeMagic, 1); n != 1 || why != "" {
		t.Fatal(n, why)
	}
	if n, why := w.bookChoice(data.LifeMagic, 0); n != 0 || why != "" {
		t.Fatal(n, why)
	}
	w.SetMagicLevel(data.LifeMagic, 0)
	w.SetMagicLevel(data.LifeMagic, 0)
	if len(w.Books) != 1 || w.remainingPicks() != 4 {
		t.Fatal("redundant clears left a phantom realm")
	}
	if n, why := w.bookChoice(data.DeathMagic, 11); n != 4 || why != "" {
		t.Fatal(n, why)
	}
}
