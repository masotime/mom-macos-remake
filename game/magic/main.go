package main

import (
    "log"
    "fmt"
    "flag"
    "io"
    "errors"
    "math"
    "math/rand/v2"
    "os"
    "runtime"
    "time"
    "slices"
    "cmp"
    "bufio"
    "compress/gzip"
    "encoding/json"
    "image"
    // "image/color"

    // for trace/pprof
    "net/http"
    _ "net/http/pprof"
    /*
    "runtime"
    "runtime/debug"
    "os"
    */

    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/system"
    "github.com/kazzmir/master-of-magic/lib/coroutine"
    "github.com/kazzmir/master-of-magic/lib/fraction"
    introlib "github.com/kazzmir/master-of-magic/game/magic/intro"
    "github.com/kazzmir/master-of-magic/game/magic/audio"
    musiclib "github.com/kazzmir/master-of-magic/game/magic/music"
    settingslib "github.com/kazzmir/master-of-magic/game/magic/settings"
    "github.com/kazzmir/master-of-magic/game/magic/inputmanager"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/mouse"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/ai"
    "github.com/kazzmir/master-of-magic/game/magic/load"
    "github.com/kazzmir/master-of-magic/game/magic/serialize"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
    mouselib "github.com/kazzmir/master-of-magic/lib/mouse"
    "github.com/kazzmir/master-of-magic/game/magic/mainview"
    gamelib "github.com/kazzmir/master-of-magic/game/magic/game"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/ebitenutil"
    "github.com/hajimehoshi/ebiten/v2/inpututil"

    "gopkg.in/yaml.v3"
)

type DrawFunc func(*ebiten.Image)

type GameConfig struct {
    DataPath string `yaml:"datapath"`
    StartGame bool `yaml:"startgame"`
    StartSample bool `yaml:"-"`
    Trace bool `yaml:"trace"`
    EnableMusic bool `yaml:"enablemusic"`
    LoadSave string `yaml:"loadsave"`
    WatchMode bool `yaml:"watchmode"`
    TrainMode bool `yaml:"trainmode"`
    AIMode string `yaml:"aimode"`
    Opponents int `yaml:"opponents"`
    Raiders bool `yaml:"raiders"`
}

func DefaultGameConfig() GameConfig {
    // set default values that are different from the zero values of the struct
    return GameConfig{
        EnableMusic: true,
        Opponents: 4,
        Raiders: true,
    }
}

// Selected at link time for the separate, self-contained widescreen app.
var edition string

type MagicGame struct {
    sample bool
    opening bool
    campaign *gamelib.Game
    classicFrame *ebiten.Image
    Cache *lbx.LbxCache

    MainCoroutine *coroutine.Coroutine
    Drawer DrawFunc

    Settings *settingslib.Settings
    Music *musiclib.Music

    Config GameConfig
}

func randomChoose[T any](choices... T) T {
    return choices[rand.N(len(choices))]
}

func runIntro(yield coroutine.YieldFunc, game *MagicGame) error {
    mouse.Mouse.Disable()
    defer mouse.Mouse.Enable()

    intro, err := introlib.MakeIntro(game.Cache, introlib.DefaultAnimationSpeed)
    if err != nil {
        log.Printf("Unable to run intro: %v", err)
        return nil
    }
    defer intro.Close()
    intro.Muted = !game.Music.Enabled
    if scale.HD {
        previous := ebiten.CursorMode()
        ebiten.SetCursorMode(ebiten.CursorModeHidden)
        defer ebiten.SetCursorMode(previous)
    }

    log.Printf("Opening cinematic: %d scenes", intro.MaxScene)
    game.opening = true
    defer func(){ game.opening = false }()
    game.Drawer = intro.Draw
    start := time.Now()
    for intro.Advance(time.Since(start)) == introlib.IntroStateRunning {
        if err := yield(); err != nil {
            return err
        }

        if inputmanager.LeftClick() ||
           inpututil.IsKeyJustPressed(ebiten.KeyEscape) ||
           inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
           inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
           inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
            log.Printf("Skipped opening cinematic")
            // Consume the skip here, even over a title button.
            return yield()
        }
    }
    log.Printf("Finished opening cinematic: %d frames (%d HD)", intro.FramesShown, intro.Restored)
    return nil
}

