package cityview

import (
    "context"
    "image"
    "math/rand/v2"

    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
    fontslib "github.com/kazzmir/master-of-magic/game/magic/fonts"

    "github.com/hajimehoshi/ebiten/v2"
)

func MakeNewBuildingView(cache *lbx.LbxCache, city *citylib.City, player *playerlib.Player, newBuilding buildinglib.Building, name string) (*uilib.UI, context.Context, error) {
    // Standalone previews have only the resulting town. Live casts supply
    // both snapshots so removals (e.g. Consecration) are visible too.
    var scene *TownSpell
    if scale.HD {
        before := TownSnapshot(city)
        before.Buildings.Remove(newBuilding)
        before.RemoveEnchantments(data.GetCityEnchantmentByName(name))
        scene = &TownSpell{Before: before, After: city, Name: name, Building: newBuilding}
    }
    return makeBuildingView(cache, city, player, newBuilding, city.String(), "You cast " + name, scene)
}

// A nil city signifies an announced return in unexplored territory.
func MakeReturnView(cache *lbx.LbxCache, city *citylib.City, title, caption string) (*uilib.UI, context.Context, error) {
    return makeBuildingView(cache, city, nil, buildinglib.BuildingFortress, title, caption, nil)
}

func makeBuildingView(cache *lbx.LbxCache, city *citylib.City, player *playerlib.Player, newBuilding buildinglib.Building, title, caption string, scene *TownSpell) (*uilib.UI, context.Context, error) {
    imageCache := util.MakeImageCache(cache)

    var background *ebiten.Image
    var fonts *fontslib.CityViewFonts
    if !scale.HD {
        background, _ = imageCache.GetImage("spellscr.lbx", 73, 0)
        var err error
        fonts, err = fontslib.MakeCityViewFonts(cache)
        if err != nil {
            return nil, context.Background(), err
        }
    }
    var buildingSlots []BuildingSlot
    var cast *townRenderer
    if scene != nil && scale.HD {
        cast = scene.renderer()
    } else if city != nil {
        buildingSlots = makeBuildingSlots(city)
    }

    geom := ebiten.GeoM{}
    if scale.HD { geom.Translate(52, 23) } else { geom.Translate(30, 30) }

    var getAlpha util.AlphaFadeFunc
    fadeSpeed := uint64(7)

    quit, cancel := context.WithCancel(context.Background())

    var ui *uilib.UI

    closing := false
    ui = &uilib.UI{
        LeftClick: func() {
            if closing { return }
            closing = true
            getAlpha = ui.MakeFadeOut(fadeSpeed)
            ui.AddDelay(fadeSpeed, func(){
                cancel()
            })
        },
        Draw: func(ui *uilib.UI, screen *ebiten.Image) {
            if scale.HD {
                if cast != nil && cast.opening(screen, ui.Counter, getAlpha()) { return }
                cityCastingFrame(screen, title, caption, getAlpha())
                if cast != nil {
                    cast.draw(screen, ui.Counter, &imageCache, fonts, player, getAlpha())
                    return
                }
            } else {
                var options ebiten.DrawImageOptions

                options.ColorScale.ScaleAlpha(getAlpha())
                options.GeoM = geom

                scale.DrawScaled(screen, background, &options)

                titleX, titleY := options.GeoM.Apply(float64(background.Bounds().Dx()) / 2, float64(7))

                fonts.BigFont.PrintOptions(screen, titleX, titleY, font.FontOptions{Justify: font.FontJustifyCenter, Options: &options, Scale: scale.ScaleAmount}, title)

                descriptionX, descriptionY := options.GeoM.Apply(float64(background.Bounds().Dx()) / 2, float64(background.Bounds().Dy() - fonts.CastFont.Height() - 2))
                fonts.CastFont.PrintOptions(screen, descriptionX, descriptionY, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, Options: &options}, caption)
            }

            geom2 := geom
            geom2.Translate(5, 27)

            x1, y1 := geom2.Apply(0, 0)
            // FIXME: get this rectangle from city-screen.go
            x2, y2 := geom2.Apply(206, 96)

            cityScapeScreen := screen.SubImage(scale.ScaleRect(image.Rect(int(x1), int(y1), int(x2), int(y2)))).(*ebiten.Image)
            if city == nil {
                drawDistantFortress(cityScapeScreen, geom2, ui.Counter, getAlpha())
                return
            }
            drawCityScape(cityScapeScreen, city, buildingSlots, buildinglib.BuildingNone, 0, newBuilding, ui.Counter, &imageCache, fonts, player, geom2, getAlpha())
        },
    }

    getAlpha = ui.MakeFadeIn(fadeSpeed)

    ui.SetElementsFromArray([]*uilib.UIElement{{Escape: func(*uilib.UIElement) { ui.LeftClick() }}})

    return ui, quit, nil
}

