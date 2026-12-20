package spellbook

import (
	"os"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCastingTopics(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	cache := lbx.MakeLbxCache(os.DirFS(dir))
	h, err := help.ReadHelpFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	count := 0
	for _, s := range catalog.Spells {
		if !s.Valid() {
			continue
		}
		count++
		entries := s.HelpEntries(&h)
		if len(entries) < 1 || !strings.Contains(strings.ToLower(entries[0].Text), "casting cost") {
			t.Errorf("no casting topic for %v", s.Name)
			continue
		}
		if e := entries[0]; e.Rarity != s.Rarity.String() || e.RarityGems != int(s.Rarity)+1 || e.RarityGems < 1 || e.RarityGems > 4 {
			t.Errorf("missing rarity for %s", s.Name)
		}
		if ui.HelpPicture(entries[0]) == nil {
			t.Errorf("no casting art %v", s.Name)
		}
		if ui.HelpPicture(entries[0]) != skin.Charm(s.Name, nil) {
			t.Errorf("casting picture mismatch for %s", s.Name)
		}
	}
	if count < 214 {
		t.Fatalf("only %d spells", count)
	}
}

func TestStudyRules(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA for the spell descriptions")
	}
	descs, err := ReadSpellDescriptionsFromCache(lbx.MakeLbxCache(os.DirFS(dir)))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		index      int
		name, hint string
	}{
		{124, "Holy Weapon", "Bypasses Weapon Immunity"},
		{130, "Heroism", "Warlord and Crusade"},
	} {
		content := studyDescription(test.name, descs[test.index])
		if !strings.Contains(content, test.hint) || len(skin.Lines(content, 129, 4.6)) > 3 {
			t.Errorf("missing or overflowing rule for %s", test.name)
		}
		if studyDescription(test.name, "Custom") != "Custom" {
			t.Errorf("overwrote custom summary for %s", test.name)
		}
	}
}
