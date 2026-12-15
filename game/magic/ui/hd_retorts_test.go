package ui

import (
	"image"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestRetortHints(t *testing.T) {
	for ability := data.Retort(0); ability < data.RetortNone; ability++ {
		title, body, ok := strings.Cut(RetortHint(ability), "\n")
		if !ok || title != ability.String() || body == "" {
			t.Errorf("missing effect for %v", ability)
		}
	}
	if RetortHint(data.RetortNone) != "" {
		t.Fatal("empty ability should have no tooltip")
	}
}

func TestRetortHitBoxes(t *testing.T) {
	defer scale.UpdateScale(scale.ScaleAmount)
	scale.UpdateScale(7)
	var all []data.Retort
	for r := data.Retort(0); r < data.RetortNone; r++ {
		all = append(all, r)
	}
	for _, tc := range []struct {
		area      image.Rectangle
		center    bool
		abilities []data.Retort
	}{
		{image.Rect(117, 36, 266, 57), false, all}, // Mirror including rewards
		{image.Rect(9, 155, 107, 177), true, all[:8]},
		{image.Rect(9, 164, 107, 177), true, all[11:17]},
		{image.Rect(9, 164, 107, 177), true, all[1:2]},
	} {
		labels, size := retortLayout(tc.abilities, tc.area, tc.center)
		if len(labels) != len(tc.abilities) {
			t.Fatal("missing retort")
		}
		for i, l := range labels {
			if l.ability != tc.abilities[i] || l.rect.Empty() || !l.rect.In(tc.area) || float64(l.rect.Dy()) < size {
				t.Errorf("%v at %v, size %g in %v", l.ability, l.rect, size, tc.area)
			}
			for _, prev := range labels[:i] {
				if l.rect.Overlaps(prev.rect) {
					t.Errorf("labels overlap %v %v", l, prev)
				}
			}
		}
	}
}

func TestRetortCreationHints(t *testing.T) {
	for r := data.RetortAlchemy; r < data.RetortNone; r++ {
		lines := strings.Split(CreationHint(r), "\n")
		if len(lines) != 3 || lines[0] != r.String() || !strings.Contains(lines[1], "pick") || !strings.HasSuffix(RetortHint(r), lines[2]) {
			t.Errorf("%s creation hint %q", r, lines)
		}
		locked := !r.HasRequiredBooks(nil)
		if strings.Contains(lines[1], "Requires") != locked || (r.DependencyExplanation() != "") != locked {
			t.Errorf("%v missing or incorrect requirement", r)
		}
	}
	if CreationHint(data.RetortNone) != "" || !strings.Contains(CreationHint(data.RetortMyrran), "3 picks") || !strings.Contains(CreationHint(data.RetortRunemaster), "2 books in each of 3 realms") {
		t.Error("creation hint prices or realm counts")
	}
}
