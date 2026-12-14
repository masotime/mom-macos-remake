// Extract one private working copy of the supplied movie using the game's
// own delta-frame decoder. The build tool never changes the LBX files.
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/kazzmir/master-of-magic/game/magic/intro"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func extract(folder, dest string) error {
	movie, err := lbx.MakeLbxCache(os.DirFS(folder)).GetLbxFile("intro.lbx")
	if err != nil {
		return err
	}
	for scene := range movie.TotalEntries() {
		frames, err := movie.ReadImages(scene)
		if err != nil {
			return err
		}
		for n, frame := range frames {
			path := filepath.Join(dest, fmt.Sprintf("%02d-%02d-%s.png", scene, n, intro.FrameKey(frame)))
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			err = png.Encode(f, frame)
			closeErr := f.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	return nil
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("expected game data directory and output directory")
	}
	if err := extract(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}
