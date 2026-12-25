package game

import (
    "fmt"
    "slices"

    "github.com/kazzmir/master-of-magic/game/magic/artifact"
    "github.com/kazzmir/master-of-magic/game/magic/dice"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
)

type TreasureItem interface {
    fmt.Stringer
}

type TreasureGold struct {
    Amount int
}

func (gold *TreasureGold) String() string {
    return fmt.Sprintf("%v gold coins", gold.Amount)
}

type TreasureMana struct {
    Amount int
}

func (mana *TreasureMana) String() string {
    return fmt.Sprintf("%v mana crystals", mana.Amount)
}

type TreasureMagicalItem struct {
    Artifact *artifact.Artifact
}

func (item *TreasureMagicalItem) String() string {
    return fmt.Sprintf("a %v", item.Artifact.Name)
}

type TreasurePrisonerHero struct {
    Hero *herolib.Hero
}

func (prisoner *TreasurePrisonerHero) String() string {
    return fmt.Sprintf("%v, a prisoner hero", prisoner.Hero.Name)
}

type TreasureSpell struct {
    Spell spellbook.Spell
}

func (spell *TreasureSpell) String() string {
    return fmt.Sprintf("the spell %v", spell.Spell.Name)
}

// always gives one spellbook of the specified magic type
type TreasureSpellbook struct {
    Magic data.MagicType
    Count int
}

func (spellbook *TreasureSpellbook) String() string {
    return fmt.Sprintf("a spellbook of %v magic", spellbook.Magic)
}

type TreasureRetort struct {
    Retort data.Retort
}

func (retort *TreasureRetort) String() string {
    return fmt.Sprintf("the retort %v", retort.Retort)
}

type Treasure struct {
    // coordinates are useful for prisoner heros
    Point data.PlanePoint
    Treasures []TreasureItem
}

func combineAnd[T fmt.Stringer](pieces []T) string {
    // this could be simplified by iterating backwards through the array and
    // preprending 'and' or ', ' for each element, depending on its index

    if len(pieces) == 0 {
        return ""
    }

    // x
    if len(pieces) == 1 {
        return pieces[0].String()
    }

    // x and y
    if len(pieces) == 2 {
        return fmt.Sprintf("%v and %v", pieces[0], pieces[1])
    }

    // x, y, and z
    out := ""
    for i := range len(pieces) - 2 {
        out += fmt.Sprintf("%v, ", pieces[i])
    }
    out += fmt.Sprintf("%v and %v", pieces[len(pieces) - 2], pieces[len(pieces) - 1])
    return out
}

func (treasure Treasure) String() string {
    if len(treasure.Treasures) == 0 {
        return "Inside you find absolutely nothing."
    }

    return "Inside you find " + combineAnd(treasure.Treasures)
}

func bookCompatible(w setup.WizardCustom, realm data.MagicType) bool {
    return !(realm == data.LifeMagic && w.MagicLevel(data.DeathMagic) > 0 ||
        realm == data.DeathMagic && w.MagicLevel(data.LifeMagic) > 0)
}

var lairRealms = [...]data.MagicType{data.NatureMagic, data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic}

func treasureRealm(site maplib.EncounterType, roll func(int) int) data.MagicType {
    switch site {
        case maplib.EncounterTypeNatureNode: return data.NatureMagic
        case maplib.EncounterTypeSorceryNode: return data.SorceryMagic
        case maplib.EncounterTypeChaosNode: return data.ChaosMagic
        case maplib.EncounterTypeDungeon, maplib.EncounterTypeAbandonedKeep, maplib.EncounterTypeRuins: return data.DeathMagic
        case maplib.EncounterTypeAncientTemple, maplib.EncounterTypeFallenTemple: return data.LifeMagic
    }
    return lairRealms[roll(len(lairRealms))]
}

// Resolve both picks in sequence on a private copy. The popup must not change
// the victor's books or grant the retort until ApplyTreasure runs.
func specialTreasure(w setup.WizardCustom, site maplib.EncounterType, picks int, roll func(int) int) []TreasureItem {
    w.Books = slices.Clone(w.Books)
    w.Retorts = slices.Clone(w.Retorts)
    var out []TreasureItem
    for remaining := min(2, picks); remaining > 0; remaining-- {
        fullBooks, fullRetorts := w.TotalBooks() >= setup.MaxBooks, len(w.Retorts) >= setup.MaxRetorts
        // 1.31 spends this roll before either cap forces the result.
        bookRoll := roll(100)
        if fullBooks && fullRetorts {
            break
        }
        if fullRetorts || (!fullBooks && bookRoll < 74) {
            realm := treasureRealm(site, roll)
            if bookCompatible(w, realm) {
                w.AddMagicLevel(realm, 1)
                out = append(out, &TreasureSpellbook{Magic: realm, Count: 1})
            }
            continue // an incompatible book consumes this pick
        }

        for range 100 {
            retort := classicRetorts[roll(len(classicRetorts))]
            if retort == data.RetortMyrran || w.RetortEnabled(retort) || retort.PickCost() > remaining {
                continue
            }
            w.EnableRetort(retort)
            out = append(out, &TreasureRetort{Retort: retort})
            remaining -= retort.PickCost() - 1
            break
        }
    }
    return out
}

