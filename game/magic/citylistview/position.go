package citylistview

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

const maxRows = 9

const (
	byName = iota
	byRace
	byPopulation
	byGold
	byProduction
	byProject
	byTime
)

// Position belongs to the current campaign. Keep the viewport between
// visits, but rebuild its rows from live towns after a production change.
type Position struct {
	FirstRow   int
	column     int
	descending bool
	selected   *data.PlanePoint
}

func (p *Position) sort(cities []*city.City) {
	slices.SortFunc(cities, func(a, b *city.City) int {
		if p.descending {
			a, b = b, a
		}
		// Towns come from a map. Even identical names across planes
		// must have a stable position when we come back from a town.
		var order int
		switch p.column {
		case byRace:
			order = cmp.Compare(a.Race.String(), b.Race.String())
		case byPopulation:
			order = cmp.Compare(a.Population, b.Population)
		case byGold:
			order = cmp.Compare(a.GoldSurplus(), b.GoldSurplus())
		case byProduction:
			order = cmp.Compare(int(a.WorkProductionRate()), int(b.WorkProductionRate()))
		case byProject:
			order = cmp.Compare(a.ProducingString(), b.ProducingString())
		case byTime:
			order = cmp.Compare(a.ProducingTurnsLeft(), b.ProducingTurnsLeft())
		}
		return cmp.Or(order, cmp.Compare(a.Name, b.Name), cmp.Compare(a.Plane, b.Plane), cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
	})
}

func clampRow(row, count int) int {
	return max(0, min(row, count-maxRows))
}
