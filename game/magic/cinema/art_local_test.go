//go:build !macbundle && !embedcinema

package cinema

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDevelopmentArt(t *testing.T) {
	project := t.TempDir()
	reels := filepath.Join(project, "game", "magic", "cinema")
	if err := os.MkdirAll(reels, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reels, "study-00.reel"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(reels, "art_local.go")
	trimmed := "example.org/game/magic/cinema/art_local.go"
	for _, tc := range [][3]string{
		{source, "", ""},
		{trimmed, filepath.Join(project, ".build", "checks", "studio"), ""},
		{trimmed, "", filepath.Join(project, "macos", "coverage")},
	} {
		if got := reelDir(tc[0], tc[1], tc[2]); got != reels {
			t.Errorf("%v: got %s, want %s", tc, got, reels)
		}
	}
}
