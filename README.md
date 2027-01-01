# Master of Magic HD for macOS

A native Apple silicon version of Master of Magic Classic. It runs the Go engine on Metal through Ebitengine, with a 2560 × 1440 interface, painted terrain and cities, animated units and a [3D opening cinematic](macos/opening/cinema/README.md) rendered in Blender.

This standalone repository builds on the [Go engine by Jon Rafkind (Kazzmir) and contributors](https://github.com/kazzmir/master-of-magic/tree/8a1ec1d5347625ee56cb91f6382adc7031e0b0ee). The original Go module name and [BSD 3-Clause license](LICENSE) are preserved.

[1.31 gameplay audit results](docs/rules/audit-results.md) · [Find a check by topic](docs/rules/byte-match-index.md) · [Rules and campaign journals](docs/rules/README.md)

## What you need

**Bring your own English Classic game data.** This project was tested with the GOG release of Classic 1.31. The Mac packager reads the 101 `.LBX` archives in the original DOS directory. The engine uses them for content including spell definitions, strings, music, sounds and the opening cinematic. The game runs natively. If the English 1.31 `MAGIC.EXE` is present at build time, the packager reads the verified starting spell order into the private app bundle. The game never executes DOS code. With just the archives it uses random legal defaults for unfilled picks.

The repository includes the code, HD artwork, fonts, shaders, all 2,352 unit animation sheets, 196 editable unit scenes, the ramparts scene, Blender scripts, the new silent 3D shots and the original opening restoration tools. Ordinary Git retrieves them all. The commercial archives, installers, extracted frames, recordings, mixed movie, packaged apps, player profiles, saves and local screenshot galleries stay outside Git. The text placeholder `data/data/data.zip` contains no game data.

For the compact HD build, use an Apple silicon Mac running macOS 14 or later, Apple command line tools, Go 1.27 or later and Python 3.11 or later. The packager uses `cjxl`, `dwebp`, libwebp and `pkg-config`. Install the build tools with `brew install jpeg-xl webp pkgconf`. The signed apps use macOS ImageIO and AVFoundation for playback. They run without Homebrew or Blender. Keep the original data outside the repository.

## Build the latest version

Use Git with SHA-256 repository support. The original checkpoint used Git 2.56.1. Clone `main` for the game and all four studios. The historical tag `hd-checkpoint-2026-12-13` predates the studios. Set `MOM_DATA` to the directory containing `MAGIC.LBX`, `INTRO.LBX` and the other English Classic archives.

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

### The opening cinematic

The HD build for the tested Classic 1.31 edition includes a 71.83-second opening at 2560 × 1440 and 30 fps. The [cuts and effects follow the full score](macos/opening/cinema/sync.md), including its final chord. Packaging joins 13 project-rendered shots and mixes the original voices, effects and music from your installation into the private game bundle. You can skip straight to [Package and launch](#package-and-launch). See [the opening guide](macos/opening/cinema/README.md) to export a private preview or edit a scene.

<details>
<summary>Optional restoration of the original opening frames</summary>

The compact build omits the extra restoration when it includes the verified 3D opening. To include both, run this once and then package with `--hd --original-art`. The [restoration tool](macos/opening/bake.py) uses your own `INTRO.LBX`. It checks the model digest and writes 330 frames as 206 distinct images under the ignored `.build/opening/` directory. These commands use [uv](https://docs.astral.sh/uv/) and the [Real-ESRGAN x4plus model](https://github.com/xinntao/Real-ESRGAN/releases/tag/v0.1.0). Python and the model are only needed at build time.

```sh
mkdir -p .build/opening
uv venv --python 3.11 .build/opening/.venv
uv pip install --python .build/opening/.venv/bin/python torch==2.15.0 numpy==2.4.6 pillow==13.0.0
curl -fL --proto '=https' --proto-redir '=https' \
  https://github.com/xinntao/Real-ESRGAN/releases/download/v0.1.0/RealESRGAN_x4plus.pth \
  -o .build/opening/RealESRGAN_x4plus.pth
python3 macos/with_go_cache.py .build/opening/.venv/bin/python macos/opening/bake.py --data "$MOM_DATA"
```

If a different edition or an unavailable decoder requires the original movie, playback uses a matching restoration if available and live scaling otherwise.

</details>

### Package and launch

```sh
python3 macos/with_go_cache.py python3 macos/build.py --hd --data "$MOM_DATA"
open "dist/Master of Magic HD.app"
```

The default HD build converts the checked-in artwork to [JPEG XL and HEVC with alpha](docs/distribution.md#macos-hd-build). It reuses unchanged, hash-checked files from the last compact game bundle. Keep the original images, Blender projects and WebP reels in the checkout for development. Source runs still use those files directly.

For [spoken wizard dialogue](macos/voices/README.md), put the private English voice banks in `.build/voices/WizardVoices/` before packaging. The remaster plays them offline. Use **Voice** in Settings to adjust speech independently of music. Builds without the banks keep the written dialogue.

To package the original artwork for development, run `python3 macos/with_go_cache.py python3 macos/build.py --hd --original-art --data "$MOM_DATA"`. This option keeps the macOS 13 deployment target and skips the codec tools. Both modes publish to the same app names. Switching back to compact mode after an original-art build re-encodes the assets.

The builder signs five arm64 apps in `dist/`. [**Map Studio**](macos/studios/README.md#map-studio) generates and paints both campaign planes, including nodes, resources, lairs, linked towers and starting cities.

**Cutscene Studio** previews spell discoveries, [summoning](macos/studios/README.md#summoning), [outpost founding](macos/studios/README.md#outpost-landscapes), [banishment](macos/studios/README.md#banishment) and [the Spell of Mastery](macos/studios/README.md#mastery-and-apparitions). Pause a scene to compare the fourteen wizards in motion, inspect a close-up or change the landscape. **Combat Studio** previews units, formations, attacks and [combat effects](macos/studios/README.md#combat-effects). Press **/** to find a spell or **T** to play through the selected list. Open either app directly, pick a scene and drag the timeline. See [studio controls, timing and sources](macos/studios/README.md) for details.

[**Diplomacy Studio**](macos/studios/README.md#diplomacy-studio) plays a chosen line with the animated wizard and the game's audience music. Press **/** to find a line and **T** to hear it across the cast. Choose a fixed theme to compare voices against the same music.

The game uses the optional GOG icon if `gog_master_of_magic_2.0.0.3.sh` is next to the DOS directory. All five apps contain licensed files. Keep them private.

To verify the HD build, run the following checks. They compare the artwork, assembled movie and any optional restoration with recorded hashes, check the signature and the 101 copied archives, and run the opening through to the main menu in an isolated background process. Optional restoration hashes can differ across inference hardware.

```sh
python3 macos/with_go_cache.py sh -ec '
  python3 macos/verify_assets.py --app "dist/Master of Magic HD.app" --studios
  python3 macos/coverage/check_bundle.py --data "$MOM_DATA" --background --menu-only --out "$(mktemp -d)"
  go test -mod=readonly ./game/magic/... ./lib/... ./macos/...
'
```

For the compact build, [check the native decoders against the development assets](docs/distribution.md#repeating-the-mac-checks) to verify colors, alpha, timing and random access.

## Playing and developing

The movie leads to the main menu. Choose **New Game → OK → Custom** to create a wizard. New Game remembers confirmed settings. Completed custom wizards appear under **Saved Presets** with their original spell picks. Ten starting books in a realm unlock all 40 spells.

To play a world you painted, save it in [**Map Studio**](macos/studios/README.md#map-studio), then choose **New Game → Campaign map** in the HD game. Both planes appear in the preview. Marked capital sites take priority on each wizard’s home plane. The game finds places for the remaining wizards.

Back up `~/Library/Application Support/Master of Magic HD/` separately for personal maps, saves, settings and wizard presets. Rebuilding the project cannot recover those files.

| Task | Reference |
| --- | --- |
| Controls, startup and game options | [Mac guide](macos/README.md) · [Startup](macos/opening/README.md) · [Bookshelves](macos/opening/options.md) |
| Map controls, town growth, unit stats and magic income | [Gameplay guide](macos/coverage/gameplay.md) · [Focused graphics checks](macos/coverage/README.md#towns-books-summons-and-conquest) |
| Deliberate rule changes from Classic 1.31 | [Deliberate changes and their regression tests](docs/rules/deviations.md) |
| Generate, edit and save both planes | [Map Studio](macos/studios/README.md#map-studio) |
| Preview spells, settlers and combat units | [Cutscene Studio and Combat Studio](macos/studios/README.md) |
| Compare wizard dialogue, names and music | [Diplomacy Studio](macos/studios/README.md#diplomacy-studio) |
| Unit cards, saves, movement and earlier animations | [Playtest changes and checks](docs/rules/field-notes.md) |
| Wizard presets and research | [Presets](macos/opening/presets.md) · [Classic spellbook rules](macos/opening/spellbooks.md) |
| Find or change artwork | [Art guide](macos/art/README.md) · [Runtime asset inventory](macos/coverage/assets.tsv) |
| Compare the fourteen wizards or rebuild a scene | [Cast, camera angles and animation](macos/art/stage/conquest/README.md) |
| Review or change the opening | [Shots, lighting, audio and playback](macos/opening/cinema/README.md) |
| Edit unit models and animations | [Blender guide](macos/art/figure/README.md) · [Scene inventory](macos/art/figure/scenes.tsv) · [Unit roster](game/magic/combat/hdart/roster.tsv) |
| Run repeated builds and tests | [Temporary Go build cache](macos/coverage/README.md#keeping-the-go-build-cache-small) |
| Review previous work | [Merlin expedition](docs/rules/merlin.md) · [Standard campaign](docs/rules/campaign.md) · [Earlier sample](macos/playtest/journal.md) · [Graphics changes](macos/coverage/changes.md) · [Screen guide](macos/coverage/guide.md) |

Some development notes link to local `dist/` galleries and private test campaigns. These are historical references. The reconstruction steps above run without them.

## Credits

The [upstream project](https://github.com/kazzmir/master-of-magic) and its contributors provide the game engine. This macOS edition adds the Mac packaging, HD presentation, art pipeline, wizard and other gameplay changes. The local [Ebiten UI](ebitenui/LICENSE) dependency is included because `go.mod` uses it directly. The repository retains the [Alegreya](lib/font/Alegreya-OFL.txt) and [Cinzel](game/magic/game/hdart/Cinzel-OFL.txt) license notices. The optional [ReMoM comparison tool](macos/reference.py) is separate from the HD build.
