package setup

import (
    "fmt"
    "math"
    "math/rand/v2"
    "image"
    "image/color"
    "log"
    "slices"
    "strings"

    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/lib/font"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
    "github.com/kazzmir/master-of-magic/game/magic/draw"
    "github.com/kazzmir/master-of-magic/game/magic/util"
    fontslib "github.com/kazzmir/master-of-magic/game/magic/fonts"
    "github.com/kazzmir/master-of-magic/game/magic/inputmanager"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
    uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
    helplib "github.com/kazzmir/master-of-magic/game/magic/help"
    _ "github.com/hajimehoshi/ebiten/v2/vector"

    "github.com/hajimehoshi/ebiten/v2"
)

const (
    MaxPicks = 11
    MaxRetorts = 6
    MaxBooks = 13 // includes treasure, across all realms
)

type WizardSlot struct {
    Name string
    // the block that the wizard's name is printed on in the ui
    Background int
    Base data.WizardBase
    // the portrait of the wizard shown when the user's cursor is on top of their name
    Portrait int
    Books []data.WizardBook
    ExtraRetort data.Retort
}

// some abilities can only be selected if other properties of the wizard are set
func SatisifiedDependencies(retort data.Retort, wizard *WizardCustom) bool {
    switch retort {
        case data.RetortAlchemy: return true
        case data.RetortWarlord: return true
        case data.RetortChanneler: return true
        case data.RetortArchmage:
            // need at least 4 books of some magic type
            for _, book := range wizard.Books {
                if book.Count >= 4 {
                    return true
                }
            }
            return false
        case data.RetortArtificer: return true
        case data.RetortConjurer: return true
        case data.RetortSageMaster:
            // need at least 2 books of different magic types
            count := 0
            for _, book := range wizard.Books {
                if book.Count > 0 {
                    count += 1
                }
            }
            return count >= 2
        case data.RetortMyrran: return true
        case data.RetortDivinePower: return wizard.MagicLevel(data.LifeMagic) >= 4
        case data.RetortFamous: return true
        case data.RetortRunemaster:
            // need at least 3 books of different magic types with 2 picks per type
            count := 0
            for _, book := range wizard.Books {
                if book.Count >= 2 {
                    count += 1
                }
            }
            return count >= 3
        case data.RetortCharismatic: return true
        case data.RetortChaosMastery: return wizard.MagicLevel(data.ChaosMagic) >= 4
        case data.RetortNatureMastery: return wizard.MagicLevel(data.NatureMagic) >= 4
        case data.RetortSorceryMastery: return wizard.MagicLevel(data.SorceryMagic) >= 4
        case data.RetortInfernalPower: return wizard.MagicLevel(data.DeathMagic) >= 4
        case data.RetortManaFocusing:
            // need at least 4 books of some magic type
            for _, book := range wizard.Books {
                if book.Count >= 4 {
                    return true
                }
            }
            return false
        case data.RetortNodeMastery:
            // one pick in chaos, nature, and sorcery
            return wizard.MagicLevel(data.ChaosMagic) >= 1 && wizard.MagicLevel(data.NatureMagic) >= 1 && wizard.MagicLevel(data.SorceryMagic) >= 1
        case data.RetortNone: return true
    }

    return true
}

type NewWizardScreenState int

const (
    NewWizardScreenStateSelectWizard NewWizardScreenState = iota
    NewWizardScreenStateCustomPicture
    NewWizardScreenStateCustomName
    NewWizardScreenStateCustomBooks
    NewWizardScreenStateSelectSpells
    NewWizardScreenStateSelectRace
    NewWizardScreenStateSelectBanner
    NewWizardScreenStateFinished
    NewWizardScreenStateCanceled
    NewWizardScreenStateSelectPreset
)

func (state NewWizardScreenState) String() string {
    switch state {
        case NewWizardScreenStateSelectWizard: return "select wizard"
        case NewWizardScreenStateSelectPreset: return "select preset"
        case NewWizardScreenStateCustomPicture: return "custom picture"
        case NewWizardScreenStateCustomName: return "custom name"
        case NewWizardScreenStateCustomBooks: return "custom books"
        case NewWizardScreenStateSelectSpells: return "select spells"
        case NewWizardScreenStateSelectRace: return "select race"
        case NewWizardScreenStateSelectBanner: return "select banner"
        case NewWizardScreenStateFinished: return "finished"
    }

    return "?"
}

func DefaultWizardSlots() []WizardSlot {
    return []WizardSlot{
        WizardSlot{
            Name: "Merlin",
            Background: 9,
            Portrait: 0,
            Base: data.WizardMerlin,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.LifeMagic, Count: 5},
                data.WizardBook{Magic: data.NatureMagic, Count: 5},
            },
            ExtraRetort: data.RetortSageMaster,
        },
        WizardSlot{
            Name: "Raven",
            Background: 10,
            Portrait: 1,
            Base: data.WizardRaven,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.SorceryMagic, Count: 6},
                data.WizardBook{Magic: data.NatureMagic, Count: 5},
            },
            ExtraRetort: data.RetortNone,
        },
        WizardSlot{
            Name: "Sharee",
            Background: 11,
            Portrait: 2,
            Base: data.WizardSharee,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.DeathMagic, Count: 5},
                data.WizardBook{Magic: data.ChaosMagic, Count: 5},
            },
            ExtraRetort: data.RetortConjurer,
        },
        WizardSlot{
            Name: "Lo Pan",
            Background: 12,
            Portrait: 3,
            Base: data.WizardLoPan,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.SorceryMagic, Count: 5},
                data.WizardBook{Magic: data.ChaosMagic, Count: 5},
            },
            ExtraRetort: data.RetortChanneler,
        },
        WizardSlot{
            Name: "Jafar",
            Background: 13,
            Portrait: 4,
            Base: data.WizardJafar,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.SorceryMagic, Count: 10},
            },
            ExtraRetort: data.RetortAlchemy,
        },
        WizardSlot{
            Name: "Oberic",
            Background: 14,
            Portrait: 5,
            Base: data.WizardOberic,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.NatureMagic, Count: 5},
                data.WizardBook{Magic: data.ChaosMagic, Count: 5},
            },
            ExtraRetort: data.RetortManaFocusing,
        },
        WizardSlot{
            Name: "Rjak",
            Background: 15,
            Portrait: 6,
            Base: data.WizardRjak,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.DeathMagic, Count: 9},
            },
            ExtraRetort: data.RetortInfernalPower,
        },
        WizardSlot{
            Name: "Sss'ra",
            Background: 16,
            Portrait: 7,
            Base: data.WizardSssra,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.LifeMagic, Count: 4},
                data.WizardBook{Magic: data.ChaosMagic, Count: 4},
            },
            ExtraRetort: data.RetortMyrran,
        },
        WizardSlot{
            Name: "Tauron",
            Background: 17,
            Portrait: 8,
            Base: data.WizardTauron,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.ChaosMagic, Count: 10},
            },
            ExtraRetort: data.RetortChaosMastery,
        },
        WizardSlot{
            Name: "Freya",
            Background: 18,
            Portrait: 9,
            Base: data.WizardFreya,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.NatureMagic, Count: 10},
            },
            ExtraRetort: data.RetortNatureMastery,
        },
        WizardSlot{
            Name: "Horus",
            Background: 19,
            Portrait: 10,
            Base: data.WizardHorus,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.LifeMagic, Count: 5},
                data.WizardBook{Magic: data.SorceryMagic, Count: 5},
            },
            ExtraRetort: data.RetortArchmage,
        },
        WizardSlot{
            Name: "Ariel",
            Background: 20,
            Portrait: 11,
            Base: data.WizardAriel,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.LifeMagic, Count: 10},
            },
            ExtraRetort: data.RetortCharismatic,
        },
        WizardSlot{
            Name: "Tlaloc",
            Background: 21,
            Portrait: 12,
            Base: data.WizardTlaloc,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.NatureMagic, Count: 4},
                data.WizardBook{Magic: data.DeathMagic, Count: 5},
            },
            ExtraRetort: data.RetortWarlord,
        },
        WizardSlot{
            Name: "Kali",
            Background: 22,
            Portrait: 13,
            Base: data.WizardKali,
            Books: []data.WizardBook{
                data.WizardBook{Magic: data.SorceryMagic, Count: 5},
                data.WizardBook{Magic: data.DeathMagic, Count: 5},
            },
            ExtraRetort: data.RetortArtificer,
        },
        WizardSlot{
            Name: "Custom",
            Background: 23,
            Books: nil,
        },
    }
}

type WizardCustom struct {
    Name string
    // FIXME: remove portrait
    Portrait int
    Base data.WizardBase
    Retorts []data.Retort
    Books []data.WizardBook
    StartingSpells spellbook.Spells
    StartingResearch spellbook.Spells // additional realm spells, never known at start
    Race data.Race
    Banner data.BannerType
}

func (wizard *WizardCustom) MostBooks() data.MagicType {
    max := 0
    kind := data.LifeMagic

    for _, book := range wizard.Books {
        if book.Count > max {
            max = book.Count
            kind = book.Magic
        }
    }

    return kind
}

