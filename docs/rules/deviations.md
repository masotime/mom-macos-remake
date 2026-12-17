# Intentional changes to 1.31 gameplay

This log records deliberate rule changes from the December 17 playtest onward. Keep presentation changes and repairs that restore the DOS rule in their own feature notes. See the [audit](README.md) for the baseline, pinned sources and earlier comparisons.

## Heroism in battle

The [original tactical calculation](wizards.md#warlord-crusade-and-heroism) raised the final rank to at least three after applying promotions. That lost one or both promotions for inexperienced units.

Both HD casts set the experience used for rank calculation to at least 120 before Warlord and Crusade. The resulting minimum troop ranks are Elite, Ultra Elite and Champion for zero, one and two bonuses. Heroes use Commander, Champion and Lord. Higher earned ranks stay intact. A tactical cast expires with the battle or when dispelled and leaves earned experience unchanged.

The [rank inputs](../../game/magic/units/overworld.go) also supply [hero ranks](../../game/magic/hero/hero.go). The [combat rank tests](../../game/magic/combat/health_test.go) cover both kinds of unit and all combinations of promotions.

## Summons in nodes

The [1.31 combat summon](combat.md) waited for the first special stat refresh. In HD a new creature of the node's realm receives +2 to melee, existing ranged strength, defense and resistance as soon as it arrives. The bonus applies once. Off-realm summons and unrelated delayed effects follow the original refresh schedule.

See [commonBonus](../../game/magic/combat/battle_stats.go), [UnderNodeInfluence](../../game/magic/combat/model.go) and [TestNodeAuraOnArrival and TestSummonFirstRoundStats](../../game/magic/combat/round_test.go).
