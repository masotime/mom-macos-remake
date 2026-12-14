package city

import (
    _ "log"
    "bytes"
    "fmt"
    "math"
    "math/rand/v2"
    "image"

    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/lib/fraction"
    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    "github.com/kazzmir/master-of-magic/game/magic/terrain"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
)

type CityEvent interface {
}

type CityEventPopulationGrowth struct {
    Size int
    Grow bool
}

type CityEventSettlersBlocked struct{}

type CityEventCityAbandoned struct {
}

type CityEventNewUnit struct {
    Unit units.Unit
    WeaponBonus data.WeaponBonus
    Experience int
}

type CityEventOutpostDestroyed struct {
}

type CityEventOutpostHamlet struct {
}

type CityEventNewBuilding struct {
    Building buildinglib.Building
}

type CitySize int
const (
    CitySizeHamlet CitySize = iota
    CitySizeVillage
    CitySizeTown
    CitySizeCity
    CitySizeCapital
)

func (citySize CitySize) String() string {
    switch citySize {
    case CitySizeHamlet:
        return "Hamlet"
    case CitySizeVillage:
        return "Village"
    case CitySizeTown:
        return "Town"
    case CitySizeCity:
        return "City"
    case CitySizeCapital:
        return "Capital"
    }

    return "Unknown"
}

type CatchmentProvider interface {
    GetCatchmentArea(x int, y int) map[image.Point]maplib.FullTile
    GetGoldBonus(x int, y int) int
    OnShore(x int, y int) bool
    ByRiver(x int, y int) bool
    TileDistance(x1 int, y1 int, x2 int, y2 int) int
}

type CityServicesProvider interface {
    FindRoadConnectedCities(city *City) []*City
    GoodMoonActive() bool
    BadMoonActive() bool
    PopulationBoomActive(city *City) bool
    PlagueActive(city *City) bool
    GetAllGlobalEnchantments() map[data.BannerType]*set.Set[data.Enchantment]
    GetSpellByName(name string) spellbook.Spell
}

type ReignProvider interface {
    HasAlchemy() bool
    HasDivinePower() bool
    HasInfernalPower() bool
    HasLifeBooks() bool
    HasDeathBooks() bool
    TotalBooks() int
    GetRulingRace() data.Race
    GetTaxRate() fraction.Fraction
    GetBanner() data.BannerType
    GetGlobalEnchantments() *set.Set[data.Enchantment]
    GetUnits(x int, y int, plane data.Plane) []units.StackUnit
}

const MAX_CITY_CITIZENS = 25

type Enchantment struct {
    Enchantment data.CityEnchantment
    // this keeps track of the owning wizard by implicitly associating a banner to the wizard that cast it
    Owner data.BannerType
}

type City struct {
    Founded uint64
    Population int
    Farmers int
    Workers int
    Rebels int
    Name string
    Plane data.Plane
    // the race of the towns people
    Race data.Race
    X int
    Y int
    Outpost bool
    Buildings *set.Set[buildinglib.Building]

    Enchantments *set.Set[Enchantment]

    CatchmentProvider CatchmentProvider
    CityServices CityServicesProvider
    ReignProvider ReignProvider

    // reset every turn, keeps track of whether the player sold a building
    SoldBuilding bool

    // how many hammers the city has produced towards the current project
    Production float32
    ProducingBuilding buildinglib.Building
    ProducingUnit units.Unit

    BuildingInfo buildinglib.BuildingInfos
}

// FIXME: Add plane?
func MakeCity(name string, x int, y int, race data.Race, buildingInfo buildinglib.BuildingInfos, catchmentProvider CatchmentProvider, cityServices CityServicesProvider, reignProvider ReignProvider) *City {
    city := City{
        Name: name,
        X: x,
        Y: y,
        Race: race,
        Buildings: set.MakeSet[buildinglib.Building](),
        Enchantments: set.MakeSet[Enchantment](),
        CatchmentProvider: catchmentProvider,
        CityServices: cityServices,
        ReignProvider: reignProvider,
        BuildingInfo: buildingInfo,
        ProducingBuilding: buildinglib.BuildingHousing,
        ProducingUnit: units.UnitNone,
    }

    return &city
}

func (city *City) GetPlanePoint() data.PlanePoint {
    return data.PlanePoint{
        Plane: city.Plane,
        X: city.X,
        Y: city.Y,
    }
}

func (city *City) String() string {
    return fmt.Sprintf("%v of %v", city.GetSize(), city.Name)
}

func (city *City) GetX() int {
    return city.X
}

func (city *City) GetY() int {
    return city.Y
}

func (city *City) GetBanner() data.BannerType {
    return city.ReignProvider.GetBanner()
}

func (city *City) GetOutpostHouses() int {
    // every 100 population is 1 house
    return city.Population / 100
}

func (city *City) AddBuilding(building buildinglib.Building){
    city.Buildings.Insert(building)
}

func (city *City) RemoveBuilding(building buildinglib.Building){
    city.Buildings.Remove(building)
}

func (city *City) HasSummoningCircle() bool {
    return city.Buildings.Contains(buildinglib.BuildingSummoningCircle)
}

func (city *City) HasFortress() bool {
    return city.Buildings.Contains(buildinglib.BuildingFortress)
}

func (city *City) ProducingString() string {
    if city.ProducingBuilding != buildinglib.BuildingNone {
        return city.BuildingInfo.Name(city.ProducingBuilding)
    }

    if !city.ProducingUnit.Equals(units.UnitNone) {
        return city.ProducingUnit.Name
    }

    return ""
}

// distance to a tile from where the city is
func (city *City) TileDistance(x int, y int) int {
    return city.CatchmentProvider.TileDistance(city.X, city.Y, x, y)
}

/* returns the set of buildings that could possibly be built by this city, taking terrain dependencies into account
 */
func (city *City) GetBuildableBuildings() *set.Set[buildinglib.Building] {
    out := buildinglib.RacialBuildings(city.Race)

    // remove all buildings that depend on being near a shore
    if !city.OnShore() {
        out.RemoveMany(buildinglib.BuildingShipYard, buildinglib.BuildingShipwrightsGuild, buildinglib.BuildingMaritimeGuild, buildinglib.BuildingMerchantsGuild)
    }

    hasForest := false
    minersGuildOk := false

    for _, tile := range city.GetCatchmentArea() {
        switch tile.Tile.TerrainType() {
            case terrain.Forest, terrain.NatureNode: hasForest = true
            case terrain.Mountain, terrain.Volcano, terrain.Hill, terrain.ChaosNode:
                minersGuildOk = true
        }
    }

    if !minersGuildOk {
        out.RemoveMany(buildinglib.BuildingMinersGuild)
    }

    if !hasForest {
        out.RemoveMany(buildinglib.BuildingSawmill)
    }

    return out
}

