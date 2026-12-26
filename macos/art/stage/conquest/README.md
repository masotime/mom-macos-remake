# The chamber cast

[Merlin through Kali](wardrobe.py) follow `data.WizardBase` in order. Each actor has seven separate 30 fps Blender performances. The release uses their transparent Cycles renders in the live compositor. The camera and costume are baked, while the wizard pairing, spell, realm, rarity, familiar, audio, skips and effects are chosen by the game.

| Take | Angle and movement | First and last visible game ticks at 60 Hz | Render | Playback |
| --- | --- | --- | --- | --- |
| study | Read the page, open the hands, look into the light and raise the book hand on the crescendo | 14–424 | 896 × 896, Merlin at 1280 × 1280 | 206 frames at 672 × 672 |
| defend | Watch, brace, shield the face, recoil, then rise. Raids branch after tick 185 | 0–342 | 720 × 972 | 172 frames at 560 × 756 |
| surrender | Face the guards after a raid, lower one hand and then the other, bow and settle. The first 93 poses of the defense drive the simulation before this take | 186–447 | 720 × 972 | 131 frames at 560 × 756 |
| cast | Approach from behind the guards, extend the hand, discharge, lower the arm | 53–447 | 1024 × 1248 | 198 frames at 896 × 1092 |
| vision | Raise the gaze into the light inside a circular aperture, then breathe and blink | 0–251, then repeat 84–251 | 752 × 752 | 126 frames at 512 × 512 |
| vortex | Open both hands, raise them during the first 90 ticks for each rival, sustain the invocation and lower them during the last 90 | 0–539 per rival | 896 × 896 | 270 frames at 672 × 672 |
| summon | Follow the rising visitor with the eyes and palm, draw the hand back as the sleeve settles | 0–400, or 300–400 in a short report | 896 × 896 | 201 frames at 784 × 784 |

## Matching the Classic cast

