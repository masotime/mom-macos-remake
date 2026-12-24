# Unit cards, travel and discovery

14 December 2026 · macOS · Metal · 2560 × 1440

[Controls](../../macos/coverage/gameplay.md) · [Local images and movies](../../dist/Previews/Field-notes/index.html) · [Earlier campaign](campaign.md)

This was a short check on a private copy of the campaign at displayed turn 91. Each branch started from the same file. The optional local gallery has ten full-size stills and two movies with the game’s music. Its files stay under `dist/`. The game uses the installed Classic archives for the music.

The [15 December animation update](../../macos/studios/README.md) supersedes the staging and timing in rows 8–11. Use Cutscene Studio for the current animations and Combat Studio for the units in rows 12–13.

## What changed

| Note | Player-visible behavior | Where to look |
| --- | --- | --- |
| 1 | Unit cards show surviving figures and a count such as **1/6 alive**. HP is the total for the company. A hydra keeps one body and reports its heads. | [Formation and inspection](../../game/magic/unitview/hd_figure.go), [header](../../game/magic/unitview/hd_stats.go), [combat card](../../game/magic/combat/unit-view.go) · `ad57a94` |
| 2 | Left-click a stat, rank, ability or enchantment for help. Right-click still works. A separate **Remove** button asks before cancelling a spell. The resource strip still opens the empire reports with a left-click. | [Rows](../../game/magic/unitview/hd_abilities.go), [production](../../game/magic/cityview/hd_build_unit.go), [HUD](../../game/magic/game/hd_hud.go) · `ad57a94` |
| 3 | Damage bars and counts go from bright red through yellow to green as HP returns. The remaining fill stays visible at 1 HP. | [Shared scale](../../game/magic/skin/controls.go), [battle HUD](../../game/magic/combat/hd_hud.go) · `ad57a94` |
| 4 | Editing a slot name and leaving with **OK** or **Esc** prompts for **Save**, **Discard** or **Cancel**. Each changed slot gets its own decision. The title-screen load list stays read-only. | [Save menu](../../game/magic/gamemenu/menu.go), [dialog](../../game/magic/ui/hd_decision.go) · `6aaa6d1` |
| 5 | Travel fitting this turn needs no route confirmation, even over several tiles. One step queued for a later turn still prompts. Separate encounter choices still appear. | [Order and travel estimate](../../game/magic/game/move_order.go) · `6aaa6d1` |
| 6 | Esc on the clear overhead map opens **Game**. An open dialog gets the key first. | [HUD key handling](../../game/magic/game/game.go), [modal dispatch](../../game/magic/ui/ui.go) · `6aaa6d1` |
| 7 | The help text explains immunity rolls, their exceptions, attack effects and numeric bonuses. Guardian Wind shares the Missile Immunity explanation. | [Rules](../../game/magic/unitview/hd_ability_rules.go), [help lookup](../../game/magic/unitview/hd_help.go), [defense dice](../../game/magic/combat/attacks.go) · `ad57a94` |
| 8 | The wizard’s casting pose and familiar appear by the book. The spell’s realm colors the light and its rarity changes the particle effect. The spell’s emblem rises through the swirl. | [Study](../../game/magic/game/hd_laboratory.go), [casting art](../../game/magic/skin/casting.go), [familiar choice](../../game/magic/setup/new-wizard.go) · `1fd8634` |
| 9 | Founding plays a fanfare, brings in the settlers, builds homes and raises the player’s banner before naming. Skipping leaves the name editable. Returning to an outpost opens inspection directly. | [Arrival](../../game/magic/game/hd_founding.go), [dwellings](../../game/magic/cityview/hd.go), [music](../../game/magic/music/music.go) · `07683d8` |
| 10 | A double helix reveals the new entry on its real spellbook page for two seconds. With more spells to study, the page turns straight to the research choices. | [Turn event](../../game/magic/game/turn.go), [inscription and page](../../game/magic/spellbook/hd_inscription.go) · `1fd8634` |
| 11 | A treasure spell gets the same reveal and returns to play without a research prompt. The last spell in a research pool also avoids an empty picker. | [ApplyTreasure and ResearchNewSpell](../../game/magic/game/game.go), [learning](../../game/magic/game/learn-spell.go) · `1fd8634` |
| 12 | Both spirits float beneath white shrouds. The Guardian is larger and rounder, with a gold chain and a colored clasp. | [Blender recipe](../../macos/art/figure/spirits.py), [Guardian](../../macos/art/figure/scenes/guardian.blend), [Magic Spirit](../../macos/art/figure/scenes/magicspirit.blend), [portraits](../../game/magic/skin/unit.go) · `5df3e95` |
| 13 | Adjacent shooting remains legal. The Ranged stat explains when the engine chooses melee. Combat resolution is unchanged. | [Attack selection](../../game/magic/combat/model.go), [stat help](../../game/magic/unitview/hd_stats.go) |

