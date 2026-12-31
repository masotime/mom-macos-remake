package player

import (
    "slices"
    "math"
    "math/rand/v2"
    "iter"
    "image"
    "maps"
    "fmt"
    "cmp"

    "github.com/kazzmir/master-of-magic/game/magic/dice"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/artifact"
    "github.com/kazzmir/master-of-magic/game/magic/pathfinding"
    herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    "github.com/kazzmir/master-of-magic/lib/fraction"
    "github.com/kazzmir/master-of-magic/lib/set"
)

// in the magic screen, power is distributed across the 3 categories
// AIMagicPlan persists both independent reconsideration timers across saves.
type AIMagicPlan struct {
    Strategy int
    ReviewStrategy int
    ReviewShares int
    CircleTimer int // Negative when Summoning Circle can be considered again.
}

type PowerDistribution struct {
    Mana float64
    Research float64
    Skill float64
}

type AIDecision interface {
}

type AIProduceDecision struct {
    City *citylib.City
    Building buildinglib.Building
    Unit units.Unit
}

// request the city to have the given number of farmers and workers, with farmers taking precedence
type AIUpdateCityDecision struct {
    City *citylib.City
    Farmers int
    Workers int
}

func (decision *AIUpdateCityDecision) String() string {
    return fmt.Sprintf("UpdateCity name=%v farmers=%v workers=%v", decision.City.Name, decision.Farmers, decision.Workers)
}

type AIMoveStackDecision struct {
    Stack *UnitStack
    // the path to move on
    Path pathfinding.Path
    // only move these specific units within the stack
    Units []units.StackUnit
}

func (move *AIMoveStackDecision) String() string {
    return fmt.Sprintf("MoveStack %v", move.Stack)
}

type AICastSpellDecision struct {
    Spell spellbook.Spell
}

// request that the AI begin casting a unit-enchantment spell on a specific
// target unit. The engine sets CastingSpell + CastingSpellTarget; when the
// multi-turn cast completes, the enchantment is applied directly to Target
// (bypassing the interactive target-selection UI used by human players).
type AICastUnitSpellDecision struct {
    Spell spellbook.Spell
    Target units.StackUnit
}

func (decision *AICastUnitSpellDecision) String() string {
    return fmt.Sprintf("CastUnitSpell %v on %v", decision.Spell.Name, decision.Target.GetName())
}

type AICreateUnitDecision struct {
    Unit units.Unit
    X int
    Y int
    Plane data.Plane
    // set to true to start this unit in a patrol state
    Patrol bool
}

type AIBuildOutpostDecision struct {
    Stack *UnitStack
}

// request the engineer stack to build a road from its current location to the
// target tile (typically another friendly city). The engine computes the road
// path and starts construction.
type AIBuildRoadDecision struct {
    Stack *UnitStack
    X int
    Y int
}

func (decision *AIBuildRoadDecision) String() string {
    return fmt.Sprintf("BuildRoad from (%v,%v) to (%v,%v)", decision.Stack.X(), decision.Stack.Y(), decision.X, decision.Y)
}

// request that a spirit (a unit with the Meld ability) standing on a magic node
// meld with it, bringing the node's magic power under the wizard's control. The
// engine validates the stack is on an unmelded node and consumes the spirit.
type AIMeldNodeDecision struct {
    Stack *UnitStack
}

func (decision *AIMeldNodeDecision) String() string {
    return fmt.Sprintf("MeldNode at (%v,%v)", decision.Stack.X(), decision.Stack.Y())
}

// request that a stack standing on an open plane tower travel to the same tile
// on the opposite plane. The engine validates the move (PlaneShift) and clears
// the stack's stale path.
type AIPlaneShiftDecision struct {
    Stack *UnitStack
}

func (decision *AIPlaneShiftDecision) String() string {
    return fmt.Sprintf("PlaneShift at (%v,%v)", decision.Stack.X(), decision.Stack.Y())
}

// choose a new spell to research
type AIResearchSpellDecision struct {
    Spell spellbook.Spell
}

type AIMeldDecision struct {
    Stack *UnitStack
}

// implemented by the Game object
type AIServices interface {
    CityEnchantmentsProvider

    FindPath(oldX int, oldY int, newX int, newY int, player *Player, stack PathStack, fog data.FogMap) (pathfinding.Path, bool)
    FindSettlableLocations(x int, y int, plane data.Plane, fog data.FogMap) []image.Point
    IsSettlableLocation(x int, y int, plane data.Plane) bool
    GetDifficulty() data.DifficultySetting
    // session-only settings checkbox; false is Classic Enemy2 pacing
    GetAggressiveAI() bool
    GetMap(data.Plane) *maplib.Map

    // get friendly cities on the same continent as the given point
    FindCitiesOnContinent(x int, y int, plane data.Plane, player *Player) []*citylib.City
    FindStacksOnContinent(x int, y int, plane data.Plane, player *Player) []*UnitStack

    GetTurnNumber() uint64
    ComputeMaximumPopulation(int, int, data.Plane) int
    ComputePower(player *Player) int
    AllCities() []*citylib.City
    FindStack(x int, y int, plane data.Plane) (*UnitStack, *Player)
    FindCity(x int, y int, plane data.Plane) (*citylib.City, *Player)
    ComputeCityStackInfo() CityStackInfo
    GetEnemies(player *Player) []*Player
    GetBuildingInfos() buildinglib.BuildingInfos
}

type AIEvents interface {
    DidBanish(self *Player, player *Player)
    DidDefeat(self *Player, player *Player)
    DidSummonUnit(self *Player, unit *units.OverworldUnit)
    DidConquerCity(city *citylib.City, raze bool)
    DidLoseCity(city *citylib.City)
    DidLoseUnit(unit units.StackUnit)
    DidCreateUnit(unit units.StackUnit)
    DidLearnSpell(spellbook.Spell)
    DidGainHero(hero *herolib.Hero)
    DidLoseHero(hero *herolib.Hero)
    SpellOfMasteryProgress(relative float64)
    DidBuildRoad(x int, y int, plane data.Plane)
    DidExplore(x int, y int, plane data.Plane)
    DidDiscoverEnemy(player *Player)
}

type AIBehavior interface {
    AIEvents

    // return a list of decisions to make for the current turn
    Update(*Player, AIServices) []AIDecision

    // called after all decisions have been processed for an AI player
    PostUpdate(*Player, AIServices)

    // reset any state that needs to be reset at the start of a new turn
    NewTurn(*Player)

    // any initialization that needs to be done before any turn data is computed
    PreTurn(*Player)

    // called when a new unit is produced in the city
    ProducedUnit(*citylib.City, *Player)

    // true to raze, false to occupy
    ConfirmRazeTown(*citylib.City) bool

    HandleMerchantItem(*Player, *artifact.Artifact, int) bool
    HandleHireHero(*Player, *herolib.Hero, int, bool, data.PlanePoint)
    HandleHireMercenaries(*Player, []*units.OverworldUnit, int)

    // invoked if the move was unable to be completed
    InvalidMove(*UnitStack)

    // invoked if the move succeeded
    MovedStack(*UnitStack, pathfinding.Path) pathfinding.Path
    // invoked when the stack moves onto a tile with an encounter. this function should return true
    // if the army should initiate combat with the encounter
    ConfirmEncounter(*UnitStack, *maplib.ExtraEncounter) bool
}

type Hostility int
const (
    HostilityNone Hostility = iota
    _ // the 1.31 hostility scale skips one
    HostilityAnnoyed
    HostilityWarlike
    HostilityJihad
)

type Relationship struct {
    Treaty data.TreatyType
    // from -100 to +100, where -100 means this player hates the other, and +100 means this player loves the other
    StartingRelation int
    VisibleRelation int
    HiddenRelation int
    PendingAction bool
    ActionStrength int
    Dialogue DialogueState `json:",omitzero"`
    Threats int

    // these values indicate how likely the player will be to accept a treaty or trade
    TreatyInterest int
    TradeInterest int
    PeaceInterest int

    // Remaining turns of the truce, independent of the formal treaty.
    PeaceCounter int

    // how hostile this player is to the other
    Hostility Hostility

    // how many times this player has been warned about their actions
    WarningCounter int
}

