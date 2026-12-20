# Overworld terrain

The text files in this folder and the later prompts linked below record the artwork generated with ImageGen. The [PNG originals](../../../game/magic/maplib/hdart/) are the sources for development and packaging. No image service is needed to build or play.

The [map renderer](../../../game/magic/maplib/hd_terrain.go) keeps the game's logical tile positions. It sends a grid of water depth, river locations and climate to the [Kage shader](../../../game/magic/maplib/hdart/landscape.kage). That shader blends the meadow and ocean textures in world coordinates. Rivers and coastlines follow this grid, with some variation along the banks. The rendered bank is an approximation. The tile under the cursor still determines movement.

The renderer places the transparent sheets over the surface in depth order. Each sprite varies deterministically with its position.

| Sheet | Columns × rows | Contents |
| --- | --- | --- |
| [Relief](relief.txt) | 3 × 3 | Woodland, mountains, hills, marsh and volcano |
| [Sites](sites.txt) | 3 × 3 | Encounters, towers and magic nodes |
| [Resources](resources.txt) | 4 × 3 | Eleven resource bonuses in game enum order. The last cell retains the unused tree illustration |

## Rolling hills

Each plane has a painting of connected ridges and a continuous slope texture for broad interiors. The originals are full-resolution PNGs. The older hill cutouts on the relief sheets are retired.

| Plane | Painting | Generation prompt |
| --- | --- | --- |
| Arcanus | [Grassy downland](../../../game/magic/maplib/hdart/downland.png) | [downland.txt](downland.txt) |
| Arcanus | [Ridges](../../../game/magic/maplib/hdart/arcanus_hills.png) | [arcanus_hills.txt](arcanus_hills.txt) |
| Myrror | [Flowering moorland](../../../game/magic/maplib/hdart/moorland.png) | [moorland.txt](moorland.txt) |
| Myrror | [Ridges](../../../game/magic/maplib/hdart/myrror_hills.png) | [myrror_hills.txt](myrror_hills.txt) |

The slope textures were made from text with ImageGen. For the two ridge sheets, the input was an original shaded layout rendered with those textures and light from the upper left. Each 5 × 5 sheet was painted as one landscape. To replace it, preserve the paths below, the bare ground at the upper left and the scale of the crossings. The [cell table](../../../game/magic/maplib/hd_hills.go) uses north = 8, east = 4, south = 2 and west = 1.

```text
 ┌┬──┐      6  7  5  5  3
 ├┤•╷│     14 11  0  2 10
 └┼╴││     12 15  1 10 10
 •╵•││      0  8  0 10 10
 ╶──┴┘      4  5  5 13  9
```

The two long runs on each axis provide six crossings for shared edges. Both halves of each join use the same crossing, chosen in world coordinates. For an isolated hill the three cells marked with dots provide different silhouettes. Inside a solid group the slope texture takes over at the shared corners.

