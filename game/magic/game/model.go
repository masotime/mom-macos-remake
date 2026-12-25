package game

import (
    "cmp"
    "image"
    "slices"
    "math"
    _ "log"

    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/dice"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    "github.com/kazzmir/master-of-magic/game/magic/terrain"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/ai"
    "github.com/kazzmir/master-of-magic/game/magic/pathfinding"
    "github.com/kazzmir/master-of-magic/game/magic/artifact"
    "github.com/kazzmir/master-of-magic/game/magic/combat"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
    "github.com/kazzmir/master-of-magic/lib/set"
    herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
)

type GameModel struct {
    ArcanusMap *maplib.Map
    MyrrorMap *maplib.Map
    Players []*playerlib.Player
    Plane data.Plane

    ArtifactPool *artifact.Catalog
    receipts citylib.Receipts // Only between planning and settlement.

    Settings setup.NewGameSettings

    // live read of the session-only Aggressive AI checkbox (not serialized).
    // Set by MakeGameWithModel from game Settings. Nil means Classic.
    IsAggressiveAI func() bool

    AIMode ai.Mode

    heroNames map[int]map[herolib.HeroType]string
    allSpells spellbook.Spells

    CurrentPlayer int

    TurnNumber uint64
    GrandVizier bool

    // for communication with the UI
    Events chan GameEvent

    BuildingInfo buildinglib.BuildingInfos

    // the scroll events that occurred this turn
    ScrollEvents []*GameEventScroll

    // https://masterofmagic.fandom.com/wiki/Event
    RandomEvents []*RandomEvent
    LastEventTurn uint64
    eventDelay int // five event checks after launch, load or a successful roll
    averageUnitCost map[*playerlib.Player]int // rebuilt at the next 25-turn review after load
}

func MakeGameModel(terrainData *terrain.TerrainData, settings setup.NewGameSettings,
                   startingPlane data.Plane, events chan GameEvent,
                   heroNames map[int]map[herolib.HeroType]string, allSpells spellbook.Spells,
                   artifactPool *artifact.Catalog,
                   buildingInfo buildinglib.BuildingInfos,
               ) *GameModel {
    return makeGameModelOnMap(terrainData, settings, startingPlane, events, heroNames, allSpells, artifactPool, buildingInfo, nil)
}

func makeGameModelOnMap(terrainData *terrain.TerrainData, settings setup.NewGameSettings,
                   startingPlane data.Plane, events chan GameEvent,
                   heroNames map[int]map[herolib.HeroType]string, allSpells spellbook.Spells,
                   artifactPool *artifact.Catalog,
                   buildingInfo buildinglib.BuildingInfos,
                   layout *maplib.WorldLayout,
               ) *GameModel {

    model := GameModel{
        ArtifactPool: artifactPool,
        Settings: settings,
        heroNames: heroNames,
        allSpells: allSpells,
        Plane: startingPlane,
        CurrentPlayer: -1,
        Events: events,
        BuildingInfo: buildingInfo,
    }

    if layout == nil {
        model.ArcanusMap, model.MyrrorMap = maplib.GenerateWorlds(terrainData, settings.LandSize, settings.Magic, settings.Difficulty, &model)
    } else {
        model.Settings.LandSize = layout.LandSize
        model.ArcanusMap, model.MyrrorMap = layout.BuildWorlds(terrainData, settings.Magic, settings.Difficulty, &model)
    }
    return &model
}

func (model *GameModel) CurrentMap() *maplib.Map {
    if model.Plane == data.PlaneArcanus {
        return model.ArcanusMap
    }

    return model.MyrrorMap
}

func (model *GameModel) SwitchPlane() {
    switch model.Plane {
        case data.PlaneArcanus: model.Plane = data.PlaneMyrror
        case data.PlaneMyrror: model.Plane = data.PlaneArcanus
    }
}

/* initial casting skill power is computed as follows:
 * skill = total number of magic books * 2
 * power = (skill-1)^2 + skill
 */
func computeInitialCastingSkillPower(books []data.WizardBook) int {
    total := 0
    for _, book := range books {
        total += book.Count
    }

    if total == 0 {
        return 0
    }

    total *= 2

    v := total - 1

    return v * v + total
}