/* total number of all magic books combined
 */
func (wizard *WizardCustom) TotalBooks() int {
    count := 0
    for _, book := range wizard.Books {
        count += book.Count
    }

    return count
}

// Trading, loot and captured research require a minimum number of books,
// even for a spell outside the wizard's original research library.
func (wizard *WizardCustom) CanAcquireSpell(spell spellbook.Spell) bool {
    if !spell.Valid() || spell.IsSpellOfMastery() || spell.Name == "Spell of Return" {
        return false
    }
    if spell.Magic == data.ArcaneMagic {
        return true
    }
    return wizard.MagicLevel(spell.Magic) >= max(1, int(spell.Rarity))
}

func (wizard *WizardCustom) RetortEnabled(ability data.Retort) bool {
    for _, check := range wizard.Retorts {
        if check == ability {
            return true
        }
    }

    return false
}

// Treasure ignores creation prerequisites but still respects the six slots.
func (wizard *WizardCustom) EnableRetort(retort data.Retort){
    if retort >= data.RetortAlchemy && retort < data.RetortNone &&
        len(wizard.Retorts) < MaxRetorts && !wizard.RetortEnabled(retort) {
        wizard.Retorts = append(wizard.Retorts, retort)
    }
}

func (wizard *WizardCustom) canSelectRetort(retort data.Retort, remaining int) bool {
    return retort >= data.RetortAlchemy && retort < data.RetortNone &&
        len(wizard.Retorts) < MaxRetorts && retort.PickCost() <= remaining &&
        SatisifiedDependencies(retort, wizard)
}

func (wizard *WizardCustom) ToggleRetort(retort data.Retort, picksLeft int){
    if i := slices.Index(wizard.Retorts, retort); i >= 0 {
        wizard.Retorts = slices.Delete(wizard.Retorts, i, i + 1)
    } else if wizard.canSelectRetort(retort, picksLeft) {
        wizard.EnableRetort(retort)
    }
}

func (wizard *WizardCustom) AddMagicLevel(kind data.MagicType, count int){
    for i := range wizard.Books {
        if wizard.Books[i].Magic == kind {
            wizard.Books[i].Count += count
            return
        }
    }

    wizard.Books = append(wizard.Books, data.WizardBook{
        Magic: kind,
        Count: count,
    })
}

func (wizard *WizardCustom) SetMagicLevel(kind data.MagicType, count int){
    var out []data.WizardBook

    found := false

    for _, book := range wizard.Books {
        if book.Magic == kind {
            found = true
            if count != 0 {
                book.Count = count
                out = append(out, book)
            }
        } else {
            out = append(out, book)
        }
    }

    if !found && count > 0 {
        out = append(out, data.WizardBook{
            Magic: kind,
            Count: count,
        })
    }

    wizard.Books = out
}

// number of books for the given magic type
func (wizard *WizardCustom) MagicLevel(kind data.MagicType) int {
    for _, book := range wizard.Books {
        if book.Magic == kind {
            return book.Count
        }
    }

    return 0
}

type NewWizardFonts struct {
    Font *font.Font
    AbilityFont *font.Font
    AbilityFontSelected *font.Font
    AbilityFontAvailable *font.Font
    ErrorFont *font.Font
    NameFont *font.Font
    NameFontBright *font.Font
    SelectFont *font.Font
}

func MakeNewWizardFonts(cache *lbx.LbxCache) NewWizardFonts {
    loader, err := fontslib.Loader(cache)
    if err != nil {
        log.Printf("Unable to load fonts: %v", err)
        return NewWizardFonts{}
    }

    fontLbx, err := cache.GetLbxFile("fonts.lbx")
    if err != nil {
        return NewWizardFonts{}
    }

    fonts, err := font.ReadFonts(fontLbx, 0)
    if err != nil {
        return NewWizardFonts{}
    }

    // FIXME: this is a fudged palette to look like the original, but its probably slightly wrong
    brightYellowPalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        // orangish
        color.RGBA{R: 0xff, G: 0xaa, B: 0x00, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    // FIXME: also a fudged palette
    whitishPalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0xc6, G: 0x9d, B: 0x65, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    pickPalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0xc6, G: 0x9d, B: 0x65, A: 0xff},
        color.RGBA{R: 0xc6, G: 0x9d, B: 0x65, A: 0xff},
        color.RGBA{R: 0xc6, G: 0x9d, B: 0x65, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    transparentPalette := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: uint8(math.Round(0xc6 * 0.3)), G: uint8(math.Round(0x9d * 0.3)), B: uint8(math.Round(0x65 * 0.3)), A: uint8(math.Round(0xff * 0.3))},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    abilityFont := font.MakeOptimizedFontWithPalette(fonts[0], transparentPalette)
    abilityFontSelected := font.MakeOptimizedFontWithPalette(fonts[0], brightYellowPalette)
    abilityFontAvailable := font.MakeOptimizedFontWithPalette(fonts[0], whitishPalette)

    // FIXME: use a monochrome color scheme, light-brownish
    nameFont := font.MakeOptimizedFont(fonts[3])
    nameFontBright := font.MakeOptimizedFontWithPalette(fonts[3], pickPalette)

    // FIXME: this should be a fade from bright yellow to dark yellow/orange
    yellowFade := color.Palette{
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
        color.RGBA{R: 0xb2, G: 0x8c, B: 0x05, A: 0xff},
        color.RGBA{R: 0xc9, G: 0xa1, B: 0x26, A: 0xff},
        color.RGBA{R: 0xff, G: 0xd3, B: 0x5b, A: 0xff},
        color.RGBA{R: 0xff, G: 0xe8, B: 0x6f, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
    }

    errorFont := font.MakeOptimizedFontWithPalette(fonts[4], yellowFade)

    return NewWizardFonts{
        Font: font.MakeOptimizedFont(fonts[3]),
        AbilityFont: abilityFont,
        AbilityFontSelected: abilityFontSelected,
        AbilityFontAvailable: abilityFontAvailable,
        NameFont: nameFont,
        NameFontBright: nameFontBright,
        ErrorFont: errorFont,
        SelectFont: loader(fontslib.TitleYellowFont),
    }
}

type UIFunc func() (NewWizardScreenState, *uilib.UI)

type NewWizardScreen struct {
    LbxCache *lbx.LbxCache

    LbxFonts []*font.LbxFont
    Fonts NewWizardFonts

    WizardSlots []WizardSlot
    ImageCache util.ImageCache

    Spells spellbook.Spells

    Help helplib.Help

    UI *uilib.UI

    BooksOrderSeed1 uint64
    BooksOrderSeed2 uint64

    State NewWizardScreenState

    CustomWizard WizardCustom
    // Going back to the presets should not destroy a custom build.
    customDraft WizardCustom
    presetDir string

    CurrentWizard int
    Active bool

    counter uint64
}

func (screen *NewWizardScreen) MakeCustomNameUI(previousUI UIFunc, selectRace bool) *uilib.UI {
    portraitX := 24
    portraitY := 10

    nameX := 75
    nameY := 120

    nextUI := func() {

        before := func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateCustomName, screen.MakeCustomNameUI(previousUI, selectRace)
        }

        if selectRace {
            screen.State = NewWizardScreenStateCustomBooks
            screen.UI = screen.MakeCustomWizardBooksUI(before)
        } else {
            screen.State = NewWizardScreenStateSelectRace
            screen.UI = screen.MakeSelectRaceUI(before)
        }
    }

    ui := &uilib.UI{
        Elements: make(map[uilib.UILayer][]*uilib.UIElement),
        Draw: func(this *uilib.UI, window *ebiten.Image){
            var options ebiten.DrawImageOptions
            background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
            window.DrawImage(background, scale.ScaleOptions(options))

            options.GeoM.Translate(float64(portraitX), float64(portraitY))
            portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
            window.DrawImage(portrait, scale.ScaleOptions(options))
            screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.CustomWizard.Name)
            screen.Fonts.SelectFont.PrintOptions(window, 245, 2, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Wizard's Name")

            options.GeoM.Reset()
            options.GeoM.Translate(184, 20)
            nameBox, _ := screen.ImageCache.GetImage("newgame.lbx", 40, 0)
            window.DrawImage(nameBox, scale.ScaleOptions(options))

            name := screen.CustomWizard.Name

            // add blinking _ to show cursor position
            if (screen.counter / 30) % 2 == 0 {
                name += "_"
            }

            screen.Fonts.NameFontBright.PrintOptions(window, 195, 39, font.FontOptions{Scale: scale.ScaleAmount}, name)

            if len(screen.CustomWizard.Books) > 0 {
                options.GeoM.Reset()
                options.GeoM.Translate(34, 135)
                draw.DrawBooks(window, options, &screen.ImageCache, screen.CustomWizard.Books, screen.BooksOrderRandom())
            }

            screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, JoinAbilities(screen.CustomWizard.Retorts))

            return
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    if scale.HD { screen.UI.UnfocusElement() }
                    screen.State, screen.UI = previousUI()
                }
            }
        },
    }

    nameRect := image.Rect(184, 20, 184 + 128, 60)

    nameElement := &uilib.UIElement{
        Rect: nameRect,
        LeftClick: func(this *uilib.UIElement){},
        TextEntry: func(this *uilib.UIElement, text string) string {
            screen.CustomWizard.Name = limitWizardName(text)
            return screen.CustomWizard.Name
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    screen.State, screen.UI = previousUI()
                    return
                }
                if key == ebiten.KeyEnter && strings.TrimSpace(screen.CustomWizard.Name) != "" {
                    ui.UnfocusElement()
                    nextUI()
                    return
                }
            }
        },
        // Emulating the original game behavior
        NotLeftClicked: func(element *uilib.UIElement) {
            if len(screen.CustomWizard.Name) > 0 {
                ui.UnfocusElement()
                nextUI()
            }
        },
    }

    ui.AddElement(nameElement)
    if scale.HD {
        screen.hdNaming(ui, nameElement, nextUI)
        ui.FocusName(nameElement, screen.CustomWizard.Name, screen.CustomWizard.Name == screen.WizardSlots[screen.portraitIndex()].Name)
    } else {
        ui.FocusElement(nameElement, screen.CustomWizard.Name)
    }

    return ui
}

