package maplib

import (
    "image"
    "fmt"
    "encoding/json"
    "slices"

    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/game/magic/terrain"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    "github.com/kazzmir/master-of-magic/game/magic/data"

    "github.com/hajimehoshi/ebiten/v2"
)

type ExtraMapData struct {
    X int `json:"x"`
    Y int `json:"y"`
    Data map[string]any `json:"data"`
}

type SerializedMap struct {
    Width int `json:"width"`
    Height int `json:"height"`
    Map [][]int `json:"map"`
    Extra []ExtraMapData `json:"extra"`
}

func SerializeMap(useMap *Map) SerializedMap {

    extraData := []ExtraMapData{}
    for point, extras := range useMap.ExtraMap {

        if len(extras) > 0 {
            data := make(map[string]any)
            for kind, tile := range extras {
                data[kind.String()] = tile.Serialize()
            }

            extraData = append(extraData, ExtraMapData{
                X: point.X,
                Y: point.Y,
                Data: data,
            })
        }
    }

    return SerializedMap{
        Width: useMap.Width(),
        Height: useMap.Height(),
        Map: useMap.Map.Terrain,
        Extra: extraData,
    }
}

func (bonus *ExtraBonus) Serialize() map[string]any {
    return map[string]any{
        "bonus": bonus.Bonus.String(),
    }
}

func (bonus ExtraBonus) Reconstruct(raw map[string]any) *ExtraBonus {
    bonusTypeStr := raw["bonus"].(string)
    bonusType := data.GetBonusByName(bonusTypeStr)
    return &ExtraBonus{
        Bonus: bonusType,
    }
}

func (encounter *ExtraEncounter) Serialize() map[string]any {

    serializedUnits := make([]units.SerializedUnit, 0)
    for _, unit := range encounter.Units {
        serializedUnits = append(serializedUnits, units.SerializeUnit(unit))
    }

    banners := func(members *set.Set[Wizard]) []string {
        names := []string{}
        for _, w := range members.Values() {
            names = append(names, w.GetBanner().String())
        }
        slices.Sort(names)
        return names
    }
    out := map[string]any{
        "type": encounter.Type.Name(),
        "budget": encounter.Budget,
        "treasure": encounter.Treasure,
        "units": serializedUnits,
        "explored_by": banners(encounter.ExploredBy),
    }
    if encounter.Slot > 0 {
        out["lair_slot"] = encounter.Slot
    }
    if fought := banners(encounter.FoughtBy); len(fought) > 0 {
        out["fought_by"] = fought
    }
    return out
}

func (encounter ExtraEncounter) Reconstruct(raw map[string]any, wizards []Wizard) *ExtraEncounter {
    exploredBy := set.MakeSet[Wizard]()
    foughtBy := set.MakeSet[Wizard]()
    explored, _ := raw["explored_by"].([]any)
    fought, _ := raw["fought_by"].([]any)
    for _, wizard := range wizards {
        name := wizard.GetBanner().String()
        if slices.Contains(fought, any(name)) {
            foughtBy.Insert(wizard)
            exploredBy.Insert(wizard)
        } else if slices.Contains(explored, any(name)) {
            exploredBy.Insert(wizard)
        }
    }

    var encounterUnits []units.Unit
    for _, rawUnit := range raw["units"].([]any) {

        // have to marshal and unmarshal again to convert from map[string]any to SerializedUnit
        rawData, err := json.Marshal(rawUnit)
        if err != nil {
            continue
        }
        var unitData units.SerializedUnit

        err = json.Unmarshal(rawData, &unitData)
        if err != nil {
            continue
        }

        encounterUnits = append(encounterUnits, units.DeserializeUnit(unitData))
    }

    var treasure *TreasurePlan
    if value := raw["treasure"]; value != nil {
        if encoded, err := json.Marshal(value); err == nil {
            if json.Unmarshal(encoded, &treasure) != nil {
                treasure = nil
            }
        }
    }

    slot, _ := raw["lair_slot"].(float64)
    return &ExtraEncounter{
        Slot: int(slot),
        Treasure: treasure,
        Type: encounterByName(raw["type"].(string)),
        Budget: int(raw["budget"].(float64)),
        ExploredBy: exploredBy,
        FoughtBy: foughtBy,
        Units: encounterUnits,
    }
}

func (node *ExtraMagicNode) Serialize() map[string]any {
    out := map[string]any{
        "kind": node.Kind.Name(),
        "zone": node.Zone,
    }

    if node.MeldingWizard != nil {
        out["melder"] = node.MeldingWizard.GetBanner().String()
    }
    if node.GuardianSpiritMeld || node.MeldingWizard != nil {
        out["guardian spirit"] = node.GuardianSpiritMeld
    }
    if node.Warped {
        out["warped"] = true
        // DOS stores the warp flag, but only identifies the melding wizard.
        if node.WarpedOwner != nil {
            out["warped owner"] = node.WarpedOwner.GetBanner().String()
        }
    }

    return out
}

