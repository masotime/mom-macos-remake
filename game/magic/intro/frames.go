package intro

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"log"

	"github.com/kazzmir/master-of-magic/lib/lbx"
	"golang.org/x/image/draw"
)

// FrameKey lets repeated exposures share one restored frame. A different
// palette or a modded scene cannot pick up a stale frame by index.
func FrameKey(src *image.Paletted) string {
	h := sha256.New()
	h.Write(src.Pix)
	for _, c := range src.Palette {
		r, g, b, a := c.RGBA()
		h.Write([]byte{byte(r >> 8), byte(g >> 8), byte(b >> 8), byte(a >> 8)})
	}
	return hex.EncodeToString(h.Sum(nil))
}

type frame struct {
	scene        Scene
	index, count int
	picture      *image.RGBA
	restored     bool
	rendered     bool
}

func readHD(base fs.FS, key string, bounds image.Rectangle) (*image.RGBA, error) {
	file, err := base.Open("IntroHD/" + key + ".png")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	im, err := png.Decode(file)
	if err != nil {
		return nil, err
	}
	rgba, ok := im.(*image.RGBA)
	if !ok || rgba.Bounds() != bounds {
		return nil, fmt.Errorf("unexpected HD frame format %T %v", im, im.Bounds())
	}
	return rgba, nil
}

func decode(base fs.FS, src *image.Paletted, key string, hd bool) (*image.RGBA, bool) {
	r := src.Bounds()
	if hd {
		r = image.Rect(0, 0, 4*r.Dx(), 4*r.Dy())
		if im, err := readHD(base, key, r); err == nil {
			return im, true
		} else if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("Unable to read restored frame %s: %v", key, err)
		}
		// An unpackaged build, a custom archive, or an incomplete restoration
		// should still play the entire film without nearest-neighbor blocks.
		dst := image.NewRGBA(r)
		draw.CatmullRom.Scale(dst, r, src, src.Bounds(), draw.Src, nil)
		return dst, false
	}
	dst := image.NewRGBA(r)
	draw.Draw(dst, r, src, r.Min, draw.Src)
	return dst, false
}

// Decode only the current LBX scene and a bounded number of upcoming HD
// frames. All graphics and sound operations stay on the game's update path.
func stream(ctx context.Context, movie *lbx.LbxFile, base fs.FS, hd bool, cinema decoder, frames chan<- frame) {
	defer close(frames)
	var resume cue
	if cinema != nil {
		resume = streamPicture(ctx, cinema, frames, image.Rect(0, 0, pictureWidth, pictureHeight))
	}
	for scene := int(resume.scene); scene < movie.TotalEntries(); scene++ {
		if ctx.Err() != nil {
			return
		}
		images, err := movie.ReadImages(scene)
		if err != nil || len(images) == 0 {
			log.Printf("Skipping unreadable opening scene %d: %v", scene, err)
			continue
		}
		var previous string
		next := frame{scene: Scene(scene), count: len(images)}
		for i, src := range images {
			if Scene(scene) == resume.scene && i < resume.index {
				continue
			}
			if ctx.Err() != nil {
				return
			}
			key := FrameKey(src)
			if key != previous {
				next.picture, next.restored = decode(base, src, key, hd)
				previous = key
			}
			next.index = i
			select {
			case frames <- next:
			case <-ctx.Done():
				return
			}
		}
	}
}
