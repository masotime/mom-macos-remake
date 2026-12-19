package studio

import (
	"bytes"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestTownSpellControls(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	d := viewer(t, Discovery)
	d.pickName(2200, 740, "chaos channels")
	d.click(825, 57)
	checkLayout(t, d.App)
	if d.stage.take.Scene != TownMagic || d.stage.take.TownSpell != "Wall of Fire" {
		t.Fatal("missing town spell tab")
	}
	d.pickName(2200, 192, "stream of life")
	d.pickName(2200, 330, "Freya")
	d.pickName(2200, 470, "enchanted port")
	d.pickName(2200, 605, "Dwarf")
	d.pickName(2200, 744, "Myrror")
	checkLayout(t, d.App)
	a := d.stage.take
	if a.TownSpell != "Stream of Life" || a.TownCaster != "Freya" || a.TownLayout != 2 || a.Race != data.RaceDwarf || a.Plane != data.PlaneMyrror {
		t.Fatalf("incorrect choices %+v", a)
	}
	d.send(input{end: true})
	d.send(input{home: true})
	if d.playing || d.tick != 0 || d.stage.phase(d.tick) != "Before" {
		t.Fatal("rewind", d.tick)
	}
	d.click(665, 57)
	if d.stage.take.Scene != Discovery || d.stage.take.Spell.Name != "Chaos Channels" || d.stage.townCast != nil {
		t.Fatal("lost discovery choices or retained town")
	}
	d.click(825, 57)
	if d.stage.take.TownCaster != "Freya" || d.stage.townCast.spell.Name != "Stream of Life" {
		t.Fatal("lost town choices")
	}
}

func TestTownSpellCatalogue(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	d := viewer(t, TownMagic)
	s := d.stage
	if len(townNames) != 29 {
		t.Fatal("expected all town effects including each ward")
	}
	for i, name := range townNames {
		a := s.Take()
		a.TownSpell = name
		a.TownLayout = i % len(townLayouts)
		a.Plane = data.Plane(i % 2)
		if err := s.SetTake(a); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if s.phase(cityview.TownSpellCue) != "Cast" || s.phase(cityview.TownSpellSettled) != "After" {
			t.Fatal("timing", name)
		}
		out, err := s.Soundtrack()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		music, err := s.musicClip()
		cue := cityview.TownSpellCue * frameBytes
		if err != nil || len(out) != s.Duration()*frameBytes || !bytes.Equal(music[:cue], out[:cue]) || bytes.Equal(music[cue:], out[cue:]) || len(s.sound.last.pcm)*2 > len(out)-cue {
			t.Fatalf("%s: wrong cue or truncated sound (sample bytes %d, available %d)", name, len(s.sound.last.pcm)*2, len(out)-cue)
		}
	}
	a := s.Take()
	a.FullMusic = true
	if err := s.SetTake(a); err != nil {
		t.Fatal(err)
	}
	if buf, err := s.cue(); err != nil || len(buf) > s.Duration()*frameBytes {
		t.Fatal("incomplete score", err)
	}
	a.TownSpell = "Not a town spell"
	if err := s.SetTake(a); err == nil {
		t.Fatal("accepted an unknown spell")
	}
}
