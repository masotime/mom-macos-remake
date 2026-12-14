package artifact

import (
    "fmt"
    "image"
    "strings"
    "slices"
    "cmp"
    "image/color"
    "log"
    "bytes"

    "github.com/kazzmir/master-of-magic/lib/set"
    "github.com/kazzmir/master-of-magic/lib/functional"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    fontslib "github.com/kazzmir/master-of-magic/game/magic/fonts"
    "github.com/kazzmir/master-of-magic/lib/coroutine"
    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"

    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/vector"
    // "github.com/hajimehoshi/ebiten/v2/inpututil"
)

// the screen can be invoked as either the 'Enchant Item' spell or 'Create Artifact'
type CreationScreen int
const (
    CreationEnchantItem CreationScreen = iota
    CreationCreateArtifact
)

const CreationScreenCostThreshold = 200
const maxCraftedPowers = 4

// Check list prices before jewelry doubling, book requirements, or discounts.
// The spell-charge entry costs 1000 in the power list. Its actual price
// depends on the spell and number of uses, but only Create Artifact offers it.
func forgeChoices(powers []Power, costs map[Power]int, creation CreationScreen, spells spellbook.Spells) ([]Power, spellbook.Spells) {
    if creation == CreationEnchantItem {
        return slices.DeleteFunc(slices.Clone(powers), func(p Power) bool {
            return costs[p] > CreationScreenCostThreshold
        }), spellbook.Spells{}
    }
    return powers, spells.CombatSpells(true)
}

func (item *Artifact) canAddPower(limit int) bool {
    return len(item.Powers) < limit
}

// a way to know how many books of magic the wizard has
type MagicLevel interface {
    // for a given magic type, returns the number of books of that magic
    MagicLevel(kind data.MagicType) int
}

func ReadPowers(cache *lbx.LbxCache) ([]Power, map[Power]int, map[Power]set.Set[ArtifactType], error) {
    itemData, err := cache.GetLbxFile("itempow.lbx")
    if err != nil {
        return nil, nil, nil, fmt.Errorf("unable to read itempow.lbx: %v", err)
    }

    reader, err := itemData.GetReader(0)
    if err != nil {
        return nil, nil, nil, fmt.Errorf("unable to read entry 0 in itempow.lbx: %v", err)
    }

    numEntries, err := lbx.ReadUint16(reader)
    if err != nil {
        return nil, nil, nil, fmt.Errorf("read error: %v", err)
    }

    entrySize, err := lbx.ReadUint16(reader)
    if err != nil {
        return nil, nil, nil, fmt.Errorf("read error: %v", err)
    }
    if entrySize != 30 {
        return nil, nil, nil, fmt.Errorf("unsupported itempow.lbx")
    }

    artifactTypeMap := map[uint16]ArtifactType{
        1 << 0: ArtifactTypeSword,
        1 << 1: ArtifactTypeMace,
        1 << 2: ArtifactTypeAxe,
        1 << 3: ArtifactTypeBow,
        1 << 4: ArtifactTypeStaff,
        1 << 5: ArtifactTypeWand,
        1 << 6: ArtifactTypeMisc,
        1 << 7: ArtifactTypeShield,
        1 << 8: ArtifactTypeChain,
        1 << 9: ArtifactTypePlate,
    }

    powerTypeMap := map[byte]PowerType{
        0: PowerTypeAttack,
        1: PowerTypeToHit,
        2: PowerTypeDefense,
        3: PowerTypeSpellSkill,
        4: PowerTypeSpellSave,
        5: PowerTypeMovement,
        6: PowerTypeResistance,
        7: PowerTypeAbility1,
        8: PowerTypeAbility2,
        9: PowerTypeAbility3,
    }

    magicTypeMap := map[byte]data.MagicType{
        0: data.NatureMagic,
        1: data.SorceryMagic,
        2: data.ChaosMagic,
        3: data.LifeMagic,
        4: data.DeathMagic,
    }

    // Reuse the canonical conversion maps so artifact parsing doesn't drift
    // from item loading (both read the same itempow.lbx / itemdata.lbx).
    _, _, abilityMap := GetItemConversionMaps()

    var powers []Power
    costs := make(map[Power]int)
    compatibilities := make(map[Power]set.Set[ArtifactType])

    for i := 0; i < int(numEntries); i++ {
        // Name
        name := make([]byte, 18)
        n, err := reader.Read(name)
        if err != nil || n != int(18) {
            return nil, nil, nil, fmt.Errorf("unable to read item name %v: %v", i, err)
        }
        name = bytes.Trim(name, " \x00")

        // Artifact types
        artifactTypeValue, err := lbx.ReadUint16(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }
        if artifactTypeValue == 0 {
            continue  // there seems to be empty entries
        }

        artifactTypes := set.MakeSet[ArtifactType]()
        for mask, artifactType := range artifactTypeMap {
            if artifactTypeValue & mask != 0 {
                artifactTypes.Insert(artifactType)
            }
        }

        // Cost
        cost, err := lbx.ReadUint16(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }

        // Power type
        powerTypeValue, err := lbx.ReadByte(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }
        powerType, exists := powerTypeMap[powerTypeValue]
        if !exists {
            return nil, nil, nil, fmt.Errorf("Invalid power type %v", powerTypeValue)
        }

        // Magic type
        magicTypeValue, err := lbx.ReadByte(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }
        magicType, exists := magicTypeMap[magicTypeValue]
        if !exists {
            return nil, nil, nil, fmt.Errorf("Invalid magic type %v", magicTypeValue)
        }

        // Amount
        amount, err := lbx.ReadUint16(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }
        // The original computes defense from the power index. Entry 11 lists a magnitude of 5.
        if i == 11 && powerType == PowerTypeDefense {
            amount = 6
        }

        // Abilities
        abilitiesValue, err := lbx.ReadUint32(reader)
        if err != nil {
            return nil, nil, nil, fmt.Errorf("read error: %v", err)
        }

        var ability data.ItemAbility
        for mask, current := range abilityMap {
            if abilitiesValue&mask != 0 {
                ability = current
            }
        }

        // Create power
        if amount == 0 {
            continue // Spell Charges
        }

        if powerType != PowerTypeNone {
            power := Power{
                Type: powerType,
                Name: string(name),
                Amount: int(amount),
                Ability: ability,
                Magic: magicType,
                Index: i,
            }
            powers = append(powers, power)
            costs[power] = int(cost)
            compatibilities[power] = *artifactTypes
        }
    }
    return powers, costs, compatibilities, nil
}

