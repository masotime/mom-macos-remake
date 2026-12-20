# Starting a campaign in Master of Magic HD

[Open the HD app](../../dist/Master%20of%20Magic%20HD.app) · [Game Options and shelves](options.md) · [Saved wizards](presets.md) · [Spell access](spellbooks.md) · [Mac walkthrough](../../dist/Startup/mac-presets/index.html) · [Startup screenshots](../../dist/Startup/index.html) · [Earlier restoration](../../dist/Coverage/index.html#check/opening) · [Graphics audit](../coverage/README.md) · [HD controls](../art/README.md)

## The new opening

A normal launch of the HD game with the tested English Classic 1.31 data plays a full-width, 71.83-second 3D film. The 13 scenes and nine sound cues follow the [music through its final chord](cinema/sync.md). The [scene guide](cinema/README.md) covers editing the performances, camera, lighting and effects.

[Watch the local film with sound](../../dist/Previews/Opening/Opening.mp4) or [compare it with Classic](../../dist/Previews/Opening/Compare-opening.html) in Safari. Select a thumbnail to jump to a shot or choose a musical cue to play from one second before the accent. The arrow keys step through individual frames. Both files contain material from your installation. Keep them together and private. A fresh checkout can [generate both previews](cinema/README.md#export-a-preview-with-sound) after packaging.

## Start a new game

1. Launch the HD app. The movie runs for about 72 seconds. Click or press Escape, Space, Return or keypad Enter to skip. A skip over New Game leaves you on the menu.
2. Choose [New Game](../../dist/Startup/index.html#custom-new-game). Use the four dropdowns to set difficulty, opponents, land size and magic. **OK** remembers your choices for the next game, even across a restart. **Cancel** leaves the last confirmed choices intact.
3. Choose a built-in wizard, [Saved Presets](presets.md) or [Custom](../../dist/Startup/index.html#custom-custom) below the portraits. For a custom wizard, select a portrait, type a name and use **Continue** or Return. Spend all 11 picks on books and abilities. Click a position or drag along a shelf and release to set the total for that realm. Click **×** at the left of a row to clear it. Right-click a book for help. Costs are on the right of each ability. Select starting spells for each eligible realm.
4. Reaching **Select Race** automatically saves a completed custom wizard. Next time, pick the wizard in **Saved Presets** and press **OK** to return here with the same books, retorts and spell choices. Choose your race and banner. The five races on Myrror require the Myrran ability. Name your capital or press Return to accept its name. The first turn starts in the new world.

**Naming a wizard or capital** works with the keyboard. The suggestion starts highlighted. Type to replace it or press Return to accept it. Click the field to append to the name. Double-click or press ⌘A to select it again. ⌘V pastes one line without submitting the form. Edited wizard names are retained when you go back and change the portrait.

**Back** preserves the custom draft, including prior spell choices that remain eligible. You can revisit Game Options and return to Custom. **Cancel** from Game Options discards the draft. Completed presets stay saved. A new campaign starts with ordinary exploration and resources.

**Quick Start** generates a random wizard and world. **Continue** opens the [autosave](../../docs/rules/saves.md#four-turn-recovery). The eight named slots remain available under **Load**. Use **F10** on the map or **Game → Quit** to update the autosave between four-turn checkpoints. On the title’s Load screen, **Back** or Escape returns to the title, **Quit** exits and saving is disabled. In a campaign use **Game → Save** after selecting a slot. HD saves live in `~/Library/Application Support/Master of Magic HD/Saves/`.

## What changed

This [file index](changes.tsv) compares the source and documentation to the build immediately before the startup fix. It omits itself and the cumulative campaign inventory.

The earlier HD launcher always called the Alderkeep demonstration before reaching the movie or title screen. A previous launch check even required that demonstration. Title and setup previews could pass while the user could never reach them through startup. The replacement check now waits for the ordered movie scenes, the final frame count and a drawn title menu. It rejects an automatically created or restored campaign.

| Area | Implementation and purpose | Evidence |
| --- | --- | --- |
| Launch | [main.go](../../game/magic/main.go) routes a normal launch through `runIntro`, `runMainMenu` and `runNewGame`. The window title identifies the HD app on both planes. The demonstration requires `-sample`. | [Signed app receipt](../../dist/Coverage/bundle.json) · [Opening log](../../dist/Startup/opening/game.log) |
| 3D movie | [The player](../../game/magic/intro/cinema.go) reads 2,155 pictures, following the [private soundtrack](../../game/magic/intro/score.go). The packager [assembles the shots](picture.py). | [Timeline](../../game/magic/intro/cut.json) · [Playback tests](../../game/magic/intro/cinema_test.go) |
| Original movie | [intro.go](../../game/magic/intro/intro.go) follows elapsed time even when macOS throttles a hidden window. The decoder in [frames.go](../../game/magic/intro/frames.go) streams one scene with two frames of read-ahead. Skipping restores the cursor, stops speech and cancels the stream. | [All 330 frame records](frames.tsv) · [Title](../../dist/Coverage/index.html#frame/OP03) · [Lightning](../../dist/Coverage/index.html#frame/OP09) |
| Title | [Main menu](../../game/magic/mainview/view.go) keeps New Game in place when Continue appears. [Hover text](../../game/magic/mainview/hd.go) explains the two start modes. The [Load dialog](../../game/magic/gamemenu/menu.go) distinguishes Back from Quit. | [No saves](../../dist/Startup/index.html#opening) · [Two saves](../../dist/Startup/index.html#continue) · [Load](../../dist/Startup/index.html#load) |
| Game Options | [Four dropdowns](../../game/magic/setup/hd_options.go) and [preferences](../../game/magic/setup/options.go). The confirmed settings live in `~/Library/Application Support/Master of Magic HD/NewGame.json`. | [Select](../../dist/Startup/index.html#options) · [Relaunch and cancel](../../dist/Startup/index.html#remember) |
| Books | [Interactive shelves](../../game/magic/setup/hd_bookshelf.go) and [art](../../game/magic/skin/bookshelf.go). The book collection below the portrait follows the wizard through setup. | [Mouse input](../../dist/Startup/mac-options/index.html#dragged) · [Limits and dependencies](../../dist/Startup/index.html#shelves) |
| Wizard | [New wizard](../../game/magic/setup/new-wizard.go) retains the draft across visits to presets and options. [HD setup](../../game/magic/setup/hd.go) separates hover from selection. The [portrait shader](../../game/magic/setup/portrait.kage) samples only the selected painting. | [Custom](../../dist/Startup/index.html#custom) · [Back through options](../../dist/Startup/index.html#myrror) · [Cancel](../../dist/Startup/index.html#cancel) |
| Saved Presets | [Picker](../../game/magic/setup/hd_presets.go), [storage](../../game/magic/setup/presets.go) and [older campaign recovery](../../game/magic/setup/preset_import.go). Each wizard retains the exact starting picks and the realm research draw. | [Guide](presets.md) · [Mac input](../../dist/Startup/mac-presets/index.html) · [Changes](presets.tsv) |
| Spell access | [Creation and treasure grants](../../game/magic/spellbook/research.go) use separate Classic 1.31 rules. Ten starting books in a realm unlock all 40 spells. | [Evidence and saves](spellbooks.md) · [Research preview](../../dist/Coverage/index.html#frame/F44) · [Changes](ten-books.tsv) |
| Names | [Editor](../../game/magic/ui/name_edit.go), [AppKit shortcuts](../../game/magic/ui/name_darwin.m) and [selection highlight](../../game/magic/skin/controls.go). Clicks inside the [capital field](../../game/magic/game/game.go) leave the prompt open. | [F04 selection](../../dist/Coverage/index.html#frame/F04) · [F18 caret](../../dist/Coverage/index.html#frame/F18) · [Capital](../../dist/Startup/index.html#custom-select-city) · [Tests](../../game/magic/ui/name_edit_test.go) |
| Testing | [Launch Services](../coverage/launch.swift) checks the signed app in temporary home directories. [Startup input](../coverage/startup.py) drives a separate, instrumented executable. The [old recorder](../playtest/play.py) opts into its historical sample. | [Responses and hashes](../../dist/Startup/steps.tsv) · [Results](../../dist/Startup/results.json) · [Files changed since the campaign](../coverage/changed-files.tsv) |

The original game data remains private on this Mac. The 101 [bundled archives](../../dist/Coverage/archives.tsv) matched the supplied originals. The initial backup for this change is under `.build/opening/original`. All test saves went to private directories. The normal launch with sound updated the app’s standard Latest.log. It remained at the title and made no campaign save.

## Classic 1.31 wizard checks

The [latest local replay](../../dist/Classic%20131%20Startup/index.html) covers 27 launch paths, 476 inputs and waits, 4,364 Metal draws and 322 captures at 2560 × 1440. It recorded no traced legacy draw calls. The largest repeated-corner counts at scales 3, 5, 7 and 10 were 4, 2, 2 and 2. The original 25-path gallery below remains a separate snapshot.

- Compare the [four Chaos and seven Sorcery start](../../dist/Classic%20131%20Startup/index.html#shelves-turn-one) with [eleven Nature books](../../dist/Classic%20131%20Startup/index.html#advanced-turn-one). The **Step** links open the measured campaign values. Both have skill 22. Only the single realm qualifies for the initial 3,000-point reduction to Spell of Mastery research.
- Inspect [six retorts](../../dist/Classic%20131%20Startup/index.html#bookless-six-retorts), [the automatic spells](../../dist/Classic%20131%20Startup/index.html#reuse-bookless-spell-list), [the remaining Arcane library](../../dist/Classic%20131%20Startup/index.html#reuse-bookless-research-list) and [turn one on Myrror](../../dist/Classic%20131%20Startup/index.html#reuse-bookless-turn-one). These used private preferences, including a preset loaded in a fresh process.
- The [comparison table](../../docs/rules/wizards.md#first-turn-checks) covers twelve first turns. Recheck the captures with `python3 macos/coverage/startup.py --verify "dist/Classic 131 Startup"`. The verifier checks the recorded skill, investment, Fame, troops, spell choices, library and research price again. Older galleries have their original checks and lack the new fields.

## Signed Mac app walkthrough

The [ten-book checks](spellbooks.md) compare a fresh wizard, a reused preset and a copy from the earlier 38-spell version with an eleven-book wizard. They check every spell name and the actual first-turn library.

The earlier [saved wizard walkthrough](../../dist/Startup/mac-presets/index.html) follows a custom wizard through a restart, comparison, confirmed deletion of a different preset and reuse in a fresh campaign. [Controls and technical notes](presets.md) · [Changes since the shelf build](presets.tsv)

The [earlier options walkthrough](../../dist/Startup/mac-options/index.html) follows the dropdowns through a full restart, a custom wizard and the first turn. [Controls, test notes and asset sources](options.md) · [Files changed since the earlier opening build](options.tsv).

### Earlier launch and naming check

The [19 window screenshots](../../dist/Startup/mac/index.html) show the earlier signed build, before the dropdowns and shelves, running with sound off and a temporary home. They include the macOS title bar at 3840 × 2224. These are JPEG records of actual input and navigation. The pixel audit uses independent 2560 × 1440 lossless images. The [receipt](../../dist/Startup/mac/receipt.json) records the executable hash, screenshot hashes, and values read back from the new save. The save itself stays in the test directory.

1. I skipped the movie with Space, clicked New Game, changed difficulty from Intro to Easy and chose Custom. The native keyboard test found that ⌘A had no effect in the initial implementation. Reading the modifier state in the game loop also missed this shortcut during native text entry.
2. The revised Mac handler listens for ⌘A and ⌘V only while a name has focus. In the rebuilt app I chose Freya, replaced the suggestion with one letter, selected it with ⌘A and [typed Lyra](../../dist/Startup/mac/index.html#typed-name) using individual keys. The automation tool’s bulk text action did not type in the game window. A [separate AppKit test](../coverage/shortcuts.py) dispatched real shortcut events using a private pasteboard containing an accented name and a newline. The scripted campaign checked the name command queue and text handling. The signed-app session used typing for both names.
3. I selected four Life books, four Sorcery books, Warlord and Archmage. I [replaced Endurance with Healing](../../dist/Startup/mac/index.html#healing), chose High Elves, picked a purple banner and renamed the capital Ash. Turn one showed Lyra and Ash on Arcanus.
4. I saved in slot one. The compressed save contained all six choices, including Healing and Confusion which were absent from the overland page. I quit, launched again, watched the movie finish at the [main menu](../../dist/Startup/mac/index.html#with-save) and clicked [Continue](../../dist/Startup/mac/index.html#continued). The restored position matched the name, capital, map, timestamp and turn.

## Previous restoration and setup checks

The game reads the supplied 320 × 200 `INTRO.LBX` sequence, including both logos. The local restoration contains 206 unique 1280 × 800 images for 330 exposures. The player preserves the original aspect ratio, fitting the image to 2304 × 1440 with black side margins on the 2560 × 1440 canvas. In HD at normal speed, the matching edition follows the same variable holds and fades as the 3D film. Other edits retain the old playback path. The restored frames still reflect the limited detail in the source. There are no interpolated animation frames.

On representative logos, the title and both wizard close-ups, nearest-neighbor enlargement exposed the original grid. Lanczos and xBR retained more steps or softened small features. The general, x4plus and anime variants of Real-ESRGAN were also compared. x4plus kept the gold title strokes and modeled facial shading most consistently in those samples. The large painted wizard portraits use a separate bounded Catmull–Rom filter. It kept more facial detail than bilinear sampling without spreading neighboring paintings into the crop. No learned model runs during play.

The 13 December 2026 check used Apple silicon and Metal. The [release check](../coverage/check_bundle.py) launched the signed app with sound disabled, waited for all 330 HD exposures and the main menu, then independently loaded turns 1 and 1,355. The app log counts from zero. The separate scripted run exercised the intro and title music players and all nine speech or effect cues at zero output volume. It verified player startup and cue order. A separate launch with default audio settings during the editor fix also played through to the title. Audio quality was not auditioned.

| Scripted route | What was verified |
| --- | --- |
| [Game Options](../../dist/Startup/index.html#options) and [relaunch](../../dist/Startup/index.html#remember) | Mouse and keyboard selection, no changes on open or hover, outside-click dismissal, saving on OK, a second process with the same preferences and cancellation of later edits. |
| [Shelves](../../dist/Startup/index.html#shelves) | Drag and release, clearing, cancellation, pick limits, right-click help and removing Nature Mastery only on a committed reduction. |
| [Elowen](../../dist/Startup/index.html#custom) | All 14 portrait previews, blank name handling, four Nature and four Sorcery books, Warlord and Archmage, replacing a spell, High Elves, purple banner, Wildmere and the first turn on Arcanus. |
| [Melisande](../../dist/Startup/index.html#myrror) | Back from spells through Game Options, switch Horus to Raven and retain the name, eight Nature books, Myrran and seven spells. Draconians started on Myrror. |
| [Aster](../../dist/Startup/index.html#ten-books), [reuse](../../dist/Startup/index.html#reuse-ten) and [old preset](../../dist/Startup/index.html#old-ten) | Ten Nature books and Archmage. Nine selected commons plus 31 to research. Reopen a copy missing two Very Rare spells and confirm that replay leaves the file unchanged. |
| [Verdant](../../dist/Startup/index.html#advanced) and [Merlin](../../dist/Startup/index.html#preset) | Eleven books, two uncommon and one rare spell alongside ten common spells, switching race from the banner page, and a preset with its original books and ability. |
| [Saved wizard](../../dist/Startup/index.html#reuse-wizard) and [eleven books](../../dist/Startup/index.html#reuse-eleven) | Compare the exact known spells and full research pools on the first turn across processes. Choose a different race and banner. |
| [Edit a copy](../../dist/Startup/index.html#copy-wizard), [delete](../../dist/Startup/index.html#delete-wizard) and [empty list](../../dist/Startup/index.html#empty-presets) | Change one starting pick, compare same-name versions, drag off Delete, cancel, delete both, restart and verify a built-in wizard creates no entry. |
| [Help and notices](../../dist/Startup/index.html#notices) | Settings and keyboard screens, conflicting Life and Death books, a missing ability prerequisite, right-click ability help and the locked Myrror warning. |
| [Continue](../../dist/Startup/index.html#continue), [Load](../../dist/Startup/index.html#load) and [shortcuts](../../dist/Startup/index.html#sample) | Dedicated autosave, F10, manual selection of slot one, return and quit actions, missing save, explicit save priority, sample and random starts. |

The 25 scripted launches used 413 input or wait commands and 3,750 completed Metal draws. The driver submitted mouse presses and releases at screen coordinates, skip keys, Backspace, selection and paste commands to the focused editor. It read the resulting player, settings, spells and capital from the campaign. It injected no preset game state. Existing saves were copied into isolated test folders. No tagged legacy draw occurred and no grid cluster reached the review threshold in the 277 full-size screenshots. The [full movie check](../coverage/movie.py) separately inspected every exposure at its midpoint at 2560 × 1440. All four grid counts were zero. The first frame of each scene is numbered zero in the [index](frames.tsv). The 221 distinct displayed images include fade levels on held frames.

The first setup capture of a suggested name now shows the gold selection. That hid the blinking cursor in [F04](../../dist/Coverage/index.html#frame/F04). The setup check now clicks in the field and captures the caret separately in [F18](../../dist/Coverage/index.html#frame/F18). Both states are part of the [wider audit](../coverage/README.md).

These tests detect repeated square pixels and known low-resolution sources. They cannot establish that every line is sharp, that neural restoration reproduced unknown fine detail, or that every combination of wizard options was exercised. The [visual gallery](../../dist/Startup/index.html) links each preview to its original capture and recorded state. The app contains no test driver.

## Launch shortcuts

From the project root, use only the switch you want. These commands start separate app processes using the normal HD save folder.

```sh
open -n "dist/Master of Magic HD.app"
open -n "dist/Master of Magic HD.app" --args -sample
open -n "dist/Master of Magic HD.app" --args -start
open -n "dist/Master of Magic HD.app" --args -load "$PWD/dist/Playtest Saves/quest/T001.magic-save"
```

The first command plays the movie and waits at the title. The others open the prepared Alderkeep sample, a random new game, and a named save respectively. A missing explicit save returns to the menu and is recorded in `~/Library/Application Support/Master of Magic HD/Latest.log`.

## Rebuild the movie

See [full recovery](../../README.md) for the first build after a fresh clone. For the 3D picture, use [the scene guide](cinema/README.md). To compare the new picture and any optional restoration against the recorded hashes, run `python3 macos/with_go_cache.py python3 macos/verify_assets.py --app "dist/Master of Magic HD.app"`. Add `--menu-only` to the background bundle check below to run it without the archived campaign saves.

### Recreate the optional fallback

The [Mac build](../build.py) also includes the restoration under `.build/opening/<INTRO.LBX SHA-256>` if present. This fallback keeps the original camera, framing and animation rate. Without that pack, the player can still filter original frames live. A damaged cache fails the packaging check.

For a fresh offline restoration, the following recreates the tested environment. The model download is only needed once. [The extractor](main.go) and [baker](bake.py) run locally. The baker checks the model digest before loading weights and writes a content index for the original palette and pixels. The packaged game needs no Python, network or model weights.

```sh
mkdir -p .build/opening
uv venv --python 3.11 .build/opening/.venv
uv pip install --python .build/opening/.venv/bin/python torch==2.15.0 numpy==2.4.6 pillow==13.0.0
curl -fL --proto '=https' https://github.com/xinntao/Real-ESRGAN/releases/download/v0.1.0/RealESRGAN_x4plus.pth -o .build/opening/RealESRGAN_x4plus.pth
python3 macos/with_go_cache.py sh -ec '
  .build/opening/.venv/bin/python macos/opening/bake.py
  python3 macos/build.py --hd
'
```

## Repeat the checks

The first group checks the signed app and the saved evidence. The remaining commands create fresh isolated captures. Use a separate working directory for each run. The checks require the Mac desktop and original English data described in [the Mac build guide](../README.md).

```sh
set -e
export MOM_DATA="$HOME/Downloads/master_of_magic_classic/DOS"
python3 macos/with_go_cache.py sh -ec '
go test -mod=readonly -count=1 ./game/magic/intro ./game/magic/inputmanager ./game/magic/setup ./game/magic/skin ./game/magic/ui
python3 macos/coverage/shortcuts.py
python3 macos/coverage/drag.py
python3 macos/coverage/check_bundle.py --background
python3 macos/coverage/startup.py --verify dist/Startup
python3 macos/coverage/movie.py .build/opening/release-exposures

work="$(mktemp -d "$PWD/.build/opening/recheck.XXXXXX")"
python3 macos/coverage/startup.py --out "$work/Startup"
MOM_CAPTURE_MOVIE=all python3 macos/coverage/render.py --out "$work/movie" opening
go run -mod=readonly ./macos/playtest/pixelcheck -multi -dir "$work/movie/frames" > "$work/movie/pixels.tsv"
python3 macos/coverage/movie.py "$work/movie"
'
```

The stored `.build/opening/release-exposures` directory belongs to this local run. On a new machine skip the check against that directory and use the fresh captures. The `MOM_CAPTURE_MOVIE=all` probe compares exact PNGs of the optional restoration using its historical ten-tick exposures and fades. The normal launch tests use the current edit, including the longer logo holds. When deliberately changing the restoration or model, review the new images before running `movie.py` with `--write` to accept changed hashes.