func (relationship *Relationship) Description() string {
    switch {
        case relationship.VisibleRelation >= 100: return "Harmony"
        case relationship.VisibleRelation >= 80: return "Friendly"
        case relationship.VisibleRelation >= 60: return "Peaceful"
        case relationship.VisibleRelation >= 40: return "Calm"
        case relationship.VisibleRelation >= 20: return "Relaxed"
        case relationship.VisibleRelation >= 0: return "Neutral"
        case relationship.VisibleRelation >= -20: return "Unease"
        case relationship.VisibleRelation >= -40: return "Restless"
        case relationship.VisibleRelation >= -60: return "Tense"
        case relationship.VisibleRelation >= -80: return "Troubled"
        case relationship.VisibleRelation < -80: return "Hate"
    }

    return "Unknown"
}

type CityEnchantment struct {
    City *citylib.City
    Enchantment citylib.Enchantment
}

type CityEnchantmentsProvider interface {
    GetCityEnchantmentsByBanner(banner data.BannerType) []CityEnchantment
}

// to get enchanments that affect the entire world
type GlobalEnchantmentsProvider interface {
    HasEnchantment(enchantment data.Enchantment) bool
    RivalEnchantmentCount(player *Player, enchantment data.Enchantment) int
}

// default implementation
type NoGlobalEnchantments struct {
}

func (*NoGlobalEnchantments) HasEnchantment(enchantment data.Enchantment) bool {
    return false
}

func (*NoGlobalEnchantments) RivalEnchantmentCount(player *Player, enchantment data.Enchantment) int {
    return 0
}

type WizardPower struct {
    Army int
    Magic int
    SpellResearch int

    // The Historian includes population and uses raw values before
    // the Astrologer's separate rescaling. Old saves only have bars.
    History *int `json:"History,omitempty"`
}

func (power WizardPower) HistoryValue() int {
    if power.History == nil { return power.TotalPower() }
    return *power.History
}

func (power *WizardPower) TotalPower() int {
    return power.Army + power.Magic + power.SpellResearch
}

// A naval review uses last turn's land assessment. Anchor each record to
// a known square because changing the coastline can renumber continents.
type IslandStatus uint8

const (
    IslandUnrated IslandStatus = iota
    IslandHeld
    IslandContested
    IslandUnsettled
    IslandAvoid
    IslandStaging
    IslandNoTargets
)

// Both planes share a review date. Keep a beach rather than a continent
// number so loading a map or changing a coastline cannot redirect a fleet.
type ColonyPlan struct {
    Review int
    Beaches [2]*image.Point
}

type IslandReport struct {
    Point image.Point
    Status IslandStatus
}

type Player struct {
    // matrix the same size as the map containg information if the tile is explored,
    // unexplored or in the range of sight
    ArcanusFog data.FogMap
    MyrrorFog data.FogMap

    TaxRate fraction.Fraction

    Gold int
    Mana int
    AlchemyToGold bool // remembered between visits to the transmute dialog

    Human bool
    Defeated bool
    Vanquished uint16 // one bit per rival slot, including temporary banishments

    // Fame (without just cause and/or heroes)
    Fame int

    // used to seed the random number generator for generating the order of how magic books are drawn
    BookOrderSeed1 uint64
    BookOrderSeed2 uint64

    // if true, the game will only do strategic (non-graphics/non-realtime) based combat if both sides are strategic
    StrategicCombat bool
    // godmode that lets the player interact with enemy cities/units
    Admin bool
    // true if the game should skip this player's turn
    Skip bool

    // true if the wizard is currently banished
    Banished bool

    // known spells
    KnownSpells spellbook.Spells

    // the full set of spells that can be known by the wizard
    ResearchPoolSpells spellbook.Spells

    // spells that can be researched
    ResearchCandidateSpells spellbook.Spells

    CastingSpellPage int

    // enchantments owned by this player
    GlobalEnchantments *set.Set[data.Enchantment]
    // to get enchantments owned by any player
    GlobalEnchantmentsProvider GlobalEnchantmentsProvider

    PowerDistribution PowerDistribution

    AIBehavior AIBehavior

    // relations with other players (treaties, etc)
    PlayerRelations map[*Player]*Relationship
    unmetRelations map[data.BannerType]*Relationship
    // 1.31 reuses the first five exchange prices in the tribute menu.
    // Visits to different wizards share these temporary prices.
    // They reset on load just like the original menu variables.
    ExchangePrices [5]uint8
    Personality Personality
    Objective Objective
    AIMagic AIMagicPlan
    HostilityReview int
    // Remember an explored landing on the chosen war continent per plane.
    WarCoast [2]*image.Point
    IslandReports [2][]IslandReport
    Colonies ColonyPlan

    // possible heros that can be employed. some heroes might be dead
    HeroPool map[herolib.HeroType]*herolib.Hero

    // currently employed heroes
    Heroes [6]*herolib.Hero

    SpellOfMasteryCost int // remaining research price before investment, never the casting price

    VaultEquipment [4]*artifact.Artifact

    // total power points put into the casting skill
    CastingSkillPower int
    pendingTraining int // Signed change since the last refresh of nominal battle skill
    // how much casting skill remains in this turn
    RemainingCastingSkill int

    ResearchingSpell spellbook.Spell
    ResearchProgress int

    // current spell being cast
    CastingSpell spellbook.Spell
    CastingCost int // effective cost fixed when the order was placed, zero for older saves
    // how much mana has been put towards the current spell. When this value equals
    // the spell's casting cost, the spell is cast
    CastingSpellProgress int

    // for AI unit-enchantment casts: the unit the spell should be applied to
    // when the cast completes. nil for human casts and non-targeted spells.
    CastingSpellTarget units.StackUnit

    // the artifact currently being created by a spell cast of Create Artifact or Enchant Item
    CreateArtifact *artifact.Artifact

    Wizard setup.WizardCustom
    OpeningRealms [2]data.MagicType // Fixed at creation, even if books are won later.

    // an array of objects that track the power of the wizard, where each index represents a turn
    PowerHistory []WizardPower

    Stacks []*UnitStack
    lastRecruit uint64
    Cities map[data.PlanePoint]*citylib.City

    SelectedStack *UnitStack
    MovedStacksThisTurn int
    // set when the player declines the end-of-turn disband warning, so the
    // 'end of turn wait' auto-advance check doesn't just re-trigger the same
    // warning again on the very next frame. Cleared at the start of each turn.
    SuppressAutoNextTurn bool

    // Legacy native saves kept work by tile. The first update migrates
    // active projects to the counters on the participating units.
    RoadWorkArcanus map[image.Point]float64
    RoadWorkMyrror map[image.Point]float64

    PurifyWorkArcanus map[image.Point]float64
    PurifyWorkMyrror map[image.Point]float64
}

func MakePlayer(wizard setup.WizardCustom, human bool, mapWidth int, mapHeight int, heroNames map[herolib.HeroType]string, globalEnchantmentProvider GlobalEnchantmentsProvider) *Player {

    makeFog := func() data.FogMap {
        fog := make(data.FogMap, mapWidth)
        for x := 0; x < mapWidth; x++ {
            fog[x] = make([]data.FogType, mapHeight)
        }
        return fog
    }

    spellOfMasteryCost := baseMasteryResearch
    if wizard.MagicLevel(wizard.MostBooks()) >= 11 {
        spellOfMasteryCost -= 3000
    }

    return &Player{
        TaxRate: fraction.FromInt(1),
        SpellOfMasteryCost: spellOfMasteryCost,
        ArcanusFog: makeFog(),
        MyrrorFog: makeFog(),
        Wizard: wizard,
        OpeningRealms: InitialRealms(wizard),
        Human: human,
        Cities: make(map[data.PlanePoint]*citylib.City),
        HeroPool: createHeroes(heroNames),
        PlayerRelations: make(map[*Player]*Relationship),
        GlobalEnchantments: set.MakeSet[data.Enchantment](),
        RoadWorkArcanus: make(map[image.Point]float64),
        RoadWorkMyrror: make(map[image.Point]float64),
        PurifyWorkArcanus: make(map[image.Point]float64),
        PurifyWorkMyrror: make(map[image.Point]float64),
        BookOrderSeed1: rand.Uint64(),
        BookOrderSeed2: rand.Uint64(),
        PowerDistribution: PowerDistribution{
            Mana: 0.33,
            Research: 0.34,
            Skill: 0.33,
        },
        GlobalEnchantmentsProvider: globalEnchantmentProvider,
    }
}

