# HD screen guide

[Audit and reproduction](README.md) · [Viewer summary](../../dist/Coverage/index.html#check/overview) · [Frame index](frames.tsv) · [Original campaign](../playtest/README.md) · [Replays](replays.md)

Use the title of a check to open its gallery. Each frame ID below opens the first full-size image for that check. The log records every frame, including cases with no screenshot. The implementation links lead to the main files involved. Further callers and render steps appear in the viewer’s Source tab.

[Start](#start) · [World](#world) · [Council](#council) · [Cities](#cities) · [Units](#units) · [Library](#library) · [Magic](#magic) · [Relics](#relics) · [Combat](#combat) · [Endings](#endings)

## Start

### [Missing data and shutdown](../../dist/Coverage/index.html#check/boundary) · `boundary`

The wait for a dropped archive and the one-tick exit message now use the painted title and scalable type, including before any game files have loaded.

[MT09](../../dist/Coverage/after/MT09.png) · 2 current, 2 paired · [Metal log](../../dist/Coverage/logs/after/boundary.txt) · [`probe_menu.go.txt`](../../macos/coverage/probe_menu.go.txt)

[`main.go`](../../game/magic/main.go) · [`mainview/hd.go`](../../game/magic/mainview/hd.go)

### [Opening movie and title choices](../../dist/Coverage/index.html#check/opening) · `opening`

Played all 330 exposures of the 13 scenes. Checked the restored HD movie, fades, handoff to the menu and distinct hints for custom and random games.

[OP01](../../dist/Coverage/after/OP01.png) · 15 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/opening.txt) · [`probe_opening.go.txt`](../../macos/coverage/probe_opening.go.txt)

[`main.go`](../../game/magic/main.go) · [`intro/intro.go`](../../game/magic/intro/intro.go) · [`intro/frames.go`](../../game/magic/intro/frames.go) · [`mainview/hd.go`](../../game/magic/mainview/hd.go)

### [Title, load and save](../../dist/Coverage/index.html#check/menu) · `menu`

Checked empty and populated slots, text editing and failed operations. Kept New Game stable, separated Back from Quit and fitted long names to the typeface.

[MT01](../../dist/Coverage/after/MT01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/menu%2Cretry%2Cpreferences.txt) · [`probe_menu.go.txt`](../../macos/coverage/probe_menu.go.txt)

[`mainview/view.go`](../../game/magic/mainview/view.go) · [`mainview/hd.go`](../../game/magic/mainview/hd.go) · [`gamemenu/hd.go`](../../game/magic/gamemenu/hd.go) · [`gamemenu/menu.go`](../../game/magic/gamemenu/menu.go)

### [Recover from a failed save](../../dist/Coverage/index.html#check/retry) · `retry`

Used a slot double to refuse a write, then accepted a retry. Checked the error, edited label and successful return without touching player saves.

[MT07](../../dist/Coverage/after/MT07.png) · 2 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/menu%2Cretry%2Cpreferences.txt) · [`probe_menu.go.txt`](../../macos/coverage/probe_menu.go.txt)

[`gamemenu/menu.go`](../../game/magic/gamemenu/menu.go) · [`game/hd_save.go`](../../game/magic/game/hd_save.go)

### [Options and key conflicts](../../dist/Coverage/index.html#check/preferences) · `preferences`

Replaced the key assignment and conflict prompts. Checked Escape, a free key, keeping or replacing a binding and resetting the list.

[MP01](../../dist/Coverage/after/MP01.png) · 7 current, 7 paired · [Metal log](../../dist/Coverage/logs/after/menu%2Cretry%2Cpreferences.txt) · [`probe_preferences.go.txt`](../../macos/coverage/probe_preferences.go.txt)

[`gamemenu/hd.go`](../../game/magic/gamemenu/hd.go) · [`gamemenu/menu.go`](../../game/magic/gamemenu/menu.go) · [`settings/hd.go`](../../game/magic/settings/hd.go) · [`settings/keys.go`](../../game/magic/settings/keys.go) · [`ui/hd_decision.go`](../../game/magic/ui/hd_decision.go)

### [World and wizard creation](../../dist/Coverage/index.html#check/setup) · `setup`

Checked all four dropdowns, keyboard focus, presets, custom wizards, highlighted names, editing carets, shelf previews, drags, clearing and pick limits. Followed the wizard through abilities, spells, races, banners and the mirror. Tested automatic storage, empty and overflowing libraries, same-name variants, both spell previews, deletion and reuse with fresh race and banner choices.

[F01](../../dist/Coverage/after/F01.png) · 39 current, 12 paired · [Metal log](../../dist/Coverage/logs/after/setup.txt) · [`probe_setup.go.txt`](../../macos/coverage/probe_setup.go.txt)

[`setup/hd_options.go`](../../game/magic/setup/hd_options.go) · [`setup/options.go`](../../game/magic/setup/options.go) · [`setup/hd_presets.go`](../../game/magic/setup/hd_presets.go) · [`setup/hd_preset_preview.go`](../../game/magic/setup/hd_preset_preview.go) · [`setup/hd_preset_scroll.go`](../../game/magic/setup/hd_preset_scroll.go) · [`setup/presets.go`](../../game/magic/setup/presets.go) · [`setup/preset_import.go`](../../game/magic/setup/preset_import.go) · [`spellbook/research.go`](../../game/magic/spellbook/research.go) · [`setup/hd_bookshelf.go`](../../game/magic/setup/hd_bookshelf.go) · [`skin/bookshelf.go`](../../game/magic/skin/bookshelf.go) · [`setup/hd.go`](../../game/magic/setup/hd.go) · [`setup/new-wizard.go`](../../game/magic/setup/new-wizard.go) · [`setup/portrait.kage`](../../game/magic/setup/portrait.kage) · [`ui/name_edit.go`](../../game/magic/ui/name_edit.go) · [`skin/controls.go`](../../game/magic/skin/controls.go) · [`setup/hd_choices.go`](../../game/magic/setup/hd_choices.go) · [`setup/hd_realms.go`](../../game/magic/setup/hd_realms.go) · [`mirror/hd.go`](../../game/magic/mirror/hd.go)

## World

### [Watch a game](../../dist/Coverage/index.html#check/watch) · `watch`

Connected spectator mode to the wide HUD, portraits, plane controls and speed readout.

[V01](../../dist/Coverage/after/V01.png) · 2 current, 2 paired · [Metal log](../../dist/Coverage/logs/after/watch%2Cfizzle%2Catlas.txt) · [`probe_world.go.txt`](../../macos/coverage/probe_world.go.txt)

[`game/hd_watch.go`](../../game/magic/game/hd_watch.go) · [`game/hd_hud.go`](../../game/magic/game/hd_hud.go) · [`game/hd_view.go`](../../game/magic/game/hd_view.go)

### [Survey and location targeting](../../dist/Coverage/index.html#check/atlas) · `atlas`

