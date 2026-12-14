package score

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"os"
	"path/filepath"
	"testing"
)

func TestScoreRules(t *testing.T) {
	r := Report{Won: true, Spells: 3, Citizens: 9, Turn: 1001}
	for _, tc := range []struct {
		d    data.DifficultySetting
		want int
	}{
		{data.DifficultyIntro, 2}, {data.DifficultyEasy, 3}, {data.DifficultyAverage, 5}, {data.DifficultyHard, 10}, {data.DifficultyExtreme, 12}, {data.DifficultyImpossible, 15}} {
		r.Calculate(tc.d, true)
		if r.TimeBonus != -2 || r.Points != tc.want {
			t.Fatal(tc, r)
		}
	}
	r.Calculate(data.DifficultyAverage, false)
	if r.TimeBonus != 0 || r.Points != 7 {
		t.Fatal(r)
	}
}

func TestHall(t *testing.T) {
	file := filepath.Join(t.TempDir(), File)
	if h, err := Read(file); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
	for i := 1; i <= 11; i++ {
		h, pos, err := Record(file, Entry{Name: "First", Points: i * 1000})
		if err != nil || len(h) != min(i, 10) || pos != 0 {
			t.Fatal(h, pos, err)
		}
	}
	if _, pos, err := Record(file, Entry{Points: 2000}); err != nil || pos != -1 {
		t.Fatal(pos, err)
	}
	if _, pos, err := Record(file, Entry{Name: "Second", Points: 9000}); err != nil || pos != 3 {
		t.Fatal(pos, err)
	}
	h, err := Read(file)
	if err != nil || len(h) != 10 || h[2].Name != "First" || h[3].Name != "Second" || h[9].Points != 3000 || h[2].Percent() != 112 {
		t.Fatal(h, err)
	}
	if err := os.WriteFile(file, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Record(file, Entry{Points: 500}); err == nil {
		t.Fatal("overwrote unreadable file")
	}
	if raw, err := os.ReadFile(file); err != nil || string(raw) != "damaged" {
		t.Fatal(err, string(raw))
	}
}

func TestUnrankedResults(t *testing.T) {
	t.Chdir(t.TempDir())
	// A late Mastery victory can earn fewer than zero points.
	r := Report{Won: true, Mastery: true, Turn: 1355, Spells: 55, Citizens: 93, Banished: 2, Fame: 24}
	r.Calculate(data.DifficultyAverage, true)
	pages := Results(r, true)
	if r.TimeBonus != -710 || r.Points != -211 || r.Percent() != -2 || pages.Notice != "Only positive scores enter the Hall of Fame." || len(pages.Entries) != 0 {
		t.Fatal(r, pages)
	}
	if _, err := os.Stat(File); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for i := 1; i <= 10; i++ {
		r.Points = i * 100
		if page := Results(r, true); page.Notice != "" || page.Highlight != 0 {
			t.Fatal(page)
		}
	}
	r.Points = 100
	if p := Results(r, true); p.Notice != "Beat 100 points to enter the top ten." || p.Highlight != -1 {
		t.Fatal(p)
	}
	if h, pos, err := Record(filepath.Join("missing", File), r.Entry); err == nil || pos != -1 || len(h) != 0 {
		t.Fatal("displayed an unsaved score", h, pos, err)
	}
}
