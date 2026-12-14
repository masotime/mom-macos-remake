# Classic 1.31 rules audit

This log follows the HD engine from `8b3b141`. It covers rule checks, corrections and ways to reproduce them. The earlier [valley playtest](../../macos/playtest/journal.md) used a boosted sample. Its result says little about unassisted play.

The [standard campaign](campaign.md) ended in victory by conquest on turn 609. The journal covers initial conditions, all seven stalemates, exile, the final score and separate checks of fixes made during play.

## Reference and method

Use English DOS 1.31 (GOG labels it 1.3.1). Read the installed files locally, keep them outside Git and compare with the [version-pinned ReMoM reconstruction](https://github.com/jbalcomb/ReMoM/tree/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src). References below identify functions or offsets for comparison. The [wiki](https://masterofmagic.fandom.com/wiki/Master_of_Magic_Wiki) is especially useful for version changes and edge cases. The manual, Community Patch, Insecticide, Caster of Magic and the 2022 edition can disagree with the shipped DOS game. A source comparison, a regression test against a constructed example, and an observation in a real campaign are different levels of evidence.

Local checksums for reproducibility (SHA-256)

- `MAGIC.EXE` · `e9b96da031097fee92d8f00213f7406d5d22003c63e486b7f6394eaa078c3ebb`
- `WIZARDS.EXE` · `83e273105b49ebb758b041c965298e45d491513e448e84ede2c6152232ad4e3d`

Run `go test -mod=readonly ./...` at the repository root. Where possible tests use synthetic inputs so they can run independently of commercial data.

## City unrest and army upkeep

Evidence from [Town, including the 1.31 exceptions](https://masterofmagic.fandom.com/wiki/Town#Unrest_Reduction), [City_Rebel_Count](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L3602-L3869), the local racial unrest table and [Player_Armies_Gold_Upkeep](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L308-L331).

| Finding | HD behavior after correction |
| --- | --- |
| A single guard could erase a whole rebel when fractional effects were combined. | Truncate the population times the combined tax, race and Famine percentage first. Deduct one per complete pair of eligible units, capped at four. At 10,000 population and 1 gold tax with no modifiers, 0–3 guards leave 2, 2, 1, 1 rebels. |
| Suppression used current race and one stack. Departure and dismissal could leave stale numbers. | Use the base unit type. Heroes, reanimated normal units and normal units with Chaos Channels count. Native fantastic creatures do not. Recount all stacks on the same plane and tile, refresh both ends of moves, refresh on recruitment, removal, planar travel, retreat and loading a save. |
| Three Gnoll relationships disagreed with the 14 × 14 table. | Draconians, High Elves and High Men each have 10% unrest with Gnolls in either direction. |
| Minimum food assignments could make revolt impossible. | Clamp rebels to population. Assign subsistence farmers from what remains. Extreme taxes can now cause starvation. Preserve extra farmers where possible. |
| The religious bonus could spill a half into policing. Evil Presence ignored Death books. Some existing buildings were discounted by race. | Each religious tier counts once. Divine or Infernal Power adds half the subtotal rounded down, once. Death books protect against Evil Presence. The Oracle and Animists' Guild contribute separately. |
| Hostile Great Wasting and Armageddon incorrectly stacked. | Preserve a documented 1.31 quirk. They replace building relief with one or two rebels respectively, with Armageddon taking priority. Local curses, Just Cause, Gaia's Blessing, policing and Stream of Life still apply. |
| Fame appeared to give a fractional discount. | Verified the existing 1 gold per effective Fame, limited to total unit wages. Surplus Fame cannot pay building costs or generate gold. |

[City tests](../../game/magic/city/unrest_test.go) cover 1,750 combinations of tax, population and garrison size plus spells and altered units. [Empire tests](../../game/magic/cityview/empire_test.go) exercise movement, dismissal, split stacks and the wage floor.

## Wizards

See [wizard creation and spellbooks](wizards.md) for the pick matrix, spell access, research, costs and retort checks.

## Diplomacy

See [diplomacy and AI dispositions](diplomacy.md) for realm alignment, Charismatic, global spells, personality, reactions and negotiations.

## Conquest

[City transfers, fame, plunder, banishment, return and game endings](conquest.md).

## Exploration

[Encounter generation, combat rewards and save compatibility](encounters.md).

[World dimensions, land, resources, towers, starting towns and raiders](world.md).

## Economy

[Growth, outposts, construction, trade, food, gold and difficulty](economy.md).

## Units

[Roster, racial restrictions and local comparison tests](units.md).

[Neutral production, targeting, raiders and rampaging monsters](raiders.md).

[Terrain costs, travel modes, transports and visibility](movement.md).

## Opposing wizards

[Research and spell decisions](rivals.md), [economy and production](economy.md#rival-production), [contacts and treaties](diplomacy.md).

## Spell resolution

[Counterspells, Nightshade, area dispels and global enchantments](dispels.md). See also [recurring magic, disasters and storm damage](globals.md).

## Combat

[Battle resolution, casualties and retreat](combat.md).

## World events and advisors

[Astrologer, Historian and event rules](events.md).

## Campaign continuity

[What carries over from DOS saves and how to test it](saves.md).

## Probability checks

The generator in the English 1.31 executable (`WIZARDS.EXE` file offsets `0xffc7–0x10029`) takes nine bits, divides by the die size and keeps the remainder plus one. This gives the low faces an extra occurrence whenever the die size does not divide 512. A flat percentage or an unbiased ten-sided die changes play. Use [dice.IntN](../../game/magic/dice/roll.go) for zero-based classic checks. Each rule still determines which end wins. The [enumeration test](../../game/magic/dice/roll_test.go) checks all 512 inputs.

| Situation | Successful raw results per 512 |
| --- | ---: |
| Base hero offer, no heroes or Fame | 18 |
| Same offer, Famous with the resulting starting Fame | 36 |
| Equal strength and cost on a standard dispel, no retorts | 262 |
| Attack with three high successful faces out of ten | 153 |

These rolls now cover campaign generation, city growth, offers, diplomacy, raids, tactical and strategic rolls, special attacks, spells and rival decisions. Independent rolls use the native random source. The tactical layout uses the local DOS seed. Native shuffles, sampling from arbitrary collections, cosmetic effects and alternate AI modes can still use Go randomness. This reproduces marginal die behavior, without promising the same sequence or a replay of a DOS seed.

## Reading unrest in HD

Select **Unrest** next to Population for [a breakdown](../../game/magic/cityview/hd_unrest.go). It explains the whole-citizen subtotal, building and magic effects, eligible guards and excluded fantastic units. An odd guard prompts for a partner only if a unit fits and could change the final count. The Tax Collector previews total rebels across settled cities without changing tax rates or worker assignments. See [the campaign](campaign.md#issues-and-rechecks), [row tests](../../game/magic/cityview/hd_unrest_test.go) and [tax preview tests](../../game/magic/game/hd_advisors_test.go).
