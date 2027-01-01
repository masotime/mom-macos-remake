# Master of Magic on Apple Silicon

For a fresh clone, follow the [recovery instructions](../README.md). The game needs the 101 English Classic LBX archives from your own installation. For Classic 1.31 the build mixes the intro soundtrack from your own installation. The [3D opening](opening/cinema/README.md) uses the original timeline. The app and screenshot links on this page open local build results and development records, which are excluded from the public repository.

**[Master of Magic HD.app](../dist/Master%20of%20Magic%20HD.app)** plays the opening movie and waits at the main menu. Click or press Escape, Space or Return to skip the movie. Choose **New Game → set the options → OK → Custom** to design a wizard. Choose **Quick Start** for a random campaign. **Continue** opens the [autosave](../docs/rules/saves.md#four-turn-recovery). **F10** updates it immediately on the world map. **Game → Load autosave** reloads it after confirmation. **Load** also offers eight manual slots.

**[Map Studio](../dist/Map%20Studio.app)** generates and paints Arcanus and Myrror. Save both planes together, then select the layout under **New Game → Campaign map**. See [map controls and starting positions](studios/README.md#map-studio).

**[Cutscene Studio](../dist/Cutscene%20Studio.app)** opens on Merlin learning Summoning Circle. **[Combat Studio](../dist/Combat%20Studio.app)** opens on Longbowmen facing a Guardian Spirit. Both work independently of your saves. [Studio guide](studios/README.md) · [Local preview movies](../dist/Previews/Animation-studio/index.html)

**[Diplomacy Studio](../dist/Diplomacy%20Studio.app)** opens on Merlin greeting Tlaloc. Pick a line, change the speaker or player name and listen with the game's normal or hostile music. [Dialogue controls and comparisons](studios/README.md#diplomacy-studio)

**New Game** remembers the four dropdown choices when you press **OK**. Cancel keeps your last confirmed settings. In **Custom → Books and Abilities**, click the position for the number of books you want or drag along the shelf and release. Click **×** to empty a realm. The shelf under the portrait shows your committed books.

**Saved Presets** is next to Custom. When you finish a custom wizard and reach Select Race, the game saves the wizard with its starting spells and research pool. Next time, select that wizard, check **Wizard**, **Spells** or **Research**, and press **OK** to choose a new race and banner. **Edit copy** keeps the original. **Delete** asks for confirmation and leaves campaigns intact.

For map controls and finances, see the [gameplay guide](coverage/gameplay.md) or [view the local screenshots](../dist/Gameplay%20UX/index.html). Hover over land to survey it, click a distant tile to preview a route, or click a resource in the strip below the minimap to inspect empire income.

[Using saved wizards](opening/presets.md) · [Mac walkthrough](../dist/Startup/mac-presets/index.html) · [Preset changes](opening/presets.tsv)

[Game Options and spellbook controls](opening/options.md) · [Options and shelf walkthrough](../dist/Startup/mac-options/index.html) · [Setup changes](opening/options.tsv)

The [startup guide](opening/README.md) covers the opening, setup, save behavior and the optional `-sample` launch. [Earlier Mac walkthrough from naming through Continue](../dist/Startup/mac/index.html). [Browse the 1440p startup checks](../dist/Startup/index.html). See the [play guide, preview images and art sources](art/README.md) for controls, saves and the Blender workflow. To rebuild this version, run `python3 macos/with_go_cache.py python3 macos/build.py --hd`.

[Current graphics audit](coverage/README.md) · [Compare the HD builds](../dist/Coverage/index.html) · [Screen guide](coverage/guide.md) · [Saved-turn replays](coverage/replays.md) · [Changes since the campaign](coverage/changed-files.tsv)

[Campaign atlas](../dist/Playtest/index.html) · [Campaign changes and original gaps](playtest/changes.md) · [Turn journal](playtest/journal.md) · [Screen register](playtest/surfaces.tsv) · [Changed files](playtest/changed-files.tsv) · [Recheck instructions](playtest/README.md)

The HD playtest reached a Spell of Mastery victory on turn 1,356. Start at U01 in the atlas to compare the Orc Swordsmen card, B46 for combat or F23 for the ending. Use `python3 macos/playtest/resume.py` to open the last playable turn from the local archive with a separate save folder. HD saves from normal play live under `~/Library/Application Support/Master of Magic HD/Saves/`.

## Standard edition

Open **Master of Magic.app** in the [dist folder](../dist/). Space skips the intro. Choose **New Game** to set up a wizard or **Quick Start** to play a random one. Return accepts the suggested capital name.

Press **G** on the world map, select a slot, enter a name and click **Save** before quitting with ⌘Q. Use **Load** for a named slot. **Continue** opens the dedicated autosave, updated every fourth turn, with **F10**, or by **Game → Quit**.

- Saves live in `~/Library/Application Support/Master of Magic/Saves/`.
- The last launch log is `~/Library/Application Support/Master of Magic/Latest.log`. Look for `Renderer: Metal (darwin/arm64)`.
- The local bundles contain the original GOG data. Keep them private. Rebuilding replaces the app and leaves saves alone.

## Which project to change

The working tree is based on [Kazzmir's Go engine](https://github.com/kazzmir/master-of-magic/tree/8a1ec1d5347625ee56cb91f6382adc7031e0b0ee). Ebitengine renders with Metal on this Mac. Go packages separate most of the rendering, simulation and AI. That makes this the development version for future art and gameplay changes. Its world generation, AI and save format differ from the DOS game. The local build fixes starting cities being placed next to one another across the horizontal map edge.

| Change | Start here |
| --- | --- |
| Opening, title and wizard setup | [Startup](../game/magic/main.go), [movie](../game/magic/intro/), [main menu](../game/magic/mainview/) and [wizard setup](../game/magic/setup/) |
| Replace an image at load time | [Image cache](../game/magic/util/image-cache.go) and [LBX reader](../lib/lbx/) |
| Map appearance and effects | [Map drawing](../game/magic/maplib/map.go) and [Kage shaders](../game/magic/shaders/) |
| Combat visuals and rules | [Battle screen](../game/magic/combat/combat-screen.go) and [combat model](../game/magic/combat/model.go) |
| Unit attributes and city economy | [Units](../game/magic/units/unit.go) and [cities](../game/magic/city/city.go) |
| Campaign rules, AI and persistence | [Game model](../game/magic/game/model.go), [AI](../game/magic/ai/) and [serialization](../game/magic/serialize/) |

For graphics work, keep original archives intact. The standard build uses the original art. The HD build loads the [new 3D opening](opening/cinema/README.md) from its own resources and selects embedded paintings, scalable type, shaders and prerendered formations at draw time. Look up a painting and its recipe in [the asset inventory](coverage/assets.tsv) and its use in [the source review](../dist/Coverage/calls.tsv). There is no separate mod installer.

**ReMoM Classic.app** is an experimental comparison build of [ReMoM](https://github.com/jbalcomb/ReMoM/tree/ab2e44aa3ab43e6dafaffc34da17238055839dba), whose goal is fidelity to version 1.31. It runs C and SDL2 on Metal. The [Mac patch](reference.patch) covers ARM64 pointer alignment in a UI table, bundle data lookup, high DPI and windowed startup. Its settings and game files live under `~/Library/Application Support/ReMoM/`. Use separate campaigns for the two apps. ReMoM reads .GAM files and the Go engine uses .magic-save files.

## Rebuild from the project root

Quit the game before rebuilding it. The main build uses Python 3, Go 1.27 or later and Apple command line tools. It reads the 101 English Classic LBX files from `~/Downloads/master_of_magic_classic/DOS`. Pass `--data "/path/to/DOS"` to use a different source directory. The GOG Linux installer next to the DOS directory supplies the optional icon. No installed game, DOS executable or emulator is needed to run the finished app.

```sh
python3 macos/build.py
open "dist/Master of Magic.app"
```

The optional comparison build also needs Git, CMake, Ninja, CONFIG.MOM and MAGIC.SET. The [reference builder](reference.py) pins revisions of ReMoM, SDL2, SDL2_mixer and GoogleTest under `.build/`. Make any enduring changes to the comparison build in the patch. Both apps are signed locally.

```sh
python3 macos/build.py --reference
go mod verify
go test -mod=readonly ./game/magic/... ./lib/...
```

## Local verification

Both signed ARM64 apps reported Metal on this Mac. All 101 bundled LBX files in each matched the originals byte for byte. The Go build passed an interactive save, quit, relaunch and Continue check. A fresh game reached turn two and saved the selected research spell after the [placement fix](../game/magic/placement_test.go). The reference build opened a .GAM created by its own simulation. The full campaign described above was played in the HD edition. Cross-engine save conversion and exact DOS behavior remain unverified.