/* return the buildings that can be built, based on what the city already has and what dependencies are met
 * concrete=true, don't include trade goods or housing
 */
func (city *City) ComputePossibleBuildings(concrete bool) *set.Set[buildinglib.Building] {
    possibleBuildings := set.NewSet[buildinglib.Building]()

    allowedBuildings := city.GetBuildableBuildings()

    for _, building := range buildinglib.Buildings() {
        if city.Buildings.Contains(building) {
            continue
        }

        if !allowedBuildings.Contains(building) {
            continue
        }

        canBuild := true
        for _, dependency := range city.BuildingInfo.Dependencies(building) {
            if !city.Buildings.Contains(dependency) {
                canBuild = false
                break
            }
        }

        if canBuild {
            possibleBuildings.Insert(building)
        }
    }

    if !concrete {
        possibleBuildings.Insert(buildinglib.BuildingTradeGoods)
        possibleBuildings.Insert(buildinglib.BuildingHousing)
    }

    return possibleBuildings
}

// Settlers may abandon a small town, but must leave a capital or
// the last remaining town of a banished wizard standing.
func (city *City) CanRecruitSettlers() bool {
    if city.Citizens() >= 2 { return true }
    if city.Outpost || city.HasFortress() { return false }
    if ruler, ok := city.ReignProvider.(interface{ GetCities() []*City }); ok {
        for _, other := range ruler.GetCities() {
            if city != other && !other.Outpost { return true }
        }
        return false
    }
    return true
}

func (city *City) ComputePossibleUnits() []units.Unit {
    var out []units.Unit
    for _, unit := range units.AllUnits {
        if unit.Race == data.RaceAll || unit.Race == city.Race {

            if unit.IsSettlers() && !city.CanRecruitSettlers() { continue }
            canBuild := true
            for _, building := range unit.RequiredBuildings {
                if !city.Buildings.Contains(building) {
                    canBuild = false
                    break
                }
            }

            if canBuild {
                out = append(out, unit)
            }
        }
    }

    return out
}

// pass in true to compute fame for capturing, and false to compute fame for razing/losing
func (city *City) FameForCaptureOrRaze(captured bool) int {
    if city.Outpost { return 0 }
    size := int(city.GetSize()) + 1
    if captured { return max(0, size - 2) }
    return -size
}

// true if the city is adjacent to a water tile
func (city *City) OnShore() bool {
    return city.CatchmentProvider.OnShore(city.X, city.Y)
}

func (city *City) ByRiver() bool {
    return city.CatchmentProvider.ByRiver(city.X, city.Y)
}

func (city *City) AddEnchantment(enchantment data.CityEnchantment, owner data.BannerType) {
    city.Enchantments.Insert(Enchantment{
        Enchantment: enchantment,
        Owner: owner,
    })
}

// Used when an enchantment removal is an explicit player action (e.g. disabling a specific enchantment from a city screen)
func (city *City) CancelEnchantment(enchantment data.CityEnchantment, owner data.BannerType) {
    city.Enchantments.Remove(Enchantment{
        Enchantment: enchantment,
        Owner: owner,
    })
}

// remove all enchantments owned by a specific wizard
func (city *City) RemoveAllEnchantmentsByOwner(owner data.BannerType) {
    for _, enchantment := range city.Enchantments.Values() {
        if enchantment.Owner == owner {
            city.Enchantments.Remove(enchantment)
        }
    }
}

// Used when an enchantment removal is caused by some mechanic (e.g. consecration spell).
func (city *City) RemoveEnchantments(enchantmentsToRemove ...data.CityEnchantment) {
    for _, enchantmentTypeToRemove := range enchantmentsToRemove {
        for _, enchantmentInstance := range city.Enchantments.Values() {
            if enchantmentInstance.Enchantment == enchantmentTypeToRemove {
                city.Enchantments.Remove(enchantmentInstance)
            }
        }
    }
}

// Returns true if the city has at least one of the enchantments from arguments
func (city *City) HasAnyOfEnchantments(enchantmentsToCheck ...data.CityEnchantment) bool {
    for _, enchantment := range city.Enchantments.Values() {
        for _, check := range enchantmentsToCheck {
            if enchantment.Enchantment == check {
                return true
            }
        }
    }

    return false
}

func (city *City) HasEnchantment(check data.CityEnchantment) bool {
    return city.HasAnyOfEnchantments(check)
}

func (city *City) GetEnchantmentsCastBy(banner data.BannerType) []Enchantment {
    var enchantments []Enchantment

    for _, enchantment := range city.Enchantments.Values() {
        if enchantment.Owner == banner {
            enchantments = append(enchantments, enchantment)
        }
    }

    return enchantments
}

func (city *City) HasWall() bool {
    return city.Buildings.Contains(buildinglib.BuildingCityWalls)
}

func (city *City) HasWallOfFire() bool {
    return city.HasEnchantment(data.CityEnchantmentWallOfFire)
}

func (city *City) HasWallOfDarkness() bool {
    return city.HasEnchantment(data.CityEnchantmentWallOfDarkness)
}

func (city *City) ProducingTurnsLeft() int {
    if city.ProducingBuilding != buildinglib.BuildingNone {
        switch city.ProducingBuilding {
            case buildinglib.BuildingHousing, buildinglib.BuildingTradeGoods: return 1
        }

        cost := city.BuildingInfo.ProductionCost(city.ProducingBuilding) - int(city.Production)
        if cost < 0 {
            cost = 0
        }

        return int(math.Ceil(float64(cost) / float64(city.WorkProductionRate())))
    }

    if !city.ProducingUnit.Equals(units.UnitNone) {
        cost := city.UnitProductionCost(&city.ProducingUnit) - int(city.Production)
        if cost < 0 {
            cost = 0
        }

        return int(math.Ceil(float64(cost) / float64(city.WorkProductionRate())))
    }

    return 0
}

func (city *City) GetSize() CitySize {
    if city.Population < 5000 {
        return CitySizeHamlet
    }

    if city.Population < 9000 {
        return CitySizeVillage
    }

    if city.Population < 13000 {
        return CitySizeTown
    }

    if city.Population < 17000 {
        return CitySizeCity
    }

    return CitySizeCapital
}

func (city *City) Citizens() int {
    return city.Population / 1000
}