// Both pages belong to one visit to New Game. Returning to options keeps
// the wizard draft. Cancel leaves the menu with no campaign or draft.
func runNewGame(yield coroutine.YieldFunc, game *MagicGame) (*gamelib.Game, error) {
    newGame := setup.MakeNewGameScreen(game.Cache)
    var preferences string
    if scale.HD {
        var err error
        preferences, err = applicationSupport()
        if err == nil {
            newGame.Settings, err = setup.ReadGameOptions(preferences)
        }
        if err != nil {
            log.Printf("Could not read Game Options: %v", err)
        }
    }
    var newWizard *setup.NewWizardScreen
    for {
        // Show each new page before handling input so the click that
        // opened it cannot also select the control underneath.
        game.Drawer = newGame.Draw
        newGame.State = setup.NewGameStateRunning
        for newGame.State == setup.NewGameStateRunning {
            if err := yield(); err != nil { return nil, err }
            newGame.Update()
        }
        if newGame.State == setup.NewGameStateCancel {
            return nil, yield()
        }

        // OK commits this page, even if the player quits during wizard setup.
        // Cancel, loading a save and Quick Start never overwrite the choices.
        if preferences != "" {
            if err := setup.WriteGameOptions(preferences, newGame.Settings); err != nil {
                log.Printf("Could not remember Game Options: %v", err)
            }
        }

        if newWizard == nil || !scale.HD {
            newWizard = setup.MakeNewWizardScreen(game.Cache)
            if newWizard == nil { return nil, fmt.Errorf("could not load wizard creation") }
            if scale.HD { newWizard.UseWizardPresets(preferences) }
        } else {
            newWizard.State = setup.NewWizardScreenStateSelectWizard
            newWizard.UI = newWizard.MakeSelectWizardUI()
        }
        game.Drawer = newWizard.Draw
        for newWizard.State != setup.NewWizardScreenStateFinished && newWizard.State != setup.NewWizardScreenStateCanceled {
            if err := yield(); err != nil { return nil, err }
            newWizard.Update()
        }
        if newWizard.State == setup.NewWizardScreenStateFinished {
            if err := yield(); err != nil { return nil, err }
            game.Music.Stop()
            return initializeGame(game, newGame.Settings, newWizard.CustomWizard), nil
        }
    }
}

func runMainMenu(yield coroutine.YieldFunc, game *MagicGame, gameLoader *OriginalGameLoader, music *musiclib.Music) (*gamelib.Game, mainview.MainScreenState) {
    menu := mainview.MakeMainScreen(game.Cache, gameLoader, music, game.Settings)

    shown := false
    game.Drawer = func(screen *ebiten.Image) {
        menu.Draw(screen)
        if !shown && menu.Counter >= 8 {
            log.Printf("Main menu displayed")
            shown = true
        }
    }

    for menu.Update(yield) == mainview.MainScreenStateRunning {

        select {
            case newGame := <-gameLoader.NewGame:
                return newGame, mainview.MainScreenStateLoadGame
            default:
        }

        if inputmanager.IsQuitPressed() {
            return nil, mainview.MainScreenStateQuit
        }

        if yield() != nil {
            return nil, mainview.MainScreenStateQuit
        }
    }

    return nil, menu.State
}

/* starting units are swordsmen and spearmen of the appropriate race
 */
func startingUnits(race data.Race) []units.Unit {
    switch race {
        case data.RaceLizard: return []units.Unit{units.LizardSwordsmen, units.LizardSpearmen}
        case data.RaceNomad: return []units.Unit{units.NomadSwordsmen, units.NomadSpearmen}
        case data.RaceOrc: return []units.Unit{units.OrcSwordsmen, units.OrcSpearmen}
        case data.RaceTroll: return []units.Unit{units.TrollSwordsmen, units.TrollSpearmen}
        case data.RaceBarbarian: return []units.Unit{units.BarbarianSwordsmen, units.BarbarianSpearmen}
        case data.RaceBeastmen: return []units.Unit{units.BeastmenSwordsmen, units.BeastmenSpearmen}
        case data.RaceDarkElf: return []units.Unit{units.DarkElfSwordsmen, units.DarkElfSpearmen}
        case data.RaceDraconian: return []units.Unit{units.DraconianSwordsmen, units.DraconianSpearmen}
        case data.RaceDwarf: return []units.Unit{units.DwarfSwordsmen, units.DwarfSwordsmen}
        case data.RaceGnoll: return []units.Unit{units.GnollSwordsmen, units.GnollSpearmen}
        case data.RaceHalfling: return []units.Unit{units.HalflingSwordsmen, units.HalflingSpearmen}
        case data.RaceHighElf: return []units.Unit{units.HighElfSwordsmen, units.HighElfSpearmen}
        case data.RaceHighMen: return []units.Unit{units.HighMenSwordsmen, units.HighMenSpearmen}
        case data.RaceKlackon: return []units.Unit{units.KlackonSwordsmen, units.KlackonSpearmen}
        default: return nil
    }
}