To check the [slope shader](../../../game/magic/maplib/hdart/hills.kage) in [Map Studio](../../studios/README.md#map-studio), start on grass. Paint a long north–south run of hills and add a side branch, an isolated hill and a mountain in the middle of the run. Remove one hill and undo. Check that the flanks follow the edit, that the brushwork stays fixed as you zoom, and that the magnifier agrees with the canvas. Repeat on the other plane. The terrain probe also renders these joins in the gameplay view at longitude zero.

## Additions after the campaign

| Sheets and prompts | New cells | Purpose |
| --- | ---: | --- |
| [Highlands](../prompts/highlands.txt) and [marshes](../prompts/marshes.txt) | 24 | Arcanus woods, peaks, hills, marshes, volcanoes, sand and snow |
| [Faewood](../prompts/faewood.txt) and [nether](../prompts/nether.txt) | 24 | Myrror relief and vegetation |
| [Crossings](../prompts/crossings.txt) | 9 | Arcanus landmarks, sand and snow. The superseded tower art stays on the sheet |
| [Rift](../prompts/rift.txt) | 12 | Myrror sites and the guarded and open tower pair used on both planes |
| [Boroughs](../prompts/boroughs.txt), [arbours](../prompts/arbours.txt) and [stockades](../prompts/stockades.txt) | 36 | Each architecture has an outpost, five sizes with and without walls and an island base |

For each plane, [land.go](../../../game/magic/maplib/hdart/land.go) assembles the feature pools and a table of encounters. [sheets.go](../../../game/magic/maplib/hdart/sheets.go) cuts the artwork and selects the settlement. The [city renderer](../../../game/magic/game/hd_settlement.go) places the flag and name. [track.kage](../../../game/magic/maplib/hdart/track.kage) draws the road connections and [node.kage](../../../game/magic/maplib/hdart/node.kage) draws node effects. Reusing painted sources keeps the same tile stable as the camera moves. Two samples of the ground texture and multiple variants per feature break up repetitions.

[The coast test](../../coverage/coast.go.txt) reads the shader's land and water classification on both planes at four scales. In [the measurements](../../../dist/Coverage/coast.tsv) the largest difference from a tile edge dropped from 0.241 to 0.087 tile. No disagreement crossed the inner 10% buffer in those cases. Rivers count as traversable land, so this comparison omits river tiles. The final foam, sand and wave colors can still extend across the boundary. Inspect [the terrain cases](../../../dist/Coverage/index.html#check/terrain) and [landmark cases](../../../dist/Coverage/index.html#check/sites) for the complete image.

When replacing a sheet, check the transparent gutters in the new PNG and adjust the cut coordinates in `hdart/land.go`, `hdart/sheets.go` or `hdart/bonuses.go`. The rows have slightly different heights. Use `python3 macos/with_go_cache.py go test -mod=readonly ./game/magic/maplib` to check the sheet layout, shader compilation and terrain updates. Check the result in play at the coast, at the wrapping map edge and at different zoom levels.

## Magic nodes

[ReMoM’s reconstruction of the map routine](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/MainScr_Maps.c#L2827-L2890) staggers sparkles across the melded tiles and picks their color from the owner's banner. The HD [node renderer](../../../game/magic/maplib/hd_nodes.go) and [shader](../../../game/magic/maplib/hdart/node.kage) generate the light procedurally. A wild node has a realm-colored glint confined to its own tile. A meld uses the owner's color everywhere in the saved zone, including the center. The guardian rim and warp spiral stay at the source.

The [gameplay map](../../../game/magic/maplib/map.go) draws the lights after terrain and before cities, army portraits, routes and fog. The camera includes nodes up to two squares outside the viewport so a visible aura keeps animating as its source scrolls away. The sidebar minimap uses the terrain pass alone. [Map Studio](../../studios/README.md#map-studio) previews the same shader on a temporary copy of each node. Its optional **Auras** grid still identifies the underlying realms.

For a visual regression check, compare [terrain probe](../../coverage/probe_terrain.go.txt) frames Z03 and Z04 on Arcanus, then Z13 and Z14 on Myrror. The guarded landmarks in the top row should sparkle only at their centers. The lower row exercises the five banners, guardian rims and warped nodes. [Unit tests](../../../game/magic/maplib/hd_nodes_test.go) check the exact footprint and colors on either side of a meld.

## Damaged ground

The [corruption pass](../../../game/magic/maplib/hd_corruption.go) applies [ash and veins](../../../game/magic/maplib/hdart/corruption.kage) over the existing landscape and its deposits. It reuses the terrain noise texture. See [Corruption and deposits](../../../docs/rules/map-feedback.md#corruption-and-deposits) for the layer order and comparison cases.

## The ending globes

[The ending](../../../game/magic/game/hd_mastery.go) renders the two complete worlds once each, at 4096 × 2048, then filters them to 2048 × 1024. [The planet input](../../../game/magic/maplib/hd_planet.go) encodes coverage, elevation and moisture. [The terrain shader](../../../game/magic/maplib/hdart/planet.kage) produces a continuous map that [the globe shader](../../../game/magic/mastery/globe.kage) rotates. At this distance tiny forest and settlement sprites would form a distracting repeated grid. The playable map keeps its own detail and hit testing.

[The diagnostic](../../coverage/planet.go.txt) compares the land and water decision with the terrain at every tile center. It tests two 100 × 100 maps, two 16 × 16 stress cases and longitude wrapping. View [the flat maps](../../../dist/Coverage/index.html#check/planet), [the rival ending](../../../dist/Coverage/index.html#frame/E04-140) and [the player ending](../../../dist/Coverage/index.html#frame/E08-140).


The painted edge and pointer hit area serve different purposes. [The selection test](../../../game/magic/game/hd_hud_test.go) sweeps the axes with settled and moving cameras at every supported HD zoom. [The paired frames](../../../dist/Coverage/index.html#check/picking) show the exact pixel at which the label, outline and selected square switch sides. The hover outline follows the clickable square even where waves or a sand bank cross it.
