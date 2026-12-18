# The five study companions

A familiar has its own Blender performance. The [laboratory](../../../../game/magic/game/hd_laboratory.go) requests the same pose time for both performers, even during the short crossfade to the book. This keeps the 14 wizards and five animals interchangeable. The painted menu choices remain separate.

The [reflected light](../../../../game/magic/game/hd_familiar.kage) samples each silhouette toward the book. A fixed light in front of the figure used to bleach the dove’s breast and hang above the resting scarab. At the crescendo, look for the light on the beak and wing covers. The dove’s blue pendant, the cat’s dark coat and the shadows under their feet should remain visible.

The [realm order](roster.py) follows the numerical values in `data.MagicType`. [WizardCustom.FamiliarRealm](../../../../game/magic/setup/new-wizard.go) chooses the animal from the wizard's books. In Cutscene Studio, choose **Discovery** and override **Familiar** to compare them with the same spell. Times below are 60 Hz Studio ticks. [Compare the five together on this Mac](../../../../dist/Previews/Familiars.mp4).

| Number | Realm | Rig | Where to look |
| --- | --- | --- | --- |
| 01 | Life | [Dove](dove.py) | The head tracks the book independently of the breast. The folded wings lift at 188 and the bird looks down at 268. |
| 02 | Sorcery | [Scarab](scarab.py) | Watch the covers open before the veined wings flutter at 100 and 336. All six feet stay on the stone. |
| 03 | Nature | [Snake](snake.py) | The spine bends above a stationary coil. The scales and throat plates follow the bend. The forked tongue flicks out near 88 and 320. |
| 04 | Death | [Cat](cat.py) | Look for the blink at 50, the ear flick at 126 and the tail curling past the paws around 302. The guard hairs turn with it. |
| 05 | Chaos | [Imp](imp.py) | The claws stay planted while the eyes narrow, wing fingers flex just after the wrist at 146, ears twitch and the tail turns. |

## Render

Use the [Blender 4.5 Python environment](../../../opening/cinema/README.md#reproduce-a-shot-on-apple-silicon), FFmpeg and cwebp. The scripts construct all five animals directly. They require no base mesh, garment solver, game archives or input images.

From the repository root, make a fresh directory for each change of model, camera or render settings. Pass `--frames 0 43 65 87 127 180` for a quick pose review. Use `--resume` within the same shoot after an interruption.

```sh
export PYTHONPATH="$PWD/.build/cinema/lib"
work=$(mktemp -d)
stage=macos/art/stage/familiars
for animal in dove scarab snake cat imp
do
  python3.11 "$stage/stage.py" "$animal" --out "$work" --floor --width 336 --samples 48 --threads 4
  python3.11 "$stage/pack.py" "$animal" --source "$work" --out "$work/packed"
done
```

[Stage](stage.py) uses a fixed orthographic camera per species. A shadow catcher records contact on the floor. [Pack](pack.py) checks the silhouette and feathers the faint shadow near the image boundary. It writes 206 independently seekable 224 × 224 WebP frames with alpha and a cue sheet per reel. The game draws a 196-pixel layer at the standard HD scale.

## Verify

After inspecting the packed takes, copy the intended `familiar-NN.reel` files to `game/magic/cinema`. From the repository root run

```sh
python3 macos/with_go_cache.py go test -count=1 -mod=readonly -v -run TestFamiliar ./game/magic/cinema ./game/magic/setup
python3 macos/with_go_cache.py python3 macos/coverage/render.py --out "$(mktemp -d)" --load "$save" familiars actors
```

Set `save` to the path of a local campaign before running the second command. [Playback tests](../../../../game/magic/cinema/familiar_test.go) check subject identity, decoding, clear edges, ground contact and changes to the opaque outline. [The graphics probe](../../../coverage/probe_actors.go.txt) checks actual texture draws. Compare each `WFNN-100` capture with `WFNN-rewind` and `WFNN-skip` to check the pose on a seek or interruption. The `WANN-study` captures use each wizard’s default books.
