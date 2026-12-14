package setup

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func presetCatalogue() spellbook.Spells {
	var all spellbook.Spells
	for m := data.LifeMagic; m <= data.ChaosMagic; m++ {
		for r := spellbook.SpellRarityCommon; r <= spellbook.SpellRarityVeryRare; r++ {
			for i := range 10 {
				all.AddSpell(spellbook.Spell{Name: fmt.Sprintf("%s %s %d", m, r, i), Magic: m, Rarity: r})
			}
		}
	}
	for _, name := range []string{"Magic Spirit", "Spell of Return", "Enchant Item", "Create Artifact", "Spell of Mastery"} {
		all.AddSpell(spellbook.Spell{Name: name, Magic: data.ArcaneMagic})
	}
	return all
}

func presetFixture(all spellbook.Spells) WizardCustom {
	w := WizardCustom{
		Name: "Éowyn / Star", Base: data.WizardFreya,
		Books:   []data.WizardBook{{Magic: data.LifeMagic, Count: 4}, {Magic: data.NatureMagic, Count: 4}},
		Retorts: []data.Retort{data.RetortArchmage, data.RetortWarlord},
		Race:    data.RaceHighElf, Banner: data.BannerPurple,
	}
	for _, b := range w.Books {
		row := MakeChooseSpellInfo(all, b.Magic, b.Count)
		w.StartingSpells.AddAllSpells(row.CommonSpells.Sub(2, 5))
	}
	w.StartingResearch.FillResearchPool(all, w.StartingSpells, w.Books)
	return w
}

func mustPresets(t *testing.T, s *NewWizardScreen, n int) []wizardPreset {
	t.Helper()
	entries, err := s.listPresets()
	if err != nil || len(entries) != n {
		t.Fatalf("want %d presets, got %d, err %v", n, len(entries), err)
	}
	return entries
}

func TestPresetRoundTripAndVariants(t *testing.T) {
	home := t.TempDir()
	s := &NewWizardScreen{Spells: presetCatalogue()}
	s.UseWizardPresets(home)
	mustPresets(t, s, 0)
	original := presetFixture(s.Spells)
	if err := s.savePreset(&original); err != nil {
		t.Fatal(err)
	}
	s = &NewWizardScreen{Spells: presetCatalogue()}
	s.UseWizardPresets(home)
	entry := mustPresets(t, s, 1)[0]
	w := entry.copyWizard()
	if w.Name != original.Name || w.Base != original.Base || w.Portrait != 9 ||
		!slices.Equal(w.Retorts, original.Retorts) || !slices.Equal(w.Books, original.Books) ||
		!slices.Equal(w.StartingSpells.Spells, original.StartingSpells.Spells) || !slices.Equal(w.StartingResearch.Spells, original.StartingResearch.Spells) {
		t.Fatal("wizard did not round trip")
	}
	if w.Race == original.Race || w.Banner == original.Banner || filepath.Base(entry.file) != entry.file {
		t.Fatal("campaign state or user text leaked into storage")
	}
	slices.Reverse(w.Books)
	slices.Reverse(w.Retorts)
	slices.Reverse(w.StartingSpells.Spells)
	w.StartingResearch = spellbook.Spells{}
	if err := s.savePreset(&w); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(w.StartingResearch.Spells, original.StartingResearch.Spells) {
		t.Fatal("rerolled research by reordering choices")
	}
	mustPresets(t, s, 1)
	w.StartingSpells.Spells[0] = s.Spells.FindByName("Nature Common 0")
	w.StartingResearch = spellbook.Spells{}
	w.StartingResearch.FillResearchPool(s.Spells, w.StartingSpells, w.Books)
	if err := s.savePreset(&w); err != nil {
		t.Fatal(err)
	}
	variants := mustPresets(t, s, 2)
	if variants[0].label == variants[1].label || variants[0].file == variants[1].file {
		t.Fatal("ambiguous same-name pair")
	}
	if !slices.Equal(entry.wizard.StartingSpells.Spells, original.StartingSpells.Spells) || !slices.Equal(entry.wizard.Retorts, original.Retorts) || !slices.Equal(entry.wizard.Books, original.Books) {
		t.Fatal("editing changed the saved wizard")
	}
	// Damaged and future data never displaces a readable neighbor or gets overwritten on replay.
	bad := filepath.Join(s.presetDir, entry.file)
	if err := os.WriteFile(bad, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	valid, err := s.listPresets()
	if len(valid) != 1 || err == nil {
		t.Fatalf("want one valid entry plus warning: %v", err)
	}
	if err := s.savePreset(&original); err == nil {
		t.Fatal("overwrote damaged data")
	}
	if got, _ := os.ReadFile(bad); string(got) != "{" {
		t.Fatal("data replaced")
	}
}

func TestLegacyTenBookPreset(t *testing.T) {
	all := presetCatalogue()
	w := WizardCustom{Name: "Aster", Base: data.WizardFreya, Retorts: []data.Retort{data.RetortArchmage},
		Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 10}}}
	nature := all.GetSpellsByMagic(data.NatureMagic)
	w.StartingSpells = nature.Sub(0, 9)
	w.StartingResearch = nature.Sub(9, 38)
	r := recordWizard(w)
	key, err := r.filename()
	if err != nil {
		t.Fatal(err)
	}
	s := &NewWizardScreen{Spells: all}
	s.UseWizardPresets(t.TempDir())
	if err := writeSetupJSON(s.presetDir, key, r); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.presetDir, key)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := mustPresets(t, s, 1)[0].copyWizard()
	if !slices.Equal(got.StartingSpells.Spells, w.StartingSpells.Spells) ||
		!slices.Equal(got.StartingResearch.Spells, nature.Spells[9:]) {
		t.Fatal("old wizard should retain its nine picks and gain just the missing very rares")
	}
	if err := s.savePreset(&got); err != nil {
		t.Fatal(err)
	}
	mustPresets(t, s, 1)
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("loading or replaying wrote to the old preset")
	}
	r.Research = r.Research[1:] // A missing common is not the historical defect.
	if _, err := r.wizard(all); err == nil {
		t.Fatal("accepted a damaged ten-book preset")
	}
}