func createHeroes(names map[herolib.HeroType]string) map[herolib.HeroType]*herolib.Hero {
    heroes := make(map[herolib.HeroType]*herolib.Hero)

    for _, heroType := range herolib.AllHeroTypes() {
        hero := herolib.MakeHeroSimple(heroType)
        hero.SetExtraAbilities()

        name, ok := names[heroType]
        if ok {
            hero.SetName(name)
        }

        heroes[heroType] = hero
    }

    return heroes
}

// return a list of only the heroes that died (never includes torin)
func (player *Player) GetDeadHeroes() []*herolib.Hero {
    var dead []*herolib.Hero

    for _, hero := range player.HeroPool {
        if hero != nil && hero.HeroType != herolib.HeroTorin && hero.Status == herolib.StatusDead {
            dead = append(dead, hero)
        }
    }

    slices.SortFunc(dead, func (a, b *herolib.Hero) int {
        return cmp.Compare(a.GetLbxIndex(), b.GetLbxIndex())
    })
    return dead
}

// the number of available slots for a new hero
func (player *Player) FreeHeroSlots() int {
    count := 0

    for _, hero := range player.Heroes {
        if hero == nil {
            count += 1
        }
    }

    return count
}

// EnchantmentRivals returns the wizard rows for global magic, in player
// order. Active enchantments reveal their owner on these screens even
// before contact. This does not unlock an audience or a wizard target.
func (player *Player) EnchantmentRivals(players []*Player) []*Player {
    var out []*Player
    for _, other := range players {
        if other == player || other.Defeated || other.IsNeutral() {
            continue
        }
        if player.IsAwareOf(other) || other.GlobalEnchantments.Size() > 0 {
            out = append(out, other)
        }
    }
    return out
}

func (player *Player) GetKnownPlayers() []*Player {
    var out []*Player

    for other, _ := range player.PlayerRelations {
        out = append(out, other)
    }

    return slices.SortedFunc(slices.Values(out), func(a, b *Player) int {
        return cmp.Compare(a.Wizard.Base, b.Wizard.Base)
    })
}

func (player *Player) GetPowerHistoryForTurn(turn uint64) (WizardPower, bool) {
    if turn < 0 || turn >= uint64(len(player.PowerHistory)) {
        return WizardPower{}, false
    }

    return player.PowerHistory[turn], true
}

func (player *Player) AddPowerHistory(power WizardPower) {
    player.PowerHistory = append(player.PowerHistory, power)
}

func (player *Player) LatestWizardPower() WizardPower {
    if len(player.PowerHistory) == 0 {
        return WizardPower{}
    }

    return player.PowerHistory[len(player.PowerHistory) - 1]
}

// this player should now be aware of the other player
func (player *Player) AwarePlayer(other *Player) {
    if player.PlayerRelations == nil {
        player.PlayerRelations = make(map[*Player]*Relationship)
    }
    _, ok := player.PlayerRelations[other]
    if !ok {
        relation := player.reaction(other)
        player.PlayerRelations[other] = relation
        delete(player.unmetRelations, other.GetBanner())

        if player.AIBehavior != nil {
            player.AIBehavior.DidDiscoverEnemy(other)
        }
    }
}

func (player *Player) IsAwareOf(other *Player) bool {
    if player == nil || other == nil {
        return false
    }
    _, ok := player.PlayerRelations[other]
    return ok
}

// true if this player currently sees a city or unit belonging to the other wizard
func (player *Player) CanSeePlayer(other *Player) bool {
    if player == nil || other == nil || player == other {
        return false
    }

    for _, city := range other.GetCities() {
        if player.IsVisible(city.X, city.Y, city.Plane) {
            return true
        }
    }

    for _, stack := range other.Stacks {
        if player.ObserveEnemy(stack) != nil {
            return true
        }
    }

    return false
}

func (player *Player) WarWithPlayer(other *Player) {
    player.AwarePlayer(other)
    player.PlayerRelations[other].Treaty = data.TreatyWar
}

func (player *Player) PactWithPlayer(other *Player) {
    player.AwarePlayer(other)
    player.PlayerRelations[other].Treaty = data.TreatyPact
}

func (player *Player) AllianceWithPlayer(other *Player) {
    player.AwarePlayer(other)
    player.PlayerRelations[other].Treaty = data.TreatyAlliance
}

func (player *Player) GetDiplomaticRelation(other *Player) (*Relationship, bool) {
    relation, ok := player.PlayerRelations[other]
    return relation, ok
}

func (player *Player) DidDefeat(other *Player) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidDefeat(player, other)
    }
}

func (player *Player) DidBanish(other *Player) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidBanish(player, other)
    }
}

func (player *Player) DidSummonUnit(unit *units.OverworldUnit) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidSummonUnit(player, unit)
    }
}

func (player *Player) DidConquerCity(city *citylib.City, raze bool) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidConquerCity(city, raze)
    }
}

func (player *Player) DidLoseCity(city *citylib.City) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidLoseCity(city)
    }
}

func (player *Player) IsAI() bool {
    return !player.Human
}

func (player *Player) IsHuman() bool {
    return player.Human
}

func (player *Player) IsNeutral() bool {
    // it might also be better to check if the player is AI and their ai behavior is raider
    return player.GetBanner() == data.BannerBrown
}

func (player *Player) GetBanner() data.BannerType {
    return player.Wizard.Banner
}

func (player *Player) BuiltRoad(x int, y int, plane data.Plane) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidBuildRoad(x, y, plane)
    }
}

// true if this player has the given global enchantment enabled
func (player *Player) HasEnchantment(enchantment data.Enchantment) bool {
    return player.GlobalEnchantments.Contains(enchantment)
}

func (player *Player) AddEnchantment(enchantment data.Enchantment) {
    if enchantment == data.EnchantmentCharmOfLife && !player.HasEnchantment(enchantment) {
        defer player.preserveFigures()()
    }
    player.GlobalEnchantments.Insert(enchantment)
    if enchantment == data.EnchantmentPlanarSeal { player.sealChanged() }
}

func (player *Player) RemoveEnchantment(enchantment data.Enchantment) {
    if player.HasEnchantment(enchantment) && (enchantment == data.EnchantmentCharmOfLife || enchantment == data.EnchantmentCrusade) {
        defer player.preserveFigures()()
    }
    player.GlobalEnchantments.Remove(enchantment)
    if enchantment == data.EnchantmentPlanarSeal { player.sealChanged() }
}

func (player *Player) ClearEnchantments() {
    player.RemoveEnchantment(data.EnchantmentCharmOfLife)
    player.RemoveEnchantment(data.EnchantmentCrusade)
    sealed := player.HasEnchantment(data.EnchantmentPlanarSeal)
    player.GlobalEnchantments.Clear()
    if sealed { player.sealChanged() }
}

func (player *Player) preserveFigures() func() {
    type wound struct {
        unit units.StackUnit
        hits int
    }
    var injured []wound
    for unit := range player.Units() {
        if unit.GetDamage() > 0 { injured = append(injured, wound{unit, unit.GetFullHitPoints()}) }
    }
    return func() {
        for _, w := range injured { units.RestoreFigureDamage(w.unit, w.hits) }
    }
}

// how much gold is stored in this city relative to the player's overall wealth
func (player *Player) ComputePlunderedGold(city *citylib.City) int {
    if player.IsNeutral() {
        gold := 0
        for range city.Citizens() { gold += 1 + dice.IntN(10) }
        return gold
    }
    totalPopulation := 0
    for _, city := range player.Cities {
        totalPopulation += city.Citizens()
    }

    return player.Gold * city.Citizens() / max(1, totalPopulation)
}

