//go:build !macbundle && !embedcinema

package cinema

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// The signed game and studio get their own resource directory in art_bundle.go.
// Development builds can pick up an artist's new take without recompilation.
var files = developmentArt()

func developmentArt() fs.FS {
	_, source, _, _ := runtime.Caller(0)
	exe, _ := os.Executable()
	cwd, _ := os.Getwd()
	return os.DirFS(reelDir(source, exe, cwd))
}

func reelDir(source, exe, cwd string) string {
	hasArt := func(dir string) bool {
		info, err := os.Stat(filepath.Join(dir, "study-00.reel"))
		return err == nil && info.Mode().IsRegular()
	}
	if filepath.IsAbs(source) && hasArt(filepath.Dir(source)) {
		return filepath.Dir(source)
	}
	// With -trimpath the source is a module path. Look for a checkout
	// containing the executable (e.g. .build), then the working directory.
	for _, dir := range []string{filepath.Dir(exe), cwd} {
		for filepath.IsAbs(dir) {
			root := filepath.Join(dir, "game", "magic", "cinema")
			if hasArt(root) {
				return root
			}
			up := filepath.Dir(dir)
			if up == dir {
				break
			}
			dir = up
		}
	}
	// Keep commands which never play a movie usable without HD artwork.
	return filepath.Join(cwd, "game", "magic", "cinema")
}
