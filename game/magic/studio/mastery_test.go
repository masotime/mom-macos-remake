package studio

import (
	"bytes"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/mastery"
)

func TestMasteryEnding(t *testing.T) {
	a, err := New(classic(t), Discovery)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	d := rig{a, t}
	take := d.stage.Take()
	take.Scene = Mastery
	take.Sequence = Victory
	if err := a.Inspect(take, 144); err != nil {
		t.Fatal(err)
	}
	d.send(input{})
	d.playing = false
	s := d.stage
	checkLayout(t, a)
	if s.finale == nil || s.ceremony != nil || s.Duration() != mastery.ReignTicks+mastery.FadeTicks || s.phase(144) != "Reign" {
		t.Fatal(s.take.Sequence, s.Duration())
	}
	win, err := s.Soundtrack()
	if err != nil || len(win) != s.Duration()*frameBytes {
		t.Fatal(len(win), err)
	}
	d.pickName(2200, 193, "Sharee")
	d.pickName(2200, 330, "Defeat")
	checkLayout(t, a)
	if s.take.Sequence != Defeat || s.take.Wizard != data.WizardSharee || d.tick != 144 || len(d.fields) != 2 {
		t.Fatal(s.take.Sequence, s.take.Wizard, d.tick)
	}
	loss, err := s.Soundtrack()
	if err != nil || len(loss) != len(win) || bytes.Equal(loss, win) {
		t.Fatal(len(loss), err)
	}
	d.click(670, 57)
	if s.finale != nil || s.take.Scene != Discovery || s.lab == nil {
		t.Fatal("return to discovery")
	}
}

func TestMasteryControls(t *testing.T) {
	d := viewer(t, Discovery)
	d.playing = false
	d.click(1275, 57)
	checkLayout(t, d.App)
	s := d.stage
	if s.take.Scene != Mastery || s.take.Sequence != Invocation || s.ceremony == nil || s.Duration() != 720 || d.playing || s.phase(d.tick) != "Rival" {
		t.Fatal(s.take.Scene, d.tick, s.Duration())
	}
	d.pickName(2220, 470, "Rjak")
	if s.take.Rival != data.WizardRjak || s.take.Wizard != data.WizardMerlin || d.tick != 263 {
		t.Fatal(s.take.Rival, d.tick)
	}
	d.click(2080, 772)
	if s.phase(d.tick) != "Release" {
		t.Fatal("release", d.tick)
	}
	clip, err := s.Soundtrack()
	if err != nil || len(clip) != s.Duration()*frameBytes {
		t.Fatal(len(clip), err)
	}
	d.pickName(2220, 330, "Victory")
	if s.ceremony != nil || s.finale == nil || s.take.Sequence != Victory || d.tick != 144 {
		t.Fatal(s.take.Sequence, d.tick)
	}
	d.pickName(2220, 330, "Invocation")
	if s.finale != nil || s.take.Rival != data.WizardRjak || d.tick != 263 {
		t.Fatal(s.take.Rival, d.tick)
	}
	d.click(670, 57)
	if s.ceremony != nil || s.take.Scene != Discovery || s.lab == nil {
		t.Fatal("return to discovery")
	}
}