func (player *Player) IsTileExplored(x int, y int, plane data.Plane) bool {
    fog := player.GetFog(plane)
    x = player.WrapX(x)
    if x < 0 || x >= len(fog) || y < 0 || y >= len(fog[0]) {
        return false
    }

    return fog[x][y] != data.FogTypeUnexplored
}

type PlayerEnchantmentProvider struct {
    Player *Player
}

func (provider *PlayerEnchantmentProvider) HasEnchantment(enchantment data.Enchantment) bool {
    return provider.Player.GlobalEnchantmentsProvider.HasEnchantment(enchantment)
}

func (provider *PlayerEnchantmentProvider) HasFriendlyEnchantment(enchantment data.Enchantment) bool {
    return provider.Player.GlobalEnchantments.Contains(enchantment)
}

func (provider *PlayerEnchantmentProvider) RivalEnchantmentCount(enchantment data.Enchantment) int {
    return provider.Player.GlobalEnchantmentsProvider.RivalEnchantmentCount(provider.Player, enchantment)
}

func (player *Player) MakeUnitEnchantmentProvider() units.GlobalEnchantmentProvider {
    return &PlayerEnchantmentProvider{
        Player: player,
    }
}

func (player *Player) UseMana(mana int) {
    player.Mana -= mana
    if player.Mana < 0 {
        player.Mana = 0
    }
}

// PreviewHero shows the recruit with this wizard's rank and global bonuses.
// Leave the pool entry untouched. A declined offer can still gain a level.
func (player *Player) PreviewHero(candidate *herolib.Hero) *herolib.Hero {
    preview := *candidate
    player.prepareHero(&preview, candidate.GetX(), candidate.GetY(), candidate.GetPlane())
    return &preview
}

func (player *Player) prepareHero(hero *herolib.Hero, x int, y int, plane data.Plane) {
    // Preserve earned experience. Warlord and Crusade shift rank without spending XP.
    experience := hero.GetExperience()
    if hero.HeroType == herolib.HeroTorin {
        // Older native campaigns can still have the Chosen marked dead.
        clear(hero.Equipment[:])
        experience = units.GetHeroExperienceLevel(experience, false, false).HireExperience()
    } else if hero.Status == herolib.StatusDead {
        clear(hero.Equipment[:])
        if player.IsAI() {
            // Older HD saves also stored fractional progress for rivals.
            experience = units.GetHeroExperienceLevel(experience, false, false).ExperienceRequired(false, false)
        }
    }
    hero.SetStatus(herolib.StatusEmployed)
    hero.OverworldUnit = units.MakeOverworldUnitFromUnit(hero.GetRawUnit(), x, y, plane, player.Wizard.Banner, player.MakeExperienceInfo(), player.MakeUnitEnchantmentProvider())
    hero.SetParent(hero)
    hero.OverworldUnit.AddExperience(experience)
    hero.AdjustHealth(hero.GetMaxHealth())
}

/* returns true if the hero was actually added to the player
 */
func (player *Player) AddHero(hero *herolib.Hero, x int, y int, plane data.Plane) bool {
    if !player.CanRecruit(1) { return false }
    for i := 0; i < len(player.Heroes); i++ {
        if player.Heroes[i] == nil {
            player.Heroes[i] = hero
            if player.HeroPool == nil { player.HeroPool = make(map[herolib.HeroType]*herolib.Hero) }
            player.HeroPool[hero.HeroType] = hero
            player.prepareHero(hero, x, y, plane)
            player.AddUnit(hero)

            if player.AIBehavior != nil {
                player.AIBehavior.DidGainHero(hero)
            }

            return true
        }
    }

    return false
}

func (player *Player) AddHeroToFortress(hero *herolib.Hero) bool {
    fortressCity := player.FindFortressCity()
    if fortressCity == nil {
        return false
    }

    return player.AddHero(hero, fortressCity.X, fortressCity.Y, fortressCity.Plane)
}

func (player *Player) AddHeroToSummoningCircle(hero *herolib.Hero) bool {
    city := player.FindSummoningCity()
    if city == nil {
        return false
    }

    return player.AddHero(hero, city.X, city.Y, city.Plane)
}

func (player *Player) AliveHeroes() []*herolib.Hero {
    var heroes []*herolib.Hero

    for _, hero := range player.Heroes {
        if hero != nil && hero.Status != herolib.StatusDead {
            heroes = append(heroes, hero)
        }
    }

    return heroes
}

/* return the city that contains the summoning circle */
func (player *Player) FindFortressCity() *citylib.City {
    for _, city := range player.Cities {
        if city.HasFortress() {
            return city
        }
    }

    return nil
}

/* return the city that contains the summoning circle */
func (player *Player) FindSummoningCity() *citylib.City {
    for _, city := range player.Cities {
        if city.HasSummoningCircle() {
            return city
        }
    }

    return nil
}

type playerExperience struct {
    Player *Player
}

func (experience *playerExperience) HasWarlord() bool {
    return experience.Player.Wizard.RetortEnabled(data.RetortWarlord)
}

func (experience *playerExperience) Crusade() bool {
    return experience.Player.GlobalEnchantments.Contains(data.EnchantmentCrusade)
}

func (player *Player) GetKnownSpells() spellbook.Spells {
    return player.KnownSpells
}

func (player *Player) GetMana() int {
    return player.Mana
}

func (player *Player) GetWizard() *setup.WizardCustom {
    return &player.Wizard
}

func (player *Player) MakeExperienceInfo() units.ExperienceInfo {
    return &playerExperience{
        Player: player,
    }
}

func (player *Player) GetGlobalEnchantments() *set.Set[data.Enchantment] {
    return player.GlobalEnchantments
}

func (player *Player) GetFame() int {
    fame := player.Fame

    for _, hero := range player.Heroes {
        if hero != nil && hero.Status == herolib.StatusEmployed {
            fame += hero.GetAbilityFame()
        }
    }

    // A hero loss can leave negative base Fame. Apply all bonuses
    // before the gold upkeep calculation floors the final bill.
    if player.GlobalEnchantments.Contains(data.EnchantmentJustCause) {
        fame += 10
    }

    return fame
}

// Check a whole offer before payment. Restoring or transferring existing
// units uses AddUnit directly and never applies the recruitment ceiling.
func (player *Player) CanRecruit(count int) bool {
    source, ok := player.GlobalEnchantmentsProvider.(interface{ RecruitmentSlots(*Player) int })
    return count > 0 && (!ok || source.RecruitmentSlots(player) >= count)
}

func (player *Player) UnitCount() int {
    count := 0
    for _, stack := range player.Stacks {
        count += len(stack.units)
    }

    return count
}

func (player *Player) Units() iter.Seq[units.StackUnit] {
    return func(yield func(units.StackUnit) bool) {
        for _, stack := range player.Stacks {
            for _, unit := range stack.Units() {
                if !yield(unit) {
                    return
                }
            }
        }
    }
}

func (player *Player) CityReceipts() citylib.Receipts {
    if world, ok := player.GlobalEnchantmentsProvider.(interface{ CityReceipts() citylib.Receipts }); ok {
        return world.CityReceipts()
    }
    return nil
}

func (player *Player) Economy() data.EconomicModifiers {
    if source, ok := player.GlobalEnchantmentsProvider.(interface{ GetDifficulty() data.DifficultySetting }); ok {
        return source.GetDifficulty().Economy(player.IsHuman(), player.IsNeutral())
    }
    return data.DifficultyIntro.Economy(true, false)
}

func (player *Player) ArmyWages() int {
    rules := player.Economy()
    total := 0
    for unit := range player.Units() {
        total += unit.GetUpkeepGold() * rules.Wages / 100
    }
    return total
}

func (player *Player) TotalUnitUpkeepGold() int {
    // The DOS status screen applies a second difficulty multiplier to
    // army costs. The actual monthly debit uses the individual wages.
    return max(0, player.ArmyWages() - player.GetFame())
}

func (player *Player) TotalUnitUpkeepFood() int {
    total := 0
    for unit := range player.Units() {
        total += unit.GetUpkeepFood()
    }
    return total
}

