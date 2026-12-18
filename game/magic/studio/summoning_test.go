package studio

import (
	"bytes"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestSummoningControls(t *testing.T) {
	d := viewer(t, Discovery)
	d.playing = false
	d.click(455, 57)
	s := d.stage
	checkLayout(t, d.App)
	if s.take.Scene != Summoning || s.arrival == nil || s.take.Guest != units.FireGiant.Index || s.Duration() != 401 || s.phase(d.tick) != "Arrival" || s.lab != nil {
		t.Fatal(s.take.Scene, s.take.Guest, d.tick, s.Duration())
	}
	if s.arrival.Cache != nil || s.arrival.Background != nil || s.arrival.SummonPic != nil {
		t.Fatal("studio opened the Classic summon animation")
	}
	seen := make(map[int]bool)
	for _, item := range d.fields[1].items {
		if seen[item.key] || skin.Arrival(item.key) == nil {
			t.Fatal("duplicate or missing", item)
		}
		seen[item.key] = true
	}
	if len(seen) != 48 {
		t.Fatal(len(seen), "summons")
	}
	basic, err := s.Soundtrack()
	if err != nil || len(basic) != s.Duration()*frameBytes || silent(basic) {
		t.Fatal(len(basic), err)
	}
	d.pickName(2200, 330, "Sky Drake")
	if s.take.Guest != units.SkyDrake.Index || d.tick != 145 {
		t.Fatal(s.take.Guest, d.tick)
	}
	d.pickName(2200, 330, "artifact")
	rare, err := s.Soundtrack()
	if err != nil || len(rare) != len(basic) || bytes.Equal(rare, basic) || silent(rare) {
		t.Fatal(len(rare), err)
	}
	d.seek(352)
	d.pickName(2200, 470, "short")
	checkLayout(t, d.App)
	if d.tick != 52 || s.take.Wizard != data.WizardMerlin || !s.take.Short || s.Duration() != 101 || s.arrival.Counter != summon.ShortStart || s.phase(d.tick) != "Release" {
		t.Fatal(d.tick, s.take.Short, s.Duration(), s.arrival.Counter)
	}
	d.pickName(2200, 470, "full")
	if d.tick != 352 || s.take.Short || s.arrival.Counter != 0 {
		t.Fatal(d.tick, s.take.Short)
	}
	d.click(670, 57)
	if s.arrival != nil || s.lab == nil || s.take.Scene != Discovery {
		t.Fatal("summoning actor survived the return to discovery")
	}
}