func (screen *NewWizardScreen) MakeCustomPictureUI(previousUI UIFunc) *uilib.UI {
    if scale.HD {
        screen.CurrentWizard = screen.portraitIndex()
    } else {
        screen.CustomWizard.Books = nil
        screen.CustomWizard.Retorts = nil
    }

    clickFunc := func(wizard int){
        if scale.HD { screen.choosePortrait(wizard) }
        screen.State = NewWizardScreenStateCustomName
        screen.UI = screen.MakeCustomNameUI(func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateCustomPicture, screen.MakeCustomPictureUI(previousUI)
        }, true)
    }

    insideFunc := func(wizard int){
        if scale.HD {
            screen.CurrentWizard = wizard
            return
        }
        screen.CustomWizard.Portrait = screen.WizardSlots[wizard].Portrait
        screen.CustomWizard.Name = screen.WizardSlots[wizard].Name
        screen.CustomWizard.Base = screen.WizardSlots[wizard].Base
    }

    elements := screen.MakeWizardUIElements(clickFunc, insideFunc)

    ui := &uilib.UI{
        Draw: func(this *uilib.UI, window *ebiten.Image){
            var options ebiten.DrawImageOptions
            background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
            window.DrawImage(background, scale.ScaleOptions(options))

            screen.Fonts.SelectFont.PrintOptions(window, 245, 2, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Select Portrait")

            const portraitX = 24
            const portraitY = 10

            options.GeoM.Reset()
            options.GeoM.Translate(166, 18)
            customPictureBackground, _ := screen.ImageCache.GetImage("newgame.lbx", 39, 0)
            window.DrawImage(customPictureBackground, scale.ScaleOptions(options))

            this.StandardDraw(window)

            portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
            if portrait != nil {
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(portraitX), float64(portraitY))
                window.DrawImage(portrait, scale.ScaleOptions(options))
            }
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    screen.State, screen.UI = previousUI()
                }
            }
        },
    }

    ui.SetElementsFromArray(elements)
    if scale.HD { screen.hdPicker(ui, elements, true) }

    return ui
}

func (screen *NewWizardScreen) MakeWizardUIElements(clickFunc func(wizard int), insideFunc func(wizard int)) []*uilib.UIElement {
    var elements []*uilib.UIElement

    top := 28
    space := 22
    columnSpace := 76

    left := 170

    counter := 0
    for column := 0; column < 2; column += 1 {
        for row := 0; row < 7; row++ {
            wizard := counter
            background, _ := screen.ImageCache.GetImage("newgame.lbx", screen.WizardSlots[counter].Background, 0)
            name := screen.WizardSlots[counter].Name
            counter += 1

            x1 := left + column * columnSpace
            y1 := top + row * space
            x2 := x1 + background.Bounds().Dx()
            y2 := y1 + background.Bounds().Dy()

            elements = append(elements, &uilib.UIElement{
                Rect: image.Rect(x1, y1, x2, y2),
                IsOffsetWhenPressed: true,
                LeftClickRelease: func(element *uilib.UIElement) {
                    clickFunc(wizard)
                },
                Inside: func(this *uilib.UIElement, x int, y int){
                    insideFunc(wizard)
                    // screen.CurrentWizard = wizard
                },
                Draw: func(this *uilib.UIElement, window *ebiten.Image){
                    var options ebiten.DrawImageOptions
                    options.GeoM.Translate(float64(this.Rect.Min.X), float64(this.Rect.Min.Y))
                    scaledOptions := scale.ScaleOptions(options)

                    window.DrawImage(background, scaledOptions)
                    screen.Fonts.Font.PrintOptions(window, float64(this.Rect.Min.X) + float64(background.Bounds().Dx()) / 2, float64(this.Rect.Min.Y + 3), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, name)
                },
            })
        }
    }

    return elements
}

func (screen *NewWizardScreen) MakeSelectWizardUI() *uilib.UI {
    top := 28
    space := 22
    columnSpace := 76

    left := 170

    clickFunc := func(wizard int){
        screen.CustomWizard.Name = screen.WizardSlots[wizard].Name
        screen.CustomWizard.Books = slices.Clone(screen.WizardSlots[wizard].Books)
        screen.CustomWizard.Base = screen.WizardSlots[wizard].Base
        screen.CustomWizard.Retorts = make([]data.Retort, 0)
        screen.CustomWizard.Portrait = screen.WizardSlots[wizard].Portrait
        if screen.WizardSlots[wizard].ExtraRetort != data.RetortNone {
            screen.CustomWizard.Retorts = append(screen.CustomWizard.Retorts, screen.WizardSlots[wizard].ExtraRetort)
        }

        screen.CustomWizard.StartingResearch = spellbook.Spells{}
        screen.CustomWizard.StartingSpells = GetStartingSpells(&screen.CustomWizard, screen.Spells)

        screen.State = NewWizardScreenStateCustomName
        screen.UI = screen.MakeCustomNameUI(func () (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateSelectWizard, screen.MakeSelectWizardUI()
        }, false)
    }

    insideFunc := func(wizard int){
        screen.CurrentWizard = wizard
    }

    elements := screen.MakeWizardUIElements(clickFunc, insideFunc)

    // custom element
    elements = append(elements, (func () *uilib.UIElement {
        background, _ := screen.ImageCache.GetImage("newgame.lbx", screen.WizardSlots[len(elements)].Background, 0)
        x1 := left + columnSpace
        y1 := top + 7 * space
        x2 := x1 + background.Bounds().Dx()
        y2 := y1 + background.Bounds().Dy()

        return &uilib.UIElement{
            Rect: image.Rect(x1, y1, x2, y2),
            IsOffsetWhenPressed: true,
            LeftClickRelease: func(this *uilib.UIElement){
                if scale.HD && !setupRelease().In(this.Rect) { return }
                screen.startCustomWizard()
            },
            Inside: func(this *uilib.UIElement, x int, y int){
                if screen.State == NewWizardScreenStateSelectWizard {
                    screen.CurrentWizard = -1
                }
            },
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(this.Rect.Min.X), float64(this.Rect.Min.Y))
                window.DrawImage(background, scale.ScaleOptions(options))
                screen.Fonts.Font.PrintOptions(window, float64(this.Rect.Min.X) + float64(background.Bounds().Dx()) / 2, float64(this.Rect.Min.Y + 3), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Custom")
            },
        }
    })())

    ui := &uilib.UI{
        Draw: func(this *uilib.UI, window *ebiten.Image){
            var options ebiten.DrawImageOptions
            background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
            window.DrawImage(background, scale.ScaleOptions(options))
            screen.Fonts.SelectFont.PrintOptions(window, 245, 2, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Select Wizard")

            this.StandardDraw(window)

            options.GeoM.Reset()
            options.GeoM.Translate(166, 18)
            buttonsBackgroundImg, _ := screen.ImageCache.GetImage("newgame.lbx", 8, 0)
            window.DrawImage(buttonsBackgroundImg, scale.ScaleOptions(options))

            if screen.CurrentWizard >= 0 && screen.CurrentWizard < len(screen.WizardSlots) {
                portraitX := 24
                portraitY := 10

                nameX := 75
                nameY := 120

                portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.WizardSlots[screen.CurrentWizard].Portrait, 0)
                if portrait != nil {
                    var options ebiten.DrawImageOptions
                    options.GeoM.Translate(float64(portraitX), float64(portraitY))
                    window.DrawImage(portrait, scale.ScaleOptions(options))
                    screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.WizardSlots[screen.CurrentWizard].Name)

                    // screen.DrawBooks(window, 36, 135, screen.WizardSlots[screen.CurrentWizard].Books)
                    options.GeoM.Reset()
                    options.GeoM.Translate(34, 135)
                    draw.DrawBooks(window, options, &screen.ImageCache, screen.WizardSlots[screen.CurrentWizard].Books, screen.BooksOrderRandom())
                    if screen.WizardSlots[screen.CurrentWizard].ExtraRetort != data.RetortNone {
                        screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, screen.WizardSlots[screen.CurrentWizard].ExtraRetort.String())
                    }
                }
            }
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    screen.State = NewWizardScreenStateCanceled
                }
            }
        },
    }

    ui.SetElementsFromArray(elements)
    if scale.HD { screen.hdPicker(ui, elements, false) }

    return ui
}

