package intro

import (
	_ "embed"
	"encoding/json"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
)

const (
	pictureFPS        = 30
	ticksPerPicture   = 60 / pictureFPS
	samplesPerPicture = audio.SampleRate / pictureFPS
)

// The renderer and comparison viewer read this same edit list. Each shot's
// offsets are relative to its first picture. Consecutive pictures can share
// one archive exposure, in particular during the long opening fades.
//
//go:embed cut.json
var editList []byte

type shot struct {
	Start     int
	Exposures []int
	Fade      []int
}

type edit struct {
	FPS, Frames int
	Shots       []shot
	timeline    []cue
}

var cut = readCut()

func readCut() edit {
	var film edit
	if err := json.Unmarshal(editList, &film); err != nil {
		panic(err)
	}
	if film.FPS != pictureFPS || len(film.Shots) != int(SceneFinale)+1 || film.Shots[0].Start != 0 {
		panic("invalid opening edit")
	}
	for scene, s := range film.Shots {
		end := film.Frames
		if scene+1 < len(film.Shots) {
			end = film.Shots[scene+1].Start
		}
		if len(s.Exposures) == 0 || s.Exposures[0] != 0 {
			panic("missing opening exposure")
		}
		for i, at := range s.Exposures {
			until := end
			if i+1 < len(s.Exposures) {
				until = s.Start + s.Exposures[i+1]
			}
			if s.Start+at >= until || until > end {
				panic("invalid opening exposure length")
			}
			for range until - (s.Start + at) {
				film.timeline = append(film.timeline, cue{Scene(scene), i})
			}
		}
		if f := s.Fade; len(f) != 0 && (len(f) != 4 || f[0] < 0 || f[0] > f[1] ||
			f[1] > f[2] || f[2] >= f[3] || f[3] >= end-s.Start) {
			panic("invalid opening fade")
		}
	}
	return film
}

func pictureCount() int {
	return len(cut.timeline)
}

func (at cue) picture() int {
	s := cut.Shots[at.scene]
	return s.Start + s.Exposures[at.index]
}

func (s shot) opacity(picture int) float32 {
	f := s.Fade
	if len(f) == 0 {
		return 1
	}
	n := picture - s.Start
	if n < f[0] || n >= f[3] {
		return 0
	}
	if n < f[1] {
		return float32(n-f[0]) / float32(f[1]-f[0])
	}
	return min(1, float32(f[3]-n)/float32(f[3]-f[2]))
}
