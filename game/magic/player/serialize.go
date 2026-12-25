package player

import (
    "image"
    "maps"
    "slices"

    "github.com/kazzmir/master-of-magic/lib/fraction"
    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/pathfinding"
    herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    "github.com/kazzmir/master-of-magic/game/magic/artifact"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
)

type SerializedWizard struct {
    Name string `json:"name"`
    Base data.WizardBase `json:"base"`
    Retorts []data.Retort `json:"retorts"`
    Books []data.WizardBook `json:"books"`
    Race data.Race `json:"race"`
    Banner data.BannerType `json:"banner"`
}

func serializeWizard(wizard setup.WizardCustom) SerializedWizard {
    return SerializedWizard{
        Name: wizard.Name,
        Base: wizard.Base,
        Retorts: wizard.Retorts,
        Books: wizard.Books,
        Race: wizard.Race,
        Banner: wizard.Banner,
    }
}

func reconstructWizard(serialized SerializedWizard) setup.WizardCustom {
    return setup.WizardCustom{
        Name: serialized.Name,
        Base: serialized.Base,
        Retorts: serialized.Retorts,
        Books: serialized.Books,
        Race: serialized.Race,
        Banner: serialized.Banner,
    }
}

type SerializedWork struct {
    Location image.Point `json:"location"`
    Progress float64 `json:"progress"`
}

// a unit in a stack can either be a regular unit or a reference to a hero
type SerializedUnitStackElement struct {
    Unit *units.SerializedOverworldUnit `json:"unit,omitempty"`
    Hero *herolib.HeroType `json:"hero,omitempty"`
}

type SerializedUnitStack struct {
    Units []SerializedUnitStackElement `json:"units"`
    Active []bool `json:"active"`

    CurrentPath pathfinding.Path `json:"current-path"`
}

type SerializedPlayer struct {
    ArcanusFog [][]data.FogType `json:"arcanus-fog"`
    MyrrorFog [][]data.FogType `json:"myrror-fog"`
    TaxRate fraction.Fraction `json:"tax-rate"`
    Gold int `json:"gold"`
    Mana int `json:"mana"`
    Human bool `json:"human"`
    Defeated bool `json:"defeated"`
    Vanquished uint16 `json:"vanquished,omitempty"`
    Fame int `json:"fame"`
    BookOrderSeed1 uint64 `json:"book-order-seed_1"`
    BookOrderSeed2 uint64 `json:"book-order-seed_2"`
    Banished bool `json:"banished"`
    KnownSpells []string `json:"known-spells"`
    ResearchPoolSpells []string `json:"research-pool-spells"`
    ResearchCandidateSpells []string `json:"research-candidate-spells"`
    CastingSpellPage int `json:"casting-spell-page"`
    GlobalEnchantments []string `json:"global-enchantments"`
    Wizard SerializedWizard `json:"wizard"`
    OpeningRealms [2]data.MagicType `json:"opening-realms"`
    PowerDistribution PowerDistribution `json:"power-distribution"`
    SpellOfMasteryCost int `json:"spell-of-mastery-cost"`
    MasteryStudyCost int `json:"mastery-study-cost,omitempty"`
    CastingSkillPower int `json:"casting-skill-power"`
    TrainingFromDrain int `json:"training-from-drain,omitempty"`
    UnmindingLoss int `json:"unminding-loss,omitempty"`
    RemainingCastingSkill int `json:"remaining-casting-skill"`
    ResearchingSpell string `json:"researching-spell"`
    ResearchProgress int `json:"research-progress"`
    CastingSpell string `json:"casting-spell"`
    CastingOverrideCost int `json:"casting-override-cost,omitempty"`
    CastingSpellProgress int `json:"casting-spell-progress"`
    CastingCost int `json:"casting-cost,omitempty"`
    CastingUnit int `json:"casting-unit,omitempty"` // one-based index in serialized stack order
    PowerHistory []WizardPower `json:"power-history,omitempty"`
    RoadWorkArcanus []SerializedWork `json:"road-work-arcanus"`
    RoadWorkMyrror []SerializedWork `json:"road-work-myrror"`
    PurifyWorkArcanus []SerializedWork `json:"purify-work-arcanus"`
    PurifyWorkMyrror []SerializedWork `json:"purify-work-myrror"`
    Cities []citylib.SerializedCity `json:"cities"`
    Stacks []SerializedUnitStack `json:"stacks"`
    HeroUnits []herolib.SerializedHeroUnit `json:"hero-units"`
    HeroSlots []int `json:"hero-slots,omitempty"`

    VaultEquipment []artifact.SerializedArtifact `json:"vault-equipment"`
    VaultSlots []int `json:"vault-slots,omitempty"`
    CreateArtifact *artifact.SerializedArtifact `json:"create-artifact,omitempty"`

    HeroPool []herolib.SerializedHeroUnit `json:"hero-pool"`

    Personality Personality `json:"personality,omitempty"`
    Objective Objective `json:"objective,omitempty"`
    AIMagic AIMagicPlan `json:"ai-magic,omitzero"`
    HostilityReview int `json:"hostility-review,omitempty"`
    Colonies ColonyPlan `json:"colonies,omitzero"`
    WarCoast [2]*image.Point `json:"war-coast,omitzero"`
    IslandReports [2][]IslandReport `json:"islands,omitzero"`
    UnmetRelations map[data.BannerType]*Relationship `json:"unmet-relations,omitempty"`
    PlayerRelations map[data.BannerType]Relationship `json:"player-relations,omitempty"`
}