Start from the [Wizard roster](https://masterofmagic.fandom.com/wiki/Wizard) and look at the full turn of the casting gesture on each individual page. Compare the neutral face, raised hands, back view and moving portal with the corresponding [individual portrait](../../../../game/magic/skin/). Keep the reference captures local. The older spell discovery sheets below document the preceding HD designs.

[Merlin](https://masterofmagic.fandom.com/wiki/Merlin) has a low central point in his silver hair, a compact white beard, green eyes and an unadorned blue robe. The two green bands follow the front panel and open below the tied brown cord. The rope follows the waist and the train independently during the bow. The portal is near eye level so the gaze meets the viewer.

[Raven](https://masterofmagic.fandom.com/wiki/Raven) wears white hide, short dark horns and white cheek markings below an umber band. His elbows spread over a wide stance. [The costume](raven.py) uses ochre buckskin, a checked apron, brass bands and red-tipped feathers. The cheek markings move with the skin, and the side strips and feathers have their own delayed swing.

[Freya](https://masterofmagic.fandom.com/wiki/Freya) wears gold armlets, blue drops, a triangular bead collar and fur boots. Her [two wings](freya.py) are separate courses of feathers suspended under the moving arms. The hair parts off centre, with the forward locks falling over the necklace. The short wrap follows the bend from waist to thigh. Check it at the shield impact and at the bottom of the bow.

[Tlaloc](https://masterofmagic.fandom.com/wiki/Tlaloc) wears a peaked red crown with a gold rim, blue ear discs and green feather drops. The long red and blue plumes sweep back as he raises his arms. [His costume](tlaloc.py) includes a carved skull on strands of red and green beads and a grey kilt with a red and gold front panel. Check the feather tips at the strike and the hem over the forward knee during recoil.

In the Classic laboratory, summoning circle and Spell of Mastery, the near hand closes around a short grey object. We interpreted its taper and the raised end above the thumb as a stone knife. The blade rolls with the wrist while the open hand still controls the spell. `Performance.test_standing` checks the grip against the subdivided fingers, including the two bindings and cap.

Compare the [moving faces](player.py) with the portraits at exposure 42 of `vision`. Merlin's silver brows rise over a long bridge. Raven's brows sit flatter above the stripe across his nose. Tlaloc has a sharper arch tucked under the blue rim. The red flights fan out behind the blue ones inside the portal. For Freya, watch the smile from the entrance through the first blink to the three-quarter turn. `Performance.test_loop` checks the clearance behind her jaw throughout the shot as well as the return to the start of the breathing cycle.

Watch the two wrists separately in the five poses of each Classic casting loop. The far palm is already high when the near arm sweeps up. [The four paths](blocking.py) preserve this difference through the longer hold in Spell of Mastery. Merlin's joined sleeves were simulated over four repetitions to let the long cuffs settle. `Performance.test_invocation` and `Performance.test_standing` check the rise, peak and return in the game camera.

Compare the feet as well as the hands. In the Classic poses, the back foot of Raven, Freya and Tlaloc sits about a sixth of a frame higher than the front one. The [perspective camera](performance3d.py) looks down the diagonal of their stance. Both feet rest on the same floor. The back sole has its own contact shadow above the game's foreground shading. The same angle shows the depth of Merlin's train. Check the raised wrists against the brazier in the chamber and Tlaloc's central plume at the start of discovery.

On Freya's upward sweep, the outer feathers rotate from hanging below the wrist to pointing almost horizontally. Each quill pivots just inside the arm surface. The short overlapping feathers turn around the elbow as the wing opens. Compare poses 0, 22 and 44 of `vortex-09` and watch the fold on the return.

For banishment, compare the attackers in the Classic chamber. They turn far enough to see the front of the costume. Merlin crooks his fingers above the open sleeve, Raven spreads his thumb, Freya points while lifting the other wing, and Tlaloc brings his fingers together. [The camera placement](performance3d.py) keeps each shooting hand at the same point on the arc. Check the first lift at poses 15 and 16 for clearance between the hand and feathers. Check the different hand shapes at pose 95 in the blue light. The spell comes from the right hand in these four takes, so use `Take.cast_side` to pick the mark and fit the opposite cuff.

[The standing rig](anatomy.py) uses the realistic adult bodies in the same Blender CC0 bundle as the hands and face. It fits each pose with dual quaternion skinning, two independent legs reaching fixed feet, and the same wrist and fingertip controls as the sleeve rig. [The fittings](regalia.py) move with the body, including at the cut from defense to surrender. The [standing cast](wardrobe.py) bypasses robe bakes in all seven shots. Historical motion archives for their old costumes stay available for comparison. Use a fresh output directory after changing a fitting. Run `python3.11 macos/art/stage/conquest/test_performance.py Performance.test_standing` with `MOM_CINEMA_BASE` set to check the moving mesh.

## Review the cast

Use the in-game chamber to check composition. The [paintings](reference/) are the former project-authored spell discovery sheets. They stay outside the game. The [comparison viewer](review.py) reads them and the actual packed frames directly, with no game data, Blender or network access.

```sh
page="$(mktemp -d)/Cutscene-cast.html"
python3 macos/art/stage/conquest/review.py --out "$page"
open "$page"
```

To check a costume change, add `--compare c1701af` to the export command, or give another local Git revision. The viewer includes the earlier poses only for performances that changed. The exporter checks identity, dimensions, frame count and timing before pairing them. It leaves the working files alone.

Use **Previous take** or **B** to switch the left side between the painting and the earlier render. **Overlay reference** superimposes the left figure on the right. Press **[** and **]** to step through changed performances. The address records the wizard, shot and exposure. For example, append `#cast-0-66-compare` to the file URL for Merlin’s casting shoulder at the strike.

Use ↑ and ↓ for actor, ← and → for pose and 1–7 for shot. **Overlay reference** compares the silhouettes during discovery. **Grid** helps check the crown, face, brooch, cuffs and hem. **Light ground** reveals dark fringes along hair and veils. The page contains three exposures per shot. Check motion, shadows, timing and compositing in [Cutscene Studio](../../../studios/README.md#compare-the-cast). For the other shots the relative scale changes with the camera. The close-up is shown before the circular aperture.

The [4K motion comparison](../../../../dist/Previews/Chamber-cast.mp4) plays all 14 wizards together at 30 fps. Gold diamonds mark the costumes fitted from wrist to wrist. Watch the folds under the extended arm in Discovery and across the chest in Defense. Surrender starts at the raised guard and follows the other outcome. The silent comparison isolates each performance from the game effects. Use the chapter menu to switch shots.

Rebuild both comparisons after packing the takes. The heading above the Blender figure in the still viewer identifies the costume for the current scene. It uses the same gold diamond as the movie for joined robes. Both tools read the matching `motion/` files for robed figures, so keep them together with the corresponding reels. [The movie exporter](review_motion.py) uses FFmpeg with libx264 and `rsvg-convert` from librsvg. No game installation is needed. Omit `--roles` for all seven chapters.

```sh
reel="$(mktemp -d)/Chamber-cast.mp4"
python3.11 macos/art/stage/conquest/review_motion.py --out "$reel" --roles study defend surrender
open "$reel"
```

[Merlin in motion](../../../../dist/Previews/Compare-Merlin.html) pairs each original screenshot with the corresponding moving shot. Both Display P3 references were converted to sRGB before comparison with the in-game captures. The review files and audio stay local.

The [discovery comparison on this Mac](../../../../dist/Previews/Merlin-joined.jpg) pairs the supplied 1694 × 1204 screenshot with frame 400 of the new performance. The right side is a 1406 × 1000 crop starting at (398, 364) in the 2240 × 1400 stage. The plinth, book and windows are registration marks. Keep these fixed when comparing the hairline, gesture, hands and shoes. The [viewer](review.html) preserves the original 88 × 88 painting at (69, 89) inside the new 96 × 96 camera field at (65, 82). The raised arm follows the painting. More of the near sleeve's gold lining is visible in the moving garment. The altered angle and folds of the near hand make this difference most visible at the peak.

The [banishment comparison](../../../../dist/Previews/Banishment-joined.jpg) uses the two Merlins from the second supplied screenshot. The upper frame is the old 1888 × 1026 shot. The lower frame uses tick 141, cropped to 1532 × 833 at (609, 457) on the same stage. Use the window and torch light as anchors. Check the far wizard’s stance and facial profile, the hand of the near wizard, the embroidery across his shoulders and the layers of hair falling over his mantle. In motion, check where each heel lifts and how the sleeve follows the arm.

## Making a change

* [blocking.py](blocking.py) defines the movement in metres. [performance3d.py](performance3d.py) places each camera and light. Check the hand at full extension against the discharge at (214.75, 91.7) in the 320 × 200 composition. Keep the feet at y = 167 until the ascent. The studio seeks directly to the requested instant.
* [player.py](player.py) sculpts the opening rig for each wizard before applying the eye and jaw controls. [tresses.py](tresses.py) attaches beard roots to moving skin and carries the lock shape down the [opening's 120 Hz guides](../../../opening/cinema/hairfall.py). [ossuary.py](ossuary.py) and [drake.py](drake.py) supply the two nonhuman skeletons and hands.
* [vestments.py](vestments.py) uses the tower's hand and sleeve rig with different cuts. [weave.py](weave.py) settles the skirt with Blender Cloth before the first exposure. The silhouette, underskirt, shoulder and foot constraints guide the drape. The wrists and the shoulder seams drive the [contact simulation](#cloth-simulation) for the sleeves. [brocade.py](brocade.py) weaves original dye, bullion and relief patterns in fabric coordinates.
* [headgear.py](headgear.py) and [plumage.py](plumage.py) fit crowns, hoods, pendants, veils and fans. These use the head pose, gravity and acceleration. The hood and veils share the [opening cloth solver](../../../opening/cinema/drape.py). These are constrained secondary motions. Collisions use approximations to the body and costume.
* For Mastery, [blocking.py](blocking.py) drives the same rig forward over nine seconds including the return. Fourteen preroll poses join the train, hair and headdress across the boundary. For the sleeves, run several complete gestures and match the folds in the interior of the take so the last and first visible poses are consecutive in simulation time. Check that neither a hair tip nor a tassel changes direction abruptly when the next rival appears.
* The portal uses the same head and clothes with finer skin shading, cornea depth, brow fibres and articulated eyelashes. The rig closes a breathing cycle over 84 exposures. Only the free ends of secondary motion blend over the last 14 exposures of the cycle. This happens in 3D space before rendering. The skull has a hinged jaw and independent violet lights. The scaled head has its own lids, jaw and throat.
* [guard.py](guard.py) renders the guards on the original two 16-cell plates. Keep these independent of the wizard reels. Plate 15 catches the lightning.

## Cloth simulation

### Choosing the solver

The stress test was Merlin lifting his hand during discovery. The cuff turns inside a long gold lining, close to the skirt. The test compared [Blender Cloth](https://docs.blender.org/manual/en/latest/physics/cloth/settings/collisions.html) and [PPF](https://github.com/st-tech/ppf-contact-solver) on the same early 640-vertex sleeve, pins, animated collision mesh and floor. The comparison counted time samples with at least one pair of crossing triangles after excluding shared vertices. These counts include settling before the shot.

| Test | Samples | Sleeve crossing itself | Sleeve crossing the body proxy |
| --- | ---: | ---: | ---: |
| Blender Cloth with self-collision, quality 9, collision quality 5 | 256 | 175 | 0 |
| PPF CPU, nominal 120 Hz | 256 | 0 | 0 |

This comparison describes one cut and those settings. PPF kept the lining apart as the arm rose, though the early pattern still swung too far outward. The delivered cut uses a gathered opening, a denser mesh and fitted forearm colliders. The final comparison tested two bending stiffnesses at the raised palm, the throw and the release. The stiffer brocade kept the border facing outward as the wrist lowered. Keep the embroidered edge visible and look for the weight settling into smaller folds under gravity.

Use the arm rig for reach, planted feet and deliberate acting. [PPF’s Blender workflow](https://st-tech.github.io/ppf-contact-solver/) supports driven colliders. Here the worker receives the posed geometry directly so all camera angles can share the same motion and run headlessly. PPF handles the sleeves and, on the joined cut, the upper robe from wrist to wrist. Blender Cloth handles the train. The opening’s strand solver keeps the curls attached to the moving face and scalp.

### The shoulder seam

The early solver compared each sleeve with a smaller body proxy. The rendered bodice and mantle sat outside that surface. The solver could pass while the shoulder visibly crossed the embroidery. Both sleeves crossed the old outer layers on all 15 sampled poses across Lo Pan’s defense and Sharee’s discovery.

In [surcoat.py](surcoat.py) the fronts and backs share the 56 vertices around each armhole with the sleeves. The chest can pull in response to either wrist. The neckline and sash constrain a single 3,916-vertex garment. The rolled neck edge follows the solved collar. The belt is woven into the pinned bottom courses. The upper pleats of the separate train tuck inside it. On the bell sleeves, the two faces of each triangle carry different finishes. Adding thickness after the solve introduced intersections on tight folds, so there is no extra shell, rigid shoulder cover or overlapping cape on these takes.

The two cuts can coexist. A motion archive with one set of positions per frame carries the joined garment. Two sets contain the earlier independent sleeves. The renderer checks the hash of the motion before it resumes an incomplete shot. Use a fresh directory when changing the pattern. Refit both `defend` and `surrender` together since they must match across the branch.

Tlaloc’s discovery camera keeps the floor edge fixed and adds 28 mm of headroom. With the earlier crest, exposure 2 cleared the top by eight pixels on the 672-pixel reel. `test_plumes` checks the curved feather surfaces at four poses. The packer checks all 206 silhouettes.

This table documents the December 18 wardrobe before the Classic pass.

| Wizard | First fitting, 47 performances | Second fitting, 37 performances |
| --- | --- | --- |
| Lo Pan, Jafar, Oberic, Freya | All six full-body roles | — |
| Horus, Tlaloc, Kali | Defense, surrender, casting, discovery, Mastery | Summoning |
| Sharee | Casting, summoning, Mastery | Defense, surrender, discovery |
| Raven, Rjak, Sss'ra, Tauron, Ariel | Mastery | Defense, surrender, casting, discovery, summoning |
| Merlin | — | All six full-body roles |

All 14 portal close-ups used short shoulder pieces in that fitting. All seven roles use 3D performances. Keep the still portraits in menus separate from this list. The [play notes](../../../../docs/rules/chamber-feedback.md) track the other cutscene requests.

### Fitting checks on 18 December 2026

At that point, all 84 full-body performances used one upper garment from wrist to wrist. The earlier 47 cover 9,662 visible frames. The second fitting covers the other 6,830. We checked both sets against the moving hands, floor, lined train and embroidered panels. The 14 portal close-ups add another 1,764 frames for a total of 18,256 wizard frames. Counts exclude settling before playback and the lead-in to the surrender branch.

All 14 defense-to-surrender handovers and 14 Mastery loops passed the motion checks. The [delivery check](test_performance.py) reads every reel and checks the motion headers for the robed cast. Run `python3 macos/art/stage/conquest/test_performance.py Delivery` without Blender to catch a return to independent sleeves.

The [before and after movie](../../../../dist/Previews/Sleeves.mp4) follows Merlin through discovery and casting, then Raven through surrender. The [cast viewer](../../../../dist/Previews/Cutscene-cast.html) pairs the earlier and current renders for all 37 changes in the second fitting. Compare the embroidered shoulder as Merlin casts, Rjak’s hands as he lowers his guard and the gold edging on Ariel’s raised sleeve.

To check the result on this Mac, start with [Lo Pan’s sleeves](../../../../dist/Previews/Lo-Pan-sleeves.mp4). Watch the near shoulder at half speed as the forearm crosses the chest. Compare the same cut during [banishment](../../../../dist/Previews/Lo-Pan-banishes-Jafar.mp4) and the [surrender branch](../../../../dist/Previews/Jafar-surrenders.mp4). In [Freya’s Mastery scene](../../../../dist/Previews/Freya-Mastery.mp4), watch the cuffs as the second and third rivals arrive.

The [delivery test](../../../../game/magic/cinema/delivery_test.go) decodes every frame. Run the release check below to trace all 98 wizard performances. Add the `familiars` group to require every companion and `detected` to cover foreign summon reports. Set `save` to the path of a private native save to confirm which performances the game draws. [Actors](../../../coverage/probe_actors.go.txt) checks discovery, summoning and both Mastery roles. [Victors](../../../coverage/probe_feedback.go.txt) checks the caster, defender and surrender. Look for all 14 wizard IDs for each role in the `PAINT` lines in the output log.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py python3 macos/coverage/render.py --out "$out" --load "$save" actors chamber victors ending apparition market arrivals crown
```

### Rebuilding the motion

The motion files in [motion/](motion/) are project-authored 3D vertex positions, in metres. Ordinary playback, game builds, Studio and Blender lighting or materials work can all use the checked-in motion. Refit the sleeves after changing the pose, timing, body proportions, train or sewing pattern.

* [tailoring.py](tailoring.py) cuts the lining and outer fabric as one shell. It fits a collision surface to the moving spine, skirt and forearms and constrains the shoulders, upper seams and wrists. The hands have articulated padding where they brush past the sleeve. The feet stay planted during recoil. The torso can bend and turn without leaving its collision surface behind.
* [contact_worker.py](contact_worker.py) runs the [ZOZO PPF contact solver](https://github.com/st-tech/ppf-contact-solver) in its own Python process. The two Python environments exchange mesh points, topology and anchor positions. Gravity is 9.81 m/s². The nominal 120 Hz solve starts 84 exposures before frame zero. The [Blender interface](https://st-tech.github.io/ppf-contact-solver/) is optional. This workflow calls the solver directly from the batch renderer.
* [contact.py](contact.py) looks for matching folds over complete repetitions of Mastery. Test the resulting triangles for self-contact, contact with the actor, the other sleeve and the actual pleated train after packing. Blender renders the same diagonals with smooth normals and separate inward and outward finishes. Changing the triangulation or smoothing the positions can create fresh crossings in a tight fold.
* [bake_cloth.py](bake_cloth.py) isolates the solve in a temporary directory and checks the baked vertices before replacing a motion file. Poses use a resolution of 1/16384 m. The file stores integer second differences. A cast or lighting change does not require bringing game archives into Blender.

For checks only, use the Blender Python setup below and run

```sh
stage=macos/art/stage/conquest
python3.11 "$stage/bake_cloth.py" --check --roles study defend --wizards 0
# Check every exposure, including the skin and fingers, with MOM_CINEMA_BASE set.
python3.11 "$stage/bake_cloth.py" --check --hands
# Compare the actual Blender surfaces on a joined costume after all modifiers.
python3.11 "$stage/bake_cloth.py" --check --hands --finish --wizards 3 --roles defend surrender
```

The second check caught a problem that was invisible in the forearm test. Merlin’s wrists stayed bent backwards as he bowed, pushing a palm through the lining. During the cast the lowered thumb brushed through the cuff even after a rounded hand collider cleared it. The final animation releases the wrists during the bow. The defensive cuffs are sewn to the forearm side of the bracelet. As Jafar lowers the near hand, the thumb pad moves outside a simple ellipse. The joined cut widens that side of the contact surface after the shared defensive pose. Check exposure 155 of the simulation, which is pose 62 of the visible surrender. The contact surface follows the bend of the fingers, with extra space for the thumb on a curled fist.

`--hands` checks the subdivided palm and fingers of each hand against both sleeves and the floor in the moving pose. It uses the phalanges for Rjak. The test stops at the bracelet and omits separate fingernails, claws and decorations. With `--hands` enabled, checks run before publishing a new fit as well. The [wrist test](test_performance.py) also limits the bend of each wrist as the arms descend.

`--finish` adds a second check for the joined cut. It poses the actor in Blender and checks every rendered exposure against the subdivided, lined train and the two embroidered panels. It also checks the rolled neck, individual faces of the garment, and correspondence with the packed motion. The test for Lo Pan’s bow visits the instances of greatest compression and then seeks backwards.

To change the fit on Apple silicon, unpack the [standalone macOS arm64 archive](https://github.com/st-tech/ppf-contact-solver/releases/tag/2026-12-16-19-06) outside the checkout. The tested zip has SHA-256 `5ff531f8e603c35317222367726f73ccbfa461bb9ff2ba6c4744b9aa2c57d1de`. The CPU backend is separate from Cycles rendering on Metal. Set `MOM_PPF` to the unpacked directory containing `python/bin/python`. The Mac worker serializes jobs that use the same solver directory. Keep other programs from running the standalone backend while fitting. For a fit check before publishing, use a fresh output directory.

```sh
work=$(mktemp -d)
python3.11 "$stage/bake_cloth.py" --joined --hands --roles study --wizards 9 --out "$work"
python3.11 "$stage/bake_cloth.py" --check --finish --hands --roles study --wizards 9 --out "$work"
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --roles study --wizards 9 --motion "$work" --out "$work/takes" --frames 0 69 121 193
```

New fits use the joined pattern by default. Use `--no-joined` only to reproduce an earlier pattern. Omit `--out` from the bake command to use the project motion folder. Existing bakes are checked and retained unless `--replace` is given. Always check the pose and its transition in motion after rebaking. These are predominantly kinematic performances with simulated fabric, hair and secondary motion. The skirt uses Blender Cloth. Fine details such as strands, beards, embroidered panels, jewellery and claws have their own guides or follow the rig, so the sleeve checks cannot certify clearance for every detail.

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
  --roles defend --wizards 0 --frames 0 87 92 106 144
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles surrender --wizards 0 --frames 0 26 69 120
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles cast --wizards 0 --frames 0 40 103 121 190
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles vision --wizards 0 --frames 0 10 42 91 125
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles vortex --wizards 0 --frames 0 45 161 226 269
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" \
  --roles summon --wizards 0 --frames 0 42 64 150 200
```

For quick iterations, use a separate folder with `--samples 16` or `--width 448`. Inspect against a coloured surface. The discovery pose at tick 400 is the comparison with the painted benchmark. Compare foot to crown at the same scale, including the eye line, shoulder clasp, hand spread, cuff openings, gold lining, waist and train. Check early and late poses and the transition between them.

Use a fresh folder after a source change. Only resume the same settings and source. A JSON record completes each PNG, so an interrupted frame renders again on the next run. For final art omit `--frames` and render one wizard at a time. Omitting `--wizards` renders the whole cast. Only render `--roles axe spear` to rebuild guards.

```sh
python3.11 "$stage/render.py" --base "$MOM_CINEMA_BASE" --out "$work" --wizards 0
python3.11 "$stage/pack.py" --out "$work/reels" "$work/"*-00
```

[pack.py](pack.py) checks framing, foot contact and the recoil before publishing a take. Each `.reel` is a seekable ZIP with individually encoded WebP frames and a small `take.json` containing the projected fingertips for each exposure. The close-up stores the head pivot in the same field. RGB uses quality 91 for the figures and 89 for the portal, both with sharp chroma conversion. Alpha is lossless at playback resolution. Keep raw renders, the CC0 source library and reference captures outside Git. Copy only reviewed reels to [cinema](../../../../game/magic/cinema/) and guard plates to [banish/hdart](../../../../game/magic/banish/hdart/). Run the [studio checks](../../../studios/README.md#development-checks) and update the [inventory](../../../coverage/assets.tsv) before release.

For release checks, decode every exposure with the game's own WebP conversion. This also checks the edges of each silhouette after compression, the feet throughout defense, surrender and summoning and the centre of each close-up. The test logs one count per take.

```sh
MOM_CHECK_REELS=1 python3 macos/with_go_cache.py go test -count=1 -mod=readonly -parallel=4 -run TestDeliveredFrames -v ./game/magic/cinema
```

The older [painted landscape](exile.png) and [art brief](../../prompts/exile.txt) remain available for comparison. The chamber uses the laboratory.

## Loading the performances

Ordinary development builds stream the reels from the checkout. The loader first checks the compiled source location. For a build made with `-trimpath`, run inside the checkout or place the executable under it. Use the [bundle builder](../../../build.py) for a self-contained Mac build. The signed game and Cutscene Studio use only their own `Contents/Resources/Art/cinema`. Combat Studio and Map Studio omit these films.

The `embedcinema` tag gives the manifest tools a Go file list without building a game. Leave this tag off game builds. Combining the seven takes of every actor and the other HD artwork in a single executable can exceed the Go linker's read-only section limit.
