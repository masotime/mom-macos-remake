package pathfinding

import (
	"image"
	"slices"
	"testing"
)

func TestOverlandSearchWindow(t *testing.T) {
	// A narrow high ridge is expensive but passable. The rival accepts
	// its first route along the row. A human can go around immediately.
	a, b := image.Pt(3, 3), image.Pt(8, 3)
	ridge := 4.0
	price := func(x, y int) float64 {
		if y == 3 && x > 3 && x < 8 {
			return ridge
		}
		return 1
	}
	around := Path{a, {4, 4}, {5, 4}, {6, 4}, {7, 4}, b}
	through := Path{a, {4, 3}, {5, 3}, {6, 3}, {7, 3}, b}
	check := func(local bool, want Path) {
		t.Helper()
		if got, ok := FindOverlandPath(a, b, 60, 40, local, price); !ok || !slices.Equal(got, want) {
			t.Fatalf("local %t ridge %v, got %v, want %v", local, ridge, got, want)
		}
	}
	check(false, around)
	check(true, through)
	ridge = Infinity
	check(true, around)
}

func TestOverlandTiesAndEdges(t *testing.T) {
	one := func(int, int) float64 { return 1 }
	for _, want := range []Path{
		{{59, 2}, {0, 2}, {1, 2}, {2, 2}, {3, 3}, {4, 4}},
		{{6, 7}, {5, 7}, {4, 7}, {3, 6}, {2, 7}},
		{{11, 9}, {10, 10}, {9, 11}, {10, 12}, {11, 13}},
	} {
		if got, ok := FindOverlandPath(want[0], want[len(want)-1], 60, 40, false, one); !ok || !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	// Do not inherit the byte limit on path costs, unsafe polar
	// predecessor reads, or long detours through zero-price terrain.
	for _, tc := range []struct {
		width, height, row int
		price              float64
	}{
		{60, 40, 0, 1}, {60, 40, 39, 1}, {60, 40, 15, 0}, {200, 150, 149, 1},
	} {
		route, ok := FindOverlandPath(image.Pt(17, tc.row), image.Pt(10, tc.row), tc.width, tc.height, false, func(int, int) float64 { return tc.price })
		if !ok || len(route) != 8 {
			t.Fatal(tc, route)
		}
		for _, p := range route {
			if !p.In(image.Rect(0, 0, tc.width, tc.height)) {
				t.Fatal("off map", p)
			}
		}
	}
}

func TestOverlandExpensiveCorridor(t *testing.T) {
	cost := func(x, y int) float64 {
		if (y == 2 || y == 4) && x >= 1 && x <= 26 || x == 26 && y == 3 {
			return 4
		}
		return Infinity
	}
	path, ok := FindOverlandPath(image.Pt(1, 2), image.Pt(1, 4), 60, 40, false, cost)
	if !ok || len(path) != 51 {
		t.Fatal("failed beyond 254 half moves", path)
	}
}