Checked survey and spell placement on the larger world grid. Targeting retains the HD map and a distinct cancel control.

[V06](../../dist/Coverage/after/V06.png) · 13 current, 13 paired · [Metal log](../../dist/Coverage/logs/after/watch%2Cfizzle%2Catlas.txt) · [`probe_world.go.txt`](../../macos/coverage/probe_world.go.txt)

[`game/hd_surveyor.go`](../../game/magic/game/hd_surveyor.go) · [`game/cast.go`](../../game/magic/game/cast.go) · [`game/hd_tasks.go`](../../game/magic/game/hd_tasks.go)

### [Land, nodes, roads and settlements](../../dist/Coverage/index.html#check/terrain) · `terrain`

Added plane-specific terrain and sites, settlement styles, floating bases, paved roads, node effects and label fitting. Checked both planes, fog, overlays and zoom.

[Z01](../../dist/Coverage/after/Z01.png) · 28 current, 28 paired · [Metal log](../../dist/Coverage/logs/after/terrain%2Ccoast.txt) · [`probe_terrain.go.txt`](../../macos/coverage/probe_terrain.go.txt)

[`maplib/hd_terrain.go`](../../game/magic/maplib/hd_terrain.go) · [`maplib/hd_nodes.go`](../../game/magic/maplib/hd_nodes.go) · [`maplib/hd_roads.go`](../../game/magic/maplib/hd_roads.go) · [`game/hd_settlement.go`](../../game/magic/game/hd_settlement.go) · [`game/hd_fog.go`](../../game/magic/game/hd_fog.go) · [`maplib/hdart/sheets.go`](../../game/magic/maplib/hdart/sheets.go) · [`maplib/hdart/land.go`](../../game/magic/maplib/hdart/land.go) · [`maplib/hdart/track.kage`](../../game/magic/maplib/hdart/track.kage) · [`maplib/hdart/node.kage`](../../game/magic/maplib/hdart/node.kage)

### [Shoreline and grid alignment](../../dist/Coverage/index.html#check/coast) · `coast`

Compared GPU coast classifications to the movement grid at four scales on each plane. Reduced shoreline displacement. The measurements use open water and land, with rivers excluded.

[Metal log](../../dist/Coverage/logs/after/terrain%2Ccoast.txt) · [`probe_terrain.go.txt`](../../macos/coverage/probe_terrain.go.txt)

[`maplib/hd_terrain.go`](../../game/magic/maplib/hd_terrain.go) · [`maplib/hdart/landscape.kage`](../../game/magic/maplib/hdart/landscape.kage)

### [Pointing at a shore](../../dist/Coverage/index.html#check/picking) · `picking`

The outline, terrain caption and movement target now use the same pixel boundaries. Step one pixel at a time across a shore on Arcanus, then across the wrap from column 99 to 0 on Myrror. The previous build was one pixel late in PK02 and PK05. These checks place the pointer without moving the army.

[PK01](../../dist/Coverage/after/PK01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/picking.txt) · [`probe_pick.go.txt`](../../macos/coverage/probe_pick.go.txt)

[`game/hd_view.go`](../../game/magic/game/hd_view.go) · [`game/hd_hud.go`](../../game/magic/game/hd_hud.go) · [`game/game.go`](../../game/magic/game/game.go) · [`game/hd_hud_test.go`](../../game/magic/game/hd_hud_test.go)

### [Build roads](../../dist/Coverage/index.html#check/works) · `works`

Cleared stale previews after an invalid route, kept its confirmation disabled and verified the returned path and duration of a valid selection.

[MW01](../../dist/Coverage/after/MW01.png) · 3 current, 3 paired · [Metal log](../../dist/Coverage/logs/after/notices%2Creports%2Cworks.txt) · [`probe_notices.go.txt`](../../macos/coverage/probe_notices.go.txt)

[`game/road.go`](../../game/magic/game/road.go) · [`game/hd_tasks.go`](../../game/magic/game/hd_tasks.go)

### [Adventure sites and battles](../../dist/Coverage/index.html#check/sites) · `sites`

Previewed all eleven kinds of site and their battlefield counterparts on both planes. Checked guardians, empty towers and cave scenery.

[Y01](../../dist/Coverage/after/Y01.png) · 45 current, 45 paired · [Metal log](../../dist/Coverage/logs/after/sites.txt) · [`probe_encounters.go.txt`](../../macos/coverage/probe_encounters.go.txt)

[`game/game.go`](../../game/magic/game/game.go) · [`game/hd_art.go`](../../game/magic/game/hd_art.go) · [`maplib/hd_terrain.go`](../../game/magic/maplib/hd_terrain.go) · [`combat/hd_effects.go`](../../game/magic/combat/hd_effects.go) · [`maplib/hdart/land.go`](../../game/magic/maplib/hdart/land.go) · [`combat/model.go`](../../game/magic/combat/model.go)

### [Raze, occupy and encounter choices](../../dist/Coverage/index.html#check/choices) · `choices`

Replaced legacy choice backgrounds and controls. The left raze action and right occupy action retain their original meanings.

[Y24](../../dist/Coverage/after/Y24.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/choices%2Cbuttons.txt) · [`probe_encounters.go.txt`](../../macos/coverage/probe_encounters.go.txt)

[`ui/hd_decision.go`](../../game/magic/ui/hd_decision.go) · [`ui/hd_dialog.go`](../../game/magic/ui/hd_dialog.go) · [`game/game.go`](../../game/magic/game/game.go)

### [Decision hit areas](../../dist/Coverage/index.html#check/buttons) · `buttons`

Sent press, drag-out, release and accepted clicks to the encounter and city decisions. See the choice records in the trace.

[Metal log](../../dist/Coverage/logs/after/choices%2Cbuttons.txt) · [`probe_encounters.go.txt`](../../macos/coverage/probe_encounters.go.txt)

[`ui/hd_decision.go`](../../game/magic/ui/hd_decision.go) · [`ui/dialogs.go`](../../game/magic/ui/dialogs.go)

### [Random events](../../dist/Coverage/index.html#check/events) · `events`

Checked all eighteen events and eight closing states. Replaced borrowed illustrations with distinct scenes for discoveries, depletion, disasters and recovery.

[J01](../../dist/Coverage/after/J01.png) · 26 current, 26 paired · [Metal log](../../dist/Coverage/logs/after/events%2Cloot.txt) · [`probe_events.go.txt`](../../macos/coverage/probe_events.go.txt)

[`game/hd_events.go`](../../game/magic/game/hd_events.go) · [`game/events.go`](../../game/magic/game/events.go) · [`skin/news.go`](../../game/magic/skin/news.go) · [`game/hd_notice.go`](../../game/magic/game/hd_notice.go)

## Council

### [Cities, stacks and hero roster](../../dist/Coverage/index.html#check/roster) · `roster`

Checked long lists, filters, full stacks, hero portraits and the HD map inset. Filtering now pages only through visible armies.

