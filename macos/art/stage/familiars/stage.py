"""Stage a familiar on the laboratory floor in Blender 4.5 LTS."""

import argparse
import importlib
import math
import sys
from pathlib import Path
from time import monotonic

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / "opening/cinema"))

import bpy
from craft import camera, lamp, mesh, sky
from roster import FPS, LENGTH, TAKES
from shoot import setup

# Share the wizard's 30 fps clock. Frame 0 starts at game tick 14. Keeping
# the ortho scale fixed makes step-through and reverse playback deterministic.
SIDE = 3.2
FLOOR = 0.73


def room(args, tilt, center):
    scene = setup(args)
    scene.render.fps = FPS
    scene.render.resolution_y = args.width
    scene.render.film_transparent = True
    scene.render.threads_mode = "FIXED"
    scene.render.threads = args.threads
    scene.render.image_settings.compression = 5
    scene.cycles.max_bounces = 4
    scene.cycles.adaptive_threshold = 0.02
    # Cold moon above the window. Warm fire behind and to the right.
    sky((0.12, 0.16, 0.25))
    lamp("Lectern", (-3.5, -3.0, 4.4), (0.85, 0.91, 1.0), 430, 2.7, (0, 0, 0.95))
    lamp("Sconce", (2.8, 2.2, 3.4), (1.0, 0.52, 0.17), 630, 1.7, (0, 0, 1.1))
    lamp("Moon", (-2.0, 1.6, 3.8), (0.39, 0.71, 1.0), 370, 1.45, (0, 0, 1.2))
    lamp("Sandstone", (0.6, -3.2, 1.0), (0.99, 0.72, 0.59), 85, 2.2, (0, 0, 0.61))
    pitch = math.radians(tilt)
    z = (SIDE / 2 - FLOOR) / math.cos(pitch)
    cam = camera((center, -8, z + 8 * math.tan(pitch)), (center, 0.0, z), 55.0)
    cam.data.type = "ORTHO"
    cam.data.ortho_scale = SIDE
    return scene


def shoot(args):
    rig = importlib.import_module(args.familiar)
    scene = room(args, args.tilt or rig.TILT, rig.CENTER)
    pose = rig.build()
    if args.floor:
        plane = mesh(
            "Shadow catcher", [(-8, -8, 0), (8, -8, 0), (8, 8, 0), (-8, 8, 0)], [(0, 1, 2, 3)], None
        )
        plane.is_shadow_catcher = True
    path = args.out / args.familiar
    path.mkdir(parents=True, exist_ok=True)
    for n in args.frames if args.frames is not None else range(LENGTH):
        if not 0 <= n < LENGTH:
            raise ValueError(n)
        target = path / f"{n:03}.png"
        if args.resume and target.exists():
            continue
        before = monotonic()
        pose(n / scene.render.fps)
        scene.render.filepath = str(path / ".rendering.png")
        bpy.ops.render.render(write_still=True)
        Path(scene.render.filepath).replace(target)
        print(f"{args.familiar} frame {n:03} in {monotonic() - before:.3f}s", flush=True)


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("familiar", choices=TAKES)
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--width", default=320, type=int)
    p.add_argument("--samples", default=32, type=int)
    p.add_argument("--threads", default=4, type=int)
    p.add_argument("--device", default="CPU")
    p.add_argument("--tilt", type=float)
    p.add_argument("--frames", nargs="+", type=int)
    p.add_argument("--resume", action="store_true")
    p.add_argument("--floor", action="store_true")
    p.set_defaults(preview=True)
    shoot(p.parse_args())
