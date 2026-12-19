# Casting on a town

## What the player sees

A successful cast opens on the town as it looked **before** the spell. After the window expands, the sound effect and the transformation start together. The result stays on screen until a click or Escape. Hover over buildings to identify them after the effect settles.

When a spell finishes at the start of your turn, the first army waits for targeting, any retries, the ward choice and the cutscene to finish. Closing the scene or cancelling the cast resumes the normal camera jump and route once. [Turn handling](../../game/magic/game/turn.go) defers selection until [the event queue](../../game/magic/game/game.go) empties. This avoids putting an automatic move ahead of events that only exist after you choose the town. See [TestTownSpellBeforeAutomaticMovement](../../game/magic/game/turn_test.go).

| Cast | HD transition |
| --- | --- |
| Wall of Fire, Wall of Darkness | Flame or violet shadow spreads from the gate along both sides of the wall and settles into the animated perimeter. |
| Heavenly Light, Cloud of Shadow, Chaos Rift | Daybreak fans out from the clouds, an eclipse casts a moving shadow, or a split in the sky sends successive bolts across the roofs. |
| Gaia’s Blessing, Cursed Lands, Famine, Pestilence | Leaves and a flowering front, fractures, blowing dust, or a drifting swarm move over the existing landscape. |
| Stream of Life | Water jets emerge from the new fountain. Rings travel away from its actual plot. |
| Earth Gate, Astral Gate, Summoning Circle | A portal forms on the building. The circle’s rings lie on the ground. |
| Dark Rituals, Altar of Battle, Evil Presence | Spirals gather above the altar, blades cross, or spirits pass over the town. |
| Nature’s Eye, Consecration, Prosperity, Inspirations | An iris scans the town, a wave cleanses the land, coins fall, or sparks burst along the rooftops. |
| Flying Fortress, Spell Ward | Clouds rise around the city, or a dome forms in the selected ward’s color. The caption names the ward. |
| Move Fortress, Wall of Stone, Earthquake | The new structure rises, or the town shakes and damaged buildings become rubble on their existing sites. An accompanying circle moves with its fortress. |

## Classic behavior and HD choices

The [first and second phases in 1.31](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells137.c#L644-L808) frame the town, show the old state, then redraw after resolution. Earthquake has a special shake. The [music selector](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/SBookScr.c#L947-L995) uses the realm and a six-track offset for negative city enchantments. Earthquake uses the Nature cue. Spell Ward uses Sorcery regardless of the protected realm.

The HD effects in the table are new interpretations of that sequence. In particular, the moving front, jets, iris and other transient details are original effects. HD waits for acknowledgement and lets the background score resume after the fanfare. The persistent town art, spell strength, costs and counter rules are unchanged.

[Beneficial spells](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/OverSpel.c#L1289-L1337) and [curses](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/OverSpel.c#L1435-L1477) play for the caster and the owner of the target. For a third party, Enemy Spells, Detect Magic and prior exploration of that square **on its own plane** must all be true. That is different from the [current sight requirement for the HD unit report](dispels.md). An uncontacted wizard stays anonymous. Third-party detection adds one text entry to the turn history, leaves the army hidden and never moves the viewer’s camera. Call the Void retains its separate overland sequence and exploration rule.

## Review a cast without loading a game

Open [Cutscene Studio](../../macos/studios/README.md#compare-scenes) and choose **Town spells**. The [preview](../../game/magic/studio/town.go) uses the same renderer, timing, sound and music as the game. Try **Enchanted port** with **Consecration** to check how an existing curse disappears. Compare **Before** and **After** with **Earthquake** to check the rubble positions. A rival caster previews the Detect Magic caption. The campaign decides which reports are visible.

## Where to look

- [Targeting](../../game/magic/game/cast.go) validates the choice. [Town resolution](../../game/magic/game/town_spell.go) captures the two cityscapes, runs the gameplay callback once, then queues the view. [Earthquake](../../game/magic/game/disasters.go) wraps the actual damage roll and keeps the owner’s casualty report.
- [Rendering](../../game/magic/cityview/hd_town_spell.go) uses a single layout. [The shader](../../game/magic/cityview/town_spell.kage) blends the two live landscapes. The [ordinary city effects](../../game/magic/cityview/hd_enchantment.go) continue after the transition. Rebuilding the window, skipping or waiting cannot apply the spell again.
- [Event tests](../../game/magic/game/town_spell_test.go) cover detection, blocked information, snapshot isolation, ward identity and the installed spell table. [Plot tests](../../game/magic/cityview/hd_town_spell_test.go) check the effects catalog, stable buildings and outposts. [Music tests](../../game/magic/music/founding_test.go) decode the installed cues when MOM_DATA is set.
