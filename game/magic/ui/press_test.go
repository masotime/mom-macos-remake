package ui

import "testing"

func TestReleaseAfterInterruptedInput(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		pressed, released, held bool
		pending                 bool
		count                   int
	}{
		{"held", false, false, true, true, 0},
		{"normal release", false, true, false, false, 1},
		{"missed release", false, false, false, false, 0},
		{"second press", true, false, true, false, 0},
		{"fresh tap", true, true, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			releases, cancels := 0, 0
			element := &UIElement{
				isPressed:        true,
				LeftClickRelease: func(*UIElement) { releases++ },
				LeftClickCancel:  func(*UIElement) { cancels++ },
			}
			ui := UI{LeftClickedElements: []*UIElement{element}}
			ui.finishPress(tc.pressed, tc.released, tc.held)
			if element.Pressed() != tc.pending || (len(ui.LeftClickedElements) != 0) != tc.pending || releases != tc.count {
				t.Fatalf("pressed %t, pending %d, releases %d", element.Pressed(), len(ui.LeftClickedElements), releases)
			}
			wantCancel := 0
			if !tc.pending && tc.count == 0 {
				wantCancel = 1
			}
			if cancels != wantCancel {
				t.Fatalf("cancelled %d times, want %d", cancels, wantCancel)
			}
			if !tc.pending {
				ui.finishPress(false, true, false)
				if releases != tc.count || cancels != wantCancel {
					t.Fatal("replayed a stale click")
				}
			}
		})
	}
}
