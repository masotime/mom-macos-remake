# Overland movement and visibility

## Travel cost

The engine priced a few terrain names and had doubled the Magic Spirit's strategic speed to compensate. This left enchanted roads, combined armies, water and speed bonuses inconsistent. Both a fresh game and a loaded game now read the movement fields directly from the player's local terrain rules. No table or game data is included here.

- [Terrain costs](../../game/magic/terrain/movement.go) follow the [movement map](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MAPGEN.c#L6206-L6243). Use the tile variant on either plane, in half steps. A [Mountaineer entering ordinary grass](https://masterofmagic.fandom.com/wiki/Grassland) spends three points. A Forester in a Nature node spends one, a walker spends two. Water travel helps in swamps and on rivers. Some deserts and tundra have variant-specific costs.
- [Stack travel](../../game/magic/player/movement.go) combines Forester and Mountaineer into Pathfinding. A [Magic Spirit](https://masterofmagic.fandom.com/wiki/Magic_Spirit) has speed one. A party of only non-corporeal units has pathfinding and water travel. It pays half a point on every square. A corporeal partner can change both the pace and the road benefit.
- [Roads](https://masterofmagic.fandom.com/wiki/Roads) cost half a move on foot. Flyers use one whole point. An enchanted road is free except in the combined pathfinding and swimming mode. At `WIZARDS.EXE` file offset `0xCECED` the masked flags must equal **both** road bits. The [reconstructed flying branch](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/UnitMove.c#L1244-L1260) checks either flag. Follow the binary here.
- [The route planner](../../game/magic/game/movement.go), [order preview](../../game/magic/game/move_order.go) and movement charge the same entry costs including diagonals. The army can still spend its last fraction entering expensive ground. The planner now checks friendly space, boarding capacity, active ships and sailing restrictions. A gate cannot create a stack above nine. Imported stacks no longer deactivate every ready unit.

## Information available to a player

The wizard and engineer planners used positions on **both** planes, even behind fog. A player could deduce unseen patrols, sites, terrain and disconnected seas from rejected orders or detours. Only known sites, known cities and visible stacks on the current plane now block the preview. Unknown ground gets a provisional price, with the true cost and any encounter resolved at the step. This intentionally limits scouting by cursor even where the [DOS route routine](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr.c#L6648-L6842) reads hidden units. The neutral faction uses an unrestricted map.

[Regression checks](../../game/magic/game/movement_test.go) include both planes with `MOM_DATA`, a wrapped travel estimate, boarding, occupied berths, the stack cap and a hidden obstacle moved between planes. See also [orders](../../game/magic/game/move_order_test.go) and [land and sea paths](../../game/magic/game/path_test.go).
