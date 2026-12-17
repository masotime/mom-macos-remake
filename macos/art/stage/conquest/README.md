# Banishment cast

The foreground wizard and guards are new Blender models. The first row in [wardrobe.py](wardrobe.py) corresponds to `data.WizardMerlin` and the last to `data.WizardKali`. The colour swatches match the project’s [standing wizards](../../../../game/magic/skin/casting.go). [The pose](cast.py) solves the wrist and elbow for a left-facing view from behind. A wider shoulder moves the root back to keep the palm on the same mark. The opening’s [cloth solver](../../../opening/cinema/drape.py) accepts this second arm path.

Use the Python 3.11 environment and the CC0 Blender Studio base mesh from [the opening setup](../../../opening/cinema/README.md#reproduce-a-shot-on-apple-silicon). Also put `ffmpeg`, `ffprobe` and `cwebp` on PATH. Rendering needs no game archives. Start with a few poses in a new temporary directory.

```sh
export PYTHONPATH="$PWD/.build/cinema/lib"
work=$(mktemp -d)
script=macos/art/stage/conquest/render.py
python3.11 "$script" --base .build/cinema/base.blend --out "$work" --actors 00 07 --frames 0 13 29 31
python3.11 "$script" --base .build/cinema/base.blend --out "$work" --actors axe spear --frames 0 7 14 15
```

Omit both selection flags to bake the full set. Omit just `--frames` to replace a single performance. Each actor is packed separately and the intermediate PNGs live for that actor alone. The 4 × 4 grid stays below 4096 pixels on each side. Lossless WebP retains the cloth detail and alpha at roughly half the PNG size of the first test pose. Fully transparent pixels have no defined RGB. Inspect against a coloured surface.

| Role | Grid cell size | Holds |
| --- | --- | --- |
| 00–13 | 832 × 1014 | Reach through pose 29. Poses 30 and 31 hold the same geometry at intermediate and full spell illumination. |
| axe | 784 × 938 | Enter through pose 14. Pose 15 catches the flash. |
| spear | 672 × 644 | Same timing as axe. The near rank enters at three different offsets. |

Check a normal and a lit pose at full size, including gear against the frame edges. Install only the reviewed `banish-*.webp` sheets in [banish/hdart](../../../../game/magic/banish/hdart/). The [live compositor](../../../../game/magic/banish/scene.go) adds the laboratory, defender, coupled light, discharge and disappearance. Run the [studio checks](../../../studios/README.md#development-checks) and refresh the [inventory](../../../coverage/assets.tsv) for changed files. Keep reference frames, sound and previews private.

[The earlier painted landscape](exile.png) and [its art brief](../../prompts/exile.txt) are kept for reference outside the app. The chamber now uses the laboratory.