func (screen *NewWizardScreen) BooksOrderRandom() *rand.Rand {
    return rand.New(rand.NewPCG(screen.BooksOrderSeed1, screen.BooksOrderSeed2))
}

/*
func (screen *NewWizardScreen) IsActive() bool {
    return screen.Active
}

func (screen *NewWizardScreen) Activate() {
    screen.Active = true
}

func (screen *NewWizardScreen) Deactivate() {
    screen.Active = false
}
*/

const MaxNameLength = 18

// A pasted or accented name must not end halfway through a UTF-8 sequence.
func limitWizardName(text string) string {
    n := 0
    for i := range text {
        if n == MaxNameLength {
            return text[:i]
        }
        n++
    }
    return text
}

func (screen *NewWizardScreen) Update() NewWizardScreenState {
    screen.counter += 1

    if screen.UI != nil {
        screen.UI.StandardUpdate()
    }

    return screen.State
}

func (screen *NewWizardScreen) LoadHelp(cache *lbx.LbxCache) error {
    helpLbx, err := cache.GetLbxFile("help.lbx")
    if err != nil {
        return err
    }

    screen.Help, err = helplib.ReadHelp(helpLbx, 2)
    if err != nil {
        return err
    }

    return nil
}

func (screen *NewWizardScreen) Load(cache *lbx.LbxCache) error {
    // NEWGAME.LBX entry 8 contains boxes for wizard names
    // 9-23 are backgrounds for names
    // 24-26 are life books
    // 27-29 are sorcery/blue books
    // 30-32 are nature/green books
    // 33-35 are death books
    // 36-38 are chaos/red books
    // 41 is custom screen

    fontLbx, err := cache.GetLbxFile("fonts.lbx")
    if err != nil {
        return err
    }

    fonts, err := font.ReadFonts(fontLbx, 0)
    if err != nil {
        return err
    }

    err = screen.LoadHelp(cache)
    if err != nil {
        return err
    }

    screen.Spells, err = spellbook.ReadSpellsFromCache(cache)
    if err != nil {
        return err
    }

    screen.LbxFonts = fonts
    screen.Fonts = MakeNewWizardFonts(cache)

    screen.WizardSlots = DefaultWizardSlots()

    if screen.State == NewWizardScreenStateSelectWizard {
        screen.UI = screen.MakeSelectWizardUI()
    } else if screen.State == NewWizardScreenStateCustomBooks {
        var start UIFunc
        start = func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateCustomBooks, screen.MakeCustomWizardBooksUI(start)
        }
        screen.UI = screen.MakeCustomWizardBooksUI(start)
    } else if screen.State == NewWizardScreenStateSelectSpells {
        var start UIFunc
        start = func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateSelectSpells, screen.MakeSelectSpellsUI(start)
        }
        screen.UI = screen.MakeSelectSpellsUI(start)
    } else if screen.State == NewWizardScreenStateSelectRace {
        var start UIFunc
        start = func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateSelectRace, screen.MakeSelectRaceUI(start)
        }
        screen.UI = screen.MakeSelectRaceUI(start)
    } else if screen.State == NewWizardScreenStateSelectBanner {
        var start UIFunc
        start = func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateSelectBanner, screen.MakeSelectBannerUI(start)
        }
        screen.UI = screen.MakeSelectBannerUI(start)
    }

    return nil
}

func JoinAbilities(abilities []data.Retort) string {
    // this could be simplified by iterating backwards through the array and
    // preprending 'and' or ', ' for each element, depending on its index

    if len(abilities) == 0 {
        return ""
    }

    // x
    if len(abilities) == 1 {
        return abilities[0].String()
    }

    // x and y
    if len(abilities) == 2 {
        return fmt.Sprintf("%v and %v", abilities[0], abilities[1])
    }

    // x, y, and z
    out := ""
    for i := 0; i < len(abilities) - 2; i++ {
        out += fmt.Sprintf("%v, ", abilities[i])
    }
    out += fmt.Sprintf("%v and %v", abilities[len(abilities) - 2], abilities[len(abilities) - 1])
    return out
}

func (w *WizardCustom) remainingPicks() int {
    n := MaxPicks - w.TotalBooks()
    for _, r := range w.Retorts {
        n -= r.PickCost()
    }
    return n
}

// Hover, drag and click must agree, including when a retort has used some
// picks. Compute a proposal without changing spells or retort eligibility.
func (w *WizardCustom) bookChoice(school data.MagicType, wanted int) (int, string) {
    current := w.MagicLevel(school)
    if wanted <= current {
        return max(0, wanted), ""
    }
    if (school == data.LifeMagic && w.MagicLevel(data.DeathMagic) > 0) ||
        (school == data.DeathMagic && w.MagicLevel(data.LifeMagic) > 0) {
        return current, "You cannot combine Life and Death magic."
    }
    left := w.remainingPicks()
    if left <= 0 {
        return current, "All 11 picks are in use."
    }
    return min(wanted, current+left), ""
}