// SummonUpkeep applies Conjurer once to the army's creature subtotal
// (including Torin and any undead surcharge), before spell upkeep.
func (player *Player) SummonUpkeep(total int) int {
    if player.Wizard.RetortEnabled(data.RetortConjurer) {
        return total * 3 / 4
    }
    return total
}

func (player *Player) TotalUnitUpkeepMana() int {
    creatures, spells := 0, 0
    for unit := range player.Units() {
        creatures += unit.GetUpkeepMana()
        for _, enchantment := range unit.GetUpkeepEnchantments() {
            spells += enchantment.UpkeepMana()
        }
    }

    return player.SummonUpkeep(creatures) + spells
}

func (player *Player) IncreaseCastingSkillProgress(amount int) {
    player.CastingSpellProgress += amount
    player.Mana -= amount

    if player.AIBehavior != nil && player.CastingSpell.IsSpellOfMastery() {
        relative := float64(amount) / float64(max(1, player.ComputeEffectiveSpellCost(player.CastingSpell, true)))
        player.AIBehavior.SpellOfMasteryProgress(relative)
    }
}

func (player *Player) LearnSpell(spell spellbook.Spell) {
    if !player.KnownSpells.AddSpell(spell) {
        return
    }
    player.ResearchPoolSpells.AddSpell(spell)
    player.ResearchCandidateSpells.RemoveSpell(spell)
    if !spell.IsSpellOfMastery() {
        player.SpellOfMasteryCost = max(0, player.SpellOfMasteryCost - spell.ResearchCost / 2)
    }
    player.UpdateResearchCandidates()

    // if the spell learned is the one being researched, then reset the research spell
    if spell.Name == player.ResearchingSpell.Name {
        player.ResearchingSpell = spellbook.Spell{}
        player.ResearchProgress = 0
    }

    if player.AIBehavior != nil {
        player.AIBehavior.DidLearnSpell(spell)
    }
}

// 1.31 copies the price into the active study when it is selected. A later
// discovery discounts the library, but cannot pay down that study. The
// highlighted offer in the spellbook shows the work actually in progress.
func (player *Player) refreshMasteryResearch() {
    setPrice := func(list spellbook.Spells, cost int) {
        for i, sp := range list.Spells {
            if sp.IsSpellOfMastery() {
                list.Spells[i].ResearchCost = cost
                return
            }
        }
    }
    setPrice(player.ResearchPoolSpells, player.SpellOfMasteryCost)
    price := player.SpellOfMasteryCost
    if player.ResearchingSpell.IsSpellOfMastery() {
        price = player.ResearchingSpell.ResearchCost
    }
    setPrice(player.ResearchCandidateSpells, price)
}

func (player *Player) UpdateResearchCandidates() {
    player.DrawResearchCandidates()
    player.OrderResearchCandidates()
}

// DrawResearchCandidates fills empty slots without discarding an existing offer.
// The initial draw precedes capital placement, so its ranking happens separately.
func (player *Player) DrawResearchCandidates() {
    player.refreshMasteryResearch()
    offers := &player.ResearchCandidateSpells
    remaining := player.ResearchPoolSpells.Copy()
    remaining.RemoveSpells(player.KnownSpells)
    remaining.RemoveSpells(*offers)
    for len(offers.Spells) < 8 && len(remaining.Spells) > 0 {
        choices := remaining.ResearchChoices()
        if len(choices) == 0 {
            offers.AddSpell(remaining.FindByName(spellbook.SpellOfMastery.Name))
            break
        }
        spell := choices[dice.IntN(len(choices))]
        offers.AddSpell(spell)
        remaining.RemoveSpell(spell)
    }
}

func (player *Player) InitializeResearchableSpells(spells *spellbook.Spells) {
    player.ResearchPoolSpells.FillResearchPool(*spells, player.KnownSpells, player.Wizard.Books)
}

func (player *Player) CastSpellOfReturn() {
    spellOfReturn := player.KnownSpells.FindByName("Spell of Return")
    if spellOfReturn.Valid() {
        player.OrderSpell(spellOfReturn)
    }
}

// This forces the player to stop casting a spell. Resets progress to 0 and resets the spell being cast.
func (player *Player) InterruptCastingSpell() {
    player.CastingSpell = spellbook.Spell{}
    player.CastingSpellProgress = 0
    player.CastingSpellTarget = nil
    player.CastingCost = 0
    player.CreateArtifact = nil
}

// the base casting skill + any heroes with the caster ability in the fortress
func (player *Player) ComputeOverworldCastingSkill() int {
    return player.ComputeCastingSkill() + player.FortressSkill()
}

func (player *Player) FortressSkill() int {
    return player.FortressSkillSources(nil)
}

// FortressSkillSources records each contribution after halving that hero's
// skill. Fractions from different casters never combine into a point.
func (player *Player) FortressSkillSources(visit func(name string, skill, contribution int)) int {
    base := 0
    if city := player.FindFortressCity(); city != nil {
        for unit := range player.Units() {
            if unit.IsHero() && unit.GetX() == city.X && unit.GetY() == city.Y && unit.GetPlane() == city.Plane {
                skill := int(unit.GetCastingSkill())
                base += skill / 2
                if visit != nil && skill > 0 {
                    visit(unit.GetName(), skill, skill / 2)
                }
            }
        }
    }
    return base
}

func trainedSkill(power int) int {
    if power <= 0 {
        return 0
    }
    return int((math.Sqrt(float64(4 * power - 3)) + 1) / 2)
}

func (player *Player) TrainFromLifeDrain(points int) {
    player.pendingTraining += points
    player.CastingSkillPower += points
}

// RefreshNominalSkill snapshots training for the next battle. This never
// replenishes the current turn's overland pool or an ongoing battle.
func (player *Player) RefreshNominalSkill() {
    player.pendingTraining = 0
}

func (player *Player) ComputeCastingSkill() int {
    return player.skillAt(player.CastingSkillPower)
}

func (player *Player) NominalCastingSkill() int {
    return player.skillAt(player.CastingSkillPower - player.pendingTraining)
}

func (player *Player) skillAt(power int) int {
    skill := trainedSkill(power)
    if player.Wizard.RetortEnabled(data.RetortArchmage) {
        skill += 10
    }
    return skill
}

// Combat spends nominal skill independently of the overland casting pool.
func (player *Player) ComputeCombatCastingSkill() int {
    if player.IsNeutral() || player.InExile() {
        return 0
    }
    return player.NominalCastingSkill()
}

// Cruel Unminding resets progress to the threshold for the reduced skill.
// The ten free Archmage points are independent of skill investment.
func (player *Player) ReduceCastingSkill(reduceBy int) int {
    skill := trainedSkill(player.CastingSkillPower)
    if reduceBy <= 0 || skill == 0 {
        return 0
    }
    // DOS always writes at least the one point needed for skill 1.
    left := max(1, skill - reduceBy)
    power := left*(left-1) + 1
    player.pendingTraining += power - player.CastingSkillPower
    player.CastingSkillPower = power
    return skill - left
}

// Allocate rounds the two staves independently. Research receives the
// remainder, even when a double rounding consumes one point of city research.
func (d PowerDistribution) Allocate(power int) (mana, research, skill int) {
    // Preserve the finer HD slider positions, including legacy saved ratios.
    // A mathematically exact half can fall just below it in floating point.
    part := func(ratio float64) int {
        return int(math.Floor(float64(power)*ratio + 0.5 + 1e-9))
    }
    mana, skill = part(d.Mana), part(d.Skill)
    research = power - mana - skill
    if d.Research == 0 && research > 0 {
        if d.Skill == 0 {
            mana += research
        } else {
            skill += research
        }
        research = 0
    }
    return
}

func (player *Player) CastingSkillPerTurn(power int) int {
    if player.MagicSuspended() { return 0 }
    _, _, skill := player.PowerDistribution.Allocate(power)
    if player.Wizard.RetortEnabled(data.RetortArchmage) {
        skill += skill / 2
    }
    return skill
}

