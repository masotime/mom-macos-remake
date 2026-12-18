"""Publish one seekable transparent study performance per familiar."""

import argparse
import json
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from subprocess import PIPE, run
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZipInfo

import cv2
import numpy as np
from roster import FIRST_TICK, FPS, LENGTH, SIZE, TAKES

# The contact shadows are part of Blender's output. Feather only the
# penumbra at the image boundary, leaving the animal opaque.
FEATHER = (
    "format=gbrap,geq=r='r(X,Y)':g='g(X,Y)':b='b(X,Y)':"
    "a='st(0,clip((min(min(X,W-1-X),min(Y,H-1-Y))-2)/(.17*W),0,1));"
    "alpha(X,Y)*max(clip((alpha(X,Y)-120)/60,0,1),ld(0)*ld(0)*(3-2*ld(0)))'"
)


def encode(path):
    data = cv2.imread(str(path), cv2.IMREAD_UNCHANGED)
    if data is None or data.ndim != 3 or data.shape[0] != data.shape[1] or data.shape[2] != 4:
        raise ValueError(f"Expected a square RGBA plate at {path}")
    n = data.shape[0]
    x, y, w, h = cv2.boundingRect((data[:, :, 3] > 164).astype(np.uint8))
    if min(x, y, n - x - w, n - y - h) < 4 or w < n * 0.22 or h < n * 0.18:
        raise ValueError(f"Clipped or empty pose {path} at {(x, y, w, h)}")
    soft = run(
        [
            "ffmpeg",
            "-v",
            "error",
            "-nostdin",
            "-threads",
            "1",
            "-i",
            path,
            "-filter_threads",
            "1",
            "-vf",
            FEATHER,
            "-frames:v",
            "1",
            "-pix_fmt",
            "rgba",
            "-c:v",
            "png",
            "-f",
            "image2pipe",
            "-",
        ],
        check=True,
        stdout=PIPE,
    ).stdout
    image = run(
        [
            "cwebp",
            "-quiet",
            "-resize",
            str(SIZE),
            str(SIZE),
            "-sharp_yuv",
            "-q",
            "94",
            "-m",
            "5",
            "-alpha_q",
            "100",
            "-o",
            "-",
            "--",
            "-",
        ],
        input=soft,
        check=True,
        stdout=PIPE,
    ).stdout
    if image[:4] != b"RIFF" or image[8:16] != b"WEBPVP8X" or b"ALPH" not in image:
        raise ValueError(f"Lost the alpha channel in {path}")
    return image, (x, y, x + w, y + h)


def pack(source, target, name, workers):
    directory = source / name
    realm = TAKES.index(name) + 1
    target.mkdir(exist_ok=True, parents=True)
    meta = {
        "role": "familiar",
        "realm": realm,
        "fps": FPS,
        "width": SIZE,
        "height": SIZE,
        "first_tick": FIRST_TICK,
        "count": LENGTH,
    }
    with TemporaryDirectory(dir=target) as scratch:
        movie = Path(scratch) / f"familiar-{realm:02}.reel"
        with ZipFile(movie, "w") as out, ThreadPoolExecutor(workers) as pool:
            frames = (directory / f"{n:03}.png" for n in range(LENGTH))
            bounds = []
            for n, (webp, box) in enumerate(pool.map(encode, frames)):
                out.writestr(ZipInfo(f"{n:03}.webp"), webp)
                bounds.append(box)
            out.writestr(ZipInfo("take.json"), json.dumps(meta))
        left, top, right, feet = zip(*bounds)
        print(
            name,
            "bounds",
            (min(left), min(top), max(right), max(feet)),
            "base",
            min(feet),
            max(feet),
            "bytes",
            movie.stat().st_size,
        )
        movie.replace(target / movie.name)


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("names", nargs="+", choices=TAKES)
    p.add_argument("--source", type=Path, required=True)
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--workers", default=2, type=int)
    args = p.parse_args()
    for familiar in args.names:
        pack(args.source, args.out, familiar, args.workers)
