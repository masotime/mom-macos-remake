# Distributing the HD game across desktop, mobile and the web

## macOS HD build

The [Mac packager](../macos/build.py) now builds a **1,312,059,956-byte** local game with the full-resolution artwork, opening movie, soundtrack and Classic data. The previous installed game was 3,093,670,791 bytes. That saves **1,781,610,835 bytes (57.59%)**. These totals sum the file lengths in one signed app. They exclude the standalone studios, developer files, any installer compression and APFS block sharing.

For a controlled comparison, I also built `--hd --original-art` from the same source in a separate directory. This version externalizes three more images than the old build did. Both columns below use the same 44 MB executable. Sizes are decimal MB.

| Component | Development build | Compact build |
|---|---:|---:|
| 98 wizard performances including cues | 1,474.25 | 564.77 |
| 5 familiar performances including cues | 14.17 | 4.21 |
| 2,352 combat pose sheets | 737.88 | 327.60 |
| All other HD images | 413.98 | 188.11 |
| Opening movie | 131.05 | 131.05 |
| Restored opening frames and index | 226.65 | 0 |
| Executable | 44.00 | 44.00 |
| Private audio, archives, starting picks and icon | 50.86 | 50.86 |
| Signature, indexes, notices and plist | 0.84 | 1.46 |
| **Whole game** | **3,093.68** | **1,312.06** |

The compact build keeps the verified 2,155-frame HEVC opening. When that movie is present, it leaves the optional restored frames in the local development cache. Live scaling of the original intro remains available. **Keep the local game and studios private.** They still contain licensed material. The package contains everything it needs for offline play on this Mac.

### How the assets work

- **Images.** [ImageIO](../game/magic/internal/hdresources/image_darwin.go) returns straight RGBA to the game before team recoloring. Lossless JPEG XL keeps the existing sheet layout, all alpha values and the color of every visible pixel. Hidden color under zero alpha may change. Opaque RGB paintings in the interface and city art, plus the JPEG battlefields, use distance 1. The lossless encoder uses effort 5 and `--faster_decoding=2`. That cost about 49 MB across the app and cut median sprite decoding from 10.6 to 4.1 ms.
- **Animation.** The [encoder](../macos/media/encode.m) takes the original WebP luma, chroma and alpha planes straight to HEVC with alpha at 30 fps. Color quality is 0.72, alpha quality 1, with no B-frames and at most 30 frames between keyframes. The [reader](../game/magic/cinema/movie_darwin.m) checks dimensions, transparency, duration and presentation timestamps. It feeds the same color conversion as the WebP reader. This avoided the tint shift and softened embroidery seen in the intermediate BGRA version. Each actor retains its original cue sheet. The engine still drives the spell light, hand positions, music, looping, skipping and scrubbing. Combat figures remain independently recolorable and addressable by pose and facing.
- **Development.** The [converter](../macos/compact.py) writes only into a new app. It reuses files from the previous build when the master, recipe and output digests match. Studio bundles receive their own subsets. The source images, WebP reels and Blender files remain editable. Source runs and `--hd --original-art` still use the masters. Only the Apple silicon Mac path has changed.

### Results on this Mac

