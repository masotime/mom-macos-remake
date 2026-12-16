package studio

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestStudioTabsAndTour(t *testing.T) {
	d := viewer(t, Combat)
	d.click(719, 57)
	if d.stage.take.Preview.Name != "Warp Creature" || !d.playing || d.tick != 0 {
		t.Fatal("opening effect")
	}
	d.send(input{space: true})
	d.send(input{find: true})
	d.send(input{text: "call light", enter: true})
	if d.menu != nil || d.stage.take.Preview.Name != "Call Lightning" || d.playing || d.stage.phase(d.tick) != "Cast" {
		t.Fatal("paused search", d.stage.take.Preview.Name, d.tick)
	}
	d.pickName(2210, 335, "5 on one")
	checkLayout(t, d.App)
	d.click(2180, 1264)
	if d.stage.phase(d.tick) != "Bolt 5" {
		t.Fatal("could not inspect fifth bolt", d.stage.phase(d.tick))
	}
	d.send(input{tab: 3})
	d.pickName(2200, 190, "stoning gaze")
	if d.stage.take.Preview.Name != "Stoning Gaze" || d.stage.take.tab() != abilitiesTab {
		t.Fatal("ability")
	}
	d.send(input{tab: 1})
	if !d.stage.take.Actor.Equals(units.Longbowmen) || d.stage.take.View.Motion != combat.Shoot {
		t.Fatal("unit tab lost its setup")
	}
	d.send(input{tab: 2})
	if d.stage.take.Preview.Name != "Call Lightning" || d.stage.take.Preview.Variant != 3 {
		t.Fatal("lost variant")
	}
	d.send(input{vertical: -1})
	if d.stage.take.Preview.Name != "Call Chaos" {
		t.Fatal("back one")
	}
	d.send(input{vertical: 1})
	d.send(input{tour: true})
	if !d.tour || !d.playing || d.tick != 0 {
		t.Fatal("tour should start immediately")
	}
	for i := range len(spellEffects) {
		prev := d.fields[0]
		d.seek(d.stage.length - 1)
		d.send(input{})
		if d.fields[0].selected != prev.next(1) || d.tick != 0 || !d.playing {
			t.Fatalf("tour stalled at %d", i)
		}
	}
	if d.stage.take.Preview.Name != "Call Lightning" {
		t.Fatal("tour did not wrap")
	}
	d.send(input{loop: true})
	if !d.loop || d.tour {
		t.Fatal("loop should exit the tour")
	}
}

func TestEveryStudioEffect(t *testing.T) {
	d := viewer(t, Combat)
	count := 0
	for tab, list := range map[int][]combat.Effect{spellsTab: spellEffects, abilitiesTab: skillEffects, statusTab: statusEffects} {
		d.send(input{tab: tab + 1})
		for i, e := range list {
			if err := d.pick(d.fields[0], i); err != nil {
				t.Fatal(err)
			}
			for variant := range e.Variants() {
				if tab == spellsTab && d.fields[1].label == "Outcome" {
					if err := d.pick(d.fields[1], variant); err != nil {
						t.Fatal(err)
					}
				}
				p := d.stage.take.Preview
				if p.Effect != e || p.Variant != variant || d.fields[0].selected != i || p.Duration() != d.stage.length {
					t.Fatal("mismatched effect", e.Name, variant)
				}
				for _, f := range d.fields {
					if f.selected < 0 || f.selected >= len(f.items) {
						t.Fatal(e.Name, f.label)
					}
				}
				if u, ok := p.Summon(); ok && !u.Equals(d.stage.take.Actor) {
					t.Fatal("wrong summon", e.Name)
				}
				checkLayout(t, d.App)
				count++
			}
		}
	}
	t.Logf("%d spells, %d abilities, %d statuses, %d takes", len(spellEffects), len(skillEffects), len(statusEffects), count)
}

func TestCastAndStatusControls(t *testing.T) {
	d := viewer(t, Combat)
	d.click(1020, 51)
	d.send(input{space: true})
	d.pickName(2210, 338, "warp creature resistance")
	if p := d.stage.take.Preview; p.Status != data.UnitEnchantmentHeroism || p.Also != data.UnitCurseWarpCreatureResistance {
		t.Fatal("wrong pairing", p)
	}
	d.pickName(2210, 192, "Holy Weapon")
	if p := d.stage.take.Preview; p.Also != data.UnitCurseWarpCreatureResistance || p.Status != data.UnitEnchantmentHolyWeapon {
		t.Fatal("lost the curse", p)
	}
	d.pickName(2210, 192, "warp creature resistance")
	if d.stage.take.Preview.Also != 0 || d.fields[1].selected != 0 {
		t.Fatal("same status twice")
	}
	d.send(input{tab: 2})
	d.pickName(2210, 455, "orc cavalry")
	d.pickName(2210, 192, "air elemental")
	if !d.stage.take.Actor.Equals(units.AirElemental) {
		t.Fatal("wrong summon")
	}
	d.pickName(2210, 192, "Recall Hero")
	if d.stage.take.Actor.Race != data.RaceHero {
		t.Fatal("wrong recall subject")
	}
	d.pickName(2210, 192, "Fireball")
	if !d.stage.take.Actor.Equals(units.OrcCavalry) {
		t.Fatal("lost original company")
	}
}

func TestEffectAudio(t *testing.T) {
	s, err := newStage(classic(t), Combat)
	if err != nil {
		t.Fatal(err)
	}
	defer s.closeScene()
	for _, list := range [][]combat.Effect{spellEffects, skillEffects} {
		for _, e := range list {
			a := s.take
			a.ChooseEffect(e)
			if e.Name == "Call Lightning" {
				a.Preview.Variant = 2
			}
			if err := s.SetTake(a); err != nil {
				t.Fatal(err)
			}
			out, err := s.Soundtrack()
			if err != nil {
				t.Error(err)
				continue
			}
			start := a.Preview.SoundTicks()[0] * frameBytes
			if len(out) != s.length*frameBytes || !silent(out[:start]) || silent(out[start:]) {
				t.Error("missing or mistimed audio", e.Name)
			}
			if ticks := a.Preview.SoundTicks(); len(ticks) > 1 && silent(out[ticks[len(ticks)-1]*frameBytes:]) {
				t.Error("missing final bolt")
			}
		}
	}
}
