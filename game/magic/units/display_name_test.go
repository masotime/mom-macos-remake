package units

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestDisplayNames(t *testing.T) {
	for _, tc := range []struct {
		u    Unit
		want string
	}{
		{OrcSwordsmen, "Orc Swordsmen"},
		{HighElfSwordsmen, "High Elf Swordsmen"},
		{HighMenSpearmen, "High Men Spearmen"},
		{OrcSettlers, "Orc Settlers"},
		{Longbowmen, "Longbowmen"},
		{ElvenLord, "Elven Lords"},
		{WereWolf, "Werewolves"},
		{DoomDrake, "Doom Drakes"},
		{GreatWyrm, GreatWyrm.Name},
		{HeroTorin, HeroTorin.Name},
		{Unit{Race: data.RaceOrc, Name: "Orc Swordsmen"}, "Orc Swordsmen"},
		{Unit{Race: data.RaceFantastic, Name: "Swordsmen"}, "Swordsmen"},
	} {
		u := MakeOverworldUnit(tc.u, 0, 0, data.PlaneArcanus)
		for _, name := range []string{tc.u.DisplayName(), DisplayName(u), u.GetFullName()} {
			if name != tc.want {
				t.Errorf("%s %s displayed as %q, want %q", tc.u.Race, tc.u.Name, name, tc.want)
			}
		}
		if u.GetName() != tc.u.Name {
			t.Errorf("roster key changed for %q", tc.u.Name)
		}
	}
	u := MakeOverworldUnit(OrcSwordsmen, 0, 0, data.PlaneArcanus)
	u.Undead = true
	if name := DisplayName(u); name != "Orc Swordsmen" {
		t.Fatalf("lost original race after reanimation: %s", name)
	}
}
