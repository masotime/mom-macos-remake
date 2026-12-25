package game

import (
    "fmt"
    "image"
    "image/color"
    _ "log"

    "github.com/kazzmir/master-of-magic/lib/coroutine"
    // "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/camera"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    "github.com/kazzmir/master-of-magic/game/magic/inputmanager"
    "github.com/kazzmir/master-of-magic/game/magic/pathfinding"
    fontslib "github.com/kazzmir/master-of-magic/game/magic/fonts"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
)

type RoadMap struct {
    *maplib.Map

    CurrentRoad pathfinding.Path
    // the value is an index into CurrentRoad of which path element this is
    Road map[image.Point]int
}

func (roadMap *RoadMap) UpdateRoad(path pathfinding.Path) {
    // log.Printf("New road: %v", path)
    roadMap.CurrentRoad = path
    roadMap.Road = make(map[image.Point]int)

    for i, point := range path {
        roadMap.Road[point] = i
    }
}

func (roadMap *RoadMap) DrawLayer2(camera_ camera.Camera, animationCounter uint64, imageCache *util.ImageCache, screen *ebiten.Image, geom ebiten.GeoM) {
    roadMap.DrawLayer2Internal(camera_, animationCounter, imageCache, screen, geom, roadMap)
}

func (roadMap *RoadMap) DrawTileLayer2(screen *ebiten.Image, imageCache *util.ImageCache, getOptions func() *ebiten.DrawImageOptions, animationCounter uint64, tileX int, tileY int){
    if !scale.HD {
        // On the HD map the terrain pass already drew the node lights.
        roadMap.Map.DrawTileLayer2(screen, imageCache, getOptions, animationCounter, tileX, tileY)
    }

    index, ok := roadMap.Road[image.Pt(tileX, tileY)]
    if !ok {
        index, ok = roadMap.Road[image.Pt(tileX - roadMap.Width(), tileY)]
        if !ok {
            index, ok = roadMap.Road[image.Pt(tileX + roadMap.Width(), tileY)]
        }
    }

    if ok {
        options := getOptions()

        middleX, middleY := float64(roadMap.TileWidth()) / 2, float64(roadMap.TileHeight()) / 2

        lineWidth, radius := float32(1), float32(2)
        routeColor := color.RGBA{R: 255, A: 255}
        if scale.HD {
            lineWidth, radius = 4, 6
            routeColor = color.RGBA{R: 255, G: 207, B: 96, A: 255}
        }
        drawSegment := func(cx int, cy int) {
            x, y := middleX, middleY

            xDistance := roadMap.XDistance(tileX, cx)

            if xDistance < 0 {
                x = 0
            } else if xDistance > 0 {
                x = float64(roadMap.TileWidth())
            }
            if cy < tileY {
                y = 0
            } else if cy > tileY {
                y = float64(roadMap.TileHeight())
            }

            x1, y1 := options.GeoM.Apply(middleX, middleY)
            x2, y2 := options.GeoM.Apply(x, y)

            ax, ay := float32(scale.Scale(x1)), float32(scale.Scale(y1))
            bx, by := float32(scale.Scale(x2)), float32(scale.Scale(y2))
            if scale.HD {
                vector.StrokeLine(screen, ax, ay, bx, by, lineWidth + 4, ink, true)
            }
            vector.StrokeLine(screen, ax, ay, bx, by, lineWidth, routeColor, true)
        }

        if index > 0 {
            drawSegment(roadMap.CurrentRoad[index - 1].X, roadMap.CurrentRoad[index - 1].Y)
        }
        if index < len(roadMap.CurrentRoad) - 1 {
            drawSegment(roadMap.CurrentRoad[index + 1].X, roadMap.CurrentRoad[index + 1].Y)
        }

        // x, y := options.GeoM.Apply(float64(roadMap.TileWidth() / 2), float64(roadMap.TileHeight() / 2))

        mx, my := options.GeoM.Apply(middleX, middleY)
        x, y := float32(scale.Scale(mx)), float32(scale.Scale(my))
        if scale.HD { vector.FillCircle(screen, x, y, radius + 2, ink, true) }
        vector.FillCircle(screen, x, y, radius, routeColor, true)
    }
}

