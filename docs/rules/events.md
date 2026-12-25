# Wizard ratings and random events

## Astrologer and Historian

[Record_History and its helpers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L3416) feed [diplomacy](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/DIPLOMAC.c#L3165), [event selection](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L1702) and both advisors. [astrologer.go](../../game/magic/game/astrologer.go) replaces sums of combat stats, mana reserves and research prices.

| Reading | Measurement before comparison |
| --- | --- |
| Army | (individual wages before fame + twice unit mana including unit enchantments) / 5 |
| Magic | power collected before events and construction, less 10, minimum zero. Mana Short and Return suppress the base. Time Stop still records it |
| Research | add the 1-based position of each known spell within its realm, divide the total by 8 |
| History | add all three raw ratings to whole thousands of population divided by 10, then divide the sum by 7 |

The [timing comparison](byte-match.md#monthly-ratings) shows why a newly built Shrine contributes next month while a newly learned spell counts this month. Army mana uses the [HD Conjurer rule](deviations.md#conjurer-upkeep).

All divisions drop fractions. The first three measures each scale to 200 only if some wizard exceeds it. History scales independently to 160. The event total is the sum of the **scaled** three bars. Count every wizard even if no contact has been made. Ignore neutrals. See the six 40-slot passes including Arcane, then division by eight at WIZARDS.EXE file offsets 0xC2238–0xC226B and population division at 0xC2273–0xC22B5. Ignore unused spell slots.

[Regression coverage](../../game/magic/game/astrologer_test.go) checks power unaffected by the reserve, wages unaffected by fame, spells from different realms, population, independent scaling, defeat and JSON round trips. HD shows the latest 288 months. Native saves keep the entire series and the classic renderer can still plot the full series. Legacy samples lack separate Historian data, so preserve their old plotted values. Existing campaigns need a fresh month for the new ratings.

## Event selection and consequences

Intro disables new event rolls at campaign start and on reload. Existing timers still run. See [the two entry paths](byte-match.md#intro-difficulty-and-entry-paths).

The [wiki event overview](https://masterofmagic.fandom.com/wiki/Event) explains the delay, the five attempts, the effect of relative strength and the two duration rules. Cross-check [Determine_Event](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L225), [Get_Event_Victim](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L1727), [event processing](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L669), [initialization](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/INITGAME.c#L1877) and the [campaign implementation](../../game/magic/game/event_roll.go).

| Previously | Applied in the campaign |
| --- | --- |
| Pressure accumulated from zero before the first possible roll. Impossible got a further 20% boost | Count from turn 50 or the last success. The first five checks following launch, load or success have zero chance. Multiply by 1/2, 2/3, 3/4, 4/5 or 1 by difficulty. The extra Extreme option also uses 1. Roll against 512 |
| One choice from a filtered set, equally likely wizards | Up to five attempts with replacement in DOS event order. Weight by total rating for harm and 600 less that rating for good. Halve individual weights until the sum is at most 500. A failed fortress check consumes an attempt. Disjunction, both moons and the three elemental conjunctions use the good table |
| A quake or meteor could damage a town and check a *different* wizard’s army | Start at a random slot and scan in founding order for an owned town with racial unrest at most 10%. The shipped executable at 0x615C4–0x61671 returns the matching slot. The [reconstruction](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L1805) returns the advanced index instead. A harmless quake counts silently. Meteor and marriage require turn 150 |
| A new mine or depletion could fire | In 1.31 both rolls always miss. The executable initializes the candidate to −1, then requires 0 to enter the search at 0xC5317–0xC5324, 0xC549E–0xC54AA, 0xC54C6–0xC54D3 and 0xC5645–0xC5651. Keep the two entries in the draw and in the artwork gallery. See [mineral routines](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/WZD_o143.c#L737) |
| Donation paid up to 2,099. Piracy never took the full 50%. Any compatible item could be gifted | Donation pays 105–600 in steps of five. Piracy requires 100, rolls 30 through 50 percent and rounds the amount taken down to a multiple of 10. See [both 1.31 routines](byte-match.md#random-events). Gift uses [major item generation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/ItemMake.c#L2538). 1.31 only opens the item pool for the human. A rival gift still consumes the item |
| Marriage deleted the garrison. Revolt could ignore split forces and spare the summoning city | Marriage transfers guards, resets production and reveals the town. Revolt checks all units, excludes the fortress, heroes and a strictly fantastic majority, transfers ordinary troops, dismisses summoned troops and moves the circle home. Only the previous ruler’s town enchantments end in revolt |
| Plague removed a citizen every month. Both town effects ended more rapidly with age. Disabling events froze them | Check one die of ten below population, from the starting month. Plague cannot take the town below two. The DOS follow-up floor also raises an undersized town to two. Plague and Boom are exclusive on a given town. Beginning at the fifth follow-up, either ends on 1 on a die of 20. A moon, elemental conjunction or Mana Short ends on 1–2, then one additional face per month. Only one of those six may run. Disabling new rolls still ages active effects |
| Some rival notices were hidden and other notices leaked uncontacted towns | [Show_Event_Message](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L1399) checks contact. Native notices distinguish the recipient and suppress rival ending messages. Native saves reconnect town and wizard and discard missing targets |

Run [event tests](../../game/magic/game/event_roll_test.go) with `go test ./game/magic/game -run TestEvent`. These use scripted rolls in tests only. They exercise the five draws, relative weights and thresholds, contact, transfer and revolt, simultaneous events, changed settings, missing targets and native JSON reconstruction.
