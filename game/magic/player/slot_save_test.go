package player

import (
	"encoding/json"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestSparseRosterAndVault(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{}, true, 6, 6, nil, &NoGlobalEnchantments{})
	for _, kind := range []hero.HeroType{hero.HeroBrax, hero.HeroFang, hero.HeroWarrax, hero.HeroMorgana, hero.HeroSpyder, hero.HeroBahgtru} {
		if !p.AddHero(p.HeroPool[kind], 2, 2, data.PlaneArcanus) {
			t.Fatal("hire", kind)
		}
	}
	for _, slot := range []int{0, 2, 3, 4} {
		p.RemoveUnit(p.Heroes[slot])
	}
	p.VaultEquipment[1] = &artifact.Artifact{Name: "First"}
	p.VaultEquipment[3] = &artifact.Artifact{Name: "Second"}
	b, err := json.Marshal(SerializePlayer(p))
	if err != nil {
		t.Fatal(err)
	}
	var s SerializedPlayer
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	q, _, _ := ReconstructPlayer(&s, &NoGlobalEnchantments{}, spellbook.Spells{}, nil, nil)
	for i, h := range p.Heroes {
		got := q.Heroes[i]
		if (h == nil) != (got == nil) || h != nil && (got != q.HeroPool[h.HeroType] || q.FindStackByUnit(got) == nil) {
			t.Errorf("wrong hero in slot %d", i)
		}
	}
	for i, item := range p.VaultEquipment {
		got := q.VaultEquipment[i]
		if (item == nil) != (got == nil) || item != nil && got.Name != item.Name {
			t.Errorf("wrong item in slot %d", i)
		}
	}
	next := q.HeroPool[hero.HeroBrax]
	if !q.AddHero(next, 1, 1, data.PlaneArcanus) || q.Heroes[0] != next {
		t.Fatal("next hero did not get the first vacancy")
	}
}

func TestSlotPositions(t *testing.T) {
	// Exercise every possible layout of four vault or six hero slots.
	for _, size := range []int{4, 6} {
		for mask := 0; mask < 1<<size; mask++ {
			want, got := make([]*int, size), make([]*int, size)
			n := 0
			for i := range size {
				if mask&(1<<i) != 0 {
					want[i] = &i
					got[n] = want[i]
					n++
				}
			}
			slots := sparseSlots(want)
			if mask == (1<<n)-1 && slots != nil {
				t.Fatal("dense layout should omit positions")
			}
			restoreSlots(got, slots)
			for i := range size {
				if got[i] != want[i] {
					t.Fatalf("mask %06b changed slot %d", mask, i)
				}
			}
		}
	}
	for _, slots := range [][]int{nil, {}, {-1, 1}, {1}, {1, 1}, {3, 2}, {0, 4}, {0, 2, 3}, {0, 1, 2, 3, 4}} {
		a, b := 3, 4
		want := [4]*int{&a, &b}
		got := want
		restoreSlots(got[:], slots)
		if got != want {
			t.Errorf("bad or missing indices %v moved an item", slots)
		}
	}
}
