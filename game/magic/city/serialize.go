package city

import (
    "slices"
    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/units"
    buildinglib "github.com/kazzmir/master-of-magic/game/magic/building"
)

type SerializedCity struct {
    Founded uint64 `json:"founded,omitempty"`
    KnownBy []data.BannerType `json:"known-by"`
    Population int
    Farmers int
    Workers int
    Rebels int
    Name string
    Plane data.Plane
    Race data.Race
    X int
    Y int
    Outpost bool
    Buildings []buildinglib.Building
    Enchantments []Enchantment
    SoldBuilding bool
    Production float32
    ProducingBuilding buildinglib.Building
    ProducingUnit units.SerializedUnit
}

func SerializeCity(city *City) SerializedCity {
    return SerializedCity{
        Population: city.Population,
        Founded: city.Founded,
        // [] means no sightings. An absent list denotes a pre-report save.
        KnownBy: append([]data.BannerType{}, city.KnownBy...),
        Farmers: city.Farmers,
        Workers: city.Workers,
        Rebels: city.Rebels,
        Name: city.Name,
        Plane: city.Plane,
        Race: city.Race,
        X: city.X,
        Y: city.Y,
        Outpost: city.Outpost,
        Buildings: append(make([]buildinglib.Building, 0), city.Buildings.Values()...),
        Enchantments: append(make([]Enchantment, 0), city.Enchantments.Values()...),
        SoldBuilding: city.SoldBuilding,
        Production: city.Production,
        ProducingBuilding: city.ProducingBuilding,
        ProducingUnit: units.SerializeUnit(city.ProducingUnit),
    }
}

func ReconstructCity(serialized *SerializedCity, catchmentProvider CatchmentProvider, cityServices CityServicesProvider, reignProvider ReignProvider, buildingInfo buildinglib.BuildingInfos) *City {
    return &City{
        Population: serialized.Population,
        Founded: serialized.Founded,
        KnownBy: slices.Clone(serialized.KnownBy),
        Farmers: serialized.Farmers,
        Workers: serialized.Workers,
        Rebels: serialized.Rebels,
        Name: serialized.Name,
        Plane: serialized.Plane,
        Race: serialized.Race,
        X: serialized.X,
        Y: serialized.Y,
        Outpost: serialized.Outpost,
        SoldBuilding: serialized.SoldBuilding,
        Production: serialized.Production,
        ProducingBuilding: serialized.ProducingBuilding,
        ProducingUnit: units.DeserializeUnit(serialized.ProducingUnit),

        CatchmentProvider: catchmentProvider,
        CityServices: cityServices,
        ReignProvider: reignProvider,
        BuildingInfo: buildingInfo,

        Buildings: set.NewSet(serialized.Buildings...),
        Enchantments: set.NewSet(serialized.Enchantments...),
    }
}