func (model *GameModel) AddPlayer(wizard setup.WizardCustom, human bool) *playerlib.Player {
    useNames := model.heroNames[len(model.Players)]
    if useNames == nil {
        useNames = make(map[herolib.HeroType]string)
    }

    newPlayer := playerlib.MakePlayer(wizard, human, model.CurrentMap().Width(), model.CurrentMap().Height(), useNames, model)

    if !human {
        newPlayer.RollTraits()
        if !newPlayer.IsNeutral() {
            newPlayer.AIMagic.CircleTimer = 81 + dice.IntN(40)
        }
        newPlayer.AIBehavior = ai.MakeEnemy2AI()

        switch model.AIMode {
            case ai.AIEnemy2: newPlayer.AIBehavior = ai.MakeEnemy2AI()
            case ai.AINet: newPlayer.AIBehavior = ai.MakeEnemyNetAI()
        }

        newPlayer.StrategicCombat = true
    }

    newPlayer.KnownSpells = wizard.InitialKnownSpells(model.allSpells)
    newPlayer.ResearchPoolSpells = newPlayer.KnownSpells.Copy()
    newPlayer.ResearchPoolSpells.AddAllSpells(model.allSpells.GetSpellsByMagic(data.ArcaneMagic))
    // Presets carry the original research draw. It grants no known spells.
    newPlayer.ResearchPoolSpells.AddAllSpells(wizard.StartingResearch)
    newPlayer.CastingSkillPower = computeInitialCastingSkillPower(newPlayer.Wizard.Books)

    newPlayer.InitializeResearchableSpells(&model.allSpells)
    if !human {
        addRivalSummons(newPlayer, model.allSpells, model.GetDifficulty())
    }
    newPlayer.DrawResearchCandidates()

    // log.Printf("Research spells: %v", newPlayer.ResearchPoolSpells)

    // famous wizards get a head start of 10 fame
    if wizard.RetortEnabled(data.RetortFamous) {
        newPlayer.Fame += 10
    }

    for _, other := range model.Players {
        newPlayer.PrepareRelations(other)
    }
    model.Players = append(model.Players, newPlayer)
    return newPlayer
}

// true if any alive player has the given enchantment enabled
func (model *GameModel) HasEnchantment(enchantment data.Enchantment) bool {
    for _, player := range model.Players {
        if !player.Defeated && player.HasEnchantment(enchantment) {
            return true
        }
    }

    return false
}

func (model *GameModel) HasRivalEnchantment(original *playerlib.Player, enchantment data.Enchantment) bool {
    return model.RivalEnchantmentCount(original, enchantment) > 0
}

func (model *GameModel) RivalEnchantmentCount(original *playerlib.Player, enchantment data.Enchantment) int {
    count := 0
    for _, player := range model.Players {
        if !player.Defeated && player != original && player.HasEnchantment(enchantment) {
            count++
        }
    }
    return count
}

func (model *GameModel) GetMap(plane data.Plane) *maplib.Map {
    switch plane {
        case data.PlaneArcanus: return model.ArcanusMap
        case data.PlaneMyrror: return model.MyrrorMap
    }

    return nil
}

func (model *GameModel) AllCities() []*citylib.City {
    var out []*citylib.City

    for _, player := range model.Players {
        for _, city := range player.Cities {
            out = append(out, city)
        }
    }

    // Random city searches scan the global list in founding order.
    slices.SortFunc(out, func(a, b *citylib.City) int {
        return cmp.Or(cmp.Compare(a.Founded,b.Founded), cmp.Compare(a.Plane,b.Plane), cmp.Compare(a.Y,b.Y), cmp.Compare(a.X,b.X))
    })
    return out
}

func (model *GameModel) ComputeCityStackInfo() playerlib.CityStackInfo {
    out := playerlib.CityStackInfo{
        ArcanusStacks: make(map[image.Point]*playerlib.UnitStack),
        MyrrorStacks: make(map[image.Point]*playerlib.UnitStack),
        ArcanusCities: make(map[image.Point]*citylib.City),
        MyrrorCities: make(map[image.Point]*citylib.City),
    }

    for _, player := range model.Players {
        for _, stack := range player.Stacks {
            if stack.IsEmpty() { continue }
            pt := image.Pt(stack.X(), stack.Y())
            if player.PresentOn(stack, data.PlaneArcanus) { out.ArcanusStacks[pt] = stack }
            if player.PresentOn(stack, data.PlaneMyrror) { out.MyrrorStacks[pt] = stack }
        }

        for _, city := range player.Cities {
            switch city.Plane {
                case data.PlaneArcanus: out.ArcanusCities[image.Pt(city.X, city.Y)] = city
                case data.PlaneMyrror: out.MyrrorCities[image.Pt(city.X, city.Y)] = city
            }
        }
    }

    return out
}

