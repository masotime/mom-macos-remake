package diplomacy

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestReplyAtDialogueChanges(t *testing.T) {
	var a speaker
	frames := cinema.Reply.Timeline()
	if frames.Start != 0 || frames.Count != 84 || frames.Loop != 0 || frames.Width != 512 || frames.Height != 512 {
		t.Fatalf("unexpected reply timing or dimensions %+v", frames)
	}
	// One greeting, then several page changes in the same breath.
	a.answer(31)
	for now := uint64(31); now <= 530; now++ {
		if now == 49 || now == 65 || now == 160 || now == 181 || now == 395 {
			a.answer(now)
		}
		var want int
		switch {
		case now < 199:
			want = int(now-31) / 2
		case now < 367:
			want = int(now-199) / 2
		case now < 395:
			want = 83
		default:
			want = int(now-395) / 2
		}
		if got := frames.Index(a.tick(now)); got != want {
			t.Fatalf("tick %d showed %d, want %d", now, got, want)
		}
	}
	// Let a conversation sit open for a long time without speaking again.
	if got := frames.Index(a.tick(1 << 42)); got != 83 {
		t.Fatalf("speaker never settled, showing %d", got)
	}
}

func TestSpeakerReturnsToPortrait(t *testing.T) {
	var a speaker
	base := data.WizardRaven
	fallback := a.portrait(base, 0)
	a.open(base)
	if a.actor == nil {
		t.Fatal("missing reply")
	}
	defer a.close()
	a.answer(7)
	for _, now := range []uint64{7, 8, 9, 102, 172, 175, 340} {
		if image := a.portrait(base, now); image == fallback || image.Bounds().Dx() != 512 {
			t.Fatalf("missing audience frame at %d", now)
		}
	}
	a.close()
	if a.actor != nil || a.portrait(base, 350) != fallback {
		t.Fatal("closed audience retained the movie")
	}
}