func TestRejectBrokenPreset(t *testing.T) {
	all := presetCatalogue()
	for name, change := range map[string]func(*presetRecord){
		"version":    func(r *presetRecord) { r.Version++ },
		"name":       func(r *presetRecord) { r.Name = " " },
		"long":       func(r *presetRecord) { r.Name = strings.Repeat("é", MaxNameLength+1) },
		"portrait":   func(r *presetRecord) { r.Base = data.WizardKali + 1 },
		"realm":      func(r *presetRecord) { r.Books[0].Magic = data.ArcaneMagic },
		"opposites":  func(r *presetRecord) { r.Books[1].Magic = data.DeathMagic },
		"twice":      func(r *presetRecord) { r.Books[0] = r.Books[1] },
		"cost":       func(r *presetRecord) { r.Books[0].Count++ },
		"dependency": func(r *presetRecord) { r.Retorts[0] = data.RetortChaosMastery },
		"retorts": func(r *presetRecord) {
			r.Retorts = []data.Retort{data.RetortArchmage, data.RetortArchmage, data.RetortAlchemy}
		},
		"extra":      func(r *presetRecord) { r.Starting = append(r.Starting, "Spell of Mastery") },
		"missing":    func(r *presetRecord) { r.Starting = r.Starting[1:] },
		"unknown":    func(r *presetRecord) { r.Starting[0] = "Missing Spell" },
		"rarity":     func(r *presetRecord) { r.Starting[0] = "Life Rare 1" },
		"duplicate":  func(r *presetRecord) { r.Starting[1] = r.Starting[0] },
		"overlap":    func(r *presetRecord) { r.Research[0] = r.Starting[0] },
		"incomplete": func(r *presetRecord) { r.Research = r.Research[1:] },
		"unexpected": func(r *presetRecord) { r.Research = append(r.Research, "Death Common 1") },
	} {
		t.Run(name, func(t *testing.T) {
			r := recordWizard(presetFixture(all))
			change(&r)
			if _, err := r.wizard(all); err == nil {
				t.Fatal("accepted invalid preset")
			}
		})
	}
}