// return the city and its owner
func (model *GameModel) FindCity(x int, y int, plane data.Plane) (*citylib.City, *playerlib.Player) {
    for _, player := range model.Players {
        city := player.FindCity(x, y, plane)
        if city != nil {
            return city, player
        }
    }

    return nil, nil
}

func (model *GameModel) FindStack(x int, y int, plane data.Plane) (*playerlib.UnitStack, *playerlib.Player) {
    for _, player := range model.Players {
        stack := player.FindStack(x, y, plane)
        if stack != nil {
            return stack, player
        }
    }

    return nil, nil
}

func (model *GameModel) WorldMagic() data.MagicSetting {
    return model.Settings.Magic
}

func (model *GameModel) GetDifficulty() data.DifficultySetting {
    return model.Settings.Difficulty
}

func (model *GameModel) GetAggressiveAI() bool {
    if model.IsAggressiveAI == nil {
        return false
    }
    return model.IsAggressiveAI()
}

func (model *GameModel) GetTurnNumber() uint64 {
    return model.TurnNumber
}

func (model *GameModel) ManaShortActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventManaShort
    })
}

func (model *GameModel) PopulationBoomActive(city *citylib.City) bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventPopulationBoom && event.TargetCity == city
    })
}

func (model *GameModel) PlagueActive(city *citylib.City) bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventPlague && event.TargetCity == city
    })
}

func (model *GameModel) GoodMoonActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventGoodMoon
    })
}

func (model *GameModel) BadMoonActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventBadMoon
    })
}

func (model *GameModel) ConjunctionChaosActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventConjunctionChaos
    })
}

func (model *GameModel) ConjunctionNatureActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventConjunctionNature
    })
}

func (model *GameModel) ConjunctionSorceryActive() bool {
    return slices.ContainsFunc(model.RandomEvents, func(event *RandomEvent) bool {
        return event.Type == RandomEventConjunctionSorcery
    })
}

/* how much power the player has.
 * add up all melded node tiles, all buildings that produce power, etc
 */
func (model *GameModel) ComputePower(player *playerlib.Player) int {
    return model.PowerSources(player, nil)
}

// PowerSources reports each contribution before the final floor and
// zero minimum. Keep all world settings and mastery effects in one place.
func (model *GameModel) PowerSources(player *playerlib.Player, report func(name, origin string, value float64)) int {
    if player.MagicSuspended() { return 0 }
    return model.powerBase(player, report)
}