## What the rules mean

[Physical Damage](https://masterofmagic.fandom.com/wiki/Physical_Damage) describes the special defense pool for missiles. In this engine, Missile Immunity sets defense to 50 dice against arrows and sling stones. A hit can still get through. Boulders and magical projectiles use different checks. When both protections apply, the engine checks Weapon Immunity first. For the broader comparison see the [combat audit](combat.md).

The [Ranged Attack rules](https://masterofmagic.fandom.com/wiki/Ranged_Attack) permit point-blank shots. With melee available, the engine prefers melee when the shot strength is at most half the melee strength or the target has matching missile or magical immunity. The half-strength comparison chooses the attack type. It does not reduce melee power.

The 1.31 reference uses separate [wizard, familiar and spellbook graphics](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spellbook.c#L2181-L2517). The HD scene layers 14 painted casting poses, five familiars and moving light and particles. The highest book count determines the familiar. Ties follow the [realm scan](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/INITGAME.c#L478-L503) in Nature, Sorcery, Chaos, Life, Death order. The HD book uses 120 updates for the reveal and 34 for the page turn at 60 updates per second.

The [outpost routine](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Outpost.c#L130-L166) starts the music before naming. [Cue numbers](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoX/src/SOUND.h#L131-L198) are 107 for an outpost and 40 for a spell. Each plays once while the scene and its decision are open. Closing restores the previous music context.

## What was exercised

The native checks used the actual update, input and drawing code with scripted actions and a temporary home directory. They did not advance a campaign to another turn.

- **Temple.** The two Longbowmen had spent their movement. Taki could still enter the Fallen Temple. The defenders were three Angels and three Guardian Spirits. After their opening moves, I inspected a Guardian, left-clicked **Resistance to all +1**, closed help and returned to battle. The check ended before a battle result.
- **Movement.** A two-tile trip showed one tile today and one next turn. Cancelling kept the group together. A separate immediate step moved Taki alone and survived a save and reload with movement spent. On a test copy with a road across the same two tiles, both steps completed without a prompt.
- **Cards and menus.** The original Longbowmen had 12 HP and six figures. An isolated damage test reduced the same unit to 1 HP and one visible figure. I opened rank, ability, stat and empire reports, and checked Missile Immunity on Magicians. The save test used a temporary slot, verified the stored names after saving and renaming, then discarded a later edit. The six original campaign files matched their starting checksums.
- **Research and treasure.** A test grant of Lightning Bolt outside the wizard’s research pool left Holy Weapon at 23 research points. A separate check moved Holy Weapon to one point from completion and ran the normal research update. After the page turn, choosing Bless started it at zero. The tests also cover the last available spell and computer players.
- **Founding.** Founding removed one High Elf settler, created one outpost with 300 residents and left the name editable. A repeated visit skipped the ceremony. Separate renders checked house types and Myrror. The recordings use audio sampled from the running game’s synthesizer before volume control, with a short fade at each clip’s end.

## Repeat the checks

Set `MOM_DATA` as in the [build instructions](../../README.md). The following tests need no private save.

```sh
python3 macos/with_go_cache.py go test -mod=readonly -count=1 \
  ./game/magic/...
```

For visual checks, point `MOM_TEST_CAMPAIGN` at a disposable copy of an HD campaign with a fortress. Use a fresh output directory.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py python3 macos/coverage/render.py \
  --load "$MOM_TEST_CAMPAIGN" --out "$out" cards retry study notices
```

The four groups captured 51 frames at 1440p with no legacy bitmap draws in the trace. The checked-in probes cover [cards](../../macos/coverage/probe_cards.go.txt), [save failures and edits](../../macos/coverage/probe_menu.go.txt), [automatic research and reward paging](../../macos/coverage/probe_study.go.txt) and [founding versus inspection](../../macos/coverage/probe_notices.go.txt). Replaying the particular encounter and movement examples requires the corresponding local position. Keep generated screenshots, recordings, game data and campaigns outside Git.

## Reading ranks and rarity

- [Medals](../../game/magic/skin/ratings.go) follow the [1.31 combat inspection code](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L7789-L7814). Rank zero has no medals. Count one to three silver medals for ranks 1–3, gold for 4–6, then red for 7–8. On a regular unit, Elite has three silver, Ultra Elite one gold, and Champion two gold. The [unit card](../../game/magic/unitview/hd_abilities.go) also spells out the number next to XP. The same effective level drives the sidebar, garrisons, army list, recruitment preview, combat and hero promotions. This includes Heroism, Warlord and Crusade.
- [Spellbook](../../game/magic/spellbook/hd.go) entries show one green gem for Common, two blue for Uncommon, three violet for Rare, and four amber for Very Rare. Research choices and [right-click help](../../game/magic/ui/hd_help.go) include the words. Unrevealed rows still conceal their contents. The catalog check in [TestCastingTopics](../../game/magic/spellbook/hd_help_test.go) verifies the help identity and rarity for all 214 spells when the local archives are available.
- Run the existing Metal probes with `python3 macos/with_go_cache.py python3 macos/coverage/render.py study cards --out <fresh-directory>`. See MS03 and MS06 for choosing research and inspecting it, MS18 for casting, MS20 for spell help, and D02, D06 and D08 for ranks on company and hero cards.

## Giving combat orders

Right-click a ready ally to select it, then right-click the same ally to inspect it. [Selection](../../game/magic/combat/selection.go) switches directly in a local battle, preserving partial moves and clearing stale paths. Peers continue to exchange the same Next events. A visible enemy or unavailable ally goes straight to inspection. Both the hover panel and the card indicate a spent turn. The game reserves grayscale for Black Sleep.

The [1.31 selection of outline colors](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L7176-L7344) and [description of unit enchantments](https://masterofmagic.fandom.com/wiki/Unit_Enchantment) explain the realm glow. The [HD renderer](../../game/magic/unitview/hd_contour.go) uses that priority, with warm orange for friendly Chaos and an additional faster crimson pulse for a curse. With both present, look at the inner edge and foot ring for the friendly effect. Invisible figures stay translucent when revealed and lose their outlines. Hidden enemy figures cannot be inspected by right-clicking an apparently empty tile.

Run `TestRightClickOrders` and `TestCombatOutline` in the combat and unitview packages. To spot-check in a battle, move part of a tile allowance, switch allies and use Done on the second unit. Verify the first still has its balance and the spent ally's card says “Done this turn”.

## Town purchases, stack travel and combat effects

- Hover a [garrison portrait](../../game/magic/cityview/hd_panel.go) to see its name beside **Units**. A gold outline marks the slot. **On patrol** and **Stasis** explain dimmed guards, including in friendly outpost tooltips. The [garrison check](../../macos/coverage/README.md#towns-books-summons-and-conquest) covers both rows, clearing the hover, opening the unit card and selecting the stack without cancelling patrol.
- **Buy** shows cost, available gold, and the remainder or shortfall. [TestRushQuote](../../game/magic/cityview/hd_build_test.go) covers exact funds and an insufficient balance. See [travel and terrain](movement.md#seeing-the-active-movement-bonus) for the immediate stack bonus, how the moving group is chosen and mineral outlines.
- See [combat effects](combat-effects.md) for the 1.31 references, lasting outlines, spell and attack effects, and regression commands. The [Combat Studio controls](../../macos/studios/README.md#combat-effects) let you compare outcomes directly without revisiting a dungeon.
