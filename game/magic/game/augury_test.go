package game

import (
	"errors"
	"testing"
)

func TestAuguryDismissalStaysWithAnnouncement(t *testing.T) {
	for _, skip := range []int{0, 1, 5, 7} {
		var g Game
		tick := 0
		advance := func() error { tick++; return nil }
		pressed := func() bool { return tick == skip }
		finished := g.auguryFrames(7, advance, pressed)
		if skip == 0 {
			if !finished || tick != 7 || g.Counter != 7 {
				t.Fatalf("timed fade finished=%v at tick %d, counter %d", finished, tick, g.Counter)
			}
		} else if finished || pressed() || tick != skip+1 || int(g.Counter) != skip {
			t.Fatalf("skip on tick %d returned finished=%v at tick %d, counter %d", skip, finished, tick, g.Counter)
		}
	}
}

func TestAuguryStopsBeforeReadingInputOnShutdown(t *testing.T) {
	var g Game
	stop := func() error { return errors.New("exit") }
	if g.auguryFrames(90, stop, func() bool { t.Fatal("read input after exit"); return false }) {
		t.Fatal("interrupted announcement advanced to the next phase")
	}
}
