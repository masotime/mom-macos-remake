package settings

import (
    "context"
    "fmt"
    "image"
    "image/color"

    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/lib/coroutine"
    fontslib "github.com/kazzmir/master-of-magic/game/magic/fonts"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    "github.com/kazzmir/master-of-magic/game/magic/inputmanager"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
)

const settingsLayer = uilib.UILayer(5)

// adds a checkbox + label pair to the group at the given position, reading/writing
// through get/set. shared by the small handful of boolean settings on this screen.
func addCheckbox(group *uilib.UIElementGroup, fonts *fontslib.SettingsFonts, getAlpha *util.AlphaFadeFunc, x int, y int, label string, get func() bool, set func(bool)) {
    checkboxRect := image.Rect(x, y, x + 12, y + 12)
    if scale.HD {
        checkboxRect.Max.X = x + 132
        group.AddElement(&uilib.UIElement{
            Layer: settingsLayer,
            Rect: checkboxRect,
            LeftClick: func(*uilib.UIElement){ set(!get()) },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                preference(screen, element.Rect, get(), label, (*getAlpha)())
            },
        })
        return
    }

    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Rect: checkboxRect,
        LeftClick: func(element *uilib.UIElement){
            set(!get())
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            rect := element.Rect

            vector.FillRect(screen, float32(scale.Scale(rect.Min.X)), float32(scale.Scale(rect.Min.Y)), float32(scale.Scale(rect.Dx())), float32(scale.Scale(rect.Dy())), color.NRGBA{R: 32, G: 32, B: 32, A: uint8(200 * (*getAlpha)())}, false)
            util.DrawRect(screen, scale.ScaleRect(rect), color.NRGBA{R: 255, G: 255, B: 255, A: uint8(200 * (*getAlpha)())})

            if get() {
                inner := image.Rect(rect.Min.X + 3, rect.Min.Y + 3, rect.Max.X - 3, rect.Max.Y - 3)
                vector.FillRect(screen, float32(scale.Scale(inner.Min.X)), float32(scale.Scale(inner.Min.Y)), float32(scale.Scale(inner.Dx())), float32(scale.Scale(inner.Dy())), color.NRGBA{R: 255, G: 255, B: 255, A: uint8(220 * (*getAlpha)())}, false)
            }
        },
    })

    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            options.ColorScale.ScaleAlpha((*getAlpha)())
            fonts.OptionFont.PrintOptions(screen, float64(checkboxRect.Max.X + 6), float64(checkboxRect.Min.Y - 2), font.FontOptions{Scale: scale.ScaleAmount, DropShadow: true, Options: &options}, label)
        },
    })
}

type MusicSettings interface {
    GetVolume() float64
    SetVolume(float64)
    IsMusicEnabled() bool
    SetMusicEnabled(bool)
}

