package maplib

import (
    "image"
    "math/rand/v2"

    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/dice"
)

// The node itself counts toward the inclusive 5–10 / 10–20 aura sizes.
func makeZone(plane data.Plane) []image.Point {
    var numPoints int
    if plane == data.PlaneMyrror {
        numPoints = 10 + dice.IntN(11)
    } else {
        numPoints = 5 + dice.IntN(6)
    }

    out := make([]image.Point, 0, numPoints)

    out = append(out, image.Pt(0, 0))

    numPoints -= 1

    abs := func (x int) int {
        if x < 0 {
            return -x
        }
        return x
    }

    // return the points that are distance away from the center, including the corners
    getPoints := func (distance int) []image.Point {
        var possible []image.Point
        for x := -distance; x <= distance; x++ {
            for y := -distance; y <= distance; y++ {
                if abs(x) == distance || abs(y) == distance {
                    possible = append(possible, image.Pt(x, y))
                }
            }
        }
        return possible
    }

    // take the first N points
    distance1 := getPoints(1)
    for _, choice := range rand.Perm(len(distance1)) {
        if numPoints == 0 {
            break
        }
        out = append(out, distance1[choice])
        numPoints -= 1
    }

    distance2 := getPoints(2)
    for _, choice := range rand.Perm(len(distance2)) {
        if numPoints == 0 {
            break
        }
        out = append(out, distance2[choice])
        numPoints -= 1
    }

    return out
}

func MakeMagicNode(kind MagicNode, magicSetting data.MagicSetting, difficulty data.DifficultySetting, plane data.Plane) (*ExtraMagicNode, *ExtraEncounter) {
    return guardedNode(kind, makeZone(plane), magicSetting, difficulty, plane)
}

func guardedNode(kind MagicNode, zone []image.Point, magicSetting data.MagicSetting, difficulty data.DifficultySetting, plane data.Plane) (*ExtraMagicNode, *ExtraEncounter) {
    rand.Shuffle(len(zone), func(i, j int) {
        zone[i], zone[j] = zone[j], zone[i]
    })
    site := EncounterTypeNatureNode
    switch kind {
        case MagicNodeChaos: site = EncounterTypeChaosNode
        case MagicNodeSorcery: site = EncounterTypeSorceryNode
    }
    budget := len(zone) * len(zone) * (5 + dice.IntN(11)) * (int(magicSetting)+1) / 2
    return &ExtraMagicNode{Kind: kind, Zone: zone}, populateEncounter(site, difficulty, plane, budget, dice.IntN)
}
