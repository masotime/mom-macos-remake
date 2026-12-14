# Wizard creation and spellbooks in Classic 1.31

[Audit index](README.md) · [Ten-book tests and previous investigation](../../macos/opening/spellbooks.md)

## Picks

Compared all 14 [stock profiles](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NewGame.c#L479-L495) and the [prerequisite matrix](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NewGame.c#L678-L721) with [the wiki](https://masterofmagic.fandom.com/wiki/Retort) and the game. The book totals, realm choices, costs and dependencies already matched. Keep Lo Pan's 5 Sorcery + 5 Chaos + Channeler, a stock-only exception worth 12 points.

A custom wizard has 11 picks, cannot combine Life and Death, and gets up to **six retorts**. The previous UI and preset validation let the player take seven. The selector now enforces the limit, explains it, releases the slot on deselection, and rechecks prerequisites when a book is removed. An out-of-bounds preset is rejected without modifying its file. The selection handler also resets stale spells when switching wizards. [Tests](../../game/magic/setup/rules_test.go) check all costs and minimum book allocations and then remove each required book in turn.

| Retort | Picks | Required books at creation |
| --- | ---: | --- |
| Alchemy | 1 | None |
| Warlord | 2 | None |
| Channeler | 2 | None |
| Archmage | 1 | 4 in any one realm |
| Artificer | 1 | None |
| Conjurer | 1 | None |
| Sage Master | 1 | 1 each in two realms |
| Myrran | 3 | None |
| Divine Power | 2 | 4 Life |
| Infernal Power | 2 | 4 Death |
| Famous | 2 | None |
| Runemaster | 1 | 2 each in three realms |
| Charismatic | 1 | None |
| Nature Mastery | 1 | 4 Nature |
| Sorcery Mastery | 1 | 4 Sorcery |
| Chaos Mastery | 1 | 4 Chaos |
| Mana Focusing | 1 | 4 in any one realm |
| Node Mastery | 1 | 1 each in Nature, Sorcery and Chaos |

## Research and casting

- **Starting spells.** A realm with 0 or 1 book gives no chosen spells. With 2–10 books choose one fewer common than books. With 11, all commons are known and the wizard chooses two uncommons and a rare. Ten still grants eventual access to all 40 spells. See [initial and treasure rank logic](../../game/magic/spellbook/research.go), [preset round trips](../../game/magic/setup/presets_test.go) and [live-library tests](../../game/magic/game/research_test.go). Both Magic Spirit and Spell of Return are automatic. Starting Artificer also grants both item spells.
- **Drawing the eight offers.** Previously the engine gave each realm an equal lottery ticket and allowed Mastery in the ordinary pool. [1.31 draws uniformly from eligible individual spells](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells128.c#L107-L201). Rebuild that set after each draw from the lowest still-hidden rarity of each realm. The Arcane groups are 3/5/4 in file order. The final two entries are Mastery and Return. Counting Return at the beginning had shifted all three boundaries.
- **Trading and treasure.** The old implementation allowed any trade and checked only the presence of a realm for loot. Apply [1/1/2/3 books](https://masterofmagic.fandom.com/wiki/Spellbook) for Common through Very Rare. Allow ordinary Arcane spells without books. Exclude Mastery and Return. A trade or tribute now goes through the same learning path as research, updates the player's library and replaces any consumed offer.
- **Costs.** [Casting_Cost](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L1300-L1431) subtracts a truncated discount. HD formerly truncated the price, sometimes losing a whole point. For example, 45% off 250 costs 138. Evil Omens increases fixed Life and Nature prices before the overland multiplier. The variable-power screen uses the undiscounted amount plus extra, without that surcharge, as in [SPLMASTR.c](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/SPLMASTR.c#L608).
- **Bonuses.** Add 10 percentage points for each realm book above seven, 15 for matching realm mastery, 25 for Arcane with Runemaster and 25 for eligible summoning with Conjurer. Apply the sum once to the price and to [research income](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L1048-L1130). Sage Master adds 25 to research only. Artificer adds 50 to the item casting discount only. The [Conjurer](https://masterofmagic.fandom.com/wiki/Conjurer) check used the visible book chapter, incorrectly discounting Incarnation, Animate Dead and the two hero summons. The data type now decides. [Bonus tests](../../game/magic/spellbook/bonus_test.go) check ranks 0–13 in all five realms and classifications in the installed catalog.
- **Spell of Mastery.** The engine had reversed the role of the discounted price. [Research](https://masterofmagic.fandom.com/wiki/Spell_of_Mastery) starts at 60,000 or 57,000 with an eleven-book start and drops by half the research cost of each newly learned spell. Starting spells give no additional reduction. Mastery becomes available when no other spell can fill a vacant slot. The [5,000 base cast](../../game/magic/player/mastery_test.go) costs 3,750 with Runemaster. Existing saves retain progress and restore the correct personal research price without changing the common catalog. DOS imports now use the stored investment and eight research choices.