func groupPowers(powers []Power, compatibilities map[Power]set.Set[ArtifactType], artifactType ArtifactType) [][]Power {
    grouped := make(map[PowerType][]Power)
    for _, power := range powers {
        artifactTypes := compatibilities[power]
        if artifactTypes.Contains(artifactType) {
            grouped[power.Type] = append(grouped[power.Type], power)
        }
    }

    order := []PowerType{
        PowerTypeAttack,
        PowerTypeDefense,
        PowerTypeToHit,
        PowerTypeMovement,
        PowerTypeResistance,
        PowerTypeSpellSkill,
        PowerTypeSpellSave,
    }

    var result [][]Power
    for _, powerType := range order {
        if grouped[powerType] != nil {
            result = append(result, grouped[powerType])
        }
    }

    return result
}

func getName(artifact *Artifact, customName string) string {
    if customName != "" {
        return customName
    }

    base := artifact.Type.Name()
    if artifact.Type == ArtifactTypeMisc {
        switch {
            case artifact.Image >= 101: base = "Orb"
            case artifact.Image >= 94: base = "Helm"
            case artifact.Image >= 90: base = "Gauntlet"
            case artifact.Image >= 84: base = "Cloak"
            case artifact.Image >= 78: base = "Ring"
            default: base = "Amulet"
        }
    }

    // attack is added as "+X" prefix
    prefix := ""
    attack := artifact.MeleeBonus()
    if attack == 0 {
        attack = artifact.RangedAttackBonus()
    }
    if attack == 0 {
        attack = artifact.MagicAttackBonus()
    }
    if attack != 0 {
        prefix = fmt.Sprintf("+%v ", attack)
    }

    // other powers are added as "of X" postfix (only one)
    postfix := ""
    switch {
        case artifact.HasAbilities(): postfix = fmt.Sprintf(" of %v", artifact.LastAbility().Name())
        case artifact.HasSpellCharges():
            spell, charges := artifact.GetSpellCharge()
            postfix = fmt.Sprintf(" of %v x%v", spell.Name, charges)
        case artifact.HasSpellSavePower(): postfix = " of Power"
        case artifact.HasSpellSkillPower(): postfix = " of Wizardry"
        case artifact.HasResistancePower(): postfix = " of Protection"
        case artifact.HasMovementPower(): postfix = " of Speed"
        case artifact.HasToHitPower(): postfix = " of Accuracy"
        case artifact.HasDefensePower(): postfix = " of Defense"
    }

    return prefix + base + postfix
}

func calculateCost(artifact *Artifact, costs map[Power]int) int {
    base := 0
    switch artifact.Type {
        case ArtifactTypeSword: base = 100
        case ArtifactTypeMace: base = 100
        case ArtifactTypeAxe: base = 100
        case ArtifactTypeBow: base = 100
        case ArtifactTypeStaff: base = 300
        case ArtifactTypeWand: base = 200
        case ArtifactTypeMisc: base = 50
        case ArtifactTypeShield: base = 100
        case ArtifactTypeChain: base = 100
        case ArtifactTypePlate: base = 300
    }

    powerCost := 0
    spellCost := 0
    for _, power := range artifact.Powers {
        if power.Type == PowerTypeSpellCharges {
            spellCost += power.Amount * power.Spell.CastCost * 20
        } else {
            value := costs[power]
            // Jewelry doubles numeric attributes, not special abilities.
            if artifact.Type == ArtifactTypeMisc && power.Type >= PowerTypeAttack && power.Type <= PowerTypeResistance {
                value *= 2
            }
            powerCost += value
        }
    }

    return base + powerCost + spellCost
}

// SalvageMana uses the item's face value even when casting was discounted.
func (item *Artifact) SalvageMana() int {
    return item.Cost / 2
}