func (city *City) NonRebels() int {
    return city.Citizens() - city.Rebels
}

func (city *City) ResetCitizens() {
    city.UpdateUnrest()
}

func (city *City) ConvertWorkerToFarmer() bool {
    if city.Workers > 0 {
        city.Workers -= 1
        city.Farmers += 1
        return true
    }

    return false
}

// Minimum farmers are assigned before economic difficulty modifiers.
func (city *City) ComputeSubsistenceFarmers() int {
    missing := city.Citizens() - city.flatFood()
    if missing <= 0 { return 0 }
    capacity := city.BaseFoodLevel()
    for i := 1; i < city.NonRebels(); i++ {
        if city.crop(i, capacity) >= missing { return i }
    }
    return max(0, city.NonRebels())
}

func (city *City) PowerCitizens() int {
    citizenPower := float64(0)
    if city.Race == data.RaceDraconian || city.Race == data.RaceHighElf || city.Race == data.RaceBeastmen {
        citizenPower = 0.5
    } else if city.Race == data.RaceDarkElf {
        citizenPower = 1
    }
    return int(citizenPower * float64(city.Citizens()))
}

// Bonuses and sharing are rounded independently for each deposit.
func (city *City) mineralYield(value int, shared bool) int {
    if city.Race == data.RaceDwarf {
        value *= 2
    }
    if city.Buildings.Contains(buildinglib.BuildingMinersGuild) {
        value += value / 2
    }
    if shared {
        value /= 2
    }
    return value
}

func (city *City) PowerMinerals() int {
    power := 0
    for _, tile := range city.GetCatchmentArea() {
        power += city.mineralYield(tile.GetBonus().PowerBonus(), tile.IsShared)
    }
    return power
}

func (city *City) PowerFortress() int {
    if !city.Buildings.Contains(buildinglib.BuildingFortress) {
        return 0
    }

    power := city.ReignProvider.TotalBooks()
    if city.Plane == data.PlaneMyrror {
        power += 5
    }

    return power
}

func (city *City) PowerAlchemistsGuild() int {
    if !city.Buildings.Contains(buildinglib.BuildingAlchemistsGuild) {
        return 0
    }

    return 3
}

func (city *City) PowerWizardsGuild() int {
    if !city.Buildings.Contains(buildinglib.BuildingWizardsGuild) {
        return 0
    }

    return -3

}

// In 1.31 Evil Presence affects unrest, but the city's actual religious
// income still reaches the wizard. Round only after adding Dark Rituals.
func (city *City) templePower(building buildinglib.Building, base float64) float64 {
    if !city.Buildings.Contains(building) {
        return 0
    }
    if city.ReignProvider.HasDivinePower() || city.ReignProvider.HasInfernalPower() {
        return base * 1.5
    }
    return base
}

func (city *City) PowerShrine() float64 {
    return city.templePower(buildinglib.BuildingShrine, 1)
}

func (city *City) PowerTemple() float64 {
    return city.templePower(buildinglib.BuildingTemple, 2)
}

func (city *City) PowerParthenon() float64 {
    return city.templePower(buildinglib.BuildingParthenon, 3)
}

func (city *City) PowerCathedral() float64 {
    return city.templePower(buildinglib.BuildingCathedral, 4)
}

func (city *City) religiousPower() float64 {
    return city.PowerShrine() + city.PowerTemple() + city.PowerParthenon() + city.PowerCathedral()
}

func (city *City) PowerDarkRituals() float64 {
    if city.HasEnchantment(data.CityEnchantmentDarkRituals) {
        return city.religiousPower()
    }
    return 0
}

func (city *City) PowerMoonChange() int {
    return city.moonChange(int(city.religiousPower() + city.PowerDarkRituals()))
}

func (city *City) moonChange(power int) int {
    if power == 0 {
        return 0
    }
    switch city.PowerMoonBonus() {
        case 2: return power
        case 0.5: return -(power / 2)
    }
    return 0
}

func (city *City) PowerMoonBonus() float64 {
    moonBonus := 1.0

    if city.CityServices.GoodMoonActive() {
        if city.ReignProvider.HasLifeBooks() {
            moonBonus *= 2
        }
        if city.ReignProvider.HasDeathBooks() {
            moonBonus /= 2
        }
    }

    if city.CityServices.BadMoonActive() {
        if city.ReignProvider.HasLifeBooks() {
            moonBonus /= 2
        }
        if city.ReignProvider.HasDeathBooks() {
            moonBonus *= 2
        }
    }

    return float64(moonBonus)
}

/* power production from buildings and citizens
 */
func (city *City) PowerSuppressed() bool {
    if city.Citizens() == 0 || city.GetBanner() == data.BannerBrown {
        return true
    }
    events, ok := city.CityServices.(interface { ManaShortActive() bool })
    return ok && events.ManaShortActive()
}

func (city *City) economy() data.EconomicModifiers {
    if ruler, ok := city.ReignProvider.(interface{ Economy() data.EconomicModifiers }); ok {
        return ruler.Economy()
    }
    return data.DifficultyIntro.Economy(true, false)
}

func (city *City) ComputePower() int {
    if city.PowerSuppressed() {
        return 0
    }
    power := city.PowerFortress()
    power += city.PowerAlchemistsGuild()
    power += city.PowerWizardsGuild()
    power += city.PowerCitizens()
    power += city.PowerMinerals()

    religious := int(city.religiousPower() + city.PowerDarkRituals())
    power += religious
    moon := city.moonChange(religious)
    return city.economy().Production(max(0, power + min(0, moon)) + max(0, moon))
}

func (city *City) UpdateUnrest() {
    // Rebels may displace even subsistence farmers. If the garrison returns,
    // restore the farmers needed for food before assigning spare workers.
    city.Rebels = city.ComputeUnrest()
    city.Farmers = min(city.NonRebels(), max(city.Farmers, city.ComputeSubsistenceFarmers()))
    city.Workers = city.NonRebels() - city.Farmers
}