func (game *Game) FindRoadPath(oldX int, oldY int, newX int, newY int, player *playerlib.Player, stack playerlib.PathStack, fog data.FogMap) pathfinding.Path {
    useMap := game.GetMap(stack.Plane())

    if oldY < 0 || oldY >= useMap.Height() || newY < 0 || newY >= useMap.Height() {
        return nil
    }

    start := image.Pt(useMap.WrapX(oldX), oldY)
    end := image.Pt(useMap.WrapX(newX), newY)
    occupied := game.Model.routeBlockers(player, stack.Plane(), fog)
    clearLand := func(p image.Point) bool {
        return fog[p.X][p.Y] != data.FogTypeUnexplored && !useMap.GetTile(p.X, p.Y).Tile.IsWater()
    }
    blocked := func(p image.Point) bool {
        return occupied[p] || useMap.GetEncounter(p.X, p.Y) != nil
    }

    // Human engineers survey a straight line, up to ten steps beyond
    // the origin. Keep the HD safeguards against hidden terrain and
    // accidental attacks. Do not search for a detour via existing roads.
    if player.IsHuman() {
        if fog[end.X][end.Y] == data.FogTypeUnexplored {
            return nil
        }
        line := useMap.RoadLine(start, end)
        line = line[:min(len(line), 11)]
        for i, p := range line {
            if !clearLand(p) || (i > 0 && blocked(p)) {
                return nil
            }
        }
        return line
    }

    // Computer crews minimize construction cost. Even an enchanted
    // road costs one here, half the price of a new section. The order
    // ends at the last missing section, outside a foreign town.
    tileCost := func(_, _, x, y int) float64 {
        p := image.Pt(x, y)
        if !clearLand(p) || (p != end && blocked(p)) {
            return pathfinding.Infinity
        }
        if useMap.ContainsRoad(x, y) {
            return 1
        }
        return 2
    }

    neighbors := func (x int, y int) []image.Point {
        return pathfinding.NeighborsWrapX(x, y, useMap.Height(), useMap.WrapX)
    }

    path, ok := pathfinding.FindPath(start, end, 10000, tileCost, neighbors, pathfinding.PointEqual)
    if !ok {
        return nil
    }
    for len(path) > 0 {
        last := path[len(path)-1]
        if !useMap.ContainsRoad(last.X, last.Y) && !game.Model.ContainsCity(last.X, last.Y, stack.Plane()) {
            break
        }
        path = path[:len(path)-1]
    }
    return path
}

