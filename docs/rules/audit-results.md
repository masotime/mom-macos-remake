# What changed in the 1.31 gameplay audit

[Look up a symptom](byte-match-index.md) · [Detailed checks](byte-match.md) · [Deliberate HD changes](deviations.md) · [Original issue index](original-issues.md)

The comparison covers setup, both planes, town and empire turns, troop orders, encounters, research, casting, tactical and strategic combat, rivals, diplomacy, defeat, victory and saved games. The fixes run in the Go engine. Existing campaigns keep their maps and previous outcomes. A new calculation, order or roll can now produce a different result.

## What players will notice

| Situation | What to expect |
| --- | --- |
| [Starting spellbooks](byte-match.md#opening-library-and-the-last-common-spell) | With seven to ten books in a realm, every common spell there is either known or researchable. The order of the draws now agrees with DOS, which affects other spells in the initial library. Complete presets retain their picks. |
| [Closing a month](byte-match.md#the-monthly-turn) | Choose the next research project after income and before events. Paying the merchant affects what you can afford when recruits arrive. Resolve an audience before the calendar advances and the treasury is capped. Heroes with unpaid wages can leave, taking their gear with them. |
| [Army orders](byte-match.md#go-to-and-combat) | A continuing Go To stops short of a fight, foreign town or intact encounter. Click again to commit the attack. [Done](byte-match.md#done-on-a-partial-stack) applies to the selected troops. |
| [Site rewards](byte-match.md#lair-rewards-at-book-and-retort-limits) | The game now consumes the correct rolls at the book and retort limits. In 23,760 controlled cases near the limits, 4,658 rewards differed before the fix. All rewards and roll counts matched afterward. |
| [Combat spells](byte-match.md#lightning-from-both-armies) | Both Call Lightning volleys resolve, even if the first wipes out the defending army. [Death Spell](byte-match.md#automatic-summoning-and-revival) accounts for protected figures when rolling for later units. Summons count toward the nine-unit limit when raising the dead. |
| [Rival orders](byte-match.md#planning-rival-moves) | A rival issues orders before movement, rechecks a target when acting and applies a completed global spell or hero summon before making its next decision. [Truces and exile](byte-match.md#war-declarations-truces-and-exile) follow the original turn order. |
| [Returning from banishment](byte-match.md#spell-orders-and-counter-strength) | Suppress Magic checks the discounted cost of the return order. The existing HD retry remains available after a failed return. |

## Reading the evidence

The installed English DOS executables matched the SHA-256 targets of [ankrh](https://github.com/ankrh/mom-matching-decomp/tree/e2f7675329ffef9ad4680492040ec998aa911dde) and [binaryalgorithm](https://github.com/binaryalgorithm/mom131-source-map/tree/b2465737beff899ef113e63a3b4f8af0052cfe68). Both reconstruct the same release. The [module guide](reference-map.md) pairs 159 files by executable location. For selected rules the audit also ran the local 16-bit routines with controlled inputs and compared the results with Go. Neither C project was rebuilt. The [method](byte-match.md#scope-and-evidence) distinguishes source inspection, isolated calculations, engine tests and actual screen interaction.

- [Starting libraries](byte-match.md#opening-library-and-the-last-common-spell) matched across 12,000 single-realm and 14,900 additional cases. [Counter checks](byte-match.md#spell-orders-and-counter-strength) matched across 78,810 cases.
- A temporary driver exercised [152 overland spells](byte-match.md#human-overland-casting-and-guard-orders) with supplied targets. [Tactical tests](byte-match.md#tactical-battles-through-the-final-turn) included 1,960 mixed Auto fights and ten opening battles for each of 92 spells. These checks exercised gameplay. They did not inspect every animation or require the AI to choose every spell.
- In [8,192 strategic fights](byte-match.md#strategic-battles-through-the-last-casualty), remaining health, ending dice and all 8,174 defined winners matched. In 18 fights DOS left the winner unwritten. HD keeps its existing handling.
- The [491 indexed reports](original-issues.md) include duplicates and disputed findings. Original bugs were recorded separately. For example, DOS can skip personal spells with IDs above 127. HD already kept them visible. That explains the remaining 336 differences across [4,200 hero casting lists](byte-match.md#tactical-decisions). The [documented HD rules](deviations.md) and earlier choices such as [even alchemy transfers](economy.md) remain in force.

## Final checks

These results apply to the engine at `4749e79`.

- The standard macOS run passed 1,589 top-level tests in 77 packages with 12 optional skips. Vet passed across the repository. Race detection passed in the 18 changed packages under `game/magic`. For a repeat run, set `MOM_DATA` as in the [build guide](../../README.md#build-the-latest-version) and use `python3 macos/with_go_cache.py sh -ec 'go test -mod=readonly -count=1 ./... && go vet -mod=readonly ./...'`. Private inputs and optional checks are separate.
- Eleven skipped tests passed with their inputs supplied separately. They cover two campaign checks, five packaged media checks, two local network tests using a test-only lobby key where needed and two synthesizer behaviors with the bundled soundfont. The remaining optional [SoundFont fixture test](../../macos/coverage/README.md#delivered-build-and-limits) expects a different bank and sample count. The game and all three studios were rebuilt and passed signature verification.
- The [screen test](byte-match.md#the-monthly-turn) followed a staged December through research, the merchant, two hires, a declaration of war and a January autosave. The final code rechecked that save and [327 historical checkpoints](byte-match.md#campaign-archives-and-garrison-limits). A separate earlier check found pre-existing overfull armies in 367 of 514 early `quest` snapshots. Those files were left untouched.
- **18 fresh automated campaigns** with four rivals covered all 14 stock wizards, all 14 starting races, six difficulties, three land settings and three magic settings across the batch. The Grand Vizier and scripted decisions exercised 8,408 months and 50,294 steps. Nine human sides fell. Nine reached the 600-month test limit. Those time limits count as neither wins nor losses. This batch is separate from the [earlier stress runs](byte-match.md#extended-campaign-checks).
- All 405 periodic reloads retained the compared game state, troop statistics and economy forecasts after ignoring metadata and normalizing unordered lists. The only army warning came on month 592 in the Lo Pan run, when rival Shamans became Werewolves in a group at sea with a Dragon Turtle. The loss of swimming and temporary protection by a mobile companion agree with the [sea order rule](byte-match.md#rival-troops-stranded-at-sea).

The campaign driver, controlled DOS probes and staged player inputs were temporary local checks. The committed Go tests cover regression cases. These results do not guarantee identical campaigns across engines or cover every legal sequence of player actions.