func makePowersFull(ui *uilib.UI, cache *lbx.LbxCache, imageCache *util.ImageCache, fonts ArtifactFonts, picLow int, picHigh int, powerGroups [][]Power, costs map[Power]int, artifact *Artifact, customName *string, limit int) []*uilib.UIElement {
    var elements []*uilib.UIElement

    // image - keep a loaded catalog image if it is already in this type's range
    if artifact.Image < picLow || artifact.Image > picHigh {
        artifact.Image = picLow
    }

    elements = append(elements, &uilib.UIElement{
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { drawDesign(screen, artifact, picLow, picHigh); return }
            options.GeoM.Translate(float64(7), float64(6))

            /*
            image, _ := imageCache.GetImage("items.lbx", artifact.Image, 0)
            screen.DrawImage(image, &options)
            */

            RenderArtifactImage(screen, imageCache, *artifact, ui.Counter / 8, options)
        },
    })

    leftIndex := 0
    var leftImages []*ebiten.Image
    leftRect := image.Rect(7, 13, 20, 29)
    if !scale.HD {
        leftImages, _ = imageCache.GetImages("spellscr.lbx", 35)
        leftRect = util.ImageRect(5, 24, leftImages[0])
    }
    elements = append(elements, &uilib.UIElement{
        Rect: leftRect,
        PlaySoundLeftClick: true,
        LeftClick: func(element *uilib.UIElement){
            leftIndex = 1
        },
        LeftClickRelease: func(element *uilib.UIElement){
            leftIndex = 0
            artifact.Image = artifact.Image - 1
            if artifact.Image < picLow {
                artifact.Image = picHigh
            }
            artifact.Name = getName(artifact, *customName)
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { uilib.DrawHDButton(screen, element.Rect, "<", leftIndex != 0, 1); return }
            options.GeoM.Translate(float64(leftRect.Min.X), float64(leftRect.Min.Y))
            image := leftImages[leftIndex]
            scale.DrawScaled(screen, image, &options)
        },
    })

    rightIndex := 0
    var rightImages []*ebiten.Image
    rightRect := image.Rect(50, 13, 63, 29)
    if !scale.HD {
        rightImages, _ = imageCache.GetImages("spellscr.lbx", 36)
        rightRect = util.ImageRect(17, 24, rightImages[0])
    }
    elements = append(elements, &uilib.UIElement{
        Rect: rightRect,
        PlaySoundLeftClick: true,
        LeftClick: func(element *uilib.UIElement){
            rightIndex = 1
        },
        LeftClickRelease: func(element *uilib.UIElement){
            rightIndex = 0
            artifact.Image = artifact.Image + 1
            if artifact.Image > picHigh {
                artifact.Image = picLow
            }
            artifact.Name = getName(artifact, *customName)
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { uilib.DrawHDButton(screen, element.Rect, ">", rightIndex != 0, 1); return }
            options.GeoM.Translate(float64(rightRect.Min.X), float64(rightRect.Min.Y))
            image := rightImages[rightIndex]
            scale.DrawScaled(screen, image, &options)
        },
    })

    // name field
    nameRect := image.Rect(65, 18, 154, 35)
    if !scale.HD { nameRect = image.Rect(30, 12, 160, 14 + fonts.NameFont.Height()) }
    nameFocused := false
    artifact.Name = getName(artifact, *customName)
    nameColorSource := ebiten.NewImage(1, 1)
    nameColorSource.Fill(color.RGBA{R: 0xf3, G: 0xb3, B: 0x47, A: 0xff})

    nameEntry := &uilib.UIElement{
        Rect: nameRect,
        GainFocus: func(element *uilib.UIElement){
            nameFocused = true
            ui.FocusElement(element, artifact.Name)
        },
        LoseFocus: func(element *uilib.UIElement){
            nameFocused = false
        },
        TextEntry: func(element *uilib.UIElement, text string) string {
            newName := itemNameInput(text)

            if artifact.Name != newName {
                artifact.Name = newName
                *customName = newName
            }

            return newName
        },
        HandleKeys: func(keys []ebiten.Key){
            u := false
            w := false

            for _, key := range keys {
                if key == ebiten.KeyU {
                    u = true
                }

                if key == ebiten.KeyW {
                    w = true
                }

                if key == ebiten.KeyBackspace {
                    if len(artifact.Name) > 0 {
                        artifact.Name = artifact.Name[0:len(artifact.Name) - 1]
                    }
                }
            }

            if ebiten.IsKeyPressed(ebiten.KeyControl) && w {
                for len(artifact.Name) > 0 && artifact.Name[len(artifact.Name) - 1] != ' ' {
                    artifact.Name = artifact.Name[0:len(artifact.Name) - 1]
                }

                for len(artifact.Name) > 0 && artifact.Name[len(artifact.Name) - 1] == ' ' {
                    artifact.Name = artifact.Name[0:len(artifact.Name) - 1]
                }
            }

            if ebiten.IsKeyPressed(ebiten.KeyControl) && u {
                artifact.Name = ""
            }
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { drawItemName(screen, element.Rect, artifact.Name, nameFocused, ui.Counter); return }
            if nameFocused {
                options.ColorScale.SetR(3)
                options.ColorScale.SetG(3)
            }

            fonts.NameFont.PrintOptions(screen, float64(nameRect.Min.X + 1), float64(nameRect.Min.Y + 1), font.FontOptions{Options: &options, Scale: scale.ScaleAmount}, artifact.Name)

            if nameFocused {
                util.DrawTextCursor(screen, nameColorSource, float64(nameRect.Min.X) + 1 + fonts.NameFont.MeasureTextWidth(artifact.Name, 1), float64(nameRect.Min.Y) + 1, ui.Counter)
            }
        },
    }

    elements = append(elements, nameEntry)

    // powers
    x := 7
    y := 40
    printRight := false
    var layout [][]image.Rectangle
    if scale.HD { layout = attributeLayout(powerGroups) }
    for groupIndex, group := range powerGroups {
        groupSelect := -1

        // goto the next column
        if !scale.HD && y + (fonts.PowerFont.Height() + 1) * len(group) > data.ScreenHeight - 10 {
            y = 40
            x = 170
            printRight = true
        }

        groupRight := printRight

        var lastPower *Power = nil
        for i, power := range group {
            if artifact.ContainsPower(power) {
                groupSelect = i
                last := power
                lastPower = &last
            }
        }

        for i, power := range group {
            var rect image.Rectangle
            if scale.HD {
                rect = layout[groupIndex][i]
            } else {
                w := int(fonts.PowerFont.MeasureTextWidth(power.Name, 1))
                left := x
                if groupRight { left -= w }
                rect = image.Rect(left, y, left+w, y+fonts.PowerFont.Height())
            }
            elements = append(elements, &uilib.UIElement{
                Rect: rect,
                PlaySoundLeftClick: true,
                LeftClick: func(element *uilib.UIElement){
                    if groupSelect != -1 {
                        if groupSelect == i {
                            groupSelect = -1
                            artifact.RemovePower(power)
                            artifact.Name = getName(artifact, *customName)
                            artifact.Cost = calculateCost(artifact, costs)
                            lastPower = nil
                        } else {
                            // something was already selected in this group, so the count doesn't change
                            groupSelect = i
                            artifact.RemovePower(*lastPower)
                            artifact.AddPower(power)
                            artifact.Name = getName(artifact, *customName)
                            artifact.Cost = calculateCost(artifact, costs)
                            lastPower = &power
                        }
                    } else {
                        if artifact.canAddPower(limit) {
                            groupSelect = i
                            artifact.AddPower(power)
                            artifact.Name = getName(artifact, *customName)
                            artifact.Cost = calculateCost(artifact, costs)
                            lastPower = &power
                        } else {
                            ui.AddElement(uilib.MakeErrorElement(ui, cache, imageCache, fmt.Sprintf("This item can hold up to %d powers.", limit), func(){}))
                        }

                    }
                },
                Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                    if scale.HD { drawPowerChoice(screen, element.Rect, power, groupSelect == i); return }
                    // draw in bright yellow if selected
                    var options ebiten.DrawImageOptions

                    if groupSelect == i {
                        options.ColorScale.SetR(3)
                        options.ColorScale.SetG(3)
                    }

                    if groupRight {
                        fonts.PowerFont.PrintOptions(screen, float64(rect.Max.X), float64(rect.Min.Y), font.FontOptions{Justify: font.FontJustifyRight, Options: &options, Scale: scale.ScaleAmount}, power.Name)
                    } else {
                        fonts.PowerFont.PrintOptions(screen, float64(rect.Min.X), float64(rect.Min.Y), font.FontOptions{Options: &options, Scale: scale.ScaleAmount}, power.Name)
                    }
                },
            })

            if !scale.HD { y += fonts.PowerFont.Height() + 1 }
        }

        y += 5
    }

    return elements
}

