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

## Power and upkeep

- **Conjurer and Channeler.** The engine charged full mana upkeep for both. First apply the undead surcharge to a fantastic creature, then remove one mana per four from each creature with Conjurer. Include Torin. Add unit enchantments, city spells (including spells cast on other owners' cities) and global enchantments. Channeler halves that combined bill, rounded down once. The [empire breakdown](../../game/magic/cityview/empire.go) shows the discounted creature costs and the separate Channeler credit. Time Stop has its own 200 charge. See [upkeep order](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L543-L630), [Conjurer](https://masterofmagic.fandom.com/wiki/Conjurer) and the [ledger tests](../../game/magic/cityview/empire_test.go).
- **Mana Focusing and Archmage.** New allocations are 33% mana, 34% research and 33% skill. [Round the mana and skill portions first](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L923-L1044). Give the remainder to research, include buildings and sages, then clamp research at zero. Mana Focusing adds a truncated quarter of whole mana. Archmage adds a truncated half to skill investment. The magic screen had displayed an unmodified mana value. It now uses the same methods as the turn calculation. Preserve the HD sliders' finer ratios in existing saves. [Tests](../../game/magic/player/power_test.go) check all integer allocation triples through power 100.
- **Skill.** Archmage gives ten points even with no investment. Only heroes in the fortress help overland casting, each contributing half their skill rounded down. Previously one stack contributed all its casters and halves could carry between units. Cruel Unminding rolled a flat range of points and could strip Archmage or drop skill to zero. It now rolls a whole percentage from 1 through 10, removes at least one level subject to the floor, and resets progress to the new threshold. Confirmed the loop direction and minimum investment of one in local WIZARDS.EXE at file offsets 0xA4025–0xA40C6. See [skill mechanics](https://masterofmagic.fandom.com/wiki/Spell_Casting_Skill) and [fortress calculation](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L3724-L3751).
- **Node Mastery and the three realm masteries.** [Node income](https://masterofmagic.fandom.com/wiki/Power) formerly pooled fractions across nodes. Truncate per node after world strength, truncate again after opposing conjunctions, then double for each applicable mastery. A seven-square Nature node on Weak under a Chaos conjunction with both masteries gives 4. Warped nodes always contribute −5. Restore inclusive [5–10 and 10–20 aura ranges](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L2040-L2100). See [tests](../../game/magic/game/power_test.go).
- **Divine and Infernal Power.** Multiply total religious power by 1.5 once, then double it for Dark Rituals, truncate and apply moon events. An adverse moon deducts half rounded down. A favorable moon adds the whole subtotal. The earlier code folded moons into the multiplier too early. Actual 1.31 religious income continues under Evil Presence even when unrest relief stops. Local WIZARDS.EXE 0xC0ACC–0xC0EE5 confirms the [wiki guild figures](https://masterofmagic.fandom.com/wiki/Power#Buildings) despite conflicting lines in the reconstruction. Alchemists' Guild gives +3, Wizards' Guild costs 3, Animists' Guild contributes zero. Power minerals apply Dwarf doubling, Miners' Guild and sharing per square. Suppress power for outposts, neutral cities and Mana Short. [City cases](../../game/magic/city/power_test.go) include both moons, Dark Rituals and odd deposits.
