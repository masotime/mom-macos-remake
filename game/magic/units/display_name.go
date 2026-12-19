package units

import (
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Only troop types recruited by more than one race need a qualifier.
// Keep the roster names themselves stable for saves, help and spell lookup.
var sharedTroopNames = func() map[string]bool {
	first := make(map[string]data.Race)
	shared := make(map[string]bool)
	for _, u := range AllUnits {
		if !u.isTroop() {
			continue
		}
		if prior, ok := first[u.Name]; ok && prior != u.Race {
			shared[u.Name] = true
		}
		first[u.Name] = u.Race
	}
	return shared
}()

func (u Unit) isTroop() bool {
	switch u.Race {
	case data.RaceNone, data.RaceHero, data.RaceFantastic, data.RaceAll:
		return false
	}
	return true
}

func (u Unit) DisplayName() string {
	switch u.Name {
	case "ElvenLord":
		return "Elven Lords"
	case "WereWolves":
		return "Werewolves"
	case "Doom Drake":
		return "Doom Drakes"
	}
	if u.isTroop() && sharedTroopNames[u.Name] {
		prefix := u.Race.String() + " "
		if !strings.HasPrefix(u.Name, prefix) {
			return prefix + u.Name
		}
	}
	return u.Name
}

// DisplayName preserves personal names. Use the original race even after
// a troop becomes undead or fantastic through Chaos Channels.
func DisplayName(u interface {
	GetName() string
	GetRawUnit() Unit
}) string {
	raw := u.GetRawUnit()
	if name := u.GetName(); name != raw.Name {
		return name
	}
	return raw.DisplayName()
}