// for choosing a spell to embed in an item with the spell charges power
func makeSpellChoiceElements(ui *uilib.UI, imageCache *util.ImageCache, fonts ArtifactFonts, spells spellbook.Spells, selected *bool, chosen func(spellbook.Spell, int)) []*uilib.UIElement {
    if scale.HD { return spellInlay(ui, spells, selected, chosen) }
    var elements []*uilib.UIElement

    elements = append(elements, &uilib.UIElement{
        Layer: 1,
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            vector.FillRect(screen, 0, 0, scale.Scale(float32(data.ScreenWidth)), scale.Scale(float32(data.ScreenHeight)), color.RGBA{R: 0, G: 0, B: 0, A: 0x80}, false)

            var options ebiten.DrawImageOptions
            options.GeoM.Translate(float64(28), float64(12))
            background, _ := imageCache.GetImage("spells.lbx", 0, 0)
            scale.DrawScaled(screen, background, &options)

            // print text "Choose a spell to embed in this item"
            fonts.TitleSpellFont.PrintOptions(screen, float64(data.ScreenWidth / 2), float64(2), font.FontOptions{Scale: scale.ScaleAmount, Justify: font.FontJustifyCenter, DropShadow: true}, "Choose a spell to embed in this item")
        },
    })

    xLeft := 47
    xRight := 187
    y := 29

    var pages []spellbook.Spells

    // slice up the spells into chunks of 13
    for i, spell := range spells.Spells {
        if i % 13 == 0 {
            pages = append(pages, spellbook.Spells{})
        }

        pages[len(pages) - 1].AddSpell(spell)
    }

    showPage := 0
    spellFont := fonts.SpellFont

    var pageElements []*uilib.UIElement

    shutdown := func(){
        ui.RemoveElements(elements)
        ui.RemoveElements(pageElements)
    }

    makeSelectChargesElements := func (spell spellbook.Spell, x int, picked func(int)) []*uilib.UIElement {
        var moreElements []*uilib.UIElement

        background, _ := imageCache.GetImage("spellscr.lbx", 37, 0)

        var options ebiten.DrawImageOptions
        options.GeoM.Translate(float64(x), float64(80))

        moreElements = append(moreElements, &uilib.UIElement{
            Layer: 2,
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                scale.DrawScaled(screen, background, &options)

                ax, ay := options.GeoM.Apply(float64(background.Bounds().Dx()) / 2, float64(5))
                spellFont.PrintOptions(screen, ax, ay, font.FontOptions{Scale: scale.ScaleAmount, Justify: font.FontJustifyCenter}, "Charges")
            },
        })

        button0, _ := imageCache.GetImage("spellscr.lbx", 38, 0)

        // 1x, 2x, 3x, 4x
        for i := range 4 {
            buttons, _ := imageCache.GetImages("spellscr.lbx", 38 + i)
            buttonOptions := options
            buttonOptions.GeoM.Translate(float64(button0.Bounds().Dx() * i + 3), float64(14))
            x, y := buttonOptions.GeoM.Apply(0, 0)
            rect := util.ImageRect(int(x), int(y), buttons[0])
            pressed := false
            moreElements = append(moreElements, &uilib.UIElement{
                Layer: 2,
                Rect: rect,
                LeftClick: func(element *uilib.UIElement){
                    pressed = true
                },
                LeftClickRelease: func(element *uilib.UIElement){
                    pressed = false
                    ui.RemoveElements(moreElements)
                    picked(i+1)
                },
                Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                    if pressed {
                        scale.DrawScaled(screen, buttons[1], &buttonOptions)
                    } else {
                        scale.DrawScaled(screen, buttons[0], &buttonOptions)
                    }
                },
            })
        }

        return moreElements
    }

    makePageElements := func () []*uilib.UIElement {
        ui.RemoveElements(pageElements)

        pageElements = nil
        // left page
        for i, spell := range pages[showPage].Spells {
            yPos := y + (spellFont.Height() + 1) * i
            rect := image.Rect(xLeft, yPos, xLeft + int(spellFont.MeasureTextWidth(spell.Name, 1)), yPos + spellFont.Height())

            pickCharges := func (count int) {
                shutdown()
                chosen(spell, count)
            }

            pageElements = append(pageElements, &uilib.UIElement{
                Layer: 1,
                Rect: rect,
                LeftClick: func(element *uilib.UIElement){
                    ui.AddElements(makeSelectChargesElements(spell, xRight, pickCharges))
                },
                Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                    spellFont.PrintOptions(screen, float64(xLeft), float64(yPos), font.FontOptions{Scale: scale.ScaleAmount}, spell.Name)
                },
            })
        }

        // right page
        if showPage + 1 < len(pages) {
            for i, spell := range pages[showPage+1].Spells {
                yPos := y + (spellFont.Height() + 1) * i
                rect := image.Rect(xRight, yPos, xRight + int(spellFont.MeasureTextWidth(spell.Name, 1)), yPos + spellFont.Height())

                pickCharges := func (count int) {
                    shutdown()
                    chosen(spell, count)
                }

                pageElements = append(pageElements, &uilib.UIElement{
                    Layer: 1,
                    Rect: rect,
                    LeftClick: func(element *uilib.UIElement){
                        ui.AddElements(makeSelectChargesElements(spell, xLeft, pickCharges))
                    },
                    Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                        spellFont.PrintOptions(screen, float64(xRight), float64(yPos), font.FontOptions{Scale: scale.ScaleAmount}, spell.Name)
                    },
                })
            }
        }

        return pageElements
    }

    elements = append(elements, makePageElements()...)

    if len(pages) > 2 {
        // TODO: use cool page flip animation from the spellbook code

        // left dogear
        leftEar, _ := imageCache.GetImage("spells.lbx", 1, 0)
        leftRect := util.ImageRect(41, 16, leftEar)
        elements = append(elements, &uilib.UIElement{
            Layer: 1,
            Rect: leftRect,
            LeftClick: func(element *uilib.UIElement){
                if showPage - 2 >= 0 {
                    showPage -= 2
                    ui.AddElements(makePageElements())
                }
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(41, 16)
                scale.DrawScaled(screen, leftEar, &options)
            },
        })

        // right dogear
        rightEar, _ := imageCache.GetImage("spells.lbx", 2, 0)
        rightRect := util.ImageRect(286, 16, rightEar)
        elements = append(elements, &uilib.UIElement{
            Layer: 1,
            Rect: rightRect,
            LeftClick: func(element *uilib.UIElement){
                if showPage + 2 < len(pages) {
                    showPage += 2
                    ui.AddElements(makePageElements())
                }
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(rightRect.Min.X), float64(rightRect.Min.Y))
                scale.DrawScaled(screen, rightEar, &options)
            },
        })
    }

    // X button at bottom to cancel
    cancelRect := image.Rect(0, 0, 18, 24).Add(image.Pt(188, 172))
    elements = append(elements, &uilib.UIElement{
        Rect: cancelRect,
        Layer: 1,
        LeftClick: func(this *uilib.UIElement){
            shutdown()
            *selected = false
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            // vector.StrokeRect(screen, float32(cancelRect.Min.X), float32(cancelRect.Min.Y), float32(cancelRect.Dx()), float32(cancelRect.Dy()), 1, color.RGBA{R: 255, G: 255, B: 255, A: 255}, false)
        },
    })

    return elements
}