[MR01](../../dist/Coverage/after/MR01.png) · 5 current, 5 paired · [Metal log](../../dist/Coverage/logs/after/roster%2Ccouncil%2Caudience.txt) · [`probe_council.go.txt`](../../macos/coverage/probe_council.go.txt)

[`armyview/hd.go`](../../game/magic/armyview/hd.go) · [`citylistview/hd.go`](../../game/magic/citylistview/hd.go) · [`game/game.go`](../../game/magic/game/game.go) · [`game/hd_minimap.go`](../../game/magic/game/hd_minimap.go) · [`armyview/view.go`](../../game/magic/armyview/view.go)

### [Advisors and treasury](../../dist/Coverage/index.html#check/council) · `council`

Added nine illustrated advisor entries with live key labels and marked the current tax rate. Checked graphs, mirrors, alchemy and maps with sparse and busy data.

[MA01](../../dist/Coverage/after/MA01.png) · 13 current, 13 paired · [Metal log](../../dist/Coverage/logs/after/roster%2Ccouncil%2Caudience.txt) · [`probe_council.go.txt`](../../macos/coverage/probe_council.go.txt)

[`game/hd_advisors.go`](../../game/magic/game/hd_advisors.go) · [`game/hd_minimap.go`](../../game/magic/game/hd_minimap.go) · [`magicview/hd.go`](../../game/magic/magicview/hd.go)

### [Income, world events and armies](../../dist/Coverage/index.html#check/realm) · `realm`

Checked active event badges, gold and mana displays, map and city reports and a stack of heroes.

[RA01](../../dist/Coverage/after/RA01.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/realm%2Ctreaties%2Crecenter.txt) · [`probe_borders.go.txt`](../../macos/coverage/probe_borders.go.txt)

[`magicview/hd.go`](../../game/magic/magicview/hd.go) · [`game/hd_advisors.go`](../../game/magic/game/hd_advisors.go) · [`game/hd_hud.go`](../../game/magic/game/hd_hud.go)

### [Wizard relationships and spells](../../dist/Coverage/index.html#check/treaties) · `treaties`

Checked the full grid of relationships, hover targets, hidden information and Detect Magic.

[RT01](../../dist/Coverage/after/RT01.png) · 12 current, 12 paired · [Metal log](../../dist/Coverage/logs/after/realm%2Ctreaties%2Crecenter.txt) · [`probe_borders.go.txt`](../../macos/coverage/probe_borders.go.txt)

[`magicview/hd.go`](../../game/magic/magicview/hd.go) · [`game/hd_advisors.go`](../../game/magic/game/hd_advisors.go) · [`magicview/view.go`](../../game/magic/magicview/view.go)

### [Cartographer navigation](../../dist/Coverage/index.html#check/recenter) · `recenter`

Checked view centering on both planes and verified that a map click moves the camera without giving an army a travel order.

[RC01](../../dist/Coverage/after/RC01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/realm%2Ctreaties%2Crecenter.txt) · [`probe_borders.go.txt`](../../macos/coverage/probe_borders.go.txt)

[`game/hd_advisors.go`](../../game/magic/game/hd_advisors.go) · [`game/hd_minimap.go`](../../game/magic/game/hd_minimap.go) · [`game/hd_view.go`](../../game/magic/game/hd_view.go)

### [Diplomatic audience](../../dist/Coverage/index.html#check/audience) · `audience`

Exercised greetings, treaties, tribute and the route into trading spells.

[MD01](../../dist/Coverage/after/MD01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/roster%2Ccouncil%2Caudience.txt) · [`probe_council.go.txt`](../../macos/coverage/probe_council.go.txt)

[`diplomacy/hd.go`](../../game/magic/diplomacy/hd.go)

### [Spell trade and responses](../../dist/Coverage/index.html#check/embassy) · `embassy`

Checked the spells offered by both sides, details, confirmation, responses and exit. The exchange displays the specific spell paintings.

[DP01](../../dist/Coverage/after/DP01.png) · 12 current, 9 paired · [Metal log](../../dist/Coverage/logs/after/embassy%2Clibrary%2Cgrimoire.txt) · [`probe_council.go.txt`](../../macos/coverage/probe_council.go.txt)

[`diplomacy/hd.go`](../../game/magic/diplomacy/hd.go) · [`diplomacy/diplomacy.go`](../../game/magic/diplomacy/diplomacy.go)

### [City orders and waiting for a turn](../../dist/Coverage/index.html#check/handoff) · `handoff`

Right-click a city, preview Engineers, cancel to preserve Housing, then commit. Held an opposing decision until tick 128 to check the new hourglass panel, fade and elapsed counter. No hidden player information appears.

[HQ01](../../dist/Coverage/after/HQ01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/handoff.txt) · [`probe_handoff.go.txt`](../../macos/coverage/probe_handoff.go.txt)

[`citylistview/view.go`](../../game/magic/citylistview/view.go) · [`cityview/hd_build.go`](../../game/magic/cityview/hd_build.go) · [`cityview/hd_build_unit.go`](../../game/magic/cityview/hd_build_unit.go) · [`game/game.go`](../../game/magic/game/game.go) · [`game/hd_hud.go`](../../game/magic/game/hd_hud.go) · [`game/hd_view.go`](../../game/magic/game/hd_view.go)

## Cities

### [Townscape and enchantments](../../dist/Coverage/index.html#check/towns) · `towns`

Added enchanted land, weather, floating cities and ward art. Checked opposites and combinations against the daytime townscape.

[C01](../../dist/Coverage/after/C01.png) · 20 current, 20 paired · [Metal log](../../dist/Coverage/logs/after/towns%2Ccitizens.txt) · [`probe_cities.go.txt`](../../macos/coverage/probe_cities.go.txt)

[`cityview/hd_enchantment.go`](../../game/magic/cityview/hd_enchantment.go) · [`cityview/hd_sky.go`](../../game/magic/cityview/hd_sky.go) · [`cityview/hd_moon.go`](../../game/magic/cityview/hd_moon.go) · [`skin/wards.go`](../../game/magic/skin/wards.go) · [`skin/weather.go`](../../game/magic/skin/weather.go) · [`skin/weather.kage`](../../game/magic/skin/weather.kage)

### [Workers, farmers and rebels](../../dist/Coverage/index.html#check/citizens) · `citizens`

Covered three roles for each of fourteen races. Role and race determine the picture.

[P01](../../dist/Coverage/after/P01.png) · 14 current, 14 paired · [Metal log](../../dist/Coverage/logs/after/towns%2Ccitizens.txt) · [`probe_cities.go.txt`](../../macos/coverage/probe_cities.go.txt)

[`cityview/hdart/population.go`](../../game/magic/cityview/hdart/population.go) · [`cityview/hd_panel.go`](../../game/magic/cityview/hd_panel.go)

### [Production, population and accounts](../../dist/Coverage/index.html#check/civic) · `civic`

