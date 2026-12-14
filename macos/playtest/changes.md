# Arcanus HD · campaign changes

> This is the historical campaign record. The subsequent [source and artwork audit](../coverage/README.md) addresses its graphics gaps. Use the [current gallery](../../dist/Coverage/index.html) and [screen guide](../coverage/guide.md) for the rebuilt HD edition. The frame IDs and file hashes below belong to the campaign build.

**December 12–13, 2026 on this Mac.** Merlin completed the Spell of Mastery in December 1512, on HUD turn 1,356. [The journal](journal.md) follows the play decisions. [The register](surfaces.tsv) identifies the screen, exact captures, source files and finding for each ID. [The file index](changed-files.tsv) inventories the edits and artwork relative to the local working tree when this playtest began. Paths in the text below start at `game/magic/` unless otherwise indicated.

## Find a specific issue

Open `dist/Playtest/index.html` in a browser. Enter an ID or append it as a fragment, for example `#U01`. **Split** moves a divider across the two original frames. **Open full size** opens the actual 2560 × 1440 image. Separate runs can have different cities, battles, spells, treasury, camera positions and animation timing. Use the note under the screen name to see which detail the comparison checks.

| Start here | What to compare | Main drawing code |
| --- | --- | --- |
| U01–U03 | The reported Orc Swordsmen card, Large Shield and Recruit help | `unitview/hd_stats.go`, `skin/controls.go` |
| C87, C94–C113 | The second plane, shared yields, large resource totals and economic reports | `cityview/hd_panel.go`, `cityview/hd_resources.go` |
| W14, W30–W33, U41 | Loaded plane, camera, zoom, idle or selected stack, order labels | `game/hd_save.go`, `game/hd_art.go`, `maplib/serialize.go` |
| B45–B65, B75, B97–B100, B134–B138 | Airborne formations, spells, losses, raised units and persistent Web | `combat/hd_figure.go`, `combat/hd_spellfx.go`, `combat/hd_status.go` |
| S01, M01, I09, I41, H22–H28 | Research, Magic, forge, save restoration and a multi-page hero offer | `spellbook/hd.go`, `magicview/hd.go`, `artifact/hd_create.go`, `game/hd_heroes.go` |
| E50–E52, E55–E57 | Population loss and the names of depleted minerals | `game/events.go`, `game/model.go` |
| S43, F05–F25, P04, N01, N47–N49 | Final payment, ending, title, wizard creation and Back | `game/hd_mastery.go`, `mastery/hd.go`, `mainview/hd.go`, `setup/hd.go` |

The file index distinguishes direct register citations from related implementation files and tests. The original snapshot excluded PNG and font files. For those, the inventory uses the start time of this pass to identify newly written assets. There are 295 combat images, 44 shared paintings and atlases, 4 city images and 49 prompt records. The arrivals and visitors prompts describe two stages of one sheet. The index excludes compiled applications, diagnostic captures, saves, build products and the unchanged original game data.

## Scope of the evidence

The 743 entries describe screens **and individual states**, including comparisons between design iterations. There are 609 before/after pairs, 6 observation/after pairs, 89 observations alone and 39 after-only entries. A row can document a pass or an intermediate issue. Several entries can concern the same fix.

The continuous `quest` run used the starting HD build in the existing Alderkeep sample. I chose targets, production, casting and responses, used scripted input for the human player, batched routine turns and used combat Auto in some battles. The 18,569 commands include 3,009 left clicks, 128 right clicks, moves and waits. The history spans all 1,356 turns and 1,519,480 simulation ticks. No command reloaded a save or selected a winner. The campaign proceeded while fixes were developed and checked in separate processes.

The atlas has 1,726 continuous campaign frames, 1,621 frames from separate checks and 233 frames of isolated presentations. The latter let us revisit a particular one-off offer, promotion or event even when an ordinary reload rolled a different result. A replay that just displays a panel only checks its presentation and interaction. Some early rechecks predate subsequent fixes. Start with the register's most recent comparison for that detail. The signed package was checked from a fresh start and from the final checkpoint. After the Training book fix, the rebuilt package was checked from the final checkpoint again. The complete continuous game ran on the earlier executable.

## Drawing and interaction changes

### Unit cards, help and shared controls · U01–U41

- Replaced the blocky movement boot, upkeep, attack, armor, resistance and health marks, experience medal and ability tiles. The card gives numeric totals alongside smaller illustrated marks. It separates hits per figure, total health and damage. U01 reads six of six HP, zero damage and one hit per figure.
- Used the same artwork and measurements in city, roster, inspection, recruitment, target selection and battle views. Added icons for seen spell charges, sailing, rank, equipment and traits. Normalize decorated names for help so a charge count or bonus can still open the base help entry.
- `skin/` now supplies shared panels, icons, portraits, name entries, individual relics, backgrounds and transition effects. `ui/hd_dialog.go` and `ui/dialogs.go` draw choices, warnings, encounter panels and help. Fixed control order across group changes and made backspace honor text selections and multibyte names. The typed caret no longer needs a missing font glyph.

