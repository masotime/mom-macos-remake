# Campaign map and settlement rules

The previous generator changed the dimensions from 50×50 through 100×100 to 200×150. At Medium each plane was more than four times the intended area, even before considering the number of land tiles. This affected contact, spell range, travel, and the time needed to finish a campaign.

## Terrain and exploration

Sources include the [community's strategy guide notes](https://masterofmagic.fandom.com/wiki/Forum%3AInfos_from_Official_Strategy_Guide), [Encounter Zone](https://masterofmagic.fandom.com/wiki/Encounter_Zone), [land generation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L1793), [node balancing](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L1322), [linked towers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L775), [lairs](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L2501), [resources](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L5676), [roads](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L5447) and [rivers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L4213).

- New campaigns use [two 60×40 planes](../../game/magic/maplib/world.go). The land walks stop just after 360, 480 or 720 unique tiles, before polar caps and special islands. The [terrain passes](byte-match.md#relief-and-climate-on-both-planes) follow visit count, latitude, and desert and swamp walks on both planes in the original order. Existing saves reconstruct stored terrain at the saved size. The standalone map editor retains its independent cellular maps.
- Place [16 Arcanus and 14 Myrror nodes](byte-match.md#node-auras-towers-and-island-shores) with 5–10 and 10–20 aura tiles respectively. DOS checks Arcanus land even on Myrror, forbids overlapping aura coordinates across planes, and rolls the realm independently of terrain. Above nine or four Sorcery nodes respectively, it converts random blues to fill the other colors to six or three where needed. Both planes share six tower locations. Add [25 strong and 32 weak lairs](byte-match.md#matching-whole-encounter-lists) across both planes. This gives 93 distinct encounters and 99 entrances.
- [Map features](../../game/magic/maplib/world_features.go) follow settlement. Sample deposits by plane, include terrain conversions and skip occupied sites. Short direct routes between neutral towns require dry land all the way. Roads on Myrror are enchanted. Attempt ten rivers per plane. Reject out-of-bounds terrain edits instead of indexing outside a map.
- The generator targets the original rules and distributions. It uses Go randomness, HD terrain adjacency and safe map bounds. It does not recreate DOS memory errors, each tile variant, or a matching seed. River mouths use the HD shoreline renderer. A sector that cannot accommodate a node expands its search after 2,000 attempts.

[Dual-source audit](byte-match.md#scouting-gates-and-the-generated-world) covers deposits, river mouths and neutral defenders. Only fresh generation rolls these features. An old map keeps the original river path and resource squares, including river mouths beside a shore variant that would now block them.

## Settlements

Compare [capitals](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L905) and [neutral towns](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L4949) with [settlement logic](../../game/magic/settlements.go) and [New Game](../../game/magic/main.go).

- The previous capital picker only considered continents larger than 100 tiles and preferred the best of ten samples. Use pre-resource food capacity and spacing for all wizards. Start at 15 tiles between capitals and relax toward ten. Draw uniformly from eligible locations for each wizard. This retains already placed capitals when relaxing the distance. On a crowded map with no qualifying site the fallback maximizes separation.
- Start with 4,000 residents, three assigned farmers, Smithy, Barracks, Builders Hall, fortress and summoning circle. Remove the radius-three exploration bonus. The separate developer valley still exists. It is excluded from campaign verification.
- Ten undefended neutral settlements previously appeared on every enabled map. Each plane now makes up to 1,000 attempts for 15 towns, respecting towns, sites and fortresses. A [local race roll](byte-match.md#neutral-homelands-and-road-direction) is superseded by the continent's preference three times in four. Roads start at the older town. Population depends on difficulty, with a larger settlement chance above Average. Grant the corresponding chain of buildings subject to race and prerequisites. Every 4,000 residents add a melee defender and a ranged defender. Towns without ranged troops get a second melee defender. Dark Elves only get the ranged group. Smaller towns may legitimately be undefended.

## Map Studio campaigns

The [HD editor](../../macos/studios/README.md#map-studio) uses the same two-plane generator as New Game. It finishes rivers and deposits before the first edit so the player can see them. The [layout](../../game/magic/maplib/layout.go) stores resolved terrain variants, deposits, encounter types and strengths, node zones and optional starting points. A [new campaign](../../game/magic/main.go) rebuilds both planes from that snapshot, rolls fresh defenders and loot, links towers and runs settlement and road placement. It skips the second pass over rivers and deposits.

Each plane has a separate pool of starting markers. Human and AI wizards draw without replacement on their home plane. A marker overrides the usual spacing and food preferences. All capitals and neutral towns exclude deposits, encounters, nodes, water and the outer map margin. The usual capital picker covers any remaining wizards. If a roster exceeds the available sites on either plane, setup explains which plane needs more land before placing any capitals.

Run `python3 macos/with_go_cache.py go test -mod=readonly ./game/magic ./game/magic/setup ./game/magic/maplib ./game/magic/studio -run 'Test(Map|CampaignMap)'` from the repository root with `MOM_DATA` set. The [campaign tests](../../game/magic/map_campaign_test.go) include a five-wizard roster, zero, one and five markers per plane, a crowded island and save restoration after replacing the original map.

## Verification

Run `go test ./game/magic ./game/magic/maplib -run 'TestSettlementGeneration|TestWorldBudgets|TestCityPlacementAcrossMapEdge' -count=100` with `MOM_DATA` set. The settlement run used the local building, terrain, spell and city-name readers. All 300 four-wizard starts passed with at least ten tiles of separation. The independent world test made another 300 world pairs, checking dimensions, aura exclusivity, entrances, matching towers and legal deposits.

| Land size | Starts | Mean neutral towns | Mean defending units |
| --- | ---: | ---: | ---: |
| Small | 100 | 6.89 | 9.58 |
| Medium | 100 | 12.66 | 17.48 |
| Large | 100 | 24.75 | 34.84 |

These counts describe a randomized test run with four Arcanus capitals. They are not fixed quotas.

## January 1400

[Setup reserves](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/INITGAME.c#L229), [starting magic](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/INITGAME.c#L868), [initial exploration](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L6080), [scouting](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Explore.c#L346) and [Oracle construction](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L2488) give separate rules for the opening position and the next monthly settlement.

- Previously each wizard started at zero, then earned income, experience, production and growth immediately and could even get an offer. [New Game](../../game/magic/main.go) now gives the human **125 / 100 / 75 / 50 / 25** gold from Intro through Impossible. The remake's extra Extreme setting uses 25. All rival wizards get 150. Mana starts at zero. Skill is ready immediately. [Turn processing](../../game/magic/game/game.go) defers the first monthly settlement until all participants have had a turn.
- The starting view omitted the distinction between the 21 explored squares and all 25 squares within sight. Only the central nine and twelve edge squares are exposed. Fog here operates on whole tiles. The twelve partial DOS fringe tiles count as explored, as in [the DOS exploration check](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Explore.c#L649). There is no extra ring of uncovered terrain.
- [Visibility](../../game/magic/player/player.go) now lets walls watch known territory at radius three and ground patrols watch one extra tile. Flying and Wind Walking have a minimum sight of two. Oracle construction [explores radius six for a human](byte-match.md#which-towns-a-rival-knows), then watches radius four even with Nature's Eye, which normally reveals and watches radius five.
- [Settlement tests](../../game/magic/settlements_test.go) now actually enter turn zero for all four players. They check gold, mana, casting skill, stack readiness, zero experience, 4,000 population and both fog maps, then verify patrol, walls and Wind Walking.