func findCityLocation(game *gamelib.Game, startingPlane data.Plane, cityArea gamelib.CityValidArea) (int, int) {
    allCities := game.Model.AllCities()
    world := game.GetMap(startingPlane)

    closestDistance := func(x, y int) int {
        distance := -1

        for _, city := range allCities {
            if city.Plane == startingPlane {
                d := world.TileDistance(x, y, city.X, city.Y)
                if distance == -1 || d < distance {
                    distance = d
                }
            }
        }

        if distance == -1 {
            return 0
        } else {
            return distance
        }
    }

    type CityLocation struct {
        X, Y int
        // distance to closest city
        Distance int
        Population int
    }

    var locations []CityLocation
    for range 10 {
        // x, y, ok := game.FindValidCityLocation(startingPlane)
        x, y, ok := cityArea.FindLocation()
        if ok {
            distance := closestDistance(x, y)
            // either there are no other cities nearby (distance=0) or the closest city is farther than 10 squares away
            if distance == 0 || distance > 10 {
                locations = append(locations, CityLocation{X: x, Y: y, Distance: distance, Population: game.Model.ComputeMaximumPopulation(x, y, startingPlane)})
            }
        }
    }

    // compute a weighted sum of distance to other cities and maximum population of the location
    computeValue := func (point CityLocation) float64 {
        distance := point.Distance
        // assume a distance if no other cities are nearby
        if distance == 0 {
            distance = 150
        }

        return math.Log2(float64(distance)) * 2 + float64(point.Population) * 0.5
    }

    slices.SortFunc(locations, func(pointA, pointB CityLocation) int {
        return cmp.Compare(computeValue(pointA), computeValue(pointB))
    })

    if len(locations) > 0 {
        // choose furthest point
        return locations[len(locations) - 1].X, locations[len(locations) - 1].Y
    }

    // If all ten samples were crowded, look for the most distant free
    // site before putting a capital within reach of another starting army.
    best := image.Pt(-1, -1)
    greatest := -1
    for point, free := range cityArea {
        if free {
            if d := closestDistance(point.X, point.Y); d > greatest {
                greatest, best = d, point
            }
        }
    }
    return best.X, best.Y
}

func initializePlayer(game *gamelib.Game, wizard setup.WizardCustom, isHuman bool, arcanusCityArea gamelib.CityValidArea, myrrorCityArea gamelib.CityValidArea) *playerlib.Player {
    area := arcanusCityArea
    startingPlane := data.PlaneArcanus
    if wizard.RetortEnabled(data.RetortMyrran) {
        startingPlane = data.PlaneMyrror
        area = myrrorCityArea
    }

    player := game.AddPlayer(wizard, isHuman)

    cityName := game.SuggestCityName(player.Wizard.Race)

    cityX, cityY := findCityLocation(game, startingPlane, area)
    if isHuman && game.Sample {
        cityX, cityY = game.PrepareValley(area)
        cityName = "Alderkeep"
    }
    area[image.Pt(cityX, cityY)] = false

    game.GetMap(startingPlane).SetRoad(cityX, cityY, startingPlane == data.PlaneMyrror)

    introCity := citylib.MakeCity(cityName, cityX, cityY, player.Wizard.Race, game.Model.BuildingInfo, game.GetMap(startingPlane), game.Model, player)
    introCity.Population = 4000
    introCity.Plane = startingPlane

    for _, building := range []buildinglib.Building{buildinglib.BuildingSmithy, buildinglib.BuildingBarracks, buildinglib.BuildingBuildersHall} {
        if introCity.GetBuildableBuildings().Contains(building) {
            introCity.Buildings.Insert(building)
        }
    }

    introCity.Buildings.Insert(buildinglib.BuildingFortress)
    introCity.Buildings.Insert(buildinglib.BuildingSummoningCircle)
    introCity.ProducingBuilding = buildinglib.BuildingHousing
    introCity.ProducingUnit = units.UnitNone
    introCity.Farmers = 4

    introCity.ResetCitizens()

    player.AddCity(introCity)

    for _, unit := range startingUnits(player.Wizard.Race) {
        recruit := units.MakeOverworldUnitFromUnit(unit, cityX, cityY, startingPlane, wizard.Banner, player.MakeExperienceInfo(), player.MakeUnitEnchantmentProvider())
        recruit.SetWeaponBonus(introCity.GetWeaponBonus())
        player.AddUnit(recruit)
    }

    // for debugging purposes, to start the game super powered
    /*
    if isHuman {
        player.Admin = true
        player.Mana = 90000
        for range 3 {
            player.AddUnit(units.MakeOverworldUnitFromUnit(units.GreatDrake, cityX, cityY, startingPlane, wizard.Banner, player.MakeExperienceInfo(), player.MakeUnitEnchantmentProvider()))
        }
    }
    */

    player.LiftFog(cityX, cityY, 3, introCity.Plane)

    if isHuman {
        if !game.Sample {
            game.Events <- gamelib.StartingCityEvent(introCity)
        }
        game.Camera.Center(cityX, cityY)
        game.Model.Plane = startingPlane
    }

    return player
}

func initializeNeutralPlayer(game *gamelib.Game, arcanusCityArea gamelib.CityValidArea, myrrorCityArea gamelib.CityValidArea) *playerlib.Player {
    wizard := setup.WizardCustom{
        Name: "Raiders",
        Base: data.WizardMerlin, // doesn't really matter
        Race: data.RaceBarbarian, // doesn't really matter
        Banner: data.BannerBrown,
    }

    player := game.AddPlayer(wizard, false)
    player.AIBehavior = ai.MakeRaiderAI()
    player.TaxRate = fraction.Zero()

    for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
        randomRace := func() data.Race {
            switch plane {
                case data.PlaneArcanus: return randomChoose(data.ArcanianRaces()...)
                case data.PlaneMyrror: return randomChoose(data.MyrranRaces()...)
            }

            return data.RaceNone
        }

        area := arcanusCityArea
        if plane == data.PlaneMyrror {
            area = myrrorCityArea
        }

        for range 5 {
            cityX, cityY := findCityLocation(game, plane, area)

            // should every neutral town be a random race, or should they all be related?
            race := randomRace()
            cityName := game.SuggestCityName(race)
            city := citylib.MakeCity(cityName, cityX, cityY, race, game.Model.BuildingInfo, game.GetMap(plane), game.Model, player)
            city.Population = rand.N(5) * 1000 + 2000
            city.ProducingBuilding = buildinglib.BuildingHousing
            city.Plane = plane
            city.Farmers = city.Citizens()
            city.ResetCitizens()

            area[image.Pt(cityX, cityY)] = false

            player.AddCity(city)
        }
    }

    return player
}

