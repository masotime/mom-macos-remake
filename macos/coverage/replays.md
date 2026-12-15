# Campaign replays after the graphics audit

**13 December 2026 · [Open the replays](../../dist/Routes/index.html) · [Inputs and captures](../../dist/Routes/steps.tsv) · [Results and hashes](../../dist/Routes/results.json) · [Source audit](README.md)**

Three saved positions from the [original campaign](../playtest/journal.md) went through the regular game loop with the updated art. This complements the separate [74 staged checks](guide.md). It exercises how the screens connect, including the transition from combat back to the map and from victory back to the main menu. The three replays covered **6,290 frames from 68 commands**, with **zero tagged legacy submissions**. The 58 full-size captures are additional to the staged gallery.

| Entry and checkpoint | Commands | Rendered frames | Captures | What happened |
| --- | ---: | ---: | ---: | --- |
| [Turn 1](../../dist/Routes/index.html#opening) · `quest/T001` | 20 | 405 | 16 | Selected the six-unit army, inspected the [field card](../../dist/Routes/opening/captures/field-orc.png), joined the two defenders, and opened the [Orc Swordsmen in the city](../../dist/Routes/opening/captures/orc.png). Opened [Large Shield](../../dist/Routes/opening/captures/shield-help.png) and [Recruit](../../dist/Routes/opening/captures/rank-help.png) help. Changed [Housing](../../dist/Routes/opening/captures/production.png) to a Granary, checked the [price](../../dist/Routes/opening/captures/buy.png) and bought it. The bar reached [40/40](../../dist/Routes/opening/captures/decision.png). Gold fell from 280 to 120. Returned to the eight-unit garrison. |
| [Turn 2](../../dist/Routes/index.html#temple) · `quest/Alder02` | 20 | 3,719 | 17 | Entered the [Fallen Temple](../../dist/Routes/temple/captures/ruins.png), opened battlefield information, inspected the [Death Knights](../../dist/Routes/temple/captures/rider-card.png) and [immunities](../../dist/Routes/temple/captures/traits.png), and pressed Close. Cast [True Light](../../dist/Routes/temple/captures/combat-cast.png) for 20 mana. Checked [the active effect](../../dist/Routes/temple/captures/active-info.png). Auto combat ended in [defeat](../../dist/Routes/temple/captures/fight.png). Acknowledged the loss and returned to the [map](../../dist/Routes/temple/captures/loss-return.png). |
| [Turns 1,355–1,356](../../dist/Routes/index.html#victory) · `lastlight/VigilHD` | 28 | 2,166 | 25 | The only click was Next Turn. AI play handed back control, Spell of Mastery completed and the [vortex](../../dist/Routes/victory/captures/vortex-05.png) led into [victory](../../dist/Routes/victory/captures/throne-03.png) and the [menu](../../dist/Routes/victory/captures/menu.png). The [ritual state](../../dist/Routes/victory/out/000005.json) records four cities, 20,102 gold and 1,337 mana. The JSON uses a zero-based turn number. |

## What the replays exposed

- **Opening.** The first save predates saved camera and selection state. On load the garrison was active. Re-selecting the field army recenters the map. The old turn-one log expected the army to be selected already. The replay now selects it with a right click and adjusts the march destination. It checks the merged count and verifies the help art and purchase. The stat values are printed directly. The old hover test now records those labels.
- **Dialogs.** The former Enter and Buy confirmation coordinates missed the new buttons. The replay targets their current rectangles. It checks for an actual combat stack and treasury change. This avoids accepting an unchanged prompt as coverage of the next screen.
- **Formation overflow.** In the [initial inspection](../../dist/Routes/review/previous.png), a helmet rose above the top border. The [four-model study](../../dist/Routes/review/layouts.png) shows the previous placement, a fixed reduction and the fitted placement in successive rows. The fixed reduction made even small units a third smaller. The [new camera](../../game/magic/combat/hd_figure.go) uses the nontransparent bounds of the standing pose and positions of the surviving figures. It centers the company inside a 252-pixel square, reserves space for an enchantment, keeps a margin of about 12 pixels and never enlarges a small group. The [regression test](../../game/magic/unitview/hd_atlas_test.go) measures 660 layouts across 196 models. Previously 81 would cross the border. All 660 now fit with and without enchantments. Heroes in actual card play can use painted portraits.
- **Closing the card.** The old click hit an ability row. The [combat inspection](../../game/magic/combat/unit-view.go) now has a visible Close button alongside click-away. The hover summary labels remaining movement while the large header shows full speed. See [the new card](../../dist/Routes/index.html#temple-rider-card) and [return to combat](../../dist/Routes/index.html#temple-close-card). The [orders check](probe_orders.go.txt) holds then releases the button, checks the layer change and separately clicks outside. The [two outcomes](../../dist/Coverage/logs/after/orders.txt) are marked `INSPECTION`.

## Evidence and reproduction

[The driver](journey.py) checks the original [checkpoint hashes](../../dist/Playtest/checkpoints.tsv) before and after each run. It reads the [campaign input log](../../dist/Playtest/commands.jsonl) for opening steps 0–18 and temple steps 52–70, inserts the selection and timing adjustments and clears save requests. The victory sequence waits for the actual coroutine phases. No scenario or outcome is injected. The original save files stay untouched.

The test-only [build overlay](render.py) uses the campaign driver's pointer protocol with the HD renderer on Metal. It isolates the home and working directories and submits one 2560 × 1440 render per update. The diagnostic build intercepts both update and draw operations, including ticks between screenshots. It counts 1,146,446 tagged HD texture submissions, including repeated draws, and stops verification on a legacy texture. See [what the tags cover](README.md#code-and-execution). The pixel scanner checks only the 58 saved captures. At 3, 5, 7 and 10 pixels, the maximum local counts were 5, 3, 2 and 2. The sample cannot establish the smoothness of every intermediate frame or reproduce the exact timing on a different display.

The [replay page](../../dist/Routes/index.html) uses 1024 × 576 lossless previews. Each links to the untouched 1440p render. Follow **State** to the corresponding command, trace, screen layer, active game data and artwork counts. Open the [step table](../../dist/Routes/steps.tsv) to see waits as well as captures. The first survey images in [review](../../dist/Routes/review/sha256.txt) are separate from the final evidence.

Run from the project root on this Mac with the local HD app and the saved campaign archive present. The first two commands verify the delivered evidence. The last two create a fresh private replay in a new directory.

```sh
python3 macos/coverage/journey.py --verify dist/Routes
(cd dist/Routes/review && shasum -a 256 -c sha256.txt)
work=$(mktemp -d .build/replay.XXXXXX)
python3 macos/coverage/journey.py --out "$work/results"
```

Battle timing and AI turns can vary. After the temple battle, the report can lead to [The dead rise](../../game/magic/game/hd_undead.go). The driver captures `the-dead-rise` and clicks to continue only if that notice still has focus. The `loss-return` check requires the wide map with no dialog open in either case.

If controls change again, inspect the last successful capture and adjust `commands` in [journey.py](journey.py). Keep the assertions on the resulting state and artwork. The [release binary](../../dist/Master%20of%20Magic%20HD.app) includes no test input driver.