Checked the production chooser, rename and crowded resource rows. Separated gross and net food and gold, and made long maintenance lists navigable.

[CC01](../../dist/Coverage/after/CC01.png) · 17 current, 17 paired · [Metal log](../../dist/Coverage/logs/after/civic%2Cscout%2Cconstruction%2Ccitylists.txt) · [`probe_civic.go.txt`](../../macos/coverage/probe_civic.go.txt)

[`cityview/hd_panel.go`](../../game/magic/cityview/hd_panel.go) · [`cityview/hd_resources.go`](../../game/magic/cityview/hd_resources.go) · [`cityview/hd_build.go`](../../game/magic/cityview/hd_build.go) · [`cityview/city-screen.go`](../../game/magic/cityview/city-screen.go)

### [Rival cities and outposts](../../dist/Coverage/index.html#check/scout) · `scout`

Checked rival and player settlement detail, garrisons, ownership and spell visibility.

[CS01](../../dist/Coverage/after/CS01.png) · 3 current, 3 paired · [Metal log](../../dist/Coverage/logs/after/civic%2Cscout%2Cconstruction%2Ccitylists.txt) · [`probe_civic.go.txt`](../../macos/coverage/probe_civic.go.txt)

[`cityview/hd_scout.go`](../../game/magic/cityview/hd_scout.go) · [`cityview/hd_magic.go`](../../game/magic/cityview/hd_magic.go)

### [Enchantment lists](../../dist/Coverage/index.html#check/citylists) · `citylists`

Shared five-row enchantment panels across city types, with owner, help and cancellation after scrolling. Verified both directions of maintenance paging.

[CS04](../../dist/Coverage/after/CS04.png) · 10 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/civic%2Cscout%2Cconstruction%2Ccitylists.txt) · [`probe_civic.go.txt`](../../macos/coverage/probe_civic.go.txt)

[`cityview/hd_magic.go`](../../game/magic/cityview/hd_magic.go) · [`cityview/hd_scout.go`](../../game/magic/cityview/hd_scout.go) · [`cityview/hd_resources.go`](../../game/magic/cityview/hd_resources.go)

### [Building spells and damage](../../dist/Coverage/index.html#check/construction) · `construction`

Covered construction effects and earthquake damage. Filled decorative plots, ruined buildings and the trade goods preview.

[CK01](../../dist/Coverage/after/CK01.png) · 12 current, 12 paired · [Metal log](../../dist/Coverage/logs/after/civic%2Cscout%2Cconstruction%2Ccitylists.txt) · [`probe_civic.go.txt`](../../macos/coverage/probe_civic.go.txt)

[`game/cast.go`](../../game/magic/game/cast.go) · [`cityview/hdart/plots.go`](../../game/magic/cityview/hdart/plots.go) · [`game/hd_notice.go`](../../game/magic/game/hd_notice.go)

### [Every recruitable unit](../../dist/Coverage/index.html#check/recruits) · `recruits`

Opened each of the 117 ordinary production choices. The preview now uses the unit’s starting rank, equipment bonuses, movement, upkeep and abilities.

[PV1035](../../dist/Coverage/after/PV1035.png) · 117 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/recruits.txt) · [`probe_variants.go.txt`](../../macos/coverage/probe_variants.go.txt)

[`cityview/hd_build_unit.go`](../../game/magic/cityview/hd_build_unit.go) · [`cityview/hd_build.go`](../../game/magic/cityview/hd_build.go) · [`unitview/hd_stats.go`](../../game/magic/unitview/hd_stats.go) · [`city/city.go`](../../game/magic/city/city.go)

### [Outposts, recruits and news](../../dist/Coverage/index.html#check/notices) · `notices`

Checked empty and full garrisons, raised units, hire offers, progression, construction and a scroll. Expanded a crowded undead company notice to multiple rows.

[MN01](../../dist/Coverage/after/MN01.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/notices%2Creports%2Cworks.txt) · [`probe_notices.go.txt`](../../macos/coverage/probe_notices.go.txt)

[`game/hd_undead.go`](../../game/magic/game/hd_undead.go) · [`game/hd_notice.go`](../../game/magic/game/hd_notice.go) · [`game/mercenaries.go`](../../game/magic/game/mercenaries.go)

### [Reports and dismissal](../../dist/Coverage/index.html#check/reports) · `reports`

Checked empty, captured city and mass-disbandment reports through the actual dismissal transitions. The trace records their timing.

[MN11](../../dist/Coverage/after/MN11.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/notices%2Creports%2Cworks.txt) · [`probe_notices.go.txt`](../../macos/coverage/probe_notices.go.txt)

[`game/hd_notice.go`](../../game/magic/game/hd_notice.go) · [`ui/hd_dialog.go`](../../game/magic/ui/hd_dialog.go)

### [Building captions, sales and rubble](../../dist/Coverage/index.html#check/estate) · `estate`

Checked six name placements, moving the pointer away, help, sale confirmation, debris and the second-sale warning. Added framed captions, kept them inside the town and cleared the highlight when exiting or opening a dialog.

[ES01](../../dist/Coverage/after/ES01.png) · 12 current, 9 paired · [Metal log](../../dist/Coverage/logs/after/estate.txt) · [`probe_estate.go.txt`](../../macos/coverage/probe_estate.go.txt)

[`cityview/city-screen.go`](../../game/magic/cityview/city-screen.go) · [`cityview/hd_panel.go`](../../game/magic/cityview/hd_panel.go) · [`ui/dialogs.go`](../../game/magic/ui/dialogs.go)

## Units

### [Unit cards and traits](../../dist/Coverage/index.html#check/cards) · `cards`

Checked the detailed unit panel, movement, costs, ranks, traits and pagination, including help and long lists.

[D01](../../dist/Coverage/after/D01.png) · 19 current, 18 paired · [Metal log](../../dist/Coverage/logs/after/cards%2Cindex%2Ccatalogue%2Cmanual.txt) · [`probe_cards.go.txt`](../../macos/coverage/probe_cards.go.txt)

[`unitview/hd.go`](../../game/magic/unitview/hd.go) · [`unitview/hd_stats.go`](../../game/magic/unitview/hd_stats.go) · [`unitview/hd_abilities.go`](../../game/magic/unitview/hd_abilities.go) · [`unitview/hd_choices.go`](../../game/magic/unitview/hd_choices.go)

### [Rare panel states](../../dist/Coverage/index.html#check/variants) · `variants`

Checked a bookless wizard, production bonuses, Large Shield help, no known spells, paged choices and deliberately long help or reports.

[VA01](../../dist/Coverage/after/VA01.png) · 11 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/emergence%2Cvariants%2Ccharges.txt) · [`probe_variants.go.txt`](../../macos/coverage/probe_variants.go.txt)

