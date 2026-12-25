# Intentional changes to 1.31 gameplay

This log records deliberate rule changes from the December 17 playtest onward. Keep presentation changes and repairs that restore the DOS rule in their own feature notes. See the [audit](README.md) for the baseline, pinned sources and earlier comparisons.

## Heroism in battle

The [original tactical calculation](wizards.md#warlord-crusade-and-heroism) raised the final rank to at least three after applying promotions. That lost one or both promotions for inexperienced units.

Both HD casts set the experience used for rank calculation to at least 120 before Warlord and Crusade. The resulting minimum troop ranks are Elite, Ultra Elite and Champion for zero, one and two bonuses. Heroes use Commander, Champion and Lord. Higher earned ranks stay intact. A tactical cast expires with the battle or when dispelled and leaves earned experience unchanged.

The [rank inputs](../../game/magic/units/overworld.go) also supply [hero ranks](../../game/magic/hero/hero.go). The [combat rank tests](../../game/magic/combat/health_test.go) cover both kinds of unit and all combinations of promotions.

[Auto-combat targeting](../../game/magic/combat/spell_target.go) evaluates earned XP for the same reason. A 60 XP unit with both bonuses already displays Ultra Elite, but can reach Champion with Heroism. The [planner tests](../../game/magic/combat/spell_plan_test.go) also check that it skips units with an active cast or at least 120 earned XP.

## Summons in nodes

The [1.31 combat summon](combat.md) waited for the first special stat refresh. In HD a new creature of the node's realm receives +2 to melee, existing ranged strength, defense and resistance as soon as it arrives. The bonus applies once. Off-realm summons and unrelated delayed effects follow the original refresh schedule.

See [commonBonus](../../game/magic/combat/battle_stats.go), [UnderNodeInfluence](../../game/magic/combat/model.go) and [TestNodeAuraOnArrival and TestSummonFirstRoundStats](../../game/magic/combat/round_test.go).

## Orders to crowded destinations

The HD player can order a march that will arrive on a later turn even if the destination would be over nine today. The former planner rejected it on the initial click. Treat this as a deliberate change in order acceptance. The nine-unit limit still applies to every actual entry, including at both ends of a route through a tower.

The [order preview](../../game/magic/game/move_order.go) warns about current crowding. If the whole march fits in today's movement, the order flashes red before moving or splitting any units. On a later turn the army stops and flashes at the blocked step if the square is still full. It can enter if the garrison made room. There is no reservation. Intervening stacks, terrain, transport berths, Earth Gates and AI planning keep their existing limits. See the [movement checks](movement.md#marching-to-a-crowded-square).

## Holy Weapon in battle

Classic [omits the tactical cast from the combat stat pass](combat.md#accuracy-by-spell-source). HD applies the same weapon benefit from either cast. The unit bypasses Weapon Immunity and gains ten percentage points to hit in melee and with ordinary missiles. Throws and magical attacks keep their existing accuracy. Holy Arms cannot add a second copy.

The combat cast costs no continuing upkeep. It lasts until dispelled or the battle ends. Dispelling that temporary effect removes both benefits unless the unit still has another source. The existing 1.31 behavior for dispelling a pre-battle cast is unchanged. See [combat effects](../../game/magic/combat/model.go) and [source and dispel checks](../../game/magic/combat/attacks_test.go).

## Conjurer upkeep

The [Classic formula](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L614-L621) charges each creature separately, rounding its payment up. Confirmed in the English 1.31 executable at file offsets `0x9681f–0x96836`. The multiply by three, add three and integer division by four leave each one-mana summon at full cost.

HD adds creature mana costs after the undead surcharge, including Torin. [Conjurer](../../game/magic/player/player.go) charges 75% of this subtotal, rounding the payment down once. Add unit, city and global enchantments at full cost. Channeler then halves the combined bill, rounding down again. Five one-mana spirits cost three. With another four mana of enchantments and both retorts, the payment is three. One spirit alone costs zero with Conjurer.

The same rule applies to rivals, monthly settlement, shortage warnings and combat reserves. The [mana ledger](../../game/magic/cityview/empire.go) itemizes gross costs and gives each discount its own line. Spell prices, research, Time Stop and the [Classic garrison eviction score](../../game/magic/game/garrison.go) keep their previous rules. See [settlement](../../game/magic/game/upkeep_test.go) and [combined discounts](../../game/magic/cityview/empire_test.go).

## Demon Skin

The 1.31 Chaos Channels description promises +2 defense. The original game adds three on the map, then [applies the same mutation twice in battle](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/COMBINIT.c#L1478-L1485) for +6.

HD grants +2 once in the [unit calculation](../../game/magic/units/overworld.go). The [battle calculation](../../game/magic/combat/battle_stats.go) inherits it. Existing enchanted units use the same rule when loaded. Other armor sources still stack normally. [Regression check](../../game/magic/combat/mutations_test.go) covers the map, battle, Mithril, inspection totals and removal.

## Entangle on the casting turn

In 1.31 the [cast](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L10760-L10785) leaves movement unchanged until [both armies refresh](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Combat.c#L2435-L2456). A defender can cast before the attacker moves and still give the attacker a full turn.

In HD a successful [cast](../../game/magic/combat/model.go) immediately caps each enemy's remaining moves at its normal allowance minus one, with a minimum of zero. A three-move flyer can move two squares that turn. A one-move unit can still retaliate. Enemy summons arrive with the same limit. Current control determines the affected side, including under Confusion. Recasting cannot restore spent moves. [Round tests](../../game/magic/combat/round_test.go) cover the first enemy turn, cached paths, later rounds, summons, dispel and remote casts.

## Older decisions preserved in this review

These rules were already documented in feature notes. They remain in effect.

- **Mana shortages.** [Monthly settlement](economy.md#monthly-shortages) tries the four loss categories in the classic order determined by the rolls. Recompute the discounted bill after a loss before taking anything else. For example, with Channeler, two Flight spells cost three together. At one mana, losing the first leaves a bill of one. DOS can remove both. With two one-mana enchantments and no mana, DOS can skip both. HD removes the first and keeps the affordable second. See [the executable check](byte-match.md#mana-shortfalls-and-rounding).
- **Alchemy.** [Both exchanges](economy.md#treasury-transactions-and-the-alchemy-retort) accept complete pairs only at two for one. Alchemy permits an odd input at one for one.
- **High Elf rivals.** [Starting races](wizards.md#computer-wizards) use each rival’s own fortress for the forest check. Keep the human’s choice.
- **Towers.** [Open passages](movement.md#towers-of-wizardry) count defenders on either plane once, including in strategic combat. Visible defenders also affect routes.
- **Map knowledge.** [Human route previews](movement.md#information-available-to-a-player) use known terrain and visible obstacles. The [Surveyor](economy.md#surveyor-and-new-outposts) reports actual Wild Game food and includes the northern row. Rival site scoring still uses the classic estimate.
- **Banishment.** A [countered Spell of Return](byte-match.md#spell-orders-and-counter-strength) automatically starts over while the wizard remains in exile. DOS can leave the wizard without a fortress or a return order.
- **Map spells.** Keep the pointer-centered Earth Lore and Enchant Road [previews and casts](map-feedback.md#earth-lore-and-enchant-road). Earth Lore uses whole squares for the partially revealed fringe. [Wall of Stone](byte-match.md#spells-that-overlap-other-actions) switches a duplicate walls project to Trade Goods.
