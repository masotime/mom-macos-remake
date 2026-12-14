package cityview

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func TestResourceReportPaging(t *testing.T) {
	for n, want := range map[int]int{0: 1, 1: 1, 14: 1, 15: 2, 27: 2, 28: 2, 29: 3} {
		if got := resourcePageCount(n, 14); got != want {
			t.Errorf("%d lines: got %d pages, want %d", n, got, want)
		}
	}
}

func TestResourceReportBounds(t *testing.T) {
	for n := 0; n <= 50; n++ {
		box := reportRect(n)
		if box.Empty() || !box.In(image.Rect(0, 0, 320, 200)) || box.Min.Y+box.Max.Y != 200 {
			t.Fatalf("%d rows: %v", n, box)
		}
		if n >= reportCapacity && box != reportRect(reportCapacity) {
			t.Fatal("page controls moved", n)
		}
		if n > 0 && n <= reportCapacity && box.Dy() != 70+8*n {
			t.Fatal("row height changed", n)
		}
	}
}

func TestHDResourceTargets(t *testing.T) {
	var targets []image.Rectangle
	for row := range 5 {
		targets = append(targets, resourceRowRect(row, false))
	}
	targets = append(targets, resourceRowRect(2, true), resourceRowRect(0, true))
	panel := image.Rect(4, 50, 134, 93)
	for i, r := range targets {
		if r.Empty() || !r.In(panel) {
			t.Fatalf("invalid resource bounds %v", r)
		}
		for _, old := range targets[:i] {
			if r.Overlaps(old) {
				t.Errorf("%v overlaps %v", r, old)
			}
		}
	}
	for x := 6; x < 132; x++ {
		for row, right := range map[int]int{0: 6, 2: 5} {
			pt := image.Pt(x, 55+8*row)
			left, net := pt.In(targets[row]), pt.In(targets[right])
			if left == net || left != (x < 70) {
				t.Fatalf("ambiguous target at %v", pt)
			}
		}
	}
}

func TestHDResourcePrecision(t *testing.T) {
	// The production report in Alderkeep on turn 368.
	rows := []ResourceUsage{{Count: 26}, {Count: 6}, resourceValue("Terrain", 3.84), {Count: 8}, {Count: 8}}
	if got := rateText(resourceSum(rows)); got != "51.84" {
		t.Fatal(got)
	}
	rows = append(rows, resourceValue("Cursed Lands", -25.92))
	if got := rateText(resourceSum(rows)); got != "25.92" {
		t.Fatal(got)
	}
	if rateText(10) != "10" || rateText(0) != "0" || rateText(.5) != "0.5" {
		t.Fatal("amount formatting")
	}
	power := []ResourceUsage{{Count: 3}, resourceValue("Shrine", 1.5)}
	if got := balanceReport(power, 4, "Rounding"); len(got) != 3 || resourceSum(got) != 4 || got[2].amount() != -.5 {
		t.Fatal(got)
	}
	if got := balanceReport([]ResourceUsage{{Count: 10}}, 10, "Adjustment"); len(got) != 1 {
		t.Fatal(got)
	}
	if v, c := balanceText(-59); v != "-59" || c != skin.Negative {
		t.Fatalf("shortfall: %v %v", v, c)
	}
	if v, c := balanceText(8); v != "+8" || c != skin.Positive {
		t.Fatalf("surplus: %v %v", v, c)
	}
}