[`mirror/hd.go`](../../game/magic/mirror/hd.go) · [`cityview/hd_build_unit.go`](../../game/magic/cityview/hd_build_unit.go) · [`ui/hd_selection.go`](../../game/magic/ui/hd_selection.go) · [`ui/hd_help.go`](../../game/magic/ui/hd_help.go) · [`ui/hd_dialog.go`](../../game/magic/ui/hd_dialog.go)

### [Empty armies and vortex control](../../dist/Coverage/index.html#check/transitions) · `transitions`

Added guidance for an empty army and hidden planes. Verified a long earthquake report and an antialiased selection marker for a directed vortex, including invalid, valid and released targets.

[BR01](../../dist/Coverage/after/BR01.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/transitions.txt) · [`probe_transitions.go.txt`](../../macos/coverage/probe_transitions.go.txt)

[`armyview/hd.go`](../../game/magic/armyview/hd.go) · [`armyview/view.go`](../../game/magic/armyview/view.go) · [`combat/hd_hud.go`](../../game/magic/combat/hd_hud.go) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go) · [`game/hd_events.go`](../../game/magic/game/hd_events.go) · [`game/hd_notice.go`](../../game/magic/game/hd_notice.go)

### [Hover details and power locks](../../dist/Coverage/index.html#check/hover) · `hover`

Added a fitted panel behind hints and constrained placement to the viewport. Checked all five recruitment stats, food and three power allocation states. TP08 moves a real hint to the top right for an edge test.

[TP01](../../dist/Coverage/after/TP01.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/hover.txt) · [`probe_hover.go.txt`](../../macos/coverage/probe_hover.go.txt)

[`ui/ui.go`](../../game/magic/ui/ui.go) · [`ui/hd_tooltip.go`](../../game/magic/ui/hd_tooltip.go) · [`cityview/hd_build_unit.go`](../../game/magic/cityview/hd_build_unit.go) · [`magicview/hd.go`](../../game/magic/magicview/hd.go) · [`skin/controls.go`](../../game/magic/skin/controls.go) · [`magicview/view.go`](../../game/magic/magicview/view.go)

## Library

### [Name resolution](../../dist/Coverage/index.html#check/index) · `index`

Logged name, key, fallback and source lookups. The catalogue and manual show the actual pictures.

[Metal log](../../dist/Coverage/logs/after/cards%2Cindex%2Ccatalogue%2Cmanual.txt) · [`probe_catalogue.go.txt`](../../macos/coverage/probe_catalogue.go.txt)

[`skin/controls.go`](../../game/magic/skin/controls.go) · [`skin/grimoire.go`](../../game/magic/skin/grimoire.go) · [`ui/hd_topics.go`](../../game/magic/ui/hd_topics.go)

### [Portraits, spells, items and effects](../../dist/Coverage/index.html#check/catalogue) · `catalogue`

Mapped 196 faces, 214 spells, 116 relics, 111 ability or item traits and 76 enchantments to source rectangles and pixel hashes. Equivalent traits can share a depiction.

[U01](../../dist/Coverage/after/U01.png) · 19 current, 19 paired · [Metal log](../../dist/Coverage/logs/after/cards%2Cindex%2Ccatalogue%2Cmanual.txt) · [`probe_catalogue.go.txt`](../../macos/coverage/probe_catalogue.go.txt)

[`skin/unit.go`](../../game/magic/skin/unit.go) · [`skin/grimoire.go`](../../game/magic/skin/grimoire.go) · [`skin/deeds.go`](../../game/magic/skin/deeds.go) · [`artifact/hd.go`](../../game/magic/artifact/hd.go) · [`skin/roster.go`](../../game/magic/skin/roster.go) · [`skin/relics.go`](../../game/magic/skin/relics.go) · [`skin/honors.go`](../../game/magic/skin/honors.go)

### [Help illustrations](../../dist/Coverage/index.html#check/manual) · `manual`

Recorded each of the 807 topic illustrations, including entries with no original artwork. Each plate keeps the help ID so duplicate headings can be disambiguated.

[T01](../../dist/Coverage/after/T01.png) · 21 current, 21 paired · [Metal log](../../dist/Coverage/logs/after/cards%2Cindex%2Ccatalogue%2Cmanual.txt) · [`probe_catalogue.go.txt`](../../macos/coverage/probe_catalogue.go.txt)

[`ui/hd_topics.go`](../../game/magic/ui/hd_topics.go) · [`ui/hd_help.go`](../../game/magic/ui/hd_help.go) · [`ui/hd_guidance.go`](../../game/magic/ui/hd_guidance.go) · [`cityview/hdart/population.go`](../../game/magic/cityview/hdart/population.go) · [`maplib/hdart/bonuses.go`](../../game/magic/maplib/hdart/bonuses.go)

### [Help pages](../../dist/Coverage/index.html#check/help) · `help`

Rendered all 807 valid topics. Reflowed text and costs, resolved duplicate spell headings, replaced obsolete directions and added scrolling for long content.

[H000](../../dist/Coverage/after/H000.png) · 807 current, 807 paired · [Metal log](../../dist/Coverage/logs/after/help.txt) · [`probe_help.go.txt`](../../macos/coverage/probe_help.go.txt)

[`ui/hd_help.go`](../../game/magic/ui/hd_help.go) · [`ui/hd_topics.go`](../../game/magic/ui/hd_topics.go) · [`ui/hd_guidance.go`](../../game/magic/ui/hd_guidance.go) · [`help/help.go`](../../game/magic/help/help.go)

## Magic

### [Casting pages and apprentice](../../dist/Coverage/index.html#check/books) · `books`

Checked every spread in the overland and battle casting lists, plus the apprentice view. Each spell has a specific painted symbol.

[O01](../../dist/Coverage/after/O01.png) · 24 current, 24 paired · [Metal log](../../dist/Coverage/logs/after/books.txt) · [`probe_help.go.txt`](../../macos/coverage/probe_help.go.txt)

[`spellbook/hd.go`](../../game/magic/spellbook/hd.go) · [`spellbook/spell.go`](../../game/magic/spellbook/spell.go) · [`game/game.go`](../../game/magic/game/game.go) · [`skin/grimoire.go`](../../game/magic/skin/grimoire.go)

### [Research and casting costs](../../dist/Coverage/index.html#check/study) · `study`

Checked research, learned spells, help and empty states. Aligned bonus preview rounding with the skill and mana actually spent. Added keyboard and pointer controls.

[MS01](../../dist/Coverage/after/MS01.png) · 20 current, 18 paired · [Metal log](../../dist/Coverage/logs/after/market%2Cstudy.txt) · [`probe_study.go.txt`](../../macos/coverage/probe_study.go.txt)

[`spellbook/hd.go`](../../game/magic/spellbook/hd.go) · [`spellbook/hd_power.go`](../../game/magic/spellbook/hd_power.go) · [`spellbook/spell.go`](../../game/magic/spellbook/spell.go)

### [Spell references and filters](../../dist/Coverage/index.html#check/library) · `library`

Checked costs, active filters, long descriptions, unknown entries and returning from help. Exposed a way to clear the filter.

