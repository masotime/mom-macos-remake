//go:build macbundle

// Package hdresources locates art in an independently signed macOS app.
// A build with this tag has an exact copy of the default embed inputs at
// Contents/Resources/Art. Never depend on the checkout or working directory.
package hdresources

import (
	"io/fs"
	"os"
	"path/filepath"
)

func Art(group string) fs.FS {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	return os.DirFS(filepath.Join(filepath.Dir(exe), "..", "Resources", "Art", group))
}