// Preserve the original compact lists for older readers. Only a gap
// before an occupied position needs additional data.
func sparseSlots[T any](items []*T) []int {
    var slots []int
    for i, item := range items {
        if item != nil {
            slots = append(slots, i)
        }
    }
    if len(slots) == 0 || slots[len(slots)-1] == len(slots)-1 {
        return nil
    }
    return slots
}

// Missing or malformed positions leave the entire legacy order intact.
// Move from right to left so every destination is already vacant.
func restoreSlots[T any](items []*T, slots []int) {
    if len(slots) == 0 || len(slots) > len(items) || len(slots) < len(items) && items[len(slots)] != nil {
        return
    }
    last := -1
    for i, slot := range slots {
        if items[i] == nil || slot <= last || slot >= len(items) {
            return
        }
        last = slot
    }
    for i := len(slots)-1; i >= 0; i-- {
        j := slots[i]
        items[i], items[j] = items[j], items[i]
    }
}

func serializeHeros(heroes []*herolib.Hero) []herolib.SerializedHeroUnit {
    out := make([]herolib.SerializedHeroUnit, 0)
    for _, hero := range heroes {
        if hero != nil {
            out = append(out, herolib.SerializeHero(hero))
        }
    }
    return out
}

func serializeStacks(stacks []*UnitStack) []SerializedUnitStack {
    out := make([]SerializedUnitStack, 0)

    for _, stack := range stacks {
        serializedStack := SerializedUnitStack{
            CurrentPath: stack.CurrentPath,
        }

        for _, unitRaw := range stack.units {
            var serializedUnit SerializedUnitStackElement

            switch unit := unitRaw.(type) {
                case *units.OverworldUnit:
                    serialized := units.SerializeOverworldUnit(unit)
                    serializedUnit.Unit = &serialized
                case *herolib.Hero:
                    serializedUnit.Hero = &unit.HeroType
            }

            serializedStack.Active = append(serializedStack.Active, stack.IsActive(unitRaw))
            serializedStack.Units = append(serializedStack.Units, serializedUnit)
        }

        out = append(out, serializedStack)
    }

    return out
}

func serializeCities(cities map[data.PlanePoint]*citylib.City) []citylib.SerializedCity {
    out := make([]citylib.SerializedCity, 0)

    for _, city := range cities {
        out = append(out, citylib.SerializeCity(city))
    }

    return out
}

func serializeWork(work map[image.Point]float64) []SerializedWork {
    out := make([]SerializedWork, 0)

    for location, progress := range work {
        out = append(out, SerializedWork{
            Location: location,
            Progress: progress,
        })
    }

    return out
}

func spellNames(spells spellbook.Spells) []string {
    out := make([]string, 0)

    for _, spell := range spells.Spells {
        out = append(out, spell.Name)
    }

    return out
}

func globalEnchantmentNames(enchantments *set.Set[data.Enchantment]) []string {
    out := make([]string, 0)

    for _, enchantment := range enchantments.Values() {
        out = append(out, enchantment.String())
    }

    return out
}

