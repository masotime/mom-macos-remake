package combat

import (
    "image"
    "image/color"
    "log"
    "fmt"

    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"

    "github.com/hajimehoshi/ebiten/v2"
)

type CombatEndScreenState int
const (
    CombatEndScreenRunning CombatEndScreenState = iota
    CombatEndScreenDone
)

type CombatEndScreenResult int
const (
    CombatEndScreenResultWin CombatEndScreenResult = iota
    CombatEndScreenResultLose
    CombatEndScreenResultRetreat
    CombatEndScreenResultMutualLoss
    CombatEndScreenResultStalemate
    CombatEndScreenResultEnemyRetreat
)

func (state CombatState) ResultFor(team Team) CombatEndScreenResult {
    switch {
        case state == CombatStateStalemate: return CombatEndScreenResultStalemate
        case state == CombatStateMutualLoss: return CombatEndScreenResultMutualLoss
        case state == CombatStateAttackerFlee || state == CombatStateDefenderFlee:
            if state.IsWinner(team) { return CombatEndScreenResultEnemyRetreat }
            return CombatEndScreenResultRetreat
        case state.IsWinner(team): return CombatEndScreenResultWin
    }
    return CombatEndScreenResultLose
}

type CombatEndScreen struct {
    Result CombatEndScreenResult
    report companyReport
    UnitsLost int
    Items string
    Location string
    Fame int
    // when fighting in a city, citizens and buildings may be lost
    PopulationLost int
    BuildingsLost int
    Destroyed []string
    Cache *lbx.LbxCache
    ImageCache util.ImageCache
    UI *uilib.UI
    State CombatEndScreenState
}

func MakeCombatEndScreen(cache *lbx.LbxCache, result CombatEndScreenResult, unitsLost int, fame int, populationLost int, buildingsLost int) *CombatEndScreen {
    end := &CombatEndScreen{
        Cache: cache,
        ImageCache: util.MakeImageCache(cache),
        Result: result,
        UnitsLost: unitsLost,
        Fame: fame,
        PopulationLost: populationLost,
        BuildingsLost: buildingsLost,
        State: CombatEndScreenRunning,
    }

    end.UI = end.MakeUI()
    return end
}

// PopulationLost counts citizen figures, each representing 1,000 residents.
func (end *CombatEndScreen) townLoss() string {
    people, buildings := "", ""
    if end.PopulationLost > 0 {
        people = fmt.Sprintf("%d,000 residents lost", end.PopulationLost)
    }
    if end.BuildingsLost == 1 {
        buildings = "1 building destroyed"
    } else if end.BuildingsLost > 1 {
        buildings = fmt.Sprintf("%d buildings destroyed", end.BuildingsLost)
    }
    if people != "" && buildings != "" {
        return people + ", " + buildings
    }
    return people + buildings
}

