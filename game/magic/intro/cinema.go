package intro

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/music"
)

const (
	picturesPerExposure = 5
	pictureFPS          = 6 * picturesPerExposure
	pictureWidth        = 2560
	pictureHeight       = 1440
	cutArchiveSHA       = "3c092a724ecf301aaa818600a28923e2ea241527d35f30fd71e3fc445f71563e"
)

// The stream owns the decoder. Pixels are copied into a small ring of
// Go buffers so no AVFoundation sample or Go pointer crosses calls.
type decoder interface {
	read(dst []byte, frame int) bool
	close()
}

// Set on platforms with a native reader. The game does not require FFmpeg.
var openPicture func(path string, width, height, count, fps int) (decoder, error)

func pictureCount() int {
	return exposure(SceneFinale+1, 0) * picturesPerExposure
}

func matchCut(base fs.FS) bool {
	data, err := fs.ReadFile(base, "INTRO.LBX")
	return err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == cutArchiveSHA
}

func picture(base fs.FS) decoder {
	if base == nil || openPicture == nil {
		return nil
	}
	file, err := base.Open("Opening.mp4")
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("Cannot open cinematic: %v", err)
		}
		return nil
	}
	defer file.Close()
	disk, ok := file.(*os.File)
	if !ok || !matchCut(base) {
		// Zip-backed data and alternate edits retain their own introduction.
		return nil
	}
	path, err := filepath.Abs(disk.Name())
	if err != nil {
		return nil
	}
	cinema, err := openPicture(path, pictureWidth, pictureHeight, pictureCount(), pictureFPS)
	if err != nil {
		log.Printf("Using restored opening: %v", err)
		return nil
	}
	log.Printf("Cinematic picture: %dx%d, %d fps, %d frames", pictureWidth, pictureHeight, pictureFPS, pictureCount())
	return cinema
}

// Return the first exposure to resume from if reading the movie fails.
// The current picture, the channel and the producer each have distinct
// storage. A send must complete before the producer can reuse an old slot.
func streamPicture(ctx context.Context, movie decoder, frames chan<- frame, bounds image.Rectangle) cue {
	defer movie.close()
	ring := make([]*image.RGBA, cap(frames)+2)
	done := cue{scene: SceneFinale + 1}
	n := 0
	for scene, count := range exposures {
		for i := range count {
			for range picturesPerExposure {
				if ctx.Err() != nil {
					return done
				}
				slot := n % len(ring)
				if ring[slot] == nil {
					ring[slot] = image.NewRGBA(bounds)
				}
				im := ring[slot]
				if !movie.read(im.Pix, n) {
					log.Printf("Cinematic picture ended at %d. Resuming scene %d exposure %d", n, scene+1, i)
					return cue{Scene(scene), i}
				}
				next := frame{scene: Scene(scene), index: i, count: count, picture: im, restored: true, rendered: true}
				select {
				case frames <- next:
				case <-ctx.Done():
					return done
				}
				n++
			}
		}
	}
	return done
}

func readMix(base fs.FS) ([]byte, error) {
	file, err := base.Open("Opening.f32")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	want := exposure(SceneFinale+1, 0) * samplesPerExposure * 8
	if stat.Size() != int64(want) {
		return nil, fmt.Errorf("expected %d soundtrack bytes, found %d", want, stat.Size())
	}
	track := make([]byte, want)
	_, err = io.ReadFull(file, track)
	return track, err
}

// StartSoundtrack runs after the decoder opens, just before starting the
// game clock. The new cut uses one sample-accurate premix from the private
// bundle. All other openings still use their live MIDI and effect players.
func (intro *Intro) StartSoundtrack(m *music.Music) {
	intro.Muted = !m.Enabled
	if intro.Muted {
		return
	}
	if intro.rendered && audio.Context != nil {
		track, err := readMix(intro.cache.Base)
		if err == nil {
			intro.score, err = music.NewCuePlayer(track)
		}
		if err == nil {
			m.Stop()
			intro.score.SetVolume(m.GetVolume())
			intro.score.Play()
			log.Printf("Cinematic soundtrack: mixed score and %d cues", len(sounds))
			return
		}
		log.Printf("Using live opening sound: %v", err)
	}
	m.PlaySong(music.SongIntro)
}