type OriginalGameLoader struct {
    Cache *lbx.LbxCache
    NewGame chan *gamelib.Game
    FS system.WriteableFS
    Music *musiclib.Music
    Settings *settingslib.Settings
}

func (loader *OriginalGameLoader) LoadMetadata(path string) (serialize.SaveMetadata, bool) {
    return serialize.LoadMetadata(loader.FS, path)
}

func (loader *OriginalGameLoader) LoadNew(path string) error {
    file, err := loader.FS.Open(path)
    if err != nil {
        return fmt.Errorf("Could not open save game file '%v': %v", path, err)
    }
    defer file.Close()

    err = loader.LoadNewReader(file)
    if err != nil {
        return fmt.Errorf("Could not load save game file '%v': %v", path, err)
    }

    return nil
}

func (loader *OriginalGameLoader) GetFS() system.WriteableFS {
    return loader.FS
}

// we assume the reader is still compressed
func (loader *OriginalGameLoader) LoadNewReader(readerOriginal io.Reader) error {
    reader := bufio.NewReader(readerOriginal)
    gzipReader, err := gzip.NewReader(reader)
    if err != nil {
        log.Printf("Error: unable to create gzip reader for save game: %v", err)
        return fmt.Errorf("Could not load")
    }
    defer gzipReader.Close()

    decoder := json.NewDecoder(gzipReader)

    var serializedGame gamelib.SerializedGame
    err = decoder.Decode(&serializedGame)
    if err != nil {
        log.Printf("Error: unable to decode save game: %v", err)
        return fmt.Errorf("Could not load")
    }

    newGame := gamelib.MakeGameFromSerialized(loader.Cache, loader.Music, loader.Settings, &serializedGame)
    if newGame == nil {
        return fmt.Errorf("Unable to restore game data")
    }
    select {
        case loader.NewGame <- newGame:
            log.Printf("Restored campaign from %v (turn %d)", serializedGame.Metadata.Date, newGame.Model.TurnNumber)
        default:
            return fmt.Errorf("Another campaign is already loading")
    }

    return nil
}

func (loader *OriginalGameLoader) Load(reader io.Reader) error {
    saved, err := load.LoadSaveGame(reader)
    if err != nil {
        return err
    }

    newGame := saved.Convert(loader.Cache, loader.Music, loader.Settings)

    if newGame != nil {
        select {
            case loader.NewGame <- newGame:
            default:
        }

        return nil
    }

    return fmt.Errorf("Could not convert saved game")
}

/*
func writeHeapDump(filename string) {
    runtime.GC()
    out, err := os.Create(filename)
    if err == nil {
        debug.WriteHeapDump(out.Fd())
        out.Close()
    }
}
*/

func restoreOverworld(game *gamelib.Game) {
    // Older and imported saves have no map focus. Keep their original
    // fallback. A saved idle turn should also stay idle.
    if game.HasSavedMapView() { return }
    centerOnCity(game)
    if human := game.Model.GetHumanPlayer(); human != nil {
        game.DoNextUnit(human)
    }
}

func centerOnCity(game *gamelib.Game) {
    humanPlayer := game.Model.GetHumanPlayer()
    if humanPlayer != nil {
        if len(humanPlayer.Cities) > 0 {
            for _, city := range humanPlayer.Cities {
                game.Camera.Center(city.X, city.Y)
                game.Model.Plane = city.Plane
            }
        }
    }
}

func runGameInstance(game *gamelib.Game, yield coroutine.YieldFunc, magic *MagicGame, gameLoader *OriginalGameLoader, maxTurns uint64) error {
    defer func() {
        // wrap the game variable so that only the remaining reference is shutdown
        game.Shutdown()
    }()
    magic.campaign = game
    defer func(){ magic.campaign = nil }()
    game.GameLoader = gameLoader

    magic.Drawer = func(screen *ebiten.Image) {
        game.Draw(screen)
    }

    game.RefreshUI()

    /*
    runtime.AddCleanup(game, func(x int){
        log.Printf("Cleaned up game instance %v", x)
    }, 0)
    writeHeapDump("g1.dump")
    */

    for game.Update(yield) != gamelib.GameStateQuit {
        if inputmanager.IsQuitPressed() {
            return ebiten.Termination
        }

        if maxTurns > 0 && game.Model.TurnNumber >= maxTurns {
            log.Printf("Max turns reached: %v", maxTurns)
            return nil
        }

        select {
            case newGame := <-gameLoader.NewGame:
                if scale.HD { newGame.InheritMapView(game) }
                game.Shutdown()
                game = newGame
                magic.campaign = game
                game.GameLoader = gameLoader
                game.Model.CurrentPlayer = 0

                restoreOverworld(game)

                game.RefreshUI()

                magic.Drawer = func(screen *ebiten.Image) {
                    game.Draw(screen)
                }

                // writeHeapDump("g2.dump")
            default:
        }

        yield()
    }

    return nil
}

