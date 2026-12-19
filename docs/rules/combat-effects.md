# Combat effects

[Gameplay notes](field-notes.md) · [Combat Studio](../../macos/studios/README.md) · [Combat rules](combat.md)

## What to compare

The [1.31 spell animation table](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/SBookScr.c#L1012-L1245) assigns specific sequences to some spells and realm effects to others. The [combat code](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L10426-L10974) and local Classic frames informed direction, silhouettes and color. Timing and additional details are HD design choices. The HD effects are drawn from code and existing project art. Keep source game data, comparison frames and packaged apps local.

| Look for | Where to change it |
| --- | --- |
| A red spiral rising up the company during Warp Creature, blue spirals for Vertigo, stars around Confusion, a web spreading out from a green flash | [Impacts](../../game/magic/combat/hd_impacts.go), [light and particles](../../game/magic/combat/hd_magic.kage) |
| Fire Bolt and the larger Fireball enter diagonally, Ice Bolt shatters into six branches, Doom Bolt drops vertically, Lightning Bolt forks from above, Warp Lightning arcs around its victim | [Trajectories](../../game/magic/combat/hd_impacts.go), [bursts](../../game/magic/combat/hd_flare.kage) |
| Green wave, blue stars, red coil, slanting light or shadow hand with each spell’s own emblem or gesture | [Realm effects](../../game/magic/combat/hd_magic.go) |
| Army sweeps, glowing portals, falling rain, rising walls and the arrival of a vortex | [Battlefield casts](../../game/magic/combat/hd_battlefield.go), [walls](../../game/magic/combat/hd_siege.go) |
| Persistent status, invisibility and a stronger red pulse for a curse | [Company](../../game/magic/combat/hd_figure.go), [outline priority](../../game/magic/unitview/hd_contour.go) |
| Call Lightning charges at cast. Wrack, Terror, Mana Leak and Regeneration can trigger again as the round changes. | [Round rules](../../game/magic/combat/round.go), [visual cues](../../game/magic/combat/cues.go) |

## Timing and results

For **Warp Creature**, **Shatter** and **Eldritch Weapon**, check the right edge of the red spiral around the target. The former projection overlapped the front and back of each turn there. Compare frames 34, 46 and 54 at zoom 3. The shallower [projection](../../game/magic/combat/hd_magic.kage) keeps the strands separate until the turn, without changing the duration or the resistance check.

The [effect list](../../game/magic/combat/effects.go) is keyed by spell, including aliases used internally. The shared clock uses 60 ticks per second. A flight and its impact form one clip. The callback on an HD projectile runs once at completion. Warp Creature uses 60 ticks, including on a resistance roll. Only a successful curse leaves the outline.

For Call Lightning, the [1.31 round routine](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells133.c#L290) and [damage reference](https://masterofmagic.fandom.com/wiki/Armor_Piercing_Damage) describe three to five strength-eight strikes. Target selection can stop early when the enemy runs out of eligible units or the search fails. The game queues the actual hits 16 ticks apart. It retains the point and damage of a fatal strike and plays it before showing the result. No renderer rolls for targets, saves or damage.

## Regression checks

Set `MOM_DATA` to the local Classic DOS directory before running the catalog checks. A run without that directory skips the retail cases. Use a new empty output directory for captures.

```sh
python3 macos/with_go_cache.py go test -mod=readonly -count=1 -v ./game/magic/combat \
  -run 'Test(RetailHDCasts|RetailBattleSpells|Effect|Salvos|RoundCue|WarpDelay|HDFlare)'
python3 macos/with_go_cache.py python3 macos/coverage/render.py \
  battle orders siege --out "$(mktemp -d)"
```

- [RetailHDCasts](../../game/magic/combat/effects_test.go) casts all 92 combat spells, including city defenses, summons, recalls and revivals. The test uses real targeting and screen factories with an empty graphics cache. It checks registration, realm, single payment and completion. The [headless test](../../game/magic/combat/spell_plan_test.go) uses the same scenarios.
- [Battle probe](../../macos/coverage/probe_battle.go.txt) samples every tick of each named projectile factory and captures the middle of its flight and impact at 1440p. [Coverage code](../../macos/coverage/effects.go.txt) rejects missing recipes and unexpected use of fallback artwork.
- [Clock, salvo and visibility checks](../../game/magic/combat/effects_test.go) include repeated hits on the same target, a fatal Wrack hit, a hidden subject, the one-second Warp Creature and the side affected by Mass Invisibility.

## Other battle effects

The [1.31 attack sequence](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L13678-L13725) processes short-range attacks before ordinary contact. The [combat observer](../../game/magic/combat/techniques.go) listens for the actual attacks and their counters, including repeated attacks. It draws breath, gaze, thrown, touch, fear, immolation, contact and Wall of Fire. [Vortex hits](../../game/magic/combat/vortex.go) distinguish a direct hit from an arc to a nearby unit. A flash marks an attempt. Casualties and damage indicators come from combat. Life Steal and fear only get a cue when they affect the opponent.

The [1.31 Wrack routine](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells133.c#L150-L235) records failed saves per figure. In the HD game the initial spell covers the field. At the round boundary a company that resisted every roll gets no new impact. Try **All resist** and **One target fails** in the Studio. See also [right-click orders and status outlines](field-notes.md#giving-combat-orders).

## Studio checks

Run these from the project root with `MOM_DATA` set. The [inspector](../../macos/studios/effects/main.go) uses the actual Studio graphics context. The default pass visits the timeline stops and checks that returning to frame zero restores the starting picture. It reads the audio for each take and checks the controls for the first outcome of each entry. `-every-frame` also draws all intervening frames. `-out` retains small local inspection images and creates an offline `index.html` plus a tab-separated index with the scope, name, outcome, stop and frame. Add `-controls` for an extra image of the Studio controls per entry. Omit `-out` to keep no images.

```sh
python3 macos/with_go_cache.py sh -ec '
  go test -mod=readonly -count=1 ./game/magic/studio ./game/magic/combat ./game/magic/unitview
  go run -mod=readonly ./macos/studios/effects -every-frame
  go run -mod=readonly ./macos/studios/effects -roster
  go run -mod=readonly ./macos/studios/effects -match lightning -out "$(mktemp -d)"
'
```

Build the [local index](../../dist/Previews/Combat-effects/index.html) from the signed Studio in a fresh directory. Use a different output path for later reviews. The gallery only reads the small JPEG thumbnails beside it. All images and the gallery stay out of Git.

```sh
python3 macos/with_go_cache.py go run -mod=readonly ./macos/studios/effects \
  -data "dist/Combat Studio.app/Contents/Resources/GameData" \
  -out "dist/Previews/Combat-effects"
```

- **Spell casting** uses [92 battle spells](../../game/magic/combat/effects_test.go). [Studio](../../game/magic/studio/effects_test.go) adds Summon Demons and the Chaos Channels transformation. The [discovery check](../../game/magic/studio/stage_test.go) covers all 214 catalog entries as treasure and research. Overland-only spells do not become battle casts.
- **Visual review** covers 198 spell outcomes, 18 ability or hazard scenes and 48 lasting effects. The 264 takes have 1,098 timeline stops. The examples are deterministic. The game decides real outcomes. Compare the same stop at `-view 0 -zoom 1`, `-view 1 -zoom 3` and `-view 2 -zoom 5`. View numbers map to the first, second and third framing choices. Some scenes limit zoom to keep every subject in view.
- **Composition** checks in [preview_test.go](../../game/magic/combat/preview_test.go) exercise 2,256 ordered pairs of different statuses for state isolation and visibility. The [audio test](../../game/magic/studio/effects_test.go) checks cue starts and repeated lightning. The [roster pass](../../macos/studios/effects/units.go) samples 4,916 frames across 196 units including 68 with ranged attacks.
- **Reporting** works best with the [Studio tab](../../macos/studios/README.md#combat-effects), name, outcome and frame. For differences in live play include the turn, the unit, any other active effects and whether the target was visible to the player.
