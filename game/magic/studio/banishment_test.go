package studio

import (
	"bytes"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestBanishmentControls(t *testing.T) {
	d := viewer(t, Discovery)
	d.click(400, 720)
	d.click(1140, 57)
	checkLayout(t, d.App)
	s := d.stage
	if s.take.Scene != Banishment || s.phase(d.tick) != "Strike" || d.playing || s.Duration() != banish.Duration {
		t.Fatal("wrong chamber or pose", d.tick)
	}
	revision, tick := s.revision, d.tick
	for i, x := range []int{2046, 2240, 2433} {
		d.click(x, 979)
		view, inset := d.chamberDetail()
		if view != i || !inset.In(image.Rect(0, 0, 320, 200)) || s.revision != revision || d.tick != tick || d.playing {
			t.Fatalf("detail %d moved the take or chose a bad crop: %d %v", i, view, inset)
		}
	}
	d.click(2046, 979)
	d.pickName(2220, 193, "Raven")
	d.pickName(2220, 330, "Ariel")
	d.pickName(2220, 470, "last city")
	d.pickName(2220, 610, "Defender")
	duel := s.take.Duel
	if duel.Result != banish.FinalCity || duel.Attacker != data.WizardRaven || duel.Loser != "Ariel" || !duel.HumanLoss || duel.Scream() != 34 || d.tick != 221 {
		t.Fatal(duel, d.tick)
	}
	d.click(2040, 910)
	if s.phase(d.tick) != "Ascent" {
		t.Fatal("missing chapter", d.tick)
	}
	d.pickName(2220, 193, "Raiders")
	checkLayout(t, d.App)
	if !s.take.Duel.Raiders || len(s.marks) != 6 || s.take.Duel.Scream() != -1 || len(d.fields[3].items) != 1 {
		t.Fatal("raider magic")
	}
	if view, _ := d.chamberDetail(); view != defenderView {
		t.Fatal("no casting hand for raiders")
	}
	for i, want := range []string{"Shield", "Look up", "Yield", "Outcome"} {
		d.click(2040+294*(i%2), 838+72*(i/2))
		if s.phase(d.tick) != want || s.take.Duel.Scream() >= 0 {
			t.Fatal("wrong guard detail", d.tick, s.phase(d.tick))
		}
	}
	d.click(2350, 979)
	if view, _ := d.chamberDetail(); view != feetView {
		t.Fatal("missing feet close-up for raiders")
	}
	d.click(720, 55)
	d.click(1140, 57)
	if !s.take.Duel.Raiders || s.take.Duel.Loser != "Ariel" || s.phase(d.tick) != "Look up" {
		t.Fatal("lost roles")
	}
}

func TestBanishmentScore(t *testing.T) {
	s, err := newStage(classic(t), Banishment)
	if err != nil {
		t.Fatal(err)
	}
	defer s.closeScene()
	for _, loss := range []bool{true, false} {
		take := s.Take()
		take.Duel.Raiders = false
		take.Duel.HumanLoss = loss
		take.FullMusic = true
		if err = s.SetTake(take); err != nil {
			t.Fatal(err)
		}
		t.Logf("loss %v studio duration %d frames", loss, s.Duration())
		before, err := s.musicClip()
		if err != nil {
			t.Fatal(err)
		}
		mix, err := s.Soundtrack()
		if err != nil || len(mix) != s.Duration()*frameBytes || silent(mix) {
			t.Fatal(err, len(mix))
		}
		start := banish.Strike * frameBytes
		if !bytes.Equal(before[:start], mix[:start]) || bytes.Equal(before[start:], mix[start:]) {
			t.Fatal("scream must start at impact")
		}
		if loss {
			take.Duel.Raiders = true
			if err = s.SetTake(take); err != nil {
				t.Fatal(err)
			}
			mix, err = s.Soundtrack()
			if err != nil || !bytes.Equal(mix, before) {
				t.Fatal("unexpected raider voice", err)
			}
		}
	}
}
