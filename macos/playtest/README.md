# HD campaign playtest

> For the unassisted Classic 1.31 run, see [Freya’s campaign](../../docs/rules/campaign.md) and the [local evidence viewer](#browse-the-unassisted-campaign).
>
> This is the historical campaign record. The subsequent [source and artwork audit](../coverage/README.md) addresses its graphics gaps. Use the [current gallery](../../dist/Coverage/index.html) and [screen guide](../coverage/guide.md) for the rebuilt HD edition. The frame IDs and file hashes below belong to the campaign build.

**Merlin won by Spell of Mastery on turn 1,356.** The [change log](changes.md) groups the fixes and notes the remaining gaps. [Changed files](changed-files.tsv) lists the source changes and artwork. The recorded evidence consists of 743 entries, 3,580 native captures and a command history for the whole campaign.

Use [the surface register](surfaces.tsv) to find a screen by its in-game name, issue ID, capture or source path. [The campaign journal](journal.md) tracks turns and decisions. The local inspection gallery lives in `dist/Playtest/index.html`. Open the gallery in a browser, filter by name or ID and click a frame to inspect the original 2560 × 1440 image.

## Start a regular campaign

Run these commands from the repository root after building the HD app. Choose a new identifier for each run. Leave the second command running and send input from another terminal.

```sh
python3 macos/playtest/build.py --campaign
python3 macos/playtest/play.py winter01 campaign
```

```sh
python3 macos/playtest/play.py winter01 w,36,opening
python3 macos/playtest/play.py winter01 l,1280,720,50,title
```

The campaign command accepts no launch flags. Its separate binary retains the opening and excludes the debug panel injector. Only the music and window settings change for the isolated run. Use New Game on the title screen. Keep the run folder under `.build/campaign/` private, including the argument list and binary digest in `origin.json`, captures, input, replies, local settings and saves. The historical `start` command below still defaults to the boosted sample.

### Verify the Merlin expedition

See the [campaign report](../../docs/rules/merlin.md) for the saved custom wizard, the two-plane survey, the loss to Sss’ra and the changes tested along the way. This is a separate run from the earlier 1,356-turn sample.

On the recording Mac, run `python3 macos/playtest/merlin_record.py` after the game has ended. This is an audit of a particular archived campaign. It needs the private `.build/campaign/merlin24/` directory with its original `campaign-player`, the `atlas` recording, the isolated preset and the saves. The field recorder also sampled the human fog, visible armies, rendered labels and resolved battle logs. Ordinary Freya recordings lack these fields.

The [audit](merlin_record.py) checks the launcher and input history, options, starting economy, troops and visibility. It compares the selected preset with the human wizard, then reconciles the opening site inventory with both planes at clearance and in the late autosave. A guardian win needs a treasure screen. Walk-ins need an exploration prompt and a matching group arriving at the site. Book counts, retorts and currency change on acceptance. The check follows the queue for artifacts, learned spells and prisoners. Run the synthetic tests without any player data via `python3 -m unittest discover -s macos/playtest -p 'test_*.py'`.

To rebuild the local [atlas](../../dist/Merlin%20131/index.html), keep the `checks/captures` follow-up screenshots and `effects` Studio gallery beside `atlas`. The publisher uses `cwebp` and `djxl` for missing preview images. The [check index](merlin_checks.tsv) identifies each follow-up by the relevant turn or controlled fixture and the fix commit. The three CSVs beside the atlas expose all opening sites, resolved battles and recorded tactical casts. They stay local.

Choose **Sites → Books & retorts** to inspect the four book finds and three retorts. The nearest saves on each side of a book reward show which spells entered the research pool. The same information appears in `sites.csv`. In **Spells → Mass Invisibility**, the two site links distinguish the research unlock on T523 from the treasure that taught the spell on T583.

The optional private `merlin24/trials.jsonl` contains separate Auto tests of the opening guardians. Each site gets the same wounded party from T606, with its original equipment and casting budget. The publisher checks the site, initial party, result and presence of a treasure offer before adding a collapsed **Separate Auto test** to each site. These tests finish before the player accepts any new loot. The three CSVs and the campaign totals exclude them.

```sh
python3 macos/playtest/merlin_atlas.py
python3 macos/playtest/check_merlin_atlas.py --out "$(mktemp -d)"
```

To compare against newer effects, render a separate gallery using the [Studio instructions](../../docs/rules/combat-effects.md) and pass its directory as `--studio` to the publisher. Keep the original results for reference.

### Verify the Freya run

For the [unassisted campaign](../../docs/rules/campaign.md), record a checkpoint on the first January map before issuing orders. Save a frame of the final score. Check the original recorder binary, launch arguments, options, fog, garrison, treasury, town, contiguous commands, tick counts and capture dimensions with Python 3.11 or later.

```sh
python3 macos/playtest/verify_standard.py solstice131 --expect-stalemates 7
```

Use `--in-progress` on a paused recorder to check a partial journal. Keep the original campaign binary for the digest check and use `--binary PATH` if it has moved. The verifier checks the campaign score trace and distinguishes conquest from Spell of Mastery. It can name a conquest win or loss when the human defeat flag was recorded. Read the score image to confirm the outcome and points. A battle, a timeout, a stalemate or simply closing the process cannot satisfy the final check. These are consistency checks on a local recording. They do not reproduce its random rolls.

For a different run, omit `--expect-stalemates` or supply its own count. On a completed run the verifier lists the line numbers of the tactical round limits when `play.log` is available. It recognizes both the old timeout message and the corrected stalemate message. An expected count requires the log. Winner messages alone cannot identify the human side or distinguish strategic battles.

Each requested save has to match the recorder's [map and event checks](driver.go.txt). The opening checkpoint is mandatory. After that, if a frame-only request falls during an event, the verifier requires the screenshot, the matching event trace and the absence of a save. It reports each refusal separately. For every successful save it opens the compressed file and compares the recorded human turn, gold, mana and city count. To check the verifier with synthetic records, run `python3 -m unittest discover -s macos/playtest -p test_verify_standard.py`.

### Browse the unassisted campaign

On the recording machine, keep the original campaign executable, `.build/campaign/solstice131`, and the separate verification runs named in the journal. The [indexer](standard_journal.py) runs the verification above. It joins the journal and the recording by command number, checks every named capture and save in the command ranges, matches all seven stalemates to log lines, and links verification runs to their source checkpoints.

```sh
python3 -m unittest discover -s macos/playtest -p 'test_*.py'
python3 macos/playtest/standard_journal.py
python3 macos/playtest/check_standard_journal.py
open "dist/Freya 131/index.html"
```

If the original executable has moved, pass `--binary PATH` to the indexer. The browser check uses an isolated Chrome profile. The HTML, screenshots and SHA-256 manifest stay in ignored `dist`. The index includes the recorded checkpoint names without copying saves or archives. Keep the viewer and all recordings out of Git.

For a stable link, use `#run/capture` on the index. Try `#solstice131/s09716` for the stalemate on turn 608 or `#solstice131/s09744` for the conquest score on 609. The arrow keys step through the captures in an entry. The **Replays** view switches to the follow-up checks. Each one can have different rolls and orders from the live campaign.

### Lossless screenshots

Recorders write fast PNGs during play. The [Freya journal](standard_journal.py), [Quest gallery](gallery.py), [coverage report](../coverage/report.py), [startup checks](../coverage/startup.py) and [replays](../coverage/journey.py) can archive new 2560 × 1440 captures when publishing. Install the Homebrew `jpeg-xl` formula for `cjxl`, `djxl` and `jxlinfo`. With `cjxl` and `jxlinfo` available, publishing uses lossless JPEG XL by default. Missing tools or `--keep-png` leave new captures as PNG. Viewing archived frames requires a browser with JPEG XL support.

The [archiver](../screenshots.py) runs `cjxl` at distance zero and effort 7, retaining colors even in transparent pixels. It checks encoder success, file size and header dimensions. A larger result or an unchanged size leaves the original PNG in place. Direct PNG links in the project notes are preserved. Identical captures in a batch can share APFS storage while remaining independently editable. The game, source paintings, movie and PNG previews need no JPEG XL tools.

Use the publishers for galleries so that their indexes and links stay consistent. For a finished, unpublished raw run, `python3 macos/screenshots.py /path/to/run/captures` archives eligible files **in place**. In Python, use `screenshots.resolve(path)` with the logical PNG path. It rejects ambiguous pairs. The Freya manifest hashes the stored file. Coverage and replay evidence retain their original PNG checksums.

Full evidence audits and individual PNG recovery use `djxl` and Go. Routine conversion skips this decoding pass. To recover a single PNG outside the gallery, run the following from the repository root. Use the recording toolchain for exact PNG checksums.

```sh
output=$(mktemp -d)
python3 macos/with_go_cache.py go run -mod=readonly ./macos/shotpng \
  "dist/Freya 131/frames/solstice131/s09716.jxl" > "$output/freya-s09716.png"
echo "$output/freya-s09716.png"
```

### Recheck saved turns after changing the engine

Set `MOM_DATA` as described in the [build instructions](../../README.md). Point the [checkpoint test](../../game/magic/game/checkpoints_test.go) at an absolute path to a completed HD run. It uses the current game loader, recompresses each manual save in memory and compares the result with the original. The recorder and game can stay closed.

```sh
MOM_TEST_CAMPAIGN="/absolute/path/to/current-run" \
  python3 macos/with_go_cache.py go test -mod=readonly -count=1 -v -run '^TestCampaignCheckpoints$' ./game/magic/game
```

The test skips the rotating autosave. It checks the HD map view, unit ownership, location and health as well as all serialized fields. It ignores the write timestamp and order within sets and maps. Older saves default to **Enemy Spells** on and **Wizard casts spells on AUTO** off when those preferences are missing. Explicit values must survive. Use the [separate import checks](../../docs/rules/saves.md) for DOS saves.

For older HD runs such as [Solstice and Merlin](../../docs/rules/byte-match.md#campaign-archives-and-garrison-limits), allow the first load to migrate the format. The legacy check includes the rotating autosave, checks gameplay facts across migration and then applies the full comparison on the next round trip. Both tests work entirely in memory.

```sh
MOM_TEST_LEGACY_CAMPAIGN="$PWD/.build/campaign/solstice131" \
  python3 macos/with_go_cache.py go test -mod=readonly -count=1 -v -run '^TestLegacyCampaignCheckpoints$' ./game/magic/game
```

## What the evidence means

- **quest** is the continuous campaign in the existing HD sample. Its starting state is the one in `game/magic/main.go` and `game/magic/game/hd_sample.go`. The campaign recorder explicitly passes `-sample` for a new quest. Its first scene is the overworld at Alderkeep. The [normal launch](../opening/README.md) plays the opening and waits at the title screen.
- A run and image stem such as `quest/orc` identify the PNG or JPEG XL file named `orc` in `.build/campaign/quest/captures/`. JSON files in `out` record the actual clicks, frames advanced, turn, panel, model counters and optional save name. Turn 0 in a log means turn 1 on the HUD.
- A second run is a **recheck** on a separate process. It may load a natural save from quest or start a separate sample. Random AI choices, map generation and individual fights need not match. The campaign retained the original executable while updates were checked in other processes. These replays do not determine the campaign outcome.
- A frame in **Before** identifies an earlier appearance or fault. **After** is a render observed after changing the code. A single frame in **Observed** records a surface checked without a visual change. A blank field is never evidence of coverage. The register distinguishes transient effects, individual menus and other layers of the same screen.
- Native frames include the game renderer and its scale transforms. Window chrome, pointer hardware, macOS system scaling, audio mix and physical input latency are outside the scope of those renders. The overlay uses an isolated working directory, HOME and TMPDIR, no music, and a small unfocused window. The frame buffer retains its production pixel dimensions.

- **Presentation replay** is a recheck with `game.review` in the recorded call path. It shows a one-time panel in a separate process using the same rendering code. It cannot establish whether the same offer will appear again on a given turn.
- To find a particular issue in `dist/Playtest/index.html`, enter `U01`, `T791 web strength`, `hd_hud.go T1120` or a save name. IDs and turn numbers match exactly. Choose **Campaign frames** to see the continuous run or **Every frame** to include all checks. Use **B** and **A** to switch images. A direct link can end in `#B147` or `#frame/quest/orc`.
- `dist/Playtest/captures.tsv` lists all recorded frames and the last checkpoint known to the recorder in that run. A capture can follow many moves after a save. `runs.json` records run origins when available. `commands.jsonl` contains one line per campaign action. `surfaces.json` lists sources and comparisons. Both the atlas and these files use one-based HUD turns.

## Play the last turn or another recorded position

Run from the project root on this Mac. The default is the final turn from `lastlight/VigilHD`. The app starts at turn 1,355 with 123 mana still due. Choose **Next Turn**. AI turns and the finale take time. The loaded game returns to the title.

```sh
python3 macos/playtest/resume.py
```

Alternatively, `python3 macos/playtest/resume.py quest/Airborne` loads the Wyvern encounter checkpoint. Add `--check` for verification without launching, or `--music` to enable music. The launcher verifies the digest and turn of the file under `dist/Playtest Saves/`, then assigns a separate home in `.build/manual-replays/`. New in-game saves made in that session and its log stay there. The signed executable receives a normal `-load` argument.

The [journal](journal.md) records nine reused save labels. The archive includes the 514 surviving campaign positions plus 52 from independent checks. `dist/Playtest/checkpoints.tsv` marks superseded records and lists the SHA-256 of each retained file. A reused name needs `--turn` and the launcher refuses the earlier missing position. Recheck origins use the exact time in the save header and loader log when available. Two early loads no longer have a matching file. Treat their frames as evidence of what was seen.

## Reproduce on the Mac

From the repository root, use the HD bundle's local GameData. All diagnostic saves, frames, commands and reports are ignored by Git. Never ship the overlay or the source data with a public build.

```sh
python3 macos/playtest/build.py
python3 macos/playtest/play.py check01 start
```

In another shell the following will inspect the opening, merge the starting company into the capital, open the city and inspect the Orc swordsman.

```sh
python3 macos/playtest/play.py check01 w,24,opening,Start l,1087,799,68 l,2240,1176,18,city r,1873,925,18,orc '?'
```

Each new run needs an unused directory name. For a branch, append `-load "$PWD/.build/campaign/quest/Alder02.magic-save"` to the start command. Save files use the engine's own serializer at rest on a human turn. Close the isolated playtest window to finish a recheck.

Commands take the form `l,x,y,ticks,shot,save` with optional trailing fields. Use `r` for a right click, `m` for pointer movement, `i` and `o` for wheel directions. A capital letter uses the centered 320 × 200 logical canvas (7×, offset 160 and 20). Lowercase uses native 2560 × 1440 coordinates. `w,90,example` advances 90 ticks and captures one frame. `?` reads the last report. The same controller can stop when the next decision comes up with `python3 macos/playtest/advance.py check01 --turns 3`. Check the current screen before driving it. The optional sentry action issues the normal Patrol command.

`build.py` uses Go's build overlay to substitute the input stream and gather captures. `driver.go.txt` batches normal simulation updates. It never assigns to a player, opponent, random seed, combat model, date, game rules or end condition. Results are observations at the end of commands. Frames that occur entirely between observations need their own short-step checks. Production builds omit all three hooks.

For the title and wizard setup checks, use `MOM_PLAYTEST_TITLE=1 python3 macos/playtest/play.py menu01 start`. The QA build can present named panels in a separate run using `MOM_PLAYTEST_REVIEW` as defined by `review.go.txt`. Keep that variable unset during real play. `replay.py SOURCE TARGET FIRST LAST` expects the target process to be waiting at the right starting position. It stops on divergence. Do not blindly replay old coordinates through a changed menu. In particular, `advance.py --routine` and `--reserve` contain decisions and image checks specific to the earlier campaign UI.

## Verify, regenerate and extend

```sh
export MOM_DATA="$PWD/dist/Master of Magic HD.app/Contents/Resources/GameData"
python3 macos/with_go_cache.py sh -ec '
  go test -mod=readonly -count=1 ./game/magic/... ./lib/... ./macos/playtest/...
  go vet -mod=readonly ./game/magic/... ./lib/... ./macos/playtest/...
  go run ./macos/playtest/pixelcheck -before
  go run ./macos/playtest/pixelcheck
'
python3 macos/playtest/gallery.py --refresh-page
python3 macos/playtest/verify.py
python3 macos/playtest/check_gallery.py
```

The scanner looks for the original 7× block pattern. Default input takes **After** when present and otherwise **Observed**. To review specific frames, append names such as `quest/orc supply/orc`. Visually inspect the resulting hot spots. The scanner does not measure general artistic quality.

`--refresh-page` preserves the Quest gallery's recorded run list. Omit that flag only to assemble a new gallery from all available runs. Later campaigns can share the same raw directory.

Keep the original `.build/campaign/` run folders to regenerate the evidence. The offline gallery and the sibling archive work without that cache. `gallery.py` checks step numbers, source links, image dimensions and capture references. It copies only recorded frames and QA checkpoints, attempting local APFS clones first. A full copy takes about 16 GiB on a file system without clone support. `verify.py` checks the offline copy of the recorded campaign, save digests and turn numbers, frame metadata, cited paths and documentation. It works without `.build/campaign/`. `check_gallery.py` checks links, search, navigation and the comparison controls with an isolated headless Chrome profile. It writes `.build/atlas-check.png`.

For later additions, retain existing IDs, use a new run name and append one tab-separated row to `surfaces.tsv` per state. Source names resolve from `game/magic/` or the repository root. Include an actual capture, exact action or checkpoint, what changed and any limitation. Attach the new ID to the journal or change log. Regenerate the atlas only after the new run has finished. The historical file inventory covers this campaign pass.
