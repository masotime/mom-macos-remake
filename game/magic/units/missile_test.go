package units

import "testing"

func TestMissileRoster(t *testing.T) {
	for _, u := range AllUnits {
		if (u.Missile != NoMissile) != (u.RangedAttackPower > 0) {
			t.Errorf("%s %s shoots with %v", u.Race, u.Name, u.Missile)
		}
		if got := DeserializeUnit(SerializeUnit(u)); got.Missile != u.Missile {
			t.Errorf("lost %s shot after reload", u.Name)
		}
	}
	for _, tc := range []struct {
		unit Unit
		want Missile
	}{
		{HeroMalleus, Fireball}, {HighMenMagician, Fireball}, {HighMenPriest, HolyStar},
		{DarkElfPriests, HolyStar}, {DarkElfSpearmen, DarkElfBolt}, {HeroWarrax, Lightning},
		{StormGiant, Lightning}, {HeroZaldron, Illusion}, {HeroJaer, IceBolt},
		{HeroGreyfairer, Shimmer}, {HeroRavashack, DeathBolt}, {LizardJavelineers, Arrow},
		{SteamCannon, Rock}, {Slingers, SlingStone},
	} {
		if got := tc.unit.Missile; got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.unit.Name, got, tc.want)
		}
	}
	if NoMissile.SoundIndex() != -1 || NoMissile.SpriteIndex(FacingRight) != -1 || Lightning.SpriteIndex(FacingUp) != 0 {
		t.Fatal("a valid lightning shot must be distinct from no shot")
	}
}