func serializeVaultEquipment(artifacts []*artifact.Artifact) []artifact.SerializedArtifact {
    out := make([]artifact.SerializedArtifact, 0)

    for _, art := range artifacts {
        if art != nil {
            out = append(out, artifact.SerializeArtifact(art))
        }
    }

    return out
}

func serializeCreateArtifact(art *artifact.Artifact) *artifact.SerializedArtifact {
    if art == nil {
        return nil
    }

    serialized := artifact.SerializeArtifact(art)
    return &serialized
}

func serializeRelations(relations map[*Player]*Relationship) map[data.BannerType]Relationship {
    out := make(map[data.BannerType]Relationship)
    for player, relation := range relations {
        out[player.GetBanner()] = *relation
    }
    return out
}

func SerializePlayer(player *Player) SerializedPlayer {
    masteryStudyCost := 0
    if player.ResearchingSpell.IsSpellOfMastery() && player.ResearchingSpell.ResearchCost != player.SpellOfMasteryCost {
        masteryStudyCost = player.ResearchingSpell.ResearchCost
    }
    castingUnit := 0
    if player.CastingSpellTarget != nil {
        ordinal := 0
        for u := range player.Units() {
            ordinal++
            if u == player.CastingSpellTarget {
                castingUnit = ordinal
                break
            }
        }
    }
    return SerializedPlayer{
        ArcanusFog: player.ArcanusFog,
        MyrrorFog: player.MyrrorFog,
        TaxRate: player.TaxRate,
        Gold: player.Gold,
        Mana: player.Mana,
        Human: player.Human,
        Defeated: player.Defeated,
        Vanquished: player.Vanquished,
        Fame: player.Fame,
        BookOrderSeed1: player.BookOrderSeed1,
        BookOrderSeed2: player.BookOrderSeed2,
        Banished: player.Banished,
        KnownSpells: spellNames(player.KnownSpells),
        ResearchPoolSpells: spellNames(player.ResearchPoolSpells),
        ResearchCandidateSpells: spellNames(player.ResearchCandidateSpells),
        CastingSpellPage: player.CastingSpellPage,
        GlobalEnchantments: globalEnchantmentNames(player.GlobalEnchantments),
        Wizard: serializeWizard(player.Wizard),
        OpeningRealms: player.OpeningRealms,
        PowerDistribution: player.PowerDistribution,
        SpellOfMasteryCost: player.SpellOfMasteryCost,
        MasteryStudyCost: masteryStudyCost,
        CastingSkillPower: player.CastingSkillPower,
        TrainingFromDrain: max(0, player.pendingTraining),
        UnmindingLoss: max(0, -player.pendingTraining),
        RemainingCastingSkill: player.RemainingCastingSkill,
        ResearchingSpell: player.ResearchingSpell.Name,
        ResearchProgress: player.ResearchProgress,
        CastingSpell: player.CastingSpell.Name,
        CastingOverrideCost: player.CastingSpell.OverrideCost,
        CastingSpellProgress: player.CastingSpellProgress,
        CastingCost: player.CastingCost,
        CastingUnit: castingUnit,
        PowerHistory: player.PowerHistory,
        RoadWorkArcanus: serializeWork(player.RoadWorkArcanus),
        RoadWorkMyrror: serializeWork(player.RoadWorkMyrror),
        PurifyWorkArcanus: serializeWork(player.PurifyWorkArcanus),
        PurifyWorkMyrror: serializeWork(player.PurifyWorkMyrror),
        Cities: serializeCities(player.Cities),
        Stacks: serializeStacks(player.Stacks),
        HeroUnits: serializeHeros(player.Heroes[:]),
        HeroSlots: sparseSlots(player.Heroes[:]),
        VaultEquipment: serializeVaultEquipment(player.VaultEquipment[:]),
        VaultSlots: sparseSlots(player.VaultEquipment[:]),
        CreateArtifact: serializeCreateArtifact(player.CreateArtifact),
        HeroPool: serializeHeros(slices.Collect(maps.Values(player.HeroPool))),
        PlayerRelations: serializeRelations(player.PlayerRelations),
        UnmetRelations: copyUnmet(player.unmetRelations),
        Personality: player.Personality,
        Objective: player.Objective,
        AIMagic: player.AIMagic,
        HostilityReview: player.HostilityReview,
        Colonies: player.Colonies,
        WarCoast: player.WarCoast,
        IslandReports: player.IslandReports,
    }
}

