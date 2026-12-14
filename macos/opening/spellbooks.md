# Spell access in Classic 1.31 and HD

[Ten books in setup](../../dist/Startup/index.html#ten-books) · [Saved preset](../../dist/Startup/index.html#reuse-ten) · [Older HD preset](../../dist/Startup/index.html#old-ten) · [Sorcery preview](../../dist/Coverage/index.html#frame/F44) · [Changed files](ten-books.tsv)

**Start with ten books in one realm to get all 40 spells in that realm.** You choose nine common spells and can research the remaining 31. The eleventh book changes which spells you know immediately. It gives all ten commons, two uncommon choices and one rare choice.

| Books in one realm at creation | Known on turn one | More to research | Accessible by rarity¹ | Total |
| --- | ---: | ---: | --- | ---: |
| 9 | 8 | 28 | 10 / 10 / 9 / 7 | 36 |
| 10 | 9 | 31 | 10 / 10 / 10 / 10 | 40 |
| 11 | 13 | 27 | 10 / 10 / 10 / 10 | 40 |

¹ Common, Uncommon, Rare and Very Rare. Each realm has its own count. Arcane is separate. For example, [Aster's preview](../../dist/Startup/reuse-ten/captures/all-spells.png) says **43 to research**. That is 31 Nature and 12 Arcane. The other two Arcane spells, Magic Spirit and Spell of Return, are already known. The research offers in play show a subset of the library at a time.

## Finding a book in play

Treasure adds spells to the library already held. With a nine-book start and no other discoveries, the tenth book adds the one remaining Rare and one Very Rare, for 38 accessible spells. Other paths can give a different total. A second book found in play also grants a Very Rare, unlike a two-book start. Each book in a multiple-book award uses the count just before that book. A book in another realm cannot complete a partial library.

## Evidence

The [Classic spellbook table and treasure notes](https://masterofmagic.fandom.com/wiki/Spellbook) agree with a read-only check of the installed GOG Classic DOS files. The following are file offsets in this specific build. The original DOS game was inspected statically. The HD game was run on Metal.

- `README.TXT` identifies version 1.3.1 and describes the starting picks under Spells and Magic.
- `MAGIC.EXE` at `0x4793d` and `0x47a5f` tests whether the starting rank exceeds nine. Both branches then fill ten slots, covering the Rare and Very Rare ranges. Compare the [independent ReMoM reconstruction of setup](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/INITGAME.c#L1674-L1739).
- `WIZARDS.EXE` at `0xa3b19` initializes the separate grant table. Its last row at `0xa3bcd` allows up to two Rare and one Very Rare when nine books are already held. Only available spells can be added. Compare the [reconstructed treasure table](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spells128.c#L1061-L1104).

## HD correction and save compatibility

The [earlier HD preview](../../dist/Startup/previous-ten.png) showed 38 of 40 because setup capped ten starting books at eight Very Rare spells. The [corrected preview](../../dist/Coverage/after/F44.png) shows all spells for the same build. [Research limits and treasure grants](../../game/magic/spellbook/research.go) now use separate rules. [Treasure handling](../../game/magic/game/game.go) awards each book individually. The preview labels a realm **All spells** only when the starting picks and the remaining research together cover its catalogue.

[Preset loading](../../game/magic/setup/presets.go) recognizes nine common picks in the same ten-book realm with all 30 lower-rarity spells and eight or nine Very Rare spells. It fills in the missing Very Rare spells in memory. The file, original picks and ordering of the existing draw are preserved. [Campaign loading](../../game/magic/player/serialize.go) additionally checks that the nine picks precede the automatic Arcane grants. It leaves ambiguous saves and books earned later alone. The next ordinary campaign save records the corrected library.

## Regression checks

- [Catalogue and preset tests](../../game/magic/setup/presets_test.go) cover all five realms at one through eleven books, old preset files and recovery from a campaign. [Rarity tests](../../game/magic/spellbook/research_test.go) use independent expectations.
- [Player and treasure tests](../../game/magic/game/research_test.go) compare starting and found books across save and reload. They check that repairing one or two missing spells preserves the active research project, progress, existing candidates and learned spells. Loading a fully researched older game offers the missing spells only when the wizard started with ten. A separate test takes each offer from the real catalogue until research is exhausted. Ten runs in each of the five realms all ended with the complete 40 spells.
- [Startup checks](../coverage/startup.py) build a ten-book wizard with Archmage, verify the first turn, replay the saved wizard and compare the 40 names against [eleven books](../../dist/Startup/index.html#reuse-eleven). The compatibility check omits Earth Gate and Entangle from a private copy and verifies that [both return](../../dist/Startup/old-ten/captures/very-rare.png) without changing the preset file.

Run the [startup and test commands](README.md) with the stock English data. The [graphics checks](../coverage/README.md) include the separate ten-book Sorcery example in F44.