// Time Stop blocks spending monthly production but does not erase the
// underlying power the Astrologer records.
func (model *GameModel) powerBase(player *playerlib.Player, report func(name, origin string, value float64)) int {
    if player.InExile() || model.ManaShortActive() {
        return 0
    }

    power := float64(0)

    for _, city := range player.Cities {
        if report == nil {
            power += float64(model.receipts.Power(city))
        } else {
            power += float64(city.PowerSources(func(name string, _ buildinglib.Building, amount float64) {
                report(name, city.Name, amount)
            }))
        }
    }

    magicBonus := float64(1)

    switch model.Settings.Magic {
        case data.MagicSettingWeak: magicBonus = 0.5
        case data.MagicSettingNormal: magicBonus = 1
        case data.MagicSettingPowerful: magicBonus = 1.5
    }

    // the active conjunction type
    magicConjunction := maplib.MagicNodeNone

    if model.ConjunctionChaosActive() {
        magicConjunction = maplib.MagicNodeChaos
    }
    if model.ConjunctionNatureActive() {
        magicConjunction = maplib.MagicNodeNature
    }
    if model.ConjunctionSorceryActive() {
        magicConjunction = maplib.MagicNodeSorcery
    }

    // compute the power a node gives off taking active conjunctions into account
    applyConjunction := func (node *maplib.ExtraMagicNode) float64 {
        nodePower := node.GetPower(magicBonus)

        if nodePower < 0 {
            return nodePower
        }

        multiplier := 1.0

        if magicConjunction != maplib.MagicNodeNone {
            if magicConjunction != node.Kind {
                nodePower = math.Floor(nodePower / 2)
            } else {
                multiplier *= 2
            }
        }

        if player.Wizard.RetortEnabled(data.RetortNodeMastery) {
            multiplier *= 2
        }

        if player.Wizard.RetortEnabled(data.RetortChaosMastery) && node.Kind == maplib.MagicNodeChaos {
            multiplier *= 2
        }

        if player.Wizard.RetortEnabled(data.RetortNatureMastery) && node.Kind == maplib.MagicNodeNature {
            multiplier *= 2
        }

        if player.Wizard.RetortEnabled(data.RetortSorceryMastery) && node.Kind == maplib.MagicNodeSorcery {
            multiplier *= 2
        }

        return nodePower * multiplier
    }

    nodes := 0
    for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
        world := model.GetMap(plane)
        if world == nil { continue } // partial worlds during setup and import
        for _, node := range world.GetMeldedNodes(player) {
            amount := applyConjunction(node)
            nodes += int(amount)
            if report != nil {
                name := node.Kind.Name()
                if node.Warped { name = "Warped " + name }
                report(name, plane.String(), amount)
            }
        }
        volcanoes := float64(len(world.GetCastedVolcanoes(player)))
        power += volcanoes
        if report != nil { report("Volcanoes", plane.String(), volcanoes) }
    }

    // Scale the combined nodes separately from individual cities. Casting
    // a volcano contributes one power regardless of difficulty.
    adjusted := player.Economy().Production(nodes)
    power += float64(adjusted)
    if report != nil && adjusted != nodes {
        report("Difficulty", "Nodes", float64(adjusted - nodes))
    }
    if power < 0 {
        power = 0
    }

    return int(power)
}

// returns all cities that are connected to this one via roads
func (model *GameModel) FindRoadConnectedCities(city *citylib.City) []*citylib.City {
    // first check if there is at least one tile around the city that is a road

    hasRoad := false

    mapUse := model.GetMap(city.Plane)

    road_check:
    for dx := -1; dx <= 1; dx++ {
        for dy := -1; dy <= 1; dy++ {
            if dx == 0 && dy == 0 {
                continue
            }

            cx := mapUse.WrapX(city.X + dx)
            cy := city.Y + dy

            if cy < 0 || cy >= mapUse.Height() {
                continue
            }

            if mapUse.ContainsRoad(cx, cy) {
                hasRoad = true
                break road_check
            }
        }
    }

    if !hasRoad {
        return nil
    }

    var out []*citylib.City

    for _, otherCity := range model.AllCities() {
        if otherCity == city {
            continue
        }

        if otherCity.Plane == city.Plane && model.IsCityRoadConnected(city, otherCity) {
            out = append(out, otherCity)
        }
    }

    return out
}

// returns true if the two cities are connected by a road
func (model *GameModel) IsCityRoadConnected(fromCity *citylib.City, toCity *citylib.City) bool {
    if fromCity.Plane != toCity.Plane {
        return false
    }

    mapUse := model.GetMap(fromCity.Plane)

    normalized := func (a image.Point) image.Point {
        return image.Pt(mapUse.WrapX(a.X), a.Y)
    }

    // check equality of two points taking wrapping into account
    tileEqual := func (a image.Point, b image.Point) bool {
        return normalized(a) == normalized(b)
    }

    // cost doesn't matter
    tileCost := func (x1 int, y1 int, x2 int, y2 int) float64 {
        return 1
    }

    neighbors := func (x int, y int) []image.Point {
        var out []image.Point
        for dx := -1; dx <= 1; dx++ {
            for dy := -1; dy <= 1; dy++ {
                if dx == 0 && dy == 0 {
                    continue
                }

                cx := mapUse.WrapX(x + dx)
                cy := y + dy

                if cy < 0 || cy >= mapUse.Height() {
                    continue
                }

                if mapUse.ContainsRoad(cx, cy) || model.ContainsCity(cx, cy, fromCity.Plane) {
                    out = append(out, image.Pt(cx, cy))
                }
            }
        }

        return out
    }

    _, ok := pathfinding.FindPath(image.Pt(fromCity.X, fromCity.Y), image.Pt(toCity.X, toCity.Y), 10000, tileCost, neighbors, tileEqual)

    return ok
}

