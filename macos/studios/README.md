# Map, Cutscene, Combat and Diplomacy Studios

Use the standalone apps in `dist/` to inspect maps, animations and dialogue without loading a campaign. They share the game's Metal renderer. Map Studio saves layouts in a separate Maps folder. The other studios use your local Classic sound and music archives.

From the repository root, follow the [setup guide](../../README.md) to set `MOM_DATA`. Build once, then open any app whenever needed.

```sh
python3 macos/with_go_cache.py python3 macos/build.py --hd --data "$MOM_DATA"
open "dist/Map Studio.app"
open "dist/Cutscene Studio.app"
open "dist/Combat Studio.app"
open "dist/Diplomacy Studio.app"
```

The game still starts at the opening movie. To work from source, run `python3 macos/with_go_cache.py go run -mod=readonly ./game/magic -sandbox=cutscenes -data "$MOM_DATA"`. Use `-sandbox=combat` for the unit viewer. Add `-music=false` to start these two studios muted.

## Diplomacy Studio

Start with Merlin greeting Tlaloc on line **42.01**. Tap **← / →** to change who speaks. The line stays selected. To compare voices against the same musical opening, choose a **Fixed** theme under **Background music**, turn on **Sync music to replay** and click **Tour wizards**.

| Try this | Control |
| --- | --- |
| Pick an exchange | Choose **Situation**, then **Line**. **↑ / ↓** steps through that list. **Find line** or **/** searches all situations by words or number. Hover over a result or use the arrow keys to read the full page. Click or press Return to play it. Escape cancels. |
| Hear the same line with different names | Choose **Player name** or press **N**. Type your own name and select the custom entry to hear the neutral recording. **X** swaps the two roles when both are stock wizards. |
| Compare several takes hands-free | **Tour wizards** or **T** cycles the cast. **Tour names** cycles the 14 stock names and the custom entry on a line that addresses the player. **Tour lines** walks the selected situation. Each tour starts with your current choice and makes one pass. **L** loops a tour or a single line. |
| Compare two setups | Press **A** to save the current setup. Change the cast, line, score or mix. Press **B** to switch back and forth. The comparison lasts until you close the window. |
| Check the mix | **Follow speaker** uses each wizard's own normal or hostile theme. A **Fixed** theme stays with you across the cast. **M** toggles music. Drag the two volume sliders independently. **Duck music** softens the score during speech. **Game mix** restores the defaults. |
| Repeat a passage | **R** replays the line. Music continues between pages by default. **C** toggles **Sync music to replay** to restart the score with each take. Space or a click on the picture pauses or resumes the voice. Drag the waveform to seek. **F** hides the controls. Escape brings them back. |

The full English installation has 383 archive lines and 17 prompts and counteroffers. **Addresses by name** collects the 102 lines with named takes. **Archive only** includes 112 lines without an ordinary campaign trigger. The studio uses example cities, spells, treaty terms, gold and dates to fill in the text. The recordings handle these details generically, just as they do [in a campaign](../../docs/rules/diplomacy.md#spoken-audiences-in-the-remaster).

The HD build includes the [private voice banks](../voices/README.md#use-the-english-voice-pack) if installed. Missing recordings leave the words on screen. To rebuild just this studio from the existing HD app's installed data, run the following command.

```sh
python3 macos/with_go_cache.py python3 macos/build.py --studio diplomacy
```

For a source run, point at the local banks and Classic directory. Add `-music=false` to start with just the voices.

```sh
MOM_VOICES="$PWD/.build/voices/WizardVoices" python3 macos/with_go_cache.py \
  go run -mod=readonly ./game/magic -sandbox=diplomacy -data "$MOM_DATA"
```

## Map Studio

Launch **Map Studio.app** or use `-sandbox=map` with the source command above. It opens a fresh medium world. **New map** offers three land sizes and two blank canvases, grassland and ocean. Every choice creates one 60 × 40 Arcanus and one 60 × 40 Myrror. Switch planes with **Tab** to inspect the same position and zoom.

| Action | Control |
| --- | --- |
| Paint a tile or a continuous stroke | Select **Terrain**, **Nodes & sites** or **Resources**, then a picture. Click or drag. Terrain brushes cover 1, 3 or 5 tiles on a side. |
| Compare a resource against different terrain | Paint the resource on land, then paint new land types underneath it. Hover for a magnified view. Water clears objects and updates nearby coasts and lakes. |
| Sample or remove a feature | Option-click to pick it up as the current brush. Right-click or use **Erase object** to clear it. Removing a node leaves grass. |
| Inspect influence | Hover a node or toggle **Auras** with **A**. The colors show each realm's actual footprint. A new node needs space for its aura. Changing its realm keeps the footprint. |
| Preview node magic | Wild nodes twinkle in their realm color on the map and in the magnifier. Under **Nodes & sites**, choose a banner to preview a meld across the entire footprint. **Guardian** adds a gold rim and **Warped** adds a violet spiral. Choose **Wild** to clear the preview. The banner preview follows you between planes and only appears while a site brush is active. It leaves the saved map unchanged. |
| Check a tower | Place a tower on land. Its paired entrance needs an empty square on the opposite plane. Water there becomes a small island. Clearing an entrance removes its twin. |
| Mark a capital | Choose **Mark start** and click empty land away from the edges. Right-click a numbered marker to remove it. Numbers identify locations. Each wizard draws a position independently of those numbers. |
| Compare starting sites | With **Mark start** selected, hover over empty land or an existing marker. The outline includes the city center and its 20 surrounding tiles. The survey estimates population capacity, production and gold before buildings or competing cities. Distance to the nearest other marker accounts for east–west wrapping. The editor flags isolated islands and sites below the initial population of 4,000. |
| Move the view | Scroll over the map or use **+** and **−**. Hold Space and drag, or use arrow keys. **0** fits the whole plane. **G** toggles the grid. |
| Undo or redo | Command-Z and Shift-Command-Z work across both planes. The last 64 strokes are available until you create or open another map. |
| Manage maps | Command-N creates a map. Command-S saves both planes. Shift-Command-S saves a copy. Command-O opens the library. Escape cancels a dialog. |

Map files live under `~/Library/Application Support/Master of Magic HD/Maps/` with the extension `.mom-map`. Back up this directory with your personal saves. A layout records terrain variants, resource and site locations, node footprints and start markers. It contains no original artwork, armies or player data. Keep personal layouts outside Git.

### Play a saved map

1. Save in Map Studio. Open **New Game** in the HD game and use **Campaign map** at the lower left. The list refreshes every time you open it. Use the wheel, scrollbar or Page Up and Page Down for longer lists.
2. Select a map to see both planes. Gold dots mark possible capitals. **Auto** means that plane has no markers. The size is fixed while a saved map is selected. Select **Random map** to use the land-size dropdown again.
3. Choose difficulty, opponents and magic, then continue through wizard creation. The selected layout stays in memory for this visit to New Game. Re-select a map to pick up edits made in Studio. A new visit defaults to random generation.

For four opponents you need five **sites** across the wizards' home planes. Markers are optional. The human draws first, followed by the rivals. Each wizard draws a random unused marker on Arcanus, or on Myrror with the Myrran retort. Five Arcanus markers cover five Arcanian wizards. If one wizard is Myrran, that wizard uses a Myrror marker or an automatically chosen location there. Extra markers remain unused. Neutral towns settle after the wizards.

When a plane runs out of markers the [capital picker](../../game/magic/settlements.go) considers food, nearby encounters and separation from other capitals. On crowded maps it uses the farthest remaining free site. A plane with too little empty land for the actual roster returns you to Game Options with a notice. Leave room for Myrran opponents as well as your own wizard.

Every campaign keeps the terrain, resources, sites and node footprints you saw in Studio. Guardians and treasure roll afresh for the campaign. Capitals, neutral towns, roads and exploration belong to that game. Saving a campaign stores the played world independently, so editing or removing a layout never changes an existing game.

For implementation and tests see [brushes](../../game/magic/maplib/paint.go), [layout validation](../../game/magic/maplib/layout.go), [storage](../../game/magic/maplib/map_library.go), [controls](../../game/magic/studio/map_app.go), [palette and inspector](../../game/magic/studio/map_view.go), [node previews](../../game/magic/studio/map_nodes.go), [dialogs](../../game/magic/studio/map_dialog.go), [input tests](../../game/magic/studio/map_test.go), [campaign picker](../../game/magic/setup/hd_maps.go) and [start and reload tests](../../game/magic/map_campaign_test.go).

## Compare scenes

* **Discovery** opens with Merlin, a dove and Summoning Circle. Listen through the ascent at 1×. Press **R** to replay, then **Return** partway through the climb to hear the shortcut. Pause at **Crescendo** and change **Rarity** to compare the effects at their peak. Try **Revelation** and the two page turns. Switch **Source** to **Lair treasure** to see the shorter ending.
* **Summoning** places the caster beside the circle. Choose a visitor, then compare your arrival with a Detect Magic report. [See timing and controls](#summoning).
* **Town spells** previews [all 29 town effects](../../docs/rules/town-spells.md), including each color of Spell Ward. Select **You**, a rival, or **An unknown wizard** under **Caster**. Try the walled city, village and enchanted port on either plane. Choose **Before**, **Crest** and **After** to inspect the same plots, then pause and cycle spells. The studio uses a sample town and scripted losses for Earthquake. It plays the game's realm music and waits for the full sound effect before looping.
* **Outpost** lets you choose the settlers, plane, banner and terrain. Pause at **Plant flag**, then cycle **Terrain** or **Plane** to compare [all 18 landscapes](#outpost-landscapes) at the same moment. Use **Arrival** for a clear view before construction starts. The enlarged wagon detail is only in the studio.
* **Banishment** follows a fortress capture. Pause at **Strike** to compare the casting hand of each invader. Choose **Defender** under **Player** to switch music and see the message the defeated player receives. Change **Outcome** to compare exile, loss of the last city and dissolution of the remaining realm. **Raiders** bring only the guards. Select them to inspect the scene without the discharge, scream or ascent.
* **Mastery** lets you cast the final spell, watch a rival fall into the vortex and preview the victory or defeat announcement. Choose **Rival** in the jump controls to compare both faces. [Shot list and timing](#mastery-and-apparitions).
* **Combat Studio** opens on [Warp Creature](#combat-effects) over High Elf Longbowmen. Press **1** to return to the duel with a Guardian Spirit. Choose either combatant from the 196 entries. **Duel** includes both sides, **Formation** shows the selected survivors, and **One figure** isolates a single model. Choose a heading, terrain, banner and zoom limit. In a duel the camera can pull back to fit both sides. At 5× the source sprites can look softer than at game scale.

Click a field to open its list. Type a name or several words such as `high elf long`. Use the wheel or scrollbar, or select with ↑ ↓ and Return. Escape cancels. The arrows beside a field cycle the current choice. The spell arrows stay in the selected realm and rarity. Searching the full spell list can change both together. **From books** follows the selected wizard's books. The five overrides are dove, scarab, snake, black cat and imp.

| Control | Result |
| --- | --- |
| Space or click the picture | Pause or resume. While playing, a changed selection starts from the beginning. |
| Skip to book or Return during discovery | While playing, blend into the end of the ascent. While paused, jump to the first frame of the book. Return also works with the controls hidden. |
| Drag the timeline | Seek, then resume if the scene was playing. |
| ← / →, Home / End | Pause and step one frame, or jump to the first or last frame. |
| Jump to frame | Pause at a named moment. Change the cast, unit or terrain to inspect the same frame. |
| R / L | Replay from the start or toggle looping. |
| S / M | Cycle 1×, ½× and ¼×, or toggle sound. Scrubbing and slow motion are silent. |
| F / Escape | Hide the controls or bring them back. |
| C in Cutscene Studio | Toggle **Full music**. Hold the last scene through the entire cue and its decay. |
| 1 / 2 / 3 / 4 in Combat Studio | Choose Units, Spells, Abilities or Status. Each tab remembers your last selection until you quit. |
| / or Find | Search the current combat list. Type words, use ↑ / ↓ and Return. Escape cancels. |
| ↑ / ↓ or T in Combat Studio | Browse the previous or next entry, or toggle Tour to play the entries in sequence. |
| X in Combat Studio | Swap units, banners and facing when two different sides are available. |

The short loops favor quick comparisons. Full music leaves the action at normal speed. With the current synth, the complete discovery take is about 20.23 seconds and the founding take is 23.25 seconds. The inactive studio suspends when the other window has focus.

## Discovery timing and artwork

Use [quill18's recording around 56 seconds](https://www.youtube.com/watch?v=DWim5X1-qHw&t=56s) for the composition and page motion. The fade starts around 57.1 seconds and the book appears around 59.4. That short interval could include a skip. Commentary obscures the musical attack. The [1.31 reconstruction of the learning sequence](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/Spellbook.c#L2182-L2580) places the one-shot music before the first fade. The uninterrupted HD sequence follows the locally synthesized discovery music, cue 40. Its ascending harp run ends at XMI tick 850, or 7.08 seconds at 120 ticks per second.

The 2240 × 1400 stage uses 320 × 200 logical coordinates at 7×. The center of the caster is near x=113 with the feet near y=175. The light emerges from the pages at (171, 136). The familiar stands near (211, 182). The viewer starts the fade over an unlit chamber. In a campaign it covers the actual preceding view.

Pause at frame 100 and change **Familiar** to compare all five [animated companions](../art/stage/familiars/README.md) in the same lighting. The scarab has its wing covers open. Drag back to frame 36 to see them closed. **From books** uses the same selection as the campaign. [Compare all five in motion](../../dist/Previews/Familiars.mp4).

| Frame at 60 Hz | Time from cue | Opening example |
| --- | --- | --- |
| 0–13 | 0.00 s | Fade down. |
| 14–314 | 0.23 s | The laboratory rises from black. Light pulses with the chords. Inspect frame 69. |
| 315–424 | 5.25 s | The trails accelerate with the harp. The column peaks on the brass at frame 399 (6.65 s) and fades over the last ten frames. |
| 425 | 7.08 s | The upward sweep resolves. The open book shows the undeciphered row at lower right. |
| 450–491 | 7.50 s | Two blue-white spirals flare with the bells. Ink spreads from the middle outward over frames 455–480. Inspect frame 468. |
| 521 and 543 | 8.68 s and 9.05 s | Two 22-frame turns. Inspect frames 529 and 556 for the front and back print. |
| 565 | 9.42 s | Research choices are ready. The short studio loop holds this spread another 90 frames. |

In a campaign, left-click or press Return, Space or Escape during the fade or the tower. The current pose continues moving while the music blends into its final 14 frames of ascent (233 ms). The player finishes any sound already queued on the device first. A late click lets the remaining notes finish. One press always leaves the reveal to play. A separate press in the book advances to the turn or dismisses a reward.

The [discovery sequence](../../game/magic/game/hd_discovery.go) and [studio](../../game/magic/studio/app.go) share the [cue player](../../game/magic/music/cue.go). It renders the score once, crossfades both stereo channels together and drives the scene and ink from the same playback position. Muted playback and silent tests use the 60 Hz timeline. With Oto 3.4 on this Mac, each AudioQueue callback requests 1,536 stereo frames. The source buffer is 40 ms at 44.1 kHz. The visual clock accounts for four output buffers, about 139 ms of queued sound. Recheck these values against the device clock if the audio backend changes.

The studio supplies a small, consistent set of neighboring spells to make comparisons repeatable. In play, the row and adjacent pages follow the player's actual spell list. If the next spread is already research there is only one turn. A treasure or exhausted research pool gets a 120-frame inscription and fade with no picker. The studio shows the destination spread for inspection. The game waits for input there.

| Surface | Implementation |
| --- | --- |
| Cue and event routing | [ResearchNewSpell and showOutpost](../../game/magic/game/game.go), [doLearnSpell](../../game/magic/game/learn-spell.go), [cue renderer](../../game/magic/music/music.go) |
| Cast and staging | [Chamber](../../game/magic/game/hd_laboratory.go), [Blender performances](../art/stage/conquest/README.md), [playback](../../game/magic/cinema/reel.go), [art prompts](../art/prompts/), [Blender lectern](../art/stage/lectern.py) |
| Realm and rarity | [Column shader](../../game/magic/game/hd_column.kage) and [effects](../../game/magic/game/hd_elements.go). Arcane uses orbiting stars, Nature weather, Chaos flame and embers, Death mist and eclipse, Life feathered light, Sorcery reflected casters. Rarity changes the intensity and layers while keeping the cue points fixed. |
| Book | [Study layout](../../game/magic/spellbook/hd.go), [runes](../../game/magic/spellbook/hd_runes.go), [ink and two-sided page geometry](../../game/magic/spellbook/hd_inscription.go). Each leaf bends in 72 strips using the real facing pages as textures. |
| Founding | [Arrival and standard](../../game/magic/game/hd_founding.go), [crew atlas](../../game/magic/unitview/hd_founder.go), [Blender travel poses](../art/stage/founders.py) |
| Unit rehearsal | [Pose, camera and movement](../../game/magic/combat/rehearsal.go), [shared projectile art](../../game/magic/combat/hd_volley.go), [unit scenes](../art/figure/README.md) |
| Controls and transport | [Input](../../game/magic/studio/app.go), [fields](../../game/magic/studio/choices.go), [layout](../../game/magic/studio/view.go), [timeline](../../game/magic/studio/stage.go), [audio](../../game/magic/studio/sound.go) |

### Compare the cast

Pause at **Crescendo**. Step once to frame 400 to see Merlin at the same point as the [reference comparison](../../dist/Previews/Merlin-joined.jpg). Watch the fingertips track the star and the shoulder and sleeve respond as the arm rises. Select **Sorcery** to see the moving reflections. The discovery and summoning wizards, the two sides of a banishment, the Mastery performance and the apparition all use the [same character rig](../art/stage/conquest/README.md). The [individual paintings](../../game/magic/skin/skin.go) also appear on the portrait buttons, in wizard selection and in the Mirror. The [opening duel](../opening/cinema/README.md) uses the same two heads as the chamber.

[Merlin in motion](../../dist/Previews/Compare-Merlin.html) opens at the two matched camera angles. Choose **Wipe** and drag across the chamber to compare proportions. Play at 1×, ½× or ¼×, and use **Match pose** to return to the screenshot. The page reads local files in the same preview folder.

Open the [portrait gallery](../../dist/Previews/Wizard-Revision/index.html) on this Mac to turn each head, compare the eyes, nose or mouth at the same scale and play the finished scenes. Choose **Classic** for the original portraits and casting poses. The [cast viewer](../../dist/Previews/Wizard-Revision/Cast.html) pairs the paintings with the delivered frames. To generate that page from the checkout, see [Review the cast](../art/stage/conquest/README.md#review-the-cast). It works without game data.

The [4K cast movie](../../dist/Previews/Wizard-Revision/Cast.mp4) shows the same action for all 14 wizards at once. Follow the sleeves of Merlin’s [joined robe](../art/stage/conquest/README.md#the-shoulder-seam) as he lifts his arms. Watch how the skull painted on Tlaloc’s chest moves with his breathing. The apparition and audience close-ups end above the arms. To see a wizard answer in the crystal, request an audience in a campaign or play **Audience** in the local gallery. In the still viewer, press **B** for the previous render and **[** or **]** to move between changes.

## Banishment

The [game and viewer share one scene](../../game/magic/banish/scene.go). At 60 updates per second, guards enter from frame 53 and the raised hand starts gathering light at 132. The discharge and voice meet at 185. The defender rises at 290. The outcome appears after 343. The regular scene lasts 448 frames, about 7.47 seconds. **Full music** holds the result through the end of the selected score. [Rebuild the actors](../art/stage/conquest/README.md) from their editable 3D rigs.

Choose **Charge** (172) and **Defender** beneath the jump buttons to see the wizard shielding their eyes. Step to 185 for the hit, or choose **Strike** (221) to see the recoil through the fading flash. Switch to **Feet** to watch the robe meet the floor until **Ascent**. **Hand** shows the attacker's palm at full extension. These three controls change only the close-up. Use the **Player** field above for the musical perspective. Choose **Raiders** for a different ending. Use **Shield** (172), **Look up** (237), **Yield** (327) and **Outcome** (388) to inspect the glance toward the guards and the lowering of both hands. The wizard stays on the floor. The **Defender** and **Feet** close-ups remain available.

The [local pose comparison](../../dist/Previews/Banishment-poses.html) pairs six HD moments with the defender artwork in your Classic installation. Use ← and → to change phases and ↑ and ↓ to change wizards. The Classic column isolates the room and defender. In 1.31 the figure holds the same stance during Arrival and Guard. The four later images blur and stretch that figure upward. The labels and times follow the HD performance.

To [regenerate the comparison](../coverage/poses/main.go), set `MOM_DATA` to the Classic DOS directory. The tool reads the original palette and poses, runs the game renderer, then writes a single private page in a fresh directory. Keep that page out of version control.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py go run -mod=readonly ./macos/coverage/poses --out "$out"
open "$out/Banishment-poses.html"
```

Use a private native save as the environment for the graphics check. The check changes only the in-memory cast. `chamber` enters the campaign’s film player, then inspects the guard-only variant. `victors` checks every wizard in both roles during approach, charge, recoil and outcome. `ending` includes the other outcomes and the following victory sequence.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py python3 macos/coverage/render.py --out "$out" --load "$save" chamber victors ending
```

## Summoning

Choose **Summoning** and try the Fire Giant with Merlin. The [wizard's performance](../art/stage/conquest/blocking.py) starts with one hand out, following the circle with the eyes. The fingertips rise with the guest, reaching full height as the visitor clears the circle on tick 128. The sleeve and outer silk continue to settle as the hand comes down. The [game and studio](../../game/magic/summon/hd.go) both composite the same caster, light, visitor and caption.

**Guest** lets you search 44 creatures, two hero illustrations, a champion and an artifact. The visitor artwork stays independent of the wizard. During play the offer can supply a particular hero's portrait or an item's artwork and name. **Full arrival** and **Detect Magic** run from tick 0 through 400. Detect Magic shows the other wizard’s name and keeps the location private. **Short report** is a Studio shortcut to tick 300 with the guest already present. Pause during the last 100 ticks and switch between them to check that the wizard keeps the same pose.

Try War Bears, Giant Spiders, Stone Giant and Great Wyrm to hear each tier of summoning music. Selecting a guest shows the spell's rarity where applicable. The three extra creatures without summoning spells use the Common preview. Heroes, champions and artifacts use the strongest cue. **Short report** has a finite timeline for scrubbing. In game, Detect Magic reports name the caster and wait for a click, Escape, Return or Space.

The [four-tier music comparison](../../dist/Previews/Summoning-music.mp4) plays the first 401 ticks of each of those summons with Merlin. The chapter markers switch at each arrival. Choose **Full music** in Studio to hear an entire cue.

## Mastery and apparitions

Under **Sequence**, select **Invocation**. The wizard on the left has their own casting performance. The face on the right follows the rival through the portal. The viewer rehearses one rival in 720 ticks (12 seconds). The game [adds a nine-second orbit per additional rival](../../game/magic/mastery/ceremony.go). The hands open as the portal forms and settle with the closing light. The hair and fabric also move across orbit boundaries.

| Jump | Frame | What to check |
| --- | --- | --- |
| Vortex, Reach | 57, 180 | The hands open toward the vortex. Follow the light at the extended palm. |
| Rival, Descent | 263, 428 | The portrait is a moving close shot with independent eyes and jaw. |
| Release, Close | 615, 693 | The rival departs, the hands lower and the glow fades. |

Switch to **Victory** or **Defeat** and compare **Arrival**, **Turn**, **Reign** and **Fade**. The same [close-up](../../game/magic/skin/portal.go) appears when a wizard casts a [world enchantment](../../game/magic/game/hd_discovery.go). To see the transition into the spell emblem, add `apparition` to the [private game checks](#banishment).

## Outposts and combat

Founding uses cue 107. A crew member emerges at frame 122, walks forward, raises the short pole at 170 and plants it at 182. The ground contact then stays fixed as the cloth opens. At 252 the game continues to naming. The studio uses 300 settlers and starts on grassland. Its full score option holds the completed outpost. The crew sheet has 16 poses for each of 14 peoples. The pole and cloth are drawn separately so the hand can guide the pole during the approach.

### Outpost landscapes

[The ceremony](../../game/magic/game/hd_founding.go) reads the terrain under the new outpost on its own plane, even if the camera has moved to the other plane. The new road leaves the landscape intact. A raised volcano takes precedence. Each terrain has one painting per plane, shared by its tile variants. Neighbors and resources do not change the scene. [Settlement rules](../../game/magic/game/outpost_site.go) exclude open water, shore, lakes and magic nodes.

[The landscape list](../../game/magic/skin/founding.go) also supplies the Studio picker. The two existing grasslands serve as the fallback for an unknown site. The built-in ImageGen tool used those paintings as references for the other 16. Each prompt names its reference. The renderer fills the 2240 × 1400 stage with a centered crop. When replacing a painting, check the sun at (83, 50), the wagon tracks, the three house sites and the flagpole base near (163, 134) in 320 × 200 logical coordinates. The renderer adds river glints, crater light and embers, marsh mist, desert dust and snow behind the settlement.

| Terrain | Arcanus | Myrror |
| --- | --- | --- |
| Grassland | [Painting](../../game/magic/skin/firstlight.png) · [Prompt](../art/prompts/firstlight.txt) | [Painting](../../game/magic/skin/strangedawn.png) · [Prompt](../art/prompts/strangedawn.txt) |
| Forest | [Painting](../../game/magic/skin/founding-arcanus-forest.png) · [Prompt](../art/prompts/founding-arcanus-forest.txt) | [Painting](../../game/magic/skin/founding-myrror-forest.png) · [Prompt](../art/prompts/founding-myrror-forest.txt) |
| Hills | [Painting](../../game/magic/skin/founding-arcanus-hill.png) · [Prompt](../art/prompts/founding-arcanus-hill.txt) | [Painting](../../game/magic/skin/founding-myrror-hill.png) · [Prompt](../art/prompts/founding-myrror-hill.txt) |
| Mountain | [Painting](../../game/magic/skin/founding-arcanus-mountain.png) · [Prompt](../art/prompts/founding-arcanus-mountain.txt) | [Painting](../../game/magic/skin/founding-myrror-mountain.png) · [Prompt](../art/prompts/founding-myrror-mountain.txt) |
| Volcano | [Painting](../../game/magic/skin/founding-arcanus-volcano.png) · [Prompt](../art/prompts/founding-arcanus-volcano.txt) | [Painting](../../game/magic/skin/founding-myrror-volcano.png) · [Prompt](../art/prompts/founding-myrror-volcano.txt) |
| River | [Painting](../../game/magic/skin/founding-arcanus-river.png) · [Prompt](../art/prompts/founding-arcanus-river.txt) | [Painting](../../game/magic/skin/founding-myrror-river.png) · [Prompt](../art/prompts/founding-myrror-river.txt) |
| Swamp | [Painting](../../game/magic/skin/founding-arcanus-swamp.png) · [Prompt](../art/prompts/founding-arcanus-swamp.txt) | [Painting](../../game/magic/skin/founding-myrror-swamp.png) · [Prompt](../art/prompts/founding-myrror-swamp.txt) |
| Desert | [Painting](../../game/magic/skin/founding-arcanus-desert.png) · [Prompt](../art/prompts/founding-arcanus-desert.txt) | [Painting](../../game/magic/skin/founding-myrror-desert.png) · [Prompt](../art/prompts/founding-myrror-desert.txt) |
| Tundra | [Painting](../../game/magic/skin/founding-arcanus-tundra.png) · [Prompt](../art/prompts/founding-arcanus-tundra.txt) | [Painting](../../game/magic/skin/founding-myrror-tundra.png) · [Prompt](../art/prompts/founding-myrror-tundra.txt) |

[Compare both planes](../../dist/Previews/Animation-studio/terrain/index.html) or [watch all nine terrains together](../../dist/Previews/Animation-studio/terrain/Founding.mp4). These private local previews are absent from a fresh clone. The movie holds race and banner constant, with one 4.2-second pass per plane.

With the HD app built and a [turn-one save](../coverage/README.md#reproduce-one-observation) available, run [the founding probe](../coverage/probe_founding.go.txt) below. It uses temporary grids, sets the camera to the opposite plane and checks the actual painting drawn at frame 182 for every site. The `notices` group checks the handoff to naming after a skip. To use another save, add `--load /path/to/campaign.magic-save`. Choose a campaign where the human player still has a fortress.

```sh
out=$(mktemp -d)
python3 macos/with_go_cache.py python3 macos/coverage/render.py founding notices --out "$out"
```

A separate check on a disposable campaign copy exercised the build command and event queue all the way through naming. Test settlers founded 16 outposts on unmodified sites, eight terrain types per plane. The map offered no eligible volcanoes. Six more builds covered Raise Volcano, grassland changed to forest, and forest changed back to grassland on each plane. All 22 kept the expected landscape through naming with the camera on the opposite plane. These additional orders used a temporary test driver.

## Combat effects

[Browse the local timeline index](../../dist/Previews/Combat-effects/index.html) for a quick comparison. Try `fire bolt, ice bolt, lightning bolt` and choose **Impact or reaction**. Select a thumbnail to see every stop, switch outcomes and copy the exact frame details. This private page is generated locally by the [inspector](../../docs/rules/combat-effects.md#studio-checks) and is absent from a fresh clone.

Open **Combat Studio**, press **2** and type **/** followed by a name, realm or category. For example, try `chaos curse` or `lightning`. Press **Return** to use a match. **T** plays one outcome per entry. To review a particular moment, pause, click its name under **Jump to frame** and use ← / →. If reporting a problem, include the tab, effect, outcome and frame number. The unit, view and terrain help reproduce visual overlaps.

