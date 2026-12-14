package setup

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Presets stop where race selection begins. They never contain a world,
// banner, learned spells, live player state or copies of LBX spell definitions.
type presetRecord struct {
	Version  int               `json:"version"`
	Name     string            `json:"name"`
	Base     data.WizardBase   `json:"base"`
	Books    []data.WizardBook `json:"books"`
	Retorts  []data.Retort     `json:"retorts"`
	Starting []string          `json:"starting-spells"`
	Research []string          `json:"research-spells"`
}

type wizardPreset struct {
	label  string // distinguishes same-name variants in the picker, never in a campaign
	wizard WizardCustom
	saved  time.Time
	file   string
}

// Keep the automatic grants identical in the preview and the campaign.
func (w *WizardCustom) InitialKnownSpells(all spellbook.Spells) spellbook.Spells {
	known := w.StartingSpells.Copy()
	known.AddSpell(all.FindByName("Magic Spirit"))
	known.AddSpell(all.FindByName("Spell of Return"))
	if w.RetortEnabled(data.RetortArtificer) {
		known.AddSpell(all.FindByName("Enchant Item"))
		known.AddSpell(all.FindByName("Create Artifact"))
	}
	return known
}

// RestoreTenBookResearch upgrades the old 38-spell starting draw in memory.
// Nine chosen commons in one realm prove the book was present at creation.
// A wizard who found book ten later must keep the treasure draw instead.
func (w *WizardCustom) RestoreTenBookResearch(all, picks spellbook.Spells, pool *spellbook.Spells) bool {
	if len(picks.Spells) != 9 {
		return false
	}
	magic := picks.Spells[0].Magic
	if w.MagicLevel(magic) != 10 {
		return false
	}
	for _, sp := range picks.Spells {
		if sp.Magic != magic || sp.Rarity != spellbook.SpellRarityCommon {
			return false
		}
	}
	draw := pool.GetSpellsByMagic(magic)
	draw.AddAllSpells(picks)
	// A later treasure may have supplied one of the two missing spells.
	veryRare := len(draw.GetSpellsByRarity(spellbook.SpellRarityVeryRare).Spells)
	if (veryRare != 8 && veryRare != 9) || len(draw.Spells)-veryRare != 30 {
		return false
	}
	rare := all.GetSpellsByMagic(magic).GetSpellsByRarity(spellbook.SpellRarityVeryRare)
	if len(rare.Spells) != 10 {
		return false
	}
	pool.AddAllSpells(rare)
	return true
}

func (p wizardPreset) copyWizard() WizardCustom {
	w := p.wizard
	w.Books = slices.Clone(w.Books)
	w.Retorts = slices.Clone(w.Retorts)
	w.StartingSpells = w.StartingSpells.Copy()
	w.StartingResearch = w.StartingResearch.Copy()
	return w
}

func spellNames(spells spellbook.Spells) []string {
	names := make([]string, len(spells.Spells))
	for i, sp := range spells.Spells {
		names[i] = sp.Name
	}
	return names
}

func recordWizard(w WizardCustom) presetRecord {
	return presetRecord{Version: 1, Name: w.Name, Base: w.Base, Books: w.Books, Retorts: w.Retorts,
		Starting: spellNames(w.StartingSpells), Research: spellNames(w.StartingResearch)}
}

// Key on the player's choices. Back, OK and reordering the same picks must
// neither clutter the list nor reroll a wizard's research. Names need not be
// unique or safe as filenames. Keep book order in the record for realm ties.
func (r presetRecord) filename() (string, error) {
	r.Research = nil
	r.Retorts = append([]data.Retort{}, r.Retorts...)
	r.Books = append([]data.WizardBook{}, r.Books...)
	r.Starting = append([]string{}, r.Starting...)
	slices.Sort(r.Retorts)
	slices.Sort(r.Starting)
	slices.SortFunc(r.Books, func(a, b data.WizardBook) int { return int(a.Magic - b.Magic) })
	raw, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x.json", sha256.Sum256(raw)), nil
}

