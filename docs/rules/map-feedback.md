# Map spells, scouting and audiovisual checks

These checks use the English Classic 1.31 installation and the [pinned reconstruction](README.md#reference-and-method). The changes affect presentation and targeting. Original archives stay local.

## Awareness

[Cast_Awareness](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Outpost.c#L789-L811) marks existing city squares explored with range one. [Founding](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Outpost.c#L160-L175) repeats it for new towns. [Map drawing](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr_Maps.c#L1387-L1491) uses the current owner's banner or neutral colors on explored towns. [Scouting](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Explore.c#L259-L330) is separate. This confirms banner visibility. Spelling out the name is an HD convenience.

The [town panel](../../game/magic/cityview/hd_scout.go), [pointer summary and Surveyor](../../game/magic/game/hd_surveyor.go) now identify the current ruler under Awareness, including after capture. Previously the label depended on a nearby scout. Turning off Awareness leaves the explored terrain, and the name again requires local sight. No new army vision, outpost growth data or diplomatic contact comes from inspecting the UI. Check `TestHoverCityOwner`, `TestAwarenessBannerDoesNotGrantScouting` and `TestSettlementOrders`.

## Detect Magic

Rival [unit, hero, champion and item arrivals](../../game/magic/game/game.go) now play the same 0–400 sequence as a personal summon. They used to skip to tick 300. Reporting still requires Detect Magic, contact and Enemy Spells. The visitor starts below the circle, the caster raises a hand, and the report waits for acknowledgement. No rival coordinates or private item or hero details are added. The [Studio](../../macos/studios/README.md#summoning) can preview this full report or jump to the release for development. Check `TestSummoningControls` and `TestReportHold`.

## Idle music

The previous campaign could stop a newly loaded campaign's score because they share one music player. [Campaign handoff](../../game/magic/main.go) now starts background music after the previous campaign releases it. A second reproducible gap came from holding a one-time prompt past the end of its fanfare. [Music.Update](../../game/magic/music/queue.go) watches the audio timeline, lets the last notes decay, then resumes the underlying track once. The prompt can still be acknowledged or skipped at any time. Dismissing a finished prompt leaves the resumed track alone.

Checked with a muted background instance of the Mac app using a disposable copy of the turn-zero campaign. The player clock advanced through two complete loops after reload. A held summoning cue resumed the score after about 29 seconds, and a held discovery cue after about 21 seconds. Also checked early dismissal and all six overland tracks through 15 minutes each of offline synthesis. See [queue regressions](../../game/magic/music/queue_test.go). These checks do not identify the exact cause of a past pause or simulate a sleeping Mac.

## Earth Lore and Enchant Road

[Earth Lore](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells130.c#L559-L660) explores the classic [12 by 10 viewport](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoX/src/MOM_DEF.h#L301-L306). The remaster keeps its existing approximation of the [partly visible fringe](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr_Maps.c#L1503-L1596) with whole cells, giving 14 by 12. It explores terrain without granting sight of armies. [Enchant Road](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells130.c#L1932-L1978) reaches two tiles each way, giving 5 by 5. The HD target follows the pointer and requires an [explored center for roads](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/SCastScr.c#L966-L995).

The [preview](../../game/magic/game/hd_spell_area.go) and [cast](../../game/magic/game/terrain_magic.go) share one rectangle. At the poles Earth Lore shifts to fit the map and roads clip. Across the east–west seam the highlighted area stays together. Right-click pans. Left-click casts immediately unless the target is invalid or would certainly do nothing. Unknown tiles never disclose road locations or affect the count of known roads. Checked both spells by moving the pointer then clicking off center on an isolated campaign, plus the [zoom, fog and boundary tests](../../game/magic/game/terrain_magic_test.go). The QB04 graphics probe now places its pointer over the map. The graphics audit tags cinema textures at file selection so the same probes build with the native movie decoder.