// The stored rank is a starting band. Walk the ten original slots from a
// random offset, then cycle to another band, then try another owned realm.
func treasureSpell(w setup.WizardCustom, known, all spellbook.Spells, rank int, roll func(int) int) spellbook.Spell {
    var realms []data.MagicType
    for _, realm := range lairRealms {
        if w.MagicLevel(realm) > 0 {
            realms = append(realms, realm)
        }
    }
    // In 1.31 the sixth realm test reads the two flags after the five book counts.
    if w.RetortEnabled(data.RetortAlchemy) || w.RetortEnabled(data.RetortWarlord) {
        realms = append(realms, data.ArcaneMagic)
    }
    for len(realms) > 0 {
        index := roll(len(realms))
        realm := realms[index]
        realms = slices.Delete(realms, index, index+1)
        // Always try up to four bands, even where the book count
        // wraps them early. Arcane spends the offset roll too, then
        // chooses each candidate independently from its first 11.
        bands := min(w.MagicLevel(realm)+1, 4)
        for step := range 4 {
            offset := roll(10)
            first := 0
            if realm != data.ArcaneMagic {
                first = 1 + 40*slices.Index(lairRealms[:], realm) + 10*((rank-1+step)%bands)
            }
            for i := range 10 {
                id := first + (offset+i)%10
                if realm == data.ArcaneMagic {
                    id = 201 + roll(11)
                }
                s := all.FindById(id)
                if s.Valid() && !known.Contains(s) {
                    return s
                }
            }
        }
    }
    return spellbook.Spell{}
}

func (game *Game) makeTreasure(e *maplib.ExtraEncounter, point data.PlanePoint, p *playerlib.Player, armySize int) Treasure {
    plan := e.RollLegacyTreasure()
    t := Treasure{Point: point}
    if plan.Picks > 0 {
        t.Treasures = specialTreasure(p.Wizard, e.Type, plan.Picks, dice.IntN)
        if len(t.Treasures) != 0 {
            return t
        }
        // Replace a wholly failed special with one value-limited item.
        plan = &maplib.TreasurePlan{Items: []int{1200}}
    }
    if plan.Gold > 0 {
        t.Treasures = append(t.Treasures, &TreasureGold{Amount: plan.Gold})
    }
    if plan.Mana > 0 {
        t.Treasures = append(t.Treasures, &TreasureMana{Amount: plan.Mana})
    }
    // Draw in the original order, but resolve the prisoner before item
    // transfers so the new hero can equip a find at the encounter site.
    beforeItems := len(t.Treasures)
    for range plan.Items {
        limit := 0 // 1.31 spends the item budget but passes zero as the prefab cost limit
        if e.Treasure.Picks > 0 {
            limit = 1200
        }
        if item := game.findTreasureItem(p.Wizard, limit); item != nil {
            t.Treasures = append(t.Treasures, &TreasureMagicalItem{Artifact: item})
        } else {
            t.Treasures = append(t.Treasures, &TreasureMana{Amount: 1000})
        }
    }
    if plan.SpellRank >= 1 && plan.SpellRank <= 4 {
        if s := treasureSpell(p.Wizard, p.KnownSpells, game.Model.allSpells, plan.SpellRank, dice.IntN); s.Valid() {
            t.Treasures = append(t.Treasures, &TreasureSpell{Spell: s})
        }
    }
    if p.IsHuman() && plan.Prisoner && armySize < 9 && p.FreeHeroSlots() > 0 && p.CanRecruit(1) {
        if h := summonedHero(p, false); h != nil {
            var prisoner TreasureItem = &TreasurePrisonerHero{Hero: h}
            t.Treasures = slices.Insert(t.Treasures, beforeItems, prisoner)
        }
    }
    return t
}

func (game *Game) findTreasureItem(w setup.WizardCustom, limit int) *artifact.Artifact {
    return game.rollArtifact(w, limit, "")
}

func (game *Game) rollArtifact(w setup.WizardCustom, limit int, crafting string) *artifact.Artifact {
    item := game.drawArtifact(w.MagicLevel, limit, crafting, dice.IntN)
    game.Model.ArtifactPool.Award(item) // reserve before the next draw or queued battle
    return item
}

// Draw from all slots, including ones already used. Fifty misses give
// the merchant, lair or rival a newly generated item.
func (game *Game) drawArtifact(books func(data.MagicType) int, limit int, crafting string, roll func(int) int) *artifact.Artifact {
    pool := game.Model.ArtifactPool
    if pool != nil && pool.Len() > 0 {
        for range 50 {
            index := roll(pool.Len())
            a := pool.Slots[index]
            if !pool.IsAvailable(index) || a == nil || limit > 0 && (a.Cost < limit/2 || a.Cost > limit) {
                continue
            }
            if crafting == "Enchant Item" && a.Major || crafting == "Create Artifact" && !a.Major {
                continue
            }
            if slices.ContainsFunc(a.Requirements, func(r artifact.Requirement) bool {
                return books(r.MagicType) < r.Amount
            }) {
                continue
            }
            return a
        }
    }
    if game.Cache != nil {
        item := artifact.MakeRandomItem(game.Cache, limit, crafting == "Enchant Item")
        if item.Name != "" {
            return &item
        }
    }
    return nil
}