[LR01](../../dist/Coverage/after/LR01.png) · 22 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/embassy%2Clibrary%2Cgrimoire.txt) · [`probe_study.go.txt`](../../macos/coverage/probe_study.go.txt)

[`spellbook/hd.go`](../../game/magic/spellbook/hd.go) · [`spellbook/spell.go`](../../game/magic/spellbook/spell.go)

### [Every spell description](../../dist/Coverage/index.html#check/grimoire) · `grimoire`

Turned the pages through the complete 214-spell reference and checked illustrated descriptions.

[GR01](../../dist/Coverage/after/GR01.png) · 29 current, 29 paired · [Metal log](../../dist/Coverage/logs/after/embassy%2Clibrary%2Cgrimoire.txt) · [`probe_study.go.txt`](../../macos/coverage/probe_study.go.txt)

[`spellbook/hd.go`](../../game/magic/spellbook/hd.go) · [`spellbook/spell.go`](../../game/magic/spellbook/spell.go) · [`skin/grimoire.go`](../../game/magic/skin/grimoire.go)

### [Item charges and casting skill](../../dist/Coverage/index.html#check/charges) · `charges`

Compared a free base-power Ice Bolt charge with one extra point of power. Verified the skill and charge balances on both paths.

[VA12](../../dist/Coverage/after/VA12.png) · 3 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/emergence%2Cvariants%2Ccharges.txt) · [`probe_variants.go.txt`](../../macos/coverage/probe_variants.go.txt)

[`spellbook/hd_power.go`](../../game/magic/spellbook/hd_power.go) · [`spellbook/spell.go`](../../game/magic/spellbook/spell.go) · [`combat/model.go`](../../game/magic/combat/model.go) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go)

### [Resurrection and wizard targets](../../dist/Coverage/index.html#check/casting) · `casting`

Replaced bitmap selection dialogs. Checked large hero lists, Spell Blast, Cruel Unminding, Drain Power, Subversion, Disjunction True and Spell Binding, including scrolling and feedback.

[W01](../../dist/Coverage/after/W01.png) · 16 current, 14 paired · [Metal log](../../dist/Coverage/logs/after/casting.txt) · [`probe_cast.go.txt`](../../macos/coverage/probe_cast.go.txt)

[`game/hd_target.go`](../../game/magic/game/hd_target.go) · [`game/cast-select-wizard.go`](../../game/magic/game/cast-select-wizard.go) · [`game/cast.go`](../../game/magic/game/cast.go)

### [Choose a ward](../../dist/Coverage/index.html#check/wards) · `wards`

Used the real Spell Ward event and illustrated choice dialog.

[MC01](../../dist/Coverage/after/MC01.png) · 1 current, 1 paired · [Metal log](../../dist/Coverage/logs/after/wards%2Ccombatui%2Ctargets.txt) · [`probe_selection.go.txt`](../../macos/coverage/probe_selection.go.txt)

[`game/cast.go`](../../game/magic/game/cast.go) · [`ui/hd_selection.go`](../../game/magic/ui/hd_selection.go) · [`skin/wards.go`](../../game/magic/skin/wards.go)

### [Overland spell animation](../../dist/Coverage/index.html#check/rituals) · `rituals`

Rendered distinct overland effects, including in-flight and completed states. Checked timing and callback counts for 27 casts against the original sequence lengths.

[L00](../../dist/Coverage/after/L00.png) · 39 current, 39 paired · [Metal log](../../dist/Coverage/logs/after/rituals%2Cglobals.txt) · [`probe_world.go.txt`](../../macos/coverage/probe_world.go.txt)

[`game/hd_ritual.go`](../../game/magic/game/hd_ritual.go) · [`game/hd_ritual.kage`](../../game/magic/game/hd_ritual.kage) · [`game/cast.go`](../../game/magic/game/cast.go)

### [Global enchantments](../../dist/Coverage/index.html#check/globals) · `globals`

Checked the portal sequence and individual enchantments. Distinguished Great Unsummoning and Death Wish.

[G01](../../dist/Coverage/after/G01.png) · 26 current, 26 paired · [Metal log](../../dist/Coverage/logs/after/rituals%2Cglobals.txt) · [`probe_world.go.txt`](../../macos/coverage/probe_world.go.txt)

[`game/cast.go`](../../game/magic/game/cast.go) · [`game/hd_discovery.go`](../../game/magic/game/hd_discovery.go) · [`skin/portal.go`](../../game/magic/skin/portal.go)

### [Countered spells](../../dist/Coverage/index.html#check/fizzle) · `fizzle`

Showed a single animated failure notice with the actual suppressing effect and the caster’s familiar.

[V03](../../dist/Coverage/after/V03.png) · 3 current, 3 paired · [Metal log](../../dist/Coverage/logs/after/watch%2Cfizzle%2Catlas.txt) · [`probe_world.go.txt`](../../macos/coverage/probe_world.go.txt)

[`game/game.go`](../../game/magic/game/game.go) · [`game/hd_target.go`](../../game/magic/game/hd_target.go)

## Relics

### [Create Artifact and Enchant Item](../../dist/Coverage/index.html#check/workshop) · `workshop`

Covered all ten item types, attributes, powers, spell charges, costs and naming. Separated catalog browsing from editing a crafted item.

[Q00](../../dist/Coverage/after/Q00.png) · 14 current, 13 paired · [Metal log](../../dist/Coverage/logs/after/workshop%2Cpaging%2Cvault.txt) · [`probe_workshop.go.txt`](../../macos/coverage/probe_workshop.go.txt)

[`artifact/hd_create.go`](../../game/magic/artifact/hd_create.go) · [`artifact/hd_catalog.go`](../../game/magic/artifact/hd_catalog.go) · [`artifact/create-artifact.go`](../../game/magic/artifact/create-artifact.go)

### [Browse and replace powers](../../dist/Coverage/index.html#check/paging) · `paging`

Traversed all 250 catalogue positions and verified that browsing kept the original item. Checked replacing a charged spell and returning to its page.

[Q13](../../dist/Coverage/after/Q13.png) · 10 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/workshop%2Cpaging%2Cvault.txt) · [`probe_workshop.go.txt`](../../macos/coverage/probe_workshop.go.txt)

[`artifact/hd_catalog.go`](../../game/magic/artifact/hd_catalog.go) · [`artifact/hd_create.go`](../../game/magic/artifact/hd_create.go) · [`artifact/catalog.go`](../../game/magic/artifact/catalog.go)

### [Vault and carried items](../../dist/Coverage/index.html#check/vault) · `vault`

Replaced the carried cursor with the actual relic. Checked pickup, placement, swap, blocked exit and safe close.

[QV01](../../dist/Coverage/after/QV01.png) · 5 current, 5 paired · [Metal log](../../dist/Coverage/logs/after/workshop%2Cpaging%2Cvault.txt) · [`probe_workshop.go.txt`](../../macos/coverage/probe_workshop.go.txt)

