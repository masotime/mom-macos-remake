package data

import (
    "strconv"
)

type Retort int
const (
    RetortAlchemy Retort = iota
    RetortWarlord
    RetortChanneler
    RetortArchmage
    RetortArtificer
    RetortConjurer
    RetortSageMaster
    RetortMyrran
    RetortDivinePower
    RetortFamous
    RetortRunemaster
    RetortCharismatic
    RetortChaosMastery
    RetortNatureMastery
    RetortSorceryMastery
    RetortInfernalPower
    RetortManaFocusing
    RetortNodeMastery
    RetortNone
)

func (retort Retort) MarshalJSON() ([]byte, error) {
    return []byte(`"` + retort.String() + `"`), nil
}

func (retort *Retort) UnmarshalJSON(data []byte) error {
    str, err := strconv.Unquote(string(data))
    if err != nil {
        return err
    }

    *retort = retortFromString(str)
    return nil
}

func retortFromString(str string) Retort {
    switch str {
        case "Alchemy": return RetortAlchemy
        case "Warlord": return RetortWarlord
        case "Channeler": return RetortChanneler
        case "Archmage": return RetortArchmage
        case "Artificer": return RetortArtificer
        case "Conjurer": return RetortConjurer
        case "Sage Master": return RetortSageMaster
        case "Myrran": return RetortMyrran
        case "Divine Power": return RetortDivinePower
        case "Famous": return RetortFamous
        case "Runemaster": return RetortRunemaster
        case "Charismatic": return RetortCharismatic
        case "Chaos Mastery": return RetortChaosMastery
        case "Nature Mastery": return RetortNatureMastery
        case "Sorcery Mastery": return RetortSorceryMastery
        case "Infernal Power": return RetortInfernalPower
        case "Mana Focusing": return RetortManaFocusing
        case "Node Mastery": return RetortNodeMastery
        default: return RetortNone
    }
}

func (Retort Retort) String() string {
    switch Retort {
        case RetortAlchemy: return "Alchemy"
        case RetortWarlord: return "Warlord"
        case RetortChanneler: return "Channeler"
        case RetortArchmage: return "Archmage"
        case RetortArtificer: return "Artificer"
        case RetortConjurer: return "Conjurer"
        case RetortSageMaster: return "Sage Master"
        case RetortMyrran: return "Myrran"
        case RetortDivinePower: return "Divine Power"
        case RetortFamous: return "Famous"
        case RetortRunemaster: return "Runemaster"
        case RetortCharismatic: return "Charismatic"
        case RetortChaosMastery: return "Chaos Mastery"
        case RetortNatureMastery: return "Nature Mastery"
        case RetortSorceryMastery: return "Sorcery Mastery"
        case RetortInfernalPower: return "Infernal Power"
        case RetortManaFocusing: return "Mana Focusing"
        case RetortNodeMastery: return "Node Mastery"
        case RetortNone: return "invalid"
    }

    return "?"
}

// number of picks this retort costs when choosing a custom wizard
func (retort Retort) PickCost() int {
    switch retort {
        case RetortAlchemy: return 1
        case RetortWarlord: return 2
        case RetortChanneler: return 2
        case RetortArchmage: return 1
        case RetortArtificer: return 1
        case RetortConjurer: return 1
        case RetortSageMaster: return 1
        case RetortMyrran: return 3
        case RetortDivinePower: return 2
        case RetortFamous: return 2
        case RetortRunemaster: return 1
        case RetortCharismatic: return 1
        case RetortChaosMastery: return 1
        case RetortNatureMastery: return 1
        case RetortSorceryMastery: return 1
        case RetortInfernalPower: return 2
        case RetortManaFocusing: return 1
        case RetortNodeMastery: return 1
        case RetortNone: return 0
    }

    return 1
}