// https://masterofmagic.fandom.com/wiki/Town#Unrest_Reduction
var racialUnrest = func() map[data.Race]map[data.Race]float64 {
    unrest := make(map[data.Race]map[data.Race]float64)

    set := func (race1 data.Race, race2 data.Race, value float64) {
        if _, ok := unrest[race1]; !ok {
            unrest[race1] = make(map[data.Race]float64)
        }
        unrest[race1][race2] = value

        if _, ok := unrest[race2]; !ok {
            unrest[race2] = make(map[data.Race]float64)
        }
        unrest[race2][race1] = value
    }

    set(data.RaceBarbarian, data.RaceBarbarian, 0)
    set(data.RaceBarbarian, data.RaceBeastmen, 0.1)
    set(data.RaceBarbarian, data.RaceDarkElf, 0.1)
    set(data.RaceBarbarian, data.RaceDraconian, 0.1)
    set(data.RaceBarbarian, data.RaceDwarf, 0.1)
    set(data.RaceBarbarian, data.RaceGnoll, 0.1)
    set(data.RaceBarbarian, data.RaceHalfling, 0.1)
    set(data.RaceBarbarian, data.RaceHighElf, 0.1)
    set(data.RaceBarbarian, data.RaceHighMen, 0.1)
    set(data.RaceBarbarian, data.RaceKlackon, 0.2)
    set(data.RaceBarbarian, data.RaceLizard, 0.1)
    set(data.RaceBarbarian, data.RaceNomad, 0)
    set(data.RaceBarbarian, data.RaceOrc, 0)
    set(data.RaceBarbarian, data.RaceTroll, 0.1)

    set(data.RaceBeastmen, data.RaceBeastmen, 0)
    set(data.RaceBeastmen, data.RaceDarkElf, 0.2)
    set(data.RaceBeastmen, data.RaceDraconian, 0.2)
    set(data.RaceBeastmen, data.RaceDwarf, 0.2)
    set(data.RaceBeastmen, data.RaceGnoll, 0)
    set(data.RaceBeastmen, data.RaceHalfling, 0.1)
    set(data.RaceBeastmen, data.RaceHighElf, 0.2)
    set(data.RaceBeastmen, data.RaceHighMen, 0.1)
    set(data.RaceBeastmen, data.RaceKlackon, 0.2)
    set(data.RaceBeastmen, data.RaceLizard, 0.1)
    set(data.RaceBeastmen, data.RaceNomad, 0.1)
    set(data.RaceBeastmen, data.RaceOrc, 0.1)
    set(data.RaceBeastmen, data.RaceTroll, 0.2)

    set(data.RaceDarkElf, data.RaceDarkElf, 0)
    set(data.RaceDarkElf, data.RaceDraconian, 0.2)
    set(data.RaceDarkElf, data.RaceDwarf, 0.3)
    set(data.RaceDarkElf, data.RaceGnoll, 0.2)
    set(data.RaceDarkElf, data.RaceHalfling, 0.2)
    set(data.RaceDarkElf, data.RaceHighElf, 0.4)
    set(data.RaceDarkElf, data.RaceHighMen, 0.2)
    set(data.RaceDarkElf, data.RaceKlackon, 0.2)
    set(data.RaceDarkElf, data.RaceLizard, 0.2)
    set(data.RaceDarkElf, data.RaceNomad, 0.2)
    set(data.RaceDarkElf, data.RaceOrc, 0.2)
    set(data.RaceDarkElf, data.RaceTroll, 0.3)

    set(data.RaceDraconian, data.RaceDraconian, 0)
    set(data.RaceDraconian, data.RaceDwarf, 0.2)
    set(data.RaceDraconian, data.RaceGnoll, 0.1)
    set(data.RaceDraconian, data.RaceHalfling, 0.1)
    set(data.RaceDraconian, data.RaceHighElf, 0.1)
    set(data.RaceDraconian, data.RaceHighMen, 0.1)
    set(data.RaceDraconian, data.RaceKlackon, 0.2)
    set(data.RaceDraconian, data.RaceLizard, 0.1)
    set(data.RaceDraconian, data.RaceNomad, 0.1)
    set(data.RaceDraconian, data.RaceOrc, 0.1)
    set(data.RaceDraconian, data.RaceTroll, 0.2)

    set(data.RaceDwarf, data.RaceDwarf, 0)
    set(data.RaceDwarf, data.RaceGnoll, 0.1)
    set(data.RaceDwarf, data.RaceHalfling, 0)
    set(data.RaceDwarf, data.RaceHighElf, 0.3)
    set(data.RaceDwarf, data.RaceHighMen, 0)
    set(data.RaceDwarf, data.RaceKlackon, 0.2)
    set(data.RaceDwarf, data.RaceLizard, 0.1)
    set(data.RaceDwarf, data.RaceNomad, 0)
    set(data.RaceDwarf, data.RaceOrc, 0.3)
    set(data.RaceDwarf, data.RaceTroll, 0.4)

    set(data.RaceGnoll, data.RaceGnoll, 0)
    set(data.RaceGnoll, data.RaceHalfling, 0)
    set(data.RaceGnoll, data.RaceHighElf, 0.1)
    set(data.RaceGnoll, data.RaceHighMen, 0.1)
    set(data.RaceGnoll, data.RaceKlackon, 0.2)
    set(data.RaceGnoll, data.RaceLizard, 0.1)
    set(data.RaceGnoll, data.RaceNomad, 0.1)
    set(data.RaceGnoll, data.RaceOrc, 0)
    set(data.RaceGnoll, data.RaceTroll, 0)

    set(data.RaceHalfling, data.RaceHalfling, 0)
    set(data.RaceHalfling, data.RaceHighElf, 0)
    set(data.RaceHalfling, data.RaceHighMen, 0)
    set(data.RaceHalfling, data.RaceKlackon, 0.2)
    set(data.RaceHalfling, data.RaceLizard, 0)
    set(data.RaceHalfling, data.RaceNomad, 0)
    set(data.RaceHalfling, data.RaceOrc, 0)
    set(data.RaceHalfling, data.RaceTroll, 0)

    set(data.RaceHighElf, data.RaceHighElf, 0)
    set(data.RaceHighElf, data.RaceHighMen, 0)
    set(data.RaceHighElf, data.RaceKlackon, 0.2)
    set(data.RaceHighElf, data.RaceLizard, 0.1)
    set(data.RaceHighElf, data.RaceNomad, 0)
    set(data.RaceHighElf, data.RaceOrc, 0.2)
    set(data.RaceHighElf, data.RaceTroll, 0.3)

    set(data.RaceHighMen, data.RaceHighMen, 0)
    set(data.RaceHighMen, data.RaceKlackon, 0.2)
    set(data.RaceHighMen, data.RaceLizard, 0.1)
    set(data.RaceHighMen, data.RaceNomad, 0)
    set(data.RaceHighMen, data.RaceOrc, 0)
    set(data.RaceHighMen, data.RaceTroll, 0.1)

    set(data.RaceKlackon, data.RaceKlackon, -0.2)
    set(data.RaceKlackon, data.RaceLizard, 0.2)
    set(data.RaceKlackon, data.RaceNomad, 0.2)
    set(data.RaceKlackon, data.RaceOrc, 0.2)
    set(data.RaceKlackon, data.RaceTroll, 0.2)

    set(data.RaceLizard, data.RaceLizard, 0)
    set(data.RaceLizard, data.RaceNomad, 0.1)
    set(data.RaceLizard, data.RaceOrc, 0.1)
    set(data.RaceLizard, data.RaceTroll, 0.1)

    set(data.RaceNomad, data.RaceNomad, 0)
    set(data.RaceNomad, data.RaceOrc, 0)
    set(data.RaceNomad, data.RaceTroll, 0.1)

    set(data.RaceOrc, data.RaceOrc, 0)
    set(data.RaceOrc, data.RaceTroll, 0)

    set(data.RaceTroll, data.RaceTroll, 0)

    return unrest
}()