I used an Apple M5 Max running macOS 27.2.1. The compact app declares macOS 14 as its minimum. Earlier Apple silicon and earlier OS versions remain untested. Apple documents [JPEG XL support on Sonoma](https://developer.apple.com/documentation/safari-technology-preview-release-notes/stp-release-173). The native decoder tests below measure the actual pixel layouts on this Mac.

All **2,442 lossless images** matched at every visible RGB value and every alpha value. The 69 paintings averaged 2.59 levels of absolute RGB difference out of 255. All **19,286 frames** across 103 performances decoded at their expected times. Backward seeks reproduced the same frame on all 103 clips. The 651 frame comparisons with the WebP masters had identical alpha and mean absolute premultiplied RGB error of 3.22 over pixels visible in either frame. In matched Metal renders I could see slight smoothing in fine embroidery and skin texture at native size. Hair, hands, glow and shadow edges composited cleanly.

| Timed operation | Original median | Compact median | Compact 95th percentile |
|---|---:|---:|---:|
| Read and decode one uncached combat pose | 5.83 ms | 4.11 ms | 5.88 ms |
| Decode a sampled sequential wizard frame | 8.53 ms | 0.53 ms | 1.11 ms |
| Seek backward to the middle of a movie | — | 12.83 ms | 18.93 ms |

I rendered two passes through six Studio scenarios using the game's 2240 × 1400 scene panel with Metal. Each pass covered 1,934 ticks. The temporary timing harness drew each tick and read the pixels back synchronously. The first pass had these 95th percentile times, excluding setup and the first five ticks per scene.

| Scenario | Ticks | Original | Compact |
|---|---:|---:|---:|
| Spell discovery | 412 | 9.08 ms | 8.08 ms |
| Banishment | 410 | 10.27 ms | 7.39 ms |
| Summoning | 350 | 6.80 ms | 6.03 ms |
| Spell of Mastery | 450 | 7.56 ms | 7.39 ms |
| Founding | 252 | 7.36 ms | 7.24 ms |
| Combat | 60 | 18.24 ms | 16.18 ms |

The timing includes GPU readback. Actual screen presentation and an entire campaign were outside this benchmark. Some combat ticks and random seeks exceeded the 16.67 ms budget for 60 Hz. Initial setup also costs time. The first combat image took 94 ms. Founding initially stalled for 200 ms at tick 51 and 79 ms at tick 122. Moving house and crew preparation ahead of the music took about 249 ms on the first visit and 6 ms on the second. The slowest subsequent founding frame after warmup was 14.6 ms.

The final signed app played the 13 opening scenes to the main menu in 71.93 seconds. In isolated launches it also restored the two test campaigns at turns 0 and 1,354. All three compact studios passed the signature and asset inventory checks. A separate original-art build of all four apps passed those checks with the original image and reel hashes.

### Repeating the Mac checks

After [building the game](../README.md#package-and-launch), run the following from the repository root. Use the absolute path to the main game so the tests see the full roster. The tests use the original working tree as their reference and write no new artwork.

```sh
export MOM_RELEASE_ART="$PWD/dist/Master of Magic HD.app/Contents/Resources/Art"
python3 macos/with_go_cache.py sh -ec '
  python3 macos/verify_assets.py --app "dist/Master of Magic HD.app" --studios
  go test -mod=readonly -count=1 -timeout 8m -p 1 -v -run TestPackaged \
    ./game/magic/internal/hdresources ./game/magic/cinema
'
python3 -B -m unittest macos.test_compact macos.test_storage macos.test_screenshots
```

For visual comparison, [Studio inspection](../macos/studios/README.md) accepts the same take and tick in either format. The local check used the default takes at discovery tick 178, banishment 140, summoning 194, mastery 196, founding 130 and combat 9. Inspect the wizard's cuffs, Freya's translucent sleeves, the fine strands against the light and the blue banner dye on the longbowmen.

## Original distribution study

The remainder records the earlier cross-platform investigation at revision `456b34d76e93` on 18 December 2026. Its cost estimates and codec recommendations predate the Mac implementation above. The Windows, iOS, Android and web options remain proposals.

The initial shortlist was lossless WebP for portable combat sheets, HEVC with alpha on Apple devices and AV1 with a separate opacity channel elsewhere. A common frame and timing interface would let each player download one compatible version of each performance.

The priority is a smaller download that still preserves the painted figures, accurate team colors, hair and sleeve edges, synchronized spell effects, instant skips and offline play. The largest confirmed saving is **445.04 MB** across the entire combat roster. A complete package around **1.2–1.3 GB** looks plausible with compressed wizard performances and the current HD opening. That is a planning estimate before device testing and any further work on backgrounds.

The initial tests counted encoded bytes through pipes and discarded the results.

[Bundle and private files](#what-is-in-the-app) · [Combat](#combat-sprites) · [Wizard tests](#transparent-wizard-performances) · [Other artwork](#backgrounds-and-other-artwork) · [Platform plan](#platform-plan) · [Size estimates](#what-a-download-might-weigh) · [Test details](#measurement-notes)

## What is in the app

I counted logical file lengths in `dist/Master of Magic HD.app/Contents`. All numbers use decimal MB and GB. File lengths describe the installed payload. APFS sharing, an archive, app thinning, store compression, an update and GPU memory each give different numbers.

| Component | MB | Distribution implication |
|---|---:|---|
| 98 wizard performances | 1,474.25 | Largest opportunity for compression across frames |
| Five animated familiars | 14.17 | Keep their individually accessible frames initially |
| 2,352 combat formation sheets | 737.88 | Preserve alpha and banner recoloring |
| Combat backgrounds, props and walls | 15.54 | Includes 14.13 MB of JPEGs |
| UI art, portraits and scenes in `skin` | 295.06 | Split painted backdrops from icons and masks |
| City, map and banishment art | 93.66 | Preserve transparent edges and tile seams |
| Silent HD opening | 131.05 | Already HEVC, independent of the private soundtrack |
| Native executable | 53.72 | 1.74% of the bundle |
| Restored original opening frames and index | 226.65 | Private, optional local fallback |
| Original opening audio mix | 25.34 | Private, generated locally |
| 101 Classic archives and the starting-spell order | 23.68 | Private, player supplied |
| Installer-derived app icon | 1.84 | Private, use an original replacement |
| Other files including signature, plist and notices | 0.84 | Recalculate for each release |
| **Total** | **3,093.67** | **3,093,670,791 bytes** |

The Mac app is self-contained for local play. The [builder](../macos/build.py) puts most art beside the executable, and the [resource loader](../game/magic/internal/hdresources/art.go) resolves it inside the signed bundle. Shipping only the executable would leave it without the required files. The editable Blender scenes stay in the project. They contribute no bytes to this bundle.

**Keep this particular app private.** Excluding the four private groups above removes 277.51 MB and leaves a provisional 2,816.16 MB. Publication rights require a separate review. The [GOG agreement](https://support.gog.com/hc/en-us/articles/212632089-GOG-User-Agreement) describes personal use. The [engine license](../LICENSE) covers the code under its terms. Review rights to the game identity, recreated content, art, music, fonts and dependencies independently before distribution. Retain notices and check [Apple's review guidelines](https://developer.apple.com/app-store/review/guidelines/) and [Google Play's IP policy](https://support.google.com/googleplay/android-developer/answer/9888072?hl=en).

A release should be built from an allowlist. Offer a local import of the player's Classic files, validate the edition and keep the data in private storage. Reproduce the [builder's](../macos/build.py) optional 130-byte spell-order check and soundtrack preparation locally where applicable. Never run an imported DOS executable, upload the player's files or offer a public download of extracted data. Keep restores and generated mixes out of shared caches and release archives. The [current build instructions](../README.md) describe the required edition.

## Combat sprites

**The game already uses sprite sheets.** Each of 196 roles has 12 PNGs. Each 1,120 × 420 sheet holds eight 280 × 210 facing cells in a 4 × 2 layout. All 18,816 decoded RGBA cells had distinct hashes. Duplicate removal alone has little to offer here.

The [combat animation code](../game/magic/combat/hd_figure.go) selects idle, six movement, four attack and one defense pose. The [figure loader](../game/magic/unitview/hd_figure.go) loads a pose on demand, changes green cloth to the team's color and caches the result by role, pose and banner. Even a one-level change to green can change which pixels are dyed. This makes ordinary lossy video or JPEG a poor fit for these sprites.

### Full roster result

| Current PNGs | Independent lossless WebP | Saved | Pixel check |
|---:|---:|---:|---|
| 737,884,521 B | 292,841,556 B | **445,042,965 B (60.31%)** | All 2,352 sheets passed |

Every decoded alpha byte matched. Every RGB value at alpha 1 through 255 also matched. Only the hidden color of completely transparent pixels was allowed to change, as documented for [WebP's `-exact` switch](https://developers.google.com/speed/webp/docs/cwebp). The current dye function skips those pixels. Keep the original PNGs as masters for future edits, filtering or texture pipelines that use hidden colors. For the release path, verify the [Go decoder](https://pkg.go.dev/golang.org/x/image/webp) and the actual in-game tint and upload, including semi-transparent spirits.

### Does making a larger sheet help?

The same eight roles and 96 poses produced the following results. “All RGBA” preserves hidden color too. “Visible” preserves every alpha and every nontransparent RGB value.

| Same artwork, different layout | 96 separate sheets, MB | Eight 3 × 4 pose sheets, MB |
|---|---:|---:|
| Current PNG | 31.37 | — |
| PNG re-encoded with identical settings on both sides | 22.59 | 18.58 |
| WebP lossless, all RGBA | 16.95 | 15.09 |
| JPEG XL lossless, all RGBA | 15.65 | 15.60 |
| WebP lossless, visible | **13.33** | **13.04** |
| JPEG XL lossless, visible | 13.52 | 13.49 |

Combining all poses saved **2.18% more** in the preferred WebP mode. It would turn a 1.88 MB RGBA upload into 22.58 MB per role and banner if loaded as one texture. A 3,360 × 1,680 texture also puts more pressure on [Ebitengine's internal atlas](https://ebitengine.org/en/documents/performancetips.html). Grouping by idle, movement, attack and defense produced 16.05 MB versus 16.95 MB for separate sheets in the all-RGBA test. A single vertical strip was worse at 17.65 MB. Layout matters.

For memory-constrained devices, investigate trimming next. The smallest nonzero-alpha rectangles across all cells cover **24.6%** of the original area, or 26.3% with a nominal two-pixel border on each side. Those are pixel-area figures before packing. A more practical trim using one shared rectangle per pose across its eight directions retained 42.5% of the sample area. Its WebP size was 14.82 MB with hidden RGB retained inside each crop. Preserve the original foot anchor at (140, 168), click and inspection bounds, formation spacing and padding. Measure memory and draw calls separately from file size.

A pack can still contain individually indexed sheets. That gives one download for many small files without decoding a whole army at once. If the loader must remain PNG-only, the PNG re-encode alone saved 28% of the sample without changing the layout.

## Transparent wizard performances

The [current reels](../game/magic/cinema/reel.go) are seekable ZIP containers with individually compressed WebP images and a cue sheet. The [exporter](../macos/art/stage/conquest/pack.py) already compresses color and preserves alpha. There are 19,286 frames including familiars. Much of a wizard's robe, face and hair repeats between adjacent frames, which is where video compression can help.

### What alpha support means

- **Apple HEVC with alpha** carries color and alpha in two layers of one video track. [Apple documents AVFoundation playback and extraction](https://developer.apple.com/videos/play/wwdc2019/506/), including Safari support from iOS 13 and macOS Catalina. An ordinary HEVC decoder can silently return just the color layer. Existing [Mac opening playback](../game/magic/intro/cinema_darwin.m) is a useful starting point for a native probe.
- **AV1 can carry transparency with the right packaging and decoder.** [AVIF defines auxiliary alpha images and sequences](https://aomediacodec.github.io/av1-avif/). A portable implementation could test [libavif](https://github.com/AOMediaCodec/libavif) with [dav1d](https://github.com/videolan/dav1d/blob/master/README.md) or explicitly pair synchronized AV1 color and monochrome streams. Generic AV1 playback in an MP4 player does not establish alpha support. The measurements below used separate streams. AVIF sequence demuxing, seeking and native acceleration remain untested.
- **Packed video** puts color on the left and a grayscale opacity mask on the right of an ordinary video. One decoder keeps both halves in sync. A shader or CPU pass must reconstruct the transparent actor. The largest shot becomes 1,792 × 1,092, slightly taller than 1080p. Check actual device limits, range conversion, mask sharpness and padding at the join.
- **WebM with VP9 alpha** is another option where supported. [Chrome supports transparent WebM](https://developer.chrome.com/blog/alpha-transparency-in-chrome-video/). [WebM's additional alpha data](https://wiki.webmproject.org/alpha-channel) requires decoder support. Treat VP9 capability and transparency as separate tests.

### Measurements from this game's animations

I tested two seconds at 30 fps from each of the seven wizard roles, totaling 420 frames. Each video starts independently with a maximum 30-frame keyframe interval. All comparisons retain the source dimensions. The numbers include the opacity payload.

| Encoding | Seven clips, MB | Source size retained | Mean edge alpha error | Edges off by more than 8 levels |
|---|---:|---:|---:|---:|
| Current WebP frame payload | 34.536 | 100% | Reference | Reference |
| Apple HEVC alpha, quality 65 | 7.729 | 22.38% | 0.49 | <0.01% |
| Apple HEVC alpha, quality 75 | 12.899 | 37.35% | 0.49 | <0.01% |
| AV1 color 20, separate alpha 2 | **6.875** | **19.91%** | **0.40** | **<0.01%** |
| AV1 color 20, separate lossless alpha | 8.400 | 24.32% | 0 | 0% |
| Packed AV1, CRF 20 | 5.293 | 15.33% | 2.88 | 5.00% |
| Packed H.264, CRF 18 | 8.088 | 23.42% | 3.64 | 9.01% |

Edge error is the mean absolute difference on the 0–255 alpha scale over 3,878,272 partially transparent source pixels. It measures silhouette coverage, including fine hair. It cannot rate motion, faces, embroidery, color accuracy or playback smoothness.

**The size advantage depends on the transparency requirement.** AV1 with a high-quality separate mask used 11.1% fewer bytes than Apple's quality-65 encode here. Making the AV1 mask exact put it 8.7% above that HEVC size. Packed AV1 was smallest in this table, with appreciably more edge errors. Settle the quality target for hair and cloth before choosing the smallest file. Quality settings on different encoders are not equivalent.

On Merlin's discovery frame 79, the fine gold stitchwork and wisps of hair looked softer after another lossy encode, particularly in the smaller HEVC example. The [source WebPs](../macos/art/stage/conquest/pack.py) already contain lossy color at quality 91 for figures and 89 for portals by default. Use original rendered frames where available for a final comparison. This was a still-frame spot check and a numerical comparison of moving sequences. In-game motion, overlaid spell lighting and temporal shimmer still need visual review.

**One playback failure is worth reproducing first.** In a six-frame Merlin probe the encoded HEVC contained both layers. FFmpeg software decoding returned variable alpha, while FFmpeg's default VideoToolbox hardware decode path returned 255 everywhere. Forcing BGRA transfer through that path also failed. An AVFoundation reader configured for alpha may behave differently. Confirm that path on a Mac and iPhone using known transparent, partial and opaque pixels before committing to Apple delivery.

### Preserve gameplay timing

Keep the actor, familiar, book, spell lighting, guards, background and UI independently composited. Baking all combinations into full-screen movies would multiply the variants and lose live spell effects. Retain `take.json`, including role, subject, dimensions, start tick and hand positions. The game clock must control the frame presented, even when playback is interrupted.

| Case | Required behavior |
|---|---|
| [Spell discovery](../game/magic/game/hd_laboratory.go) | Start the wizard and familiar at tick 14, preserve the music cue and allow an immediate skip to the reveal. |
| [Summoning and foreign reports](../game/magic/cinema/summon_test.go) | Make frame 150 directly accessible for the short entry at tick 300. Hold frame 200 until the player acknowledges the report where required. |
| [Banishment](../game/magic/banish/scene.go) | Test simultaneous caster and defender, the separate raider surrender transition at tick 186 and contact with the floor. |
| [Mastery](../game/magic/mastery/ceremony.go) | Loop the 270-frame vortex and the trailing 84 frames of a 126-frame vision. The vision loop restarts at frame 42. |
| [Cutscene Studio](../macos/studios/README.md) | Keep current seekable reels for authoring and backward scrubbing. Provide a way to compare a shipping decode against them. |

Use keyframes at real entry and loop points, a small predecoded buffer and a single clock for color, alpha and effects. The present player converts video-range color and premultiplies exactly once before uploading RGBA. Verify those conventions on every backend. One 896 × 1,092 caster at 30 fps represents 117 MB/s of RGBA writes. A simultaneous 560 × 756 defender adds 51 MB/s. These are calculated raw rates, before any copies or decoder overhead.

## Backgrounds and other artwork

Six opaque paintings totaling 20.14 MB provided a second sample. I included the chamber, portrait and chronicle art, two founding landscapes and a city background.

| Encoding | Sample MB | Mean absolute RGB error, 0–255 |
|---|---:|---:|
| Original PNG | 20.14 | 0 |
| WebP lossless | 15.02 | 0 |
| JPEG XL lossless | 14.24 | 0 |
| WebP quality 92 | 4.07 | 2.72 |
| AVIF quality 85, 4:4:4 | 3.24 | 2.44 |
| JPEG XL distance 1 | 2.93 | 3.36 |

The 204.22 MB of RGB PNGs across `skin` and `cityview` warrant a separate art review. Start with painted backgrounds. Compare AVIF and WebP on faces, blue gradients, fine stonework, seams and small gold lettering at the actual display size. JPEG XL also merits comparison if the project can justify another [decoder](https://github.com/libjxl/libjxl). These error figures describe the tested settings and do not establish equal visual quality. Use lossless delivery for masks, readable UI details and any color-sensitive artwork. The [skin loader](../game/magic/skin/skin.go) currently requests PNG by name.

The **opening** is already a silent, opaque 2,560 × 1,440 HEVC Main 10 picture, 2,155 frames at 30 fps, 71.83 seconds. Keep it for compatible devices. Test a separately selected H.264 rendition for broad playback and a smaller AV1 option where efficient. Preserve the edit, local soundtrack timing and ability to skip. The [opening code](../game/magic/intro/cinema.go) checks the Classic edition and expects a real file. Its [native reader](../game/magic/intro/cinema_darwin.go) is currently macOS-only and explicitly excludes iOS. No alternate opening was encoded.

### Other approaches

- **ZIP and Zstandard** help organize content. Across four complete reels, ordinary per-file DEFLATE saved 0.40% and a combined Zstandard stream saved 0.04%. On the 96 PNG sheets the savings were 0.32% and 1.12%. Avoid a second layer of solid compression around seekable content.
- **KTX2 and Basis Universal** deserve testing when GPU memory or texture upload is the bottleneck. [Khronos documents transcoding to GPU formats](https://github.khronos.org/KTX-Software/ktxtools/ktx_transcode.html). Test UASTC for detailed artwork and ETC1S for smaller downloads. The existing CPU recolor and RGBA upload path would need changes to retain compressed textures on the GPU. Isolate a dye mask before trying lossy texture compression on uniforms.
- **Lower-resolution mobile packs** could save texture memory. At 75% of both dimensions an image uses 56.25% of the pixels. Download size will vary. Keep sharp text and interface assets independent of the screen art.
- **Real-time 3D** would exchange baked frames for models, animation data, materials and a new rendering pipeline. Reproducing the cloth, hair and lighting on phones and browsers would be a separate visual project. Keep the current renders as the reference.
- **Animated WebP or an individual AVIF per frame** could reuse parts of an image pipeline. Measure decoding and seek behavior before considering either. Grouping stills in a container alone does not provide video motion prediction.

## Platform plan

If maintaining a single video rendition becomes the overriding priority, test packed H.264 first for decoder reach. Its edge errors in the sample make it a fallback for this art. For full fidelity, start with Apple HEVC alpha and a portable AV1 version with independent control of mask quality. Allow each platform to adopt the portable version once it proves fast and accurate on the target hardware.

[Ebitengine](https://ebitengine.org/) lists all five target platforms. The repository uses [v2.9.9](../go.mod). Only this Mac's existing package and the codec experiments were inspected here. The [project notes a Go linker limit](../game/magic/cinema/art_embed.go) when embedding all the current HD art and performances together. Keep an external asset interface backed by the app bundle, local packs or a browser cache. The [WebAssembly target](../Makefile) and [mobile bindings](https://ebitengine.org/en/documents/mobile.html) are starting points. Each port still needs its own data import, save storage, input, audio lifecycle, graphics and decoder tests.

| Target | First playback route to test | Distribution and fallback |
|---|---|---|
| macOS | AVFoundation HEVC with alpha into a verified pixel buffer. Test the oldest supported Apple silicon and a recent Mac. | Retain the current HEVC opening. Use a compatible fallback pack if the alpha probe fails. Replace local ad hoc signing with Developer ID signing and [notarization](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution/) for direct release. |
| Windows | AV1 color and alpha using a controlled decoder. Compare software decode with a hardware color track and software mask. | Provide a [signed installer](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation) and an offline pack. [Windows may require codec extensions](https://support.microsoft.com/en-us/windows/apps/windowsmediaplayer/codecs-faq), so test a clean machine without them. Avoid requiring a separate codec purchase. |
| iOS and iPadOS | Test HEVC alpha in a new iOS reader. Check two actors, interruption, backgrounding and battery use on an older device. | Local file import into the app's storage. [Apple lists a 4 GB uncompressed iOS app limit](https://developer.apple.com/help/app-store-connect/reference/app-uploads/maximum-build-file-sizes) and offers [Background Assets](https://developer.apple.com/documentation/BackgroundAssets) for separate content. Keep downloaded packs data-only. |
| Android | Try packed AV1 on suitable devices, then packed H.264 or a compatible animated image pack. Check [size and frame rate](https://developer.android.com/reference/android/media/MediaCodecInfo.VideoCapabilities) and actual decoding. | [Android lists AV1 decoding from Android 10 and mandates it from 14](https://developer.android.com/media/platform/supported-formats). That gives no assurance of alpha or hardware speed. Use the [system file picker](https://developer.android.com/guide/topics/providers/document-provider) and [Play Asset Delivery](https://developer.android.com/guide/playcore/asset-delivery). |
| Web | Serve a small [WebAssembly game](https://ebitengine.org/en/documents/webassembly.html) and fetch assets separately. Test packed AV1, broadly supported [H.264](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Video_codecs) and VP9 alpha where confirmed. | Probe [WebCodecs](https://developer.mozilla.org/en-US/docs/Web/API/WebCodecs_API/Using_the_WebCodecs_API) and test decoded pixels in the actual canvas or texture. Include a demuxer if using encoded video chunks. Import [local files](https://developer.mozilla.org/en-US/docs/Web/API/File_API/Using_files_from_web_applications) client-side, offer save export and handle [cache eviction](https://developer.mozilla.org/en-US/docs/Web/API/Storage_API/Storage_quotas_and_eviction_criteria). |

A recent macOS version alone is a poor AV1 compatibility test. [Apple introduced hardware AV1 decoding with M3](https://www.apple.com/newsroom/2023/10/apple-unveils-m3-m3-pro-and-m3-max-the-most-advanced-chips-for-a-personal-computer/). WebKit documented AV1 on hardware-capable devices in [Safari 17](https://webkit.org/blog/14445/webkit-features-in-safari-17-0/) and [WebCodecs in Safari 17.5](https://webkit.org/blog/15383/webkit-features-in-safari-17-5/). Check the actual decoder, profile, dimensions and alpha output at runtime.

[Google Play's published limits](https://support.google.com/googleplay/android-developer/answer/9859372?hl=en) at review time were 500 MB for the base module, 1.5 GB per asset pack and 4 GB total for modules plus install-time assets, measured by compressed download size. A 1.2 GB release would still benefit from separate packs. Check store limits at submission. Review the licenses of any shipped decoder and applicable codec rights. The experiments used installed command-line encoders. Bundling [FFmpeg](https://ffmpeg.org/legal.html) would require its own configuration and license review.

### One catalog, selective delivery

1. Keep stable logical IDs for units, actions, wizard appearances and scenes. Add version, dimensions, length, hash, required engine version, codec, alpha convention and fallback information to a signed manifest. Keep save files independent of codec paths.
2. Put the menu, new-game flow and essential map/UI art in the launch package. Use individually indexed content packs for combat roles and wizard performances. Keep studio tools and editable art out of player downloads.
3. Offer a complete offline installation. For a smaller first download, prefetch the player's wizard and familiar, known opponents, nearby armies and upcoming encounters before they are needed. A custom wizard shares its underlying appearance. A foreign summon or unexpected encounter still needs a reliable fallback. Never silently omit the actor or stall an active turn.
4. Select one rendition on each device. Test the decoded mask and simultaneous playback. Keep a compatible animated fallback available when probing fails. Preserve seekability for the [reel reader](../game/magic/cinema/reel.go) and keep downloaded files outside signed app resources. Use verified, resumable downloads with atomic replacement and rollback. Leave private data and saves untouched when replacing packs.

## What a download might weigh

These are estimates for **one full set of player assets**, including the HD opening and all familiars. They use the current Mac executable as a placeholder. They exclude the private files, new codec libraries, replacement icon, new package metadata and any store-specific compression. The actual store download must be measured after packaging.

| Scenario | Wizard payload | Approximate total |
|---|---:|---:|
| Current private app | 1,474 MB | 3,094 MB measured |
| Exclude private groups, retain original art | 1,474 MB | 2,816 MB |
| Also change just combat sheets to WebP | 1,474 MB | 2,371 MB |
| Plus Apple HEVC alpha, quality 65 | 330 MB | **1,227 MB** |
| Plus Apple HEVC alpha, quality 75 | 552 MB | 1,449 MB |
| Plus separate AV1 color 20 and alpha 2 | 290 MB | **1,187 MB** |
| Plus separate AV1 color 20 and exact alpha | 356 MB | **1,253 MB** |
| Plus packed AV1, CRF 20 | 222 MB | 1,119 MB |
| Plus packed H.264, CRF 18 | 342 MB | 1,239 MB |

Each video row starts from the same 2,371 MB package. After exclusions and the measured combat change, everything except wizard performances weighs **896.87 MB**. I applied each sample's encoded-to-original ratio to its own role's catalog size, then summed the seven estimates. The estimate treats the entire role as frames. The existing 0.405 MB of wizard cue sheets still need to be packaged at their original precision. One excerpt per role leaves uncertainty about costume detail, intro gestures, long holds, extra keyframes and encoder settings.

**A smaller first download is possible even without lowering resolution.** With the separate AV1 color 20 and alpha 2 estimate, four distinct wizard appearances average about 83 MB for all their actions versus 290 MB for all fourteen. The remainder can be fetched as needed. If all 204 MB of opaque UI and city art compressed like the AVIF sample, that would save another 171 MB. That is a sensitivity calculation. Review the individual images before counting on that reduction.

### Recommended validation order

1. Verify WebP with the actual Go loader, all six banner dyes, combat animation, unit cards and cold loading on a phone. Keep the existing sheets and pose cache. This has the strongest evidence and does not require changing gameplay.
2. In Cutscene Studio, compare Apple HEVC alpha, separate AV1 planes and packed video against the existing frames over the real chamber, bright spell effects and dark floors. Test skips, loops, the held rival report, two simultaneous actors and audio sync. Check 30 fps delivery against the 60 Hz game clock, missed frames, peak memory, battery use and seek latency. The first transparency failure should select a working fallback.
3. Validate the chosen art encodings and delivery on a clean Mac, Windows machine, older iPhone, midrange Android device, Safari, Chromium and Firefox. Check first run, interrupted downloads, offline play, existing saves, missing data, uninstall and upgrades. Measure first playable bytes, full offline bytes, peak install space and the cost of a one-wizard patch separately.

## Measurement notes

All samples came from the installed HD build on an Apple M5 Max with macOS 27.2.1. The experiments used already installed tools in memory. No alternate app or game data was generated for distribution.

**Sprites.** Used libwebp 1.6.0 `cwebp -lossless -m 4` for the full roster. Decoded each output with Pillow and compared alpha and visible RGB against its source. Added `-exact` for the hidden-color control. The eight-role comparison includes `halfling-slingers`, `guard`, `phantomwarriors`, `fireelemental`, `knight`, `torin`, `greatdrake` and `hydra`. Compared row-major pose layouts with 8-bit RGBA PNG at compression level 9, WebP method 4 and libjxl 0.13.0 distance 0, effort 5, toggling invisible-color preservation. Verified each regrouped pose. In-engine load time remains unmeasured.

**Wizard clips.** Each row starts at the indicated zero-based frame and spans 60 frames. The source column counts the original WebP payload without ZIP headers. Output includes the test containers.

| Role and appearance | Catalog MB | First frame | Source MB | HEVC 65 MB | AV1 20 + 2 MB | AV1 20 + exact MB |
|---|---:|---:|---:|---:|---:|---:|
| `study-00` Merlin | 240.77 | 45 | 5.301 | 1.147 | 0.973 | 1.202 |
| `cast-09` Freya | 290.28 | 52 | 8.283 | 1.848 | 1.776 | 2.128 |
| `defend-07` Sss'ra | 162.12 | 32 | 4.116 | 1.041 | 0.936 | 1.145 |
| `vortex-06` Rjak | 292.51 | 95 | 4.256 | 0.943 | 0.724 | 0.936 |
| `summon-11` Ariel | 262.41 | 105 | 5.604 | 1.291 | 1.160 | 1.412 |
| `vision-04` Jafar | 114.45 | 40 | 3.424 | 0.662 | 0.625 | 0.737 |
| `surrender-02` Sharee | 111.70 | 45 | 3.551 | 0.798 | 0.682 | 0.840 |

I decoded the reference WebPs to RGBA and used FFmpeg 9.1 for the video trials. Apple VideoToolbox encoded BGRA input with `alpha_quality=1`, no B-frames and fragmented MOV. The other tests used libaom AV1 at CPU-used 6 with 4:2:0 color and a separate full-range monochrome stream in two IVF containers, or side-by-side MP4 with the grayscale mask on the right. Packed H.264 used x264 medium without B-frames. FFmpeg software decoding provided the comparison pixels. An alpha quality setting of 1 on Apple's encoder did not produce byte-identical decoded alpha.

**Additional checks.** The first four clips alone totaled 21.955 MB. VP9 with alpha at CRF 24 used 5.567 MB, decoded through libvpx. Packed software HEVC at x265 medium CRF 20 used 5.946 MB, compared with 4.535 MB for packed AV1 at CRF 16. Passing the existing 4:2:0 and alpha planes directly to fully lossless AV1 used 34.762 MB and reproduced the planes exactly. That version was larger than the starting reels. Encoding both color and alpha losslessly would defeat the size goal on this sample. The archived-file controls used zlib level 6 per file and Zstandard level 6 over concatenated files.

**Paintings.** Sampled `skin/chamber`, `skin/chitin`, `skin/chronicle4`, `skin/founding-arcanus-mountain`, `skin/founding-myrror-swamp` and `cityview/hdart/valley`. Used WebP method 4 with sharp YUV for lossy color, libavif 1.4.2 speed 6, and JPEG XL effort 5. The table averages each image's absolute RGB error equally. No end-to-end device or subjective motion study was conducted.
