# Tactical formations and battlefields

The macOS HD game embeds the finished renders under `game/magic/combat/hdart`.
Blender runs only when making art. The render scripts use Cycles on the CPU with a fixed
orthographic camera. They start a fresh scene, so run them in a separate Python
process from your interactive Blender session.

## Rebuild

Run from the repository root. The tested setup on Apple silicon uses Blender
4.5.9 LTS through its Python 3.11 module. The optional installation below stays
in the build directory.

```sh
uv pip install --python "$(command -v python3.11)" --target .build/bpy --only-binary :all: 'bpy==4.5.9'
export PYTHONPATH="$PWD/.build/bpy"
python3.11 macos/art/figure/spearmen.py --preview
python3.11 macos/art/figure/meadow.py --preview
```

Previews write to `.build/figure`. The character preview covers rest and full
extension in all eight directions. Omit `--preview` to write the finished sheets
directly to the game source tree, then run the combat tests and rebuild the HD app.

```sh
python3.11 macos/art/figure/spearmen.py
python3.11 macos/art/figure/meadow.py
python3 macos/with_go_cache.py sh -ec '
  go test -count=1 -mod=readonly ./game/magic/combat ./game/magic/unitview
  python3 macos/build.py --hd
'
```

## Current HD roster

The [scene inventory](scenes.tsv) maps each roster model to its editable Blender file and records its SHA-256, geometry and animation counts. The [scenes folder](scenes/) contains the character scenes and the ramparts. The original guard remains in [sun-guard.blend](sun-guard.blend). These are editable copies of the source scenes. Procedural bakes write their own working files under `.build/figure`. Keep edits to a scene separately from the generated working files.