func (city *City) InteracialUnrest() float64 {
    return racialUnrest[city.Race][city.ReignProvider.GetRulingRace()]
}

func (city *City) GetGarrison() []units.StackUnit {
    return city.ReignProvider.GetUnits(city.X, city.Y, city.Plane)
}

// Classic 1.31 City_Rebel_Count truncates each source independently.
// Half a bonus from religion and one guard never combine into a reduction.
func (city *City) ComputeUnrest() int {
    if city.HasEnchantment(data.CityEnchantmentStreamOfLife) {
        return 0
    }

    owner := city.ReignProvider
    percent := int(math.Round(100 * city.InteracialUnrest()))
    for halves, taxUnrest := range [...]int{0, 10, 20, 30, 45, 60, 75} {
        if owner.GetTaxRate().Equals(fraction.Make(halves, 2)) {
            percent += taxUnrest
            break
        }
    }
    if city.HasEnchantment(data.CityEnchantmentFamine) {
        percent += 25
    }
    rebels := city.Citizens() * percent / 100

    pacified := 0
    if !city.HasEnchantment(data.CityEnchantmentEvilPresence) || owner.HasDeathBooks() {
        for _, building := range [...]buildinglib.Building{
            buildinglib.BuildingShrine, buildinglib.BuildingTemple,
            buildinglib.BuildingParthenon, buildinglib.BuildingCathedral,
        } {
            if city.Buildings.Contains(building) {
                pacified++
            }
        }
        if owner.HasDivinePower() || owner.HasInfernalPower() {
            pacified += pacified / 2
        }
    }
    if city.Buildings.Contains(buildinglib.BuildingOracle) {
        pacified += 2
    }
    if city.Buildings.Contains(buildinglib.BuildingAnimistsGuild) {
        pacified++
    }

    // 1.31 overwrites the building subtotal. Armageddon takes precedence
    // regardless of the number of casters or map iteration order.
    for banner, globals := range city.CityServices.GetAllGlobalEnchantments() {
        if banner == owner.GetBanner() {
            continue
        }
        if globals.Contains(data.EnchantmentArmageddon) {
            pacified = -2
            break
        }
        if globals.Contains(data.EnchantmentGreatWasting) {
            pacified = -1
        }
    }
    if city.HasEnchantment(data.CityEnchantmentCursedLands) {
        rebels++
    }
    if city.HasEnchantment(data.CityEnchantmentPestilence) {
        rebels += 2
    }
    if city.HasEnchantment(data.CityEnchantmentDarkRituals) {
        rebels++
    }
    if city.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
        pacified += 2
    }
    if owner.GetGlobalEnchantments().Contains(data.EnchantmentJustCause) {
        pacified++
    }

    guards := 0
    for _, unit := range city.GetGarrison() {
        // The DOS type check counts heroes and normal units even after
        // Chaos Channels or reanimation changes their current race.
        if unit.GetRawUnit().Race != data.RaceFantastic {
            guards++
        }
    }

    return min(city.Citizens(), max(0, rebels - pacified - min(4, guards / 2)))
}

// true if the spell should be dispelled during casting
func (city *City) CheckDispel(spell spellbook.Spell) bool {
    switch spell.Name {
        case "Chaos Rift", "Call the Void", "Raise Volcano", "Corruption":
            if city.HasAnyOfEnchantments(data.CityEnchantmentConsecration, data.CityEnchantmentChaosWard) {
                return true
            }

            return city.CheckDispelNightshade(spell)
        case "Cursed Lands", "Famine", "Evil Presence", "Pestilence":
            if city.HasAnyOfEnchantments(data.CityEnchantmentConsecration, data.CityEnchantmentDeathWard) {
                return true
            }
            return city.CheckDispelNightshade(spell)
        case "Ice Storm", "Stasis", "Fire Storm", "Black Wind":
            return city.CheckDispelNightshade(spell)
    }

    return false
}

func (city *City) CheckDispelNightshade(spell spellbook.Spell) bool {
    tiles := city.EffectiveNightshade()
    if tiles == 0 {
        return false
    }

    nightshadeStrength := 100 * tiles

    dispelChance := 1000 * nightshadeStrength / (nightshadeStrength + spell.Cost(true))
    return rand.N(1000) < dispelChance
}

// returns the number of nightshade tiles that contribute to the city dispelling enemy wizards spells
func (city *City) EffectiveNightshade() int {
    if city.Buildings.Contains(buildinglib.BuildingShrine) || city.Buildings.Contains(buildinglib.BuildingSagesGuild) {
        catchment := city.GetCatchmentArea()
        count := 0
        for _, tile := range catchment {
            // if the tile is corrupted there will be no nightshade bonus on it
            if tile.GetBonus() == data.BonusNightshade {
                count += 1
            }
        }

        return count
    }

    // if no shrine or sages guild, then there is no effective nightshade
    return 0
}

/* returns the maximum number of citizens. population is citizens * 1000
 */
func (city *City) MaximumCitySize() int {
    return min(MAX_CITY_CITIZENS, city.foodCapacity())
}

func (city *City) ResearchProduction() int {
    if city.Outpost { return 0 }
    research := 0

    for _, building := range city.Buildings.Values() {
        research += city.BuildingInfo.ResearchProduction(building)
    }

    return research * city.economy().Research / 100
}

/* amount of food needed to feed the citizens
 */
func (city *City) RequiredFood() int {
    return city.Citizens()
}

func (city *City) SurplusFood() int {
    return city.FoodProductionRate() - city.RequiredFood()
}

func (city *City) GetCatchmentArea() map[image.Point]maplib.FullTile {
    return city.CatchmentProvider.GetCatchmentArea(city.X, city.Y)
}

