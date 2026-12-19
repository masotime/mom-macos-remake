package music

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestHeldPromptResumesOnce(t *testing.T) {
	// The empty cache exercises the queue without starting an audio device.
	m := MakeMusic(lbx.MakeLbxCache(fstest.MapFS{}))
	defer m.Stop()
	m.PushSong(SongBackground2)
	m.PushSong(SongNewOutpost)
	tick := make(chan PlaybackProgress, 1)
	m.oneShot = tick
	oneShot := m.done
	for _, p := range []PlaybackProgress{
		{Duration: time.Second, Total: 30 * time.Second},                       // stalled before reaching the end
		{Duration: time.Second, Position: time.Second, Total: 2 * time.Second}, // still ringing
	} {
		tick <- p
		m.Update()
		if m.done != oneShot || m.activeSong() != 1 {
			t.Fatal("cue interrupted")
		}
	}
	tick <- PlaybackProgress{Duration: time.Second, Position: time.Second, Total: 4 * time.Second}
	m.Update()
	resumed := m.done
	if resumed == oneShot || m.activeSong() != 0 || len(m.songQueue) != 2 || m.oneShot != nil {
		t.Fatal("did not resume the underlying loop during a held prompt")
	}
	m.Update()
	m.PopSong()
	if m.done != resumed || m.activeSong() != 0 || len(m.songQueue) != 1 {
		t.Fatal("closing a finished prompt restarted or removed the underlying loop")
	}
	m.PushSong(SongCommonSummoningSpell)
	m.PopSong()
	if m.activeSong() != 0 || m.oneShot != nil {
		t.Fatal("skipped summon left an active timer")
	}
	m.ClearSongQueue()
	if len(m.songQueue) != 0 || m.done.Err() == nil {
		t.Fatal("campaign left music playing")
	}
}

func TestCampaignMusicStack(t *testing.T) {
	m := MakeMusic(nil)
	m.SetMusicEnabled(false)
	for range 4 {
		m.PushSongs(SongBackground1, SongBackground2, SongBackground3)
		m.PushSong(SongLearnSpell)
		m.songQueue[1].finished = true
		m.PushSong(SongCombat1)
		if m.activeSong() != 2 {
			t.Fatal("lost temporary theme")
		}
		m.PopSong()
		if m.activeSong() != 0 {
			t.Fatal("replayed an exhausted cue")
		}
		m.ClearSongQueue()
		if m.activeSong() != -1 || m.Enabled {
			t.Fatal("old campaign or mute state leaked")
		}
	}
}
