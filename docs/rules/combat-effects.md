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
