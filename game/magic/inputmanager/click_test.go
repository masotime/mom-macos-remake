package inputmanager

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestDragEndpoints(t *testing.T) {
	old, wasUpdated, hd, wide := theInputManager, updated, scale.HD, scale.Wide
	defer func() {
		theInputManager, updated, scale.HD, scale.Wide = old, wasUpdated, hd, wide
	}()
	m := &InputManager{leftClick: true, leftClickReleased: true}
	theInputManager, updated, scale.HD, scale.Wide = m, true, true, false
	read := func(e clickEvent) (int, int, bool) {
		switch e {
		case leftDown:
			return scale.PanelX + 100, scale.PanelY + 90, true
		case leftUp:
			return scale.PanelX + 247, scale.PanelY + 90, true
		case rightDown:
			return scale.PanelX + 100, scale.PanelY + 193, true
		default:
			t.Fatalf("unexpected event %v", e)
			return 0, 0, false
		}
	}
	m.readClicks(read)
	if x, y := MousePosition(); x != 100 || y != 90 {
		t.Fatalf("press hit test at %d, %d", x, y)
	}
	for range 2 {
		if x, y := LeftReleasePosition(); x != 247 || y != 90 {
			t.Fatalf("drag committed at %d, %d", x, y)
		}
	}
	m.leftClick, m.leftClickReleased, m.rightClick = false, false, true
	m.readClicks(read)
	if x, y := LeftReleasePosition(); x != 100 || y != 193 {
		t.Fatalf("stale release after right click at %d, %d", x, y)
	}
	m.rightClick, m.leftClickReleased = false, true
	m.mouseX, m.mouseY = scale.PanelX+130, scale.PanelY+80
	m.readClicks(read)
	if x, y := LeftReleasePosition(); x != 247 || y != 90 {
		t.Fatalf("separate release at %d, %d", x, y)
	}
	m.readClicks(nil)
	if x, y := LeftReleasePosition(); x != 130 || y != 80 {
		t.Fatalf("missing event should use the cursor, got %d, %d", x, y)
	}
}