func (screen *NewWizardScreen) MakeCustomWizardBooksUI(previousUI UIFunc) *uilib.UI {
    imageCache := util.MakeImageCache(screen.LbxCache)

    picksLeft := screen.CustomWizard.remainingPicks

    var elements []*uilib.UIElement
    group := uilib.MakeGroup()

    books := []struct {
        Kind data.MagicType
        Help string
        ImageIndex, Y int
    }{
        {data.LifeMagic, "Life Spells", 24, 49},
        {data.DeathMagic, "Death Spells", 33, 75},
        {data.ChaosMagic, "Chaos Spells", 36, 101},
        {data.NatureMagic, "Nature Spells", 30, 127},
        {data.SorceryMagic, "Sorcery Spells", 27, 153},
    }

    // check that the retorts are still valid, and disable any that are not
    checkRetorts := func() {
        var removed []data.Retort
        for _, retort := range slices.Clone(screen.CustomWizard.Retorts) {
            if !SatisifiedDependencies(retort, &screen.CustomWizard) {
                screen.CustomWizard.ToggleRetort(retort, 0)
                removed = append(removed, retort)
            }
        }

        if len(removed) > 0 {
            screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, fmt.Sprintf("Your new book selection removes %s.", JoinAbilities(removed)), func(){}))
        }
    }

    for row, book := range books {
        bookMagic := book.Kind
        choose := func(count int) {
            level, reason := screen.CustomWizard.bookChoice(bookMagic, count)
            if reason != "" {
                screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, reason, func(){}))
                return
            }
            screen.CustomWizard.SetMagicLevel(bookMagic, level)
            checkRetorts()
        }
        help := func(*uilib.UIElement) {
            if entries := screen.Help.GetEntriesByName(book.Help); len(entries) > 0 {
                group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, entries[0]))
            }
        }
        if scale.HD {
            elements = append(elements, screen.hdBookRow(row, bookMagic, choose, help))
            continue
        }

        const bookWidth, bookHeight, bookX = 8, 20, 197
        bookY := book.Y
        bookImage, _ := imageCache.GetImage("newgame.lbx", book.ImageIndex, 0)
        x1 := bookX - bookWidth
        y1 := bookY
        x2 := x1 + bookWidth
        y2 := y1 + bookHeight

        // element to remove all books
        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(x1, y1, x2, y2),
            LeftClick: func(this *uilib.UIElement){
                choose(0)
            },
        })

        ghostBooks := -1

        minX := bookX
        maxX := bookX

        for i := range MaxPicks {
            x1 := bookX + bookWidth * i
            y1 := bookY
            x2 := x1 + bookWidth
            y2 := y1 + bookHeight

            if x1 < minX {
                minX = x1
            }

            if x2 > maxX {
                maxX = x2
            }

            level := i

            element := &uilib.UIElement{
                Rect: image.Rect(x1, y1, x2, y2),
                LeftClick: func(this *uilib.UIElement){
                    choose(level+1)
                },
                RightClick: help,
                Inside: func(this *uilib.UIElement, x int, y int){
                    // if the user hovers over this element, then draw partially transparent books
                    // The number of drawn ghost books should not exceed the number of the picks you still have
                    maxGhostBooks := screen.CustomWizard.MagicLevel(bookMagic) + picksLeft() - 1
                    ghostBooks = min(maxGhostBooks, level)
                },
                Draw: func(this *uilib.UIElement, window *ebiten.Image){
                    if screen.CustomWizard.MagicLevel(bookMagic) > level {
                        var options ebiten.DrawImageOptions
                        options.GeoM.Translate(float64(x1), float64(y1))
                        window.DrawImage(bookImage, scale.ScaleOptions(options))
                    } else if ghostBooks >= level {
                        // draw a transparent book that shows what the user would have if they selected this
                        // TODO: use a fragment shader to draw the book in a different color
                        var options ebiten.DrawImageOptions
                        options.ColorScale.Scale(1.4 * 0.5, 1 * 0.5, 1 * 0.5, 0.5)
                        options.GeoM.Translate(float64(x1), float64(y1))
                        window.DrawImage(bookImage, scale.ScaleOptions(options))
                    }
                },
            }

            elements = append(elements, element)
        }

        // add a non-drawing UI element that is used to detect if the user is pointing at any of the books
        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(minX, bookY, maxX, (bookY + bookHeight)),
            NotInside: func(this *uilib.UIElement){
                ghostBooks = -1
            },
        })
    }

    abilities := []data.Retort{
        data.RetortAlchemy,
        data.RetortWarlord,
        data.RetortChanneler,
        data.RetortArchmage,
        data.RetortArtificer,
        data.RetortConjurer,
        data.RetortSageMaster,
        data.RetortMyrran,
        data.RetortDivinePower,
        data.RetortFamous,
        data.RetortRunemaster,
        data.RetortCharismatic,
        data.RetortChaosMastery,
        data.RetortNatureMastery,
        data.RetortSorceryMastery,
        data.RetortInfernalPower,
        data.RetortManaFocusing,
        data.RetortNodeMastery,
    }

    // FIXME: compute this based on the largest string in a single column
    tabs := []float64{172, 210, 260, 320}

    type abilityUI struct {
        Ability data.Retort
        Length int
        X float64
        Y float64
    }

    // iterator to produce all ability ui element positions
    produceAbilityPositions := func() chan abilityUI {
        out := make(chan abilityUI)

        go func(){
            defer close(out)
            const topY = 5
            const veriticalGap = 7
            const maxY = 45

            tab := 0
            y := topY

            for _, ability := range abilities {
                out <- abilityUI{
                    Ability: ability,
                    Length: int(tabs[tab+1] - tabs[tab]),
                    X: tabs[tab],
                    Y: float64(y),
                }

                y += veriticalGap
                if y >= maxY {
                    tab += 1
                    y = topY
                }
            }
        }()

        return out
    }

    isAbilityAvailable := func(ability data.Retort) bool {
        return screen.CustomWizard.canSelectRetort(ability, picksLeft())
    }

    position := 0
    for ability := range produceAbilityPositions() {
        area := image.Rect(int(ability.X), int(ability.Y), int(ability.X) + ability.Length, int(ability.Y) + screen.Fonts.AbilityFont.Height())
        if scale.HD { area = retortRect(position) }
        position++
        elements = append(elements, &uilib.UIElement{
            Rect: area,
            Tooltip: func(*uilib.UIElement) (string, *font.Font) {
                if !scale.HD { return "", nil }
                return uilib.RetortHint(ability.Ability), nil
            },
            LeftClick: func(this *uilib.UIElement){
                if screen.CustomWizard.RetortEnabled(ability.Ability) || isAbilityAvailable(ability.Ability) {
                    screen.CustomWizard.ToggleRetort(ability.Ability, picksLeft())
                } else if len(screen.CustomWizard.Retorts) >= MaxRetorts {
                    screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You can choose up to six retorts. Remove one to choose another.", func(){}))
                } else if picksLeft() == 0 {
                    screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You have already made all your picks", func(){}))
                } else {
                    if SatisifiedDependencies(ability.Ability, &screen.CustomWizard) {
                        screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, fmt.Sprintf("%s requires %d picks. You have %d remaining.", ability.Ability, ability.Ability.PickCost(), picksLeft()), func(){}))
                    } else {
                        screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, ability.Ability.DependencyExplanation(), func(){}))
                    }
                }
            },
            RightClick: func(this *uilib.UIElement){

                helpEntries := screen.Help.GetEntriesByName(ability.Ability.String())
                if helpEntries == nil {
                    return
                }

                // Hack! There are two FAMOUS entries in help.lbx, one for the ability and one for the spell
                if ability.Ability == data.RetortFamous {
                    helpEntries = []helplib.HelpEntry{screen.Help.GetRawEntry(702)}
                }

                group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0]))
            },
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                if scale.HD {
                    retort := ability.Ability
                    hdChoice(window, this.Rect, retort.String(), fmt.Sprint(retort.PickCost()), screen.CustomWizard.RetortEnabled(retort), isAbilityAvailable(retort))
                    return
                }
                useFont := screen.Fonts.AbilityFont

                if screen.CustomWizard.RetortEnabled(ability.Ability) {
                    var options ebiten.DrawImageOptions
                    checkMark, _ := screen.ImageCache.GetImage("newgame.lbx", 52, 0)
                    options.GeoM.Translate((ability.X - 1) - float64(checkMark.Bounds().Dx()), (ability.Y + 1))
                    window.DrawImage(checkMark, scale.ScaleOptions(options))
                    useFont = screen.Fonts.AbilityFontSelected
                } else if isAbilityAvailable(ability.Ability) {
                    useFont = screen.Fonts.AbilityFontAvailable
                }

                useFont.PrintOptions(window, ability.X, ability.Y, font.FontOptions{Scale: scale.ScaleAmount}, ability.Ability.String())
            },
        })
    }

    // ok button
    okReady, _ := screen.ImageCache.GetImage("newgame.lbx", 42, 0)
    okNotReady, _ := screen.ImageCache.GetImage("newgame.lbx", 43, 0)
    elements = append(elements, &uilib.UIElement{
        Rect: util.ImageRect(252, 182, okReady),
        LeftClick: func(this *uilib.UIElement){
            if picksLeft() == 0 {
                screen.State = NewWizardScreenStateSelectSpells
                screen.UI = screen.MakeSelectSpellsUI(func () (NewWizardScreenState, *uilib.UI) {
                    return NewWizardScreenStateCustomBooks, screen.MakeCustomWizardBooksUI(previousUI)
                })
            } else {
                screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You need to make all your picks before you can continue", func(){}))
            }
        },
        RightClick: func(this *uilib.UIElement){
            helpEntries := screen.Help.GetEntriesByName("ok button")
            if helpEntries == nil {
                return
            }

            group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0]))
        },
        Draw: func(this *uilib.UIElement, window *ebiten.Image){
            var options ebiten.DrawImageOptions
            x, y := this.Rect.Min.X, this.Rect.Min.Y
            options.GeoM.Translate(float64(x), float64(y))
            if picksLeft() == 0 {
                window.DrawImage(okReady, scale.ScaleOptions(options))
            } else {
                window.DrawImage(okNotReady, scale.ScaleOptions(options))
            }
        },
    })

    ui := &uilib.UI{
        Draw: func(ui *uilib.UI, window *ebiten.Image){
            const portraitX = 24
            const portraitY = 10

            const nameX = 75
            const nameY = 120

            var options ebiten.DrawImageOptions
            customWizardBooks, _ := screen.ImageCache.GetImage("newgame.lbx", 41, 0)
            window.DrawImage(customWizardBooks, scale.ScaleOptions(options))

            options.GeoM.Translate(float64(portraitX), float64(portraitY))
            portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
            window.DrawImage(portrait, scale.ScaleOptions(options))
            screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.CustomWizard.Name)

            options.GeoM.Reset()
            options.GeoM.Translate(34, 135)
            draw.DrawBooks(window, options, &imageCache, screen.CustomWizard.Books, screen.BooksOrderRandom())

            ui.StandardDraw(window)

            screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, JoinAbilities(screen.CustomWizard.Retorts))
            screen.Fonts.NameFontBright.PrintOptions(window, 223, 185, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, fmt.Sprintf("%v picks", picksLeft()))
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    if !scale.HD {
                        screen.CustomWizard.Retorts = nil
                        screen.CustomWizard.Books = nil
                    }
                    screen.State, screen.UI = previousUI()
                }
            }
        },
    }

    if scale.HD { hdNext(elements[len(elements)-1], picksLeft) }
    ui.SetElementsFromArray(elements)
    if scale.HD { screen.hdWizard(ui, "Books and Abilities", screen.hdShelf) }
    ui.AddGroup(group)

    return ui

}

// a struct that stores how many spells the user can choose from each rarity
type ChooseSpellInfo struct {
    CommonMax int
    UncommonMax int
    RareMax int

    CommonSpells spellbook.Spells
    UncommonSpells spellbook.Spells
    RareSpells spellbook.Spells
}