func initializeGame(magic *MagicGame, settings setup.NewGameSettings, humanWizard setup.WizardCustom) *gamelib.Game {
    game := gamelib.MakeGame(magic.Cache, magic.Music, magic.Settings, settings)
    game.Sample = magic.sample

    switch magic.Config.AIMode {
        case "", "enemy2": game.Model.AIMode = ai.AIEnemy2
        case "net": game.Model.AIMode = ai.AINet
        default:
            log.Printf("Warning: unknown ai mode '%v', using default", magic.Config.AIMode)
    }

    game.RefreshUI()

    arcanusCityArea := game.MakeCityValidArea(data.PlaneArcanus)
    myrrorCityArea := game.MakeCityValidArea(data.PlaneMyrror)

    human := initializePlayer(game, humanWizard, true, arcanusCityArea, myrrorCityArea)

    for range settings.Opponents {
        wizard, ok := game.ChooseWizard()
        if ok {
            initializePlayer(game, wizard, false, arcanusCityArea, myrrorCityArea)
        } else {
            log.Printf("Warning: unable to add another wizard to the game")
        }
    }

    if magic.Config.Raiders {
        log.Printf("Create neutral player")
        neutral := initializeNeutralPlayer(game, arcanusCityArea, myrrorCityArea)
        log.Printf("done create neutral player with %v cities", len(neutral.Cities))
    }

    // hack
    // human.Admin = true
    game.Model.CurrentPlayer = 0
    game.StartPlayerTurn(human)
    if game.Sample { game.PrepareCompany(human) }

    // game.DoNextTurn()
    return game
}

func loadData(yield coroutine.YieldFunc, game *MagicGame, dataPath string) error {
    game.Drawer = func(screen *ebiten.Image) {
        if scale.HD {
            mainview.DrawDataPrompt(screen)
        } else {
            ebitenutil.DebugPrintAt(screen, "Drag and drop a zip file that contains", 10, 10)
            ebitenutil.DebugPrintAt(screen, "the master of magic data files", 10, 30)
        }
    }

    var cache *lbx.LbxCache
    if dataPath != "" {
        cache = lbx.CacheFromPath(dataPath)
        if cache == nil {
            return fmt.Errorf("Could not load data from '%v'", dataPath)
        }
        log.Printf("Loaded data from '%v'", dataPath)
    }

    for cache == nil {
        cache = lbx.AutoCache()
        if cache == nil {
            yield()
        }

        if inputmanager.IsQuitPressed() {
            return ebiten.Termination
        }
    }

    game.Cache = cache

    if !scale.HD {
        imageCache := util.MakeImageCache(cache)
        normalMouse, err := mouselib.GetMouseNormal(cache, &imageCache)
        if err == nil {
            mouse.Mouse.SetImage(normalMouse)
        }
    }

    return nil
}