func makeAbilityElements(ui *uilib.UI, cache *lbx.LbxCache, imageCache *util.ImageCache, artifact *Artifact, customName *string, fonts ArtifactFonts, powers []Power, compatibilities map[Power]set.Set[ArtifactType], costs map[Power]int, wizard spellbook.Wizard, availableSpells spellbook.Spells, limit int) []*uilib.UIElement {
    var elements []*uilib.UIElement

    var group1 []Power
    var group2 []Power
    var group3 []Power

    for _, power := range powers {
        switch power.Type {
            case PowerTypeAbility1: group1 = append(group1, power)
            case PowerTypeAbility2: group2 = append(group2, power)
            case PowerTypeAbility3: group3 = append(group3, power)
        }
    }

    /*
    minItem := 0
    */
    maxItem := 11

    // currentItem := 0
    y := 39
    x := 200

    // true if the rect is within the bounds of where the abilities should be
    inBounds := func (rect image.Rectangle) bool {
        if scale.HD { return !rect.Empty() }
        if rect.Min.Y >= 39 && rect.Min.Y <= 160 {
            return true
        }

        return false
    }

    totalItems := 0

    for groupNum, group := range [][]Power{group1, group2, group3} {
        groupSelect := -1

        mutuallyExclusive := groupNum == 0 || groupNum == 1

        slices.SortFunc(group, func(a, b Power) int {
            return cmp.Compare(a.Index, b.Index)
        })

        var lastPower *Power = nil
        selected := make([]bool, len(group))
        for i, power := range group {
            if artifact.ContainsPower(power) {
                groupSelect = i
                last := power
                lastPower = &last
                selected[i] = true
            }
        }

        for i, power := range group {
            artifactTypes := compatibilities[power]
            if artifactTypes.Contains(artifact.Type) && wizard.MagicLevel(power.Magic) >= power.Amount {
                totalItems += 1
                var xRect image.Rectangle // HD rows are positioned by scrollAbilities
                if !scale.HD { xRect = image.Rect(x, y, x + int(fonts.PowerFont.MeasureTextWidth(power.Name, 1)), y + fonts.PowerFont.Height()) }
                elements = append(elements, &uilib.UIElement{
                    Rect: xRect,
                    PlaySoundLeftClick: inBounds(xRect),
                    LeftClick: func(element *uilib.UIElement){
                        if !inBounds(element.Rect) {
                            return
                        }

                        if mutuallyExclusive {
                            // can only pick one in the group
                            if groupSelect != -1 {
                                if groupSelect == i {
                                    groupSelect = -1
                                    artifact.RemovePower(power)
                                    artifact.Name = getName(artifact, *customName)
                                    artifact.Cost = calculateCost(artifact, costs)
                                    lastPower = nil
                                } else {
                                    // something was already selected in this group, so the count doesn't change
                                    groupSelect = i
                                    artifact.RemovePower(*lastPower)
                                    artifact.AddPower(power)
                                    artifact.Name = getName(artifact, *customName)
                                    artifact.Cost = calculateCost(artifact, costs)
                                    lastPower = &power
                                }
                            } else {
                                if artifact.canAddPower(limit) {
                                    groupSelect = i
                                    artifact.AddPower(power)
                                    artifact.Name = getName(artifact, *customName)
                                    artifact.Cost = calculateCost(artifact, costs)
                                    lastPower = &power
                                } else {
                                    ui.AddElement(uilib.MakeErrorElement(ui, cache, imageCache, fmt.Sprintf("This item can hold up to %d powers.", limit), func(){}))
                                }

                            }
                        } else {
                            // can pick multiple
                            if selected[i] {
                                artifact.RemovePower(power)
                                artifact.Name = getName(artifact, *customName)
                                artifact.Cost = calculateCost(artifact, costs)
                                selected[i] = false
                            } else if artifact.canAddPower(limit) {
                                selected[i] = true

                                artifact.AddPower(power)
                                artifact.Name = getName(artifact, *customName)
                                artifact.Cost = calculateCost(artifact, costs)
                            } else {
                                ui.AddElement(uilib.MakeErrorElement(ui, cache, imageCache, fmt.Sprintf("This item can hold up to %d powers.", limit), func(){}))
                            }
                        }
                    },
                    Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                        if !inBounds(element.Rect) {
                            return
                        }

                        var options ebiten.DrawImageOptions

                        if scale.HD {
                            drawPowerChoice(screen, element.Rect, power, mutuallyExclusive && groupSelect == i || !mutuallyExclusive && selected[i])
                            return
                        }
                        if (mutuallyExclusive && groupSelect == i) || (!mutuallyExclusive && selected[i]) {
                            options.ColorScale.SetR(3)
                            options.ColorScale.SetG(3)
                        }

                        fonts.PowerFont.PrintOptions(screen, float64(element.Rect.Min.X), float64(element.Rect.Min.Y), font.FontOptions{Scale: scale.ScaleAmount, Options: &options}, power.Name)
                    },
                })

                if !scale.HD { y += fonts.PowerFont.Height() + 1 }
            }
        }

        y += 5
    }

    // spell charges
    if len(availableSpells.Spells) > 0 && (artifact.Type == ArtifactTypeWand || artifact.Type == ArtifactTypeStaff) {
        var xRect image.Rectangle // HD rows are positioned by scrollAbilities
        if !scale.HD { xRect = image.Rect(x, y, x + int(fonts.PowerFont.MeasureTextWidth("Spell Charges", 1)), y + fonts.PowerFont.Height()) }
        selected := artifact.HasSpellCharges()
        totalItems += 1

        addedPower := Power{Type: PowerTypeNone}
        if selected {
            // Premade charges also carry SpellCharges and their source
            // name. RemovePower compares every field of the saved record.
            for _, p := range artifact.Powers {
                if p.Type == PowerTypeSpellCharges {
                    addedPower = p
                    break
                }
            }
        }

        elements = append(elements, &uilib.UIElement{
            Rect: xRect,
            PlaySoundLeftClick: inBounds(xRect),
            LeftClick: func(element *uilib.UIElement){
                if !inBounds(element.Rect) {
                    return
                }

                if !selected && !artifact.canAddPower(limit) {
                    ui.AddElement(uilib.MakeErrorElement(ui, cache, imageCache, fmt.Sprintf("This item can hold up to %d powers.", limit), func(){}))
                    return
                }
                selected = !selected
                if selected {
                    ui.AddElements(makeSpellChoiceElements(ui, imageCache, fonts, availableSpells, &selected, func (spell spellbook.Spell, charges int){
                        addedPower = Power{
                            Type: PowerTypeSpellCharges,
                            Index: 65,
                            Spell: spell,
                            Amount: charges,
                            SpellCharges: charges,
                            Name: fmt.Sprintf("%v x%v", spell.DisplayName(), charges),
                        }
                        artifact.AddPower(addedPower)
                        artifact.Name = getName(artifact, *customName)
                        artifact.Cost = calculateCost(artifact, costs)
                    }))
                } else {
                    artifact.RemovePower(addedPower)
                    addedPower = Power{Type: PowerTypeNone}
                    artifact.Name = getName(artifact, *customName)
                    artifact.Cost = calculateCost(artifact, costs)
                }
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                if !inBounds(element.Rect) {
                    return
                }

                var options ebiten.DrawImageOptions

                if selected {
                    options.ColorScale.SetR(3)
                    options.ColorScale.SetG(3)
                }

                if scale.HD {
                    choice := addedPower
                    if choice.Type == PowerTypeNone {
                        choice = Power{Type: PowerTypeSpellCharges, Name: "Spell Charges"}
                    }
                    drawPowerChoice(screen, element.Rect, choice, selected)
                    return
                }
                if addedPower.Type == PowerTypeSpellCharges {
                    fonts.PowerFont.PrintOptions(screen, float64(element.Rect.Min.X), float64(element.Rect.Min.Y), font.FontOptions{Scale: scale.ScaleAmount, Options: &options}, addedPower.Name)
                } else {
                    fonts.PowerFont.PrintOptions(screen, float64(element.Rect.Min.X), float64(element.Rect.Min.Y), font.FontOptions{Scale: scale.ScaleAmount, Options: &options}, "Spell Charges")
                }
            },
        })
    }

    if scale.HD { return scrollAbilities(elements) }

    // show up/down scroll arrows if there are too many abilities to choose
    if totalItems > maxItem {
        upArrows, _ := imageCache.GetImages("spellscr.lbx", 43)
        downArrows, _ := imageCache.GetImages("spellscr.lbx", 44)

        abilityElements := slices.Clone(elements)

        minItem := 0

        // scrolling is a slight hack in that the elements always exist but they are only displayed
        // if their Rect field is within the bounds of the scroll window.
        // scrolling mutates the Y values of the Rect fields of the elements, so that scrolling up means
        // all Y values go up by some value, and scrolling down means all Y values go down by some value.
        // The play sound has to be manually enabled/disabled based on whether the element is in view

        doScroll := func (direction int) {
            move := direction * fonts.PowerFont.Height()
            for _, element := range abilityElements {
                element.Rect.Min.Y += move
                element.Rect.Max.Y += move

                element.PlaySoundLeftClick = inBounds(element.Rect)
            }
        }

        scrollUp := func() {
            if minItem > 0 {
                doScroll(1)
                minItem -= 1
            }
        }

        scrollDown := func() {
            if minItem < totalItems - maxItem {
                doScroll(-1)
                minItem += 1
            }
        }

        upX := 308
        upY := 43
        upPressed := false
        elements = append(elements, &uilib.UIElement{
            Rect: util.ImageRect(upX, upY, upArrows[0]),
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(upX), float64(upY))

                var image *ebiten.Image
                if upPressed {
                    image = upArrows[1]
                } else {
                    image = upArrows[0]
                }

                scale.DrawScaled(screen, image, &options)
            },
            PlaySoundLeftClick: true,
            LeftClick: func(element *uilib.UIElement){
                upPressed = true
            },
            LeftClickRelease: func(element *uilib.UIElement){
                upPressed = false

                scrollUp()
            },
        })

        downX := upX
        downY := 165
        downPressed := false
        elements = append(elements, &uilib.UIElement{
            Rect: util.ImageRect(downX, downY, downArrows[0]),
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(downX), float64(downY))

                var image *ebiten.Image
                if downPressed {
                    image = downArrows[1]
                } else {
                    image = downArrows[0]
                }
                scale.DrawScaled(screen, image, &options)
            },
            PlaySoundLeftClick: true,
            LeftClick: func(element *uilib.UIElement){
                downPressed = true
            },
            LeftClickRelease: func(element *uilib.UIElement){
                downPressed = false
                scrollDown()
            },
        })

        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(200, 39, (200 + 110), 170),
            Scroll: func (element *uilib.UIElement, x float64, y float64) {
                if y < 0 {
                    scrollDown()
                } else if y > 0 {
                    scrollUp()
                }
            },
        })
    }

    return elements
}