func resolveSpells(all spellbook.Spells, names []string) (spellbook.Spells, error) {
	var spells spellbook.Spells
	for _, name := range names {
		sp := all.FindByName(name)
		if !spells.AddSpell(sp) {
			return spells, fmt.Errorf("missing or duplicate spell %q", name)
		}
	}
	return spells, nil
}

func (r presetRecord) wizard(all spellbook.Spells) (WizardCustom, error) {
	w := WizardCustom{Name: r.Name, Base: r.Base, Books: r.Books, Retorts: r.Retorts}
	if r.Version != 1 || strings.TrimSpace(w.Name) == "" || limitWizardName(w.Name) != w.Name || strings.IndexFunc(w.Name, unicode.IsControl) >= 0 {
		return w, errors.New("invalid wizard name or preset version")
	}
	slots := DefaultWizardSlots()
	i := slices.IndexFunc(slots, func(slot WizardSlot) bool { return slot.Base == w.Base })
	if i < 0 {
		return w, errors.New("unknown wizard portrait")
	}
	w.Portrait = slots[i].Portrait
	for i, b := range w.Books {
		if b.Count < 1 || b.Count > MaxPicks || b.Magic < data.LifeMagic || b.Magic > data.ChaosMagic ||
			slices.ContainsFunc(w.Books[:i], func(other data.WizardBook) bool { return other.Magic == b.Magic }) {
			return w, errors.New("invalid or repeated realm")
		}
	}
	if w.MagicLevel(data.LifeMagic) > 0 && w.MagicLevel(data.DeathMagic) > 0 {
		return w, errors.New("incompatible realms")
	}
	if len(w.Retorts) > MaxRetorts {
		return w, errors.New("more than six retorts")
	}
	for i, ability := range w.Retorts {
		if ability < data.RetortAlchemy || ability >= data.RetortNone || slices.Contains(w.Retorts[:i], ability) || !SatisifiedDependencies(ability, &w) {
			return w, errors.New("invalid retort")
		}
	}
	if w.remainingPicks() != 0 {
		return w, errors.New("incorrect number of wizard picks")
	}
	var err error
	w.StartingSpells, err = resolveSpells(all, r.Starting)
	if err != nil {
		return w, err
	}
	w.StartingResearch, err = resolveSpells(all, r.Research)
	if err != nil {
		return w, err
	}
	w.RestoreTenBookResearch(all, w.StartingSpells, &w.StartingResearch)
	for _, sp := range w.StartingResearch.Spells {
		if w.StartingSpells.HasSpell(sp) {
			return w, errors.New("starting spell repeated in research")
		}
	}
	// Account for every saved spell, including schools with no books. This
	// prevents edits, stale data or a played save from granting extra spells.
	picks, research := 0, 0
	for _, b := range w.Books {
		info := MakeChooseSpellInfo(all, b.Magic, b.Count)
		need := [4]int{info.CommonMax, info.UncommonMax, info.RareMax, 0}
		if b.Count == MaxPicks {
			need[0] = len(info.CommonSpells.Spells)
		}
		known := w.StartingSpells.GetSpellsByMagic(b.Magic)
		extra := w.StartingResearch.GetSpellsByMagic(b.Magic)
		realm := all.GetSpellsByMagic(b.Magic)
		for i, limit := range spellbook.ResearchLimits(b.Count) {
			rarity := spellbook.SpellRarity(i)
			n, m := len(known.GetSpellsByRarity(rarity).Spells), len(extra.GetSpellsByRarity(rarity).Spells)
			if n != need[i] || n+m != min(limit, len(realm.GetSpellsByRarity(rarity).Spells)) {
				return w, fmt.Errorf("invalid %s %s selection", b.Magic, rarity)
			}
			picks += n
			research += m
		}
	}
	if picks != len(r.Starting) || research != len(w.StartingResearch.Spells) {
		return w, errors.New("unexpected spell realm")
	}
	return w, nil
}