func TestImportOldWizardOnlyOnce(t *testing.T) {
	root := t.TempDir()
	all := presetCatalogue()
	w := presetFixture(all)
	makeSave := func(slot, turn int, human bool, wizard WizardCustom, change string) string {
		t.Helper()
		dir := filepath.Join(root, "Saves")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		r := recordWizard(wizard)
		known := wizard.InitialKnownSpells(all)
		pool := known.Copy()
		pool.AddAllSpells(all.GetSpellsByMagic(data.ArcaneMagic))
		pool.AddAllSpells(wizard.StartingResearch)
		switch change {
		case "learned":
			known.AddSpell(wizard.StartingResearch.Spells[0])
			known.AddSpell(all.FindByName("Spell of Mastery"))
			// A trade can add knowledge outside the research pool.
			known.AddSpell(all.FindByName("Death Rare 0"))
		case "expanded pool":
			known.AddSpell(all.FindByName("Death Rare 0"))
			pool.AddSpell(all.FindByName("Death Rare 0"))
		case "ambiguous":
			slices.Reverse(known.Spells)
		}
		player := map[string]any{"human": human, "wizard": map[string]any{"name": r.Name, "base": r.Base, "books": r.Books, "retorts": r.Retorts}, "known-spells": spellNames(known), "research-pool-spells": spellNames(pool)}
		save := map[string]any{"turn": turn, "metadata": map[string]int{"version": 1}, "players": []any{player}}
		var buf bytes.Buffer
		zipped := gzip.NewWriter(&buf)
		if err := json.NewEncoder(zipped).Encode(save); err != nil {
			t.Fatal(err)
		}
		if err := zipped.Close(); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, fmt.Sprintf("file%d.magic-save", slot))
		if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	path := makeSave(1, 1, true, w, "")
	before, _ := os.ReadFile(path)
	w.Name = "Later"
	makeSave(2, 175, true, w, "learned")
	w.Name = "Opponent"
	makeSave(3, 1, false, w, "")
	w.Name = "Loot"
	makeSave(4, 1, true, w, "expanded pool")
	stock := DefaultWizardSlots()[0]
	stockWizard := WizardCustom{Name: "Renamed stock", Base: stock.Base, Books: stock.Books, Retorts: []data.Retort{stock.ExtraRetort}}
	stockWizard.StartingSpells = GetStartingSpells(&stockWizard, all)
	stockWizard.StartingResearch.FillResearchPool(all, stockWizard.StartingSpells, stockWizard.Books)
	makeSave(5, 1, true, stockWizard, "")
	w.Name = "Ambiguous"
	makeSave(6, 1, true, w, "ambiguous")
	w.Name = "First turn"
	makeSave(7, 0, true, w, "")
	makeSave(8, 38, true, w, "learned") // a second save of this build
	nature := all.GetSpellsByMagic(data.NatureMagic)
	old := WizardCustom{Name: "Archive", Base: data.WizardFreya, Retorts: []data.Retort{data.RetortArchmage},
		Books:          []data.WizardBook{{Magic: data.NatureMagic, Count: 10}},
		StartingSpells: nature.Sub(0, 9), StartingResearch: nature.Sub(9, 38)}
	makeSave(9, 27, true, old, "learned")
	s := &NewWizardScreen{Spells: all}
	s.UseWizardPresets(root)
	want := map[string]bool{"Éowyn / Star": true, "First turn": true, "Later": true, "Archive": true}
	for _, imported := range mustPresets(t, s, len(want)) {
		expected := w
		if imported.wizard.Name == old.Name {
			expected = old
			expected.StartingResearch = nature.Sub(9, 40)
		}
		if !want[imported.wizard.Name] || !slices.Equal(imported.wizard.StartingSpells.Spells, expected.StartingSpells.Spells) ||
			!slices.Equal(imported.wizard.StartingResearch.Spells, expected.StartingResearch.Spells) {
			t.Fatalf("wrong import for %q", imported.wizard.Name)
		}
		delete(want, imported.wizard.Name)
		if err := os.Remove(filepath.Join(s.presetDir, imported.file)); err != nil {
			t.Fatal(err)
		}
	}
	s.UseWizardPresets(root)
	mustPresets(t, s, 0)
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("import touched the saved game")
	}
}