### Maps, menus, advisors and rivals · W01–W35, A00–A19, D01–D12, P01–P09

- Kept the wide map and sidebar in HD mode during navigation. Added portraits, readable stack badges, order text, active world event art, victory spell progress, fog edges, terrain details and minimap fixes. Shared city tiles use a legible half-yield mark on both grass and water. Local visibility comes from the viewed city's plane.
- Updated the advisor menu, maps of both planes, legends, tax controls, wizard mirror, rankings, power histories and messages. The timelines account for longer campaigns. Reworked audience backgrounds, wizard faces, treaties, gifts, offers and replies.
- Replaced settings and key panels, including the volume control and checkbox states. Updated the title, menu choices, credits and help. The HD app still launches directly into the supplied sample. The loaded campaign's ending leads to the title.

### Cities, construction and industry · C01–C113

- Updated settlement, construction, buy, outpost, scout, loss and production messages. Worked through building and unit choices, navigation, ability targets and help. Population columns now fit full numbers. A captured or razed settlement generates a visible report, including undefended losses.
- Painted a distinct Myrror landscape and new districts, battlements and citizens. Added linked paths, animated river and coast, spell lighting and Draconian farmer, worker and rebel art. Minify the small resource sprites at their intended size before applying state colors.
- Aligned food, production, upkeep, gold, power and research with explicit amounts and distinct surplus and shortfall states. Retained separate income and upkeep hit targets. Show zero income, fractional production and trade contributions. The maintenance report sorts consistently, fits 14 entries per page and retains the total. Tests included a zero-tax replay with a deficit of 59 gold, 51.84 production and a Liverpool trade bonus of 5.

### Heroes, vault, merchants and crafting · H01–H81, I01–I71

- Added paintings for named heroes and visiting companies, their hiring, inspection, naming and promotion panels, the army list, equipment positions, selection, merchants, treasure and vault. Fixed returning between hero ability pages and kept the correct Brax portrait across screens.
- Rebuilt the forge, design selection, power and spell choices, charges, changing costs, confirmation and inspection. The six relic sheets provide 116 designs keyed to the item image through purchase, creation, inventory, inspection and equipping. Recovered in-progress crafting costs on reload as described below.

### Magic and news · M01–M30, S01–S46, E01–E57

- Rebuilt the Magic page, rival and enchantment rows, alchemy exchange, lock controls, rate bars and no-research state. Updated research and casting books, page transitions, spell descriptions, current and remaining cost, variable power slider, targeting, summoning, laboratory, discoveries and persistent city magic.
- Forecast long spells using current skill, available mana and net income. Show funding limits and unavailable completion dates. A new order that can be paid immediately is distinguished from an active order whose next payment is due next turn. At Vigil the book shows 123 mana and one turn remaining.
- Replaced coarse event scrolls, images and map reminders. Covered moons, conjunctions, population changes, incoming offers, discoveries, earthquakes, meteors, rebellion, donations and minerals. Corrected singular, zero-loss and population messages.

### Tactical encounters · B01–B151

- Added 24 Blender roles to the existing guard. Each has 12 poses in eight facings, giving 2,304 additional rendered cells. The live combat renderer selects by stable troop ID, applies the banner, arranges survivors around the tile, animates movement, wingbeats and strikes, and fades lost figures. See `macos/art/figure/README.md` for role names and rebuild commands.
- Extended the meadow workflow to upland, desert, tundra and sea. Kept the engine's tile positions for terrain, obstacles, landmarks and town roads. Added command panels, player banners, selected-unit details, health, movement, targeting, spell prompts, highlights, path marks and an explicit empty Info state.
- Added projectiles, impacts, glows, ground fractures, enchantment and Web effects. Draw ground cracks beneath figures. Bind persistent Web to the formation and show the live strength during inspection. The battle replay saw strength 12. The fall to 3 and removal were checked in a model test.
- Replaced victory, defeat, casualty and fame panels. A company raised after being killed counts once in the loss report. The resurrection notice now draws on a visible modal layer and dismisses back to the world. Repeated late defenses still require acknowledgement.
- In Training, Spell opened two empty pages with a page count. Added an illustrated explanation for casters who have no spells, while preserving cost information for known spells the caster cannot afford. Verified by closing the empty book, finishing Auto, opening both spreads of a populated book and comparing the original and final world reports. See B145–B151, W34–W35 and S45–S46.