| Tab | Try this |
| --- | --- |
| **1 Units** | Choose a company and opponent. Stop at **Release** and **Impact** to compare different ranged attacks. |
| **2 Spells** | **Warp Creature** → **With Holy Weapon** shows both a friendly glow and a curse. Compare **Resisted** after the coil clears. **Call Lightning** has three, four or five strikes and a test with five hits on one company. Each bolt has its own stop. Try **All resist** on **Wrack**, or switch **Mass Invisibility** between friendly and enemy perspectives. |
| **3 Abilities** | Try **Fire Breath**, **Stoning Gaze** and **Life Steal**. Choose **Magic Vortex** under Spells to see the traveling vortex, then **Vortex eye** or **Vortex arc** here to see its hits. |
| **4 Status** | The unmodified company is on the left in **Compare**. Select **Heroism** and add **Weakness** under **Combine with**. Check **Web** and **Black Sleep** separately. This list includes enchantments applied before entering battle. |

**Spells** has 92 battle spells plus Chaos Channels from Call Chaos and the unit ability Summon Demons. **Abilities** has 18 attacks and hazards. **Status** has 48 lasting effects. Army views put allies below and enemies above. For a closer view choose **Targets** or **One each**. The Studio provides an appropriate subject for restricted spells and uses the actual creature for a summon. You can deliberately try combinations that could never occur during a game.

