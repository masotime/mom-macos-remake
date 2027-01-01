# Wizard speech

Diplomacy uses prerecorded, English dialogue. A game with no recordings still
runs with its usual written text. Speech requires no network, TTS service,
credentials or system voices at play time.

## Use the English voice pack

Keep the numbered ZIP files intact. For a local Mac build, place them in
`.build/voices/WizardVoices/` before [packaging](../../README.md#package-and-launch).
For an existing speech-enabled game, set `MOM_VOICES` to the directory
containing those files when launching it. A game reading an unpacked
Classic directory can also find them in its `WizardVoices` subdirectory.
The game reads only the current speaker's bank. A missing bank leaves that
wizard's dialogue on screen with no voice.

The [reference checksums](SHA256SUMS) identify the first complete English
cast, with 37 hours and 16 minutes of performances in 14 banks. To check
a local copy from the repository root, run

```sh
(cd .build/voices/WizardVoices && shasum -a 256 -c ../../../macos/voices/SHA256SUMS)
```

Replacing even one take changes the digest of that wizard's bank. Use
`pack --verify` below to check a revised cast. The game accepts replacement
performances without comparing them to the original recording checksums.

## Prepare a recording session

Use the local English Classic 1.31 directory. The recording script checks the
archive and executable text against their expected digests.

```sh
export MOM_DATA="$HOME/Downloads/master_of_magic_classic/DOS"
python3 -m macos.voices.script
python3 -m unittest macos.voices.test_voices
```

This writes private JSON lines to `.build/voices/scripts/wizard-speech-NN.jsonl`.
Each row has a `cue` and the corresponding spoken `text`. The two-digit wizard
number follows `data.WizardBase` in the game. Use `--actor 0` to work only on
Merlin, for example.

Each wizard has all 383 archive records, including 112 outside the ordinary
turn logic that may surface in imported games, plus 17 menu or offer lines.
For the 102 records that address the player by name, the script also emits
14 variants with an extra two-digit suffix. That gives 1,828 playable takes
per wizard and 25,592 across the cast. The suffix selects the **name**
the player actually chose. An arbitrary name uses the unsuffixed take.
Unpredictable values such as a player-named city, spell, gold amount or
current year stay exact on screen. Spoken references are generalized.
The spoken spellings of some wizard names guide pronunciation.

## Compare performances

Open [Diplomacy Studio](../studios/README.md#diplomacy-studio) to hear
one line across the cast, compare named and neutral readings, or check
the mix with a fixed score. It uses the same recordings as the HD app.
Press **/** and enter a number such as `42.01` to select a specific
variant. **T** plays it once for each wizard.

For a timing check, play Merlin's `42.01` to Tlaloc and watch the pause
after the name. Try `35.02` for a longer speech. Drag the waveform into
the last sentence, pause and seek back. The portrait and voice share the
same clock. A change of music or voice volume leaves that timing intact.

## Listen in an interactive audience

The diplomacy test opens a real audience with the matching portrait, lines
and score. It runs without opening a save or starting a campaign. With
`MOM_DATA` set as above and banks in the default directory, run

```sh
MOM_VOICES="$PWD/.build/voices/WizardVoices" python3 macos/with_go_cache.py \
  go run -mod=readonly ./test/diplomacy -wizard Freya -name Tlaloc
```

Left and Right switch wizards. R starts a new visit with the same wizard,
using the game's random greeting roll. N switches between a stock name
and a custom one. M toggles music. Click through the conversation as in
the game. Saying goodbye advances to the next wizard. Escape closes the
preview. Use `-hd=false` for the standard edition or `-music=false` to
start without the score.

## Package finished takes

Record one self-contained performance per cue. Keep the same actor for a
wizard. If a full sentence recurs, it can be reused at a natural pause.
Listen back to joins, difficult names and the mix with the game score.
Encode the result as mono 44,100 Hz Ogg Vorbis. Put each take under
`.build/voices/ogg/NN/<cue>.ogg`, without any speaker or name prefix.

The optional finishing tool uses NumPy, pyloudnorm, soundfile (0.13 or
newer with Vorbis support) and soxr. It trims the edges, matches loudness
at −22 LUFS mono, leaves peak headroom and checks the result after decoding.
Pass the output filename followed by one or more recorded utterances.

```sh
python3 -m macos.voices.master .build/voices/ogg/00/main.ogg /path/to/take.wav
python3 -m unittest macos.voices.test_master
```

```sh
python3 -m macos.voices.pack
python3 -m macos.voices.pack --verify
```

Packing checks the expected filenames, Ogg identification headers, archive
members and CRCs. It prints a SHA-256 digest for each bank. Both commands
also accept `--actor`. The build picks up finished, numbered archives in
`.build/voices/WizardVoices`. Set `MOM_VOICES` to override this directory.
It must point directly at the folder containing `00.zip` through `13.zip`.
The remasters and Diplomacy Studio package speech. The Classic build stays unchanged.

Verify the installed banks with the game reader. This walks the original
variant rolls, then opens an audience with a stock and a custom player
name. It follows the greeting into the main and treaty menus, checking
the recording and stopping the previous voice at each step. It compares
the studio and campaign poses. Add `MOM_DECODE_ALL_VOICES=1` to decode
every take and check that the portrait keeps moving through speech and
returns to rest. The full pass can take several minutes.

```sh
MOM_VOICES="$PWD/.build/voices/WizardVoices" python3 macos/with_go_cache.py \
  go test -count=1 -mod=readonly -run TestLocalWizardVoices ./game/magic/diplomacy
```

To test the game as packaged, set `MOM_DATA` to the app's
`Contents/Resources/GameData` directory and leave `MOM_VOICES` unset.
The check then opens the banks under `GameData/WizardVoices`.

Keep scripts, audio, banks and packaged games private. They contain material
from the local game. Git carries the tools, playback code, tests and checksums.
The script and pack commands never synthesize speech or spend credits.

## Updating a wizard's animation

New recordings need no timing files. The game matches the decoded speech
to the wizard's existing performance when it loads the line. If the
[reply rig](../art/stage/conquest/portrait/reply.py) changes, update
`gestures` in [motion.go](../../game/magic/diplomacy/motion.go) along with
the new reels. Each row holds the blink frame from `address` and one digit
of jaw opening per frame. In the portrait rendering environment, print
the digits in cast order with the following snippet.

```python
from portrait import reply

for index in range(len(reply.LINES)):
    jaw = reply.controls(index)[:, 0] / reply.INFLECTION[index][0]
    opening = jaw / reply.SHAPES["a"][0]
    print(index, "".join(str(round(9 * value)) for value in opening))
```
