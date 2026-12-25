# Map spells, scouting and audiovisual checks

These checks use the English Classic 1.31 installation and the [pinned reconstruction](README.md#reference-and-method). The changes affect presentation and targeting. Original archives stay local.

## Awareness

[Cast_Awareness](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Outpost.c#L789-L811) marks existing city squares explored with range one. [Founding](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Outpost.c#L160-L175) repeats it for new towns. [Map drawing](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr_Maps.c#L1387-L1491) uses the current owner's banner or neutral colors on explored towns. [Scouting](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Explore.c#L259-L330) is separate. This confirms banner visibility. Spelling out the name is an HD convenience.

The [town panel](../../game/magic/cityview/hd_scout.go), [pointer summary and Surveyor](../../game/magic/game/hd_surveyor.go) now identify the current ruler under Awareness, including after capture. [Diplomatic contact](byte-match.md#first-contact-and-ordinary-awareness) still requires a separate introduction. Previously the label depended on a nearby scout. Turning off Awareness leaves the explored terrain, and the name again requires local sight. No new army vision, outpost growth data or diplomatic contact comes from inspecting the UI. Check `TestHoverCityOwner`, `TestAwarenessBannerDoesNotGrantScouting` and `TestSettlementOrders`.

In an isolated copy of Freya’s tenth turn, the cast revealed all 16 previously unknown towns. I hovered over Rivendale and right-clicked through the map. The panel named Oberic, and Posen showed Neutral. Both garrisons stayed out of scouting range. The [owners probe](../../macos/coverage/probe_civic.go.txt) compares the same town with and without Awareness and after a change of owner.

## Detect Magic

When a rival enchants a visible unit, the [notice](../../game/magic/game/hd_detect.go) points to its square and stays there until you click or press Escape, Enter or Space. It chooses the side that covers fewer known towns and visible armies. The gold marker sits under the town name and spell effect. The portrait and name identify the recipient even when a town or another unit covers it. The game [records the target at cast time](../../game/magic/game/spell_reports.go) so a recall, transformation or invisibility cannot disclose a new location. [Sight, contact and Enemy Spells](dispels.md) still determine what the player learns.

In the [witness check](../../macos/coverage/README.md#detect-magic-on-the-map-and-in-a-town), compare the active spell in WU062 with the held notice in WU150. For a manual check, dismiss with Escape after the animation stops. Check for a single history entry and the original plane, zoom and camera. [Layout tests](../../game/magic/game/spell_reports_test.go) cover both sides of the target and the first and last rows.

Rival [unit, hero, champion and item arrivals](../../game/magic/game/game.go) now play the same 0–400 sequence as a personal summon. They used to skip to tick 300. Reporting still requires Detect Magic, contact and Enemy Spells. The visitor starts below the circle, the caster raises a hand, and the report waits for acknowledgement. No rival coordinates or private item or hero details are added. The [Studio](../../macos/studios/README.md#summoning) can preview this full report or jump to the release for development. Check `TestSummoningControls` and `TestReportHold`.

The [campaign checks](../../macos/coverage/probe_ceremonies.go.txt) assert a start at tick zero. With the packaged Mac movies, all 14 wizards plus a repeat of Merlin rendered at ticks 1, 52 and 600. A new click at 605 closed each report on release at 606. Compare the Sky Drake just emerging at `CM08-018` with its full arrival at `CM08-188` and the held report at `CM08-600`.

## Idle music

The previous campaign could stop a newly loaded campaign's score because they share one music player. [Campaign handoff](../../game/magic/main.go) now starts background music after the previous campaign releases it. A second reproducible gap came from holding a one-time prompt past the end of its fanfare. [Music.Update](../../game/magic/music/queue.go) watches the audio timeline, lets the last notes decay, then resumes the underlying track once. The prompt can still be acknowledged or skipped at any time. Dismissing a finished prompt leaves the resumed track alone.

Checked with a muted background instance of the Mac app using a disposable copy of the turn-zero campaign. The player clock advanced through two complete loops after reload. A held summoning cue resumed the score after about 29 seconds, and a held discovery cue after about 21 seconds. Also checked early dismissal and all six overland tracks through 15 minutes each of offline synthesis. See [queue regressions](../../game/magic/music/queue_test.go). These checks do not identify the exact cause of a past pause or simulate a sleeping Mac.

### Investigating a music dropout

Note the local time of the gap and whether sound effects continued. In the HD Mac app, check [the current and previous launch](../../game/magic/bundle.go) before restarting twice.

```sh
cd "$HOME/Library/Application Support/Master of Magic HD"
grep -E 'Music |Playing song|could not play midi|soundfont' Previous.log Latest.log
```

[Looping music diagnostics](../../game/magic/music/diagnostics.go) sample once per second. A line covers up to 15 checks in chronological order. Changes in state, volume or loop count, a delayed check and stopping the song flush the history early. `pos` is the position in the score, `loop` counts repeats, and `clock` is the player's elapsed time. Compare that clock with `rendered`, the cumulative stereo frames requested at 44,100 Hz. Some buffering ahead is normal. Ebitengine can extrapolate its clock while the buffer is unchanged.

| Log evidence | Interpretation |
| --- | --- |
| `rms_dBFS`, `tail_dBFS` | Stereo level after limiting and before the music volume control. The tail covers the partial interval at stop. `zero` is below the meter's precision. `-` means no new samples were requested. |
| `quiet` | At least three seconds of generated music below −70 dBFS. Short musical rests remain in the history. |
| `no-reads` or `clock-stalled` | The output stopped requesting frames, or the player clock failed to advance despite new frames. |
| `muted`, `paused`, `not-ready`, `waiting-for-audio` | Check player volume, playback state and audio initialization. `stop` records an intentional end or handoff. |
| `window_focused`, `window_check_gap`, `check` | Correlate focus changes or gaps in the game loop with the music worker's own check interval. |

When the clock, frame count, levels and volume all look normal, check the system output path at the same time. The game cannot confirm what reached the speakers. These local diagnostics save no audio and send nothing over the network.

The last logged music change before the 10–30 second dropout report was from battle track 103 to map track 101. The earlier log recorded the song request only. Replaying the transition gave a roughly 23 dB drop between the last full battle interval and the opening of 101, with musical signal still present. The cause of the reported silence remains open. The [diagnostic tests](../../game/magic/music/diagnostics_test.go) cover missing reads, silent samples, a stalled clock and recovery. The six tracks 99–104 produced byte-identical stereo output through a loop with diagnostics enabled.

## Earth Lore and Enchant Road

[Earth Lore](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells130.c#L559-L660) explores the classic [12 by 10 viewport](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoX/src/MOM_DEF.h#L301-L306). The remaster keeps its existing approximation of the [partly visible fringe](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr_Maps.c#L1503-L1596) with whole cells, giving 14 by 12. It explores terrain without granting sight of armies. [Enchant Road](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells130.c#L1932-L1978) reaches two tiles each way, giving 5 by 5. The HD target follows the pointer and requires an [explored center for roads](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/SCastScr.c#L966-L995).

The [preview](../../game/magic/game/hd_spell_area.go) and [cast](../../game/magic/game/terrain_magic.go) share one rectangle. At the poles Earth Lore shifts to fit the map and roads clip. Across the east–west seam the highlighted area stays together. Right-click pans. Left-click casts immediately unless the target is invalid or would certainly do nothing. Unknown tiles never disclose road locations or affect the count of known roads. Checked both spells by moving the pointer then clicking off center on an isolated campaign, plus the [zoom, fog and boundary tests](../../game/magic/game/terrain_magic_test.go). The QB04 graphics probe now places its pointer over the map. The graphics audit tags cinema textures at file selection so the same probes build with the native movie decoder.

## Ranged attacks

The [retail check](../../game/magic/load/retail_test.go) reads the ranged type at offset 4 of each local 36-byte unit record. The [1.31 attack switch](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L11890-L12015) pairs each type with a sound and missile. [The loader](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/LOADER.c#L905-L926) assigns eight consecutive directions per flight. Among the 196 playable entries, 68 shoot. The previous roster had 25 wrong sounds and four wrong flight families, overlapping on two units. The HD painter also collapsed distinct attacks into similar sparkles.

| Flight | Shooters | Examples or complete small groups | First CMBMAGIC frame set | SOUNDFX |
| --- | ---: | --- | ---: | ---: |
| Boulder | 7 | Catapult, Warship, Air Ship, Steam Cannon, Fire Giant, Stone Giant, Colossus | 32 | 15 |
| Arrow | 19 | B'Shan, Shuri, Marcus, Alorra, Galley, bow troops, Centaurs, Pegasai, Javelineers | 8 | 17 |
| Sling stone | 1 | Slingers | 40 | 18 |
| Lightning | 3 | Yramrag, Warrax, Storm Giant | 0 | 19 |
| Fireball | 12 | Malleus, Reywind, Morgana, Aureus, Mystic X, all five Magicians, Warlocks, Efreet | 16 | 20 |
| Illusion | 2 | Zaldron, Aerie | 24 | 21 |
| Death bolt | 3 | Ravashack, Shadow Demons, Demon Lord | 48 | 22 |
| Ice bolt | 2 | Jaer, Djinn | 56 | 23 |
| Holy star | 12 | Serena, Elana, all Priests and Shamans | 72 | 24 |
| Dark elf bolt | 5 | Dark Elf Spearmen, Swordsmen, Halberdiers, Cavalry, Nightmares | 80 | 25 |
| Shimmer | 2 | Sprites, Greyfairer | 88 | 26 |

[Missile](../../game/magic/units/missile.go) ties the sound and flight together in battle, when shooting at walls, and in [Combat Studio](../../macos/studios/README.md#unit-animations). The [HD painter](../../game/magic/combat/hd_volley.go) uses distinct original effects inspired by the classic silhouettes. It smooths the [physical arc](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L21565-L21592) for arrows, sling stones and rocks. Magic flies straight. Hit rolls, damage types, realm, ammunition and the timing of damage are unchanged.

With MOM_DATA set, run TestRetailMissiles and TestRangedSoundtracks. They check 88 directional animations with four frames each, and the release and grouping of the 68 soundtracks. TestMissileRoster checks save round trips and TestMissileArc checks trajectory. A temporary Metal probe also fired every shooter through the battle renderer, counted its impact callbacks and sampled the Studio painter.

The old 72-tick Combat Studio loop left only 53 ticks for audio after release, cutting off most of the three-second fireball. The [preview](../../game/magic/studio/sound.go) now allows each sound to end. The test compares the complete sample to the local 1.31 recording. With sound on at normal speed, the clock starts after the first draw and follows the audio device. In a muted Mac timing check over eight releases of Malleus and Priests, the estimated audible position at the first missile was within one tick of the intended release. The game plays the sample directly and keeps its original combat timing.

## Lairs and metal finishes

For a Tower of Wizardry, [both planes use one pair of paintings](../../game/magic/maplib/hdart/land.go) from the rift sheet. Comparing both pairs over grass, desert and Myrror coast showed that the violet spire retains its shape when the gate opens. Its bright doorway and gold ring mark a cleared tower. This applies to the map outline, the inspection and battle art, and Map Studio. The other encounters keep their regional designs. [TestTowerAcrossPlanes](../../game/magic/maplib/hd_terrain_test.go) checks both states and the other sites. The change affects rendering only. It leaves saved coordinates, guards and portal state intact.

All eight guarded site illustrations on each plane now get a [map-only rim](../../game/magic/maplib/hdart/edge.go). At two zoom levels I compared a light edge, a dark shadow and two strengths combining both. On snowy mountains and on grass immediately below them, the warm line and feathered shadow kept the abandoned keep distinct. On desert a dark line alone looked heavy. The map adds a gutter before measuring the outline, keeping the size and anchor of each original painting. Opening a tower used to switch to unoutlined art. Open towers now use the same rim, including when a previously explored square is dimmed by fog. The three node paintings use a narrower contour under their existing animated lights. Help and battle retain the plain paintings.

The [resource pass](../../game/magic/maplib/hdart/bonuses.go) covers all eleven bonuses. Wild game and nightshade use a fine outline to keep antlers and leaves distinct. The mineral edge remains unchanged. Compare at zoom 6 and maximum zoom over mountains, tundra, forest, desert and grassland on each plane. The game and Map Studio share this pass. Roads keep their own edge shader and volcanoes remain part of the terrain relief.

The [classic weapon icons](https://masterofmagic.fandom.com/wiki/Mithril_Ore#Mithril_Weapons) use blue for magic, white for mithril and deep pink for adamantium. Compare [UNITVIEW entries](../../game/magic/unitview/unit.go) 16, 15 and 17 against ordinary steel at 13. At card size, the earlier gold tint was hard to distinguish from ordinary brass trim. A wider blur alone still lost the smallest arrowheads.

The [equipment shader](../../game/magic/unitview/hd_material.kage) combines a bright edge and a softer halo behind the artwork. Position and paint color isolate the blade, arrowhead, shield rim and leading edge of a boulder. Grips, shafts and shield faces keep their own colors. Recruitment and inspection share the [finished icons](../../game/magic/unitview/hd_material.go). The [metals check](../../macos/coverage/probe_feedback.go.txt) also shrinks each bow to 18 pixels and checks that the halo survives without coloring the rest of the bow. The [stat rules](units.md#reading-a-modified-stat) are unchanged. Spells and magical attacks retain their own symbol.

[Adamantium ore](../../game/magic/maplib/hdart/bonuses.go) uses rose facets in its stone matrix on both planes and in Map Studio. Compare it beside a red gem and purple quork crystal. Only the green areas inside that mineral cell change. All outlines and equipment finishes are prepared once from the existing artwork. Check TestSiteContour, TestMapContours, TestAdamantiumFacets, TestMineralEdge and TestEquipmentFinishes.

## Ranges and forests

The reconstructed 1.31 [mountain](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L3476-L3646), [hill](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L3825-L3997) and [desert](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L3199-L3278) passes use neighborhood masks to look up graphics. In the 256 entries of the local hill lookup, each of the 15 connected shapes depends on its compass neighbors. Changing only the diagonals preserves that choice. [Forests and swamps](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L4078-L4139) get random variants in that version.

The [HD renderer](../../game/magic/maplib/hd_ranges.go) uses north, east, south and west neighbors. Hills, mountains and volcanoes form one connected range. Forests, swamps and deserts each join their own kind. An isolated tile stands alone, including diagonal-only cases where classic hill generation can turn a hill into grass. Unexplored neighbors stay hidden. Reading live terrain across longitude zero also avoids stale joins after editing a map or loading older tile IDs. Generation, movement and saves are unchanged.

The [shader](../../game/magic/maplib/hdart/ranges.kage) samples the two halves of a shared crossing from one painting. Where highlands change type, the two tiles use the same [painted pass](../../macos/art/terrain/README.md#volcanic-ranges) across the boundary. A volcano keeps a single hot crater. Cooled rock joins its neighbors, even when the slope runs north–south. These connections are a visual extension of the classic masks.

Free edges taper into the underlying ground. Sand uses continuous dunes with rounded margins. For **every filled 2 × 2**, both adjoining sides and the diagonal contribute to the shared corner, including mixed highlands. The whole rectangle between the four tile centers is opaque, including where several rectangles overlap. A real clearing inside a ring stays open. The game, map picker and Map Studio use the same [artwork](../../macos/art/terrain/README.md#connected-terrain). The sidebar caches it with the rest of the relief.

### Where a range ends

The [foothill layer](../../game/magic/maplib/hd_foothills.go) samples the four tile centers around each corner. Only corners touching both high and low ground need a patch. Each patch extends across the boundary, so scattered stone can blend into the adjoining tile while the raised ridge stays clear of its free edges. A hill has a lighter foot than a mountain. A volcanic vent keeps its own outline above the basalt.

The [shader](../../game/magic/maplib/hdart/foothills.kage) uses [nine materials per plane](../../macos/art/terrain/README.md#foothills). Grass grows between granite outcrops and broken basalt. Sandstone, glacial rubble, trees and marshy ground meet their respective terrain. Hills and mountains also recolor exposed grass near sand and snow. The river channel and unexplored tiles stay clear. The [shoreline](../../game/magic/maplib/hdart/coastline.kage) uses the same water mask for both the beach and the rocks, including coasts that cross longitude zero or meet the first or last map row.

Use the [terrain probe](../../macos/coverage/probe_terrain.go.txt) to compare Arcanus and Myrror. Odd frames show Arcanus.

| Frames | What to check |
| --- | --- |
| Z29–30 | Single tiles, bends, branches, diagonal gaps and woods across the world seam |
| Z31–32 | Long north–south slopes, open grass, a coast and a branch at longitude zero |
| Z33–34 | All 16 hill shapes rearranged independently of the painted layout |
| Z35–36 | Five solid 2 × 2 blocks above rings with real grass clearings |
| Z37–38 | One-tile runs that bend and broaden into overlapping blocks |
| Z39–40 | Lone cones, volcanic chains, mixed passes in both directions and a ring around open grass |
| Z41–42 | A coastal bend with three vents, snow and hills at longitude zero, plus overlapping mixed blocks |
| Z43–44 | Four vents on grass with connecting hills, mountains and a narrow rocky beach, plus open plains |
| Z45–46 | Mountain and volcanic slopes against desert, forest, tundra, coast, river and marsh |

The [map tests](../../game/magic/maplib/hd_ranges_test.go) check all 256 neighborhoods for each terrain on each plane, plus live edits, hidden neighbors, wrapping and the polar limits of a dense 200 × 150 legacy plane. The [GPU check](../../macos/coverage/ranges.go.txt) scans the outer 5% of each raised ridge for clear ground or overlapping paint. At 20 and 60 pixels per tile it checks every interior pixel of each solid quadrant for full opacity. It also checks overlapping blocks, a real clearing and the wrap at fractional zoom and camera offset. The mixed highland sweep covers all 81 assignments of four tiles to three terrain types at widths of 12, 20, 58.5 and 113.25 pixels per tile on each plane. It checks for gaps between centers and for visible lava at every volcanic summit.

The [foothill tests](../../game/magic/maplib/hd_foothills_test.go) cover offscreen summits, terrain changes behind fog, world wrapping and the independence of climate and ridge direction. The GPU check isolates the new layer on 120 sides per plane. It checks for paint under each slope and clear pixels over rivers, unexplored tiles and the centers of grass tiles. The [coast check](../../macos/coverage/coast.go.txt) raises every dry tile in its shoreline test and rejects any new rock pixel over water at 50, 75, 100 and 150 pixels per tile.

The terrain probe erases one crater, restores the Map Studio layout and compares both views at the same camera position and tick. The ground shader now takes map coordinates directly. This keeps the grass and coastline still when undo or reload moves the terrain texture within the graphics atlas.

## Settlement outlines

On the [overland map](../../game/magic/game/hd_settlement.go), roofs, tree houses, stockades and floating islands have a thin gold edge inside a dark contour. A transparent margin keeps the original building size, banner position and nameplate. The [settlement sheets](../../game/magic/maplib/hdart/sheets.go) retain the plain painting for the capture dialog.

Check the [terrain probe](../../macos/coverage/probe_terrain.go.txt) at `Z05`–`Z07` and `Z21`–`Z24` for outposts, the five city sizes, walls, fortresses, Flying Fortress and zoom. `TestEverySettlement` checks the plain and outlined art for all 36 cells.

## Sidebar minimap cache

Each plane keeps a [transparent layer](../../game/magic/maplib/hd_minimap.go) at the sidebar's double-resolution projection. The ground shader still animates water beneath the cached slopes, vegetation, encounters, towers and resources. Tiles with roads or corruption draw live, including any deposit between the road and the corruption effect. [Fog, towns and the draggable viewport](../../game/magic/game/hd_minimap.go) follow. Opening an advisor or a scrolling list leaves the sidebar cache intact.

Moving sight between visible and explored squares only changes fog. Revealing or concealing a square can change the outline of a neighboring ridge or forest, so it rebuilds the layer. The renderer compares terrain IDs and marker values, including edits made in place. Clearing a node, opening a tower or replacing grass with forest can change the picture even if the ground color stays the same. See [TestMinimapLayer](../../game/magic/maplib/hd_minimap_test.go) for these transitions, resizing and reload.

For a timing comparison, draw the same full-plane inset through `DrawHDLandscape` and `DrawHDMinimap` with the same fog, advancing the counter each frame. After six warm-up frames, the median CPU time to submit terrain and fog over 43 frames fell from 0.52 to 0.05 ms on a 60 × 40 campaign and from 5.86 to 0.24 ms with a fully explored 200 × 150 legacy map. These are local timings for a steady view. They exclude GPU readback and the rest of the game. On both planes and both sizes, 68 comparisons of the cached layer against a forced repaint matched after warm-up. The extra compositing pass changed the final image by at most three levels per 8-bit channel.

## Corruption and deposits

[Corruption](../../game/magic/maplib/hd_corruption.go) darkens the finished terrain, including roads and any resource. The [shader](../../game/magic/maplib/hdart/corruption.kage) drains color from the ground and adds fine violet veins. A plain dark tint looked like fog, while full desaturation obscured the difference between gold and iron. The center of each deposit retains more color. Units, city labels, node lights and fog draw above the damage.

Adjacent patches join across the east-west seam, including on older maps. An unexplored neighbor cannot change the visible edge. The [surveyor](../../game/magic/game/hd_surveyor.go) names the deposit under the damage and marks it inactive. The economy continues to use the effective bonus. Purifying the square restores its yield and removes the stain on the next draw. See [Nightshade](dispels.md) for the effect on town defenses.

The [corruption check](../../macos/coverage/probe_town_magic.go.txt) covers all eleven resources on five terrain types, both planes, a wrapped edge with fog and a clipped town inset before and after purification.
