# Master of Magic HD at 2560 × 1440

[Play HD](../../dist/Master%20of%20Magic%20HD.app) · [28 × 20 map](../../dist/Playtest/frames/supply/opening.png) · [Garrison](../../dist/Playtest/frames/supply/march.png) · [21 × 15 map](../../dist/Playtest/frames/magnify/closer.png) · [Surveyor](../../dist/Playtest/frames/quest/surveyor.png) · [Capital](../../dist/Playtest/frames/supply/garrison.png) · [Sample battle](../../dist/Playtest/frames/muster/training.png) · [Formations](../../dist/Playtest/frames/shade/line.png)

The [opening movie](../opening/README.md) leads to a main menu. Select **New Game**, set the options and choose **OK**. Select a preset or **Custom**. Custom lets you choose the portrait, name, books, abilities and eligible spells. Choose a race and banner, then name your capital. Ordinary campaigns begin with the nearby area visible. Saved campaigns keep their exploration history.

For live previews of the 196 unit designs, spell discoveries and outpost founding, see [the animation studios](../studios/README.md). The guide also covers the [Blender scripts for the lectern and founding party](stage/). The [chamber cast](stage/conquest/README.md) covers wizard proportions, acting, cloth and hair across six camera setups.

The examples below use the optional Alderkeep sample. Launch it with `open -n "dist/Master of Magic HD.app" --args -sample` from the project root. You start as Merlin with the High Men, two rivals, a neutral faction and a hand-prepared valley. The enlarged starting city, treasury, mixed field army and area revealed 15 tiles in each direction belong to the sample. The surrounding world, encounters, buildings and battles can vary.

[Compare 1440p frames](../../dist/Playtest/index.html) · [Campaign journal](../playtest/journal.md) · [Find a screen or a fix](../playtest/changes.md) · [Latest art prompts](prompts/)

[Gameplay guide](../coverage/gameplay.md) · [Gameplay screenshots](../../dist/Gameplay%20UX/index.html) · [Art gallery](../../dist/Coverage/index.html) · [Graphics audit](../coverage/README.md) · [Artwork inventory](../coverage/assets.tsv) · [Screen guide](../coverage/guide.md)

## Try it

| Control | What to look for |
| --- | --- |
| **V** or the grid size below the minimap | Cycle through **28 × 20** (default), **21 × 15** and **14 × 10**. The toolbar and sidebar stay the same size. |
| **−** and **+** or scroll | Zoom one step at a time. The widest setting shows **42 × 30** tiles. City names appear at 28 × 20 and closer. |
| Minimap | The entire current plane stays in view. Click a tile to center on it or drag the light rectangle to pan. When the view crosses the east–west edge, you can drag either half. Unexplored land and water stay hidden. |
| Map hover | The lower corner compares tile yields with a city's maximum population, production and gold bonuses. Special resources, scouting and settlement restrictions appear when relevant. The panel moves aside to keep your target clear. |
| **Info → Surveyor** | Open the full survey and hover over a square to inspect it. **Cancel** or **Esc** returns to the map. |
| **Info → Mirror** | Check your bookshelf and retorts. Right-click a known rival in **Magic** to see theirs. Hover over a retort name here or during wizard setup for its effect. |
| Gold, mana or food | Click the narrow strip under the zoom controls for **Empire income**. **Itemize** expands grouped sources. Use the **Power** tab to trace mana back to cities and nodes. |
| **Esc** | Open **Game** on an unobstructed map. Otherwise close the topmost help page, book, report, unit card or menu. Esc backs out of cancellable orders and confirmation dialogs. Required decisions such as picking research or deciding a captured city's fate still need a choice. Place any carried vault item before closing. |
| **C** or **Capital** | Inspect the buildings and citizens. Look for the orange forge, sparks and moving smoke in the Smithy. Hover over a building to identify it. Use **OK** to return. |
| **Resources** in a city | Compare **Net** food and gold in this city with **Empire** after upkeep. Click either empire figure to inspect the full report. Click the local values for a city breakdown. |
| **Change** in the capital | Inspect [buildings](../../dist/Playtest/frames/ports/unchanged.png) or [recruits](../../dist/Playtest/frames/order/knights.png). Right-click a choice for help. Left-click a recruit’s stats or abilities for details. **OK**, Enter or a double-click applies the selection. **Cancel** or Escape keeps the current project. |
| **Cities** | Left-click a city to visit it. Right-click its row to choose production. [View the city list](../../dist/Playtest/frames/populace/list.png). |
| **Armies** | Hover over a portrait to locate a stack. Right-click a unit for details. [View the roster](../../dist/Playtest/frames/braxcheck/armies.png). |
| [Unit card](../../docs/rules/field-notes.md) | Check the surviving figures and the count beside the unit’s name. Left-click a stat, rank, ability or spell to read its effects. **Remove** asks before cancelling a spell. |
| **T** in the development sample only | Launch with `-sample` for training. Direct the blue Spearmen or choose **Auto** to watch a battle. Neither training wizard knows combat spells. **Esc** returns to the map. Both armies are temporary. |
| **Center on unit** | Follow the gold shimmer around the selected army on the overhead map. Click the button above **Capital**, double-click a sidebar portrait or press **Space** to return to its tile and plane at the current zoom. |
| Unit portraits | Single-click to change the active group. Double-click to center the map with the original group and its orders intact. Click an adjacent grassland tile to move. Use **Done** for each remaining group, then **Next Turn**. Choose a research spell when prompted. |
| Distant destination | Click once to move to any tile the army can reach this turn. A destination that requires another turn opens the route preview. Gold shows the steps available this turn, turquoise the rest. **Move** or **Enter** confirms. **Cancel**, right-click or **Esc** preserves the previous orders. |
| Check a route | Right-click an army in the field or choose it in **Armies**. With no army selected, left-click one to see its orders. Clicking it again keeps the route. The gold ring marks the destination. **Stop route** cancels the remaining steps. Travel time assumes uninterrupted movement, and unknown terrain can change the estimate. |
| **G** or **Game** | Select a slot, type a name and choose **Save**. On the next launch, choose **Continue** or use **Load** to pick a slot. |