func (model *GameModel) ContainsCity(x int, y int, plane data.Plane) bool {
    city, _ := model.FindCity(x, y, plane)
    return city != nil
}

func (model *GameModel) GetAllGlobalEnchantments() map[data.BannerType]*set.Set[data.Enchantment] {
    enchantments := make(map[data.BannerType]*set.Set[data.Enchantment])
    for _, player := range model.Players {
        enchantments[player.GetBanner()] = player.GlobalEnchantments.Clone()
    }
    return enchantments
}


func (model *GameModel) DispelOwner(banner data.BannerType) spellbook.RetortOwner {
    for _, player := range model.Players {
        if player.GetBanner() == banner { return &player.Wizard }
    }
    return nil
}

func (model *GameModel) GetSpellByName(name string) spellbook.Spell {
    return model.allSpells.FindByName(name)
}

func (model *GameModel) RefreshUI() {
    select {
        case model.Events <- &GameEventRefreshUI{}:
        default:
    }
}

// Keep the human's equipment together in one vault visit. The AI handles items individually.
func (model *GameModel) distributeEquipment(player *playerlib.Player, hero *herolib.Hero) []*GameEventVault {
    var events []*GameEventVault
    point := hero.GetPlanePoint()

    for index, item := range hero.Equipment {
        if item != nil {
            if player.IsHuman() && len(events) > 0 {
                events[0].Additional = append(events[0].Additional, item)
            } else {
                events = append(events, &GameEventVault{CreatedArtifact: item, Player: player, Award: &point})
            }
        }

        // no matter what the hero loses the item
        hero.Equipment[index] = nil
    }

    return events
}

// returns the number of people, units, buildings that were lost
func (model *GameModel) DoEarthquake(city *citylib.City, player *playerlib.Player) (int, int, []buildinglib.Building) {
    return model.earthquake(city, player, dice.IntN)
}

func (model *GameModel) earthquake(city *citylib.City, player *playerlib.Player, roll func(int) int) (int, int, []buildinglib.Building) {
    // A percentage die would give 137 winning faces out of 512 instead of 128.
    lost := model.shakeGarrison(player, city, 4, 1, roll)
    destroyed := city.DamageBuildings(15, roll)
    model.afterTownAttack(player, city)
    return 0, len(lost), destroyed
}

func (model *GameModel) doCallTheVoid(city *citylib.City, player *playerlib.Player) (int, int, []buildinglib.Building) {
    return model.callTheVoid(city, player, dice.IntN)
}

func (model *GameModel) callTheVoid(city *citylib.City, player *playerlib.Player, roll func(int) int) (int, int, []buildinglib.Building) {
    // Both the spell and the Great Meteor event roll by column. A water
    // square consumes its coin flip before the terrain check in 1.31.
    world := model.GetMap(city.Plane)
    for dx := -2; dx <= 2; dx++ {
        x := world.WrapX(city.X + dx)
        for y := max(0, city.Y - 2); y <= min(world.Height() - 1, city.Y + 2); y++ {
            if roll(2) == 0 && world.GetTile(x, y).Tile.IsLand() {
                world.SetCorruption(x, y)
            }
        }
    }

    killedUnits := model.strikeArmy(player, player.ArmyAt(city.X, city.Y, city.Plane), "Call the Void", roll)
    killedCitizens := 0
    for range city.Citizens() - 1 {
        if roll(2) == 0 {
            killedCitizens++
        }
    }
    destroyedBuildings := city.DamageBuildings(50, roll)
    city.Population -= killedCitizens * 1000
    model.afterTownAttack(player, city)
    return killedCitizens, killedUnits, destroyedBuildings
}

func (model *GameModel) GetCityEnchantmentsByBanner(banner data.BannerType) []playerlib.CityEnchantment {
    var result []playerlib.CityEnchantment

    for _, player := range model.Players {
        for _, city := range player.Cities {
            for _, enchantment := range city.GetEnchantmentsCastBy(banner) {
                result = append(result, playerlib.CityEnchantment{City: city, Enchantment: enchantment})
            }
        }
    }

    return result
}