type ArtifactFonts struct {
    PowerFont *font.Font
    PowerFontWhite *font.Font
    NameFont *font.Font
    TitleSpellFont *font.Font
    SpellFont *font.Font
}

func makeFonts(cache *lbx.LbxCache) ArtifactFonts {
    if scale.HD { return ArtifactFonts{} }
    loader, err := fontslib.Loader(cache)
    if err != nil {
        log.Printf("Unable to read fonts: %v", err)
        return ArtifactFonts{}
    }

    return ArtifactFonts{
        PowerFont: loader(fontslib.PowerFont1),
        PowerFontWhite: loader(fontslib.PowerFontWhite),
        NameFont: loader(fontslib.NormalFont),
        TitleSpellFont: loader(fontslib.TitleFontOrange),
        SpellFont: loader(fontslib.SpellFont2),
    }
}

// ShowCreateArtifactScreen returns the item and whether creation was canceled.
func ShowCreateArtifactScreen(yield coroutine.YieldFunc, cache *lbx.LbxCache, creationType CreationScreen, wizard spellbook.Wizard, availableSpells spellbook.Spells, draw *func(*ebiten.Image)) (*Artifact, bool) {
    fonts := makeFonts(cache)

    imageCache := util.MakeImageCache(cache)

    ui := &uilib.UI{
        Cache: cache,
        Draw: func(ui *uilib.UI, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { drawWorkshop(screen); ui.StandardDraw(screen); return }
            background, _ := imageCache.GetImage("spellscr.lbx", 13, 0)
            scale.DrawScaled(screen, background, &options)

            ui.StandardDraw(screen)
        },
    }

    ui.SetElementsFromArray(nil)

    powerEntries, costs, compatibilities, err := ReadPowers(cache)
    if err != nil {
        return nil, true
    }
    powerEntries, availableSpells = forgeChoices(powerEntries, costs, creationType, availableSpells)
    currentArtifact := &Artifact{CatalogIndex: NotPremade, Major: creationType == CreationCreateArtifact}
    var customName string
    var powerElements, abilityElements []*uilib.UIElement

    // Changing type keeps all compatible powers, including charges when
    // switching between staff and wand. Rebuild selection state from the item.
    updatePowers := func(kind ArtifactType){
        ui.RemoveElements(powerElements)
        ui.RemoveElements(abilityElements)
        FilterPowersForType(currentArtifact, kind, compatibilities)
        low, high := ImageRange(kind)
        currentArtifact.Image = low
        currentArtifact.Name = getName(currentArtifact, customName)
        currentArtifact.Cost = calculateCost(currentArtifact, costs)
        groups := groupPowers(powerEntries, compatibilities, kind)
        powerElements = makePowersFull(ui, cache, &imageCache, fonts, low, high, groups, costs, currentArtifact, &customName, maxCraftedPowers)
        abilityElements = makeAbilityElements(ui, cache, &imageCache, currentArtifact, &customName, fonts, powerEntries, compatibilities, costs, wizard, availableSpells, maxCraftedPowers)
        ui.AddElements(powerElements)
        ui.AddElements(abilityElements)
    }

    updatePowers(ArtifactTypeSword)
    addCategories(ui, &imageCache, func() ArtifactType { return currentArtifact.Type }, updatePowers)

    // the final artifact cost can be cached because the final cost is only a function of the base artifact cost
    artifactCost := functional.Memoize(func (cost int) int {
        spellName := ""
        switch creationType {
            case CreationEnchantItem: spellName = "Enchant Item"
            case CreationCreateArtifact: spellName = "Create Artifact"
        }
        spell := spellbook.Spell{
            Name: spellName,
            OverrideCost: cost,
            Magic: data.ArcaneMagic,
            Eligibility: spellbook.EligibilityOverlandOnly,
            Section: spellbook.SectionSpecial,
        }

        return spellbook.ComputeSpellCost(wizard, spell, false, false)
    })

    ui.AddElement(&uilib.UIElement{
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            if scale.HD { drawCreationCost(screen, currentArtifact, artifactCost(currentArtifact.Cost)); return }
            fonts.PowerFontWhite.PrintOptions(screen, 198, 185, font.FontOptions{Scale: scale.ScaleAmount}, fmt.Sprintf("Cost: %v", artifactCost(currentArtifact.Cost)))
        },
    })

    quit := false
    canceled := false

    var okButtons []*ebiten.Image
    okIndex := 0
    okRect := image.Rect(267, 175, 310, 193)
    if !scale.HD {
        okButtons, _ = imageCache.GetImages("spellscr.lbx", 24)
        okRect = util.ImageRect(281, 180, okButtons[0])
    } else {
        ui.AddElement(workshopBack(image.Rect(219, 175, 262, 193), "Cancel", 0, func(){
            quit, canceled = true, true
        }))
    }
    ui.AddElement(&uilib.UIElement{
        Rect: okRect,
        PlaySoundLeftClick: true,
        LeftClick: func(element *uilib.UIElement){
            okIndex = 1
        },
        LeftClickRelease: func(element *uilib.UIElement){
            okIndex = 0

            if strings.TrimSpace(currentArtifact.Name) == "" {
                ui.AddElement(uilib.MakeErrorElement(ui, cache, &imageCache, "An item must have a name", func(){}))
                return
            }

            if len(currentArtifact.Powers) == 0 {
                group := uilib.MakeGroup()
                yes := func(){
                    quit = true
                    canceled = true
                    ui.RemoveGroup(group)
                }

                no := func(){
                    ui.RemoveGroup(group)
                }

                group.AddElements(uilib.MakeConfirmDialog(group, cache, &imageCache, "This item has no powers. Do you wish to abort the enchantment?", true, yes, no))
                ui.AddGroup(group)
                return
            }

            quit = true
        },
        Draw: func(element *uilib.UIElement, screen *ebiten.Image){
            var options ebiten.DrawImageOptions
            if scale.HD { uilib.DrawHDButton(screen, element.Rect, "OK", okIndex != 0, 1); return }
            options.GeoM.Translate(float64(okRect.Min.X), float64(okRect.Min.Y))
            image := okButtons[okIndex]
            scale.DrawScaled(screen, image, &options)
        },
    })

    *draw = func(screen *ebiten.Image) {
        ui.Draw(ui, screen)
    }

    for !quit {
        ui.StandardUpdate()
        yield()
    }

    ui.UnfocusElement()

    currentArtifact.Requirements = RequirementsFromPowers(currentArtifact.Powers)
    return currentArtifact, canceled
}