// returns the path of road that the given engineers should build
func (game *Game) ShowRoadBuilder(yield coroutine.YieldFunc, engineerStack *playerlib.UnitStack, player *playerlib.Player) pathfinding.Path {
    fonts := fontslib.MakeSurveyorFonts(game.Cache)

    var cityMap map[image.Point]*citylib.City

    roadMap := RoadMap{
        Map: game.Model.CurrentMap(),
    }

    makeOverworld := func () Overworld {
        cityMap = make(map[image.Point]*citylib.City)

        var cities []*citylib.City
        var stacks []*playerlib.UnitStack
        var fog data.FogMap

        for i, player := range game.Model.Players {
            for _, city := range player.Cities {
                if city.Plane == game.Model.Plane {
                    cities = append(cities, city)
                    cityMap[image.Pt(city.X, city.Y)] = city
                }
            }

            stacks = game.Model.appendMapStacks(stacks, player, game.Model.Plane)

            if i == 0 {
                fog = player.GetFog(game.Model.Plane)
            }
        }

        return Overworld{
            Camera: game.Camera,
            Counter: game.Counter,
            Map: &roadMap,
            Cities: cities,
            Stacks: stacks,
            SelectedStack: nil,
            ImageCache: &game.ImageCache,
            Fog: fog,
            ShowAnimation: game.State == GameStateUnitMoving,
            FogBlack: game.GetFogImage(),
        }
    }

    overworld := makeOverworld()

    selectedPoint := image.Pt(-1, -1)

    currentPath := []image.Point{image.Pt(engineerStack.X(), engineerStack.Y())}

    roadTurns := game.ComputeRoadTime(currentPath, engineerStack)

    roadMap.UpdateRoad(pathfinding.Path{image.Pt(engineerStack.X(), engineerStack.Y())})

    ui := &uilib.UI{
        Cache: game.Cache,
        Draw: func(ui *uilib.UI, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            mainHud, _ := game.ImageCache.GetImage("main.lbx", 0, 0)
            scale.DrawScaled(screen, mainHud, &options)

            landImage, _ := game.ImageCache.GetImage("main.lbx", 45, 0)
            options.GeoM.Translate(float64(240), float64(77))
            scale.DrawScaled(screen, landImage, &options)

            button, _ := game.ImageCache.GetImage("main.lbx", 48, 0)
            options.GeoM.Reset()
            options.GeoM.Translate(float64(240), float64(173))
            scale.DrawScaled(screen, button, &options)

            ui.StandardDraw(screen)

            // player := game.Players[0]

            fonts.SurveyorFont.PrintCenter(screen, float64(280), float64(81), scale.ScaleAmount, ebiten.ColorScale{}, "Road")
            fonts.SurveyorFont.PrintCenter(screen, float64(280), float64(81 + fonts.SurveyorFont.Height()), scale.ScaleAmount, ebiten.ColorScale{}, "Building")

            fonts.YellowFont.PrintWrap(screen, float64(249), float64(110), 68, font.FontOptions{DropShadow: true, Scale: scale.ScaleAmount}, fmt.Sprintf("It will take %d turns to complete the construction of this road.", roadTurns))
        },
    }

    ui.SetElementsFromArray(nil)

    makeButton := func(lbxIndex int, x int, y int) *uilib.UIElement {
        button, _ := game.ImageCache.GetImage("main.lbx", lbxIndex, 0)
        var options ebiten.DrawImageOptions
        options.GeoM.Translate(float64(x), float64(y))
        return &uilib.UIElement{
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                scale.DrawScaled(screen, button, &options)
            },
        }
    }

    // game
    ui.AddElement(makeButton(1, 7, 4))

    // spells
    ui.AddElement(makeButton(2, 47, 4))

    // army button
    ui.AddElement(makeButton(3, 89, 4))

    // cities button
    ui.AddElement(makeButton(4, 140, 4))

    // magic button
    ui.AddElement(makeButton(5, 184, 4))

    // info button
    ui.AddElement(makeButton(6, 226, 4))

    // plane button
    ui.AddElement(makeButton(7, 270, 4))

    quit := false
    success := false

    // cancel button at bottom
    cancel, _ := game.ImageCache.GetImages("main.lbx", 41)
    cancelIndex := 0
    cancelRect := util.ImageRect(280, 181, cancel[0])
    ui.AddElement(&uilib.UIElement{
        Rect: cancelRect,
        LeftClick: func(element *uilib.UIElement){
            cancelIndex = 1
        },
        LeftClickRelease: func(element *uilib.UIElement){
            cancelIndex = 0
            quit = true
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            options.GeoM.Translate(float64(cancelRect.Min.X), float64(cancelRect.Min.Y))
            scale.DrawScaled(screen, cancel[cancelIndex], &options)
        },
    })

    okImages, _ := game.ImageCache.GetImages("main.lbx", 46)
    okIndex := 0
    okRect := util.ImageRect(246, 181, okImages[0])
    ui.AddElement(&uilib.UIElement{
        Rect: okRect,
        LeftClick: func(element *uilib.UIElement){
            okIndex = 1
        },
        LeftClickRelease: func(element *uilib.UIElement){
            okIndex = 0
            success = true
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            options.GeoM.Translate(float64(okRect.Min.X), float64(okRect.Min.Y))
            scale.DrawScaled(screen, okImages[okIndex], &options)
        },
    })

    game.pushTask(&overworld, ui, hdMapTask{
            title: "Road building", confirm: true,
            canConfirm: func() bool {
                return len(roadMap.CurrentRoad) > 0 && (selectedPoint.X >= 0 || !roadMap.ContainsRoad(engineerStack.X(), engineerStack.Y()))
            },
            details: func(dst *ebiten.Image){
                text := fmt.Sprintf("Estimated construction time is %d turns.", roadTurns)
                switch {
                case selectedPoint.X < 0 && roadMap.ContainsRoad(engineerStack.X(), engineerStack.Y()):
                    text = "Choose a straight route on explored land, up to 10 tiles."
                case len(roadMap.CurrentRoad) == 0:
                    text = "Choose a clear line across explored land."
                case roadTurns == 0:
                    text = "No new construction on this route."
                    for _, tile := range roadMap.CurrentRoad {
                        if !roadMap.ContainsRoad(tile.X, tile.Y) {
                            text = "Less than one turn of construction."
                            break
                        }
                    }
                case roadTurns == 1:
                    text = "One turn of construction."
                }
                if selectedPoint.X < 0 && !roadMap.ContainsRoad(engineerStack.X(), engineerStack.Y()) {
                    text = "Build here or up to 10 tiles in a straight line. " + text
                }
                game.hd.taskText(dst, text)
            },
    })
    defer game.PopDrawer()

    for !quit && !success {
        overworld.Counter += 1
        if game.updateTask(yield, ui) { break }

        x, y := inputmanager.MousePosition()

        // within the viewable area
        if game.InOverworldArea(x, y) {
            newX, newY := game.ScreenToTile(float64(x), float64(y))
            newPoint := image.Pt(newX, newY)

            // right click should move the camera
            rightClick := inputmanager.RightClick()
            if rightClick /*|| zoomed*/ {
                game.doMoveCamera(yield, newX, newY)
            }

            leftClick := inputmanager.LeftClick()

            if leftClick && selectedPoint != newPoint {
                selectedPoint = newPoint
                // Never confirm a previous preview after an invalid click.
                if scale.HD {
                    roadMap.UpdateRoad(nil)
                }

                newPath := game.FindRoadPath(engineerStack.X(), engineerStack.Y(), newX, newY, player, engineerStack, player.GetFog(engineerStack.Plane()))

                if len(newPath) > 0 {

                    // if any point along the path is unexplored, we cannot build there
                    ok := true
                    for _, point := range newPath {
                        if !player.IsExplored(point.X, point.Y, engineerStack.Plane()) {
                            ok = false
                            break
                        }
                    }

                    if ok {
                        roadTurns = game.ComputeRoadTime(newPath, engineerStack)
                        roadMap.UpdateRoad(newPath)
                    }
                }
            }
        }

        yield()
    }

    if success {
        return roadMap.CurrentRoad
    }

    return nil
}