[`game/hd_heroes.go`](../../game/magic/game/hd_heroes.go) · [`game/vault.go`](../../game/magic/game/vault.go) · [`skin/pointer.go`](../../game/magic/skin/pointer.go)

### [Equipment and storage slots](../../dist/Coverage/index.html#check/storage) · `storage`

Checked occupied and empty equipment positions and item detail while moving between hero inventory and storage.

[MV01](../../dist/Coverage/after/MV01.png) · 8 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/ceremonies%2Cmementos%2Cstorage.txt) · [`probe_mementos.go.txt`](../../macos/coverage/probe_mementos.go.txt)

[`game/hd_heroes.go`](../../game/magic/game/hd_heroes.go) · [`artifact/hd.go`](../../game/magic/artifact/hd.go) · [`game/vault.go`](../../game/magic/game/vault.go)

### [Equipped hero detail](../../dist/Coverage/index.html#check/mementos) · `mementos`

Checked hero skills, actual relics, upkeep variations, item help and selection.

[MM01](../../dist/Coverage/after/MM01.png) · 10 current, 7 paired · [Metal log](../../dist/Coverage/logs/after/ceremonies%2Cmementos%2Cstorage.txt) · [`probe_mementos.go.txt`](../../macos/coverage/probe_mementos.go.txt)

[`unitview/hd_abilities.go`](../../game/magic/unitview/hd_abilities.go) · [`unitview/hd_stats.go`](../../game/magic/unitview/hd_stats.go) · [`artifact/hd.go`](../../game/magic/artifact/hd.go) · [`skin/honors.go`](../../game/magic/skin/honors.go)

### [Merchant, treasure and rewards](../../dist/Coverage/index.html#check/market) · `market`

Checked a learned spell, a charged offer, release outside a button, the vault, a full haul and an empty chest, plus choosing a unit or canceling.

[MH01](../../dist/Coverage/after/MH01.png) · 9 current, 9 paired · [Metal log](../../dist/Coverage/logs/after/market%2Cstudy.txt) · [`probe_market.go.txt`](../../macos/coverage/probe_market.go.txt)

[`game/hd_merchant.go`](../../game/magic/game/hd_merchant.go) · [`game/hd_treasure.go`](../../game/magic/game/hd_treasure.go) · [`game/hd_discovery.go`](../../game/magic/game/hd_discovery.go) · [`game/learn-spell.go`](../../game/magic/game/learn-spell.go)

### [Retorts and spellbooks](../../dist/Coverage/index.html#check/loot) · `loot`

Checked every retort and the five realm books. Empty treasure uses its own painting.

[F11](../../dist/Coverage/after/F11.png) · 5 current, 5 paired · [Metal log](../../dist/Coverage/logs/after/events%2Cloot.txt) · [`probe_setup.go.txt`](../../macos/coverage/probe_setup.go.txt)

[`game/hd_treasure.go`](../../game/magic/game/hd_treasure.go) · [`skin/deeds.go`](../../game/magic/skin/deeds.go) · [`skin/news.go`](../../game/magic/skin/news.go)

## Combat

### [Spells and volleys](../../dist/Coverage/index.html#check/battle) · `battle`

Exercised 63 projectile factories and three ranged attacks. Checked phase coverage and visible shader output for the new effects.

[X001](../../dist/Coverage/after/X001.png) · 73 current, 73 paired · [Metal log](../../dist/Coverage/logs/after/battle%2Cpointers%2Cfields.txt) · [`probe_battle.go.txt`](../../macos/coverage/probe_battle.go.txt)

[`combat/hd_flare.go`](../../game/magic/combat/hd_flare.go) · [`combat/hd_flare.kage`](../../game/magic/combat/hd_flare.kage) · [`combat/hd_spellfx.go`](../../game/magic/combat/hd_spellfx.go) · [`combat/hd_volley.go`](../../game/magic/combat/hd_volley.go) · [`combat/model.go`](../../game/magic/combat/model.go)

### [Action and spell cursors](../../dist/Coverage/index.html#check/pointers) · `pointers`

Kept the native pointer and displayed the current action, spell or item next to it. Checked placement near the HUD.

[XP01](../../dist/Coverage/after/XP01.png) · 8 current, 8 paired · [Metal log](../../dist/Coverage/logs/after/battle%2Cpointers%2Cfields.txt) · [`probe_battle.go.txt`](../../macos/coverage/probe_battle.go.txt)

[`combat/hd_pointer.go`](../../game/magic/combat/hd_pointer.go) · [`skin/pointer.go`](../../game/magic/skin/pointer.go) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go)

### [Battlefield terrain](../../dist/Coverage/index.html#check/fields) · `fields`

Checked the five landscapes on each plane. Verified the art chosen for each board.

[XB01](../../dist/Coverage/after/XB01.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/battle%2Cpointers%2Cfields.txt) · [`probe_battle.go.txt`](../../macos/coverage/probe_battle.go.txt)

[`combat/hd_meadow.go`](../../game/magic/combat/hd_meadow.go) · [`combat/hd_effects.go`](../../game/magic/combat/hd_effects.go)

### [Information, caster and revival](../../dist/Coverage/index.html#check/combatui) · `combatui`

Checked empty and populated information, the caster, revive and Animate Dead choices and the formation on the unit card.

[MC02](../../dist/Coverage/after/MC02.png) · 7 current, 7 paired · [Metal log](../../dist/Coverage/logs/after/wards%2Ccombatui%2Ctargets.txt) · [`probe_selection.go.txt`](../../macos/coverage/probe_selection.go.txt)

[`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go) · [`combat/hd_hud.go`](../../game/magic/combat/hd_hud.go) · [`combat/unit-view.go`](../../game/magic/combat/unit-view.go) · [`ui/hd_selection.go`](../../game/magic/ui/hd_selection.go)

### [Target selection](../../dist/Coverage/index.html#check/targets) · `targets`

Verified target actions and the intended unit returned by the illustrated picker.

[MC09](../../dist/Coverage/after/MC09.png) · 2 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/wards%2Ccombatui%2Ctargets.txt) · [`probe_selection.go.txt`](../../macos/coverage/probe_selection.go.txt)

[`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go) · [`ui/hd_selection.go`](../../game/magic/ui/hd_selection.go)

### [Orders and status effects](../../dist/Coverage/index.html#check/orders) · `orders`

Checked paths, Tab, targeting, cancellation, status and cast ribbons. Summarized overflowing badges. Fitted the card formation to its frame and labeled remaining moves. Tested Close on release and a click outside the card.

[XC01](../../dist/Coverage/after/XC01.png) · 22 current, 22 paired · [Metal log](../../dist/Coverage/logs/after/orders.txt) · [`probe_orders.go.txt`](../../macos/coverage/probe_orders.go.txt)