func TestPresetPreviewAndResearch(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for retail wizard spells")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.MakeLbxCache(os.DirFS(path)))
	if err != nil {
		t.Fatal(err)
	}
	s := &NewWizardScreen{Spells: all}
	s.UseWizardPresets(t.TempDir())
	count := 0
	for m := data.LifeMagic; m <= data.ChaosMagic; m++ {
		for n := 1; n <= MaxPicks; n++ {
			w := WizardCustom{Name: m.String(), Base: data.WizardKali, Books: []data.WizardBook{{Magic: m, Count: n}}}
			// Fill spare picks with legal, independent retorts.
			for _, r := range []data.Retort{data.RetortArtificer, data.RetortMyrran, data.RetortWarlord, data.RetortFamous, data.RetortAlchemy, data.RetortChanneler, data.RetortConjurer} {
				if r.PickCost() <= w.remainingPicks() {
					w.EnableRetort(r)
				}
			}
			w.hdSchoolDefaults(m, MakeChooseSpellInfo(all, m, n))
			w.StartingResearch.FillResearchPool(all, w.StartingSpells, w.Books)
			if err := s.savePreset(&w); err != nil {
				t.Fatalf("%v %d: %v", m, n, err)
			}
			key, _ := recordWizard(w).filename()
			copy, err := s.readPreset(key)
			if err != nil {
				t.Fatal(err)
			}
			count++
			p := presetPicker{s: s, entries: []wizardPreset{{wizard: copy}}}
			p.showTab(1)
			known := w.InitialKnownSpells(all)
			if p.spellCount != len(known.Spells) {
				t.Fatalf("bad starting count %d", n)
			}
			for _, pick := range w.StartingSpells.Spells {
				if n == 11 && pick.Rarity == spellbook.SpellRarityCommon {
					continue
				}
				if !slices.ContainsFunc(p.lines, func(l presetLine) bool { return l.spell == pick }) {
					t.Fatalf("lost chosen spell %s", pick.Name)
				}
			}
			p.showTab(2)
			if n == 10 {
				school := all.GetSpellsByMagic(m)
				if len(school.Spells) != 40 || len(w.StartingSpells.Spells) != 9 || len(copy.StartingResearch.Spells) != 31 {
					t.Errorf("%s: got %d starting and %d to research, want 9 and 31", m, len(w.StartingSpells.Spells), len(copy.StartingResearch.Spells))
				}
				for _, spell := range school.Spells {
					if !known.HasSpell(spell) && !slices.ContainsFunc(p.lines, func(l presetLine) bool { return l.spell == spell }) {
						t.Errorf("missing %s from the ten-book preview", spell.Name)
					}
				}
			}
			for _, row := range p.lines {
				if row.spell.Valid() && known.HasSpell(row.spell) {
					t.Fatalf("listed known spell %s in research", row.spell.Name)
				}
			}
			if slices.ContainsFunc(p.lines, func(l presetLine) bool { return l.school == m && strings.Contains(l.title, "All spells") }) != (n >= 10) {
				t.Fatalf("wrong research caption %s %d", m, n)
			}
			if p.spellCount != len(w.StartingResearch.Spells)+len(all.GetSpellsByMagic(data.ArcaneMagic).Spells)-len(known.GetSpellsByMagic(data.ArcaneMagic).Spells) {
				t.Fatal("wrong research count")
			}
		}
	}
	mustPresets(t, s, count)
}

func TestPresetSelectionAndScroll(t *testing.T) {
	p := presetPicker{s: &NewWizardScreen{}, entries: make([]wizardPreset, 35), grid: presetScroll{visible: presetRows, track: image.Rect(306, 27, 313, 172)}}
	p.page()
	p.keys([]ebiten.Key{ebiten.KeyEnd})
	if p.selected != 34 || p.grid.top != 11 {
		t.Fatal("last partial row inaccessible")
	}
	p.keys([]ebiten.Key{ebiten.KeyHome})
	p.keys([]ebiten.Key{ebiten.KeyArrowRight})
	p.keys([]ebiten.Key{ebiten.KeyArrowDown})
	if p.selected != 3 || p.grid.top != 0 {
		t.Fatal("arrow movement")
	}
	scroll := p.grid.elements(image.Rect(119, 24, 315, 175))[0]
	for range 4 {
		scroll.Scroll(scroll, 0, -.25)
	}
	if p.grid.top != 1 || p.selected != 3 {
		t.Fatal("wheel moved the selection or lost fractional deltas")
	}
	p.grid.dragging = true
	p.grid.drag(1000)
	if p.grid.top != 11 || p.grid.thumb().Max.Y != 172 {
		t.Fatal("track end")
	}
	p.grid.drag(-1000)
	if p.grid.top != 0 || p.grid.thumb().Min.Y != 27 {
		t.Fatal("track start")
	}
}
