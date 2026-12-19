package music

import (
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
)

// Let the last note ring for the same interval as in a rendered cue.
const releaseTicks = 150

func (m *Music) activeSong() int {
	for i := len(m.songQueue) - 1; i >= 0; i-- {
		if !m.songQueue[i].finished {
			return i
		}
	}
	return -1
}

func (m *Music) resumeQueue() {
	if i := m.activeSong(); i >= 0 {
		m.PlaySong(m.songQueue[i].Choose())
	} else {
		m.Stop()
	}
}

// Update runs on the game thread, including while a prompt owns the input.
// A held arrival, naming prompt or research book can outlast its music.
// Keep its queue slot until PopSong so dismissal won't restart the background.
func (m *Music) Update() {
	if !m.Enabled || (m.oneShot == nil && m.cue == nil) {
		return
	}
	i := m.activeSong()
	if i <= 0 {
		return
	}
	if m.cue != nil {
		// Discovery is a seekable recording. A skip changes its end time.
		if !audio.IsReady() || m.cue.IsPlaying() {
			return
		}
	} else {
		// Use played samples, so buffering and device suspension don't
		// advance a cue while the listener hasn't heard it yet.
		select {
		case p := <-m.oneShot:
			if p.Duration <= 0 || p.Position < p.Duration || p.Total < p.Duration+releaseTicks*time.Second/60 {
				return
			}
		default:
			return
		}
	}
	m.songQueue[i].finished = true
	m.resumeQueue()
}