func startAITrainMode(yield coroutine.YieldFunc, game *MagicGame) error {
    game.Config.AIMode = "net"

    trainingRuns := 5

    for range trainingRuns {

        settings := setup.NewGameSettings{
            // Opponents: rand.N(4) + 1,
            Opponents: game.Config.Opponents,
            Difficulty: data.DifficultyAverage,
            Magic: data.MagicSettingNormal,
            LandSize: rand.N(3),
            DisableRaiders: !game.Config.Raiders,
        }

        spells, err := spellbook.ReadSpellsFromCache(game.Cache)
        if err != nil {
            return err
        }

        wizard, ok := gamelib.ChooseUniqueWizard(nil, spells)
        if !ok {
            return fmt.Errorf("Could not choose a wizard")
        }

        log.Printf("Starting game with settings=%+v wizard=%v race=%v", settings, wizard.Name, wizard.Race)

        realGame := initializeGame(game, settings, wizard)

        var netAI *ai.EnemyNetAI

        if len(realGame.Model.Players) >= 2 {
            aiPlayer := realGame.Model.Players[1]
            if aiPlayer.AIBehavior != nil {
                var ok bool
                netAI, ok = aiPlayer.AIBehavior.(*ai.EnemyNetAI)
                if !ok {
                    return fmt.Errorf("AI player is not a net AI, cannot train")
                }
            }
        }

        if netAI == nil {
            return fmt.Errorf("No AI player found, cannot train")
        }

        (func (){
            weights, err := os.Create("ai.json")
            if err == nil {
                defer weights.Close()
                err = netAI.LoadNeuralNet(weights)
                if err != nil {
                    log.Printf("Unable to load neural net: %v", err)
                }
            }
        })()

        realGame.SetWatchMode(500)

        human := realGame.Model.GetHumanPlayer()
        if human != nil {
            // make the human player an AI
            human.Admin = true
            human.Banished = true

            for _, city := range human.GetCities() {
                human.RemoveCity(city)
            }

            human.Stacks = nil
            human.SelectedStack = nil
            human.Skip = true

            // make sure all fog is visible
            human.UpdateFogVisibility()

            // consume initial events
            for range 10 {
                select {
                case <-realGame.Events:
                default:
                }
            }
        }

        // focus on the ai player
        realGame.FocusPlayerCity(1)

        // FIXME: we shouldn't need this
        gameLoader := &OriginalGameLoader{
            Cache: game.Cache,
            NewGame: make(chan *gamelib.Game, 1),
            FS: system.MakeFS(),
            Music: game.Music,
            Settings: game.Settings,
        }

        err = runGameInstance(realGame, yield, game, gameLoader, 800)
        if err != nil {
            return err
        }

        netAI.ApplyTraining()
        steps := netAI.Steps
        steps = steps[len(steps) - 10:]
        var rewards []float64
        for _, step := range steps {
            rewards = append(rewards, step.Reward)
        }
        log.Printf("AI last 10 step reward: %v", rewards)

        // log.Printf("Layer 0 weights: %v", netAI.NeuralNet.Layers[0])

        (func (){
            output, err := os.Create("ai.json")
            if err == nil {
                defer output.Close()
                err = netAI.SaveNeuralNet(output)
                if err != nil {
                    log.Printf("Unable to save neural net: %v", err)
                }
            } else {
                log.Printf("Unable to create ai.json: %v", err)
            }
        })()
    }

    return nil
}

// run a game with only AI players
func startWatchMode(yield coroutine.YieldFunc, game *MagicGame) error {
    settings := setup.NewGameSettings{
        // Opponents: rand.N(4) + 1,
        Opponents: game.Config.Opponents,
        Difficulty: data.DifficultyAverage,
        Magic: data.MagicSettingNormal,
        LandSize: rand.N(3),
        DisableRaiders: !game.Config.Raiders,
    }

    spells, err := spellbook.ReadSpellsFromCache(game.Cache)
    if err != nil {
        return err
    }

    wizard, ok := gamelib.ChooseUniqueWizard(nil, spells)
    if !ok {
        return fmt.Errorf("Could not choose a wizard")
    }

    log.Printf("Starting game with settings=%+v wizard=%v race=%v", settings, wizard.Name, wizard.Race)

    realGame := initializeGame(game, settings, wizard)

    realGame.SetWatchMode(100)

    human := realGame.Model.GetHumanPlayer()
    if human != nil {
        // make the human player an AI
        human.Admin = true
        human.Banished = true

        for _, city := range human.GetCities() {
            human.RemoveCity(city)
        }

        human.Stacks = nil
        human.SelectedStack = nil
        human.Skip = true

        // make sure all fog is visible
        human.UpdateFogVisibility()

        // consume initial events
        for range 10 {
            select {
                case <-realGame.Events:
                default:
            }
        }
    }

    // FIXME: we shouldn't need this
    gameLoader := &OriginalGameLoader{
        Cache: game.Cache,
        NewGame: make(chan *gamelib.Game, 1),
        FS: system.MakeFS(),
        Music: game.Music,
        Settings: game.Settings,
    }

    return runGameInstance(realGame, yield, game, gameLoader, 0)
}

func startQuickGame(yield coroutine.YieldFunc, game *MagicGame, gameLoader *OriginalGameLoader) error {
    settings := setup.NewGameSettings{
        Opponents: rand.N(4) + 1,
        Difficulty: data.DifficultyAverage,
        Magic: data.MagicSettingNormal,
        LandSize: rand.N(3),
    }

    spells, err := spellbook.ReadSpellsFromCache(game.Cache)
    if err != nil {
        return err
    }

    wizard, ok := gamelib.ChooseUniqueWizard(nil, spells)
    if !ok {
        return fmt.Errorf("Could not choose a wizard")
    }

    log.Printf("Starting game with settings=%+v wizard=%v race=%v", settings, wizard.Name, wizard.Race)

    realGame := initializeGame(game, settings, wizard)
    return runGameInstance(realGame, yield, game, gameLoader, 0)
}

