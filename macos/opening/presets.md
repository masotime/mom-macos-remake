# Saved wizards in Master of Magic HD

[Open the game](../../dist/Master%20of%20Magic%20HD.app) · [Classic spell access](spellbooks.md) · [Mac walkthrough](../../dist/Startup/mac-presets/index.html) · [1440p setup checks](../../dist/Coverage/index.html#check/setup) · [Original library changes](presets.tsv) · [Game Options and shelves](options.md) · [Startup](README.md)

## Play a wizard again

Choose **New Game → OK → Saved Presets**. The button is beside **Custom**, below the fourteen built-in portraits. The most recently created wizard is selected. Click a card to inspect it. **OK** takes you directly to **Select Race** with your original spell picks. Race, banner and capital are fresh choices. **Back** from Select Race returns to the same preview.

To add a wizard, choose **Custom**, choose a portrait and name, spend all eleven picks, and confirm each applicable realm’s starting spells. **Preset saved** appears as soon as you reach Select Race, even if you quit before the game begins. A wizard with no spell choices saves there too. You can return to an unfinished draft during setup. A draft, a built-in wizard and Quick Start do not add entries.

| On the left | What the preview shows |
| --- | --- |
| [Wizard](../../dist/Coverage/index.html#frame/F31) | The name, portrait, shelf, number of books in each realm and retorts. The smaller books on every card help distinguish builds at a glance. |
| [Spells](../../dist/Coverage/index.html#frame/F32) | Your starting picks and automatic grants, including Artificer spells when applicable. With [eleven books](../../dist/Coverage/index.html#frame/F37) the two uncommon picks and one rare pick appear first. The ten automatic common spells share one line. |
| [Research](../../dist/Coverage/index.html#frame/F33) | The exact spells still available to learn, grouped by realm, plus Arcane. The count under the name excludes starting spells. Realm headings count all accessible spells, including those already known. Both [ten](../../dist/Coverage/index.html#frame/F44) and [eleven](../../dist/Coverage/index.html#frame/F38) starting books in one realm grant **all 40**. Ten gives 9 known and 31 to research. Eleven gives 13 known and 27 to research. [Finding a book later works differently.](spellbooks.md) |

Change the selected wizard to compare the same tab. Fourteen wizards fit at once. Scroll the [two-column list](../../dist/Coverage/index.html#frame/F39) or the [longer spell lists](../../dist/Coverage/index.html#frame/F34) separately with the wheel, trackpad or scrollbar. Click above or below the thumb to move a page.

- **Edit copy** starts at the name with your existing books, retorts and eligible picks. Back from the name lets you change the portrait. Finish the copy to save it. Different choices with the same name get labels such as **Elowen (2)** in this list only. Making the same wizard again keeps its original research draw and one entry.
- **Delete** beside **Back** opens a [confirmation](../../dist/Coverage/index.html#frame/F35) naming the selected wizard. Dragging away from the confirmation button leaves the dialog open. Cancel or Escape keeps the wizard. Confirming Delete removes just that preset. Campaign saves remain playable. The [empty list](../../dist/Coverage/index.html#frame/F30) has a direct shortcut to Custom.
- **Arrow keys** move the selection. **Home** and **End** go to the first and last entries. **Tab** and **Shift-Tab** switch preview tabs. **Page Up** and **Page Down** page a long spell list, otherwise the wizard grid. **Return** uses a preset. **Delete** or **Backspace** opens the confirmation. **Escape** backs out.

## What persists

The HD app stores one versioned JSON file per wizard in `~/Library/Application Support/Master of Magic HD/WizardPresets/`. The adjacent `NewGame.json` holds your four world settings. Campaigns stay in `Saves/`. Back up the preset directory along with those files to keep all three independently.

On the first visit to Select Wizard, the app looks for older custom wizards in local HD saves. It creates the presets directory once, even when the list is empty. **Keep that directory** if you delete all your presets and want the list to stay empty. Removing the directory externally resets the first-visit check.

Older campaigns did not record the initial picks separately. The version 1 [campaign serializer](../../game/magic/player/serialize.go) preserves the order of known spells. Starting picks precede Magic Spirit, Spell of Return and any Artificer grants. Spells learned or traded later follow these. Recovery keeps only the starting picks and puts subsequently researched spells back in the available pool. It checks the order of the automatic grants, the exact 11-pick budget, dependencies, realms and per-rarity quotas. The turn number is irrelevant. A human wizard indistinguishable from a stock choice, a changed build with extra books, an expanded research pool, or an ambiguous sequence is skipped. Old drafts without a campaign file cannot be recovered. The importer opens campaign files read-only. It never changes the campaign save format.

An older ten-book preset that was missing two Very Rare spells regains them automatically when opened. No re-creation or manual resave is needed. [The compatibility checks](spellbooks.md) also cover campaigns with a recognizable ten-book start.

A preset stores a portrait ID, name, books, retorts and canonical spell names. The filename is a digest of the player's choices. The automatic research draw stays with the wizard. It excludes Arcane spells, which the game always supplies. The same spells remain eligible at the start of a new campaign. The order of research offers, events and discoveries can vary.

New files use a temporary file and a same-directory rename. Loading resolves spell names against the current catalogue, checks prerequisites, realm conflicts, rarity limits and duplicates, and leaves unreadable files untouched. An in-game notice reports a failed save, read or deletion. The player can continue setup even if saving fails.

## Where to make changes

| Area | Code | Check |
| --- | --- | --- |
| New Game and custom completion | [main.go](../../game/magic/main.go), [setup transitions](../../game/magic/setup/new-wizard.go), [wizard buttons](../../game/magic/setup/hd.go) | [Race screen with save confirmation](../../dist/Coverage/index.html#frame/F41) |
| Files, validation and recovery | [presets.go](../../game/magic/setup/presets.go), [preset_import.go](../../game/magic/setup/preset_import.go), [atomic writer](../../game/magic/setup/options.go) | [Round-trip, import, variants and invalid records](../../game/magic/setup/presets_test.go) |
| Library and preview | [picker](../../game/magic/setup/hd_presets.go), [cards and spells](../../game/magic/setup/hd_preset_preview.go), [scrolling](../../game/magic/setup/hd_preset_scroll.go), [shelf](../../game/magic/setup/hd_bookshelf.go), [setup pointer](../../game/magic/setup/hd_options.go) | [Partial list](../../dist/Coverage/index.html#frame/F36), [last row](../../dist/Coverage/index.html#frame/F40), [retorts only](../../dist/Coverage/index.html#frame/F42), [Artificer](../../dist/Coverage/index.html#frame/F43) |
| Starting knowledge and research | [Preserved draws](../../game/magic/game/model.go), [starting and treasure rules](../../game/magic/spellbook/research.go), [player](../../game/magic/player/player.go) | [Research tests](../../game/magic/spellbook/research_test.go), [mixed realms](../../dist/Startup/index.html#reuse-wizard), [ten books](../../dist/Startup/index.html#reuse-ten), [eleven books](../../dist/Startup/index.html#reuse-eleven) |
| Mouse-up during a decision | [HD decision](../../game/magic/ui/hd_decision.go), [input manager](../../game/magic/inputmanager/input.go) | [Drag and release](../../dist/Startup/index.html#delete-wizard), [native window](../../dist/Startup/mac-presets/index.html#confirm) |
| Reproduction | [Input routes](../coverage/startup.py), [rendered states](../coverage/probe_setup.go.txt), [screen index](../coverage/guide.md) | [Input log](../../dist/Startup/steps.tsv), [graphics audit](../coverage/README.md) |

## Why the picker looks this way

Adding saved wizards to the built-in grid would have shifted familiar portraits and made an accidental click start the next step. A separate grid keeps the requested two buttons and allows a preview before confirming. In the first rendered version small book spines below each name were hard to read at window scale. The selected layout uses taller spines beside the name and a second line when a long name needs the full width. Separate Wizard, Spells and Research tabs keep the portrait and shelf large while allowing a complete research list.

## Verification on 13 December 2026

- [The ten-book check](../../dist/Startup/index.html#ten-books) used Nature and Archmage. [A fresh process](../../dist/Startup/index.html#reuse-ten) and [a private copy with the old draw](../../dist/Startup/index.html#old-ten) both produced the same 40 Nature spells. See [the rule, evidence and changes](spellbooks.md).
- Before the ten-book correction I checked the [signed Mac app](../../dist/Startup/mac-presets/receipt.json) on Metal in three processes sharing a private test profile. A copy of an older custom wizard appeared in the library. I created Iris and changed the two uncommon spells and one rare spell. I quit at Select Race. A fresh launch showed both wizards. Cancelling a deletion left both preset files unchanged. Confirming it removed the selected preset. A third launch showed only Iris. See the [22 window captures and steps](../../dist/Startup/mac-presets/index.html).
- I used Iris to start a new High Elf campaign on Arcanus with a purple banner. I compared the [saved spell lists](../../dist/Startup/mac-presets/receipt.json) with the preset and checked the original campaign's bytes separately. The new game had the three selected spells, all ten Nature commons and the two automatic Arcane spells. There were 27 further Nature spells and 12 Arcane spells left to research.
- The first native check exposed a click problem that ordinary scripted input missed. During a fast click on Delete, the game sampled the cursor at (647, 781) while AppKit recorded mouse-up at (1417, 836), inside the button. Checking the release event also prevents confirming a drag that ends outside. The [drag-off regression](../../dist/Startup/index.html#delete-wizard-drag-out) deleted a test entry on the old code. It keeps both entries and the open dialog on the corrected code. The [native Cancel check](../../dist/Startup/mac-presets/index.html#cancelled) and a separate [confirmation](../../dist/Startup/mac-presets/index.html#deleted) both passed.
- The first recovery check incorrectly treated the saved turn index 1 as the new game. The HUD displays index 0 as Turn 1. I compared 514 archived snapshots from one campaign. The original picks appeared before the automatic grants in every snapshot. A second test used seven files in a private directory. It recovered three distinct real custom builds from indices 0 and 1, plus a simulated index 138 with four researched spells. It skipped a stock wizard, an expanded build and an ambiguous spell sequence. All seven source files stayed byte-identical.
- Tests with the installed catalogue covered all 55 single-realm book counts, one to eleven for each of the five realms. Additional tests covered validation failures, exact repeats, renamed copies, draft isolation, a 35-entry list and fractional wheel deltas. The first five preset routes added 83 commands, 630 Metal draws and 52 full-size captures to the [startup checks](../../dist/Startup/results.json). The largest detected grid clusters for 3, 5, 7 and 10 pixel squares were 4, 2, 2 and 2 in these five routes. The review threshold is 7. The setup probe produced 39 captures including 15 new frames, F30 through F44. No legacy draws were recorded in either set. Pixel scans detect repeated square patterns and do not measure artistic fidelity.
- All setup, import and campaign writes for verification used test profiles. A separate diagnostic launch reached the opening in the regular profile and refreshed `Latest.log`. The player's `NewGame.json` and save matched their original SHA-256 checksums. The shipped executable does not contain the diagnostic trace.

## Repeat the checks

From the project root, use the bundled English data for the full 55-case test. The last command runs a fresh input capture into a new temporary directory. The other checks use the stored records.

```sh
export MOM_DATA="$PWD/dist/Master of Magic HD.app/Contents/Resources/GameData"
go test -mod=readonly -count=1 ./game/magic/setup ./game/magic/spellbook ./game/magic/player ./game/magic/game
python3 macos/coverage/startup.py --verify dist/Startup
python3 macos/coverage/startup.py --out "$(mktemp -d)/Startup"
```

For a manual check, give the Mac app a temporary home and place copies of older custom and stock saves in its `Saves/` folder before opening New Game. Restore a preset through **OK**, then return to the library and use **Edit copy**. Change one spell and complete the copy. Check both variants and their actual research lists. Cancel, then confirm deletion of one. Quit and restart with the same test home. The deleted preset should stay absent and the original campaigns should remain loadable.
