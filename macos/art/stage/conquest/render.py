"""Render the studio and game performances in Blender, with a registered light cue."""
import argparse
from hashlib import sha256
import json
import os
from pathlib import Path
from subprocess import check_output, run
import sys
from tempfile import TemporaryDirectory
from time import monotonic

sys.path.insert(0, str(Path(__file__).resolve().parents[3]/'opening/cinema'))

import bpy
import tailoring
from blocking import BREATH, FIRST_TICK, FPS, LENGTH
from craft import sky
from performance3d import build
from shoot import setup
from wardrobe import CAST, STANDING


# Oversample the 7x game viewport, including the cropped rear angle.
CAMERA = {'study': (896, 896), 'cast': (1024, 1248), 'defend': (720, 972),
          'vision': (752, 752), 'vortex': (896, 896), 'summon': (896, 896), 'surrender': (720, 972)}
CAMERA['reply'] = CAMERA['vision']
COUNTS = {**LENGTH, 'reply': BREATH}
GUARDS = ('axe', 'spear')


def stage(args, width, height, samples):
    scene = setup(argparse.Namespace(device=args.device, samples=args.samples or samples,
                                     width=width, preview=True))
    scene.render.fps = FPS
    scene.render.resolution_y = height
    scene.render.film_transparent = True
    scene.render.image_settings.compression = 10
    return scene


def render(args, role, index):
    start = monotonic()
    stem = f'{role}-{index:02}'
    folder = args.out/stem
    folder.mkdir(exist_ok=True)
    width, height = CAMERA[role]
    # Supersample the pale ringlets and rolled edges in the book light.
    if role=='study' and index==0:
        width = height = 1280
    actual = args.width or width
    scene = stage(args, actual, round(actual*height/width), 64)
    settings = dict(role=role, wizard=index, name=CAST[index].name, fps=FPS,
                    width=actual, height=scene.render.resolution_y, samples=scene.cycles.samples,
                    first_tick=0 if role == 'reply' else FIRST_TICK[role], count=COUNTS[role])
    if role not in ('vision', 'reply') and index not in STANDING:
        settings['motion_sha256'] = sha256((args.motion/f'{stem}.npz').read_bytes()).hexdigest()
    header = folder/'take.json'
    if header.exists() and json.loads(header.read_text()) != settings:
        raise ValueError(f'Incompatible settings in {folder}. Choose a fresh output folder.')
    header.write_text(json.dumps(settings, indent=2)+'\n')
    frames = args.frames or range(COUNTS[role])
    remaining = [n for n in frames if args.replace or not (
        (folder/f'{n:03}.png').is_file() and (folder/f'{n:03}.json').is_file())]
    if not remaining:
        return
    pose = build(scene, role, index, args.base, args.motion)
    print(f'Staged {stem} {CAST[index].name} in {monotonic()-start:.1f}s', flush=True)
    for n in remaining:
        begin = monotonic()
        cue = pose(n)
        # Publish the cue last. An interrupted job can resume on this exposure.
        marker = folder/f'{n:03}.json'
        marker.unlink(missing_ok=True)
        scene.render.filepath = str(folder/f'{n:03}.png')
        bpy.ops.render.render(write_still=True)
        marker.write_text(json.dumps(dict(hand=cue), allow_nan=False)+'\n')
        print(f'Pose {stem} {n:03} {monotonic()-begin:.3f}s', flush=True)
    print(f'Finished {stem} in {monotonic()-start:.1f}s', flush=True)


def pack(folder, sheet, path):
    work = folder/'sheet.png'
    run(['ffmpeg', '-nostdin', '-v', 'error', '-y', '-start_number', str(16*sheet),
         '-i', folder/'%02d.png', '-vf', 'tile=4x4:nb_frames=16', '-pix_fmt', 'rgba',
         '-frames:v', '1', '-compression_level', '1', work], check=True)
    # Keep alpha and the fine gold thread in RGB. Transparent colours are
    # disposable, so WebP may compress them together into large runs.
    out = folder/'sheet.webp'
    run(['cwebp', '-quiet', '-lossless', '-m', '4', work, '-o', out], check=True)
    def size(p):
        return check_output(['ffprobe', '-v', 'error', '-show_entries',
                             'stream=width,height', '-of', 'csv=p=0', p])
    if size(work) != size(out) or out.stat().st_size < 1000:
        raise ValueError('Corrupt sheet')
    os.replace(out, path)


def rank(args, role):
    from guard import guard
    scene = stage(args, 832, 1014, 24)
    sky((.022, .032, .063))
    pose = guard(scene, role == 'axe')
    with TemporaryDirectory(dir=args.out) as scratch:
        folder = Path(scratch)
        for n in args.frames or range(16):
            pose(n)
            dest = folder/f'{n:02}.png' if not args.frames else args.out/f'{role}-{n:02}.png'
            scene.render.filepath = str(dest)
            bpy.ops.render.render(write_still=True)
        if not args.frames:
            pack(folder, 0, args.out/f'banish-{role}-0.webp')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--device', default='METAL')
    parser.add_argument('--samples', type=int, help='default 64 for wizards, 24 for guards')
    parser.add_argument('--width', type=int, help='test resolution for a wizard')
    parser.add_argument('--base', type=Path, required=True)
    parser.add_argument('--motion', type=Path, default=tailoring.CLOTH, help='directory passed to bake_cloth.py --out')
    parser.add_argument('--out', type=Path, required=True)
    parser.add_argument('--frames', type=int, nargs='+')
    parser.add_argument('--roles', nargs='+', choices=[*CAMERA, *GUARDS], default=list(CAMERA))
    parser.add_argument('--wizards', type=int, nargs='+', choices=range(len(CAST)),
                        default=range(len(CAST)))
    parser.add_argument('--replace', action='store_true', help='render existing frames again')
    args = parser.parse_args()
    if any(n is not None and n <= 0 for n in (args.width, args.samples)):
        parser.error('use positive image dimensions and sample counts')
    for role in args.roles:
        if args.frames and any(n not in range(COUNTS.get(role, 16)) for n in args.frames):
            parser.error(f'frame out of range for {role}')
    args.out.mkdir(parents=True, exist_ok=True)
    for wizard in dict.fromkeys(args.wizards):
        for role in dict.fromkeys(args.roles):
            if role in CAMERA:
                render(args, role, wizard)
    for role in dict.fromkeys(args.roles):
        if role in GUARDS:
            rank(args, role)


if __name__ == '__main__':
    main()
