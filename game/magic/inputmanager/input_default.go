//go:build !js
package inputmanager

import (
    "runtime"
    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/inpututil"
)

func IsQuitKey(key ebiten.Key) bool {
    return key == ebiten.KeyEscape || (runtime.GOOS != "darwin" && key == ebiten.KeyCapsLock)
}

func IsQuitPressed() bool {
    // On Mac, Cmd-Q and the window close button are handled by Ebitengine.
    // Escape still cancels setup screens, but must never discard a campaign.
    if runtime.GOOS == "darwin" {
        return false
    }
    return inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyCapsLock)
}