func MakeChooseSpellInfo(allSpells spellbook.Spells, magic data.MagicType, books int) ChooseSpellInfo {
    computeCommon := func(books int) int {
        if books == 0 || books == 11 {
            return 0
        }

        if books < 11 {
            return books - 1
        }

        return 0
    }

    computeUncommon := func(books int) int {
        if books == 11 {
            return 2
        }

        return 0
    }

    computeRare := func(books int) int {
        if books == 11 {
            return 1
        }

        return 0
    }

    chooseSpells := func(rarity spellbook.SpellRarity) spellbook.Spells {
        return allSpells.GetSpellsByMagic(magic).GetSpellsByRarity(rarity)
    }

    commonMax := computeCommon(books)
    uncommonMax := computeUncommon(books)
    rareMax := computeRare(books)

    commonSpells := chooseSpells(spellbook.SpellRarityCommon)
    uncommonSpells := chooseSpells(spellbook.SpellRarityUncommon)
    rareSpells := chooseSpells(spellbook.SpellRarityRare)

    return ChooseSpellInfo{
        CommonMax: commonMax,
        UncommonMax: uncommonMax,
        RareMax: rareMax,

        CommonSpells: commonSpells,
        UncommonSpells: uncommonSpells,
        RareSpells: rareSpells,
    }
}

func GetStartingSpells(wizard *WizardCustom, allSpells spellbook.Spells) spellbook.Spells {
    var spellsOut spellbook.Spells
    magicOrder := []data.MagicType{data.LifeMagic, data.DeathMagic, data.ChaosMagic, data.NatureMagic, data.SorceryMagic}

    for _, magic := range magicOrder {
        spellInfo := MakeChooseSpellInfo(allSpells, magic, wizard.MagicLevel(magic))

        if wizard.MagicLevel(magic) == 11 {
            spellsOut.AddAllSpells(spellInfo.CommonSpells)
        }

        // assign common spells
        for _, index := range rand.Perm(len(spellInfo.CommonSpells.Spells))[0:spellInfo.CommonMax] {
            spellsOut.AddSpell(spellInfo.CommonSpells.Spells[index])
        }

        // assign uncommon spells
        for _, index := range rand.Perm(len(spellInfo.UncommonSpells.Spells))[0:spellInfo.UncommonMax] {
            spellsOut.AddSpell(spellInfo.UncommonSpells.Spells[index])
        }

        // assign rare spells
        for _, index := range rand.Perm(len(spellInfo.RareSpells.Spells))[0:spellInfo.RareMax] {
            spellsOut.AddSpell(spellInfo.RareSpells.Spells[index])
        }
    }

    return spellsOut
}

