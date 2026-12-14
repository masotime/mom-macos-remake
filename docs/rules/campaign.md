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

## Issues and rechecks

- **Magic, turn 1**. Four unknown wizard portraits appeared with only three opponents. Count active rival wizards plus known fallen ones, filter out neutral raiders and center the row with its treaty hit targets. The same staff click displayed 90%, 5% and 4%. [Round the labels together](../../game/magic/magicview/hd.go) using the largest fractional remainders. This leaves the actual allocation, spell bonuses and income unchanged. [Tests](../../game/magic/magicview/hd_test.go) cover 1,431 staff positions. Rechecked on Metal by loading the unplayed January checkpoint in `verifyMagic131`. Compare `solstice131/captures/power1.png` with `verifyMagic131/captures/alloc.png`. Three portraits and 91%, 5%, 4% at the same coordinates, with the same resource rates.
- **Old saves and presets**. Alongside the campaign, the launch suite found an overpaid legacy Mastery cast. See [save compatibility](saves.md#active-mastery-orders-from-earlier-hd-saves). The preset drag-out check had pressed Delete before the Escape fade ended. It now verifies both the cancellation and the second dialog before dragging. The disposable wizards both survived drag-out and Cancel. Only the explicit confirmation removed each preset.
