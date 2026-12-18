# Play notes from 17 December 2026

These are player reports and requested checks. Verify rules and music against Classic 1.31 before changing gameplay. Record any intentional rule differences in the [rules log](README.md). The current art pass covers the shoulder seam on upcoming shots. Leave the rest for the next pass.

## Next play checks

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

### Detect Magic playback check

On 18 December the short Fire Giant report in Cutscene Studio showed all 14 casters at ticks 1, 52 and 100, and Merlin again after cycling through the cast. This covered the shared summoning renderer. A live rival cast through the campaign event queue still needs a check.

Two details matter for that test.

* [The HD shot](../../game/magic/summon/hd.go) starts the short report at tick 300. [Update](../../game/magic/summon/summon.go) advances it through tick 400 and ends it automatically, giving the player about 1.7 seconds to identify the caster.
* In [doSummon](../../game/magic/game/game.go), a failed `Prepare` logs a summoning error and continues. If the caster is missing, the HD shot can still show the chamber and guest. Check the application log and bundled `summon-NN.reel` for the rival before attributing a missing wizard to timing.
