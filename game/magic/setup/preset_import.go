package setup

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Older HD saves did not flag Custom or record the original picks separately.
// Read just the human wizard and spell names, regardless of turn number.
// Never hydrate the world or write to a campaign slot.
type oldWizardSave struct {
	Metadata struct {
		Version int `json:"version"`
	} `json:"metadata"`
	Players []struct {
		Human  bool         `json:"human"`
		Wizard presetRecord `json:"wizard"`
		Known  []string     `json:"known-spells"`
		Pool   []string     `json:"research-pool-spells"`
	} `json:"players"`
}

func sameStockBuild(w *WizardCustom) bool {
	for _, slot := range DefaultWizardSlots() {
		if slot.Base != w.Base || slot.Books == nil || len(w.Books) != len(slot.Books) {
			continue
		}
		if slot.ExtraRetort == data.RetortNone {
			if len(w.Retorts) != 0 {
				continue
			}
		} else if len(w.Retorts) != 1 || w.Retorts[0] != slot.ExtraRetort {
			continue
		}
		if !slices.ContainsFunc(slot.Books, func(b data.WizardBook) bool { return w.MagicLevel(b.Magic) != b.Count }) {
			return true
		}
	}
	return false
}

func (s *NewWizardScreen) importWizard(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	var save oldWizardSave
	dec := json.NewDecoder(io.LimitReader(gz, 64<<20))
	if err := dec.Decode(&save); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("damaged save")
	}
	if save.Metadata.Version != 1 {
		return nil
	}
	for _, p := range save.Players {
		if !p.Human {
			continue
		}
		r := p.Wizard
		w := WizardCustom{Base: r.Base, Books: r.Books, Retorts: r.Retorts}
		if sameStockBuild(&w) {
			continue
		}
		// Version 1 preserves insertion order. AddPlayer appends automatic
		// grants after all starting picks. LearnSpell and trade append later.
		// The research pool itself may be in any order. Do not subtract
		// spells that were researched in the course of the campaign.
		grants := spellNames(w.InitialKnownSpells(s.Spells))
		start := slices.Index(p.Known, "Magic Spirit")
		end := start + len(grants)
		if start < 0 || len(grants) < 2 || end > len(p.Known) || !slices.Equal(p.Known[start:end], grants) {
			return errors.New("cannot identify original spell picks")
		}
		initial, err := resolveSpells(s.Spells, p.Known[:end])
		if err != nil {
			return err
		}
		pool, err := resolveSpells(s.Spells, p.Pool)
		if err != nil {
			return err
		}
		for _, sp := range initial.Spells {
			if !pool.HasSpell(sp) {
				return errors.New("missing starting spell in pool")
			}
		}
		pool.RemoveSpells(initial)
		pool.RemoveSpellsByMagic(data.ArcaneMagic)
		r.Version = 1
		r.Starting = p.Known[:start]
		r.Research = spellNames(pool)
		// Acquired books, retorts and an expanded research pool fail the
		// same pick budget and rarity checks as a malformed preset.
		recovered, err := r.wizard(s.Spells)
		if err != nil {
			return err
		}
		if err = s.savePreset(&recovered); err != nil {
			return err
		}
	}
	return nil
}

// An existing directory, even an empty one, means the one-time import has
// run. Deleting a preset can never resurrect it from a campaign on restart.
func (s *NewWizardScreen) UseWizardPresets(support string) {
	if support == "" {
		return
	}
	s.presetDir = filepath.Join(support, "WizardPresets")
	if err := os.Mkdir(s.presetDir, 0700); err != nil {
		if !errors.Is(err, os.ErrExist) {
			log.Printf("Cannot prepare wizard presets: %v", err)
		}
		return
	}
	saves := filepath.Join(support, "Saves")
	files, err := os.ReadDir(saves)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Cannot look for older wizards: %v", err)
	}
	for _, e := range files {
		if e.Type().IsRegular() && filepath.Ext(e.Name()) == ".magic-save" {
			if err := s.importWizard(filepath.Join(saves, e.Name())); err != nil {
				log.Printf("Skipped wizard import from %s: %v", e.Name(), err)
			}
		}
	}
}
