# Banishment cast

The attacker, defender and guards are original Blender performances. The first row in [wardrobe.py](wardrobe.py) corresponds to `data.WizardMerlin` and the last to `data.WizardKali`. The colour swatches match the project’s [standing wizards](../../../../game/magic/skin/casting.go). [The pose](cast.py) solves the wrist and elbow for a left-facing view from behind. A wider shoulder moves the root back to keep the palm on the same mark. The opening’s [cloth solver](../../../opening/cinema/drape.py) accepts both arm paths.

The [defender](defend.py) faces the intruder, drops the hips, shields the eyes with the near arm and reaches toward the light with the far hand. On impact the arms separate and the head recoils. The shoes stay fixed while [Blender Cloth](weave.py) drapes the robe over a moving knee and hip form. A separate [hair solver](falling.py) pins the roots of the locks and [beard](reaction.py) and moves the tips under gravity with contact against the torso. The dragon folds its wings. Spell discovery uses a different performance.

The target cell occupies (75, 65) through (155, 173) in the game’s 320 × 200 composition. Its floor is at y = 167 in the chamber. Keep that point steady through the entire reach. The game introduces vertical translation only during the magical ascent.

Use the Python 3.11 environment and the CC0 Blender Studio base mesh from [the opening setup](../../../opening/cinema/README.md#reproduce-a-shot-on-apple-silicon). Also put `ffmpeg`, `ffprobe` and `cwebp` on PATH. Rendering needs no game archives. Start with a few poses in a new temporary directory.

```sh
export PYTHONPATH="$PWD/.build/cinema/lib"
work=$(mktemp -d)
script=macos/art/stage/conquest/render.py
python3.11 "$script" --base .build/cinema/base.blend --out "$work" --actors 00 07 --frames 0 13 29 31
python3.11 "$script" --base .build/cinema/base.blend --out "$work" --actors axe spear --frames 0 7 14 15
python3.11 "$script" --base .build/cinema/base.blend --out "$work" --actors def00 def07 def09 --frames 0 18 33 42 47
MOM_CINEMA_BASE="$PWD/.build/cinema/base.blend" python3.11 macos/art/stage/conquest/test_defend.py
```

Omit both selection flags to bake the full set. Use `--actors defenders` for all fourteen defenders at the production setting of 32 Cycles samples. Attackers and guards default to 24 samples. Omit just `--frames` to replace a single performance. Each actor is packed separately and the intermediate PNGs live for that actor alone. The 4 × 4 grid stays below 4096 pixels on each side. Lossless WebP retains the cloth detail and alpha at roughly half the PNG size of the first test pose. Fully transparent pixels have no defined RGB. Inspect against a coloured surface.

| Role | Grid cell size | Holds |
| --- | --- | --- |
| 00–13 | 832 × 1014 | Reach through pose 29. Poses 30 and 31 hold the same geometry at intermediate and full spell illumination. |
| def00–def13 | 560 × 756 | Poses 0–33 go from watchful to fully braced. Poses 34–47 cover recoil and follow-through. Raiders stop at pose 33. |
| axe | 784 × 938 | Enter through pose 14. Pose 15 catches the flash. |
| spear | 672 × 644 | Same timing as axe. The near rank enters at three different offsets. |

Check a normal and a lit pose at full size, including gear against the frame edges. Install only the reviewed `banish-*.webp` sheets in [banish/hdart](../../../../game/magic/banish/hdart/). The [live compositor](../../../../game/magic/banish/scene.go) adds the laboratory, coupled light, discharge and disappearance. Run the [studio checks](../../../studios/README.md#development-checks) and refresh the [inventory](../../../coverage/assets.tsv) for changed files. Keep reference frames, sound and previews private.

[The earlier painted landscape](exile.png) and [its art brief](../../prompts/exile.txt) are kept for reference outside the app. The chamber now uses the laboratory.