Use [roster.tsv](../../../game/magic/combat/hdart/roster.tsv) to go from an archive and index to one of 196 distinct models. The [model viewer](../../../dist/Coverage/index.html#model/guard) lets you choose any facing, pose and action, see the raw render at its original size, then find that company on the battlefield. [The placements table](../../coverage/formations.tsv) links each of the 784 board placements to its recipe, formation coordinates and production preview where applicable.

[bake.py](bake.py) accepts a model, a recipe name without the extension or `all`. Each model runs in a fresh Blender process. Rendered previews stay under `.build/figure`. Full bakes replace the corresponding embedded PNGs. Use `--resume` only for an interrupted bake, because it skips valid PNG sets even when the recipe changed. The last command below checks the existing files with ordinary Python, without invoking Blender.

```sh
python3.11 macos/art/figure/bake.py guard gunther --preview
python3.11 macos/art/figure/bake.py gunther
python3.11 macos/art/figure/bake.py all --verify
```

The original 25 roles remain part of the roster. The following six recipes supply the other 171. [atelier.py](atelier.py) provides shared geometry and materials. The unit key determines a specific silhouette, equipment and animation. For a new unit, add its portrait, a unique model name, its recipe and the appropriate rest cycle. Then bake the model, run the combat tests and inspect the formation at game scale.

| Recipe | Models | Contents |
| --- | ---: | --- |
| [companies.py](companies.py) | 74 | Racial infantry, cavalry, ranged and other companies |
| [champions.py](champions.py) | 32 | Named heroes beyond the earlier roster |
| [summons.py](summons.py) | 24 | Summoned units |
| [menagerie.py](menagerie.py) | 20 | Creatures and unusual silhouettes |
| [caravans.py](caravans.py) | 14 | Settler wagons, drivers, pennants and teams |
| [vessels.py](vessels.py) | 6 | Boats and siege equipment |

## Earlier campaign additions

The 24 roles below use the same sheet format as the guard. Run each script as a fresh process with the Python module configured above. The first argument selects a role except for the single-role Wyvern script. Omit `--preview` to bake all 12 poses. Source geometry, colors and motion are in the Python files.

| Script | Roles |
| --- | --- |
| [formation.py](formation.py) | `amazon`, `bear`, `blade`, `brax`, `courser`, `crest`, `elven`, `ghoul`, `halberd`, `hammer`, `knight`, `lizard`, `mage`, `paladin`, `priest`, `raider`, `ranger`, `rider`, `shuri` |
| [spirits.py](spirits.py) | `guardian`, `magicspirit`, `sprite` |
| [wraiths.py](wraiths.py) | `shadow`, `skeleton` |
| [wyvern.py](wyvern.py) | `wyvern` |

```sh
python3.11 macos/art/figure/formation.py paladin --preview
python3.11 macos/art/figure/spirits.py sprite --preview
python3.11 macos/art/figure/wraiths.py shadow --preview
python3.11 macos/art/figure/wyvern.py --preview
python3.11 macos/art/figure/meadow.py tundra --preview
```

[FormationFor](../../../game/magic/unitview/hd_figure.go) maps the unit archive and index to a model. Different races can share a unit name. [The atlas test](../../../game/magic/unitview/hd_atlas_test.go) checks the facing cells, animation and margins. See B45–B65 and B110–B138 in the [atlas](../../../dist/Playtest/index.html) for in-game comparisons.

## Magic and Guardian Spirits

[spirits.py](spirits.py) builds the two shrouds from the same cloth profile. The Guardian has a broader hem, a gold chain and a banner-colored clasp. Edit [Magic Spirit](scenes/magicspirit.blend) and [Guardian Spirit](scenes/guardian.blend) in separate scenes. Check the floating movement cycle and the idle pose used on the [unit card](../../../game/magic/unitview/hd_figure.go). The [field notes](../../../docs/rules/field-notes.md) describe the temple check.

## Edit the original guard

The [editable source scene](sun-guard.blend) is saved alongside this guide. A full procedural bake also creates `.build/figure/sun-guard.blend`. Save a
copy outside the build directory before editing. All eight directions share
one mesh and its animated shape keys. To render the copy without regenerating
the mesh, use the same Python setup and supply the path to your edited scene.

```sh
python3.11 macos/art/figure/spearmen.py --scene my-guard.blend --preview
python3.11 macos/art/figure/spearmen.py --scene my-guard.blend
```

The atlas uses four columns and two rows ordered clockwise from north.
Each transparent 280 × 210 cell has its ground anchor at (140, 168).
Leave a two-pixel clear margin on every side for linear filtering.
Keep saturated green for the dyed cloth, plume, pennon and shield enamel.
The game remaps it to the six banner colors while preserving light and shade.

| Blender frames | Sheets | Action |
| --- | --- | --- |
| 1 | 00 | Standing |
| 2–7 | 01–06 | March |
| 8–11 | 07–10 | Melee, with contact on frame 10 |
| 12 | 11 | Defend |

[guardPose](../../../game/magic/combat/hd_figure.go) and [DrawFormation](../../../game/magic/unitview/hd_figure.go) select and shade the HD cells. Ground units rest at 00. The 34 airborne and five hovering models cycle 01–06 at five ticks per pose. The three seagoing models use eight ticks. A moving unit uses four ticks. Sleep and webs hold rest. Pose 09 in a melee spans the damage tick. The renderer dims partially visible units, desaturates sleepers, clips rising summons at ground level, retains the surviving figure count and paints enchantments below the figures. The gallery's animation player is a pose viewer. Use the linked battlefield scenes for the actual game projection and banner colors.

## Edit the landscape

`meadow.py` creates a seeded 3936 × 2112 grass texture and a separate transparent
atlas of five trees and five rock clusters. Each scenery cell is 180 × 180 with
its ground anchor at (90, 138). The live game projects the grass onto the board
and draws the grid, highlights, obstacles and units separately. Select `upland`, `desert`, `tundra` or `sea` as the first argument for the other boards. The sea uses no tree or rock atlas. See [the landscape renderer](../../../game/magic/combat/hd_meadow.go) for terrain selection, town roads and prop placement. [ramparts.py](ramparts.py) renders the straight wall, gate, breach and tower. [Siege code](../../../game/magic/combat/hd_siege.go) places them among figures and magic barriers. [The combat checks](../../../dist/Coverage/index.html#check/siege) include layered effects, destruction and a floating fortress.
