package maplib

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Lair records are shared between the two planes. A cleared encounter
// leaves a hole in the draw, available for a town reduced to ruins.
const EncounterSlots = 102

type EncounterRecord struct {
	Point data.PlanePoint
	Site  *ExtraEncounter
}

func (r EncounterRecord) category() int {
	switch r.Site.Type {
	case EncounterTypePlaneTower:
		return 0
	case EncounterTypeChaosNode, EncounterTypeNatureNode, EncounterTypeSorceryNode:
		return 1
	default:
		return 2
	}
}

func compareEncounter(a, b EncounterRecord) int {
	return cmp.Or(cmp.Compare(a.category(), b.category()), cmp.Compare(a.Point.Plane, b.Point.Plane),
		cmp.Compare(a.Point.Y, b.Point.Y), cmp.Compare(a.Point.X, b.Point.X))
}

// IndexEncounters preserves numbered sites. Older HD campaigns and Studio
// maps lack creation order. Fill gaps in a stable order, with towers first,
// then nodes and ordinary lairs, retaining even oversized custom layouts.
func IndexEncounters(arcanus, myrror *Map) []EncounterRecord {
	table := make([]EncounterRecord, EncounterSlots)
	var pending []EncounterRecord
	for _, world := range []*Map{arcanus, myrror} {
		if world == nil {
			continue
		}
		for p, extras := range world.ExtraMap {
			site, _ := extras[ExtraKindEncounter].(*ExtraEncounter)
			if site == nil {
				continue
			}
			record := EncounterRecord{Point: data.PlanePoint{Plane: world.Plane, X: p.X, Y: p.Y}, Site: site}
			if i := site.Slot - 1; i >= 0 && i < len(table) {
				if table[i].Site == nil {
					table[i] = record
					continue
				}
				// A duplicate slot in a custom save must resolve the same
				// way regardless of map iteration order.
				if compareEncounter(record, table[i]) < 0 {
					record, table[i] = table[i], record
				}
			}
			pending = append(pending, record)
		}
	}
	slices.SortFunc(pending, compareEncounter)
	i := 0
	for _, record := range pending {
		for i < len(table) && table[i].Site != nil {
			i++
		}
		if i == len(table) {
			table = append(table, record)
		} else {
			table[i] = record
		}
		record.Site.Slot = i + 1
		i++
	}
	return table
}