func (screen *NewWizardScreen) MakeSelectSpellsUI(previousUI UIFunc) *uilib.UI {

    // for each book of magic the user has create a spell ui that allows the user to select
    // some set of spells, so if the user has 4 nature and 4 chaos, then the user would see
    // 2 separate UI's, one for nature and one for chaos

    // 2 picks = 1 common
    // 3 picks = 2 common
    // 4 picks = 3 common
    // 5 picks = 4 common
    // 6 picks = 5 common
    // 7 picks = 6 common
    // 8 picks = 7 common
    // 9 picks = 8 common
    // 10 picks = 9 common
    // 11 picks = 2 uncommon, 1 rare

    imageCache := util.MakeImageCache(screen.LbxCache)

    magicOrder := []data.MagicType{data.LifeMagic, data.DeathMagic, data.ChaosMagic, data.NatureMagic, data.SorceryMagic}

    if scale.HD {
        // A school reduced to zero or one book has no selectable spells.
        for _, school := range magicOrder {
            if screen.CustomWizard.MagicLevel(school) < 2 { screen.CustomWizard.StartingSpells.RemoveSpellsByMagic(school) }
        }
    }

    // create a mono-color palette where the color depends on the magic type
    getPalette := func(magic data.MagicType) color.Palette {
        var use color.RGBA
        switch magic {
            case data.LifeMagic: use = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
            case data.DeathMagic: use = color.RGBA{R: 0x80, G: 0x25, B: 0xca, A: 0xff}
            case data.ChaosMagic: use = color.RGBA{R: 0xcc, G: 0x16, B: 0x27, A: 0xff}
            case data.NatureMagic: use = color.RGBA{R: 0x15, G: 0xa5, B: 0x1b, A: 0xff}
            case data.SorceryMagic: use = color.RGBA{R: 0x00, G: 0x60, B: 0xd6, A: 0xff}
        }

        return color.Palette{
            color.RGBA{R: 0, G: 0, B: 0x00, A: 0},
            use, use, use, use, use,
        }
    }

    var doNextMagicUI func (magic data.MagicType)
    var doPreviousMagicUI func (magic data.MagicType)

    makeUIForMagic := func (magic data.MagicType) *uilib.UI {
        spellInfo := MakeChooseSpellInfo(screen.Spells, magic, screen.CustomWizard.MagicLevel(magic))

        var commonPicks, uncommonPicks, rarePicks int
        if scale.HD {
            screen.CustomWizard.hdSchoolDefaults(magic, spellInfo)
        } else {
            commonPicks, uncommonPicks, rarePicks = spellInfo.CommonMax, spellInfo.UncommonMax, spellInfo.RareMax
            // reset starting spells
            screen.CustomWizard.StartingSpells.RemoveSpellsByMagic(magic)

            // if the wizard has all 11 books then they start with knowing all common spells
            if screen.CustomWizard.MagicLevel(magic) == 11 {
                screen.CustomWizard.StartingSpells.AddAllSpells(spellInfo.CommonSpells)
            }

            // assign common spells
            for _, index := range rand.Perm(len(spellInfo.CommonSpells.Spells))[0:spellInfo.CommonMax] {
                screen.CustomWizard.StartingSpells.AddSpell(spellInfo.CommonSpells.Spells[index])
                commonPicks -= 1
            }

            // assign uncommon spells
            for _, index := range rand.Perm(len(spellInfo.UncommonSpells.Spells))[0:spellInfo.UncommonMax] {
                screen.CustomWizard.StartingSpells.AddSpell(spellInfo.UncommonSpells.Spells[index])
                uncommonPicks -= 1
            }

            // assign rare spells
            for _, index := range rand.Perm(len(spellInfo.RareSpells.Spells))[0:spellInfo.RareMax] {
                screen.CustomWizard.StartingSpells.AddSpell(spellInfo.RareSpells.Spells[index])
                rarePicks -= 1
            }
        }

        picksLeft := func() int {
            return commonPicks + uncommonPicks + rarePicks
        }

        var elements []*uilib.UIElement
        group := uilib.MakeGroup()

        // make fonts in the color of the magic book (blue for sorcery, etc)
        titleFont := font.MakeOptimizedFontWithPalette(screen.LbxFonts[4], getPalette(magic))
        descriptionFont := font.MakeOptimizedFontWithPalette(screen.LbxFonts[3], getPalette(magic))

        createSpellElements := func(spells spellbook.Spells, x int, yTop int, picks *int){
            y := yTop
            checkMark, _ := screen.ImageCache.GetImage("newgame.lbx", 52, 0)
            margin := checkMark.Bounds().Dx() + 1
            spellBackground1, _ := screen.ImageCache.GetImage("newgame.lbx", 48, 0)

            width := (spellBackground1.Bounds().Dx() - 2) / 2
            for i, spell := range spells.Spells {
                useX := x
                useY := y

                rect := image.Rect(x, y, x + width, y + screen.Fonts.AbilityFontAvailable.Height())
                if scale.HD { rect = spellRect(i, picks == &rarePicks, spellInfo.RareMax > 0) }
                elements = append(elements, &uilib.UIElement{
                    Rect: rect,
                    LeftClick: func(this *uilib.UIElement){
                        if screen.CustomWizard.StartingSpells.HasSpell(spell) {
                            screen.CustomWizard.StartingSpells.RemoveSpell(spell)
                            *picks += 1
                        } else if *picks > 0 {
                            screen.CustomWizard.StartingSpells.AddSpell(spell)
                            *picks -= 1
                        } else {
                            screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You have no picks left in this area, to deselect click on a selected item", func(){}))
                        }
                    },
                    RightClick: func(this *uilib.UIElement){
                        helpEntries := spell.HelpEntries(&screen.Help)
                        if helpEntries == nil {
                            return
                        }

                        group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0]))
                    },
                    Draw: func(this *uilib.UIElement, window *ebiten.Image){
                        if scale.HD {
                            hdChoice(window, this.Rect, spell.DisplayName(), "", screen.CustomWizard.StartingSpells.HasSpell(spell), *picks > 0)
                            return
                        }
                        if screen.CustomWizard.StartingSpells.HasSpell(spell) {
                            var options ebiten.DrawImageOptions
                            options.GeoM.Translate(float64(useX), float64(useY))
                            window.DrawImage(checkMark, scale.ScaleOptions(options))
                            screen.Fonts.AbilityFontSelected.PrintOptions(window, float64(useX + margin), float64(useY), font.FontOptions{Scale: scale.ScaleAmount}, spell.Name)
                        } else {
                            screen.Fonts.AbilityFontAvailable.PrintOptions(window, float64(useX + margin), float64(useY), font.FontOptions{Scale: scale.ScaleAmount}, spell.Name)
                        }
                    },
                })

                y += screen.Fonts.AbilityFontAvailable.Height() + 1
                if i == 4 {
                    y = yTop
                    x += width
                }
            }
        }

        if spellInfo.CommonMax > 0 {
            x := 169
            top := 28 + descriptionFont.Height() + 3
            createSpellElements(spellInfo.CommonSpells, x, top, &commonPicks)
        }

        if spellInfo.UncommonMax > 0 {
            x := 169
            top := 28 + descriptionFont.Height() + 3
            createSpellElements(spellInfo.UncommonSpells, x, top, &uncommonPicks)
        }

        if spellInfo.RareMax > 0 {
            x := 169
            top := 78 + descriptionFont.Height() + 3
            createSpellElements(spellInfo.RareSpells, x, top, &rarePicks)
        }

        // ok button
        okReady, _ := screen.ImageCache.GetImage("newgame.lbx", 42, 0)
        okNotReady, _ := screen.ImageCache.GetImage("newgame.lbx", 43, 0)
        elements = append(elements, &uilib.UIElement{
            Rect: util.ImageRect(252, 182, okReady),
            LeftClick: func(this *uilib.UIElement){
                if picksLeft() == 0 {
                    doNextMagicUI(magic)
                } else {
                    screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You need to make all your picks before you can continue", func(){}))
                }
            },
            RightClick: func(this *uilib.UIElement){
                /*
                helpEntries := screen.Help.GetEntriesByName("ok button")
                if helpEntries == nil {
                    return
                }

                screen.UI.AddElement(screen.makeHelpElement(helpEntries[0]))
                */
            },
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                var options ebiten.DrawImageOptions
                options.GeoM.Translate(float64(this.Rect.Min.X), float64(this.Rect.Min.Y))
                if picksLeft() == 0 {
                    window.DrawImage(okReady, scale.ScaleOptions(options))
                } else {
                    window.DrawImage(okNotReady, scale.ScaleOptions(options))
                }
            },
        })

        ui := &uilib.UI{
            Draw: func(ui *uilib.UI, window *ebiten.Image){
                const portraitX = 24
                const portraitY = 10

                const nameX = 75
                const nameY = 120

                var options ebiten.DrawImageOptions
                background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
                window.DrawImage(background, scale.ScaleOptions(options))

                options.GeoM.Translate(float64(portraitX), float64(portraitY))
                portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
                window.DrawImage(portrait, scale.ScaleOptions(options))
                screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.CustomWizard.Name)

                options.GeoM.Reset()
                options.GeoM.Translate(34, 135)
                draw.DrawBooks(window, options, &imageCache, screen.CustomWizard.Books, screen.BooksOrderRandom())

                options.GeoM.Reset()
                options.GeoM.Translate(196, 180)
                pickOkSlot, _  := screen.ImageCache.GetImage("newgame.lbx", 51, 0)
                window.DrawImage(pickOkSlot, scale.ScaleOptions(options))

                titleX := 240
                titleY := 5

                titleFont.PrintOptions(window, float64(titleX), float64(titleY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, DropShadow: true}, fmt.Sprintf("Select %v Spells", magic.String()))

                options.GeoM.Reset()
                options.GeoM.Translate(180, 18)
                windyBorder, _ := screen.ImageCache.GetImage("newgame.lbx", 47, 0)
                window.DrawImage(windyBorder, scale.ScaleOptions(options))

                screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, JoinAbilities(screen.CustomWizard.Retorts))
                screen.Fonts.NameFontBright.PrintOptions(window, 223, 185, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, fmt.Sprintf("%v picks", picksLeft()))

                showDescription := func(y float64, text string, background *ebiten.Image){
                    descriptionX := float64(167)

                    descriptionFont.PrintOptions(window, descriptionX, y, font.FontOptions{Scale: scale.ScaleAmount, DropShadow: true}, text)

                    boxY := y + float64(descriptionFont.Height()) + 1

                    options.GeoM.Reset()
                    options.GeoM.Translate(descriptionX, boxY)
                    window.DrawImage(background, scale.ScaleOptions(options))
                }

                spellBackground1, _ := screen.ImageCache.GetImage("newgame.lbx", 48, 0)
                if spellInfo.CommonMax > 0 {
                    showDescription(28, fmt.Sprintf("Common: %v", spellInfo.CommonMax), spellBackground1)
                }

                if spellInfo.UncommonMax > 0 {
                    showDescription(28, fmt.Sprintf("Uncommon: %v", spellInfo.UncommonMax), spellBackground1)
                }

                if spellInfo.RareMax > 0 {
                    spellBackground2, _ := screen.ImageCache.GetImage("newgame.lbx", 49, 0)
                    showDescription(78, fmt.Sprintf("Rare: %v", spellInfo.RareMax), spellBackground2)
                }

                ui.StandardDraw(window)
            },
            HandleKeys: func(keys []ebiten.Key){
                for _, key := range keys {
                    if inputmanager.IsQuitKey(key) {
                        doPreviousMagicUI(magic)
                    }
                }
            },
        }

        if scale.HD { hdNext(elements[len(elements)-1], picksLeft) }
        ui.SetElementsFromArray(elements)
        if scale.HD {
            screen.hdWizard(ui, "Select "+magic.String()+" Spells", func(dst *ebiten.Image){
                spellTitle(dst, magic, spellInfo, commonPicks, uncommonPicks, rarePicks)
            })
        }
        ui.AddGroup(group)

        return ui
    }

    // user has clicked ok, so go to next magic spell selection screen
    // example: wizard has 3 life, 4 chaos. show life screen, show chaos screen, then goto race selection screen
    doNextMagicUI = func(current data.MagicType){
        for i := 0; i < len(magicOrder); i++ {
            if current == magicOrder[i] {
                for j := i + 1; j < len(magicOrder); j++ {
                    if screen.CustomWizard.MagicLevel(magicOrder[j]) > 1 {
                        screen.UI = makeUIForMagic(magicOrder[j])
                        return
                    }
                }
            }
        }

        screen.State = NewWizardScreenStateSelectRace
        screen.UI = screen.customRaceUI(func() (NewWizardScreenState, *uilib.UI) {
            return NewWizardScreenStateSelectSpells, screen.MakeSelectSpellsUI(previousUI)
        })
    }

    doPreviousMagicUI = func(current data.MagicType){
        for i := range len(magicOrder) {
            if current == magicOrder[i] {
                for j := i - 1; j >= 0; j-- {
                    if screen.CustomWizard.MagicLevel(magicOrder[j]) > 1 {
                        screen.UI = makeUIForMagic(magicOrder[j])
                        return
                    }
                }
            }
        }

        // no previous magic types, just go back to custom books

        screen.State, screen.UI = previousUI()
    }

    for _, magic := range magicOrder {
        if screen.CustomWizard.MagicLevel(magic) > 1 {
            return makeUIForMagic(magic)
        }
    }

    // player doesn't have any magic, just go directly to race ui
    if scale.HD {
        screen.State = NewWizardScreenStateSelectRace
        return screen.customRaceUI(previousUI)
    }
    return screen.MakeSelectRaceUI(func () (NewWizardScreenState, *uilib.UI) {
        return NewWizardScreenStateSelectSpells, screen.MakeSelectSpellsUI(previousUI)
    })
}

func premultiplyAlpha(c color.RGBA, alpha float32) color.RGBA {
    return color.RGBA{
        R: uint8(float32(c.R) * alpha),
        G: uint8(float32(c.G) * alpha),
        B: uint8(float32(c.B) * alpha),
        A: uint8(float32(c.A) * alpha),
    }
}

type RaceFonts struct {
    Race *font.Font
    Available *font.Font
    Unavailable *font.Font
    Select *font.Font
}

func MakeRaceFonts(cache *lbx.LbxCache) RaceFonts {
    loader, err := fontslib.Loader(cache)
    if err != nil {
        return RaceFonts{}
    }

    return RaceFonts{
        Race: loader(fontslib.PowerFont1),
        Available: loader(fontslib.NormalLight),
        Unavailable: loader(fontslib.NormalLightTranslucent),
        Select: loader(fontslib.Select1),
    }
}

