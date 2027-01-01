# Shooting the opening

These are editable sets and rigs. The game doesn't run Blender. Shot numbers
are one-based, with a separate local frame counter starting at zero after
each cut. [The edit list](../../../game/magic/intro/cut.json) places 330
Classic exposures across 2,155 HD frames. The renderer, player, soundtrack
and comparison page all read it. See [the cue sheet](sync.md) for the
timing measurements, including the holds on the titles and the final chord.

## Reproduce a shot on Apple silicon

The character sculpts start from the neutral animation head and hand in
[Blender Studio and community contributors' CC0 Human Base Meshes 1.4.1](https://www.blender.org/download/demo-files/).
Only geometry is imported. The facial controls, styling, costumes,
architecture, atmosphere, lights and animation are built in Python or Metal.
The source for the original game and recordings stays separate.

Run from the repository root. The scripts replace the current Blender scene,
so use a fresh Python process as shown here. The volume renderer requires
a Metal device and the Apple command line tools.

```sh
mkdir -p .build/cinema
uv pip install --python "$(command -v python3.11)" --target .build/cinema/lib \
  --only-binary :all: bpy==4.5.9 numpy==1.26.4 scipy==1.15.3 opencv-python-headless==4.11.0.86
curl -fL 'https://mirror.blender.org/demo/asset-bundles/human-base-meshes/human-base-meshes-bundle-v1.4.1.zip' \
  -o .build/cinema/human.zip
echo '811f43accbb31a88266d932f8f5563b2d13586fca0ba2693aad1f5fe582b3515  .build/cinema/human.zip' | shasum -a 256 -c - &&
  unzip -p .build/cinema/human.zip '*/human_base_meshes_bundle.blend' > .build/cinema/base.blend
export PYTHONPATH="$PWD/.build/cinema/lib"
cinema=macos/opening/cinema
xcrun clang -O3 -fobjc-arc -framework Foundation -framework Metal \
  "$cinema/atmosphere.m" -o .build/cinema/volume
MOM_CINEMA_BASE="$PWD/.build/cinema/base.blend" python3.11 "$cinema/test_cinema.py"
work=$(mktemp -d)
python3.11 "$cinema/shoot.py" --out "$work" --base .build/cinema/base.blend \
  --shot 8 --frames 108,134,150 --samples 24 --width 1280
python3.11 "$cinema/process.py" --src "$work" --out "$work/graded" \
  --volume .build/cinema/volume --shot 8 --frames 108,134,150
```

[The renderer](shoot.py) writes half-float OpenEXR and camera-space markers.
`--preview` writes uncomposited AgX PNG tests instead. In normal mode
[the compositor](process.py) adds the moving atmosphere, light effects and
grade. Use separate working directories when testing different sizes. Completed
frames can be reused after an interruption. Pass `--replace` to re-render an
existing frame after changing a set. Discard temporary EXR plates and previews
when finished.

## Where to edit

- [Tauron](https://masterofmagic.fandom.com/wiki/Tauron) approaches on the
  ridge in shot 4 and challenges Merlin in shots 5, 8 and 12. The
  [challenger rig](challenger.py) keeps the blue hood and gold fittings
  from the opening. The lower crown and narrower jaw use the same
  [contours](../../art/stage/conquest/portrait/mandible.py) as the unhooded
  figure. Compare the slope from cheekbone to jaw, the ends of the brows,
  the widow's peak and swept moustache with [his chamber portrait](../../../game/magic/skin/wizard-tauron.png).
  The staff marker
  follows the animated finial in projection. It drives both [the discharge](effects.py)
  and the illumination of the [storm deck](atmosphere.metal). The fitted
  crown turns with the skull. The folds below the jaw gradually pick up the
  shoulder motion. The trim is sampled on the rounded cloth surface.
- [Merlin and Tauron](performers.py) use the [chamber sculpts](../../art/stage/conquest/portrait/actor.py)
  for their skin, eyes, brows and facial proportions. [The animation](faces.py)
  drives each lip, the moving jaw and the gaze separately. The
  [mouth poses](performance.py) are in
  shot-local seconds. The closed lips, stressed vowels and pauses follow
  the original recordings. The strongest vowel of the threat lands at
  frame 114 in shot 8. [The checks](test_cinema.py) cover these timing
  marks without recordings or Blender. Shot 12 has two cries,
  with a catch of breath between frames 28 and 46. Speech drives the lips
  and jaw. Separate, sparse keys turn the head around the neck at changes
  of intent. Save the larger recoil for the reaction in shot 12.
  Shots 5 and 8 have their own narrowed lids, inner brow compression,
  outer arches and recessed eye lighting. The underlying forehead and
  the brow strands follow the same keys. The upper teeth stay with
  the skull. The lower arch recedes as the jaw opens. Compare frame
  114 of shot 8 with the open mouth in shot 12. The teeth catch a little
  more light in the scream. Check the [evaluated surfaces](../../art/stage/conquest/portrait/clearance.py)
  for contact with the tongue and lips after changing a vowel.
- [The modelling helpers](craft.py) build meshes in metres and use linear
  RGB. The player only sees finished frames.
- [The balcony](balcony.py) shares an arched passage, stone gallery and
  rig between the walk (6), answer (7) and invocation (10).
  [Merlin](https://masterofmagic.fandom.com/wiki/Merlin) wears the same
  blue velvet, green facings and double cord as in his
  [in-game scenes](../../art/stage/conquest/README.md). Compare the
  folds below the wrist at frame 27 of shot 7 with the open sleeves
  at frames 84 and 121 of shot 10. The green facings turn back over the blue
  underrobe. Follow the shared seams up from the cord and over the
  shoulders as he turns. Shot 10 records a second camera distance EXR
  for each frame. Keep the matching
  `NNN.z.exr` with the colour plate. The plasma builds from the fingertips
  and passes behind the shoulder, with the face occluding the plume.
  The folded and extended poses share arm lengths and articulated undersleeves.
  In the [folded pose](folds.py) the fingers curl into the opposite sleeve.
  The upper edge lies across the forearm and knuckles. Each wide cuff
  gathers below the arm, exposing a slim green facing around a dark lining.
  Blender Cloth settles the velvet over the supports with gravity, contact
  and self-collision. Keep the shoulder and cuff pinned. The solver runs
  once per side for the resting pose. Light from above catches the silver
  hair, brow and far cheek. The fireball casts a red glint on his face.
  Merlin uses the same [dental arches and tongue](../../art/stage/conquest/portrait/dental.py)
  as in Audience. His lower jaw opens on a hinge. The lips reach forward
  on the long vowel in shot 10 while the corners follow the cheeks.
  His moustache, cheek and chin locks follow the skin at each root. The free ends trail
  the motion over six samples, computed even when seeking to a single frame.
  [The beard](faces.py) turns with the jaw. Its tips hang towards the
  ground, sliding over the chest and the raised edges of the lapels.
  Check the drop below the chin on the last words of shot 7 and at the
  top of the gesture in shot 10.
  [Long hair](hairfall.py) uses 68 guides for 2,040 strands. Four roots on
  each guide travel with the scalp. The free lengths respond to gravity,
  wind, drag, bending and contact with the shoulders and collar at 120 Hz.
  The solver uses thirteen passes per substep to keep the locks from
  stretching against the raised collar. The breeze is slight enough to
  let them settle as the elder turns his head. The [shoulder fit](silver.py)
  projects the front and back folds separately. In shot 10 the far locks
  fall behind the lifted arm. `Wardrobe.test_tower_hair` checks the
  finished curves against the robe and sleeves in shots 6, 7 and 10.
  These are NURBS curves, so they use the guide solver in place of a
  particle system. Neither rig needs a physics add-on.
  [The casting sleeve solver](drape.py) locates the elbow from the shoulder and wrist.
  It settles the fabric for a second before frame zero, then advances at
  120 Hz with gravity, drag and a weighted hem. `rest_on_arm` seats
  the top of each section on the moving undersleeve and lets the rest
  hang below. The sleeve and its two lines of stitching follow the same
  subdivision. The wardrobe checks measure the extent of the opening,
  the taper below each forearm and the contact at its upper edge. Supplying
  `MOM_CINEMA_BASE` to the tests checks the two hands, sleeve clearance
  and trim attachment on all 481 frames, sightlines into the folded
  cuffs, hair motion and the fit of the hood. For Tauron,
  [`test_hood_fit`](test_cinema.py) follows the inner lining past the
  swept hair and the temples in all 463 frames of shots 4, 5, 8 and 12.
  Keep the strand checks when changing the hairline. A cap can clear
  the scalp yet still clip the curls.
- [Stonework](stone.py) and the [mountain folds](valley.py) use seeded
  variation. The skyline is defined in the starting frame and stays in
  world space on a camera move.
- [The keep](keep.py) is seen in shots 3, 9, 11 and 13. The break occurs
  at frame 51 of shot 9. [The collapse](collapse.py) hands 208 tumbling
  blocks to Blender's Bullet solver at the strike. The broken masonry,
  rocky slope and scree are colliders. The intact upper deck must be
  excluded. Later views run from the same impact on the film clock, so
  a block can come to rest on a parapet or roll out of view. The solver
  records the required interval before rendering starts, including when
  rendering a single frame. The storm rolls before impact, with a flash in the clouds at
  frames 15 and 32. The current splits across the curved ward in shot 11
  at frame 27. The stonework masks the far side of those arcs.
  The atmospheric passes integrate the dust cloud, the
  lantern ward and the three throws. Change [the trajectories](edit.py) to
  move both the light sources on the ground and the animated projectiles.
  The first two pass the lens at 55 and 111. The third fills the frame
  at 175. The compositor renders the flash and cooling embers from there
  through the final fade, so the castle plates end at frame 174.
  Run `process.py` with `--shot 13 --frames 175,218,245` to check that
  effect in isolation. An empty source folder gives full-size frames.
- [The opening titles](cards.py) are independent 3D sets. The custom curves
  in [lettering.py](lettering.py) define the raised, bevelled inscriptions.
  For Simtex, keep the dark inlay above both metal layers and the smaller
  capitals upright. Check the travelling reflection at frames 95 and 145.
  The publisher type has receding side walls, with inlays over the first
  five letters. Both cards use a separate colour transform so the film's
  highlight compression leaves the orange sun and the red enamel alone.
  For shot 3, render the castle first, then run `shoot.py` again with
  `--shot 3 --inscription --frames 104:` for the separate title pass.
  The compositor combines them using a gradual shadow and light sweep.
- [The ridge](ridge.py) stages the uphill approach of the challenger and
  seven guards. Each guard's grip follows the moving standard. The camera looks up
  from below the crest.

## Render the whole film

The renderer needs the Python dependencies and neutral mesh above, plus
FFmpeg with libx265 and ffprobe. There is no game archive input. This path
uses only the new 3D sets, animation code, CC0 base geometry, and the
project's [Noto Sans Bold](../../../ebitenui/_examples/demo/assets/fonts/notosans-bold.ttf).
Run it only to regenerate the picture after making changes to the sets or
the lighting. Allow several hours on a laptop.

```sh
caffeinate -i python3.11 "$cinema/film.py" --base .build/cinema/base.blend \
  --work .build/cinema --out .build/cinema/Opening.mp4
```

[film.py](film.py) keeps at most one shot of raw plates in its temporary
folder. It reuses completed, validated files from `.build/cinema/reels`.
Add `--replace 5 8 12` to redo all three reaction shots. Start a fresh
work folder if changing the grade or encoder parameters across the cut.
For a manual production pass, feed the full-size plates from `shoot.py`
to [deliver.py](deliver.py) with `--src "$work" --volume .build/cinema/volume
--shots 5 8 12`. After all thirteen reels are present, run it with
`--src "$work" --movie .build/cinema/Opening.mp4`.

The compositor feeds the encoder 16-bit RGB with the title and final fades
already applied. The output is a **silent** 2560 × 1440 HEVC Main 10 track
at 30 fps. No previews, JPEG intermediates, recordings or original game
frames are used. Joining the reels copies the encoded video. The check reads
every presentation timestamp, including across cuts, and rejects extra tracks,
missing frames, incorrect colour tags and timing drift. The final file is
published only after it passes. Keep any export with game audio private.

## Playback and audio

[The Go player](../../../game/magic/intro/cinema.go) checks the original edit
before starting [AVFoundation](../../../game/magic/intro/cinema_darwin.m).
It reads one frame at a time with a four-picture ring. The Mac reader checks
geometry, duration and every presentation time. A broken frame switches to
the restoration at the corresponding exposure. A matching HD installation
keeps the same timing even without a native reader. Custom speeds and
other editions retain the earlier fixed-duration exposure clock.

[The mix](../../../game/magic/intro/score.go) uses the game's own XMI synth,
soundfont and voice/effect decoder. Each of the nine cues starts at the exact
sample corresponding to [the game's cue table](../../../game/magic/intro/intro.go).
The three thunder strikes share a sample. [The final recording](../../../game/magic/intro/finale.go)
uses crossfades in the wind between passes. The score dips under the dialogue
and comes back up for the final throws. A 10 ms ramp handles interrupted
effect tails. Stereo peaks share one gain across the cut. The resulting
`Opening.f32` is private. It has two interleaved 32-bit floating-point channels
at 44,100 Hz and lasts exactly 3,167,850 stereo pairs. It is disposable and
must never be added to Git.

If the premix is missing or truncated, the player starts the live score
once and prepares the nine cues during the logos. The HD cut still uses
the retimed wind and flybys. This recovery path uses the game clock and
separate audio players, so it lacks the premix's sample-accurate alignment
and automatic music levels. Repackage to restore the premix.

On a cold launch, [the player](../../../game/magic/intro/intro.go) draws
the first picture before starting the soundtrack. A hidden window can
delay that start by at most one second. The movie follows the same sound
clock as spell discovery, or elapsed time when muted. For small timing
corrections it waits until the current picture has been drawn before
uploading the next one. After a long pause it can catch up by five HD
pictures per update. A skip stops the sound and cancels the reader before
handing input to the menu.

```sh
export MOM_CINEMA_DATA="$PWD/dist/Master of Magic HD.app/Contents/Resources/GameData"
python3 macos/with_go_cache.py go test -mod=readonly -count=1 -race ./game/magic/intro
```

That test includes cancellation with a full queue, a mid-exposure failure,
variable holds and all 2,155 native frames when the packaged data is
present. Set `MOM_DATA` as in the [main guide](../../../README.md) for the
additional Classic and audio checks. [The audio tests](../../../game/magic/intro/cinema_test.go)
isolate the orchestral ending by subtracting the two channels. They then
subtract an independent render of the score to check the nine sound cues
on each channel, including the decay of the thunder. Each recording must
match more closely at its scheduled position than when shifted by one
sample or one HD frame in either direction.

### Check playback in a visible window

[The signed app check](../../coverage/check_bundle.py) verifies the decoded
count, scene order, duration and handoff to the menu in an isolated launch.
To check smoothness, keep the window visible for the whole run. Count
distinct values of `intro.Pictures` at the end of [`Intro.Draw`](../../../game/magic/intro/intro.go).
Several draws can show the same picture on a 60 Hz display. When the window
is fully covered, macOS can limit draws while the audio clock keeps advancing.

For the 71.83-second cut the signed app reached the menu in 72.10 seconds.
A separate run with the packaged picture and mix drew all 2,155 pictures
into a 2560 × 1440 Metal surface. With the mixer running at zero volume,
we compared the first draw of each picture with the audio player's position
after accounting for the Mac output queue. Across the 18 [musical cues](sync.md)
the clock was between 8.2 ms behind and 12.4 ms ahead of picture time.
At the final flash it was 1.5 ms ahead. These are software clock readings.
Physical speaker and display latency can vary. Skipping with a click, Escape,
Space, Return or keypad Enter also passed the menu and game setup checks.

For the first 3D release (`665cd91`), the visible 2560 × 1440 render drew
all 1,650 pictures. With the window completely covered, the same test drew
about 630 distinct pictures in 55 seconds. In a separate run, uncovering
the window six seconds into startup let it catch up within two tenths of
a second. The signed app reached the main menu in 55.1 seconds. The skip
checks also verified that clicking over the future New Game button consumed
the click before the menu could act on it.

## Packaging the shots

The HD build for the matching edition assembles the picture at packaging
time. It needs only the normal build dependencies. The separate shots let
you review an effect in QuickTime and update that shot without storing
the rest of the film again in Git.

Each silent MP4 in `reels` plays independently. `Opening.header` is the
fast-start index for the entire silent film up to the first media sample.
[The packager](../picture.py) reads the media box from each shot in order.
It checks the SHA-256 of each file and the assembled movie against
`Opening.sha256`. The app gets the one assembled stream and a separate
soundtrack made locally. It can also carry the [earlier restoration](../README.md#recreate-the-optional-fallback)
for recovery after a decode failure.

To prepare a new release, run the full renderer above or copy the
untouched numbered shots into the work folder and re-render the changed
ones. Then run the release tool from the repository root.

```sh
python3 -m unittest macos.opening.test_picture
staging=$(mktemp -d)
python3.11 macos/opening/release.py .build/cinema/reels "$staging/reels"
```

[The release tool](../release.py) decodes all thirteen shots and the
assembled cut, verifies timing and track counts, then checks that ordinary
packaging reproduces the silent cut byte for byte. Review the staged shots
before copying them and the two index files into `macos/opening/cinema/reels`.
Only original, silent renders made by these scripts belong there.

## Export a preview with sound

After packaging the HD game, run this command from the repository root
with FFmpeg and ffprobe on the path.

```sh
python3 macos/opening/preview.py
```

Open [the preview](../../../dist/Previews/Opening/Opening.mp4) in QuickTime.
The [exporter](../preview.py) copies the picture without recompression and
encodes the packaged mix as stereo AAC. It checks the two tracks, their
duration and the compressed video hash, and decodes the entire file.
The [receipt](../../../dist/Previews/Opening/Opening.json) records the hashes.
Both files stay under the ignored `dist/` folder.

### Compare the staging against Classic

After exporting, run the following from the repository root.

```sh
python3 macos/with_go_cache.py python3 macos/opening/compare.py
```

Open [the comparison](../../../dist/Previews/Opening/Compare-opening.html)
in Safari. The two panels share the HD movie's playback clock. The Classic
panel uses the original 320 × 200 aspect ratio with narrow black bars.
The strip jumps to each cut. **Play from just before…** starts playback one
second before the chosen moment. **Simtex** and **MicroProse** target the
first fully lit frame of each logo. **Falling masonry** starts playback
on the lightning strike so you can watch the pieces settle on the slope.
Turn on **Loop shot** to study an effect or
a line of dialogue. Left and right step one HD frame. Hold Shift to step
one Classic frame at a time.

[The generator](../compare.py) checks the export receipt and the original
330 frame keys. It decodes the source frames into temporary storage. The
resulting private page embeds Classic images and needs `Opening.mp4` in
the same folder. Never commit the generated page or the preview movie.