func (end *CombatEndScreen) MakeUI() *uilib.UI {
    const fadeSpeed = 7

    ui := &uilib.UI{
        Draw: func(ui *uilib.UI, screen *ebiten.Image){
            ui.StandardDraw(screen)
        },
    }

    getAlpha := ui.MakeFadeIn(fadeSpeed)

    extraText2 := end.townLoss()

    extraText := ""
    switch {
        case end.Fame > 0:
            extraText = fmt.Sprintf("You gained %v fame", end.Fame)
        case end.Fame < 0:
            extraText = fmt.Sprintf("You lost %v fame", -end.Fame)
    }
    if end.Result == CombatEndScreenResultRetreat && end.UnitsLost > 0 {
        if extraText != "" { extraText += "  " }
        if end.UnitsLost == 1 {
            extraText += "1 unit lost while fleeing"
        } else {
            extraText += fmt.Sprintf("%d units lost while fleeing", end.UnitsLost)
        }
    }

    closing := false
    element := &uilib.UIElement{
        Rect: image.Rect(0, 0, data.ScreenWidth, data.ScreenHeight),
        LeftClick: func(element *uilib.UIElement){
            if closing { return }
            closing = true
            getAlpha = ui.MakeFadeOut(fadeSpeed)
            ui.AddDelay(fadeSpeed, func(){
                end.State = CombatEndScreenDone
            })
        },
    }
    ui.SetElementsFromArray([]*uilib.UIElement{element})
    if scale.HD {
        element.Escape = element.LeftClick
        element.Draw = func(_ *uilib.UIElement, screen *ebiten.Image) {
            end.drawHDBattleEnd(screen, extraText, extraText2, getAlpha())
        }
        return ui
    }

    fontLbx, err := end.Cache.GetLbxFile("fonts.lbx")
    if err != nil {
        log.Printf("Unable to read fonts.lbx: %v", err)
        return nil
    }

    fonts, err := font.ReadFonts(fontLbx, 0)
    if err != nil {
        log.Printf("Unable to read fonts from fonts.lbx: %v", err)
        return nil
    }

    titleRed := color.RGBA{R: 0x50, G: 0x00, B: 0x0e, A: 0xff}
    titlePalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        titleRed,
        titleRed,
        titleRed,
        titleRed,
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    titleFont := font.MakeOptimizedFontWithPalette(fonts[4], titlePalette)

    black := color.RGBA{R: 0, G: 0, B: 0, A: 0xff}
    extraPalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0, A: 0},
        color.RGBA{R: 0, G: 0, B: 0, A: 0},
        black, black, black,
        black, black, black,
    }

    extraFont := font.MakeOptimizedFontWithPalette(fonts[1], extraPalette)

    var pic *ebiten.Image
    switch end.Result {
        case CombatEndScreenResultWin, CombatEndScreenResultEnemyRetreat:
            pic, _ = end.ImageCache.GetImage("scroll.lbx", 10, 0)
        case CombatEndScreenResultLose, CombatEndScreenResultRetreat, CombatEndScreenResultMutualLoss, CombatEndScreenResultStalemate:
            pic, _ = end.ImageCache.GetImage("scroll.lbx", 11, 0)
    }

    extraText2Render := extraFont.CreateWrappedText(float64(pic.Bounds().Dx() - 2), 1, extraText2)

    element.Draw = func(_ *uilib.UIElement, screen *ebiten.Image) {
        bottom, _ := end.ImageCache.GetImage("help.lbx", 1, 0)

        picLength := 90
        fontY := picLength

        if extraText2 != "" {
            picLength += extraFont.Height()
        }

        picLength += extraFont.Height()

        subPic := pic.SubImage(image.Rect(0, 0, pic.Bounds().Dx(), picLength)).(*ebiten.Image)

        var options ebiten.DrawImageOptions
        options.GeoM.Translate(float64(50), float64(30))
        options.ColorScale.ScaleAlpha(getAlpha())
        scale.DrawScaled(screen, subPic, &options)

        fontOptions := font.FontOptions{Justify: font.FontJustifyCenter, Options: &options, Scale: scale.ScaleAmount}

        titleX, titleY := options.GeoM.Apply(float64(110), float64(25))
        switch end.Result {
            case CombatEndScreenResultWin:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "You are triumphant")
            case CombatEndScreenResultEnemyRetreat:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "The enemy retreated")
            case CombatEndScreenResultStalemate:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "Stalemate")
            case CombatEndScreenResultMutualLoss:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "Both armies were lost")
            case CombatEndScreenResultLose:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "You have been defeated")
            case CombatEndScreenResultRetreat:
                titleFont.PrintOptions(screen, titleX, titleY, fontOptions, "Your forces have retreated")
        }

        extraX, extraY := options.GeoM.Apply(float64(110), float64(fontY))

        options.GeoM.Translate(0, float64(picLength))
        scale.DrawScaled(screen, bottom, &options)

        extraFont.PrintOptions(screen, extraX, extraY, fontOptions, extraText)

        if extraText2 != "" {
            extraY += float64((extraFont.Height() + 1))
            extraFont.RenderWrapped(screen, extraX, extraY, extraText2Render, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, Options: &options})
        }
    }

    return ui
}

func (end *CombatEndScreen) Update() CombatEndScreenState {
    end.UI.StandardUpdate()
    return end.State
}

func (end *CombatEndScreen) Draw(screen *ebiten.Image) {
    end.UI.Draw(end.UI, screen)
}