The [preview timeline](../../game/magic/combat/preview.go) and [staging](../../game/magic/combat/hd_preview.go) use the [live effects](../../docs/rules/combat-effects.md). Units are temporary. Outcomes are examples chosen for comparison. The Studio compresses the wait for the next turn and never spends mana, rolls resistance or loads a save. See [render checks](../../docs/rules/combat-effects.md#studio-checks) for the automated pass.

### Unit animations

Combat rehearses **Idle**, **Move**, **Melee**, **Ranged** when available, **Defend**, **Emerge** and **Turntable**. These use the battle camera, terrain, figure sheets, pose selection and volley painter. The eight-way turntable holds each facing for 24 frames. For **Ranged**, the action list and the flight chapter identify the [projectile](../../docs/rules/map-feedback.md#ranged-attacks). Compare Malleus and Magicians with Priests and Warrax. Inspect **Release** at 22, the named shot at 32 and **Impact** at 44. Replay from Ready to hear the cue at 19. Recovery lasts long enough for the whole sound, so a fireball takes longer to loop than an arrow. These previews do not roll damage, spend ammunition or determine which actions are legal on a campaign tile.

## Development checks

The [packager](../build.py) signs each app with a separate identity. Cutscene Studio carries SPELLDAT, DESC, MUSIC, SOUNDFX and BUILDDAT. Combat Studio carries SPELLDAT, CMBTSND, NEWSOUND and SOUNDFX. Map Studio carries TERRAIN and TERRSTAT plus the landscape and interface art it uses. Their art is self-contained. On APFS the builder clones the large images so the apps can share disk blocks. Keep the apps and any recordings with licensed audio private.

For repeated captures, use `studio.New`, copy `app.Stage().Take()`, change the inputs and call `app.Inspect(take, frame)`. In the Metal draw loop call `app.Draw` for a 2560 × 1440 view with controls, or `stage.DrawFrame` on a 2240 × 1400 target for the scene alone. Valid frame numbers run from zero through `stage.Duration()-1`. `stage.Soundtrack()` supplies stereo float32 at 44.1 kHz, 735 sample pairs per frame, or nil for a silent take. Close the app when done.

Render the lectern and founders with `bpy` 4.5.9 and Python 3.11. With the [figure environment](../art/figure/README.md) installed under `.build/bpy`, use `PYTHONPATH="$PWD/.build/bpy" python3.11 macos/art/stage/lectern.py` and repeat with `founders.py`. Running them overwrites the project PNGs. Use a separate working copy to compare new renders. Recheck [the asset hashes](../coverage/assets.tsv) whenever the art changes.

```sh
# From the repository root with MOM_DATA exported
python3 macos/with_go_cache.py sh -ec '
  go test -count=1 -mod=readonly ./game/magic/music ./game/magic/studio ./game/magic/cinema ./game/magic/mastery ./game/magic/banish/... ./game/magic/spellbook ./game/magic/game ./game/magic/unitview ./game/magic/combat
  # This additional check requires a bundled, restored opening.
  python3 macos/verify_assets.py --app "dist/Master of Magic HD.app" --studios
'
```

On 15 December 2026, tests covered both spell sources for all 214 spells, all 24 realm and rarity combinations, control changes and cue lengths. Metal checks sampled all 14 wizards and 14 founding crews, 196 moving and striking units and 68 ranged units.

Run `python3 macos/with_go_cache.py python3 macos/coverage/render.py study market --out "$(mktemp -d)"` to exercise the [page turns and handoff](../coverage/probe_study.go.txt) and [reward path](../coverage/probe_market.go.txt). These probes use silent playback. For the audio check, six live Studio runs placed the opening book between 7.079 and 7.094 seconds on the local AudioQueue clock, including interrupted takes mapped back to the full score. The game also passed seven loaded-campaign cases covering research, rewards, the last spell, mute and early and late clicks. A background window can draw the book a frame later. These measurements exclude any delay added by external speakers.

The [local gallery](../../dist/Previews/Animation-studio/index.html) contains 22 movies and 13 full-size JPEG XL captures. Choose **Wizards** for eight clips of discovery, summoning, banishment, surrender and Mastery. On **The challenge**, step to tick 141 to compare the [before and after](../../dist/Previews/Banishment-joined.jpg) or **Crescendo** on Holy Weapon to check Merlin’s face and cuffs. Compare [the full cue](../../dist/Previews/Animation-studio/movies/score.mp4) with [a skip at 2.30 s](../../dist/Previews/Animation-studio/movies/skip.mp4). The exported skip has no device queue, so the book opens at 2.53 s. The gallery is a private build result and is absent from fresh clones.