// returns the true effective research per turn for the given spell by taking retorts/spell books into account
// example: a wizard with runemaster researching an arcane spell will produce 25% more research points
func computeEffectiveResearchPerTurn(wizard *setup.WizardCustom, research float64, spell spellbook.Spell) int {
    return spellbook.ResearchIncome(wizard, spell, max(0, int(research)))
}

func (player *Player) ComputeEffectiveResearchPerTurn(research float64, spell spellbook.Spell) int {
    return computeEffectiveResearchPerTurn(&player.Wizard, research, spell)
}

func (player *Player) BaseResearchPerTurn() float64 {
    var research float64

    receipts := player.CityReceipts()
    for _, city := range player.Cities {
        research += float64(receipts.Research(city))
    }

    // add in sage heroes
    for _, hero := range player.Heroes {
        if hero != nil && hero.Status == herolib.StatusEmployed {
            research += float64(hero.GetAbilityResearch())
        }
    }

    return research
}

// this returns the raw research production per turn, not accounting for retorts or spellbooks
func (player *Player) SpellResearchPerTurn(power int) float64 {
    if player.MagicSuspended() { return 0 }
    _, research, _ := player.PowerDistribution.Allocate(power)
    return max(0, player.BaseResearchPerTurn() + float64(research))
}

func (player *Player) ComputeTurnsToCast(cost int) int {
    // this method should be overriden
    panic("Override ComputeTurnsToCast")
}

func (player *Player) ComputeEffectiveSpellCost(spell spellbook.Spell, overland bool) int {
    if overland && player.CastingCost > 0 && spell.Name == player.CastingSpell.Name {
        return player.CastingCost
    }
    return spellbook.ComputeSpellCost(&player.Wizard, spell, overland, player.EvilOmensActive())
}

func (player *Player) EvilOmensActive() bool {
    return player.GlobalEnchantmentsProvider != nil && player.GlobalEnchantmentsProvider.HasEnchantment(data.EnchantmentEvilOmens)
}

func (player *Player) GoldPerTurn() int {
    if player.HasEnchantment(data.EnchantmentTimeStop) {
        return 0
    }

    return player.GoldIncome() - player.TotalUnitUpkeepGold()
}

// GoldIncome is assessed before any units are lost to a shortage.
func (player *Player) GoldIncome() int {
    gold := GoldPerNoble * player.GetNobleHeroes() + GoldFromFood(player.FoodPerTurn())
    receipts := player.CityReceipts()
    for _, city := range player.Cities {
        gold += receipts.Gold(city)
    }
    return gold
}

const GoldPerNoble = 10

// Food is converted only after citizens and all armies have been fed.
func GoldFromFood(netFood int) int {
    return max(0, netFood) / 2
}

func (player *Player) GetNobleHeroes() int {
    count := 0

    for _, hero := range player.Heroes {
        if hero != nil && hero.Status == herolib.StatusEmployed && hero.HasAbility(data.AbilityNoble) {
            count += 1
        }
    }

    return count
}

func (player *Player) FoodPerTurn() int {
    if player.HasEnchantment(data.EnchantmentTimeStop) {
        return 0
    }

    food := 0

    receipts := player.CityReceipts()
    for _, city := range player.Cities {
        // A starving town loses population. Other towns can still
        // export their entire surpluses to feed the army.
        food += max(0, receipts.SurplusFood(city))
    }

    food -= player.TotalUnitUpkeepFood()

    return food
}

// the total mana upkeep from global enchantments and city enchantments (but not unit enchantments)
func (player *Player) TotalEnchantmentUpkeep(cityEnchantmentsProvider CityEnchantmentsProvider) int {
    upkeep := 0

    for _, enchantment := range player.GlobalEnchantments.Values() {
        upkeep += enchantment.UpkeepMana()
    }

    for _, cityEnchanment := range cityEnchantmentsProvider.GetCityEnchantmentsByBanner(player.GetBanner()) {
        upkeep += cityEnchanment.Enchantment.Enchantment.UpkeepMana()
    }

    return upkeep
}

// ManaUpkeep applies Channeler after Conjurer and all spell upkeep.
func (player *Player) ManaUpkeep(total int) int {
    if player.Wizard.RetortEnabled(data.RetortChanneler) {
        total /= 2
    }
    return total
}

func (player *Player) ManaPerTurn(power int, cityEnchantmentsProvider CityEnchantmentsProvider) int {
    if player.HasEnchantment(data.EnchantmentTimeStop) {
        return 0
    }

    return player.ManaFromPower(power) - player.ManaUpkeep(player.TotalUnitUpkeepMana() + player.TotalEnchantmentUpkeep(cityEnchantmentsProvider))
}

// Round once after applying Mana Focusing, including fractional allocations.
func (player *Player) ManaFromPower(power int) int {
    if player.MagicSuspended() { return 0 }
    amount, _, _ := player.PowerDistribution.Allocate(power)
    if player.Wizard.RetortEnabled(data.RetortManaFocusing) {
        amount += amount / 4
    }
    return amount
}

func (player *Player) UpdateTaxRate(rate fraction.Fraction){
    player.TaxRate = rate
    player.UpdateUnrest()
}

func (player *Player) NextTaxRate(rate fraction.Fraction) (fraction.Fraction, bool) {
    rates := []fraction.Fraction{
        fraction.Zero(),
        fraction.Make(1, 2),
        fraction.Make(1, 1),
        fraction.Make(3, 2),
        fraction.Make(2, 1),
        fraction.Make(5, 2),
        fraction.Make(3, 1),
    }

    for i := range rates {
        if i < len(rates) - 1 && rate.Equals(rates[i]) {
            return rates[i + 1], true
        }
    }

    return fraction.Zero(), false
}

func (player *Player) UpdateUnrest(){
    for _, city := range player.Cities {
        city.UpdateUnrest()
    }
}

func (player *Player) GetUnits(x int, y int, plane data.Plane) []units.StackUnit {
    // An order can temporarily leave multiple stacks on the same tile.
    var garrison []units.StackUnit
    for _, stack := range player.FindAllStacks(x, y, plane) {
        garrison = append(garrison, stack.Units()...)
    }
    return garrison
}

func (player *Player) RefreshGarrison(x, y int, plane data.Plane) {
    if city := player.FindCity(x, y, plane); city != nil {
        city.UpdateUnrest()
    }
}

func (player *Player) OwnsStack(stack *UnitStack) bool {
    return slices.ContainsFunc(player.Stacks, func (check *UnitStack) bool {
        return check == stack
    })
}

// true if none of the player's stacks have any moves left, meaning there is nothing left for the player to do this turn
func (player *Player) AllStacksOutOfMoves() bool {
    for _, stack := range player.Stacks {
        if !stack.OutOfMoves() {
            return false
        }
    }

    return true
}

func (player *Player) OwnsCity(city *citylib.City) bool {
    for _, ownedCity := range player.Cities {
        if ownedCity == city {
            return true
        }
    }

    return false
}

func (player *Player) FindCity(x int, y int, plane data.Plane) *citylib.City {
    city, ok := player.Cities[data.PlanePoint{X: x, Y: y, Plane: plane}]
    if ok {
        return city
    }

    return nil
}

func (player *Player) GetFog(plane data.Plane) data.FogMap {
    if plane == data.PlaneArcanus {
        return player.ArcanusFog
    } else {
        return player.MyrrorFog
    }
}

func (player *Player) SetSelectedStack(stack *UnitStack){
    player.SelectedStack = stack
    if stack != nil {
        stack.SelectionEdited = false
        for _, u := range stack.units { u.SetWaiting(false) }
    }
}

func (player *Player) WrapX(x int) int {
    fog := player.ArcanusFog
    maximum := len(fog)

    for x < 0 {
        x += maximum
    }

    return x % maximum
}

func (player *Player) LiftFogAll(plane data.Plane){
    fog := player.GetFog(plane)

    for x := 0; x < len(fog); x++ {
        for y := 0; y < len(fog[0]); y++ {
            if fog[x][y] == data.FogTypeUnexplored {
                player.IncrementExplored(x, y, plane)
            }

            fog[x][y] = data.FogTypeVisible
        }
    }
}