func (screen *NewWizardScreen) MakeSelectRaceUI(previousUI UIFunc) *uilib.UI {

    imageCache := util.MakeImageCache(screen.LbxCache)

    fonts := MakeRaceFonts(screen.LbxCache)

    var elements []*uilib.UIElement
    group := uilib.MakeGroup()

    arcanianRaces := data.ArcanianRaces()
    myrranRaces := data.MyrranRaces()

    raceBackground, _ := screen.ImageCache.GetImage("newgame.lbx", 55, 0)
    for i, race := range arcanianRaces {
        yPos := 35 + 1 + i * (fonts.Race.Height() + 1)

        highlight := false

        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(210, yPos, 210 + raceBackground.Bounds().Dx(), (yPos + fonts.Available.Height())),
            Inside: func(this *uilib.UIElement, x int, y int){
                highlight = true
            },
            NotInside: func(this *uilib.UIElement){
                highlight = false
            },
            LeftClick: func(this *uilib.UIElement){
                screen.CustomWizard.Race = race
                screen.UI = screen.MakeSelectBannerUI(func () (NewWizardScreenState, *uilib.UI) {
                    return NewWizardScreenStateSelectRace, screen.MakeSelectRaceUI(previousUI)
                })
                screen.State = NewWizardScreenStateSelectBanner
            },
            RightClick: func(this *uilib.UIElement){
                helpEntries := screen.Help.GetEntriesByName(fmt.Sprintf("%v townsfolk", race))
                if helpEntries == nil {
                    log.Printf("Warning: no help found for race '%v'", race)
                    return
                }

                group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0], helpEntries[1:]...))
            },
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                if highlight {
                    fonts.Select.PrintOptions(window, float64(this.Rect.Min.X + 5), float64(this.Rect.Min.Y), font.FontOptions{Scale: scale.ScaleAmount}, race.String())
                } else {
                    fonts.Available.PrintOptions(window, float64(this.Rect.Min.X + 5), float64(this.Rect.Min.Y), font.FontOptions{Scale: scale.ScaleAmount}, race.String())
                }
            },
        })
    }

    for i, race := range myrranRaces {
        yPos := 145 + 1 + i * (fonts.Race.Height() + 1)
        fontUse := fonts.Unavailable

        if screen.CustomWizard.RetortEnabled(data.RetortMyrran){
            fontUse = fonts.Available
        }

        highlight := false

        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(210, yPos, 210 + raceBackground.Bounds().Dx(), (yPos + fonts.Available.Height())),
            Inside: func(this *uilib.UIElement, x int, y int){
                highlight = true
            },
            NotInside: func(this *uilib.UIElement){
                highlight = false
            },
            LeftClick: func(this *uilib.UIElement){
                if screen.CustomWizard.RetortEnabled(data.RetortMyrran) {
                    screen.CustomWizard.Race = race
                    screen.UI = screen.MakeSelectBannerUI(func () (NewWizardScreenState, *uilib.UI) {
                        return NewWizardScreenStateSelectRace, screen.MakeSelectRaceUI(previousUI)
                    })
                    screen.State = NewWizardScreenStateSelectBanner
                } else {
                    screen.UI.AddElement(uilib.MakeErrorElement(screen.UI, screen.LbxCache, &imageCache, "You can not select a Myrran race unless you have the Myrran special.", func(){}))
                }
            },
            RightClick: func(this *uilib.UIElement){
                helpEntries := screen.Help.GetEntriesByName(fmt.Sprintf("%v townsfolk", race))
                if helpEntries == nil {
                    log.Printf("Warning: no help found for race '%v'", race)
                    return
                }

                group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0], helpEntries[1:]...))
            },
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                fontDraw := fontUse
                if screen.CustomWizard.RetortEnabled(data.RetortMyrran) {
                    if highlight {
                        fontDraw = fonts.Select
                    } else {
                        fontDraw = fonts.Available
                    }
                }

                fontDraw.PrintOptions(window, float64(this.Rect.Min.X + 5), float64(yPos), font.FontOptions{Scale: scale.ScaleAmount}, race.String())
            },
        })
    }

    ui := &uilib.UI{
        Draw: func(ui *uilib.UI, window *ebiten.Image){
            const portraitX = 24
            const portraitY = 10

            const nameX = 75
            const nameY = 120

            var options ebiten.DrawImageOptions
            background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
            window.DrawImage(background, scale.ScaleOptions(options))

            options.GeoM.Translate(float64(portraitX), float64(portraitY))
            portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
            window.DrawImage(portrait, scale.ScaleOptions(options))
            screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.CustomWizard.Name)

            options.GeoM.Reset()
            options.GeoM.Translate(34, 135)
            draw.DrawBooks(window, options, &imageCache, screen.CustomWizard.Books, screen.BooksOrderRandom())

            screen.Fonts.SelectFont.PrintOptions(window, 245, 2, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Select Race")

            options.GeoM.Reset()
            options.GeoM.Translate(180, 18)
            windyBorder, _ := screen.ImageCache.GetImage("newgame.lbx", 47, 0)
            window.DrawImage(windyBorder, scale.ScaleOptions(options))

            fonts.Race.PrintOptions(window, 243, 25, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, DropShadow: true}, "Arcanian Races:")

            options.GeoM.Reset()
            options.GeoM.Translate(210, 33)
            window.DrawImage(raceBackground, scale.ScaleOptions(options))

            fonts.Race.PrintOptions(window, 243, 132, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount, DropShadow: true}, "Myrran Races:")

            screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, JoinAbilities(screen.CustomWizard.Retorts))

            ui.StandardDraw(window)
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    screen.State, screen.UI = previousUI()
                }
            }
        },
    }

    ui.SetElementsFromArray(elements)
    if scale.HD { screen.hdRaces(ui, elements, arcanianRaces, myrranRaces) }
    ui.AddGroup(group)

    return ui
}

func (screen *NewWizardScreen) MakeSelectBannerUI(previousUI UIFunc) *uilib.UI {
    var elements []*uilib.UIElement
    group := uilib.MakeGroup()
    imageCache := util.MakeImageCache(screen.LbxCache)

    banners := []data.BannerType{data.BannerGreen, data.BannerBlue, data.BannerRed, data.BannerPurple, data.BannerYellow}
    for i, banner := range banners {
        height := 34
        yPos := 24 + i * height
        elements = append(elements, &uilib.UIElement{
            Rect: image.Rect(160, yPos, 320, (yPos + height)),
            Draw: func(this *uilib.UIElement, window *ebiten.Image){
                // vector.StrokeRect(window, 160, float32(yPos), 160, float32(height), 1, color.RGBA{R: 0xff, G: uint8(i * 20), B: uint8(i * 20), A: 0xff}, true)
            },
            LeftClick: func(this *uilib.UIElement){
                screen.CustomWizard.Banner = banner
                screen.State = NewWizardScreenStateFinished
                // fmt.Printf("choose banner %v\n", banner)
            },
            RightClick: func(this *uilib.UIElement){
                helpEntries := screen.Help.GetEntriesByName("Select a banner")
                if helpEntries == nil {
                    return
                }

                group.AddElement(uilib.MakeHelpElement(group, screen.LbxCache, &imageCache, helpEntries[0]))
            },
        })
    }

    ui := &uilib.UI{
        Draw: func(ui *uilib.UI, window *ebiten.Image){
            const portraitX = 24
            const portraitY = 10

            const nameX = 75
            const nameY = 120

            var options ebiten.DrawImageOptions
            background, _ := screen.ImageCache.GetImage("newgame.lbx", 0, 0)
            window.DrawImage(background, scale.ScaleOptions(options))

            options.GeoM.Translate(float64(portraitX), float64(portraitY))
            portrait, _ := screen.ImageCache.GetImage("wizards.lbx", screen.CustomWizard.Portrait, 0)
            window.DrawImage(portrait, scale.ScaleOptions(options))
            screen.Fonts.Font.PrintOptions(window, float64(nameX), float64(nameY), font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, screen.CustomWizard.Name)

            options.GeoM.Reset()
            options.GeoM.Translate(34, 135)
            draw.DrawBooks(window, options, &imageCache, screen.CustomWizard.Books, screen.BooksOrderRandom())

            options.GeoM.Reset()
            options.GeoM.Translate(158, 0)
            bannerBackground, _ := screen.ImageCache.GetImage("newgame.lbx", 46, 0)
            window.DrawImage(bannerBackground, scale.ScaleOptions(options))

            screen.Fonts.SelectFont.PrintOptions(window, 245, 2, font.FontOptions{Justify: font.FontJustifyCenter, Scale: scale.ScaleAmount}, "Select Banner")

            screen.Fonts.AbilityFontSelected.PrintOptions(window, 12, 180, font.FontOptions{Scale: scale.ScaleAmount}, JoinAbilities(screen.CustomWizard.Retorts))

            ui.StandardDraw(window)
        },
        HandleKeys: func(keys []ebiten.Key){
            for _, key := range keys {
                if inputmanager.IsQuitKey(key) {
                    screen.State, screen.UI = previousUI()
                }
            }
        },
    }

    ui.SetElementsFromArray(elements)
    if scale.HD {
        for i, e := range elements {
            e.Rect = bannerRect(i)
            e.Draw = func(e *uilib.UIElement, dst *ebiten.Image){
                drawBanner(dst, e.Rect, banners[i], ui.Counter)
            }
        }
        screen.hdWizard(ui, "Select Banner", nil)
    }
    ui.AddGroup(group)

    return ui
}

func (screen *NewWizardScreen) Draw(window *ebiten.Image) {
    if screen.UI != nil {
        screen.UI.Draw(screen.UI, window)
    }
}

func MakeNewWizardScreen(cache *lbx.LbxCache) *NewWizardScreen {
    out := &NewWizardScreen{
        LbxCache: cache,
        ImageCache: util.MakeImageCache(cache),
        CurrentWizard: 0,
        State: NewWizardScreenStateSelectWizard,
    }

    err := out.Load(cache)
    if err != nil {
        log.Printf("Error loading new wizard screen: %v", err)
        return nil
    }

    return out
}
