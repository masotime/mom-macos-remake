package game

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestRitualCoverage(t *testing.T) {
	_ = ritualShader()
	if len(mapRituals) != 18 {
		t.Fatalf("map timings %d", len(mapRituals))
	}
	for e := data.UnitEnchantmentNone + 1; e <= data.UnitEnchantmentWraithForm; e++ {
		i := e.CastAnimationIndex()
		if i < 0 {
			continue
		}
		if !mapRituals[i].sign || castingSign(e.SpellName()) == nil {
			t.Errorf("missing sign for %s (%d)", e.SpellName(), i)
		}
	}
	for _, s := range []string{"Lycanthropy", "Floating Island", "Nature's Cures", "Word of Recall", "Plane Shift", "Resurrection", "Change Terrain", "Transmute", "Disenchant Area", "Disenchant True", "Spell of Return", "Earth Lore", "Enchant Road", "Stasis"} {
		if castingSign(s) == nil {
			t.Errorf("missing sign for %s", s)
		}
	}
}

func TestRitualClocks(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to check retail timings")
	}
	cache := lbx.MakeLbxCache(os.DirFS(dir))
	archive, err := cache.GetLbxFile("specfx.lbx")
	if err != nil {
		t.Fatal(err)
	}
	for index := range mapRituals {
		frames, err := archive.ReadImages(index)
		if err != nil {
			t.Fatalf("reading track %d: %v", index, err)
		}
		if n := mapCastFrames(cache, index); n != len(frames) || mapCastFrames(nil, index) != n {
			t.Errorf("track %d header %d, backup %d, expected %d", index, n, mapCastFrames(nil, index), len(frames))
		}
	}
}