func MakeSettingsUI(yield coroutine.YieldFunc, parentUI *uilib.UI, cache *lbx.LbxCache, imageCache *util.ImageCache, settings *Settings, musicSettings MusicSettings) (*uilib.UIElementGroup, context.Context) {
    fonts := fontslib.MakeSettingsFonts(cache)

    group := uilib.MakeGroup()
    quit, cancel := context.WithCancel(context.Background())

    background, _ := imageCache.GetImage("load.lbx", 11, 0)

    getAlpha := group.MakeFadeIn(7)

    group.AddElement(&uilib.UIElement{
        Layer: 4,
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            if scale.HD {
                settingsPage(screen, "Game settings", getAlpha())
                return
            }
            var backgroundOptions ebiten.DrawImageOptions
            backgroundOptions.ColorScale.ScaleAlpha(getAlpha())
            scale.DrawScaled(screen, background, &backgroundOptions)
        },
    })

    ok, _ := imageCache.GetImage("load.lbx", 4, 0)

    done := func(*uilib.UIElement){
        getAlpha = group.MakeFadeOut(7)
        group.AddDelay(7, cancel)
    }
    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Rect: util.ImageRect(266, 176, ok),
        LeftClick: done,
        Escape: done,
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            if scale.HD {
                uilib.DrawHDButton(screen, element.Rect, "OK", settingsHover(element.Rect), getAlpha())
                return
            }
            var options ebiten.DrawImageOptions
            options.GeoM.Translate(float64(element.Rect.Min.X), float64(element.Rect.Min.Y))
            options.ColorScale.ScaleAlpha(getAlpha())
            scale.DrawScaled(screen, ok, &options)
        },
    })

    keysButtonRect := image.Rect(214, 176, 214 + 40, 176 + 13)
    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Rect: keysButtonRect,
        LeftClick: func(element *uilib.UIElement){
            keysGroup, keysQuit := MakeKeysUI(yield, parentUI, cache, imageCache, settings.Keybindings)
            runNestedUI(yield, parentUI, keysGroup, keysQuit)
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            if scale.HD {
                uilib.DrawHDButton(screen, element.Rect, "Keys", settingsHover(element.Rect), getAlpha())
                return
            }
            rect := element.Rect
            vector.FillRect(screen, float32(scale.Scale(rect.Min.X)), float32(scale.Scale(rect.Min.Y)), float32(scale.Scale(rect.Dx())), float32(scale.Scale(rect.Dy())), color.NRGBA{R: 96, G: 60, B: 20, A: uint8(255 * getAlpha())}, false)
            util.DrawRect(screen, scale.ScaleRect(rect), color.NRGBA{R: 255, G: 200, B: 100, A: uint8(255 * getAlpha())})

            var options ebiten.DrawImageOptions
            options.ColorScale.ScaleAlpha(getAlpha())
            fonts.OptionFont.PrintOptions(screen, float64(rect.Min.X + 6), float64(rect.Min.Y + 3), font.FontOptions{Scale: scale.ScaleAmount, DropShadow: true, Options: &options}, "Keys")
        },
    })

    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            options.ColorScale.ScaleAlpha(getAlpha())
            if scale.HD { return }
            fonts.OptionFont.PrintOptions(screen, 30, 40, font.FontOptions{Scale: scale.ScaleAmount, DropShadow: true, Options: &options}, fmt.Sprintf("Volume: %02d%%", int(musicSettings.GetVolume() * 100)))
        },
    })

    slider, _ := imageCache.GetImage("spellscr.lbx", 3, 0)

    volumeClicked := false
    volumeRect := image.Rect(30, 50, 30 + 80, 50 + slider.Bounds().Dy())
    if scale.HD { volumeRect = image.Rect(30, 52, 288, 61) }
    group.AddElement(&uilib.UIElement{
        Layer: settingsLayer,
        Rect: volumeRect,
        Inside: func(this *uilib.UIElement, x int, y int){
            if volumeClicked {
                musicSettings.SetVolume(min(1, float64(x) / float64(this.Rect.Dx() - 1)))
            }
        },
        LeftClick: func(element *uilib.UIElement){
            volumeClicked = true
            if scale.HD {
                x, _ := inputmanager.MousePosition()
                musicSettings.SetVolume(sliderValue(element.Rect, scale.Unscale(x) - element.Rect.Min.X))
            }
        },
        LeftClickRelease: func(element *uilib.UIElement){
            volumeClicked = false
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            if scale.HD {
                drawVolume(screen, element.Rect, musicSettings.GetVolume(), getAlpha())
                return
            }
            backgroundRect := element.Rect
            backgroundRect.Max.X += 5
            backgroundRect.Min.X -= 1
            backgroundRect.Min.Y -= 1

            vector.FillRect(screen, float32(scale.Scale(backgroundRect.Min.X)), float32(scale.Scale(backgroundRect.Min.Y)), float32(scale.Scale(backgroundRect.Dx())), float32(scale.Scale(backgroundRect.Dy())), color.NRGBA{R: 32, G: 32, B: 32, A: uint8(200 * getAlpha())}, false)
            util.DrawRect(screen, scale.ScaleRect(backgroundRect), color.NRGBA{R: 255, G: 255, B: 255, A: uint8(200 * getAlpha())})

            var options ebiten.DrawImageOptions
            options.ColorScale.ScaleAlpha(getAlpha())
            options.GeoM.Translate(float64(element.Rect.Min.X) + float64(element.Rect.Dx()) * musicSettings.GetVolume(), float64(element.Rect.Min.Y))
            options.GeoM.Translate(float64(-slider.Bounds().Dx()/2), 0)
            scale.DrawScaled(screen, slider, &options)

            // util.DrawRect(screen, scale.ScaleRect(element.Rect), color.RGBA{R: 255, A: 255})
        },
    })

    addCheckbox(group, fonts, &getAlpha, 30, 84, "End Of Turn Wait",
        func() bool { return settings.EndOfTurnWait },
        func(value bool) { settings.EndOfTurnWait = value },
    )

    addCheckbox(group, fonts, &getAlpha, 30, 106, "Strategic Combat Only",
        func() bool { return settings.StrategicCombatOnly },
        func(value bool) { settings.StrategicCombatOnly = value },
    )

    const rightColumn = 163
    addCheckbox(group, fonts, &getAlpha, rightColumn, 106, "Wizard casts spells on AUTO",
        func() bool { return settings.WizardCastsOnAuto },
        func(value bool) { settings.WizardCastsOnAuto = value },
    )

    // maps to the single existing music on/off flag - the original game's separate
    // "Event Music" checkbox would need songs classified into background vs. event
    // categories, which doesn't exist yet, so it's left as a future addition.
    addCheckbox(group, fonts, &getAlpha, 30, 128, "Background Music",
        musicSettings.IsMusicEnabled,
        musicSettings.SetMusicEnabled,
    )
     // gates the monthly event roll: when off,
     // no new random events are rolled while in-flight ones (plague, conjunctions)
     // still run through their normal decay path.
    addCheckbox(group, fonts, &getAlpha, 30, 150, "Random Events",
        func() bool { return settings.RandomEvents },
        func(value bool) { settings.RandomEvents = value },
    )

    addCheckbox(group, fonts, &getAlpha, rightColumn, 128, "Enemy Spells",
        func() bool { return settings.EnemySpells },
        func(value bool) { settings.EnemySpells = value },
    )
    addCheckbox(group, fonts, &getAlpha, rightColumn, 150, "Aggressive AI",
        func() bool { return settings.AggressiveAI },
        func(value bool) { settings.AggressiveAI = value },
    )

    return group, quit
}
