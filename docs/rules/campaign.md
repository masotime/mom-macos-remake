# Freya's campaign

## Conditions and evidence

A clean New Game at `433f858` plus the [recorder](../../macos/playtest/README.md#start-a-regular-campaign) in `6bab58f`. This run uses the shipped HD code with mouse events sent through the UI. A separate Mac process supplies the input, batches updates, captures frames and can save a checkpoint. That changes wall-clock timings and which animation frames are visible. Combat and campaign logic run in the game. The recorder never sets the seed, enemies, starting inventory, fog or date. There is no turn limit. The run directory has a new HOME, no presets, and no previous saves. The sample and the older [Merlin campaign](../../macos/playtest/journal.md) are separate.

| Check | Result |
| --- | --- |
| Launch and choices | All 330 cinematic frames processed. New Game, Average, three opponents, Medium land, Normal magic. Raiders enabled. |
| Wizard | Stock Freya, ten Nature books, Nature Mastery, High Elves, green banner |
| January 1400, before orders | Lanerell, 4,000 population, three farmers, one worker, no rebels. 75 gold, zero mana and Fame. |
| Forces and buildings | One Spearmen and one Swordsmen unit, both at zero XP. Barracks, Smithy, Builders Hall, Fortress and Summoning Circle. |
| Exploration | 21 visible Arcanus tiles, 2,379 unknown. All 2,400 Myrror squares unknown. No enemy map or armies read from the save. |

Only play observations and authored code go into Git. Local run `.build/campaign/solstice131` contains the launch record, `in` and `out` JSON numbered from zero, `captures` PNGs and checkpoints. The turn numbers below are the one-based HUD values. The January check is command 21, `January1400.magic-save`. Rechecks in another process leave the live campaign untouched.

## Journal

| Turns | Decisions and observations | Local evidence |
| --- | --- | --- |
| 1–5 | Two guards suppressed the single rebel at 2 gold tax. Started a Granary and shifted power to mana. Left the guards on patrol. Ordered Sprites for 55 mana and selected Earth Lore in February. | 22–47, `tax2`, `spells1`, `book2` |
| 6–10 | Sprites arrived after the displayed five turns. Bought the remaining 20 production for 40 gold. The Granary allowed a farmer to become a worker with empire food balanced. Started a Sawmill for Longbowmen. Scouted east and inspected Torogaar before turning north. | 48–77, `rush`, `worker7`, `July1400`, `townFound` |
| 11–20 | Spent 100 gold to finish the Sawmill. Started training Longbowmen. Passed up a Nature node guarded by an Earth Elemental. | 78–130, `t21` |
| 21–25 | Shifted power toward mana to complete another Sprites summon. Lanerell grew to 5,000. Two guards suppressed one rebel but a second appeared. The city produced a surplus while the empire ran short. Lowered taxes from 2 to 1½ and reassigned a worker to farming. Empire food rose from −1 to +1. | 131–169, `rebel25`, `less25`, `farm25`, `T0025_000168` |
| 26–28 | Aiming just west of Torogaar sent one Sprites unit into the city. Four shots killed one unit of Halberdiers. Spent the remaining rounds out of reach. Stalemate after round 50. The defenders held, the Sprites returned to (52, 13), Fame unchanged. | 170–247, `field26`, `outofammo`, `defeat28` (the old, incorrect label), `return28` |
| 29–33 | Longbowmen arrived, leaving zero spare food and −1 gold per turn. Started a Shrine for tax relief. Sent the Longbowmen overland and intercepted a neutral raiding party north of the city with two Sprites units. Won, then brought all three units together west of Torogaar. | 248–311, `longroute`, `raiders32`, `s00299`, `s00310` |

## Issues and rechecks

- **Magic, turn 1**. Four unknown wizard portraits appeared with only three opponents. Count active rival wizards plus known fallen ones, filter out neutral raiders and center the row with its treaty hit targets. The same staff click displayed 90%, 5% and 4%. [Round the labels together](../../game/magic/magicview/hd.go) using the largest fractional remainders. This leaves the actual allocation, spell bonuses and income unchanged. [Tests](../../game/magic/magicview/hd_test.go) cover 1,431 staff positions. Rechecked on Metal by loading the unplayed January checkpoint in `verifyMagic131`. Compare `solstice131/captures/power1.png` with `verifyMagic131/captures/alloc.png`. Three portraits and 91%, 5%, 4% at the same coordinates, with the same resource rates.
- **Old saves and presets**. Alongside the campaign, the launch suite found an overpaid legacy Mastery cast. See [save compatibility](saves.md#active-mastery-orders-from-earlier-hd-saves). The preset drag-out check had pressed Delete before the Escape fade ended. It now verifies both the cancellation and the second dialog before dragging. The disposable wizards both survived drag-out and Cancel. Only the explicit confirmation removed each preset.
- **Route confirmation, turns 26 and 32**. A multi-step march into an occupied town or a visible enemy army used the same generic Move button as a plain tile. [Identify the destination](../../game/magic/game/move_order.go) and show Confirm attack and Attack in the existing sidebar. A right-click inspection can change the camera before the next order. Compare the original coordinates (1469, 726) in command 177 with `verifyBattle131/captures/preview.png`. The same click now names Torogaar (53, 12). [Tests](../../game/magic/game/move_order_test.go) cover friendly, hidden and remembered destinations, invisible troops and encounters. Ordinary one-step movement stays immediate.
- **Battle timeout, turn 28**. [Separate stalemate and field control](combat.md). Keep ranged power and ammo visible, including at zero, and show the round limit in the [tactical bar](../../game/magic/combat/hd_hud.go). Replayed from the turn 25 checkpoint in an isolated process. The new battle needed a different last target. See `verifyBattle131/captures/fight.png` (4/4), `outofammo.png` (0/4 on both panels), `last.png` (50/50), `timeout.png` (Stalemate) and `returned.png` (Sprites back outside). Regression checks cover [both perspectives](../../game/magic/combat/retreat_test.go) and [the report and ammo](../../game/magic/combat/hd_status_test.go). Enemy flight also now displays a win for the side that stayed.