func (player *Player) IsExplored(x int, y int, plane data.Plane) bool {
    fog := player.GetFog(plane)
    x = player.WrapX(x)
    if x < 0 || x >= len(fog) || y < 0 || y >= len(fog[0]) {
        return false
    }

    return fog[x][y] == data.FogTypeVisible || fog[x][y] == data.FogTypeExplored
}

func (player *Player) IsVisible(x int, y int, plane data.Plane) bool {
    fog := player.GetFog(plane)
    x = player.WrapX(x)
    if x < 0 || x >= len(fog) || y < 0 || y >= len(fog[0]) {
        return false
    }

    return fog[x][y] == data.FogTypeVisible
}

func (player *Player) IncrementExplored(x int, y int, plane data.Plane) {
    if player.AIBehavior != nil {
        player.AIBehavior.DidExplore(x, y, plane)
    }
}

func (player *Player) LiftFogSquare(x int, y int, squares int, plane data.Plane){
    fog := player.GetFog(plane)

    for dx := -squares; dx <= squares; dx++ {
        for dy := -squares; dy <= squares; dy++ {
            mx := player.WrapX(x + dx)
            my := y + dy

            if mx < 0 || mx >= len(fog) || my < 0 || my >= len(fog[0]) {
                continue
            }

            if fog[mx][my] == data.FogTypeUnexplored {
                player.IncrementExplored(mx, my, plane)
            }

            fog[mx][my] = data.FogTypeVisible
        }
    }
}

// Doesn't provide direct visibility, whilst making the tiles explored.
func (player *Player) ExploreFogSquare(x int, y int, squares int, plane data.Plane){
    fog := player.GetFog(plane)

    for dx := -squares; dx <= squares; dx++ {
        for dy := -squares; dy <= squares; dy++ {
            mx := player.WrapX(x + dx)
            my := y + dy

            if mx < 0 || mx >= len(fog) || my < 0 || my >= len(fog[0]) {
                continue
            }

            if fog[mx][my] == data.FogTypeUnexplored {
                fog[mx][my] = data.FogTypeExplored

                player.IncrementExplored(mx, my, plane)
            }
        }
    }
}

/* make anything within the given radius viewable by the player */
func (player *Player) LiftFog(x int, y int, radius int, plane data.Plane){
    fog := player.GetFog(plane)

    for dx := -radius; dx <= radius; dx++ {
        for dy := -radius; dy <= radius; dy++ {
            mx := player.WrapX(x + dx)
            my := y + dy

            if mx < 0 || mx >= len(fog) || my < 0 || my >= len(fog[0]) {
                continue
            }

            // dx^2 + dy^2 <= (radius + 0.5)^2
            if 4 * (dx * dx + dy * dy) <= 4 * radius * radius + 4 * radius + 1 {

                if fog[mx][my] == data.FogTypeUnexplored {
                    player.IncrementExplored(mx, my, plane)
                }

                fog[mx][my] = data.FogTypeVisible
            }
        }
    }

}

// Watch already explored territory without revealing new terrain.
func (player *Player) scoutKnown(x, y, sight int, plane data.Plane) {
    fog := player.GetFog(plane)
    if len(fog) == 0 { return }
    for dx := -sight; dx <= sight; dx++ {
        column := fog[player.WrapX(x+dx)]
        for my := max(0, y-sight); my <= min(len(column)-1, y+sight); my++ {
            if column[my] == data.FogTypeExplored {
                column[my] = data.FogTypeVisible
            }
        }
    }
}

func (player *Player) UpdateFogVisibility() {
    fogs := []data.FogMap{player.ArcanusFog, player.MyrrorFog}
    // The cast explores both worlds. Rebuild live sight from the explored
    // squares as well, since DOS saves record only exploration.
    if player.HasEnchantment(data.EnchantmentNatureAwareness) {
        for _, fog := range fogs {
            for _, column := range fog {
                for y, state := range column {
                    if state == data.FogTypeExplored {
                        column[y] = data.FogTypeVisible
                    }
                }
            }
        }
        return
    }

    // reset all visible to explored
    for _, fog := range fogs {
        for x, row := range fog {
            for y := range row {
                if fog[x][y] == data.FogTypeVisible {
                    fog[x][y] = data.FogTypeExplored
                }

                if player.Admin {
                    fog[x][y] = data.FogTypeVisible
                }
            }
        }
    }

    // make tiles visible
    for unit := range player.Units() {
        sight := unit.GetSightRange()
        scout := func(z data.Plane) {
            player.LiftFogSquare(unit.GetX(), unit.GetY(), sight, z)
            if unit.GetBusy() == units.BusyStatusPatrol && !unit.IsFlying() && !unit.HasAbility(data.AbilityWindWalking) {
                player.scoutKnown(unit.GetX(), unit.GetY(), sight+1, z)
            }
        }
        scout(unit.GetPlane())
        if player.SharedTower(unit.GetX(), unit.GetY()) {
            scout(unit.GetPlane().Opposite())
        }
    }

    for _, city := range player.Cities {
        player.scoutKnown(city.X, city.Y, city.GetSightRange(), city.Plane)
    }
}

func (player *Player) FindStackByUnit(unit units.StackUnit) *UnitStack {
    for _, stack := range player.Stacks {
        if stack.ContainsUnit(unit) {
            return stack
        }
    }

    return nil
}

// multiple stacks can be on the same tile
func (player *Player) FindAllStacks(x int, y int, plane data.Plane) []*UnitStack {
    out := player.RegisteredAt(x, y, plane)
    if player.SharedTower(x, y) {
        out = append(out, player.RegisteredAt(x, y, plane.Opposite())...)
    }
    return out
}

func (player *Player) FindStack(x int, y int, plane data.Plane) *UnitStack {
    var opposite *UnitStack
    for _, stack := range player.Stacks {
        if !stack.IsEmpty() && stack.X() == x && stack.Y() == y {
            if stack.Plane() == plane { return stack }
            opposite = stack
        }
    }
    if opposite != nil && player.SharedTower(x, y) { return opposite }
    return nil
}

// split the given stack into a new stack that contains the given units, and return the stack that contains the new units
func (player *Player) SplitStack(stack *UnitStack, units []units.StackUnit) *UnitStack {
    newStack := stack.SplitUnits(units)
    if newStack != stack {
        player.Stacks = append(player.Stacks, newStack)
    }
    return newStack
}

func (player *Player) SplitActiveStack(stack *UnitStack) *UnitStack {
    newStack := stack.SplitActiveUnits()
    if newStack != stack {
        player.Stacks = append(player.Stacks, newStack)
    }

    return newStack
}

// stack2 gets absorbed into stack1
func (player *Player) MergeStacks(stack1 *UnitStack, stack2 *UnitStack) *UnitStack {
    // FIXME: if a transport unit is in the stack then always put it in front
    stack1.units = append(stack1.units, stack2.units...)

    for unit, active := range stack2.active {
        stack1.active[unit] = active
    }

    player.Stacks = slices.DeleteFunc(player.Stacks, func (s *UnitStack) bool {
        return s == stack2
    })

    if player.SelectedStack == stack2 {
        player.SelectedStack = stack1
    }

    return stack1
}

// teleport/move the unit to a new location. The unit should be removed from its current stack and added to a whatever
// stack exists at the given location.
// a presumption is that the unit is already part of the player's Units list. The unit is not added to the Units list in this method
func (player *Player) UpdateUnitLocation(unit units.StackUnit, x int, y int, plane data.Plane) {
    defer player.RefreshGarrison(unit.GetX(), unit.GetY(), unit.GetPlane())
    oldStack := player.FindStackByUnit(unit)
    if oldStack != nil {
        oldStack.RemoveUnit(unit)
        if oldStack.IsEmpty() {
            player.Stacks = slices.DeleteFunc(player.Stacks, func (s *UnitStack) bool {
                return s == oldStack
            })
        }
    }

    unit.SetX(x)
    unit.SetY(y)
    unit.SetPlane(plane)

    newStack := player.StationaryStack(x, y, plane, nil)
    if newStack == nil {
        newStack = MakeUnitStack()
        player.Stacks = append(player.Stacks, newStack)
    }

    newStack.AddUnit(unit)
    if oldStack != nil && player.SelectedStack == oldStack && oldStack.IsEmpty() {
        player.SelectedStack = newStack
    }
    player.RefreshGarrison(x, y, plane)
}

