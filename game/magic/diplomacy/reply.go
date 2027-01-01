package diplomacy

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// One speaker per audience. Keep the decoder alive through offers, nested
// menus and the fade, and release it even on cancellation of the coroutine.
type speaker struct {
	actor      *cinema.Actor
	start, end uint64
	speech     playback
}

func (s *speaker) open(base data.WizardBase) {
	actor, err := cinema.Open(cinema.Reply, base)
	if err != nil {
		log.Printf("Unable to open the audience for wizard %d: %v", base, err)
		return
	}
	s.actor = actor
}

func (s *speaker) close() {
	s.actor.Close()
	*s = speaker{}
}

// A second click must not cut from an open mouth back to the first frame.
// If less than half a phrase remains, continue with one more at the next
// breath. Several clicks in quick succession never build up a queue.
func (s *speaker) answer(now uint64) {
	duration := uint64(2 * cinema.Reply.Timeline().Count)
	if len(s.speech.frames) > 0 || now >= s.end {
		s.start, s.end = now, now+duration
	} else if s.end-now <= duration/2 {
		s.end += duration
	}
}

func (s *speaker) tick(now uint64) int {
	if len(s.speech.frames) > 0 {
		return 2 * s.speech.exposure()
	}
	duration := uint64(2 * cinema.Reply.Timeline().Count)
	if now >= s.end {
		return int(duration - 1)
	}
	if now <= s.start {
		return 0
	}
	return int((now - s.start) % duration)
}

func (s *speaker) portrait(base data.WizardBase, now uint64) *ebiten.Image {
	if s.actor == nil {
		return skin.WizardMedallion(int(base))
	}
	picture, _, _ := s.actor.At(s.tick(now))
	return picture
}
