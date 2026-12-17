package banish

import (
	"image"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/music"
)

func TestConquestCues(t *testing.T) {
	if Score(true) != music.SongYouLose || Score(false) != music.SongYouWin {
		t.Fatal("reversed conquest scores")
	}
	voices := map[int]int{}
	for base := data.WizardMerlin; base <= data.WizardKali; base++ {
		match := Encounter{Winner: "Merlin", Loser: "Raven", Defender: base}
		voices[match.Scream()]++
		match.Raiders = true
		if match.Scream() >= 0 {
			t.Fatal("raiders fired the spell")
		}
	}
	if voices[34] != 4 || voices[35] != 10 {
		t.Fatal(voices)
	}
	for tick := range Duration {
		a, b := at(tick, false), at(tick, true)
		if b.entry != a.entry || b.charge+b.bolt+b.impact+b.lift+b.light != 0 {
			t.Fatalf("raider at %d: %+v", tick, b)
		}
		if tick <= Approach && a.entry != 0 || tick >= Charge && a.entry != 1 || tick >= Charge+8 && a.reach != 1 {
			t.Fatalf("approach at %d: %+v", tick, a)
		}
		if tick == Strike && (a.bolt != 1 || a.charge < .98 || a.impact == 0) {
			t.Fatalf("missed impact and scream at %+v", a)
		}
		if tick < Ascend && a.lift != 0 || tick >= Aftermath && (a.lift != 1 || a.light != 0) {
			t.Fatalf("ascent at %d: %+v", tick, a)
		}
	}
}

func TestDistinctOutcomes(t *testing.T) {
	match := Encounter{Winner: "Wraith", Loser: "Myra", HumanLoss: true}
	for _, test := range []struct {
		outcome      Outcome
		verb, detail string
	}{
		{Exiled, "banishes", "Spell of Return"},
		{FinalCity, "defeats", "last city"},
		{RealmDissolved, "defeats", "independent"},
	} {
		match.Result = test.outcome
		_, caption := match.report()
		if match.headline() != "Wraith "+test.verb+" Myra" || !strings.Contains(caption, test.detail) {
			t.Fatalf("bad title %s, %s", match.headline(), caption)
		}
	}
	match.Raiders = true
	if match.headline() != "Raiders destroy Myra’s fortress" {
		t.Fatal(match.headline())
	}
}

func TestDefenderMotion(t *testing.T) {
	for _, raiders := range []bool{false, true} {
		last := 0
		for tick := range Duration {
			m := at(tick, raiders)
			box := DefenderDetail(tick, raiders)
			if !box.In(image.Rect(0, 0, 320, 200)) || box.Size() != image.Pt(85, 44) {
				t.Fatalf("bad detail view on tick %d: %v", tick, box)
			}
			if m.defense < last || m.defense > last+1 {
				t.Fatalf("skipped pose on tick %d, from %d to %d", tick, last, m.defense)
			}
			if tick <= Approach && m.defense != 0 || tick == Charge && (m.defense < 16 || m.defense >= 30) {
				t.Fatalf("defender missed approach at %d: %+v", tick, m)
			}
			if tick <= Strike && m.defense > 33 || tick == Strike && m.defense != 33 {
				t.Fatalf("early or missing guard at %d: %+v", tick, m)
			}
			if raiders && tick >= Strike && m.defense != 33 {
				t.Fatalf("raiders should leave the defender cowering at %d", tick)
			}
			if !raiders && tick >= Strike+42 && m.defense != 47 {
				t.Fatalf("expected recoil before the ascent at %d: %+v", tick, m)
			}
			last = m.defense
		}
	}
}

func TestInvalidSelectionPreservesScene(t *testing.T) {
	current := Encounter{Attacker: data.WizardSharee, Defender: data.WizardRaven}
	scene := Scene{encounter: current}
	for _, next := range []Encounter{{Attacker: data.WizardKali + 1}, {Defender: data.WizardKali + 1, Raiders: true}} {
		if scene.Prepare(next) == nil || scene.encounter != current {
			t.Fatalf("invalid selection replaced the current scene: %+v", next)
		}
	}
}