### Ending and fresh starts · F01–F28, N01–N49

- Reworked the warning, laboratory, portal, rival departures, vortex, worlds and coronation with layered art, captions and Kage shaders. Both globes come from the played maps. Compared direct sampling and supersampling before adopting a 4096 to 2048 reduction with additional filtering near the horizon.
- The postgame menu led to separate checks of setup, wizard portraits, names, perks, books, individual starting spells, race restrictions, animated flags and city naming. Preserve options on Back and reset on Cancel. Retain legal manual spell choices on revisiting a school. Checked the 11-pick constraint, Death with and without Alchemy, a normal Arcanus capital and a purple Myrran Draconian start.

## Behavior that changed beyond drawing

| Reproduction | Result and files |
| --- | --- |
| Save a zoomed or unselected map, then load | New saves retain center, zoom, selected stack or idle state. Older or invalid optional view data uses the existing fallback. The saved plane now survives map reconstruction. See `game/hd_save.go`, `game/serialize.go`, `maplib/serialize.go` and `main.go`. |
| Reload the unfinished item before turn 132 | Preserve override costs, recover the price of a crafted item in an older save and guard negative remaining work. The 150-mana order at 146 now spends four and leaves 27 mana. The earlier load yielded 177. See `player/serialize.go` and `game/game.go`. |
| Embark using the passenger's last move | An active vessel can still spend its own remaining movement. Checked boarding and landing at turns 710–712. See `player/stack.go`. |
| Read a Great Meteor report or a depleted mine | Convert thousands into inhabitants for the message. Keep the removed resource before clearing the tile. See `game/events.go`, `game/model.go` and `maplib/map.go`. |
| Inspect a decorated ability, hero page, wizard choice or name | Fixed base-name lookup, panel order and text editing. Preserved custom choices while navigating. Corrected the Orc Cavalry name in `units/unit.go`. |

These changes include shared engine code. The classic app and comparison app were left in place. No changes were made to the original LBX archives, opponent strategy or victory conditions.

## Evidence, build and boundaries

- The QA overlay, controllers, offline gallery, checkpoint reader, image scan, tests and development records live in `macos/playtest/`. The build and verification commands are in [the guide](README.md). `.gitignore` now covers Python caches under the nested Mac tools. Artwork prompts are in `macos/art/prompts/`. The prototype assets and controls that predated this campaign are described in `macos/art/README.md`.
- The HD app was rebuilt and signed locally for Apple silicon. Verified the bundle signature, property list, Mach-O architecture, Metal log and all 101 LBX checksums against the local GOG directory. The previous HD app is in `.build/campaign/original/`. Test saves and logs used isolated homes. A window check after quitting briefly reopened a fresh default game and refreshed the regular HD `Latest.log`. No player saves were changed.
- This handoff includes 541 source, art, test and documentation files in the inventory. The 54 Go packages with tests passed with the local game data. `go vet` and `git diff --check` passed. The linker reported a duplicate `-lobjc` warning. The HD executable's SHA-256 is `c5b90c3c4dcacb14d77b0175a0033781b9c874b7c039c728aa1061f7825b0d8b`. The QA title and review switches and the review function are present only in the separate test binary. The production binary contains the Training book change.
- Confirmed the rebuilt signed application loaded the archived VigilHD position, showed 39,162 of 39,285 MP on turn 1,355, accepted Next Turn and returned to the title. Checked all 3,580 gallery PNGs against their originals and verified the PNG chunk checksums. The files total 17,072,859,210 bytes before any local file system sharing. All 566 retained saves matched their stored digest and HUD turn. The browser test exercised exact IDs and turn filters, navigation, split comparison and full-size image targets.
- For a second check on blocky artwork, `pixelcheck` searched for dense groups of flat 7 × 7 blocks. Among 606 distinct before frames the highest local count was 128. Among 714 distinct after or observation frames the highest was 3. The two remaining peaks were panel geometry in S19 and I18. This detector can miss other scales, uneven edges, soft resampling, isolated pixels and transient effects. Inspect full-size frames when judging the art.
- The original scenario did not end in elimination, defeat or an enemy victory. Rare spells, unusual wall and city enchantment variants, units outside `combat/hd_figure.go`'s mapping, and some unvisited event sequences can still use original art. Some troop portraits share representative art. Repetition of terrain motifs and small differences between the painted shore and the movement grid remain possible. Pilot a new route before assuming those screens are covered.
- Tlaloc repeatedly attacked between turns 910 and 926, often with identical zero-loss results. The report is legible and the recorded results agree with the game. Why those attacks recur remains an AI question. See B139–B142. No automatic dismissal was added to the game.