func runGame(yield coroutine.YieldFunc, game *MagicGame, config GameConfig) error {

    var info ebiten.DebugInfo
    ebiten.ReadDebugInfo(&info)
    log.Printf("Renderer: %s (%s/%s)", info.GraphicsLibrary, runtime.GOOS, runtime.GOARCH)

    err := loadData(yield, game, config.DataPath)
    if err != nil {
        return err
    }

    game.Music = musiclib.MakeMusic(game.Cache)

    game.Settings = settingslib.MakeSettings(game.Cache)
    game.Music.Enabled = config.EnableMusic
    defer game.Music.Stop()

    shutdown := func (screen *ebiten.Image){
        if scale.HD {
            mainview.DrawClosing(screen)
        } else {
            ebitenutil.DebugPrintAt(screen, "Shutting down", 10, 10)
        }
    }

    if config.WatchMode {
        return startWatchMode(yield, game)
    }

    if config.TrainMode {
        return startAITrainMode(yield, game)
    }

    gameLoader := &OriginalGameLoader{
        Cache: game.Cache,
        NewGame: make(chan *gamelib.Game, 1),
        FS: system.MakeFS(),
        Music: game.Music,
        Settings: game.Settings,
    }

    if scale.HD && config.StartSample && config.LoadSave == "" {
        log.Printf("Opening the 2560 x 1440 Arcanus sample")
        slot := setup.DefaultWizardSlots()[0]
        wizard := setup.WizardCustom{Name: slot.Name, Base: slot.Base, Race: data.RaceHighMen, Banner: data.BannerBlue, Books: slot.Books, Retorts: []data.Retort{slot.ExtraRetort}}
        spells, err := spellbook.ReadSpellsFromCache(game.Cache)
        if err != nil { return err }
        wizard.StartingSpells.AddAllSpells(setup.GetStartingSpells(&wizard, spells))
        game.sample = true
        campaign := initializeGame(game, setup.NewGameSettings{Opponents: 2, Difficulty: data.DifficultyAverage, Magic: data.MagicSettingNormal, LandSize: 1}, wizard)
        game.sample = false
        return runGameInstance(campaign, yield, game, gameLoader, 0)
    }

    // start a game immediately
    if config.StartGame && config.LoadSave == "" {
        return startQuickGame(yield, game, gameLoader)
    }

    if config.LoadSave == "" {
        game.Music.PlaySong(musiclib.SongIntro)
        if err := runIntro(yield, game); err != nil {
            return err
        }

        game.Music.PlaySong(musiclib.SongTitle)
    }

    if config.LoadSave != "" {
        err := gameLoader.LoadNew(config.LoadSave)
        if err != nil {
            log.Printf("Unable to restore campaign: %v", err)
            game.Music.PlaySong(musiclib.SongTitle)
        }
    }

    for {
        newGame, state := runMainMenu(yield, game, gameLoader, game.Music)
        switch state {
            case mainview.MainScreenStateQuit:
                game.Drawer = shutdown
                yield()
                return ebiten.Termination
            case mainview.MainScreenStateLoadGame:
                if newGame != nil {
                    game.Music.Stop()
                    // FIXME: should this go here?
                    newGame.Model.CurrentPlayer = 0
                    restoreOverworld(newGame)

                    err := runGameInstance(newGame, yield, game, gameLoader, 0)
                    if err != nil {
                        game.Drawer = shutdown
                        yield()
                        return err
                    }

                    game.Music.PlaySong(musiclib.SongTitle)
                }
            case mainview.MainScreenStateQuickGame:
                game.Music.Stop()
                yield()
                err := startQuickGame(yield, game, gameLoader)
                if err != nil {
                    game.Drawer = shutdown
                    yield()
                    return err
                }
                game.Music.PlaySong(musiclib.SongTitle)
            case mainview.MainScreenStateNewGame:
                realGame, err := runNewGame(yield, game)
                if err != nil { return err }
                if realGame == nil { continue }

                err = runGameInstance(realGame, yield, game, gameLoader, 0)
                if err != nil {
                    game.Drawer = shutdown
                    yield()
                    return err
                }

                game.Music.PlaySong(musiclib.SongTitle)
        }
    }
}

func NewMagicGame(config GameConfig) (*MagicGame, error) {
    var game *MagicGame

    run := func(yield coroutine.YieldFunc) error {
        return runGame(yield, game, config)
    }

    game = &MagicGame{
        MainCoroutine: coroutine.MakeCoroutine(run),
        Drawer: nil,
        Config: config,
    }

    return game, nil
}

func (game *MagicGame) Update() error {
    inputmanager.Update()

    if ebiten.IsWindowBeingClosed() {
        game.MainCoroutine.Stop()
    }

    err := game.MainCoroutine.Run()
    if err != nil {
        if errors.Is(err, coroutine.CoroutineFinished) || errors.Is(err, coroutine.CoroutineCancelled) {
            return ebiten.Termination
        }

        return err
    }

    return nil
}

func (game *MagicGame) Layout(outsideWidth int, outsideHeight int) (int, int) {
    if scale.HD { return scale.HDWidth, scale.HDHeight }
    return scale.Scale2(data.ScreenWidth, data.ScreenHeight)
}

func (game *MagicGame) Draw(screen *ebiten.Image) {
    // screen.Fill(color.RGBA{0x80, 0xa0, 0xc0, 0xff})

    if scale.HD {
        if game.Drawer == nil { return }
        if game.opening {
            game.Drawer(screen)
            return
        }
        scale.Wide = game.campaign != nil && game.campaign.FullWidth()
        if scale.Wide {
            game.Drawer(screen)
        } else {
            if game.classicFrame == nil { game.classicFrame = ebiten.NewImage(scale.Scale2(data.ScreenWidth, data.ScreenHeight)) }
            game.classicFrame.Clear()
            if game.campaign != nil {
                game.campaign.DrawPanel(screen, game.classicFrame)
            } else {
                game.Drawer(game.classicFrame)
                gamelib.FramePanel(screen, game.classicFrame)
            }
        }
        return
    }

    if game.Drawer != nil {
        game.Drawer(screen)
    }

    mouse.Mouse.Draw(screen)
}