func (node ExtraMagicNode) Reconstruct(raw map[string]any, wizards []Wizard) *ExtraMagicNode {

    var zone []image.Point
    points, _ := raw["zone"].([]any)
    for _, val := range points {
        pointData, err := json.Marshal(val)
        if err != nil {
            continue
        }
        var point image.Point
        err = json.Unmarshal(pointData, &point)
        if err != nil {
            continue
        }
        zone = append(zone, point)
    }

    warped, ok := raw["warped"].(bool)
    if !ok {
        warped = false
    }

    guardianSpiritMeld, ok := raw["guardian spirit"].(bool)
    if !ok {
        guardianSpiritMeld = false
    }

    var meldingWizard Wizard

    melderRaw, ok := raw["melder"].(string)
    if ok {
        for _, wizard := range wizards {
            if wizard.GetBanner().String() == melderRaw {
                meldingWizard = wizard
                break
            }
        }
    }

    warpedRaw, ok := raw["warped owner"].(string)
    var warpedOwner Wizard
    if ok {
        for _, wizard := range wizards {
            if wizard.GetBanner().String() == warpedRaw {
                warpedOwner = wizard
                break
            }
        }
    }

    return &ExtraMagicNode{
        Kind: magicNodeFromString(raw["kind"].(string)),
        Zone: zone,
        Warped: warped,
        GuardianSpiritMeld: guardianSpiritMeld,
        MeldingWizard: meldingWizard,
        WarpedOwner: warpedOwner,
    }
}

func (volcano *ExtraVolcano) Serialize() map[string]any {

    out := map[string]any{}

    if volcano.CastingWizard != nil {
        out["caster"] = volcano.CastingWizard.GetBanner().String()
    }

    return out
}

func (volcano ExtraVolcano) Reconstruct(raw map[string]any, wizards []Wizard) *ExtraVolcano {
    var caster Wizard

    casterRaw, ok := raw["caster"].(string)
    if ok {
        for _, wizard := range wizards {
            if wizard.GetBanner().String() == casterRaw {
                caster = wizard
                break
            }
        }
    }

    return &ExtraVolcano{
        CastingWizard: caster,
    }
}

func (road *ExtraRoad) Serialize() map[string]any {
    return map[string]any{
        "enchanted": road.Enchanted,
    }
}

func (road ExtraRoad) Reconstruct(raw map[string]any, x int, y int, map_ *Map) *ExtraRoad {
    enchanted, ok := raw["enchanted"].(bool)
    if !ok {
        enchanted = false
    }

    return &ExtraRoad{
        Enchanted: enchanted,
        X: x,
        Y: y,
        Map: map_,
    }
}

func (tower *ExtraOpenTower) Serialize() map[string]any {
    if tower.Owner != nil {
        return map[string]any{"owner": tower.Owner.String()}
    }
    return map[string]any{}
}

func reconstructTower(raw map[string]any) *ExtraOpenTower {
    for _, banner := range data.AllBanners() {
        if banner.String() == raw["owner"] {
            return &ExtraOpenTower{Owner: &banner}
        }
    }
    return &ExtraOpenTower{}
}

func (corruption *ExtraCorruption) Serialize() map[string]any {
    return map[string]any{}
}

func ReconstructExtraTile(kind ExtraKind, data map[string]any, wizards []Wizard, x int, y int, map_ *Map) ExtraTile {
    switch kind {
        case ExtraKindBonus: return ExtraBonus{}.Reconstruct(data)
        case ExtraKindMagicNode: return ExtraMagicNode{}.Reconstruct(data, wizards)
        case ExtraKindEncounter: return ExtraEncounter{}.Reconstruct(data, wizards)
        case ExtraKindOpenTower: return reconstructTower(data)

        case ExtraKindRoad: return ExtraRoad{}.Reconstruct(data, x, y, map_)
        case ExtraKindVolcano: return ExtraVolcano{}.Reconstruct(data, wizards)
        case ExtraKindCorruption: return &ExtraCorruption{}
    }

    panic(fmt.Sprintf("unsupported extra tile kind: %v", kind))
}

// The containing save identifies the plane. Recreate it before attaching
// the extras so existing saves retain the correct palette and placement rules.
func ReconstructMap(mapData SerializedMap, terrainData *terrain.TerrainData, cityProvider CityProvider, wizards []Wizard, plane data.Plane) *Map {
    extras := make(map[image.Point]map[ExtraKind]ExtraTile)

    map_ := &Map{
        Plane: plane,
        Map: &terrain.Map{
            Terrain: mapData.Map,
        },
        TileCache: make(map[int]*ebiten.Image),
        Data: terrainData,
        CityProvider: cityProvider,
        ExtraMap: extras,
    }

    for _, extra := range mapData.Extra {
        point := image.Pt(extra.X, extra.Y)

        extraData, ok := extras[point]
        if !ok {
            extraData = make(map[ExtraKind]ExtraTile)
        }

        for kind, raw := range extra.Data {
            tileData := raw.(map[string]any)

            extraKind := extraKindFromString(kind)

            extraData[extraKind] = ReconstructExtraTile(extraKind, tileData, wizards, extra.X, extra.Y, map_)
        }

        extras[point] = extraData
    }

    return map_
}

