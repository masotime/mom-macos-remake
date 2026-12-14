"""Restore the local INTRO.LBX movie for the personal HD build.

This is an offline build tool. No model, decoder process, or network link
is required by the game. See README.md for setup and weight provenance.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile

import numpy as np
from PIL import Image
import torch
from torch.nn import functional as F

ROOT = Path(__file__).resolve().parents[2]
WORK = ROOT / ".build/opening"
WEIGHTS = "4fa0d38905f75ac06eb49a7951b426670021be3018265fd191d2125df9d682f1"
COUNTS = (15, 12, 30, 18, 25, 32, 24, 32, 30, 37, 30, 13, 32)


def digest(file):
    with file.open("rb") as fp:
        return hashlib.file_digest(fp, "sha256").hexdigest()


def restorer(path):
    # Inference only. Use the released x4plus EMA tensors in their native
    # RGB order, without importing an external training package.
    if digest(path) != WEIGHTS:
        raise ValueError("Expected the original RealESRGAN_x4plus.pth")
    device = "mps" if torch.backends.mps.is_available() else "cpu"
    state = torch.load(path, map_location="cpu", weights_only=True)["params_ema"]
    weights = {k: v.to(device, torch.float32) for k, v in state.items()}

    def conv(key, x):
        return F.conv2d(x, weights[key + ".weight"], weights[key + ".bias"], padding=1)

    def activate(x):
        return F.leaky_relu(x, 0.2)

    def restore(source):
        pixels = np.array(source, np.float32) / 255
        x = torch.from_numpy(pixels).permute(2, 0, 1)[None].to(device)
        start = x = conv("conv_first", x)
        for i in range(23):
            z = x
            for j in (1, 2, 3):
                prefix = f"body.{i}.rdb{j}.conv"
                features = z
                for n in (1, 2, 3, 4):
                    channels = activate(conv(prefix + str(n), features))
                    features = torch.cat((features, channels), 1)
                z = z + 0.2 * conv(prefix + "5", features)
            x = x + 0.2 * z
        x = start + conv("conv_body", x)
        for n in (1, 2):
            x = activate(conv(f"conv_up{n}", F.interpolate(x, scale_factor=2, mode="nearest")))
        rgb = conv("conv_last", activate(conv("conv_hr", x)))[0].permute(1, 2, 0).cpu().numpy()
        return Image.fromarray(np.rint(np.clip(rgb, 0, 1) * 255).astype(np.uint8))

    return restore


@torch.inference_mode()
def bake(data, weights):
    source = digest(next(p for p in data.iterdir() if p.name.upper() == "INTRO.LBX"))
    restore = restorer(weights)
    WORK.mkdir(exist_ok=True, parents=True)
    target = WORK / source
    with tempfile.TemporaryDirectory(dir=WORK) as private:
        raw = Path(private) / "raw"
        out = Path(private) / "finished"
        raw.mkdir()
        out.mkdir()
        subprocess.run(["go", "run", "-mod=readonly", "./macos/opening", data, raw], cwd=ROOT, check=True)
        frames = {}
        hashes = {}
        for file in sorted(raw.glob("*.png")):
            scene, frame, key = file.stem.split("-")
            frames[f"{scene}-{frame}"] = key
            if key in hashes:
                continue
            if frame == "00":
                print(f"Restoring scene {int(scene)+1} of {len(COUNTS)}", flush=True)
            with Image.open(file) as image:
                opaque = Image.new("RGB", image.size)
                opaque.paste(image.convert("RGB"), mask=image.convert("RGBA").getchannel("A"))
                picture = restore(opaque)
            if picture.size != (1280, 800):
                raise ValueError(f"Unexpected movie resolution in {file}")
            dest = out / f"{key}.png"
            picture.save(dest, compress_level=3)
            hashes[key] = digest(dest)
        expected = {f"{s:02d}-{n:02d}" for s, total in enumerate(COUNTS) for n in range(total)}
        if set(frames) != expected:
            raise ValueError("Incomplete English opening")
        report = dict(source=source, model=WEIGHTS, frames=frames, sha256=hashes)
        (out / "index.json").write_text(json.dumps(report, indent=2) + "\n")
        if target.exists():
            os.replace(target, Path(private) / "previous")
        os.replace(out, target)
        print(f"{len(frames)} frames, {len(hashes)} distinct images in {target}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, default=Path.home() / "Downloads/master_of_magic_classic/DOS")
    parser.add_argument("--weights", type=Path, default=WORK / "RealESRGAN_x4plus.pth")
    options = parser.parse_args()
    bake(options.data.resolve(strict=True), options.weights.resolve(strict=True))

