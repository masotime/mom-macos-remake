package load

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestRetailHeroTemplates(t *testing.T) {
	unitsExe, cache := retail131(t)
	slots := [4][]artifact.ArtifactSlot{
		{artifact.ArtifactSlotMeleeWeapon, artifact.ArtifactSlotArmor, artifact.ArtifactSlotJewelry},
		{artifact.ArtifactSlotRangedWeapon, artifact.ArtifactSlotArmor, artifact.ArtifactSlotJewelry},
		{artifact.ArtifactSlotAnyWeapon, artifact.ArtifactSlotArmor, artifact.ArtifactSlotJewelry},
		{artifact.ArtifactSlotMagicWeapon, artifact.ArtifactSlotJewelry, artifact.ArtifactSlotJewelry},
	}
	exe, err := os.ReadFile(filepath.Join(os.Getenv("MOM_DATA"), "MAGIC.EXE"))
	if os.IsNotExist(err) {
		t.Skip("missing template executable")
	}
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(exe)) != "e9b96da031097fee92d8f00213f7406d5d22003c63e486b7f6394eaa078c3ebb" {
		t.Skip("unknown template layout")
	}
	spells, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 35 {
		r := exe[0x27ae0+18*i:][:18]
		ty := getHeroType(uint8(i))
		h := hero.MakeHeroSimple(ty)
		class := unitsExe[0x2963c+36*i+15]
		if got := h.GetArtifactSlots(); !slices.Equal(got, slots[class]) {
			t.Errorf("%d %s slots %v, want %v", i, h.Name, got, slots[class])
		}
		if int(r[0]) != ty.RandomAbilityCount() || r[0] != 0 && int(r[2]) != int(ty.RandomAbilityType()) {
			t.Errorf("%d %s extra abilities %d/%d, want %d/%d", i, h.Name, ty.RandomAbilityCount(), ty.RandomAbilityType(), r[0], r[2])
		}
		if got := h.Abilities[data.AbilityCaster].Value; got != convertCastingSkill(int8(r[8])) {
			t.Errorf("%d %s caster %v, want %v", i, h.Name, got, convertCastingSkill(int8(r[8])))
		}
		bits := makeAbilityBits(h.Abilities)
		if h.IsFemale() {
			bits |= uint32(HeroAbility_FEMALE)
		}
		if want := binary.LittleEndian.Uint32(r[4:]); bits != want {
			t.Errorf("%d %s skills %08x, want %08x", i, h.Name, bits, want)
		}
		var got, want []int
		for _, s := range h.GetKnownSpells() {
			got = append(got, spells.FindByName(s).Index)
		}
		for j := 10; j < 18; j += 2 {
			if r[j] != 0 {
				want = append(want, int(r[j]))
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%d %s spells %v, want %v", i, h.Name, got, want)
		}
	}
}

func TestImportedHeroPool(t *testing.T) {
	g := SaveGame{HeroData: [][]HeroData{make([]HeroData, NumHeroes)}}
	g.HeroData[0][0] = HeroData{Level: -20}
	g.HeroData[0][2] = HeroData{Level: -2, CastingSkill: 3, Abilities: uint32(HeroAbility_SAGE2)}
	h := g.heroPool(0)
	if len(h) != NumHeroes || h[hero.HeroBrax].Status != hero.StatusUnavailable {
		t.Fatal("missing roster")
	}
	z := h[hero.HeroZaldron]
	if z.Status != hero.StatusDead || z.GetCastingSkill() != 20 || z.HasAbility(data.AbilitySage) || !z.HasAbility(data.AbilitySuperSage) {
		t.Fatalf("lost rank or skills %+v", z)
	}
}

func TestImportedResurrectionVersusRehire(t *testing.T) {
	g := SaveGame{HeroData: [][]HeroData{make([]HeroData, NumHeroes), make([]HeroData, NumHeroes)}, HeroNames: make([]HeroNameData, NumHeroes)}
	for i := 0; i < 2; i++ {
		g.HeroData[i][0].Level = -2
		g.HeroData[i][1].Level = 1
		g.HeroData[i][34].Level = 8
	}
	for _, i := range []int{0, 1, 34} {
		g.HeroNames[i] = HeroNameData{Name: []byte("Fallow"), Experience: 47}
	}
	for i := 0; i < 2; i++ {
		pool := g.heroPool(i)
		dead, hire, chosen := pool[getHeroType(0)], pool[getHeroType(1)], pool[hero.HeroTorin]
		want := 20
		if i == 0 {
			want = 47
			if dead.GetName() != "Fallow" {
				t.Fatal("lost human resurrection name")
			}
		}
		if dead.Status != hero.StatusDead || dead.GetExperience() != want || hire.GetExperience() != 20 || chosen.GetExperience() != 450 {
			t.Errorf("wizard %d: dead %d, hire %d, Chosen %d", i, dead.GetExperience(), hire.GetExperience(), chosen.GetExperience())
		}
	}
}