[`combat/hd_hud.go`](../../game/magic/combat/hd_hud.go) · [`combat/hd_status.go`](../../game/magic/combat/hd_status.go) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go) · [`combat/unit-view.go`](../../game/magic/combat/unit-view.go) · [`combat/hd_figure.go`](../../game/magic/combat/hd_figure.go)

### [Hero on the field](../../dist/Coverage/index.html#check/champion) · `champion`

Checked hero identity, selection and combat readout in the field renderer.

[XH01](../../dist/Coverage/after/XH01.png) · 2 current, 2 paired · [Metal log](../../dist/Coverage/logs/after/champion%2Cmuster.txt) · [`probe_muster.go.txt`](../../macos/coverage/probe_muster.go.txt)

[`combat/hd_figure.go`](../../game/magic/combat/hd_figure.go) · [`combat/hd_hud.go`](../../game/magic/combat/hd_hud.go)

### [All 196 formations](../../dist/Coverage/index.html#check/muster) · `muster`

Rendered every unit in idle, moving, striking and guarding states through the battle renderer. The model browser shows all eight headings and twelve poses.

[XF01I](../../dist/Coverage/after/XF01I.png) · 44 current, 44 paired · [Metal log](../../dist/Coverage/logs/after/champion%2Cmuster.txt) · [`probe_muster.go.txt`](../../macos/coverage/probe_muster.go.txt)

[`combat/hd_figure.go`](../../game/magic/combat/hd_figure.go) · [`combat/hdart/roster.tsv`](../../game/magic/combat/hdart/roster.tsv)

### [Fortifications and breaches](../../dist/Coverage/index.html#check/siege) · `siege`

Checked broken walls, a floating fortress, magic barriers, a vortex, mud and combined effects with the information overlay.

[B01](../../dist/Coverage/after/B01.png) · 6 current, 6 paired · [Metal log](../../dist/Coverage/logs/after/siege.txt) · [`probe_forces.go.txt`](../../macos/coverage/probe_forces.go.txt)

[`combat/hd_siege.go`](../../game/magic/combat/hd_siege.go) · [`combat/hd_effects.go`](../../game/magic/combat/hd_effects.go) · [`skin/weather.kage`](../../game/magic/skin/weather.kage) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go)

### [Summons rising onto a tile](../../dist/Coverage/index.html#check/emergence) · `emergence`

Followed all six combat summon events through targeting and their vertical reveal. Checked clipping and cleanup.

[XS01-01](../../dist/Coverage/after/XS01-01.png) · 31 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/emergence%2Cvariants%2Ccharges.txt) · [`probe_variants.go.txt`](../../macos/coverage/probe_variants.go.txt)

[`combat/hd_figure.go`](../../game/magic/combat/hd_figure.go) · [`combat/hd_spellfx.go`](../../game/magic/combat/hd_spellfx.go) · [`combat/combat-screen.go`](../../game/magic/combat/combat-screen.go) · [`combat/model.go`](../../game/magic/combat/model.go)

## Endings

### [Summoning scenes](../../dist/Coverage/index.html#check/arrivals) · `arrivals`

Checked the individual arrival paintings for 44 summonable creatures, three hero variants and an artifact.

[S34](../../dist/Coverage/after/S34.png) · 48 current, 48 paired · [Metal log](../../dist/Coverage/logs/after/arrivals.txt) · [`probe_forces.go.txt`](../../macos/coverage/probe_forces.go.txt)

[`summon/hd.go`](../../game/magic/summon/hd.go) · [`skin/scenes.go`](../../game/magic/skin/scenes.go) · [`summon/summon.go`](../../game/magic/summon/summon.go)

### [Capture, banishment and triumph](../../dist/Coverage/index.html#check/ceremonies) · `ceremonies`

Checked which wizard the image and text identify in each ceremony. Added a neutral captain when raiders defeat a wizard.

[CM01-018](../../dist/Coverage/after/CM01-018.png) · 25 current, 25 paired · [Metal log](../../dist/Coverage/logs/after/ceremonies%2Cmementos%2Cstorage.txt) · [`probe_ceremonies.go.txt`](../../macos/coverage/probe_ceremonies.go.txt)

[`banish/hd.go`](../../game/magic/banish/hd.go) · [`mastery/hd.go`](../../game/magic/mastery/hd.go) · [`skin/portal.go`](../../game/magic/skin/portal.go) · [`game/game.go`](../../game/magic/game/game.go) · [`summon/hd.go`](../../game/magic/summon/hd.go)

### [Globe terrain and longitude](../../dist/Coverage/index.html#check/planet) · `planet`

The two diagnostic images show the unwrapped campaign planets. Tested water and land at every square center, small islands and lakes, and two adjacent longitude periods. See E04 and E08 for the projected results.

[GP01](../../dist/Coverage/after/GP01.png) · 2 current, 0 paired · [Metal log](../../dist/Coverage/logs/after/planet.txt) · [`probe_variants.go.txt`](../../macos/coverage/probe_variants.go.txt)

[`maplib/hd_planet.go`](../../game/magic/maplib/hd_planet.go) · [`maplib/hdart/planet.kage`](../../game/magic/maplib/hdart/planet.kage) · [`game/hd_mastery.go`](../../game/magic/game/hd_mastery.go) · [`mastery/globe.kage`](../../game/magic/mastery/globe.kage)

### [Spell of Mastery and victory](../../dist/Coverage/index.html#check/crown) · `crown`

Checked the warning, vortex and solo preview as well as the player victory route. Fixed the standalone ending that could still show the original image.

[E05-060](../../dist/Coverage/after/E05-060.png) · 13 current, 13 paired · [Metal log](../../dist/Coverage/logs/after/crown.txt) · [`probe_forces.go.txt`](../../macos/coverage/probe_forces.go.txt)

[`mastery/hd.go`](../../game/magic/mastery/hd.go) · [`mastery/mastery.go`](../../game/magic/mastery/mastery.go) · [`game/hd_mastery.go`](../../game/magic/game/hd_mastery.go) · [`maplib/hd_planet.go`](../../game/magic/maplib/hd_planet.go)

### [Defeat and rival victory](../../dist/Coverage/index.html#check/ending) · `ending`

Exercised rival and player banishment, elimination and the rival’s victory. These are staged outcomes beyond the campaign journal.

[E01-049](../../dist/Coverage/after/E01-049.png) · 10 current, 10 paired · [Metal log](../../dist/Coverage/logs/after/ending.txt) · [`probe_forces.go.txt`](../../macos/coverage/probe_forces.go.txt)

[`banish/hd.go`](../../game/magic/banish/hd.go) · [`mastery/hd.go`](../../game/magic/mastery/hd.go) · [`game/hd_mastery.go`](../../game/magic/game/hd_mastery.go) · [`maplib/hd_planet.go`](../../game/magic/maplib/hd_planet.go) · [`banish/banish.go`](../../game/magic/banish/banish.go) · [`game/game.go`](../../game/magic/game/game.go)