// unrestrictedWizard satisfies spellbook.Wizard with 11 books in every
// realm so the Default Item Editor lists every compatible power, the way
// ITEMMAKE does (it is a data editor, not a spell).
type unrestrictedWizard struct {
}

func (unrestrictedWizard) MagicLevel(kind data.MagicType) int {
    return 11
}

func (unrestrictedWizard) RetortEnabled(retort data.Retort) bool {
    return false
}

// ShowDefaultItemEditor is the in-game ITEMMAKE replacement. It edits the
// premade catalog in place (availability is unchanged) and returns when
// the player clicks OK. draw is set each frame like ShowCreateArtifactScreen.
func ShowDefaultItemEditor(yield coroutine.YieldFunc, cache *lbx.LbxCache, catalog *Catalog, availableSpells spellbook.Spells, draw *func(*ebiten.Image)) {
    if catalog == nil || catalog.Len() == 0 {
        return
    }

    fonts := makeFonts(cache)

    imageCache := util.MakeImageCache(cache)

    ui := &uilib.UI{
        Cache: cache,
        Draw: func(ui *uilib.UI, screen *ebiten.Image){
            if scale.HD {
                drawWorkshop(screen)
                ui.StandardDraw(screen)
                return
            }
            var options ebiten.DrawImageOptions
            background, _ := imageCache.GetImage("spellscr.lbx", 13, 0)
            scale.DrawScaled(screen, background, &options)

            ui.StandardDraw(screen)
        },
    }

    ui.SetElementsFromArray(nil)

    powerEntries, costs, compatibilities, err := ReadPowers(cache)
    if err != nil {
        log.Printf("Unable to read item powers: %v", err)
        return
    }

    wizard := unrestrictedWizard{}

    currentIndex := 0
    customName := ""
    var currentArtifact, loaded *Artifact
    var powerElements []*uilib.UIElement
    var abilityElements []*uilib.UIElement

    commitCurrent := func(){
        if currentArtifact == nil {
            return
        }

        // Merely turning a page must not normalize costs or requirements
        // on a premade item. Keep the original pointer for items in use.
        if scale.HD {
            if !prepareCatalogEdit(currentArtifact, loaded, catalog.Slots[currentIndex], customName, costs) {
                return
            }
        } else {
            currentArtifact.Name = getName(currentArtifact, customName)
            currentArtifact.Cost = calculateCost(currentArtifact, costs)
            currentArtifact.Requirements = RequirementsFromPowers(currentArtifact.Powers)
        }
        catalog.Replace(currentIndex, currentArtifact)
    }

    // Some shipped designs already exceed the wizard's crafting limit.
    // The development catalog can replace their powers without enlarging them.
    limit := maxCraftedPowers
    var refreshPowers func()
    refreshPowers = func(){
        ui.RemoveElements(powerElements)
        ui.RemoveElements(abilityElements)

        if currentArtifact == nil {
            powerElements = nil
            abilityElements = nil
            return
        }

        picLow, picHigh := ImageRange(currentArtifact.Type)
        ClampImageToType(currentArtifact)
        groups := groupPowers(powerEntries, compatibilities, currentArtifact.Type)
        powerElements = makePowersFull(ui, cache, &imageCache, fonts, picLow, picHigh, groups, costs, currentArtifact, &customName, limit)
        abilityElements = makeAbilityElements(ui, cache, &imageCache, currentArtifact, &customName, fonts, powerEntries, compatibilities, costs, wizard, availableSpells, limit)
        ui.AddElements(powerElements)
        ui.AddElements(abilityElements)
    }

    loadIndex := func(index int){
        if catalog.Len() == 0 {
            return
        }

        if index < 0 {
            index = catalog.Len() - 1
        }
        if index >= catalog.Len() {
            index = 0
        }

        currentIndex = index
        currentArtifact = CloneArtifact(catalog.Slots[index])
        if currentArtifact == nil {
            currentArtifact = &Artifact{Type: ArtifactTypeSword, CatalogIndex: index}
        }
        NormalizePowers(currentArtifact, powerEntries)
        limit = max(maxCraftedPowers, len(currentArtifact.Powers))
        customName = currentArtifact.Name
        refreshPowers()
        loaded = CloneArtifact(currentArtifact)
    }

    addCategories(ui, &imageCache, func() ArtifactType { return currentArtifact.Type }, func(item ArtifactType){
        FilterPowersForType(currentArtifact, item, compatibilities)
        ClampImageToType(currentArtifact)
        currentArtifact.Name = getName(currentArtifact, customName)
        refreshPowers()
    })

    quit := false
    if scale.HD {
        addCatalogBar(ui, catalog.Len(), func() (*Artifact, int, int, int) {
            cost := loaded.Cost
            if !sameDesign(currentArtifact, loaded) { cost = calculateCost(currentArtifact, costs) }
            return currentArtifact, currentIndex, cost, limit
        }, func(delta int){
            commitCurrent()
            if delta == 0 {
                quit = true
            } else {
                loadIndex(currentIndex + delta)
            }
        })
    } else {
        ui.AddElement(&uilib.UIElement{
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                cost := 0
                if currentArtifact != nil {
                    cost = calculateCost(currentArtifact, costs)
                }
                fonts.PowerFontWhite.PrintOptions(screen, 198, 185, font.FontOptions{Scale: scale.ScaleAmount}, fmt.Sprintf("Cost: %v", cost))
            },
        })

        leftImages, _ := imageCache.GetImages("spellscr.lbx", 35)
        rightImages, _ := imageCache.GetImages("spellscr.lbx", 36)

        itemLeftIndex := 0
        itemLeftRect := util.ImageRect(40, 24, leftImages[0])
        ui.AddElement(&uilib.UIElement{
            Rect: itemLeftRect,
            PlaySoundLeftClick: true,
            LeftClick: func(element *uilib.UIElement){
                itemLeftIndex = 1
            },
            LeftClickRelease: func(element *uilib.UIElement){
                itemLeftIndex = 0
                commitCurrent()
                loadIndex(currentIndex - 1)
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(itemLeftRect.Min.X), float64(itemLeftRect.Min.Y))
                scale.DrawScaled(screen, leftImages[itemLeftIndex], &options)
            },
        })

        itemRightIndex := 0
        itemRightRect := util.ImageRect(118, 24, rightImages[0])
        ui.AddElement(&uilib.UIElement{
            Rect: itemRightRect,
            PlaySoundLeftClick: true,
            LeftClick: func(element *uilib.UIElement){
                itemRightIndex = 1
            },
            LeftClickRelease: func(element *uilib.UIElement){
                itemRightIndex = 0
                commitCurrent()
                loadIndex(currentIndex + 1)
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(itemRightRect.Min.X), float64(itemRightRect.Min.Y))
                scale.DrawScaled(screen, rightImages[itemRightIndex], &options)
            },
        })

        ui.AddElement(&uilib.UIElement{
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                fonts.NameFont.PrintOptions(screen, 80, 25, font.FontOptions{Scale: scale.ScaleAmount, Justify: font.FontJustifyCenter}, fmt.Sprintf("Item #%v", currentIndex + 1))
            },
        })

        okButtons, _ := imageCache.GetImages("spellscr.lbx", 24)
        okIndex := 0
        okRect := util.ImageRect(281, 180, okButtons[0])
        ui.AddElement(&uilib.UIElement{
            Rect: okRect,
            PlaySoundLeftClick: true,
            LeftClick: func(element *uilib.UIElement){
                okIndex = 1
            },
            LeftClickRelease: func(element *uilib.UIElement){
                okIndex = 0
                commitCurrent()
                quit = true
            },
            Draw: func(element *uilib.UIElement, screen *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(okRect.Min.X), float64(okRect.Min.Y))
                scale.DrawScaled(screen, okButtons[okIndex], &options)
            },
        })
    }

    loadIndex(0)

    *draw = func(screen *ebiten.Image) {
        ui.Draw(ui, screen)
    }

    for !quit {
        ui.StandardUpdate()
        yield()
    }

    ui.UnfocusElement()
}
