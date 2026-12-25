# Classic 1.31 rules audit

[Read the results](audit-results.md), [find a check by topic](byte-match-index.md) or read the [comparison with both byte-matching reconstructions](byte-match.md) for the latest fixes, numerical checks against the DOS executables and original bugs left unchanged. The [module cross-reference](reference-map.md) links the two projects by executable location. Use the [DOS issue index](original-issues.md) to look up reports by number or symptom.

This log follows the HD engine from `8b3b141`. It covers rule checks, corrections and ways to reproduce them. The earlier [valley playtest](../../macos/playtest/journal.md) used a boosted sample. Its result says little about unassisted play.

The [standard campaign](campaign.md) ended in victory by conquest on turn 609. The journal covers initial conditions, all seven stalemates, exile, the final score and separate checks of fixes made during play.

For the follow-up on unit cards, movement, combat help, spell discovery and founding, see the [short playtest and regression checks](field-notes.md).

See the [intentional gameplay changes](deviations.md) for the HD rules that differ from the 1.31 behavior documented below.

## Reference and method

Use English DOS 1.31 (GOG labels it 1.3.1). Read the installed files locally and keep them outside Git. Use the [pinned ankrh and binaryalgorithm projects](byte-match.md#scope-and-evidence) and check the matching routine in the installed game when the two readings differ. The earlier checks below also cite the [version-pinned ReMoM reconstruction](https://github.com/jbalcomb/ReMoM/tree/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src). References below identify functions or offsets for comparison. The [wiki](https://masterofmagic.fandom.com/wiki/Master_of_Magic_Wiki) is especially useful for version changes and edge cases. The manual, Community Patch, Insecticide, Caster of Magic and the 2022 edition can disagree with the shipped DOS game. A source comparison, a regression test against a constructed example, and an observation in a real campaign are different levels of evidence.

Local checksums for reproducibility (SHA-256)

- `MAGIC.EXE` · `e9b96da031097fee92d8f00213f7406d5d22003c63e486b7f6394eaa078c3ebb`
- `WIZARDS.EXE` · `83e273105b49ebb758b041c965298e45d491513e448e84ede2c6152232ad4e3d`

The [community’s strategy guide discussion](https://masterofmagic.fandom.com/wiki/Forum%3AInfos_from_Official_Strategy_Guide) supplied leads on raiders, encounters, difficulty and growth. Some embedded comment threads were inaccessible. For places where versions disagree, see the comparisons for [treaty thresholds](diplomacy.md), [dispel strength](dispels.md) and [treasure books](wizards.md#which-spells-enter-the-library).

See [map spells, scouting and audiovisual checks](map-feedback.md) for the follow-up on Awareness, targeting and spell reports.

## Verification and limits

| Check | Result and evidence |
| --- | --- |
| Unassisted campaign | [Freya’s journal](campaign.md) follows one continuous game from the cinematic through conquest and the return to the menu. The [separate rechecks](campaign.md#issues-and-rechecks) use saved positions to exercise later changes. |
| Custom Merlin, High Elves | [Merlin’s expedition](merlin.md) covers all 4,800 squares, 93 opening sites, 198 battles and the loss to Sss’ra on turn 720. It separates loot received in play from later tests against the opening guardians. |
| Wizard generation | All 14 stock builds and 42,588 retort and book combinations checked. The [launch replay](wizards.md#first-turn-checks) reached twelve first turns across seven configurations and verified actual troops, skill, Fame and spells. |
| Data and saves | Checked [196 playable units](units.md), the racial building exclusions, hero templates, [DOS imports](saves.md) from 13 saves and all 146 Freya checkpoints. The native reloads covered 4,505 city and 26,104 troop records. |
| Earlier native tests | On Apple silicon, 1,015 top-level tests passed in 67 packages. Vet passed for the engine, libraries and Mac tools. Race detection passed in 13 packages. Five optional tests skipped in the normal run. The two local combat and lobby tests passed separately with a private test key. Two audio tests passed with the bundled soundfont. The [existing soundfont fixture mismatch](../../macos/coverage/README.md#delivered-build-and-limits) persisted in the fifth test. |
| Mac presentation | The [Metal audit](../../macos/coverage/README.md#classic-131-follow-up) covers targeted states, including the two garrison cases and the turn limit. The [launch checks](../../macos/opening/README.md#classic-131-wizard-checks) cover the movie, selections and saved presets. |

Run `python3 macos/with_go_cache.py go test -mod=readonly -count=1 ./...` from the repository root. Set `MOM_DATA` to your English Classic DOS folder for local comparisons. The optional [DOS fixture folder](saves.md) uses `MOM_TEST_SAVES`. The [native campaign check](../../macos/playtest/README.md#recheck-saved-turns-after-changing-the-engine) uses `MOM_TEST_CAMPAIGN` for current saves or `MOM_TEST_LEGACY_CAMPAIGN` to check migration. These files stay outside Git. For repeated runs see [using a temporary Go cache](../../macos/coverage/README.md#keeping-the-go-build-cache-small).

These checks cover the standard campaign rules. The [rival planner](rivals.md#which-spell-gets-ordered) respects enemy visibility, rejects illegal targets and avoids undefined counters. [Tactical AI](combat.md) adapts square priorities and deployment to the HD grid. The independent rolls below can produce different campaigns from the same opening. Custom mods, other DOS patches and alternate AI modes can differ.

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

These rolls now cover campaign generation, city growth, offers, diplomacy, raids, tactical and strategic rolls, special attacks, spells and rival decisions. Independent rolls use the native random source. The [campaign battle cost map](combat.md#the-world-square-deployment-and-camera) uses the local DOS seed. Native shuffles, sampling from arbitrary collections, cosmetic effects and alternate AI modes can still use Go randomness. This reproduces marginal die behavior, without promising the same sequence or a replay of a DOS seed.

## Reading unrest in HD

Select **Unrest** next to Population for [a breakdown](../../game/magic/cityview/hd_unrest.go). It explains the whole-citizen subtotal, building and magic effects, eligible guards and excluded fantastic units. An odd guard prompts for a partner only if a unit fits and could change the final count. The Tax Collector previews total rebels across settled cities without changing tax rates or worker assignments. See [the campaign](campaign.md#issues-and-rechecks), [row tests](../../game/magic/cityview/hd_unrest_test.go) and [tax preview tests](../../game/magic/game/hd_advisors_test.go).