// similar to RemoveUnit but the reason is due to the unit being lost as a direct
// consequence of a battle
func (player *Player) LoseUnit(unit units.StackUnit) {
    player.RemoveUnit(unit)

    if player.AIBehavior != nil {
        player.AIBehavior.DidLoseUnit(unit)

        // RemoveUnit has already vacated the hero's slot.
        if h, ok := unit.(*herolib.Hero); ok {
            player.AIBehavior.DidLoseHero(h)
        }
    }
}

func (player *Player) RemoveUnit(unit units.StackUnit) {

    for i := 0; i < len(player.Heroes); i++ {
        if player.Heroes[i] == unit {
            h := player.Heroes[i]
            switch {
            case h.Status == herolib.StatusEmployed:
                h.SetStatus(herolib.StatusAvailable)
                h.ResetOwner()
            case h.HeroType == herolib.HeroTorin:
                // Incarnation always recruits the Chosen again, even after
                // permanent destruction. Leave no survivor for battle XP.
                h.SetStatus(herolib.StatusAvailable)
                clear(h.Equipment[:])
                h.Experience = units.GetHeroExperienceLevel(h.GetExperience(), false, false).HireExperience()
                h.ResetOwner()
                h.Damage = h.GetMaxHealth()
            case h.Status == herolib.StatusDead && player.IsAI():
                // Store earned rank before Warlord, Crusade or Heroism.
                // The current promotions apply once, on resurrection.
                h.Experience = units.GetHeroExperienceLevel(h.GetExperience(), false, false).ExperienceRequired(false, false)
                h.ResetOwner()
                h.Damage = h.GetMaxHealth()
            }
            player.Heroes[i] = nil
        }
    }

    stack := player.FindStackByUnit(unit)
    if stack != nil {
        stack.RemoveUnit(unit)
        player.RefreshGarrison(unit.GetX(), unit.GetY(), unit.GetPlane())

        if stack.IsEmpty() {
            player.Stacks = slices.DeleteFunc(player.Stacks, func (s *UnitStack) bool {
                return s == stack
            })

            if player.SelectedStack == stack {
                player.SelectedStack = nil
            }
        }
    }
}

func (player *Player) GetCities() []*citylib.City {
    towns := slices.Collect(maps.Values(player.Cities))
    // Preserve town order across calls, including older saves without founding dates.
    slices.SortFunc(towns, func(a, b *citylib.City) int {
        return cmp.Or(cmp.Compare(a.Founded, b.Founded), cmp.Compare(a.Plane, b.Plane), cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
    })
    return towns
}

func (player *Player) AddCity(city *citylib.City) *citylib.City {
    if city.Founded == 0 {
        // An ownership change preserves the initial town order.
        city.Founded = 1
        if world, ok := player.GlobalEnchantmentsProvider.(interface{ AllCities() []*citylib.City }); ok {
            for _, other := range world.AllCities() {
                city.Founded = max(city.Founded, other.Founded+1)
            }
        }
    }
    player.Cities[city.GetPlanePoint()] = city
    return city
}

func (player *Player) RemoveCity(city *citylib.City) {
    delete(player.Cities, city.GetPlanePoint())
}

func (player *Player) recordRecruitment(unit units.StackUnit) {
    player.lastRecruit++
    unit.SetRecruitmentOrder(player.lastRecruit)
}

func (player *Player) AddStack(stack *UnitStack) *UnitStack {
    for _, unit := range stack.Units() {
        if unit.RecruitmentOrder() == 0 { player.recordRecruitment(unit) }
    }
    player.Stacks = append(player.Stacks, stack)
    return stack
}

// update all the fields that relate the player to the unit
func (player *Player) UpdateUnit(unit units.StackUnit) units.StackUnit {
    unit.SetBanner(player.GetBanner())
    unit.SetGlobalEnchantmentProvider(player.MakeUnitEnchantmentProvider())
    unit.SetExperienceInfo(player.MakeExperienceInfo())
    return unit
}

// similar to AddUnit but specifically due to producing a unit in a city
func (player *Player) CreateUnit(unit units.StackUnit) units.StackUnit {
    if !player.CanRecruit(1) { return nil }
    if player.AIBehavior != nil {
        player.AIBehavior.DidCreateUnit(unit)
    }

    return player.AddUnit(unit)
}

func (player *Player) AddUnit(unit units.StackUnit) units.StackUnit {
    stack := player.StationaryStack(unit.GetX(), unit.GetY(), unit.GetPlane(), nil)
    if stack == nil {
        stack = MakeUnitStack()
        player.Stacks = append(player.Stacks, stack)
    }

    return player.AddUnitToStack(stack, unit)
}

// Several allied companies can occupy one tile during movement and combat.
// Attach recruits to the company which earned them.
func (player *Player) AddUnitToStack(stack *UnitStack, unit units.StackUnit) units.StackUnit {
    player.recordRecruitment(unit)
    stack.AddUnit(unit)
    player.RefreshGarrison(unit.GetX(), unit.GetY(), unit.GetPlane())
    return unit
}

func (player *Player) HasAlchemy() bool {
    return player.Wizard.RetortEnabled(data.RetortAlchemy)
}

func (player *Player) HasDivinePower() bool {
    return player.Wizard.RetortEnabled(data.RetortDivinePower)
}

func (player *Player) HasInfernalPower() bool {
    return player.Wizard.RetortEnabled(data.RetortInfernalPower)
}

func (player *Player) HasLifeBooks() bool {
    return player.Wizard.MagicLevel(data.LifeMagic) > 0
}

func (player *Player) HasDeathBooks() bool {
    return player.Wizard.MagicLevel(data.DeathMagic) > 0
}

func (player *Player) TotalBooks() int {
    return player.Wizard.TotalBooks()
}

func (player *Player) GetRulingRace() data.Race {
    return player.Wizard.Race
}

func (player *Player) GetTaxRate() fraction.Fraction {
    return player.TaxRate
}

func (player *Player) GetAllCatchmentArea() *set.Set[data.PlanePoint] {
    catchment := set.MakeSet[data.PlanePoint]()

    for _, city := range player.Cities {
        for point, _ := range city.CatchmentProvider.GetCatchmentArea(city.X, city.Y) {
            catchment.Insert(data.PlanePoint{X: point.X, Y: point.Y, Plane: city.Plane})
        }
    }

    return catchment
}

// true if there are any workers that can be converted into farmers
func (player *Player) CanRebalanceFood() bool {
    for _, city := range player.Cities {
        if city.Workers > 0 {
            return true
        }
    }

    return false
}

// go through each city one at a time starting with the city with the most workers
// and convert one worker to one farmer until eithere there are no more workers left
// or food per turn becomes non-negative
func (player *Player) RebalanceFood() {
    cities := slices.Collect(maps.Values(player.Cities))

    for player.FoodPerTurn() < 0 && len(cities) > 0 {

        // remove any cities with no workers
        cities = slices.DeleteFunc(cities, func (city *citylib.City) bool {
            return city.Workers == 0
        })

        // sort cities so that we operate on cities with the most workers first
        slices.SortFunc(cities, func (a, b *citylib.City) int {
            // negate for descending order
            return -cmp.Compare(a.Workers, b.Workers)
        })

        for _, city := range cities {
            city.ConvertWorkerToFarmer()
            // fmt.Printf("Converted worker to farmer in city %v. Farmers=%v Workers=%v. Food per turn is now %v\n", city.Name, city.Farmers, city.Workers, player.FoodPerTurn())

            // stop as soon as food per turn is non-negative
            if player.FoodPerTurn() >= 0 {
                break
            }
        }
    }
}

// count of the number of units with the transport ability on the given place
func (player *Player) TransportUnits(plane data.Plane) int {
    count := 0
    for unit := range player.Units() {
        if unit.GetPlane() == plane && unit.HasAbility(data.AbilityTransport) {
            count += 1
        }
    }

    return count
}
