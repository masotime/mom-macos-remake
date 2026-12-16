# Master of Magic HD for macOS

A native Apple silicon version of Master of Magic Classic. It runs the Go engine on Metal through Ebitengine, with a 2560 × 1440 interface, painted terrain and cities, and animated units rendered from Blender models.

This standalone repository builds on the [Go engine by Jon Rafkind (Kazzmir) and contributors](https://github.com/kazzmir/master-of-magic/tree/8a1ec1d5347625ee56cb91f6382adc7031e0b0ee). The original Go module name and [BSD 3-Clause license](LICENSE) are preserved.

See the [Classic 1.31 rules audit](docs/rules/README.md) for gameplay comparisons, fixes and regression tests.

## What you need

**Bring your own English Classic game data.** This project was tested with the GOG release of Classic 1.31. The Mac packager reads the 101 `.LBX` archives in the original DOS directory. The engine uses them for content including spell definitions, strings, music, sounds and the opening cinematic. The game runs natively. If the English 1.31 `MAGIC.EXE` is present at build time, the packager reads the verified starting spell order into the private app bundle. The game never executes DOS code. With just the archives it uses random legal defaults for unfilled picks.

The repository includes the code, HD artwork, fonts, shaders, all 2,352 unit animation sheets, 196 editable unit scenes, the ramparts scene, Blender scripts and the opening restoration tools. Ordinary Git retrieves them all. The commercial archives, installers, movie frames, packaged apps, player profiles, saves and local screenshot galleries stay outside Git. The text placeholder `data/data/data.zip` contains no game data.

For the HD build, use an Apple silicon Mac, Apple command line tools, Go 1.27 or later and Python 3.11 or later. You can build and play with the checked-in renders without installing Blender. Keep the original data outside the repository.

## Build the latest version

Use Git with SHA-256 repository support. The original checkpoint used Git 2.56.1. Clone `main` for the game and all three studios. The historical tag `hd-checkpoint-2026-12-13` predates the studios. Set `MOM_DATA` to the directory containing `MAGIC.LBX`, `INTRO.LBX` and the other English Classic archives.

```sh
git clone https://github.com/masotime/mom-macos-remake.git
cd mom-macos-remake
export MOM_DATA="$HOME/Downloads/master_of_magic_classic/DOS"
python3 macos/with_go_cache.py sh -ec '
  go mod download
  go mod verify
  python3 macos/verify_assets.py
'
```

### Recreate the restored movie

For the full HD opening, run this once before packaging. The [restoration tool](macos/opening/bake.py) uses your own `INTRO.LBX`. It checks the model digest and writes 330 frames as 206 distinct images under the ignored `.build/opening/` directory. These commands use [uv](https://docs.astral.sh/uv/) and the [Real-ESRGAN x4plus model](https://github.com/xinntao/Real-ESRGAN/releases/tag/v0.1.0). Python and the model are only needed at build time.

```sh
mkdir -p .build/opening
uv venv --python 3.11 .build/opening/.venv
uv pip install --python .build/opening/.venv/bin/python torch==2.15.0 numpy==2.4.6 pillow==13.0.0
curl -fL --proto '=https' --proto-redir '=https' \
  https://github.com/xinntao/Real-ESRGAN/releases/download/v0.1.0/RealESRGAN_x4plus.pth \
  -o .build/opening/RealESRGAN_x4plus.pth
.build/opening/.venv/bin/python macos/opening/bake.py --data "$MOM_DATA"
```

Skipping this step leaves a playable HD game with live scaling of the original opening. You can recreate the higher-detail version and rebuild later.

### Package and launch

```sh
python3 macos/with_go_cache.py python3 macos/build.py --hd --data "$MOM_DATA"
open "dist/Master of Magic HD.app"
```

The builder signs four arm64 apps in `dist/`. [**Map Studio**](macos/studios/README.md#map-studio) generates and paints both campaign planes, including nodes, resources, lairs, linked towers and starting cities.

**Cutscene Studio** previews spell discoveries and [outpost founding](macos/studios/README.md#outpost-landscapes). Compare nine terrains across both planes. **Combat Studio** previews units, formations, attacks and [combat effects](macos/studios/README.md#combat-effects). Press **/** to find a spell or **T** to play through the selected list. Open either app directly, pick a scene and drag the timeline. See [studio controls, timing and sources](macos/studios/README.md) for details.

The game uses the optional GOG icon if `gog_master_of_magic_2.0.0.3.sh` is next to the DOS directory. All three apps contain licensed files. Keep them private.

To verify a full restoration, quit the game and run the following checks. They compare the artwork and restored movie with the recorded hashes, check the signature and the 101 copied archives, and run the opening through to the main menu in an isolated background process. The movie hashes describe the tested Apple silicon build. Different inference hardware can produce different pixels.

```sh
python3 macos/with_go_cache.py sh -ec '
  python3 macos/verify_assets.py --app "dist/Master of Magic HD.app" --studios
  python3 macos/coverage/check_bundle.py --data "$MOM_DATA" --background --menu-only
  go test -mod=readonly ./game/magic/... ./lib/... ./macos/...
'
```

## Playing and developing

The movie leads to the main menu. Choose **New Game → OK → Custom** to create a wizard. New Game remembers confirmed settings. Completed custom wizards appear under **Saved Presets** with their original spell picks. Ten starting books in a realm unlock all 40 spells.

To play a world you painted, save it in [**Map Studio**](macos/studios/README.md#map-studio), then choose **New Game → Campaign map** in the HD game. Both planes appear in the preview. Marked capital sites take priority on each wizard’s home plane. The game finds places for the remaining wizards.

Back up `~/Library/Application Support/Master of Magic HD/` separately for personal maps, saves, settings and wizard presets. Rebuilding the project cannot recover those files.

| Task | Reference |
| --- | --- |
| Controls, startup and game options | [Mac guide](macos/README.md) · [Startup](macos/opening/README.md) · [Bookshelves](macos/opening/options.md) |
| Map controls, city budgets and empire income | [Gameplay guide and regression checks](macos/coverage/gameplay.md) |
| Generate, edit and save both planes | [Map Studio](macos/studios/README.md#map-studio) |
| Preview spells, settlers and combat units | [Cutscene Studio and Combat Studio](macos/studios/README.md) |
| Unit cards, saves, movement and earlier animations | [Playtest changes and checks](docs/rules/field-notes.md) |
| Wizard presets and research | [Presets](macos/opening/presets.md) · [Classic spellbook rules](macos/opening/spellbooks.md) |
| Find or change artwork | [Art guide](macos/art/README.md) · [Runtime asset inventory](macos/coverage/assets.tsv) |
| Edit unit models and animations | [Blender guide](macos/art/figure/README.md) · [Scene inventory](macos/art/figure/scenes.tsv) · [Unit roster](game/magic/combat/hdart/roster.tsv) |
| Run repeated builds and tests | [Temporary Go build cache](macos/coverage/README.md#keeping-the-go-build-cache-small) |
| Review previous work | [Standard campaign](docs/rules/campaign.md) · [Earlier sample](macos/playtest/journal.md) · [Graphics changes](macos/coverage/changes.md) · [Screen guide](macos/coverage/guide.md) |

Some development notes link to local `dist/` galleries and private test campaigns. These are historical references. The reconstruction steps above run without them.

## Credits

The [upstream project](https://github.com/kazzmir/master-of-magic) and its contributors provide the game engine. This macOS edition adds the Mac packaging, HD presentation, art pipeline, wizard and other gameplay changes. The local [Ebiten UI](ebitenui/LICENSE) dependency is included because `go.mod` uses it directly. The repository retains the [Alegreya](lib/font/Alegreya-OFL.txt) and [Cinzel](game/magic/game/hdart/Cinzel-OFL.txt) license notices. The optional [ReMoM comparison tool](macos/reference.py) is separate from the HD build.