Zoom stays in place through dialogs, visits to the capital and targeting. New HD saves restore their own zoom, map center, plane and selected company or idle state. Older saves can lack this view data. Each fresh sample starts at 28 × 20.

The HD save folder is `~/Library/Application Support/Master of Magic HD/Saves/`. The renderer log is `~/Library/Application Support/Master of Magic HD/Latest.log`. The standard app and ReMoM keep their own saves. Existing key assignments in **Settings** take precedence over the new shortcuts.

## Art and source files

The illustrated assets use the built-in ImageGen tool in generation mode. The prompt files below record the production prompts. PNGs are embedded in the Go executable at build time. Fonts and animation remain separate from the painted backgrounds.

| Art | Files | How to change it |
| --- | --- | --- |
| Original HD portraits, icons and leather panel | [Source sheets](../../game/magic/skin/) · [Prompts](overworld/prompts.md) | [Sheet coordinates](../../game/magic/skin/skin.go) and [unit mapping](../../game/magic/skin/unit.go) |
| Portraits, abilities, relics, event scenes, cities and the finale | [Campaign and audit prompts](prompts/) · [Paintings](../../game/magic/skin/) · [City sheets](../../game/magic/cityview/hdart/) | [Roster](../../game/magic/skin/roster.go), [relics](../../game/magic/skin/relics.go), [controls](../../game/magic/skin/controls.go) and [scenes](../../game/magic/skin/scenes.go) |
| Ground, ocean, vegetation, relief, sites and resources | [Sources](../../game/magic/maplib/hdart/) · [Prompts and details](terrain/README.md) | [Terrain renderer](../../game/magic/maplib/hd_terrain.go) and [water shader](../../game/magic/maplib/hdart/landscape.kage) |
| Buildings, citizens, houses and city panorama | [Source sheets](../../game/magic/cityview/hdart/) · [City prompts](city/prompts.md) · [District](city/district.md) · [Other production art](city/production.md) | [Building masks, fire and smoke](../../game/magic/cityview/hd.go) and [city layout](../../game/magic/cityview/hd_panel.go) |
| 196 animated unit models and five battlefields | [Editable Blender scene](figure/sun-guard.blend) · [Render scripts and instructions](figure/README.md) · [Rendered sheets](../../game/magic/combat/hdart/) | The 12 poses each have eight directions. The [figure renderer](../../game/magic/combat/hd_figure.go) tints cloth and enamel for six banner colors. |
| Text | [Alegreya](https://github.com/google/fonts/tree/main/ofl/alegreya) and [Cinzel](https://github.com/google/fonts/tree/main/ofl/cinzel) | [Type rendering](../../lib/font/hd.go) and [heading rendering](../../game/magic/game/hd_art.go). The app includes both OFL licenses. |

To change the starting scenario or practice encounter, edit [hd_sample.go](../../game/magic/game/hd_sample.go). The [camera and zoom settings](../../game/magic/game/hd_view.go), [main map controls](../../game/magic/game/hd_hud.go) and [minimap](../../game/magic/game/hd_minimap.go) use the original game state. The world view fills the widescreen canvas. City and combat use a centered 2240 × 1400 area with a decorative surround. This retains their original click geometry and aspect ratio. The window is resizable.

## Rebuilding and scope

Run these commands from the repository root with the original English GOG archives in the [Mac build location](../README.md). The included renders are ready to use. Blender is needed only to change the 3D renders.

```sh
python3 macos/with_go_cache.py sh -ec '
  go test -mod=readonly ./game/magic/... ./lib/...
  python3 macos/build.py --hd
'
open "dist/Master of Magic HD.app"
```

The [production chooser](../../game/magic/cityview/hd_build.go) uses a dedicated painting for each standard building, with a compact gate for City Walls. Housing uses a cottage, hut or treehouse according to the city's race. [Recruitment](../../game/magic/cityview/hd_build_unit.go) shows the unit portrait, starting rank, training and equipment. [Help](../../game/magic/ui/hd_help.go), resource details, confirmations and unit cards share fitted text and illustrated controls.

The [source audit](../coverage/README.md) followed the [campaign](../playtest/changes.md). The [screen guide](../coverage/guide.md) covers the additional terrain, settlements, unit models, spells, abilities, equipment, city enchantments, events and endings. The game still uses the original archives for data and some measurements and timing. Overworld terrain can repeat, and the decorative banks are an approximation of the tile boundary. [Terrain notes](terrain/README.md) explain the measured bounds.

The earlier continuous campaign used the existing HD sample with scripted mouse input and combat Auto in some battles. It reached the Spell of Mastery ending in December 1512. Changes were tested separately from saved positions, and some randomized offers were shown in isolation. The locally signed ARM64 build reported Metal. That campaign build was checked from a fresh start and a garrison card through the last turn and return to the title. See the [gameplay checks](../coverage/gameplay.md#recheck) for the current bundle. All 101 archives matched the local GOG files byte for byte. Keep this build private because the app includes the game data.

### Checking map navigation

Run the map and spellbook regression tests with the original data available. Without `MOM_DATA`, the cast-book integration test skips.

```sh
MOM_DATA="$HOME/Downloads/master_of_magic_classic/DOS" go test -mod=readonly -count=1 ./game/magic/game ./game/magic/spellbook
```

To repeat the toolbar check in the sample, select the starting field army and click Alderkeep. Confirm with **Move**. Open **Spells** and press **Esc**. Repeat the spellbook check. The eight portraits and the map controls should remain in the HD sidebar. Press **V**, visit **Capital**, return with **OK**, and open **Info → Surveyor**. Cancel the survey. The grid should still read **21 × 15**.

### Checking production

```sh
MOM_DATA="$HOME/Downloads/master_of_magic_classic/DOS" go test -mod=readonly -count=1 ./game/magic/cityview
```

The tests check starter choices, ability help, the larger recruit list, the three housing styles and every standard building preview. Scripted Metal checks used the capital and the Cities list to open production, return from help, switch project types, cancel and confirm. Existing campaigns can use these changes without a save conversion.

[Marketplace](../../dist/Previews/Marketplace.png) · [Fighters Guild](../../dist/Previews/Fighters-Guild.png) · [Ability help](../../dist/Playtest/frames/supply/shield.png) · [Unit details](../../dist/Playtest/frames/supply/orc.png)

These four earlier source sheets have their prompts in the linked documents. The separate [campaign directory](prompts/) contains the later ImageGen prompts.

| Artwork | Source | Prompt |
| --- | --- | --- |
| Starting district | [district.png](../../game/magic/cityview/hdart/district.png) | [District](city/district.md) |
| Guilds, docks and tree housing | [guilds.png](../../game/magic/cityview/hdart/guilds.png) | [Guilds](city/production.md#guilds-docks-and-tree-housing) |
| Civic buildings | [civic.png](../../game/magic/cityview/hdart/civic.png) | [Civic buildings](city/production.md#civic-buildings) |
| Recruits | [recruits.png](../../game/magic/skin/recruits.png) | [Recruits](overworld/prompts.md#recruitspng) |