// get all alive players that are not the current player
func (model *GameModel) GetEnemies(player *playerlib.Player) []*playerlib.Player {
    var out []*playerlib.Player
    for _, enemy := range model.Players {
        // if enemy != player && len(enemy.Cities) > 0 {
        if enemy != player && !enemy.Defeated {
            out = append(out, enemy)
        }
    }
    return out
}

func (model *GameModel) ComputeMaximumPopulation(x int, y int, plane data.Plane) int {
    if town, _ := model.FindCity(x, y, plane); town != nil {
        return town.MaximumCitySize()
    }
    return model.GetMap(plane).Survey(x, y, nil).Population
}

// all the cities on the continent containing the given x, y with the given plane, beloning to the given player
func (model *GameModel) FindCitiesOnContinent(x int, y int, plane data.Plane, player *playerlib.Player) []*citylib.City {
    tiles := model.GetMap(plane).GetContinentTiles(x, y)
    tileSet := set.NewSet[image.Point]()
    for _, tile := range tiles {
        tileSet.Insert(image.Pt(tile.X, tile.Y))
    }

    var out []*citylib.City

    for _, city := range player.Cities {
        if city.Plane == plane && tileSet.Contains(image.Pt(city.X, city.Y)) {
            out = append(out, city)
        }
    }

    return out
}

// all the stacks on the continent containing the given x, y with the given plane, beloning to the given player
func (model *GameModel) FindStacksOnContinent(x int, y int, plane data.Plane, player *playerlib.Player) []*playerlib.UnitStack {
    tiles := model.GetMap(plane).GetContinentTiles(x, y)
    tileSet := set.NewSet[image.Point]()
    for _, tile := range tiles {
        tileSet.Insert(image.Pt(tile.X, tile.Y))
    }

    var out []*playerlib.UnitStack

    for _, stack := range player.Stacks {
        if stack.Plane() == plane && tileSet.Contains(image.Pt(stack.X(), stack.Y())) {
            out = append(out, stack)
        }
    }

    return out
}

type MovementHandler interface {
    ShowMovement(x int, y int, stack *playerlib.UnitStack, center bool)
    DoEncounter(player *playerlib.Player, stack *playerlib.UnitStack, encounter *maplib.ExtraEncounter, map_ *maplib.Map, x int, y int) combat.CombatState
    DoCombat(player *playerlib.Player, stack *playerlib.UnitStack, enemy *playerlib.Player, enemyStack *playerlib.UnitStack, zone combat.ZoneType) combat.CombatState
    DefeatCity(player *playerlib.Player, stack *playerlib.UnitStack, enemy *playerlib.Player, city *citylib.City)
    DiscoverWizards()
}