func MakeEnchantmentView(cache *lbx.LbxCache, city *citylib.City, player *playerlib.Player, enchantment data.CityEnchantment) (*uilib.UI, context.Context, error) {
    enchantmentBuilding, ok := buildinglib.EnchantmentBuildings()[enchantment]
    if !ok {
        enchantmentBuilding = buildinglib.BuildingNone
    }

    return MakeNewBuildingView(cache, city, player, enchantmentBuilding, enchantment.Name())
}

// returns a UI, context, and a function to invoke to cause some buildings to be destroyed, as well as stopping the quake animation
func MakeEarthquakeView(cache *lbx.LbxCache, city *citylib.City, player *playerlib.Player) (*uilib.UI, context.Context, func (*set.Set[buildinglib.Building]), error) {
    imageCache := util.MakeImageCache(cache)

    background, _ := imageCache.GetImage("spellscr.lbx", 73, 0)
    buildingSlots := makeBuildingSlots(city)
    fonts, err := fontslib.MakeCityViewFonts(cache)
    if err != nil {
        return nil, context.Background(), nil, err
    }

    geom := ebiten.GeoM{}
    if scale.HD { geom.Translate(52, 23) } else { geom.Translate(30, 30) }

    var getAlpha util.AlphaFadeFunc
    fadeSpeed := uint64(7)

    quit, cancel := context.WithCancel(context.Background())

    quake := true

    var ui *uilib.UI

    stopQuake := func (destroyed *set.Set[buildinglib.Building]) {
        quake = false

        for i, _ := range buildingSlots {
            if destroyed.Contains(buildingSlots[i].Building) {
                buildingSlots[i].IsRubble = true
                buildingSlots[i].RubbleIndex = rand.N(4)
            }
        }
    }

    ui = &uilib.UI{
        LeftClick: func() {
            getAlpha = ui.MakeFadeOut(fadeSpeed)
            ui.AddDelay(fadeSpeed, func(){
                cancel()
            })
        },
        Draw: func(ui *uilib.UI, screen *ebiten.Image) {
            if scale.HD {
                cityCastingFrame(screen, city.String(), "Earthquake!", getAlpha())
            } else {
                var options ebiten.DrawImageOptions

                options.ColorScale.ScaleAlpha(getAlpha())
                options.GeoM = geom

                scale.DrawScaled(screen, background, &options)

                titleX, titleY := options.GeoM.Apply(float64(background.Bounds().Dx()) / 2, float64(7))

                fonts.BigFont.PrintOptions(screen, titleX, titleY, font.FontOptions{Justify: font.FontJustifyCenter, Options: &options, Scale: scale.ScaleAmount}, city.String())

                descriptionX, descriptionY := options.GeoM.Apply(float64(background.Bounds().Dx()) / 2, float64(background.Bounds().Dy() - fonts.CastFont.Height() - 2))
                fonts.CastFont.PrintOptions(screen, descriptionX, descriptionY, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, Options: &options}, "Earthquake!")
            }

            geom2 := geom
            geom2.Translate(5, 27)

            x1, y1 := geom2.Apply(0, 0)
            // FIXME: get this rectangle from city-screen.go
            x2, y2 := geom2.Apply(206, 96)

            cityScapeScreen := screen.SubImage(scale.ScaleRect(image.Rect(int(x1), int(y1), int(x2), int(y2)))).(*ebiten.Image)

            if quake {
                geom2.Translate(float64(rand.N(6) - 3), float64(rand.N(6) - 3))
            }

            drawCityScape(cityScapeScreen, city, buildingSlots, buildinglib.BuildingNone, 0, buildinglib.BuildingNone, ui.Counter, &imageCache, fonts, player, geom2, getAlpha())
        },
    }

    getAlpha = ui.MakeFadeIn(fadeSpeed)

    ui.SetElementsFromArray(nil)

    return ui, quit, stopQuake, nil

}