func loadGameConfigFromFile(path string) GameConfig {
    // try to load as yaml file, if not then try to load as ini file (x=y format)

    out := DefaultGameConfig()

    file, err := os.Open(path)
    if err != nil {
        log.Printf("Warning: unable to open config file '%v': %v", path, err)
        return out
    }

    defer file.Close()

    decoder := yaml.NewDecoder(file)

    err = decoder.Decode(&out)
    if err != nil {
        log.Printf("Warning: unable to decode config file '%v': %v", path, err)
        return out
    }

    return out
}

// load cli arguments and return a GameConfig struct
// if -config "path" is given then load the config from the given file
// but cli arguments override the config file settings
func loadGameConfig() GameConfig {
    var dataPath string
    var startGame, startSample bool
    var trace bool
    var enableMusic bool
    var loadSave string
    var watchMode bool
    var trainMode bool
    var aiMode string
    var config string

    flag.StringVar(&dataPath, "data", "", "path to master of magic lbx data files. Give either a directory or a zip file. Data is searched for in the current directory if not given.")
    flag.BoolVar(&enableMusic, "music", true, "enable music and the opening soundtrack")
    flag.BoolVar(&startSample, "sample", false, "open the Alderkeep demonstration (HD only)")
    flag.BoolVar(&startGame, "start", false, "start the game immediately with a random wizard")
    flag.BoolVar(&trace, "trace", false, "enable profiling (pprof)")
    flag.StringVar(&loadSave, "load", "", "load a saved game from the given file and start immediately")
    flag.BoolVar(&watchMode, "watch", false, "run in watch mode, where you can watch the AI play against itself (no human players)")
    flag.BoolVar(&trainMode, "train", false, "train the AI in watch mode. model weights are saved as ai.json")
    flag.StringVar(&aiMode, "ai", "", "select ai mode. 'default', 'enemy2', 'net'")
    flag.StringVar(&config, "config", "", "path to config file (yaml or ini)")
    flag.Parse()

    out := DefaultGameConfig()

    if config != "" {
        out = loadGameConfigFromFile(config)
    }

    flag.Visit(func (f *flag.Flag) {
        switch {
            case f.Name == "data" && dataPath != "": out.DataPath = dataPath
            case f.Name == "music": out.EnableMusic = enableMusic
            case f.Name == "start": out.StartGame = startGame
            case f.Name == "sample": out.StartSample = startSample
            case f.Name == "trace": out.Trace = trace
            case f.Name == "load": out.LoadSave = loadSave
            case f.Name == "watch": out.WatchMode = watchMode
            case f.Name == "ai" && aiMode != "": out.AIMode = aiMode
            case f.Name == "train": out.TrainMode = trainMode
        }
    })

    return out
}

func main() {
    log.SetFlags(log.Ldate | log.Lshortfile | log.Lmicroseconds)

    scale.HD = edition == "HD"
    if scale.HD {
        scale.UpdateScale(7)
        font.EnableHD()
    }
    config := loadGameConfig()
    options := &ebiten.RunGameOptions{}
    if runtime.GOOS == "darwin" {
        options.GraphicsLibrary = ebiten.GraphicsLibraryMetal
        if err := configureMacBundle(&config); err != nil {
            log.Printf("Cannot prepare the macOS game folder: %v", err)
            return
        }
    }

    if config.Trace {
        go func() {
            log.Printf("Starting pprof server on localhost:8000")
            log.Println(http.ListenAndServe("localhost:8000", nil))
        }()
    }

    factor := 4
    if runtime.GOOS == "darwin" {
        width, height := ebiten.Monitor().Size()
        factor = max(1, min(4, width/data.ScreenWidth, (height-100)/data.ScreenHeight))
    }
    ebiten.SetWindowSize(data.ScreenWidth * factor, data.ScreenHeight * factor)
    ebiten.SetWindowTitle("Master of Magic")
    if scale.HD {
        width, height := ebiten.Monitor().Size()
        unit := max(1, min(120, (width - 48)/16, (height - 96)/9))
        ebiten.SetWindowSize(16*unit, 9*unit)
        ebiten.SetWindowTitle("Master of Magic HD")
    }
    ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
    ebiten.SetWindowClosingHandled(true)

    audio.Initialize()
    mouse.Initialize()

    if !scale.HD { ebiten.SetCursorMode(ebiten.CursorModeHidden) }

    game, err := NewMagicGame(config)

    if err != nil {
        log.Printf("Error: unable to load game: %v", err)
        return
    }

    err = ebiten.RunGameWithOptions(game, options)
    if err != nil {
        log.Printf("Error: %v", err)
    }

    log.Printf("Bye")
}
