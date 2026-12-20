# Merlin’s expedition through Arcanus and Myrror

**Defeat on turn 720.** Sss’ra completed the Spell of Mastery in 1459. Merlin had explored both worlds by turn 514 and cleared the last guarded node on turn 606. At that point three rivals still held 58 towns between them. The same world still had zero encounters in the turn 717 autosave.

The [local atlas instructions](../../macos/playtest/README.md#verify-the-merlin-expedition) explain how to inspect a site, its battles and loot, spell previews and the separate checks of fixes. The project tracks the viewer and verification code. The preset, saves, logs, captures and app stay on the recording Mac.

## Starting position

I started a fresh world through New Game → Saved Presets with the player's **custom Merlin**. I used Average, four opponents, Large land, Powerful magic, raiders enabled, High Elves and a green banner. January 1400 is turn 1 here. Coordinates are zero-based.

- Life 3, Nature 1, Chaos 1, Sorcery 1. Warlord, Node Mastery and Channeler. The save matched Just Cause, Heroism and all 22 preset research choices, plus the two free spells Magic Spirit and Spell of Return.
- Arairia at Arcanus (36, 17) had 4,000 people, recruit Spearmen and Swordsmen, 75 gold, zero mana and zero Fame. No bonus troops, buildings, funds or visibility.
- Sss’ra had Draconians, Sharee had Halflings, Freya had Gnolls and Oberic had Klackons. The independent faction had 23 towns.

One continuous run used the native HD game at `b9e46de` with an accelerated input recorder, muted music and isolated player files. I sent 10,496 left clicks and 214 right clicks through the game’s input handlers, mixing individual tactical orders with the in-game Auto option. I did not reload losses or edit the position. Exploration used the player's map. I compared hidden opening encounters against the saves **after** the game. The original game process stayed open while I fixed issues and tested separate builds. The recorded run therefore includes the old behavior, including the research error below.

## What was cleared

| Opening sites | Total | Merlin collected | Cleared by others |
| --- | ---: | ---: | ---: |
| Sorcery nodes | 12 | 8 | 4 |
| Chaos nodes | 9 | 5 | 4 |
| Nature nodes | 9 | 6 | 3 |
| Abandoned Keeps | 12 | 6 | 6 |
| Monster Lairs | 10 | 4 | 6 |
| Ancient Temples | 9 | 4 | 5 |
| Ruins | 8 | 5 | 3 |
| Mysterious Caves | 8 | 0 | 8 |
| Fallen Temples | 5 | 3 | 2 |
| Dungeons | 5 | 0 | 5 |
| Towers of Wizardry | 6 | 3 | 3 |
| **Distinct sites** | **93** | **46** | **47** |

The 30 nodes and 57 dwellings shared the map with six towers. A tower has two entrances and one fight. The [save check](../../macos/playtest/merlin_record.py) verified all 4,800 exploration flags, every original node location, both entrances to each open tower and the absence of any remaining encounter, even an unguarded one. A later Ruins marker at Arcanus (13, 14) replaced Freya's Vordinax outpost on turn 161 and disappeared by turn 164. It is outside the opening inventory.

Merlin earned **44 guarded victories and two walk-in rewards**. The empty Ancient Temple at Arcanus (22, 27) gave Nagas on turn 197. The Abandoned Keep at Myrror (43, 34) gave Confusion on turn 420. Other forces finished two sites that had beaten us, the Ruins at Arcanus (19, 9) and the Sorcery node at Myrror (9, 24). Defeating Sss’ra’s army on the latter on turn 593 yielded no second guardian reward. Control of a cleared node could change again. The surviving rivals on turn 606 were Sss’ra with 32 towns, Sharee with 15 and Oberic with 11.

## The battles that mattered

| Turns | What happened |
| --- | --- |
| 75–114 | A Fallen Temple paid 50 gold. That same turn Skeletons and Zombies pillaged Arairia for all 183 gold, 3,000 people and three buildings. Earth to Mud helped the rebuilt defense. The bow Uhl Dover came from seven Guardian Spirits. Marcus died as the last guardian fell at the first Chaos node, but the bow came back. Melding the node raised power from 9 to 35. |
| 160–258 | A Fire Elemental drew War Bears away while the archers fought Sprites. Bahgtru and two equipped items were lost at the Ruins. Cracks Call failed on one trip and later killed a 90-HP Hydra. A wand with two Disintegrate charges changed the next expedition. |
| 288–373 | A Plane Shift failed over water. Deth fell to Death Knights at the tower at (39, 13). Jaer used both wand charges on the return trip. At Arcanus (39, 20), a Sky Drake killed Jaer. Raise Dead and Word of Recall saved him but we lost the field. Warrax and High Prayer secured Sage Master on the return trip. The next two towers gave Awareness and Create Artifact. |
| 418–523 | Arcanus was fully explored. Plague cut Arairia from 18,460 to 2,460. Four Sky Drakes and three Phantom Beasts at Myrror (42, 26) wiped out the first assault. Three Angels survived the return trip after a Fire Elemental drew the Phantoms in. Seven guarded Myrran nodes remained when exploration reached 4,800 squares. |
| 532, 551, 583 | At Myrror (26, 30), four Sky Drakes and two Djinn stopped five Angels. Counter Magic blocked High Prayer. The second attack cost Malleus, Theria and two Pegasai. Raise Dead brought Roland back at half health and he escaped with Warrax. Angels, Warrax and Roland killed the remaining three Drakes in two rounds on the third visit. |
| 590–606 | Mass Invisibility let Warrax pick off Storm Giants at (4, 28). Cracks Call killed a Great Wyrm at (5, 13) and another at (4, 6). B’Shan, just rescued and equipped with the Elvish Longbow, dealt the last point to the final Sky Drake at (13, 5). The expedition beat three Drakes and six Phantom Warriors in six rounds without a casualty. |
| 609–615 | Cornberry held for 50 rounds against Sharee in the only **stalemate**. Chaos Rift killed its last Sprite the next turn and the town was razed. Starvation cost five troops. Warrax captured Palaor. A meteor killed B’Shan. Against seven elite Halfling Shamans the Basilisk's gaze could never beat their resistance, even though its bite could hurt them. |
| 645–720 | Recalling an Angel conceded the field at the already cleared final node. The last tactical victory came on turn 674 defending Arairia. By turn 717 Sss’ra had 35 towns and 4,478 of 5,000 mana invested in Mastery. Merlin ended with Arairia and Palaor. |

**198 battles** comprised 142 on Arcanus and 56 on Myrror. Merlin won 98 on attack and 48 on defense, lost 14 on attack and 25 on defense, withdrew eight times and saw the enemy flee four times. The stalemate is separate. The 57 guardian fights account for 44 wins, seven defeats and six retreats.

## What the rewards changed

The [receipt check](../../macos/playtest/merlin_record.py) reconciled all 46 treasure screens with later state in the same turn. The total was **six spellbooks, three retorts, 13 spells, 15 artifacts, one rescued hero, 1,940 gold and 1,810 mana**. This excludes equipment recovered from ordinary battles and items already owned.

| Turn | Reward and follow-through |
| --- | --- |
| 311 | Runemaster at Arcanus (16, 27). With 63 base research, Angel stayed at 63 while the forecast for the Spell of Mastery rose to 78. Mastery casting cost fell from 5,000 to 3,750. |
| 364 | Sage Master at Arcanus (39, 20). Enchant Item rose from 60 to 90 research per turn. Removing either bonus in a test copy gave 75. |
| 457 | Two Chaos books at Myrror (43, 11) raised Chaos from 1 to 3. The research pool grew from 45 to 54, including Warp Creature and Meteor Storm. |
| 505 and 523 | One Sorcery book at (42, 26) and another at (38, 30) raised Sorcery from 1 to 3. The pool grew from 54 to 59 and then 63. Mass Invisibility became researchable here. |
| 583 | 330 gold and 20 mana arrived first. The vault handed over Trinket of Strength, Wand of Lesser Might and Hacker in order. Mass Invisibility followed the items and was used in the next node. |
| 590 | Divine Power became the sixth retort. The one remaining Shrine gave 1.5 before truncation. Total power remained 243 with or without the retort. [The DOS arithmetic](economy.md#magic-allocation-and-town-power) explains the apparent missing gain. |
| 597 and 601 | Giddeons Plate and The Resistor preceded Sprites, with 270 gold and 250 mana. B’Shan and the mace Idspispopd came from the next Nature node. |
| 606 | Two more Sorcery books raised Sorcery from 3 to 5. The pool went from 64 to 72, adding Sky Drake, Spell Blast and six other spells. Merlin finished with 12 books and six retorts. |

The comparisons with a retort removed used independent copies after play. The [book rewards](wizards.md#which-spells-enter-the-library) added 26 spells to the pool across four pairs of saves. The list of known spells stayed identical across each pair. Mass Invisibility illustrates the difference between gaining access on T523 and learning a spell outright on T583.

### The score and the research error

The recorded **265 points** are 53 known spells, eight points for 17 townsfolk, 204 points for 102 effective Fame and zero banishments. This was the score shown by the original run.

Merlin chose Mastery on turn 366 for 52,545 research. Learning Awareness from treasure dropped the library quote to 52,195. By turn 597 the quote had reached 49,730. HD also applied those discounts to work in progress. [DOS locks the balance when research starts](wizards.md#research-and-casting). The fix preserves that choice across treasure, trades and [save/load](saves.md#research-in-progress).

Merlin had 49,651 invested on turn 706 and learned Mastery on turn 707. At the recorded 282 per turn the locked price would have taken until **turn 717**, holding funding constant. That is a projection. Merlin never cast Mastery or the ten further spells learned after it. They count in the displayed score. I have not substituted a hypothetical corrected score or assumed an identical alternate ending.

## What changed

The commit column and [inspection index](../../macos/playtest/merlin_checks.tsv) connect the findings to changes in this repository. The **Fix checks** tab in the local atlas contains the separate follow-ups. The original screenshots and logs retain their original text.

### Corrections to match 1.31

| Trigger | Change | Commit |
| --- | --- | --- |
| T97, Engineers crossed the march to Dover | [Go To](movement.md#patrols-on-a-continuing-march) recalculates around newly visible patrols and stops if blocked. It still permits deliberate attacks and the classic hostility exception. | `f0d9c11` |
| Hell Hounds offered no Shatter target | [Check Shatter before suppression](combat.md#human-and-automatic-spell-targets). Manual Warp Creature can target fantastic troops repeatedly. Warp Wood accepts physical bows and slings with ammunition even through immunity. The AI keeps its own exclusions. | `61520ad` |
| T288, Plane Shift failed silently | Show the [landing glimpse and reason](movement.md#portals), including the top-row exception. The failed cast is still spent and the troops stay behind. | `13ab3a7` |
| Rival attacks on terrain | [Corruption and Raise Volcano](rivals.md#squares-and-the-map) use the original town offsets and strict edge limits. Rival Corruption can hit a node. Raise Volcano cannot. | `24e86c1` |
| T368, a new spell shortened active research | Lock selected Mastery cost, persist the balance and preserve outstanding points on DOS import. | `79af93b` |

### Interface, visibility and effects

| Finding | Change | Commit |
| --- | --- | --- |
| Holy Weapon looked successful on the T75 archers | The book and cards explain the tactical exception and when conditional defenses apply. | `e015c51` |
| Meld interrupted army selection | Keep the next available army active after melding, purifying or settling. | `d7624bb` |
| Difficult to pick one of nine units for a buff | Show rank, active enchantments and eligibility, and use readable troop names without changing save keys. | `49394d1` |
| A failed curse looked like a missed click | Show a resistance result from the actual roll, with target feedback when no unit qualifies. | `61520ad` |
| Revival and lethal direct spells were hard to follow | Preview the company, surviving figures and HP when placing Raise Dead. Report spell casualties and actual HP lost, exclude overkill and protect hidden targets. | `4a6dd9d`, `9a37428` |
| The offered hero's stats changed on hire | Show the receiving wizard's rank bonuses. Preview remaining gold, space and troops displaced by single and group offers. | `9aa51c8`, `d4baa36` |
| Cracks Call and healing outcomes were ambiguous | Distinguish immunity, an escape roll and a vulnerable wall. Show actual HP restored and keep adjoining labels apart. | `8f98de6` |
| T429, skipping Just Cause issued a map order | Consume the skip click before processing the next army's input. | `ef829e2` |
| Town forecasts and labels | Explain growth above food capacity, use corrected names on production cards and show Plague and Population Boom forecasts. The underlying rolls are unchanged. | `8e53d40`, `b752860` |
| T447, Shift exposed unseen Nightblades | Use battlefield detection for the roster and movement traces. Verified with the same force concealed and detected. | `6ffa709` |
| Zaldron's curse label closed the card | Either mouse button opens the curse explanation. Closing it returns to the card. | `5ed35e9` |
| Saves and physical damage overlapped | [Gaze and touch feedback](combat.md#gaze-strength-and-the-battle-card) separates resistance from the ordinary hit. In a T457 replay the Great Drake resisted Death Touch and still lost 15 HP to Warrax's shot. | `ee484f4`, `0e4e873` |
| The red spiral folded in on the right | Compared four projections. Separate the front and back of Warp Creature, Shatter and Eldritch Weapon at the turn, with the same timing. | `dbcc376` |
| Easy to miss a rival casting Mastery | The warning waits for acknowledgment. The ending and scorecard identify the winner. A 30-second wait and a replay of the final autosave verified both. | `7d4cd22` |

### Classic behavior left intact

This section records the campaign build. [Tactical Holy Weapon](deviations.md#holy-weapon-in-battle) changed after this run.

- [Holy Weapon cast in battle](combat.md#accuracy-by-spell-source) costs mana and shows an enchantment but grants no accuracy or magical weapon flag. Casting it before the battle works. The distinction is in the [base stats](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/COMBINIT.c#L664-L696) and [combat pass](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/COMBINIT.c#L730-L911).
- [Manual Dispel Evil](combat.md#human-and-automatic-spell-targets) worked against ordinary Shamans on T226. [Cracks Call](combat.md#ground-effects-and-persistent-hazards) could affect a ship. A Slinger's ranged attack could carry [Immolation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L14015-L14056) on T484. Kept these exceptions.
- Food capacity is a component of [growth](economy.md#growth-and-food). At 18,430 people and capacity 12,000, Arairia still had +10 growth on T432. The [classic formula](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L2568-L2612) allows this.
- [Treasure retorts](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Lair.c#L1359-L1384) can grant Divine Power even without the creation prerequisite. Merlin had three Life books anyway. The sixth retort was a valid reward.
- [A stalemate](combat.md#retreat-and-time-limits) lets the defenders hold but does not prevent [collateral losses](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L16189-L16277). Cornberry lost 10,000 people. The subsequent loss of the town was a separate event.
- The [previously approved changes](deviations.md) to tactical Heroism, node summons, crowded destinations and [alchemy](economy.md#treasury-transactions-and-the-alchemy-retort) remain in force. No new house rules were added.

## Spell coverage and follow-up tests

There were **560 logged tactical casts of 46 distinct spells** across both sides, including heroes and units. Merlin himself accounted for 292 casts of 21 spells. The most frequent were Phantom Warriors (55), High Prayer (42), Cracks Call (23), Dispel Evil (22), Star Fires (20) and Fire Elemental (19). The totals count logged casts, including spells a target resisted. Countered attempts can end before a cast is logged.

The [Combat Studio](combat-effects.md) sweep exercised 264 scenes through 39,129 frames. I inspected representative frames for each of the 46 tactical spells in the log. The atlas links all 46 to 117 Studio variants with 491 preview frames. These controlled previews illustrate how the effect looks. The battle logs and saves establish what happened in play. The separate retail spell test exercised 92 casts. Other combinations of spells, immunities, equipment and terrain remain untested.

### Separate Auto tests

After the ending I tested every opening site in memory, including all five Dungeons and eight Mysterious Caves cleared by others. Each test restored the opening site's guards on a fresh copy of the turn 606 world and placed the same wounded party there. Warrax, Roland, four Angels, Chimeras and B’Shan had 941 mana and 109 remaining casting skill. Roland had 7 of 13 HP and one Angel had 2 of 15. Each tactical Auto test started from that position, without carrying over damage or loot from the previous test.

Across the 34 guardian types the party won **82 fights**, lost **one** and entered **ten unguarded sites**. Of the 47 sites without a Merlin receipt in the campaign, 39 were wins and eight were unguarded. At Myrror (42, 26) the original four Sky Drakes and three Phantom Beasts beat the late party. In the campaign the first assault had already killed three Drakes before the successful T505 rematch.

The tests checked encounter removal, paired towers, remaining defenders after defeat and a single treasure offer for the correct location and player after each success. They ran without drawing the battle, intercepted recovered items and stopped before accepting new loot. They contribute **zero** to the campaign battles, rewards and score. Open **Separate Auto test** under a site in the atlas to compare.

### Evidence and reproducibility

- The [recorder audit](../../macos/playtest/merlin_record.py) checked 18,675 input records, 784 captures and 178 requested saves through the score, return to menu and exit. A separate native round-trip check covered 179 checkpoints including an additional reproduction save, 9,262 town records and 82,512 troop records.
- The [publisher](../../macos/playtest/merlin_atlas.py) and [browser checks](../../macos/playtest/check_merlin_atlas.py) cover the private atlas, 57 follow-up captures, the separate Auto logs and three campaign CSVs. Verified at 1512 × 982 and 390 × 844. Evidence commits are `a0609c0`, `7d8894a`, `d2ff8ff` and `f042f95`.
- The full Go suite passed in 76 packages with tests. Vet passed for the engine, libraries and Mac tools. All 18 Python playtest checks passed. The rebuilt HD game, Combat Studio, Map Studio and Cutscene Studio passed strict macOS signature checks. See [the audit method](README.md#reference-and-method) for the DOS edition and [the playtest guide](../../macos/playtest/README.md#verify-the-merlin-expedition) for verification commands.
