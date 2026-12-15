# Cutscene Studio and Combat Studio

Use the two apps in `dist/` to check an animation without loading a campaign. The studios start before the game opens its profile, saves or presets. They use the game's Metal renderer and your local Classic sound and music archives.

From the repository root, follow the [setup guide](../../README.md) to set `MOM_DATA`. Build once, then open either app whenever needed.

```sh
python3 macos/with_go_cache.py python3 macos/build.py --hd --data "$MOM_DATA"
open "dist/Cutscene Studio.app"
open "dist/Combat Studio.app"
```

The game still starts at the opening movie. To work from source, run `python3 macos/with_go_cache.py go run -mod=readonly ./game/magic -sandbox=cutscenes -data "$MOM_DATA"`. Use `-sandbox=combat` for the unit viewer. Add `-music=false` to start muted.

## Compare scenes

* **Discovery** opens with Merlin, a dove and Summoning Circle. Click **Laboratory**, then change **Rarity** while paused. This compares the effects at the same instant. Try **Revelation** and the two page turns. Switch **Source** to **Lair treasure** to see the shorter ending.
* **Outpost founding** opens the racial caravan controls. Choose a race, plane and banner. **Disembark**, **Walk** and **Plant flag** show the transition at the cart. The enlarged wagon detail is only in the studio.
* **Combat** opens on High Elf Longbowmen shooting at a Guardian Spirit. Choose either combatant from the 196 entries. **Duel** includes both sides, **Formation** shows the selected survivors, and **One figure** isolates a single model. Choose a heading, terrain, banner and zoom limit. In a duel the camera can pull back to fit both sides. At 5× the source sprites can look softer than at game scale.

Click a field to open its list. Type a name or several words such as `high elf long`. Use the wheel or scrollbar, or select with ↑ ↓ and Return. Escape cancels. The arrows beside a field cycle the current choice. The spell arrows stay in the selected realm and rarity. Searching the full spell list can change both together. **From books** follows the selected wizard's books. The five overrides are dove, scarab, snake, black cat and imp.

| Control | Result |
| --- | --- |
| Space or click the picture | Pause or resume. While playing, a changed selection starts from the beginning. |
| Drag the timeline | Seek, then resume if the scene was playing. |
| ← / →, Home / End | Pause and step one frame, or jump to the first or last frame. |
| Jump to frame | Pause at a named moment. Change the cast, unit or terrain to inspect the same frame. |
| R / L | Replay from the start or toggle looping. |
| S / M | Cycle 1×, ½× and ¼×, or toggle sound. Scrubbing and slow motion are silent. |
| F / Escape | Hide the controls or bring them back. |
| C in Cutscene Studio | Toggle **Full music**. Hold the last scene through the entire cue and its decay. |
| X in Combat Studio | Swap units, banners and facing. |

The short loops favor quick comparisons. Full music leaves the action at normal speed. With the current synth, the complete discovery take is about 20.23 seconds and the founding take is 23.25 seconds. The inactive studio suspends when the other window has focus.

## Discovery timing and artwork

