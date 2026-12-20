package citylistview

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestTiesKeepTheirPlaces(t *testing.T) {
	a := &city.City{Name: "Mainz", X: 1, Plane: data.PlaneArcanus}
	b := &city.City{Name: "Mainz", X: 2, Plane: data.PlaneArcanus}
	c := &city.City{Name: "Mainz", X: 1, Plane: data.PlaneMyrror}
	for _, column := range []int{byName, byPopulation, byRace} {
		p := Position{column: column}
		rows := []*city.City{c, a, b}
		p.sort(rows)
		if !slices.Equal(rows, []*city.City{a, b, c}) {
			t.Fatalf("ambiguous ascending order in column %d", column)
		}
		p.descending = true
		p.sort(rows)
		if !slices.Equal(rows, []*city.City{c, b, a}) {
			t.Fatalf("ambiguous descending order in column %d", column)
		}
	}
}
