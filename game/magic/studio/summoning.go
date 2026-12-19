package studio

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func arrivalUnit(u units.Unit) bool {
	return u.LbxFile == "units2.lbx" && u.Index >= 34 && u.Index <= 77
}

// Resolve the spell by the unit record used in the game, independent of
// the label in the picker. The second unit sheet starts at record 120.
func (s *Stage) summoningTier(guest int) (spellbook.SpellRarity, bool) {
	if guest < 0 {
		return spellbook.SpellRarityVeryRare, true
	}
	for _, sp := range s.spells.Spells {
		if sp.IsSummoning() && sp.Summoned == 120+guest {
			return sp.Rarity, true
		}
	}
	// Three extra gallery creatures have no associated summoning spell.
	return spellbook.SpellRarityCommon, false
}

func openArrival(t Take) (*summon.Summon, error) {
	var scene *summon.Summon
	switch t.Guest {
	case skin.UnknownArtifact:
		scene = summon.ArtifactArrival(t.Wizard, t.Short)
	case skin.UnknownHero, skin.UnknownHeroine, skin.UnknownChampion:
		scene = summon.HeroArrival(t.Wizard, t.Guest == skin.UnknownChampion, t.Short, t.Guest == skin.UnknownHeroine)
	default:
		for _, u := range units.AllUnits {
			if u.Index == t.Guest && arrivalUnit(u) {
				scene = summon.UnitArrival(u, t.Wizard, t.Short)
				break
			}
		}
	}
	if scene == nil {
		return nil, fmt.Errorf("unknown summon %d", t.Guest)
	}
	if err := scene.Prepare(); err != nil {
		return nil, err
	}
	return scene, nil
}

func (s *Stage) arrivalFields() []field {
	t := s.take
	f := field{label: "Guest", set: func(t *Take, k int) { t.Guest = k }}
	for _, u := range units.AllUnits {
		if arrivalUnit(u) {
			detail := u.Realm.String()
			if tier, ok := s.summoningTier(u.Index); ok {
				detail += " · " + tier.String()
			}
			f.add(u.Name, detail, u.Index, t.Guest == u.Index)
		}
	}
	for _, guest := range []item{
		{"Hero", "Arcane", skin.UnknownHero},
		{"Heroine", "Arcane", skin.UnknownHeroine},
		{"Champion", "Arcane", skin.UnknownChampion},
		{"Artifact", "Arcane", skin.UnknownArtifact},
	} {
		f.add(guest.title, guest.detail, guest.key, guest.key == t.Guest)
	}
	mode := names("Sequence", []string{"Full arrival", "Detect Magic", "Short report"}, 0, func(t *Take, k int) {
		t.Report, t.Short = k == 1, k == 2
	})
	if t.Short {
		mode.selected = 2
	} else if t.Report {
		mode.selected = 1
	}
	return []field{s.wizardField(), f, mode}
}