/* compute amount of available food on tiles in catchment area
 */
func (city *City) BaseFoodLevel() int {
    // Keep quarter points through shared tiles and Gaia's Blessing.
    quarters := 0
    for _, tile := range city.GetCatchmentArea() {
        value := int(tile.FoodBonus().ToFloat()*4)
        if tile.IsShared { value /= 2 }
        quarters += value
    }
    if city.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
        quarters = quarters * 3 / 2
    }
    return quarters / 4
}

func (city *City) ComputeWildGame() int {
    total := 0
    for _, tile := range city.GetCatchmentArea() {
        food := tile.GetBonus().FoodBonus()
        if tile.IsShared { food /= 2 }
        total += food
    }
    return total
}

func (city *City) flatFood() int {
    bonus := city.ComputeWildGame()
    if city.Buildings.Contains(buildinglib.BuildingGranary) { bonus += 2 }
    if city.Buildings.Contains(buildinglib.BuildingFarmersMarket) { bonus += 3 }
    return bonus
}

func (city *City) foodCapacity() int {
    capacity := city.BaseFoodLevel()
    if city.HasEnchantment(data.CityEnchantmentFamine) { capacity /= 2 }
    return capacity + city.flatFood()
}

func (city *City) FarmerFoodProduction(farmers int) int {
    if city.Race == data.RaceHalfling { return 3 * farmers }
    return 2 * farmers
}

func (city *City) crop(farmers, capacity int) int {
    food := city.FarmerFoodProduction(farmers)
    if city.Buildings.Contains(buildinglib.BuildingAnimistsGuild) { food = 3 * farmers }
    if city.Buildings.Contains(buildinglib.BuildingForestersGuild) { food += 2 }
    if city.HasEnchantment(data.CityEnchantmentFamine) { food /= 2 }
    if food > capacity { food = capacity + (food-capacity)/2 }
    return food
}

func (city *City) FoodProductionRate() int {
    if city.Outpost { return 0 }
    return city.economy().Production(city.crop(city.Farmers, city.BaseFoodLevel()) + city.flatFood())
}

func (city *City) ComputeUpkeep() int {
    if city.Outpost { return 0 }
    costs := 0

    for _, building := range city.Buildings.Values() {
        costs += city.BuildingInfo.UpkeepCost(building)
    }

    return city.economy().Upkeep(costs)
}

func (city *City) GoldTaxation() int {
    tax := int(float64(city.NonRebels()) * city.ReignProvider.GetTaxRate().ToFloat())
    if city.GetBanner() == data.BannerBrown { tax = city.NonRebels() }
    if city.Race == data.RaceDwarf { tax *= 2 }
    return tax
}

func (city *City) GoldTradeGoods() int {
    if city.ProducingBuilding == buildinglib.BuildingTradeGoods {
        return city.baseWorkProduction() / 2
    }

    return 0
}

func (city *City) GoldMinerals() int {
    total := 0
    for _, tile := range city.GetCatchmentArea() {
        total += city.mineralYield(tile.GetBonus().GoldBonus(), tile.IsShared)
    }
    return total
}

// return the percent of foreign trade bonus
//   population of other city * 0.5% if same race
//   population of other city * 1% if different
func (city *City) ComputeForeignTrade() float64 {
    connected := city.CityServices.FindRoadConnectedCities(city)
    percent := float64(0)

    for _, other := range connected {
        if other.Race == city.Race {
            percent += float64(other.Citizens() / 2)
        } else {
            percent += float64(other.Citizens()) * 1
        }
    }

    return percent
}

// return the bonus gold percent, capped at citizens*3
func (city *City) ComputeTotalBonusPercent() float64 {
    percent := city.ComputeForeignTrade()
    if city.Race == data.RaceNomad {
        percent += 50
    }

    percent += float64(city.CatchmentProvider.GetGoldBonus(city.X, city.Y))

    return min(percent, float64(city.Citizens() * 3))
}

// gold from cities connected via roads, ocean, and river
func (city *City) GoldBonus(percent float64) int {
    return int(float64(city.GoldTaxation() + city.GoldMinerals()) * percent / 100)
}

func (city *City) GoldMarketplace() int {
    if city.Buildings.Contains(buildinglib.BuildingMarketplace) {
        return (city.GoldTaxation() + city.GoldMinerals()) / 2
    }

    return 0
}

func (city *City) GoldBank() int {
    if city.Buildings.Contains(buildinglib.BuildingBank) {
        return (city.GoldTaxation() + city.GoldMinerals()) / 2
    }

    return 0
}

func (city *City) GoldMerchantsGuild() int {
    if city.Buildings.Contains(buildinglib.BuildingMerchantsGuild) {
        return city.GoldTaxation() + city.GoldMinerals()
    }

    return 0
}

func (city *City) GoldProsperity() int {
    if city.HasEnchantment(data.CityEnchantmentProsperity) {
        return city.GoldTaxation() + city.GoldMinerals()
    }

    return 0
}

func (city *City) GoldIncome() int {
    if city.Outpost { return 0 }

    // Trade is capped independently. Round the sum of all percentages
    // once, then add production converted through Trade Goods.
    percent := 100 + int(city.ComputeTotalBonusPercent())
    if city.Buildings.Contains(buildinglib.BuildingMarketplace) { percent += 50 }
    if city.Buildings.Contains(buildinglib.BuildingBank) { percent += 50 }
    if city.Buildings.Contains(buildinglib.BuildingMerchantsGuild) { percent += 100 }
    if city.HasEnchantment(data.CityEnchantmentProsperity) { percent += 100 }

    income := (city.GoldTaxation() + city.GoldMinerals()) * percent / 100
    return city.economy().Production(min(255, income + city.GoldTradeGoods()))
}

func (city *City) GoldSurplus() int {
    return city.GoldIncome() - city.ComputeUpkeep()
}

func (city *City) ProductionWorkers() float32 {
    workerRate := 2

    switch city.Race {
        case data.RaceBarbarian: workerRate = 2
        case data.RaceGnoll: workerRate = 2
        case data.RaceHalfling: workerRate = 2
        case data.RaceHighElf: workerRate = 2
        case data.RaceHighMen: workerRate = 2
        case data.RaceKlackon: workerRate = 3
        case data.RaceLizard: workerRate = 2
        case data.RaceNomad: workerRate = 2
        case data.RaceOrc: workerRate = 2
        case data.RaceBeastmen: workerRate = 2
        case data.RaceDarkElf: workerRate = 2
        case data.RaceDraconian: workerRate = 2
        case data.RaceDwarf: workerRate = 3
        case data.RaceTroll: workerRate = 2
    }

    return float32(workerRate * city.Workers)
}

