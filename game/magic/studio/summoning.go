package studio

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func arrivalUnit(u units.Unit) bool {
	return u.LbxFile == "units2.lbx" && u.Index >= 34 && u.Index <= 77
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
			f.add(u.Name, u.Realm.String(), u.Index, t.Guest == u.Index)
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
	mode := names("Sequence", []string{"Full arrival", "Short report"}, 0, func(t *Take, k int) { t.Short = k == 1 })
	if t.Short {
		mode.selected = 1
	}
	return []field{s.wizardField(), f, mode}
}
