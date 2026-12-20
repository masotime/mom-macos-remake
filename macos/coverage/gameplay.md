# Gameplay controls and empire income

19 December 2026 · Master of Magic HD · macOS · 2560 × 1440

[Controls](../art/README.md#try-it) · [Local screenshots](../../dist/Gameplay%20UX/index.html) · [Local replay](../../dist/Gameplay%20UX/replays/index.html) · [Campaign replay notes](replays.md) · [Screen guide](guide.md)

## Map and movement

- **Spot magic nodes.** On the overhead map, an unclaimed node twinkles green for Nature, icy blue for Sorcery or fiery orange for Chaos. After melding, the owner's banner color sparkles across the node and its influence tiles. Guardian Spirits add a gold rim and warped nodes have a violet spiral. An army standing on the node moves its portrait to the corner so you can still see the landmark. [Rendering notes and checks](../art/terrain/README.md#magic-nodes)
- **Find a guarded site.** Lairs, caves, guarded towers, temples, ruins, abandoned keeps and dungeons have a [soft edge](../../docs/rules/map-feedback.md#lairs-and-metal-finishes) on Arcanus and Myrror. Look for pink adamantium in dark rock.
- **Check a distant town.** While [Awareness](../../docs/rules/map-feedback.md#awareness) is active, hover over a town or right-click to see its current owner outside scouting range. A local scout is still needed for the garrison.
- **Aim Earth Lore or Enchant Road.** Move the pointer over the map. The [frame](../../docs/rules/map-feedback.md#earth-lore-and-enchant-road) follows the pointer. Check the count of new squares or known roads in the sidebar. Right-click to recenter and left-click to cast.
- **Hover over explored terrain.** The lower corner shows the tile's food, production and gold alongside the maximum city population and bonuses for its surrounding area. An invalid site shows the reason. Resource deposits, corruption, nodes and encounter information appear when applicable. The panel moves to the opposite corner if it would cover the target. **Info → Surveyor** still opens the full survey.
- **Navigate the minimap.** The sidebar fits the entire active plane, including larger maps from older saves. Its origin matches the Cartographer. Unexplored squares stay dark. Click to center on a tile or drag the outlined area to pan. Zoom changes the size of the outline while towns stay in place. Where the view wraps from east to west, either part of the split outline can be dragged. Panning preserves the selected army and its route.
- **Give an order.** A route that fits the remaining movement allowance takes one click, including several tiles on a road. Only a route extending into a later turn needs confirmation. That includes a single step queued for later. Instant Earth Gate travel and keyboard steps stay immediate. The preview marks this turn's travel in gold, later steps in turquoise and the destination with a ring. The arrival estimate assumes uninterrupted travel and treats unknown terrain provisionally.
- **Move** or **Enter** commits the order. **Cancel**, right-click or **Esc** leaves the previous route, group and movement allowance intact. A partial selection splits off only when the order is accepted.
- **March toward a full garrison.** If arrival is on a later turn, the [preview warns about crowding](../../docs/rules/movement.md#marching-to-a-crowded-square). Move troops out of the way before arrival. If entry would put more than nine units on the square, an immediate order flashes red and a marching army stops at the blocked step.
- **Find the selected army.** A steady gold frame with two traveling highlights follows its portrait on the overhead map, including a garrison beside a city. The marker draws over the route. Sidebar frames still indicate which members of the group are active. See [mapBadge](../../game/magic/game/hd_art.go), [the border shader](../../game/magic/game/hd_selection.kage) and [the map layers](../../game/magic/game/game.go).
- **Center on unit.** Pan away and use the button above **Capital**, double-click one sidebar portrait or press **Space** with its default binding. The camera returns to the army's plane and centers the tile at the current zoom. Near the north and south edges, the view stops at the edge of the map. A garrison portrait stays offset to keep the city visible.
- **Change the group.** A single click applies immediately. A second click on the same portrait within the game's double-click interval restores the previous active group and any patrol or work order. Neither action advances a queued route. The button works independently of click timing.
- **Inspect the remaining path.** Right-click an army in the field, choose it in **Armies**, or left-click a friendly stack with no army selected on this plane. Clicking the selected stack again keeps the route. **Stop route** clears it.
- The **Training** button is gone. The development battle is still available with **T** in the optional `-sample` game.

## Books, traits and Esc

Turn a page in **Spells**, the tactical spellbook or the research book. The [turning sheet](../../game/magic/spellbook/hd_leaf.go) carries the text on each side. Let it settle before selecting an entry.

**Info → Mirror** uses the same shelf and book spines as wizard creation, with counts for each realm. Right-click a known living rival in **Magic** to see their mirror. Hover over a retort such as Warlord to read its effect. This also works in wizard creation, preset previews and retort treasure offers. The wizard editor still offers full help on right-click.

**Esc** opens **Game** on the clear map. With a panel open, it closes one layer at a time. Try **Spells**, right-click a spell for help, then press Esc twice. The first press closes help and the second returns to the map. Also check **Info → Apprentice**, city reports, the vault, unit cards, combat spell targets and diplomacy. Canceling a target leaves mana and skill unspent. Required decisions, including new research and the fate of a captured city, still need an answer. Put down a carried vault item before closing.

## Saves and unit inspection

Typing a slot name leaves the current game unsaved. Leaving with **OK** or **Esc** asks about each changed slot, including one you left to select another. **Save** writes the current game, **Discard** restores that slot’s previous name, and **Cancel** keeps the menu open with your edits.

Right-click a unit to inspect its surviving figures. Left-click a stat, rank, ability or spell for details. A spell that you can cancel has its own **Remove** button with confirmation. See the [playtest notes](../../docs/rules/field-notes.md) for the health colors, new scenes, combat rules and test cases.

Click anywhere on a [stat row](../../game/magic/unitview/hd_stat_report.go), including its **+** amount, to see the trained value, equipment and other effects. The attack rows also explain accuracy. Look for the glow on blades, arrowheads and shield rims. **Magic** glows blue, **Mithril** white and **Adamantium** deep pink. A hero's [item contributions](../../docs/rules/units.md#reading-a-modified-stat) name the artifact.

In a siege, [reachable wall sections](../../docs/rules/combat.md#checking-a-phantom-crossing) light up for non-corporeal units. Look for a clear stretch between towers. In a node battle, check a newly summoned creature's attack report for the matching realm bonus. The [mechanics log](../../docs/rules/deviations.md) covers this bonus and Heroism.

## What the numbers mean

In a town header, click **Population** for the [growth forecast and population limit](../../docs/rules/economy.md#town-population-and-race-reports). Click the **race** for output per citizen and the effects of local buildings. Open a construction notice to watch the [building rise](../../docs/rules/economy.md#seeing-a-building-finish). The Summoning Circle has a bright blue ring to make it easier to spot among other buildings.

Open a city and compare **Made**, **Used**, **Net** and **Empire** in Resources. Net subtracts food eaten by citizens and gold spent on building maintenance from the respective totals. Empire shows the whole realm after upkeep. Click a local figure to see its calculation or either Empire figure for the matching empire report. Change a worker to a farmer to see both balances update.

On the map, click **gold**, **mana** or **food** in the narrow strip below the zoom controls, including with an army selected. With no army selected, the large income rows also open the reports. During a shortage the large food row retains its rebalance action. The narrow strip still opens the report.

In **Magic**, click **Power Base**, or any heading or amount for **Mana**, **Research** or **Skill**. The casting skill, mana reserve, research topic and skill left at the bottom also open the relevant report. Use **Itemize** on Power to check individual buildings. The [allocation report](../../docs/rules/economy.md#magic-allocation-and-town-power) follows the current sliders. Close it to return to those settings.

Use the `income` probe on a Channeler campaign with at least eleven costs. Compare the summary (`IN01`) to **Itemize** and **Next** (`IN05`, `IN06`). The sources change while the empire subtotal, discount and payment stay together above the total. On Gold (`IN07`), verify the Fame credit against army pay. Local reductions stay with the unit. A second check with four research bonuses exercises the room needed for the rounding row (`IN02`).

| Report | What to look for |
| --- | --- |
| Gold | City revenue, trade, minerals, noble heroes and conversion of surplus food. Costs include buildings and army wages. Fame offsets at most the wages due. |
| Mana | The power allocation, Mana Focusing, unit costs and upkeep for unit, city and global enchantments. This includes spells maintained in foreign cities. In-progress casting is estimated separately from recurring upkeep. |
| Food | Production by source, citizens and army rations. The footer shows the conversion of the remaining food into gold. |
| Power | City and node contributions on both planes, volcanoes, event effects, adjustments and rounding before distribution. Mana Short and Time Stop have separate accounting rules. |
| Research | The allocated share of power, town research, Sages and modifiers for the current research topic. |
| Skill | Training from allocated power, Archmage bonuses, each fortress caster’s contribution and projected skill. |

The summary groups repeated sources and combines long lists of costs. **Itemize** expands the original entries. **Summary** collapses them again. Use **Tab** or left/right arrows to switch resources. Use the wheel, up/down, Page Up/Down, Home/End or **Prev** and **Next** to move through long reports. Totals always cover the whole empire.

### Examples checked on campaign saves

| Displayed turn | Observation |
| --- | --- |
| 1 | Alderkeep makes 18 food. Citizens eat 10 and units eat 8. The city shows **+8 Net** and **0 Empire**. Its gold reads **+6 Net** and **−3 Empire**. |
| 1,355 | Gold income totals 291. Wages of 33 plus 139 building upkeep less 24 fame credit give 148 in expenses and **+143** per turn. The same save shows **+13** mana and **+6** food. Gold itemization spans nine pages. |

## Where to change it

All Go links below are under `game/magic`. The existing saved stack path is also the source for the map overlay.

| Area | Implementation | Regression checks |
| --- | --- | --- |
| Survey and minimap | [Site and tile details](../../game/magic/game/hd_surveyor.go), [full survey](../../game/magic/game/surveyor.go), [whole plane and drag](../../game/magic/game/hd_minimap.go), [input](../../game/magic/inputmanager/input.go) | [Fog, bonuses, zoom, grab offset and seam](../../game/magic/game/hd_navigation_test.go), [tile picking on current and older maps](../../game/magic/game/hd_hud_test.go) |
| Unit focus | [Camera and portraits](../../game/magic/game/hd_focus.go), [camera pan](../../game/magic/game/game.go), [map marker](../../game/magic/game/hd_art.go), [shimmer](../../game/magic/game/hd_selection.kage), [saved view](../../game/magic/game/hd_save.go) | [Selection, orders, seam and zoom](../../game/magic/game/hd_focus_test.go), [shader and hit regions](../../game/magic/game/hd_hud_test.go) |
| Army orders | [Selection](../../game/magic/game/game.go), [planning](../../game/magic/game/move_order.go), [preview and route](../../game/magic/game/hd_route.go) | [Movement, splits, roads and transport](../../game/magic/game/move_order_test.go), [replay checks](journey.py) |
| HUD | [Drawing and hit regions](../../game/magic/game/hd_hud.go), [map actions and sample shortcut](../../game/magic/game/hd_sample.go) | [Replay checks](journey.py) |
| Esc | [Modal input](../../game/magic/ui/ui.go), [spellbooks](../../game/magic/spellbook/spell.go) | [Layers and decisions](../../game/magic/ui/escape_test.go), [combat](../../game/magic/combat/hd_status_test.go), [diplomacy](../../game/magic/diplomacy/hd_test.go), [artifacts](../../game/magic/artifact/hd_label_test.go) |
| Mirror and retorts | [Shared shelf](../../game/magic/skin/bookshelf.go), [Mirror](../../game/magic/mirror/hd.go), [tooltips](../../game/magic/ui/hd_retorts.go) | [All 18 retorts and wrapped names](../../game/magic/ui/hd_retorts_test.go) |
| City and empire | [City values](../../game/magic/cityview/hd_resources.go), [ledger](../../game/magic/cityview/hd_empire.go), [sources](../../game/magic/cityview/empire.go), [player totals](../../game/magic/player/player.go), [power](../../game/magic/game/model.go) | [Income reconciliation](../../game/magic/cityview/empire_test.go), [pages and actions](../../game/magic/cityview/hd_empire_test.go), [power sources](../../game/magic/game/power_sources_test.go) |

## Recheck

For a single screen or action, use the [focused graphics checks](README.md#towns-books-summons-and-conquest). For the full suite, set `MOM_DATA` to the local Classic DOS directory as in the [build guide](../../README.md). Keep original archives, saved games, captures and packaged apps local.

```sh
python3 macos/with_go_cache.py sh -ec '
go test -mod=readonly -count=1 ./...
go vet -mod=readonly ./game/magic/... ./lib/... ./macos/...
python3 macos/coverage/register.py
python3 macos/coverage/drag.py
python3 macos/verify_assets.py --app "dist/Master of Magic HD.app"
python3 macos/coverage/check_bundle.py --data "$MOM_DATA" --background --out .build/ux/bundle-check
'
```

The [campaign replays](replays.md) require the original local playtest saves. Use a fresh output directory each time. The replay driver runs the game with input and drawing instrumentation in a separate build. It checks that all three sidebar reports leave the army and balances unchanged, that canceling a march keeps the group still, and that confirming reaches the expected garrison and battle.

```sh
python3 macos/with_go_cache.py python3 macos/coverage/journey.py --out .build/ux/campaign-check
python3 macos/with_go_cache.py python3 macos/coverage/journey.py --verify .build/ux/campaign-check
```

### Unit focus checks

Use the Alderkeep sample to repeat the checks. The links below point to local captures and stay outside Git.

1. Select the field army, drag the minimap away and click **Center on unit**. Compare the [full map](../../dist/Unit%20focus/map.png) and [five-second crop at 60 fps](../../dist/Unit%20focus/shimmer.mp4). The two highlights travel around a continuously visible frame. Select the [garrison](../../dist/Unit%20focus/garrison.png) and check the city label at both zoom limits.
2. With a [route queued](../../dist/Unit%20focus/route.png), double-click one portrait in a full or partial group. Check the group, movement allowance, remaining path and **Stop route**. The [1440p recording](../../dist/Unit%20focus/controls.mp4) shows the button, a minimap pan and a double-click on Hammerhands. The pointer rings mark clicks in the recording only. Quickly click two different portraits to check independent toggles. Try a patrolling unit and a unit with no moves left.
3. Switch planes, use **Center on unit**, then save and reload. Check that the same tile, zoom, group and orders remain. Drag the minimap across the seam and check that there is no initial jump.

The Metal checks sampled a full 150-tick cycle at six badge widths from 22 to 109 pixels. They checked the unpainted portrait interior, continuous rim and identical first and last frames. The sidebar input checks covered all nine zoom levels, the ninth slot, a garrison, split selections, patrol, stasis and exhausted movement.

### Results on the Mac

The game code through `734ede2` passed the full test suite, vet and the asset checks. The packaged app played the 13-scene movie, reached the main menu and loaded both early and late saves in separate temporary profiles. The final replay recorded 78 commands, 6,408 frames and 65 screenshots. The monitor found zero submissions of tracked legacy textures during those frames. The length of the last turn can vary with the opponents' actions.

Seven focused runs captured 100 frames across the map, army orders, shelves, Esc and income reports. The standard graphics checks covered another 270 captures across 11 batches. These are separate from the campaign replays. They used temporary profiles and did not save over the campaigns.

The [city walkthrough](probe_civic.go.txt) now opens **Used** on the Gold row for building maintenance. Inspect CE03 and CE07–CE10 for all three pages, returning one page, and the switch to Net food. The older comparison build still uses the label. To reproduce with the starting playtest save available, run `python3 macos/coverage/render.py civic scout construction citylists --out .build/ux/city-check`.

The earlier local gallery includes staged examples such as a full hero roster. Its two-step road prompt predates the [same-turn movement change](../../docs/rules/field-notes.md). The signed app check covers startup and loading saves. The campaign run samples the opening, Fallen Temple battle and final victory through the return to the main menu. It does not replay the intervening turns.
