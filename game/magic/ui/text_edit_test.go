package ui

import "testing"

func TestTextBackspace(t *testing.T) {
	for _, tt := range []struct {
		in         string
		start, end int
		want       string
		cursor     int
	}{
		{"", 0, 0, "", 0},
		{"Brax", 0, 0, "Brax", 0},
		{"Brax", 4, 4, "Bra", 3},
		{"Béa", 3, 3, "Ba", 1},
		{"Béa", 1, 3, "Ba", 1},
		{"Béa", 3, 1, "Ba", 1},
		{"月光", 6, 6, "月", 3},
		{"月光", 0, 6, "", 0},
	} {
		got, pos := textBackspace(tt.in, tt.start, tt.end)
		if got != tt.want || pos != tt.cursor {
			t.Errorf("%+v got %q at %d", tt, got, pos)
		}
	}
}
