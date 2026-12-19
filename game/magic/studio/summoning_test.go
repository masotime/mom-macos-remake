package studio

import (
	"bytes"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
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
	d.seek(58)
	d.pickName(2200, 470, "detect")
	if d.tick != 58 || s.arrival.ReportedBy != "Merlin" || s.arrival.Location != "" || s.arrival.Counter != 0 ||
		s.Duration() != 401 || s.phase(d.tick) != "Rising" || !s.take.Report || s.take.Short {
		t.Fatal("missing full Detect Magic sequence", d.tick, s.arrival.ReportedBy, s.arrival.Counter, s.Duration())
	}
	d.seek(352)
	d.pickName(2200, 470, "short")
	checkLayout(t, d.App)
	if d.tick != 52 || s.take.Wizard != data.WizardMerlin || s.arrival.ReportedBy != "Merlin" || !s.take.Short || s.Duration() != 101 || s.arrival.Counter != summon.ShortStart || s.phase(d.tick) != "Release" {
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

func TestSummoningScores(t *testing.T) {
	d := viewer(t, Discovery)
	s := d.stage
	var scores [][]byte
	for i, name := range []string{"War Bears", "Giant Spiders", "Stone Giant", "Great Wyrm"} {
		guest := units.GetUnitByName(name).Index
		tier, ok := s.summoningTier(guest)
		if !ok || int(tier) != i || int(summon.Score(tier)) != 13+i {
			t.Fatal(name, tier, summon.Score(tier))
		}
		if err := s.SetTake(Take{Scene: Summoning, Guest: guest}); err != nil {
			t.Fatal(err)
		}
		buf, err := s.Soundtrack()
		if err != nil || silent(buf) || len(buf) != s.Duration()*frameBytes {
			t.Fatal(name, len(buf), err)
		}
		for _, prev := range scores {
			if bytes.Equal(buf, prev) {
				t.Fatalf("%s reused an earlier cue", name)
			}
		}
		scores = append(scores, buf)
	}
	matched := 0
	for _, sp := range s.spells.Spells {
		if !sp.IsSummoning() {
			continue
		}
		guest := units.GetUnitByName(sp.Name)
		if tier, ok := s.summoningTier(guest.Index); !ok || !arrivalUnit(guest) || tier != sp.Rarity {
			t.Fatal(sp.Name, tier, ok, sp.Rarity)
		}
		matched++
	}
	if matched != 41 {
		t.Fatal("unexpected summoning spell count", matched)
	}
	for _, key := range []int{skin.UnknownHero, skin.UnknownHeroine, skin.UnknownChampion, skin.UnknownArtifact} {
		if tier, ok := s.summoningTier(key); !ok || tier != spellbook.SpellRarityVeryRare {
			t.Fatal(key, tier)
		}
	}
}
