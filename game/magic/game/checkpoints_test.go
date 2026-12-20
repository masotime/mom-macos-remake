package game

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/serialize"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Use a completed run from the HD recorder. Never advance the turn or write
// back to the run directory. Use current HD checkpoints. Older save
// formats and DOS imports have separate migration tests.
func TestCampaignCheckpoints(t *testing.T) {
	dir := os.Getenv("MOM_TEST_CAMPAIGN")
	if dir == "" {
		t.Skip("set MOM_TEST_CAMPAIGN to a local HD campaign directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Fatal("set MOM_DATA to the Classic DOS directory")
	}
	cache := lbx.MakeLbxCache(os.DirFS(root))
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	saves, towns, troops := 0, 0, 0
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || name == "autosave.magic-save" || !strings.HasSuffix(name, ".magic-save") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			var input SerializedGame
			if err := serialize.Decode(bytes.NewReader(src), &input); err != nil {
				t.Fatal(err)
			}
			loaded := MakeGameFromSerialized(cache, &music.Music{Enabled: false}, settings.MakeSettings(cache), &input)
			if loaded == nil || !loaded.HasSavedMapView() {
				t.Fatal("HD campaign or saved map view was not restored")
			}
			cities, count := checkLoadedSettlementsAndArmies(t, loaded)
			towns += cities
			troops += count
			var out bytes.Buffer
			saver := GameSaver{Game: loaded}
			if err := compressSave(&out, func(w io.Writer) error { return saver.Save(w, input.Metadata.Name) }); err != nil {
				t.Fatal(err)
			}
			before, after := checkpointJSON(t, src), checkpointJSON(t, out.Bytes())
			// The campaign predates the Enemy Spells option. A missing preference
			// inherits the enabled default. An explicit false must survive.
			if prefs, ok := before["preferences"].(map[string]any); ok {
				if _, exists := prefs["enemy-spells"]; !exists {
					prefs["enemy-spells"] = true
				}
				if keys, ok := prefs["keybindings"].(map[string]any); ok {
					if _, exists := keys["quicksave"]; !exists {
						keys["quicksave"] = "F10"
						for action, key := range keys {
							if action != "quicksave" && key == "F10" {
								keys["quicksave"] = "unbound"
							}
						}
					}
				}
			}
			for key, value := range before {
				other, ok := after[key]
				if !ok || !reflect.DeepEqual(value, other) {
					t.Errorf("changed %q after reloading turn %d", key, input.Turn+1)
				}
				delete(after, key)
			}
			for key := range after {
				t.Errorf("unexpected new key %q", key)
			}
			saves++
		})
	}
	if saves == 0 {
		t.Fatal("no valid manual checkpoints found")
	}
	t.Logf("checked %d saves, %d cities, %d troops", saves, towns, troops)
}

func checkLoadedSettlementsAndArmies(t *testing.T, loaded *Game) (towns, troops int) {
	t.Helper()
	for _, p := range loaded.Model.Players {
		for _, c := range p.GetCities() {
			towns++
			// The site forecast assumes no local enchantments or buildings.
			site := loaded.Model.GetMap(c.Plane).Survey(c.X, c.Y, nil)
			bare := *c
			bare.Enchantments = nil
			if want := min(25, bare.BaseFoodLevel()+bare.ComputeWildGame()); site.Population != want {
				t.Errorf("%s site capacity %d, catchment %d", c.Name, site.Population, want)
			}
		}
		seen := make(map[units.StackUnit]bool)
		for _, army := range p.Stacks {
			if army.Size() < 1 || army.Size() > 9 {
				t.Errorf("invalid stack size %d", army.Size())
			}
			for _, u := range army.Units() {
				if seen[u] || u.GetBanner() != p.GetBanner() || p.FindStackByUnit(u) != army ||
					u.GetX() != army.X() || u.GetY() != army.Y() || u.GetPlane() != army.Plane() ||
					u.GetHealth() <= 0 || u.GetHealth() > u.GetMaxHealth() {
					t.Errorf("invalid troop after load at %d,%d, %d/%d HP", u.GetX(), u.GetY(), u.GetHealth(), u.GetMaxHealth())
				}
				seen[u] = true
				troops++
			}
		}
	}

	return towns, troops
}

// Compare the actual files, including keys the current reader might drop.
// Only discard the write time. Order matters for units, paths, active flags,
// spell picks, equipment, hero slots, vault slots and the camera's stack.
func checkpointJSON(t *testing.T, compressed []byte) map[string]any {
	t.Helper()
	var raw json.RawMessage
	if err := serialize.Decode(bytes.NewReader(compressed), &raw); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	if metadata, ok := doc["metadata"].(map[string]any); ok {
		delete(metadata, "date")
	}
	normalizeCheckpointSets(t, doc)
	return doc
}

func normalizeCheckpointSets(t *testing.T, v any) {
	switch v := v.(type) {
	case map[string]any:
		for key, child := range v {
			normalizeCheckpointSets(t, child)
			// These slices come from maps and sets. Lower-case "enchantments"
			// is an ordered unit list. Upper-case is a city set.
			switch key {
			case "cities", "hero-pool", "extra", "Buildings", "Enchantments", "global-enchantments", "abilities", "explored_by", "fought_by",
				"road-work-arcanus", "road-work-myrror", "purify-work-arcanus", "purify-work-myrror":
				if items, ok := child.([]any); ok {
					keys := make([]string, len(items))
					for i, item := range items {
						b, err := json.Marshal(item)
						if err != nil {
							t.Fatal(err)
						}
						keys[i] = string(b)
					}
					slices.Sort(keys)
					v[key] = keys
				}
			}
		}
	case []any:
		for _, item := range v {
			normalizeCheckpointSets(t, item)
		}
	}
}