func reconstructSpells(spellNames []string, allSpells spellbook.Spells) spellbook.Spells {
    var out spellbook.Spells

    for _, name := range spellNames {
        spell := allSpells.FindByName(name)
        if spell.Valid() {
            out.AddSpell(spell)
        }
    }

    return out
}

func reconstructEnchantments(enchantmentNames []string) *set.Set[data.Enchantment] {
    out := set.MakeSet[data.Enchantment]()

    for _, name := range enchantmentNames {
        out.Insert(data.GetEnchantmentByName(name))
    }

    return out
}

// A candidate's asking price and training on refusal use only earned
// ranks. Employed heroes get the wizard's promotions in reconstructHeroes.
func reconstructHeroPool(serialized []herolib.SerializedHeroUnit, allSpells spellbook.Spells) map[herolib.HeroType]*herolib.Hero {
    out := make(map[herolib.HeroType]*herolib.Hero)

    for _, serializedHero := range serialized {
        hero := herolib.ReconstructHero(&serializedHero, allSpells, &units.NoEnchantments{}, &units.NoExperienceInfo{})
        out[hero.HeroType] = hero
    }

    return out
}

func reconstructHeroes(serialized []herolib.SerializedHeroUnit, allSpells spellbook.Spells, globalEnchantmentProvider units.GlobalEnchantmentProvider, experienceInfo units.ExperienceInfo) [6]*herolib.Hero {
    var out [6]*herolib.Hero

    for i, serializedHero := range serialized {
        if i < len(out) {
            hero := herolib.ReconstructHero(&serializedHero, allSpells, globalEnchantmentProvider, experienceInfo)
            out[i] = hero
        }
    }

    return out
}

func reconstructEquipment(serialized []artifact.SerializedArtifact, allSpells spellbook.Spells) [4]*artifact.Artifact {
    var out [4]*artifact.Artifact

    for i, serializedArtifact := range serialized {
        if i < len(out) {
            out[i] = artifact.ReconstructArtifact(&serializedArtifact, allSpells)
        }
    }

    return out
}

func reconstructArtifact(serialized *artifact.SerializedArtifact, allSpells spellbook.Spells) *artifact.Artifact {
    if serialized == nil {
        return nil
    }

    return artifact.ReconstructArtifact(serialized, allSpells)
}

func reconstructWork(serialized []SerializedWork) map[image.Point]float64 {
    out := make(map[image.Point]float64)

    for _, work := range serialized {
        out[work.Location] = work.Progress
    }

    return out
}

func reconstructCities(serialized []citylib.SerializedCity, arcanusCatchmentProvider citylib.CatchmentProvider, myrrorCatchmentProvider citylib.CatchmentProvider, cityServices citylib.CityServicesProvider, reignProvider citylib.ReignProvider, buildingInfo buildinglib.BuildingInfos) map[data.PlanePoint]*citylib.City {
    out := make(map[data.PlanePoint]*citylib.City)

    for _, serializedCity := range serialized {
        point := data.PlanePoint{
            Plane: serializedCity.Plane,
            X: serializedCity.X,
            Y: serializedCity.Y,
        }

        catchmentProvider := arcanusCatchmentProvider
        if serializedCity.Plane == data.PlaneMyrror {
            catchmentProvider = myrrorCatchmentProvider
        }

        city := citylib.ReconstructCity(&serializedCity, catchmentProvider, cityServices, reignProvider, buildingInfo)


        out[point] = city
    }

    return out
}

