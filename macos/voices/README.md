# Wizard speech

Diplomacy uses prerecorded, English dialogue. A game with no recordings still
runs with its usual written text. Speech requires no network, TTS service,
credentials or system voices at play time.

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

Each wizard has 271 reachable archive records and 17 menu or offer lines.
For the 78 records that address the player by name, the script also emits
14 variants with an extra two-digit suffix. The suffix selects the **name**
the player actually chose. An arbitrary name uses the unsuffixed take.
Unpredictable values such as a player-named city, spell, gold amount or
current year stay exact on screen. Spoken references are generalized.
The spoken spellings of some wizard names guide pronunciation.

## Package finished takes

Record one self-contained performance per cue. Keep the same actor for a
wizard. If a full sentence recurs, it can be reused at a natural pause.
Listen back to joins, difficult names and the mix with the game score.
Encode the result as mono 44,100 Hz Ogg Vorbis. Put each take under
`.build/voices/ogg/NN/<cue>.ogg`, without any speaker or name prefix.

```sh
python3 -m macos.voices.pack
python3 -m macos.voices.pack --verify
```

Packing checks the expected filenames, Ogg identification headers, archive
members and CRCs. It prints a SHA-256 digest for each bank. Both commands
also accept `--actor`. The build picks up finished, numbered archives in
`.build/voices/WizardVoices`. Set `MOM_VOICES` to override this directory.
It must point directly at the folder containing `00.zip` through `13.zip`.
Only the remasters package speech. The Classic build stays unchanged.

Keep scripts, audio, banks and packaged games private. They contain material
from the local game. Git only carries the tools, playback code and tests.
The script and pack commands never synthesize speech or spend credits.
