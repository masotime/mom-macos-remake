# Campaign map and settlement rules

The previous generator changed the dimensions from 50×50 through 100×100 to 200×150. At Medium each plane was more than four times the intended area, even before considering the number of land tiles. This affected contact, spell range, travel, and the time needed to finish a campaign.

## Terrain and exploration

Sources include the [community's strategy guide notes](https://masterofmagic.fandom.com/wiki/Forum%3AInfos_from_Official_Strategy_Guide), [Encounter Zone](https://masterofmagic.fandom.com/wiki/Encounter_Zone), [land generation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L1793), [node balancing](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L1322), [linked towers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L775), [lairs](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L2501), [resources](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L5676), [roads](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L5447) and [rivers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L4213).

- New campaigns use [two 60×40 planes](../../game/magic/maplib/world.go). The land walks stop just after 360, 480 or 720 unique tiles, before polar caps and special islands. The terrain follows visit count, latitude, and desert and swamp walks. Existing saves reconstruct stored terrain at the saved size. The standalone map editor retains its independent cellular maps.
- Place 16 Arcanus and 14 Myrror nodes with 5–10 and 10–20 aura tiles respectively. DOS checks Arcanus land even on Myrror, forbids overlapping aura coordinates across planes, and rolls the realm independently of terrain. Above nine or four Sorcery nodes respectively, it converts random blues to fill the other colors to six or three where needed. Both planes share six tower locations. Add 25 strong and 32 weak lairs across both planes. This gives 93 distinct encounters and 99 entrances.
- [Map features](../../game/magic/maplib/world_features.go) follow settlement. Sample deposits by plane, include terrain conversions and skip occupied sites. Short direct routes between neutral towns require dry land all the way. Roads on Myrror are enchanted. Attempt ten rivers per plane. Reject out-of-bounds terrain edits instead of indexing outside a map.
- The generator targets the original rules and distributions. It uses Go randomness, HD terrain adjacency and safe map bounds. It does not recreate DOS memory errors, each tile variant, or a matching seed. River mouths use the HD shoreline renderer. A sector that cannot accommodate a node expands its search after 2,000 attempts.

## Settlements

Compare [capitals](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L905) and [neutral towns](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L4949) with [settlement logic](../../game/magic/settlements.go) and [New Game](../../game/magic/main.go).

- The previous capital picker only considered continents larger than 100 tiles and preferred the best of ten samples. Use pre-resource food capacity and spacing for all wizards. Start at 15 tiles between capitals and relax toward ten. Draw uniformly from eligible locations for each wizard. This retains already placed capitals when relaxing the distance. On a crowded map with no qualifying site the fallback maximizes separation.
- Start with 4,000 residents, three assigned farmers, Smithy, Barracks, Builders Hall, fortress and summoning circle. Remove the radius-three exploration bonus. The separate developer valley still exists. It is excluded from campaign verification.
- Ten undefended neutral settlements previously appeared on every enabled map. Each plane now makes up to 1,000 attempts for 15 towns, respecting towns, sites and fortresses. Continental race preference applies on three rolls out of four. Population depends on difficulty, with a larger settlement chance above Average. Grant the corresponding chain of buildings subject to race and prerequisites. Each four residents (thousands) give one melee and one ranged guard or another melee guard. Dark Elves lack the first group. Smaller towns may legitimately be undefended.

## Verification

Run `go test ./game/magic ./game/magic/maplib -run 'TestSettlementGeneration|TestWorldBudgets|TestCityPlacementAcrossMapEdge' -count=100` with `MOM_DATA` set. The settlement run used the local building, terrain, spell and city-name readers. All 300 four-wizard starts passed with at least ten tiles of separation. The independent world test made another 300 world pairs, checking dimensions, aura exclusivity, entrances, matching towers and legal deposits.

| Land size | Starts | Mean neutral towns | Mean defending units |
| --- | ---: | ---: | ---: |
| Small | 100 | 6.89 | 9.58 |
| Medium | 100 | 12.66 | 17.48 |
| Large | 100 | 24.75 | 34.84 |

These counts describe a randomized test run with four Arcanus capitals. They are not fixed quotas.