func (city *City) ProductionFarmers() float32 {
    return float32(math.Ceil(0.5 * float64(city.Farmers)))
}

func (city *City) productionBuildingBonus(building buildinglib.Building, percent float32) float32 {
    if city.Buildings.Contains(building) {
        return percent * (city.ProductionWorkers() + city.ProductionFarmers())
    }

    return 0
}

func (city *City) ProductionMinersGuild() float32 {
    return city.productionBuildingBonus(buildinglib.BuildingMinersGuild, 0.5)
}

func (city *City) ProductionSawmill() float32 {
    return city.productionBuildingBonus(buildinglib.BuildingSawmill, 0.25)
}

func (city *City) ProductionForestersGuild() float32 {
    return city.productionBuildingBonus(buildinglib.BuildingForestersGuild, 0.25)
}

func (city *City) ProductionMechaniciansGuild() float32 {
    return city.productionBuildingBonus(buildinglib.BuildingMechaniciansGuild, 0.5)
}

func (city *City) terrainPercent() int {
    percent := 0
    gaia := city.HasEnchantment(data.CityEnchantmentGaiasBlessing)
    for _, tile := range city.GetCatchmentArea() {
        value := tile.ProductionBonus(gaia)
        if tile.IsShared { value /= 2 }
        percent += value
    }
    return percent
}

func (city *City) ProductionTerrain() float32 {
    return float32(city.terrainPercent()) * (city.ProductionWorkers() + city.ProductionFarmers()) / 100
}

func (city *City) ProductionInspirations() float32 {
    if city.HasEnchantment(data.CityEnchantmentInspirations) {
        return city.ProductionWorkers() + city.ProductionFarmers()
    }

    return 0
}

func (city *City) WorkProductionRate() float32 {
    return float32(city.economy().Production(city.baseWorkProduction()))
}

func (city *City) ProductionBeforeCurse() int {
    if city.Outpost { return 0 }
    base := int(city.ProductionWorkers() + city.ProductionFarmers())
    percent := 100 + city.terrainPercent()
    if city.Buildings.Contains(buildinglib.BuildingSawmill) { percent += 25 }
    if city.Buildings.Contains(buildinglib.BuildingForestersGuild) { percent += 25 }
    if city.Buildings.Contains(buildinglib.BuildingMinersGuild) { percent += 50 }
    if city.Buildings.Contains(buildinglib.BuildingMechaniciansGuild) { percent += 50 }
    if city.HasEnchantment(data.CityEnchantmentInspirations) { percent += 100 }
    return base * percent / 100
}

func (city *City) baseWorkProduction() int {
    result := city.ProductionBeforeCurse()
    if city.HasEnchantment(data.CityEnchantmentCursedLands) {
        result = (result + 1) / 2
    }
    return result
}

func (city *City) UnitProductionCost(unit *units.Unit) int {

    if !unit.ProductionCostReduction {
        return unit.ProductionCost
    }

    reduction := 0
    miners := city.Buildings.Contains(buildinglib.BuildingMinersGuild)
    for _, tile := range city.GetCatchmentArea() {
        value := tile.GetBonus().UnitReductionBonus()
        if city.Race == data.RaceDwarf { value *= 2 }
        if miners { value *= 2 }
        if tile.IsShared { value /= 2 }
        reduction += value
    }
    return unit.ProductionCost * max(50, 100-reduction) / 100
}

// StartingExperience is shared by the actual production event and its preview.
// Warlord and Crusade affect rank when the new unit evaluates this experience.
func (city *City) StartingExperience() int {
    switch {
        case city.HasEnchantment(data.CityEnchantmentAltarOfBattle): return 120
        case city.Buildings.Contains(buildinglib.BuildingWarCollege): return 60
        case city.Buildings.Contains(buildinglib.BuildingFightersGuild): return 20
    }
    return 0
}

// if the city contains an alchemist's guild then new units get one of the following bonuses
//  * magic weapon
//  * mythril weapon (if mythril ore in catchment area)
//  * adamantium weapon (if adamantium ore in catchment area)
func (city *City) GetWeaponBonus() data.WeaponBonus {
    hasMythril := false
    hasAdamantium := false

    if city.Buildings.Contains(buildinglib.BuildingAlchemistsGuild) {
        catchment := city.GetCatchmentArea()

        for _, tile := range catchment {
            if tile.GetBonus() == data.BonusMithrilOre {
                hasMythril = true
            }

            if tile.GetBonus() == data.BonusAdamantiumOre {
                hasAdamantium = true
            }
        }

        if hasAdamantium {
            return data.WeaponAdamantium
        } else if hasMythril {
            return data.WeaponMythril
        } else {
            return data.WeaponMagic
        }
    }

    if city.ReignProvider.HasAlchemy() {
        return data.WeaponMagic
    }
    return data.WeaponNone
}

// true if the unit can enter the city (e.g. not blocked by a ward)
func (city *City) CanEnter(unit units.StackUnit) bool {
    if city.IsProtectedAgainst(unit.GetRealm()) {
        return false
    }

    return true
}

// true if this city has a spell ward against the given magic
func (city *City) IsProtectedAgainst(magic data.MagicType) bool {
    switch magic {
        case data.NatureMagic: return city.HasEnchantment(data.CityEnchantmentNatureWard)
        case data.SorceryMagic: return city.HasEnchantment(data.CityEnchantmentSorceryWard)
        case data.LifeMagic: return city.HasEnchantment(data.CityEnchantmentLifeWard)
        case data.ChaosMagic: return city.HasEnchantment(data.CityEnchantmentChaosWard)
        case data.DeathMagic: return city.HasEnchantment(data.CityEnchantmentDeathWard)
    }

    return false
}

func (city *City) CanTarget(spell spellbook.Spell) bool {
    return !city.IsProtectedAgainst(spell.Magic)
}

// Gaia heals the entire five-by-five square, including its four corners.
func (city *City) restoreLand(world *maplib.Map, roll func(int) int) {
    for dx := -2; dx <= 2; dx++ {
        x := world.WrapX(city.X + dx)
        for y := max(0, city.Y-2); y <= min(world.Height()-1, city.Y+2); y++ {
            tile := world.GetTile(x, y)
            kind := tile.Tile.TerrainType()
            if kind == terrain.Desert && roll(100) < 10 {
                world.Map.SetTerrainAt(x, y, terrain.Grass, world.Data, world.Plane)
            }
            if kind == terrain.Volcano && roll(100) < 10 {
                // Healing creates hills without the mineral roll of a natural eruption.
                delete(world.ExtraMap[image.Pt(x, y)], maplib.ExtraKindVolcano)
                world.Map.SetTerrainAt(x, y, terrain.Hill, world.Data, world.Plane)
            }
            if world.HasCorruption(x, y) && roll(100) < 20 {
                world.RemoveCorruption(x, y)
            }
        }
    }
}

