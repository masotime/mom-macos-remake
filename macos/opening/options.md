# Game Options and spellbook shelves

[Open Master of Magic HD](../../dist/Master%20of%20Magic%20HD.app) · [Mac walkthrough](../../dist/Startup/mac-options/index.html) · [1440p checks](../../dist/Startup/index.html#options) · [Changed files and hashes](options.tsv) · [Startup guide](README.md)

For the subsequent addition of **Saved Presets** beside Custom, see [Saved wizards](presets.md). The walkthrough below documents the earlier options and shelf build.

## Choose a world

From the title, choose **New Game**. Click a field to see all choices. A check marks the current value. Move the pointer to highlight a row and click to choose it, or press the field and drag to a row. **Magic** opens upward to keep both action buttons visible.

| Dropdown | Choices | First launch |
| --- | --- | --- |
| [Difficulty](../../dist/Coverage/index.html#frame/F19) | Intro, Easy, Average, Hard, Extreme, Impossible | Intro |
| [Opponents](../../dist/Coverage/index.html#frame/F20) | One, Two, Three, Four | Three |
| [Land size](../../dist/Coverage/index.html#frame/F21) | Small, Medium, Large | Medium |
| [Magic](../../dist/Coverage/index.html#frame/F22) | Weak, Normal, Powerful | Normal |
| [Campaign map](../studios/README.md#play-a-saved-map) | Random map or a saved Map Studio layout | Random map |

**Tab** and **Shift–Tab** move between fields and actions. Use **Space** or **Return** to open a focused field. The arrow keys, Home and End move the highlight. Press **Return** or **Space** to choose. Escape, right-click or a click outside dismisses an open list. A click over OK or Cancel while the list is open only dismisses the list.

**OK** remembers the difficulty, opponent count, land size and magic immediately. This also works if you quit at wizard selection. **Cancel** or Escape with the list closed exits the page without saving your edits. **Back** during a single visit to New Game keeps the selected map, wizard draft and eligible starting spells. A fresh visit starts with a fresh wizard and a random map. Loading a campaign and Quick Start use their own settings.

**Campaign map** opens upward at the lower left. Pick a saved layout to preview the two planes and the marked capital locations. The game shows the map dimensions in place of the land-size field. Choose **Random map** to return to your previous land size.

The HD app stores the four labels in `~/Library/Application Support/Master of Magic HD/NewGame.json`, alongside the `Saves` directory. Each write replaces the file atomically. With no file, the values in the table apply. An unknown or invalid field falls back to its own default. An unreadable or malformed file uses all defaults and logs the error. If writing fails, play can continue and the error appears in `Latest.log`. The file contains no wizard or campaign data. Existing saves keep their original settings.

## Build a wizard

Choose **Custom**, a portrait and a name. On **Books and Abilities**, the retort controls are at the top. The five shelves below them are interactive.

- Each brass pin marks one volume. To set **four** Life books, click the fourth position on Life. To reduce to two, click the second. Click **×** at the left to empty that row. Right-click on the shelf positions for the realm’s help.
- Hover or drag to [preview a change](../../dist/Coverage/index.html#frame/F24). New volumes appear translucent and volumes that would be removed dim. The number at the right shows the proposed total. The collection under the portrait and the remaining picks show the committed state.
- Release on the same row to apply the count. Release off the row to cancel. Crossing a lower count while dragging does not remove dependent abilities. A committed reduction that removes one [explains the change](../../dist/Startup/index.html#shelves-lost-mastery).
- Books and retorts share 11 picks. [Previews stop at the number you can afford](../../dist/Coverage/index.html#frame/F25). Life and Death are mutually exclusive. Spend all picks to enable OK.
- The portrait shelf shows your chosen books, totals and abilities through spell, race and banner selection. [See a preset](../../dist/Startup/mac-options/index.html#wizard-picker) or [inspect a four-realm preview](../../dist/Coverage/index.html#frame/F27).

## Artwork and interaction choices

[Compare the two builds side by side](../../dist/Startup/mac-options/index.html#comparison). They use the same portrait, books and abilities. The earlier wizard was named Lyra and the new one is Freya.

The supplied `NEWGAME.LBX` has three spine designs for each of five realms in entries 24–38 and a shelf in entry 41. The original input layout has an empty position at the left of each row. I compared the original proportions to three in-game trials. Translucent empty spines made it hard to tell an empty shelf from a preview. Brass pins distinguished unused positions from the books. Narrowing the filled spines in the third trial let eleven volumes sit together, with space for the count and both carved supports. The active positions span **49 × 105 pixels each** on the 2560 × 1440 canvas. The tallest binding occupies 49 × 98. The retort grid retains its layout and costs. The hover check in [F17](../../dist/Coverage/index.html#frame/F17) now targets the Warlord row. The earlier check had put its pointer over the book area.

The built-in image generation tool created both original HD sheets. The bindings repeat in a stable order so rearranging picks keeps the individual designs in place. The shelf extends through its middle section while the carved supports retain their size.

| Saved artwork | Prompt | Used for |
| --- | --- | --- |
| [bindings.png](../../game/magic/skin/bindings.png) | [Bindings prompt](../art/prompts/bindings.txt) | Three spine designs for each of Life, Death, Chaos, Nature and Sorcery |
| [bookcase.png](../../game/magic/skin/bookcase.png) | [Shelf prompt](../art/prompts/bookcase.txt) | Ledge, supports, backing and bottom trim |

## Implementation map

| Area | Source | Check |
| --- | --- | --- |
| HD launch, preferences directory and confirmation | [main.go](../../game/magic/main.go), [bundle.go](../../game/magic/bundle.go), [new-game.go](../../game/magic/setup/new-game.go), [options.go](../../game/magic/setup/options.go) | [First visit](../../dist/Startup/index.html#options) · [Relaunch and Cancel](../../dist/Startup/index.html#remember) |
| Dropdown geometry, pointer, keyboard and focus | [hd_options.go](../../game/magic/setup/hd_options.go) | [Focus on OK](../../dist/Coverage/index.html#frame/F29) · [Unit tests](../../game/magic/setup/options_test.go) |
| Press and release coordinates | [AppKit](../../game/magic/inputmanager/click_darwin.m), [conversion to the game canvas](../../game/magic/inputmanager/click_darwin.go), [input manager](../../game/magic/inputmanager/input.go) | [Local AppKit event test](../coverage/drag.py) · [Same-tick and separate-tick drags](../../game/magic/inputmanager/click_test.go) |
| Book selection, retorts, spells and portrait | [new-wizard.go](../../game/magic/setup/new-wizard.go), [hd_bookshelf.go](../../game/magic/setup/hd_bookshelf.go), [hd.go](../../game/magic/setup/hd.go), [hd_choices.go](../../game/magic/setup/hd_choices.go) | [Shelves](../../dist/Startup/index.html#shelves) · [Back through setup](../../dist/Startup/index.html#myrror) |
| Shelf rendering | [bookshelf.go](../../game/magic/skin/bookshelf.go) | [Atlas bounds and gutters](../../game/magic/skin/bookshelf_test.go) · [Eleven volumes](../../dist/Coverage/index.html#frame/F26) |
| Full input and graphics checks | [startup.py](../coverage/startup.py), [probe_setup.go.txt](../coverage/probe_setup.go.txt) | [Responses and hashes](../../dist/Startup/steps.tsv) · [Setup gallery](../../dist/Coverage/index.html#check/setup) |

## Verification of the options and shelf build on 13 December 2026

- The signed ARM64 app ran on Metal in three processes sharing a private test folder. I confirmed Hard, Two, Large and Powerful, quit at Select Wizard, relaunched, and [started with the same values](../../dist/Startup/mac-options/index.html#restored). A third launch verified that choosing Impossible and cancelling left Hard intact even with Continue on the title screen.
- A rapid drag exposed a Mac issue that separate-tick scripted inputs missed. A local AppKit event check delivered mouse down, drag and mouse up less than a millisecond apart. The engine reported both endpoints during one update and the control used the first position twice. The game now records the two points independently. I repeated the [dropdown drag](../../dist/Startup/mac-options/index.html#difficulty-drag) and the [one-to-four gesture](../../dist/Startup/mac-options/index.html#dragged) in the signed app. I also [cancelled a drag by leaving the row](../../dist/Startup/mac-options/index.html#cross-row) and [cleared a realm](../../dist/Startup/mac-options/index.html#clear).
- The compressed save contained the same four settings, the four Life and four Sorcery books, Warlord, Archmage, the six spells shown, High Elf, purple, and the capital Fairwall. [Continue](../../dist/Startup/mac-options/index.html#continued) returned to that turn. The [receipt](../../dist/Startup/mac-options/receipt.json) records the executable, preference, save and screenshot hashes. The gallery has only the selected data and window captures. The QA saves and preferences stay separate from player data.
- Seventeen scripted launches of this build recorded 283 commands, 2,684 Metal draws and 190 full-size screenshots. The options, relaunch and shelf cases contributed 56 images. Their highest local corner counts were 2, 2, 1 and 1 for square sides of 3, 5, 7 and 10 pixels. The review threshold is 7. No tagged legacy draws occurred. The scanner detects repeated enlarged pixels and can miss softer artifacts. I also compared the actual menu, book and portrait renderings visually.
- The full screen audit for this build recorded 1,920 frames across 74 checks. [F01–F09 and F16–F29](../../dist/Coverage/index.html#check/setup) cover the options and wizard screens. The separate [gameplay replays](../coverage/replays.md) retain their original IDs.
- The unit tests round-trip all 216 combinations, cover malformed and partial preferences, verify every row and shelf boundary, and check the bindings. The scripted routes exercise both planes, retort dependencies, 11-book spell selection and keeping a draft on Back. The Mac window screenshots include the title bar at 3840 × 2224. The lossless renderer captures in the pixel tests are 2560 × 1440.

For the earlier opening build and the revision before this change, see [the opening record](README.md) and the private backup in `.build/bookshelf/original`. The [file index](options.tsv) compares this pass with that backup. It excludes its own file and the cumulative audit index.

The [current test results](../../dist/Startup/results.json) and [graphics audit](../coverage/README.md) also cover the later preset screens.

## Recheck

Run from the project root. The first command exercises logic and atlas bounds. The AppKit test sends mouse events to a private hidden window, with a single update covering both endpoints. The last command verifies archived renderer inputs, responses, captures and measurements. The [startup guide](README.md) describes how to record a new run. The [graphics guide](../coverage/README.md) describes the signed release check.

```sh
go test -mod=readonly -count=1 ./game/magic/inputmanager ./game/magic/setup ./game/magic/skin
python3 macos/coverage/drag.py
python3 macos/coverage/startup.py --verify dist/Startup
```

For the native check, use an empty temporary home. Confirm four nondefault values, quit before choosing a wizard, and reopen with the same temporary home. Drag quickly from book one to book four, then release another attempt outside the row. Confirm both book counts, clear and refill. Check that the portrait stays in sync on the spell, race and banner screens. Go back, then start a campaign. Verify the save and continue it after another restart.
