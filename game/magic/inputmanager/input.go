package inputmanager

import (
    "log"
    "github.com/kazzmir/master-of-magic/game/magic/scale"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"
)

type InputManager struct {
    lastTouchX int
    lastTouchY int
    mouseX int
    mouseY int
    releaseX, releaseY int
    hasRelease bool
    Counter uint64
    touchStartTime uint64

    leftClick bool
    leftClickReleased bool
    rightClick bool
}

var theInputManager *InputManager
var updated bool
// Keep in sync with the event slots in click_darwin.m.
type clickEvent int
const (
    leftDown clickEvent = iota
    rightDown
    leftUp
)

var clickPosition func(event clickEvent) (int, int, bool)

func NewInputManager() *InputManager {
    return &InputManager{}
}

func init(){
    theInputManager = NewInputManager()
}

// AppKit can deliver the entire gesture in one Update. The UI needs the
// down point for hit testing and the up point when committing a drag.
func (manager *InputManager) readClicks(position func(clickEvent) (int, int, bool)) {
    manager.hasRelease = false
    if position == nil {
        return
    }
    if manager.leftClick || manager.rightClick {
        event := leftDown
        if manager.rightClick {
            event = rightDown
        }
        if x, y, ok := position(event); ok {
            manager.mouseX, manager.mouseY = x, y
        }
    }
    if scale.HD && manager.leftClickReleased {
        manager.releaseX, manager.releaseY, manager.hasRelease = position(leftUp)
    }
}

func (manager *InputManager) Update() {
    manager.Counter += 1

    manager.leftClick = false
    manager.leftClickReleased = false
    manager.rightClick = false

    if manager.lastTouchX == 0 && manager.lastTouchY == 0 {
        manager.mouseX, manager.mouseY = ebiten.CursorPosition()
    }

    if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
        manager.leftClick = true
    }

    if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
        manager.leftClickReleased = true
    }

    if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
        manager.rightClick = true
    }

    manager.readClicks(clickPosition)

    pressedTouchIds := inpututil.AppendJustPressedTouchIDs(nil)
    if len(pressedTouchIds) > 0 {
        touchId := pressedTouchIds[0]
        manager.lastTouchX, manager.lastTouchY = ebiten.TouchPosition(touchId)
        manager.touchStartTime = manager.Counter
    }

    touchIds := inpututil.AppendJustReleasedTouchIDs(nil)
    if len(touchIds) > 0 {
        // touchId := touchIds[0]

        duration := manager.Counter - manager.touchStartTime

        // log.Printf("Touch %v duration %v", touchId, duration)

        if duration < 40 {
            manager.leftClick = true
            manager.leftClickReleased = true
        } else {
            manager.rightClick = true
        }

        manager.mouseX, manager.mouseY = manager.lastTouchX, manager.lastTouchY
        // log.Printf("Touch %v %v %v", touchId, mouseX, mouseY)
        // log.Printf("Touches %v", touchIds)
    }

}

func Update() {
    updated = true
    theInputManager.Update()
}

// DismissNotice advances an informational screen with no choice to make.
func DismissNotice() bool {
    return LeftClick() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) ||
        inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter)
}

func LeftClick() bool {
    if !updated {
        log.Fatal("InputManager.Update() not called")
    }

    return theInputManager.leftClick
}

func LeftClickReleased() bool {
    if !updated {
        log.Fatal("InputManager.Update() not called")
    }

    return theInputManager.leftClickReleased
}

func RightClick() bool {
    if !updated {
        log.Fatal("InputManager.Update() not called")
    }

    return theInputManager.rightClick
}

func MousePosition() (int, int) {
    if !updated {
        // Standalone screen previews can use the UI without a game loop.
        return ebiten.CursorPosition()
    }

    return panelPosition(theInputManager.mouseX, theInputManager.mouseY)
}

// LeftReleasePosition is for controls that choose a value on release.
// Other platforms and synthetic input already supply the cursor at release.
func LeftReleasePosition() (int, int) {
    if updated && theInputManager.hasRelease {
        return panelPosition(theInputManager.releaseX, theInputManager.releaseY)
    }
    return MousePosition()
}

func panelPosition(x, y int) (int, int) {
    if scale.HD && !scale.Wide {
        return x - scale.PanelX, y - scale.PanelY
    }
    return x, y
}

// return normalized wheel values, which are always -1,0,1 for both x and y, no matter how far the wheel has moved
func Wheel() (float64, float64) {
    x, y := ebiten.Wheel()
    if x > 0 {
        x = min(x, 1)
    }
    if x < 0 {
        x = max(x, -1)
    }
    if y > 0 {
        y = min(y, 1)
    }
    if y < 0 {
        y = max(y, -1)
    }

    return x, y
}