func (city *City) DoNextTurn(mapObject *maplib.Map) []CityEvent {
    // FIXME: heal all units if StreamOfLife active
    var cityEvents []CityEvent
    if city.Outpost {
        event := city.GrowOutpost()
        if event != nil {
            cityEvents = append(cityEvents, event)
        }
    } else {

        city.SoldBuilding = false

        oldPopulation := city.Population
        city.advancePopulation()

        if city.HasEnchantment(data.CityEnchantmentPestilence) {
            if city.Citizens() >= 11 || city.Citizens() > (rand.IntN(10) + 1) {
                city.Population -= 1000
            }
        }

        if city.CityServices.PlagueActive(city) {
            // plague cannot reduce population below 2000
            if city.Citizens() >= 3 {
                city.Population -= 1000
            }
        }

        if math.Abs(float64(city.Population/1000 - oldPopulation/1000)) > 0 {
            cityEvents = append(cityEvents, &CityEventPopulationGrowth{Size: city.Citizens() - oldPopulation/1000, Grow: city.Population > oldPopulation})
        }

        buildingCost := city.BuildingInfo.ProductionCost(city.ProducingBuilding)

        if buildingCost != 0 || !city.ProducingUnit.Equals(units.UnitNone) {
            work := city.WorkProductionRate()
            if buildingCost != 0 && city.GetBanner() == data.BannerBrown {
                work = float32(int(work) / 2)
            }
            city.Production += work

            if buildingCost != 0 {
                if city.Production >= float32(buildingCost) {
                    city.Buildings.Insert(city.ProducingBuilding)
                    cityEvents = append(cityEvents, &CityEventNewBuilding{Building: city.ProducingBuilding})

                    city.Production = 0
                    city.ProducingBuilding = buildinglib.BuildingHousing
                }
            } else if city.ProducingUnit.IsSettlers() && !city.CanRecruitSettlers() {
                // Population can change after the order was placed. Keep
                // accumulated production and return to housing.
                city.ProducingBuilding = buildinglib.BuildingHousing
                city.ProducingUnit = units.UnitNone
                cityEvents = append(cityEvents, &CityEventSettlersBlocked{})
            } else if !city.ProducingUnit.Equals(units.UnitNone) && city.Production >= float32(city.UnitProductionCost(&city.ProducingUnit)) {
                cityEvents = append(cityEvents, &CityEventNewUnit{Unit: city.ProducingUnit, WeaponBonus: city.GetWeaponBonus(), Experience: city.StartingExperience()})
                city.Production = 0

                if city.ProducingUnit.IsSettlers() {
                    city.Population -= 1000
                }
            }
        }

        if city.Population < 1000 {
            cityEvents = append(cityEvents, &CityEventCityAbandoned{})
        }
    }

    if city.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
        city.restoreLand(mapObject, rand.IntN)
    }

    if city.HasEnchantment(data.CityEnchantmentConsecration) {
        // At the beginning of each turn, all tiles in a 5x5 square (minus corners) around any city with Consecration should lose corruption
        for point, _ := range city.GetCatchmentArea() {
            mapObject.RemoveCorruption(point.X, point.Y)
        }
    }

    city.MaybeDispelNightshade()

    // update minimum farmers
    city.ResetCitizens()

    return cityEvents
}

func (city *City) MaybeDispelNightshade() {
    if city.EffectiveNightshade() > 0 {

        var toRemove []Enchantment
        for _, enchantment := range city.Enchantments.Values() {
            // if this is an enemy enchantment then attempt to dispel it
            if enchantment.Owner != city.ReignProvider.GetBanner() {
                spell := city.CityServices.GetSpellByName(enchantment.Enchantment.SpellName())
                if city.CheckDispelNightshade(spell) {
                    toRemove = append(toRemove, enchantment)
                }
            }
        }

        for _, enchantment := range toRemove {
            city.CancelEnchantment(enchantment.Enchantment, enchantment.Owner)
        }
    }
}

func (city *City) AllowedBuildings(what buildinglib.Building) []buildinglib.Building {
    buildable := city.GetBuildableBuildings()

    var out []buildinglib.Building
    for _, building := range city.BuildingInfo.Allows(what) {
        if buildable.Contains(building) {
            out = append(out, building)
        }
    }

    return out
}

func (city *City) AllowedUnits(what buildinglib.Building) []units.Unit {
    var out []units.Unit

    for _, unit := range units.AllUnits {
        if unit.Race == data.RaceAll || unit.Race == city.Race {
            canBuild := false

            for _, required := range unit.RequiredBuildings {
                if required == what {
                    canBuild = true
                }
            }

            if canBuild {
                out = append(out, unit)
            }
        }
    }

    return out
}

func (city *City) GetSightRange() int {
    // Oracle sets the final scouting radius, even with Nature's Eye.
    if city.Buildings.Contains(buildinglib.BuildingOracle) {
        return 4
    }
    if city.HasEnchantment(data.CityEnchantmentNaturesEye) {
        return 5
    }
    if city.HasWall() {
        return 3
    }
    return 2
}

func ReadCityNames(cache *lbx.LbxCache) ([]string, error) {
    data, err := cache.GetLbxFile("cityname.lbx")
    if err != nil {
        return nil, fmt.Errorf("unable to read cityname.lbx: %v", err)
    }

    reader, err := data.GetReader(0)
    if err != nil {
        return nil, fmt.Errorf("unable to read entry 0 in cityname.lbx: %v", err)
    }

    entrySize, err := lbx.ReadUint16(reader)
    if err != nil {
        return nil, fmt.Errorf("read error: %v", err)
    }

    numEntries, err := lbx.ReadUint16(reader)
    if err != nil {
        return nil, fmt.Errorf("read error: %v", err)
    }

    var out []string

    for i := 0; i < int(numEntries); i++ {
        entry := make([]byte, entrySize)
        n, err := reader.Read(entry)
        if err != nil || n != int(entrySize) {
            return nil, fmt.Errorf("unable to read entry %v: %v", i, err)
        }
        out = append(out, string(bytes.Trim(entry, "\x00")))
    }

    return out, nil
}
