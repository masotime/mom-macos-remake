# DOS campaign import

A new game and a load follow different paths. [convert.go](../../game/magic/load/convert.go) builds the native model from a Classic save. Compare the [DOS record layouts](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoX/src/MOM_DAT.h#L1453), [1.31 monthly update](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L730), [events](events.md) and [banishment](conquest.md).

| Lost in conversion | Restored |
| --- | --- |
| Independent towns and roaming armies | [Neutral slot](../../game/magic/load/legacy_world.go) is always DOS index 5. Append that player with the normal raider AI, independently of the wizard count. Retain the global town order for searches and upkeep |
| Heroes first, regular troops last, both unwounded. Movement multiplied by two | [Army import](../../game/magic/load/legacy_units.go) visits the global troop table in slot order and follows hero pointers in both directions. Recover damage after HP bonuses, signed mutation flags, enchantments in bit order, undead status, the two phases of Stasis, ongoing work and remaining half-moves. Completed orders stay spent. The last hit point is protected if a modded unit has lower maximum HP |
| Fifth DOS difficulty mapped to the extra Extreme option | Select Impossible. Restore AI magic strategy timers. An inactive fortress with Spell of Return means banishment, otherwise defeat. Strip trailing padding from names. Open on the fortress or oldest remaining town |
| Event timing, active town/world effects, Astrologer values and Historian line | Restore the prior event turn, active durations, their owners and their targets after towns exist. Restore both advisor measures. DOS contains up to 288 history samples, so leave earlier months blank in the native timeline. Recompute sight and unrest with the full world present |

[Tests](../../game/magic/load/legacy_world_test.go) include synthetic status, timing and difficulty cases. For an optional read-only integration check, set `MOM_DATA` to the local DOS folder and `MOM_TEST_SAVES` to a directory containing test `.GAM` files. Run `go test -count=1 -v ./game/magic/load -run 'TestLegacy|TestRetailSaveConversion'`. The test loads each file, compares the model with the source records and repeats after a native JSON round trip in memory.

Run during this audit on 13 local ReMoM reference saves, including turn zero, large empires and Spell of Return. Some files share the same campaigns. An opening case improved from 5 of 26 towns and 10 of 37 troops to all 26 and 37. The comparison accounts for inactive troop records. It checks live troop counts by type, owner, coordinate, plane, wounds, moves, undead status and Stasis, every town slot, the event clock, inactive fortresses and advisor readings. These are conversion checks. The separate unassisted campaign starts from New Game. The unfinished DOS export utility is outside this path and the tests do not assert byte-for-byte DOS save compatibility.

## Four-turn recovery

The port only offered the eight manual slots. [1.31 keeps a ninth file](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L5253-L5274) for Continue every fourth turn. The [native recovery save](../../game/magic/game/autosave.go) uses `autosave.magic-save` in the same directory as manual campaigns. Continue chooses the newest readable timestamp across both kinds. Hover it to see the kind, name and local save time. Load and Save retain the eight editable slots.

We deliberately wait for movement to refresh and outstanding decisions to finish. The [original writes mid-transition](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/NEXTTURN.c#L985-L988), potentially losing a turn of movement on recovery. A rival's Time Stop delays the write until control returns. New sample saves retain their training marker, keeping them out of recovery and scores. Older saves lack this information. Watch mode cannot post results or save automatically.

Native writes finish the compressed stream, sync and close a private file, then rename it into place. Both [metadata and loading](../../game/magic/serialize/serialize.go) consume the final checksum before accepting the file. [Regression cases](../../game/magic/game/autosave_test.go) include partial writes, damaged compressed blocks, a pending decision, training and observer modes and preservation of manual slots. SC05 exercises the title preview.

## Active Mastery orders from earlier HD saves

Before this audit, HD charged the shrinking Mastery research price to cast the spell. Old native saves have a progress amount but no separate locked price. Loading a near-complete order against the corrected 5,000 base could show progress well over 100% and complete it for free. [Reconstruction](../../game/magic/player/serialize.go) now keeps the old agreed price for that order only. Cancelling and casting anew uses the ordinary rule. A current save's explicit casting price always wins. See [round-trip coverage](../../game/magic/player/casting_save_test.go) and the [startup check](../../macos/coverage/startup.py) that verifies the old Merlin campaign still needs 123 mana after Continue.

## Hero and vault positions

A wizard has [six hero positions](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/ArmyList.c#L623) and [four vault positions](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/ItemScrn.c#L600-L608). The DOS reader allocated the whole 35-hero catalogue for the six active records, leaving 29 phantom entries. It now returns exactly the positions present in the file and skips invalid vault references.

Native saves had another issue. Empty positions vanished, so heroes in positions two and six loaded into positions one and two. Hiring another hero then occupied the wrong vacancy. Keep the compact lists readable by older builds and add optional position lists only for gaps. [Loading](../../game/magic/player/serialize.go) validates the entire list before moving anything. Old saves still load in their recorded order. An earlier gap cannot be inferred once it has been discarded.

[Tests](../../game/magic/player/slot_save_test.go) exercise all 64 hero layouts, all 16 vault layouts, hiring after load and invalid position lists. The [DOS import check](../../game/magic/load/legacy_world_test.go) also compares each position with its original record before and after resaving. All thirteen local files passed.