func reconstructStacks(serialized []SerializedUnitStack, heroes [6]*herolib.Hero, globalEnchantmentProvider units.GlobalEnchantmentProvider, experienceInfo units.ExperienceInfo) []*UnitStack {
    var out []*UnitStack

    for _, serializedStack := range serialized {
        stack := MakeUnitStack()

        stack.CurrentPath = serializedStack.CurrentPath

        for i, serializedUnit := range serializedStack.Units {
            if serializedUnit.Unit != nil {
                unit := units.ReconstructOverworldUnit(serializedUnit.Unit, globalEnchantmentProvider, experienceInfo)
                stack.AddUnit(unit)
                stack.SetActive(unit, serializedStack.Active[i])
            } else if serializedUnit.Hero != nil {
                for _, hero := range heroes {
                    if hero != nil && hero.HeroType == *serializedUnit.Hero {
                        stack.AddUnit(hero)
                        stack.SetActive(hero, serializedStack.Active[i])
                        break
                    }
                }
            }
        }

        out = append(out, stack)
    }

    return out
}

// returns a player object and a function to initialize its cities once the maps are available
func ReconstructPlayer(serialized *SerializedPlayer, globalEnchantmentsProvider GlobalEnchantmentsProvider, allSpells spellbook.Spells, buildingInfo buildinglib.BuildingInfos, cityServices citylib.CityServicesProvider) (*Player, func(*maplib.Map, *maplib.Map), func ([]*Player)) {
    player := &Player{
        ArcanusFog: serialized.ArcanusFog,
        MyrrorFog: serialized.MyrrorFog,
        TaxRate: serialized.TaxRate,
        GlobalEnchantmentsProvider: globalEnchantmentsProvider,
        Human: serialized.Human,

        Gold: serialized.Gold,
        Mana: serialized.Mana,
        Defeated: serialized.Defeated,
        Vanquished: serialized.Vanquished,
        Fame: serialized.Fame,
        BookOrderSeed1: serialized.BookOrderSeed1,
        BookOrderSeed2: serialized.BookOrderSeed2,
        Banished: serialized.Banished,
        CastingSpellPage: serialized.CastingSpellPage,
        PowerDistribution: serialized.PowerDistribution,
        SpellOfMasteryCost: serialized.SpellOfMasteryCost,
        CastingSkillPower: serialized.CastingSkillPower,
        pendingTraining: min(max(0, serialized.TrainingFromDrain), max(0, serialized.CastingSkillPower)) - max(0, serialized.UnmindingLoss),
        RemainingCastingSkill: serialized.RemainingCastingSkill,
        ResearchProgress: serialized.ResearchProgress,
        CastingSpellProgress: serialized.CastingSpellProgress,
        CastingCost: serialized.CastingCost,
        KnownSpells: reconstructSpells(serialized.KnownSpells, allSpells),
        ResearchPoolSpells: reconstructSpells(serialized.ResearchPoolSpells, allSpells),
        ResearchCandidateSpells: reconstructSpells(serialized.ResearchCandidateSpells, allSpells),
        GlobalEnchantments: reconstructEnchantments(serialized.GlobalEnchantments),
        ResearchingSpell: allSpells.FindByName(serialized.ResearchingSpell),
        CastingSpell: allSpells.FindByName(serialized.CastingSpell),
        Wizard: reconstructWizard(serialized.Wizard),
        OpeningRealms: serialized.OpeningRealms,
        VaultEquipment: reconstructEquipment(serialized.VaultEquipment, allSpells),
        CreateArtifact: reconstructArtifact(serialized.CreateArtifact, allSpells),
        PowerHistory: serialized.PowerHistory,
        RoadWorkArcanus: reconstructWork(serialized.RoadWorkArcanus),
        RoadWorkMyrror: reconstructWork(serialized.RoadWorkMyrror),
        PurifyWorkArcanus: reconstructWork(serialized.PurifyWorkArcanus),
        PurifyWorkMyrror: reconstructWork(serialized.PurifyWorkMyrror),
        Personality: serialized.Personality,
        Objective: serialized.Objective,
        AIMagic: serialized.AIMagic,
        HostilityReview: serialized.HostilityReview,
        Colonies: serialized.Colonies,
        WarCoast: serialized.WarCoast,
        IslandReports: serialized.IslandReports,
        unmetRelations: copyUnmet(serialized.UnmetRelations),
        PlayerRelations: make(map[*Player]*Relationship), // will be initialized later
    }

    // Older DOS imports widened negative review timers as unsigned words.
    // Restore those overdue reviews. Normal countdowns start at 16 to 25.
    for _, timer := range []*int{&player.AIMagic.ReviewStrategy, &player.AIMagic.ReviewShares} {
        if *timer >= 1<<15 && *timer < 1<<16 {
            *timer = int(int16(*timer))
        }
    }

    // Before casts carried a locked price, native saves used the remaining
    // Mastery research price as the casting price. Honor the original order
    // once, so an ongoing cast neither auto-completes nor loses investment.
    if player.CastingSpell.IsSpellOfMastery() && serialized.CastingCost == 0 && serialized.SpellOfMasteryCost > 0 {
        player.CastingCost = serialized.SpellOfMasteryCost
    }
    if player.ResearchingSpell.IsSpellOfMastery() {
        // Older saves only recorded one price. Preserve their remaining work.
        player.ResearchingSpell.ResearchCost = max(serialized.SpellOfMasteryCost, serialized.MasteryStudyCost)
    }
    player.refreshMasteryResearch()

    // Version 1 stores the original picks before these two automatic grants.
    // Later discoveries must never count towards the nine chosen commons.
    known := player.KnownSpells.Spells
    if len(known) >= 11 && known[9].Name == "Magic Spirit" && known[10].Name == "Spell of Return" {
        if player.Wizard.RestoreTenBookResearch(allSpells, player.KnownSpells.Sub(0, 9), &player.ResearchPoolSpells) {
            player.UpdateResearchCandidates()
        }
    }

    // Overland item creation and variable-strength spells carry a price that
    // is not part of the spell catalog. Old saves already store the item cost.
    player.CastingSpell.OverrideCost = serialized.CastingOverrideCost
    if player.CastingSpell.OverrideCost == 0 && player.CreateArtifact != nil {
        switch player.CastingSpell.Name {
            case "Enchant Item", "Create Artifact":
                player.CastingSpell.OverrideCost = player.CreateArtifact.Cost
        }
    }

    player.HeroPool = reconstructHeroPool(serialized.HeroPool, allSpells)
    player.Heroes = reconstructHeroes(serialized.HeroUnits, allSpells, player.MakeUnitEnchantmentProvider(), player.MakeExperienceInfo())
    restoreSlots(player.Heroes[:], serialized.HeroSlots)
    restoreSlots(player.VaultEquipment[:], serialized.VaultSlots)

    // Offers, death, dismissal and Resurrection consult the same record as
    // the active roster. Never let the second copy of a saved hero go stale.
    for _, h := range player.Heroes {
        if h != nil { player.HeroPool[h.HeroType] = h }
    }

    // Older native saves only have the current books. Take a single snapshot.
    for _, realm := range player.OpeningRealms {
        if realm == data.MagicNone || realm == data.ArcaneMagic {
            player.OpeningRealms = InitialRealms(player.Wizard)
            break
        }
    }

    player.Stacks = reconstructStacks(serialized.Stacks, player.Heroes, player.MakeUnitEnchantmentProvider(), player.MakeExperienceInfo())
    // Legacy saves only have roster order. Retain it until the next save.
    for unit := range player.Units() {
        player.lastRecruit = max(player.lastRecruit, unit.RecruitmentOrder())
        if unit.RecruitmentOrder() == 0 { player.recordRecruitment(unit) }
    }

    if serialized.CastingUnit > 0 && player.CastingSpell.Valid() {
        ordinal := 0
        for u := range player.Units() {
            ordinal++
            if ordinal == serialized.CastingUnit {
                player.CastingSpellTarget = u
                break
            }
        }
    }

    initializeCities := func(arcanusMap *maplib.Map, myrrorMap *maplib.Map) {
        player.Cities = reconstructCities(serialized.Cities, arcanusMap, myrrorMap, cityServices, player, buildingInfo)
        // Older DOS imports could materialize a displaced circle in exile.
        if player.Banished || player.Defeated {
            for _, town := range player.Cities {
                town.RemoveBuilding(buildinglib.BuildingSummoningCircle)
            }
        }
    }

    initializeRelations := func(allPlayers []*Player) {
        for banner, relation := range serialized.PlayerRelations {
            for _, otherPlayer := range allPlayers {
                if otherPlayer.GetBanner() == banner {
                    player.PlayerRelations[otherPlayer] = &relation
                    break
                }
            }
        }
    }

    return player, initializeCities, initializeRelations
}