func (s *NewWizardScreen) readPreset(filename string) (WizardCustom, error) {
	var r presetRecord
	raw, err := os.ReadFile(filepath.Join(s.presetDir, filename))
	if err != nil {
		return WizardCustom{}, err
	}
	if err = json.Unmarshal(raw, &r); err != nil {
		return WizardCustom{}, err
	}
	if key, err := r.filename(); err != nil || key != filename {
		return WizardCustom{}, errors.New("preset identity changed")
	}
	return r.wizard(s.Spells)
}

func (s *NewWizardScreen) listPresets() ([]wizardPreset, error) {
	if s.presetDir == "" {
		return nil, errors.New("presets folder unavailable")
	}
	entries, err := os.ReadDir(s.presetDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var presets []wizardPreset
	var warning error
	for _, e := range entries {
		if !e.Type().IsRegular() || filepath.Ext(e.Name()) != ".json" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err == nil {
			var w WizardCustom
			w, err = s.readPreset(e.Name())
			if err == nil {
				presets = append(presets, wizardPreset{wizard: w, saved: info.ModTime(), file: e.Name()})
				continue
			}
		}
		log.Printf("Cannot open wizard preset %s: %v", e.Name(), err)
		warning = err
	}
	slices.SortStableFunc(presets, func(a, b wizardPreset) int { return b.saved.Compare(a.saved) })
	labelPresets(presets)
	return presets, warning
}

// Number newer copies in the picker alone. Reserve actual names first, so
// even a wizard named "Elowen (2)" is distinct from two copies of Elowen.
func labelPresets(entries []wizardPreset) {
	used := make(map[string]bool)
	for _, p := range entries {
		used[p.wizard.Name] = true
	}
	count := make(map[string]int)
	for i := len(entries) - 1; i >= 0; i-- {
		item := &entries[i]
		name := item.wizard.Name
		item.label = name
		count[name]++
		if count[name] == 1 {
			continue
		}
		for {
			item.label = fmt.Sprintf("%s (%d)", name, count[name])
			if !used[item.label] {
				break
			}
			count[name]++
		}
		used[item.label] = true
	}
}

func (s *NewWizardScreen) savePreset(w *WizardCustom) error {
	if s.presetDir == "" {
		return errors.New("presets folder unavailable")
	}
	r := recordWizard(*w)
	key, err := r.filename()
	if err != nil {
		return err
	}
	if old, err := s.readPreset(key); err == nil {
		w.StartingResearch = old.StartingResearch
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := r.wizard(s.Spells); err != nil {
		return err
	}
	return writeSetupJSON(s.presetDir, key, r)
}

// Only the custom path reaches this boundary, including wizards with no
// selectable spells. A finished build is reusable even if the player quits
// at race selection. Browsing, stock wizards and Quick Start never save.
func (s *NewWizardScreen) customRaceUI(back UIFunc) *uilib.UI {
	ui := s.MakeSelectRaceUI(back)
	if !scale.HD {
		return ui
	}
	w := &s.CustomWizard
	// A renamed copy can keep the entire original draw. If a change made
	// it ineligible, draw a legal pool for the new set of books and picks.
	if _, err := recordWizard(*w).wizard(s.Spells); err != nil {
		w.StartingResearch = spellbook.Spells{}
		w.StartingResearch.FillResearchPool(s.Spells, w.StartingSpells, w.Books)
	}
	if err := s.savePreset(w); err != nil {
		log.Printf("Could not save wizard preset: %v", err)
		s.presetNotice(ui, "Could not save this preset. You can still play this game.")
	} else {
		ui.AddElement(&uilib.UIElement{Draw: drawPresetSaved})
	}
	return ui
}