// FIXME: can this just use doMoveSelectedUnit?
// returns the rest of the path the stack should walk (nil if the path ends)
func (model *GameModel) doAiMoveUnit(handlers MovementHandler, player *playerlib.Player, stack *playerlib.UnitStack) pathfinding.Path {
    if !separateFrozenUnits(model, player, stack) {
        return nil
    }
    for _, unit := range stack.Units() {
        unit.SetBusy(units.BusyStatusNone)
    }

    path := stack.CurrentPath

    if len(path) == 0 {
        return nil
    }

    to := path[0]
    path = path[1:]
    world := model.GetMap(stack.Plane())
    to.X = world.WrapX(to.X)
    if to.Y < 0 || to.Y >= world.Height() || world.WrapDistance(image.Pt(stack.X(), stack.Y()), to) != 1 {
        // A saved itinerary or a disrupted road job may have lost a leg.
        // Replan instead of stepping directly to a distant work site.
        stack.SetBuildRoadPath(nil)
        player.AIBehavior.InvalidMove(stack)
        return nil
    }

    getStack := func(x int, y int) (playerlib.PathStack, bool) {
        found := player.ArmyAt(x, y, stack.Plane())
        return found, found != nil
    }
    terrainCost, ok := model.ComputeTerrainCost(stack, stack.X(), stack.Y(), to.X, to.Y, model.GetMap(stack.Plane()), getStack)
    if ok {
        oldX := stack.X()
        oldY := stack.Y()

        mapUse := model.GetMap(stack.Plane())

        encounter := mapUse.GetEncounter(mapUse.WrapX(to.X), to.Y)
        if encounter != nil {
            if !player.AIBehavior.ConfirmEncounter(stack, encounter) {
                player.AIBehavior.InvalidMove(stack)
                return nil
            }
        }

        if model.protectedTarget(player, mapUse.WrapX(to.X), to.Y, stack.Plane()) != nil {
            // Recheck paths made before the agreement, including scout moves.
            player.AIBehavior.InvalidMove(stack)
            return nil
        }
        newCity, owner := model.FindCity(to.X, to.Y, stack.Plane())
        if _, standard := player.AIBehavior.(*ai.Enemy2AI); standard && !model.GetAggressiveAI() {
            // New discoveries can change a planned move into an attack.
            if newCity != nil && owner != player && !ai.MayMarch(player, owner, true) {
                return nil
            }
            for _, other := range model.GetEnemies(player) {
                if other.FindStack(to.X, to.Y, stack.Plane()) != nil && !ai.MayMarch(player, other, false) {
                    return nil
                }
            }
        }
        if newCity != nil {
            for _, unit := range stack.ActiveUnits() {
                if !newCity.CanEnter(unit) {
                    player.AIBehavior.InvalidMove(stack)
                    return nil
                }
            }
        }

        // Look up the defenders before moving. Entering an occupied
        // tower briefly places two banners at the same coordinates.
        defender, holder := model.FindStack(to.X, to.Y, stack.Plane())
        defer player.RefreshGarrison(oldX, oldY, stack.Plane())
        defer player.RefreshGarrison(mapUse.WrapX(to.X), to.Y, stack.Plane())
        stack.Move(to.X - stack.X(), to.Y - stack.Y(), terrainCost, model.GetNormalizeCoordinateFunc())

        if model.GetHumanPlayer().IsVisible(oldX, oldY, stack.Plane()) && stack.EnemyView()!=nil {
            handlers.ShowMovement(oldX, oldY, stack, false)
        }

        path = player.AIBehavior.MovedStack(stack, path)

        player.LiftFogSquare(stack.X(), stack.Y(), stack.GetSightRange(), stack.Plane())
        handlers.DiscoverWizards()

        if encounter != nil {
            // game.doEncounter(yield, player, stack, encounter, mapUse, stack.X(), stack.Y())
            state := handlers.DoEncounter(player, stack, encounter, mapUse, stack.X(), stack.Y())

            withdrawAttackers(player, stack, oldX, oldY, state)
            return nil
        }

        for _, enemy := range model.GetEnemies(player) {
            if enemy == holder && defender != nil {
                enemyStack := defender
                city := enemy.FindCity(stack.X(), stack.Y(), stack.Plane())
                zone := combat.ZoneType{
                    City: city,
                }

                // state := game.doCombat(yield, player, stack, enemy, enemyStack, zone)
                state := handlers.DoCombat(player, stack, enemy, enemyStack, zone)
                if state.IsWinner(combat.TeamAttacker) {
                    model.visitTower(player, stack)
                }

                withdrawAttackers(player, stack, oldX, oldY, state)

                return nil
            }

            city := enemy.FindCity(stack.X(), stack.Y(), stack.Plane())
            if city != nil {
                // raze, gold := game.defeatCity(yield, player, stack, enemy, city)
                handlers.DefeatCity(player, stack, enemy, city)
                return nil
            }
        }
        model.visitTower(player, stack)
    } else {
        player.AIBehavior.InvalidMove(stack)
        return nil
    }

    return path
}

func (model *GameModel) GetNormalizeCoordinateFunc() units.NormalizeCoordinateFunc {
    return func (x int, y int) (int, int) {
        return model.CurrentMap().WrapX(x), y
    }
}

func (model *GameModel) GetNeutralPlayer() *playerlib.Player {
    for _, player := range model.Players {
        if player.GetBanner() == data.BannerBrown {
            return player
        }
    }

    return nil
}

// FIXME: make this able to return nil
func (model *GameModel) GetHumanPlayer() *playerlib.Player {
    return model.Players[0]
}

func (model *GameModel) GetBuildingInfos() buildinglib.BuildingInfos {
    return model.BuildingInfo
}
