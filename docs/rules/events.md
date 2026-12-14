# Wizard ratings and random events

## Astrologer and Historian

[Record_History and its helpers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L3416) feed [diplomacy](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/DIPLOMAC.c#L3165), [event selection](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/EVENTS.c#L1702) and both advisors. [astrologer.go](../../game/magic/game/astrologer.go) replaces sums of combat stats, mana reserves and research prices.

| Reading | Measurement before comparison |
| --- | --- |
| Army | (individual wages before fame + twice unit mana including unit enchantments) / 5 |
| Magic | power base less 10, minimum zero. Mana Short and Return suppress the base. Time Stop still records it |
| Research | add the 1-based position of each known spell within its realm, divide the total by 8 |
| History | add all three raw ratings to whole thousands of population divided by 10, then divide the sum by 7 |

All divisions drop fractions. The first three measures each scale to 200 only if some wizard exceeds it. History scales independently to 160. The event total is the sum of the **scaled** three bars. Count every wizard even if no contact has been made. Ignore neutrals. See the six 40-slot passes including Arcane, then division by eight at WIZARDS.EXE file offsets 0xC2238–0xC226B and population division at 0xC2273–0xC22B5. Ignore unused spell slots.

[Regression coverage](../../game/magic/game/astrologer_test.go) checks power unaffected by the reserve, wages unaffected by fame, spells from different realms, population, independent scaling, defeat and JSON round trips. HD shows the latest 288 months. Native saves keep the entire series and the classic renderer can still plot the full series. Legacy samples lack separate Historian data, so preserve their old plotted values. Existing campaigns need a fresh month for the new ratings.