The visual reference is [quill18's recording around 56 seconds](https://www.youtube.com/watch?v=DWim5X1-qHw&t=56s). The fade starts around 57.1 seconds. The wizard, book and familiar share a wide shot. The book appears around 59.4, the inscription resolves by about 60.6, and research is visible by about 61.65. Commentary obscures the exact musical attack. The [1.31 reconstruction of the learning sequence](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spellbook.c#L2182-L2580) places the one-shot music before the first fade. The game uses cue 40 there and carries it across the cut to the book.

The 2240 × 1400 stage uses 320 × 200 logical coordinates at 7×. The center of the caster is near x=113 with the feet at y=177. The light emerges from the pages at (171, 136). The familiar stands near (211, 183). The viewer starts the fade over an unlit chamber. In a campaign it covers the actual preceding view.

| Frame at 60 Hz | Time from cue | Opening example |
| --- | --- | --- |
| 0–13 | 0.00 s | Fade down. |
| 14–131 | 0.23 s | The laboratory rises from black, pulses twice and fades out. Inspect frame 69. |
| 132 | 2.20 s | The open book shows the undeciphered row at lower right. |
| 163–208 | 2.72 s | Two blue-white spirals reveal the letters from the middle outward. The ink spreads over frames 171–200. |
| 228 and 250 | 3.80 s and 4.17 s | Two 22-frame turns. Inspect frames 236 and 263 for the front and back print. |
| 272 | 4.53 s | Research choices are ready. The short studio loop holds this spread another 90 frames. |

The studio supplies a small, consistent set of neighboring spells to make comparisons repeatable. In play, the row and adjacent pages follow the player's actual spell list. If the next spread is already research there is only one turn. A treasure or exhausted research pool gets a 120-frame inscription and fade with no picker. The studio shows the destination spread for inspection. The game waits for input there.

| Surface | Implementation |
| --- | --- |
| Cue and event routing | [ResearchNewSpell and showOutpost](../../game/magic/game/game.go), [doLearnSpell](../../game/magic/game/learn-spell.go), [cue renderer](../../game/magic/music/music.go) |
| Cast and staging | [Chamber](../../game/magic/game/hd_laboratory.go), [painted cast sheets](../../game/magic/skin/casting.go), [art prompts](../art/prompts/), [Blender lectern](../art/stage/lectern.py) |
| Realm and rarity | [Column shader](../../game/magic/game/hd_column.kage) and [effects](../../game/magic/game/hd_elements.go). Arcane uses orbiting stars, Nature weather, Chaos flame and embers, Death mist and eclipse, Life feathered light, Sorcery reflected casters. Rarity changes the intensity and layers while keeping the cue points fixed. |
| Book | [Study layout](../../game/magic/spellbook/hd.go), [runes](../../game/magic/spellbook/hd_runes.go), [ink and two-sided page geometry](../../game/magic/spellbook/hd_inscription.go). Each leaf bends in 72 strips using the real facing pages as textures. |
| Founding | [Arrival and standard](../../game/magic/game/hd_founding.go), [crew atlas](../../game/magic/unitview/hd_founder.go), [Blender travel poses](../art/stage/founders.py) |
| Unit rehearsal | [Pose, camera and movement](../../game/magic/combat/rehearsal.go), [shared projectile art](../../game/magic/combat/hd_volley.go), [unit scenes](../art/figure/README.md) |
| Controls and transport | [Input](../../game/magic/studio/app.go), [fields](../../game/magic/studio/choices.go), [layout](../../game/magic/studio/view.go), [timeline](../../game/magic/studio/stage.go), [audio](../../game/magic/studio/sound.go) |

## Outposts and combat

Founding uses cue 107. A crew member emerges at frame 122, walks forward, raises the short pole at 170 and plants it at 182. The ground contact then stays fixed as the cloth opens. At 252 the game continues to naming. The studio uses 300 settlers and a representative landscape. Its full score option holds the completed outpost. The crew sheet has 16 poses for each of 14 peoples. The pole and cloth are drawn separately so the hand can guide the pole during the approach.

Combat rehearses **Idle**, **Move**, **Melee**, **Ranged** when available, **Defend**, **Emerge** and **Turntable**. These use the battle camera, terrain, figure sheets, pose selection and volley painter. The eight-way turntable holds each facing for 24 frames. For Longbowmen inspect **Release** at 22 and **Impact** at 44. These previews do not roll damage, spend ammunition or determine which actions are legal on a campaign tile.

## Development checks

The [packager](../build.py) signs each app with a separate identity. Cutscene Studio carries SPELLDAT, DESC and MUSIC. Combat Studio carries CMBTSND and SOUNDFX. Their art is self-contained. On APFS the builder clones the large images so the apps can share disk blocks. Keep the apps and any recordings with licensed audio private.

For repeated captures, use `studio.New`, copy `app.Stage().Take()`, change the inputs and call `app.Inspect(take, frame)`. In the Metal draw loop call `app.Draw` for a 2560 × 1440 view with controls, or `stage.DrawFrame` on a 2240 × 1400 target for the scene alone. Valid frame numbers run from zero through `stage.Duration()-1`. `stage.Soundtrack()` supplies stereo float32 at 44.1 kHz, 735 sample pairs per frame, or nil for a silent take. Close the app when done.

Render the two Blender scenes with `bpy` 4.5.9 and Python 3.11. With the [figure environment](../art/figure/README.md) installed under `.build/bpy`, use `PYTHONPATH="$PWD/.build/bpy" python3.11 macos/art/stage/lectern.py` and repeat with `founders.py`. Running them overwrites the project PNGs. Use a separate working copy to compare new renders. Recheck [the asset hashes](../coverage/assets.tsv) whenever the art changes.

```sh
# From the repository root with MOM_DATA exported
python3 macos/with_go_cache.py sh -ec '
  go test -count=1 -mod=readonly ./game/magic/studio ./game/magic/spellbook ./game/magic/game ./game/magic/unitview ./game/magic/combat
  # This additional check requires a bundled, restored opening.
  python3 macos/verify_assets.py --app "dist/Master of Magic HD.app" --studios
'
```

On 15 December 2026, tests covered both spell sources for all 214 spells, all 24 realm and rarity combinations, control changes and cue lengths. Metal checks sampled all 14 wizards and 14 founding crews, 196 moving and striking units and 68 ranged units. The [campaign book probe](../coverage/probe_study.go.txt) (`python3 macos/with_go_cache.py python3 macos/coverage/render.py study --out "$(mktemp -d)"`) separately exercised page turns and handoff. The [local gallery](../../dist/Previews/Animation-studio/index.html) contains 13 movies and eight full-size JPEG XL captures from that review. It is a private build result and is absent from fresh clones.
