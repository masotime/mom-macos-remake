# The chamber cast

[Merlin through Kali](wardrobe.py) follow `data.WizardBase` in order. Each actor has five separate 30 fps Blender performances. The release uses their transparent Cycles renders in the live compositor. The camera and costume are baked, while the wizard pairing, spell, realm, rarity, familiar, audio, skips and effects are chosen by the game.

| Take | Angle and movement | First and last visible game ticks at 60 Hz | Render | Playback |
| --- | --- | --- | --- | --- |
| study | Read the page, open the hands, look into the light and raise the book hand on the crescendo | 14–424 | 896 × 896, Merlin at 1280 × 1280 | 206 frames at 672 × 672 |
| defend | Watch, brace, shield the face, recoil, then rise. Raiders stop before the recoil | 0–342 | 720 × 972 | 172 frames at 560 × 756 |
| cast | Approach from behind the guards, extend the hand, discharge, lower the arm | 53–447 | 1024 × 1248 | 198 frames at 896 × 1092 |
| vision | Raise the gaze into the light inside a circular aperture, then breathe and blink | 0–251, then repeat 84–251 | 752 × 752 | 126 frames at 512 × 512 |
| vortex | Open both hands, raise them during the first 90 ticks for each rival, sustain the invocation and lower them during the last 90 | 0–539 per rival | 896 × 896 | 270 frames at 672 × 672 |

## Making a change

* [blocking.py](blocking.py) defines the movement in metres. [performance3d.py](performance3d.py) places each camera and light. Check the hand at full extension against the discharge at (214.75, 91.7) in the 320 × 200 composition. Keep the feet at y = 167 until the ascent. The studio seeks directly to the requested instant.
* [player.py](player.py) sculpts the opening rig for each wizard before applying the eye and jaw controls. [tresses.py](tresses.py) attaches beard roots to moving skin and carries the lock shape down the [opening's 120 Hz guides](../../../opening/cinema/hairfall.py). [ossuary.py](ossuary.py) and [drake.py](drake.py) supply the two nonhuman skeletons and hands.
* [vestments.py](vestments.py) uses the tower's hand and sleeve rig with different cuts. [weave.py](weave.py) settles the skirt with Blender Cloth before the first exposure. The silhouette, underskirt, shoulder and foot constraints guide the drape. The wrists and brooch carry the outer panels. [brocade.py](brocade.py) weaves original dye, bullion and relief patterns in fabric coordinates.
* [headgear.py](headgear.py) and [plumage.py](plumage.py) fit crowns, hoods, pendants, veils and fans. These use the head pose, gravity and acceleration. The hood and veils share the [opening cloth solver](../../../opening/cinema/drape.py). These are constrained secondary motions. Collisions use approximations to the body and costume.
* For Mastery, [blocking.py](blocking.py) drives the same rig forward over nine seconds including the return. Fourteen preroll poses join the train, cuffs, hair and headdress across the boundary. Check that neither a hair tip nor a tassel changes direction abruptly when the next rival appears.
* The portal uses the same head and clothes with finer skin shading, cornea depth, brow fibres and articulated eyelashes. The rig closes a breathing cycle over 84 exposures. Only the free ends of secondary motion blend over the last 14 exposures of the cycle. This happens in 3D space before rendering. The skull has a hinged jaw and independent violet lights. The scaled head has its own lids, jaw and throat.
* [guard.py](guard.py) renders the guards on the original two 16-cell plates. Keep these independent of the wizard reels. Plate 15 catches the lightning.

## Render and inspect

Follow the [opening setup](../../../opening/cinema/README.md#reproduce-a-shot-on-apple-silicon) to install the pinned Blender Python environment and verify the CC0 Blender Studio Human Base Meshes v1.4.1. Put `cwebp` on PATH. The guard plates also use `ffmpeg` and `ffprobe`. No game data is needed for Blender.

```sh
export PYTHONPATH="$PWD/.build/cinema/lib"
export MOM_CINEMA_BASE="$PWD/.build/cinema/base.blend"
work=$(mktemp -d)
stage=macos/art/stage/conquest
python3.11 "$stage/test_performance.py" -v
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles study --wizards 0 --frames 0 72 148 193
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles defend --wizards 0 --frames 0 87 106 144
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles cast --wizards 0 --frames 0 40 103 121 190
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles vision --wizards 0 --frames 0 10 42 91 125
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles vortex --wizards 0 --frames 0 45 161 226 269
```

For quick iterations, use a separate folder with `--samples 16` or `--width 448`. Inspect against a coloured surface. The discovery pose at tick 400 is the comparison with the painted benchmark. Compare foot to crown at the same scale, including the eye line, shoulder clasp, hand spread, cuff openings, gold lining, waist and train. Check early and late poses and the transition between them.

Use a fresh folder after a source change. Only resume the same settings and source. A JSON record completes each PNG, so an interrupted frame renders again on the next run. For final art omit `--frames` and render one wizard at a time. Omitting `--wizards` renders the whole cast. Only render `--roles axe spear` to rebuild guards.

```sh
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" --wizards 0
python3.11 "$stage/pack.py" --out "$work/reels" "$work/"*-00
```

[pack.py](pack.py) checks framing, foot contact and the recoil before publishing a take. Each `.reel` is a seekable ZIP with individually encoded WebP frames and a small `take.json` containing the projected fingertips for each exposure. The close-up stores the head pivot in the same field. RGB uses quality 91 for the figures and 89 for the portal, both with sharp chroma conversion. Alpha is lossless at playback resolution. Keep raw renders, the CC0 source library and reference captures outside Git. Copy only reviewed reels to [cinema](../../../../game/magic/cinema/) and guard plates to [banish/hdart](../../../../game/magic/banish/hdart/). Run the [studio checks](../../../studios/README.md#development-checks) and update the [inventory](../../../coverage/assets.tsv) before release.

The older [painted landscape](exile.png) and [art brief](../../prompts/exile.txt) remain available for comparison. The chamber uses the laboratory.

## Loading the performances

Ordinary development builds stream the reels from the checkout. The loader first checks the compiled source location. For a build made with `-trimpath`, run inside the checkout or place the executable under it. Use the [bundle builder](../../../build.py) for a self-contained Mac build. The signed game and Cutscene Studio use only their own `Contents/Resources/Art/cinema`. Combat Studio and Map Studio omit these films.

The `embedcinema` tag gives the manifest tools a Go file list without building a game. Leave this tag off game builds. Combining all five takes of every actor and the other HD artwork in a single executable can exceed the Go linker's read-only section limit.
