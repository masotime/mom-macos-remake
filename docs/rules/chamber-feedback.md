# Play notes from 17 December 2026

Tracked from the player's campaign. The tables preserve the original reproduction steps. Results and references follow below. See also the [rules log](README.md).

Open the [local visual review](../../dist/Previews/Chamber-feedback/index.html) and use the arrow keys to compare adjacent captures. Here are the [instructions to regenerate it](../../macos/coverage/README.md#campaign-reports-and-chamber-scenes).

## Campaign reports

| Area | Reproduce | Expected behavior or question |
| --- | --- | --- |
| Encounter treasure | Win two or more artifacts and put the first into a slot. | Keep the artifact screen open. Put the next artifact on the cursor immediately. Check full inventories and swapping with an occupied slot. |
| Return from banishment | Complete the return with multiple friendly towns. | Show the receiving town and the wizard’s tower materializing in it. Keep the return separate from the initial banishment. |
| Enchanted roads | Send a unit with both Water Walking and Pathfinding along consecutive enchanted road tiles. | Investigate why it paid movement. Compare neither ability, each alone, both, and an incorporeal unit. Verify exceptions in Classic. |
| Combat information | Cast True Light, open Info and select the active spell. | Explain the effects there. Check other battle-wide enchantments through the same control. |
| Torin | Compare Torin’s combat values before and after True Light. | Check his Life classification and the actual combat bonuses as well as the display. |
| Idle figures | Inspect a Great Wyrm while another unit has the turn. | Match Classic’s continuous idle animations for units that have them. |
| City ownership | Inspect a rival city and an independent city. Hover on the map, then enter the town. | Show the owner’s name or “Neutral” in the lower-left readout and inside the city. Preserve fog of war. |
| Unit names | Compare two races with Swordsmen. | Include the race for shared unit templates, such as Orc Swordsmen and High Elf Swordsmen. Avoid duplicating an existing prefix. |

## Cutscene Studio follow-up

| Area | Review |
| --- | --- |
| Familiars | Give each a grounded idle action. Replace the scarab’s continuous bob with occasional wing movement. Consider a tail flick or paw grooming for the cat and exploratory head movement for the snake. Check foot contact on every variant. |
| Wizard clothing | The former sleeve caps cross the rendered coat and shoulder mantle during arm movement. Test the actual garment through a high reach, recoil and bow. Keep finished actors for the follow-up. See [the cast notes](../../macos/art/stage/conquest/README.md) for the motion files. |
| Summoning music | Trace Classic’s music selection by summon rarity, including the starting cue and length. Compare four rarities in Studio. |
| Detect Magic | Watch a rival summon with Detect Magic active. Check the rival’s identity and visibility on both a cold and a warm start. Hold the report until the player acknowledges it by click, Escape or another explicit input. |
| Firelight | Animate the flames and reflected light in the wall sconces during summoning and Spell of Mastery. Check loop boundaries and both pillar positions. |

### Detect Magic before the change

The short Fire Giant report in Cutscene Studio showed all 14 casters at ticks 1, 52 and 100, and Merlin again after cycling through the cast. The campaign previously dismissed the report after about 1.7 seconds. This made the caster easy to miss. A failed `Prepare` could also leave the chamber and guest visible. The earlier report alone cannot distinguish the two causes. See the [campaign checks](#summoning-music-and-detect-magic) below. If the figure is absent in a held report, check the application log for a summoning error and check the rival’s bundled `summon-NN.reel`.

## Results from 18 December

### Treasure handoff

* [Classic's item screen](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/ItemScrn.c#L222-L245) takes a prize when the cursor empties. [The HD cursor](../../game/magic/game/item_transfer.go) now does this for lair rewards, battle trophies and equipment from a fallen hero. Swapping puts the displaced item first. The next trophy still starts at the award site. A failed transfer leaves the queue intact. Closing waits until everything is placed or dissolved.
* The header opens item details on demand. The vault shows how many items are still waiting. The `finds` graphics probe runs [ApplyTreasure](../../game/magic/game/game.go) with three artifacts, an early OK and an occupied slot. [Transfer tests](../../game/magic/game/item_transfer_test.go) exercise full storage and field pickup.
* The HD game continues to honor all prizes in the existing battle pool of up to 18. [Classic's second limit of six](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/ItemScrn.c#L1176-L1191) could strand the rest. This presentation change keeps the existing HD limit.

### Travel and combat

* **Enchanted roads** — Classic counts Water Walking as swimming. [The travel modes](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/UnitMove.c#L276-L301) and [path costs](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/UnitMove.c#L1275-L1317) explain the reported half point. The installed 1.31 executable tests for both terrain skills and branches on water movement at file offset `0xCED4F`. Kept that cost. Hover the Pathfinding badge to check the exception. [Two-step test on both planes](../../game/magic/game/movement_test.go) covers plain infantry, each spell alone, both together and a Magic Spirit.
* **Torin** — The [retail comparison](../../game/magic/load/retail_test.go) now checks the Life byte at roster record 34, field 13. The HD definition had left his realm empty. He keeps his hero class and equipment. [Battle modifiers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/COMBINIT.c#L1335-L1365) now reach both the [live totals and their breakdowns](../../game/magic/combat/battle_stats_test.go). True Light adds one melee, armor and resistance. Darkness subtracts one. Neither gives him a ranged attack.
* The battle test also serializes and restores Torin, then checks a friendly caster. Native saves look his stats up by roster ID, so existing heroes receive the correction on load. The test covers both the bonus and the penalty and checks their sources.
* **Info** — [Battlefield effects](../../game/magic/combat/hd_effects.go) lists the caster separately and opens details on either mouse button. Escape returns one level. The [topic test](../../game/magic/combat/hd_effects_test.go) checks all 15 battle spells, eight other enchantments and two node effects, plus paging. Run the `combatui battlehelp` groups with [the graphics probe](../../macos/coverage/render.py) to see the list, the True Light card and empty and populated layouts.

### Return from banishment

* [Classic's Spell of Return](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells132.c#L2035-L2079) shows the city enchantment sequence during the move. [The building table](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells137.c#L644-L678) identifies the fortress.
* A returning player sees their selected capital and the fortress rising among its buildings. A known rival triggers the same report. [The event](../../game/magic/game/conquest.go) withholds the city if it is outside current vision. [The HD view](../../game/magic/cityview/hd_raising.go) then shows the tower alone. Click or Escape dismisses both versions.
* [The scouting test](../../game/magic/game/conquest_test.go) covers the destination, restored circle and disclosure. The `returning` graphics probe checks both presentations through the event queue, including the light sweep and dismissal. Run `returning raising` to compare with ordinary construction.

### Summoning music and Detect Magic

* [Creature summons in Classic](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/OverSpel.c#L852-L881) use the book tier. [The animation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells137.c#L436-L491) starts cues 13–16 at the first frame. [Hero and champion](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells132.c#L143-L175) and [artifact](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/OverSpel.c#L1358) calls always supply tier 3. [Studio](../../game/magic/studio/summoning.go) resolves the roster record for all 41 creature spells. In game, [the cast event](../../game/magic/game/cast.go) carries the tier directly. These cues and the return cue play once. The installed score test measured 26.63, 31.22, 29.96 and 26.17 seconds respectively. The normal arrival lasts 401 ticks at 60 Hz. Use the **Full music** option in Studio to hear the rest.
* The [rival report](../../game/magic/summon/hd.go) now shows the [entire summoning](map-feedback.md#detect-magic) from tick zero. The short preview is still available in Cutscene Studio. The campaign holds the last pose with the caster's name and the summoned subject until the next click, Escape, Return or Space. No rival town, private hero or item name is exposed. The existing contact, Detect Magic and Enemy Spells checks still apply.
* [The ceremonies probe](../../macos/coverage/probe_ceremonies.go.txt) checks a fresh and repeated opening, a click carried over from the previous scene and a new click after ten seconds. `CM04`, `CM05` and `CM08-600` show the rival with an artifact, champion and Sky Drake. [The audio checks](../../game/magic/studio/summoning_test.go) compare four rendered soundtracks. The one-minute [hold test](../../game/magic/summon/hd_test.go) checks that personal summons still advance.
* Run the `detected` group to check every rival through the campaign event queue. The probe submits 15 Fire Giant events, one per wizard plus a second Merlin after Kali. It checks 45 draws at ticks 1, 52 and 600, including the identities of the rendered actors. All 15 reports took the new click at tick 605 and finished on release at tick 606.

* In a separate copy of a campaign, I gave Sss’ra two paid orders. With contact and Detect Magic active, the Magic Spirit appeared with the correct caster on the first tick, at 110 ticks and after 12 seconds. A fresh click closed the report. After removing Detect Magic, the War Bears arrived without a report. This check started at [order resolution](../../game/magic/game/turn.go) and verified the new units in the rival army.

### Chamber firelight

* The [summoning](../../game/magic/summon/hd.go) and [Mastery](../../game/magic/mastery/ceremony.go) scenes share one [room transform](../../game/magic/skin/brazier.go) for the background and both braziers. [The flame shader](../../game/magic/skin/brazier.kage) suppresses the original hot tips and draws moving cores, branching flames and rising embers above the rims. The stonework, brass and floor catch light from each side independently. Actors and the portal composite afterwards.
* The `firelight` graphics probe compares both framings at ticks 0, 9, 17, 52, 719, 720 and 721. Inspect `FS` for the arrival panel and `FM` for the wider invocation. The painted floor stays fixed as the highlights move. The `ceremonies` probe also checks that the correct rival reel actually reaches the screen throughout each report.

* [The laboratory candles](../../game/magic/skin/candles.kage) use smaller flames with fixed wicks and no flying embers. During a skip to the book, these follow the wizard’s pose clock. The pair on the bookshelf responds to a shared draft. The same flames appear in the darker banishment shot. Compare the three wicks in the `FL` and `FW` captures of `firelight`, including frames 719, 720 and 721 across the 12-second loop.

### City ownership

* The [scouting view](../../game/magic/cityview/hd_scout.go) gives the owner a separate label and banner swatch. Treaty status stays on the population line. The [map hover and Surveyor](../../game/magic/game/hd_surveyor.go) share the name and visibility rule, including Neutral for independent settlements. A visible wizard before contact stays unknown. A previously explored city outside current sight supplies no owner, banner or treaty.
* The `owners` and `scout` graphics probes check the same plot under rival and neutral control and out of view. The probe also works after the first opponent has lost their fortress. [Map tests](../../game/magic/game/hd_navigation_test.go) cover seeing a capture, missing it under fog, keeping contact unchanged and matching the plane.

### Troop names

* [Roster display names](../../game/magic/units/display_name.go) include the original race when multiple races share a troop name. This covers 12 names in the current roster. A High Elf Swordsmen company keeps its origin after reanimation. Unique names such as Longbowmen, personal names, stored identifiers and recruitment sort order stay unchanged.
* The `names` graphics probe shows recruitment (`TN01`), a mixed army with Orc and High Elf Swordsmen in adjacent slots (`TN02`) and a battle with Orc Shamans and Orc Swordsmen (`TN03`). Compare `D01` and `D04` in `cards`. [Tests](../../game/magic/units/display_name_test.go) cover card and roster keys. Battle logs, upkeep lines, spell targeting, movement and scouting reports use the same naming rule.

### Idle combat figures

* [Classic’s animation flags](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L7515-L7536) include Great Wyrms and Fire Elementals alongside naturally airborne flyers. The [pose selector](../../game/magic/combat/hd_figure.go) now keeps these motions running through changes of selection and movement. The Wyrm moves through all six coil poses once a second. A grounded drake folds its wings. The existing hover and ship cycles, sleep, web and combat reactions still apply.
* In Combat Studio choose **Great Wyrm** and **Idle**, then scrub ticks 0–60. [The test](../../game/magic/combat/hd_figure_test.go) runs two full seconds with someone else selected. The `idle` battlefield probe (`XI00` through `XI60`) places a Wyrm, a Fire Elemental and a Sky Drake alongside stationary Longbowmen.
* The [local idle comparison](../../dist/Previews/Combat-idle.mp4) repeats one second of those captures six times. The [probe](../../macos/coverage/probe_battle.go.txt) puts the creatures on alternating tiles so the Drake’s wing leaves the Wyrm’s head visible. The opposing Orc Swordsmen provide a stationary comparison.

### Study companions

* [Five Blender rigs](../../macos/art/stage/familiars/README.md) each supply a separate 206-frame performance. The scarab opens its covers for two short wingbeats. The snake turns its head and tests the air. The cat curls its tail, blinks and turns its ears. The dove settles its wings. The imp glances around and flexes its wingtips.
* [The laboratory](../../game/magic/game/hd_laboratory.go) draws the animal and its contact shadow together at the wizard's current pose. The campaign selects by spellbooks. **Familiar** in Studio overrides that choice. The spell's realm controls lighting separately. Roster portraits and menu thumbnails keep their painted artwork.
* Check **Discovery** at frame 100, then 374, then 100 again. The `familiars` probe checks the animal and wizard actually drawn. [The decoder tests](../../game/magic/cinema/familiar_test.go) check every silhouette for motion, clear edges and a planted base.

### Remaining wizard costumes

* All 37 performances listed for the [second fitting](../../macos/art/stage/conquest/README.md#the-shoulder-seam) have new motion archives and matching Blender renders. The sleeves share the armhole vertices with the chest and back. The sash hides the join to the separately draped skirt. The old overlap between the sleeve cap and a rigid upper mantle is gone. The collar and shoulder decoration now move on the cloth.
* The full cast uses that pattern for 84 performances. All 16,492 visible garment frames passed the surface and hand tests. The 14 portal close-ups stop above the moving arms and keep their original 3D shoulder pieces. The checks do not measure every fingernail, ornament or hair strand. [The fitting notes](../../macos/art/stage/conquest/README.md#rebuilding-the-motion) describe the checks and the solver.
* Start with [Merlin and Raven in motion](../../dist/Previews/Sleeves.mp4), or use the [cast viewer](../../dist/Previews/Cutscene-cast.html). **B** shows the previous take. **[** and **]** visit all 37 changed performances. The comparison uses revision `c1701af`, three exposures per role and the actual packed frames. [The full-cast movie](../../dist/Previews/Chamber-cast.mp4) keeps the 30 fps timing and includes the unchanged 3D close-ups.

### Release verification

On 18 December 2026 the [campaign graphics probe](../../macos/coverage/render.py) produced 361 captures from a private copy of a campaign. The draw log covered all 98 wizard and five familiar performances. To repeat the check, set `MOM_DATA` to the local Classic directory and `save` to a private test save, then run from the checkout.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py python3 macos/coverage/render.py --out "$out" --load "$save" \
  familiars actors chamber victors ending apparition market arrivals crown detected ceremonies
```

The [ten-second comparison](../../dist/Previews/Detect-Magic.jpg) pairs each rival and the name from the same `DMxx-600` capture. Compare the [five companions](../../dist/Previews/Familiars.mp4) and [four summoning cues](../../dist/Previews/Summoning-music.mp4) separately. The previews use local campaign or game material and stay out of Git.

The signed game and Cutscene Studio contained the same 103 performances as the checkout. All four app signatures passed. The packaged game launched on Metal, played the 13 opening scenes in 72.01 seconds, reached the main menu and loaded test campaigns from turns 0 and 1,354.
