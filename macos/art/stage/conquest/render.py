"""Bake the banishment performance. Each sheet is a 4x4 array of transparent frames."""
import argparse
import os
from pathlib import Path
from subprocess import check_output, run
import sys
from tempfile import TemporaryDirectory
from time import monotonic

sys.path.insert(0, str(Path(__file__).resolve().parents[3]/'opening/cinema'))

import bpy
from cast import Wizard
from craft import camera, lamp, project, sky
from defend import POSES, defender
from shoot import setup
from wardrobe import CAST


CASTERS = [f'{i:02}' for i in range(len(CAST))]
DEFENDERS = ['def'+name for name in CASTERS]
GUARDS = ['axe', 'spear']


def pose_count(name):
    if name in DEFENDERS:
        return POSES
    return 16 if name in GUARDS else 32


def prepare(args, name):
    width = args.width or (560 if name in DEFENDERS else 832)
    samples = args.samples or (32 if name in DEFENDERS else 24)
    scene = setup(argparse.Namespace(device=args.device, samples=samples, width=width, preview=True))
    scene.render.resolution_y = round(width*156/128)
    scene.render.film_transparent = True
    scene.render.image_settings.compression = 18
    sky((.022, .032, .063))
    return scene


def caster(scene, index, base):
    # Plate at (192,44) relative to the 320x200 composition. The original
    # discharge is registered on the palm, not on the actor's centre.
    cam = camera((-.075, -6., 2.41), (-.075, 0, 1.43), 62.)
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = 156/81
    actor = Wizard(index, base)
    key = lamp('Cold shafts', (-1.5, .88, 2.84), (.18, .27, 1.), 118, .76, (0, 0, 1.41))
    fire = lamp('Torch', (.82, .32, 2.15), (1., .46, .16), 33, .54, (0, 0, 1.48))
    fill = lamp('Return', (-.87, -1.52, 2.5), (.57, .68, 1.), 18, .98, (0, 0, 1.49))
    rim = lamp('Arc', (-.92, .63, 1.54), (.073, .27, 1.), 0., .29, (0, 0, 1.38))

    def pose(n):
        # At full extension hold the same geometry under three lighting
        # conditions so the light on the folds can follow the live spell.
        energy = (0., .48, 1.)[max(0, n-29)]
        actor.pose(min(30, n+1)/20, energy)
        key.data.energy = 108+energy*231
        fire.data.energy = 29+energy*9
        fill.data.energy = 9-energy*5
        rim.data.energy = 83*energy
        bpy.context.view_layer.update()
        if n >= 29:
            x, y = project(actor.mark)
            hit = 192+x*128, 44+y*156
            if not (212 < hit[0] < 218 and 89 < hit[1] < 95):
                raise ValueError(f'Casting hand missed the arc: {hit}')
    return pose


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


def render(args, name):
    scene = prepare(args, name)
    if name in DEFENDERS:
        pose = defender(scene, int(name[3:]), args.base)
    elif name in GUARDS:
        from guard import guard
        pose = guard(scene, name == 'axe')
    else:
        pose = caster(scene, int(name), args.base)
    with TemporaryDirectory(dir=args.out) as scratch:
        folder = Path(scratch)
        for n in args.frames or range(pose_count(name)):
            start = monotonic()
            pose(n)
            dest = folder/f'{n:02}.png' if not args.frames else args.out/f'{name}-{n:02}.png'
            scene.render.filepath = str(dest)
            bpy.ops.render.render(write_still=True)
            print(f'Pose {name}/{n:02} {monotonic()-start:.2f}s', flush=True)
            if not args.frames and n%16 == 15:
                sheet = args.out/f'banish-{name}-{n//16}.webp'
                pack(folder, n//16, sheet)
                print(f'Packed {sheet.name} {sheet.stat().st_size}', flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--device', default='METAL')
    parser.add_argument('--samples', type=int, help='default 32 for defenders, 24 otherwise')
    parser.add_argument('--width', type=int, help='override role-specific cell width')
    parser.add_argument('--base', type=Path, required=True)
    parser.add_argument('--out', type=Path, required=True)
    parser.add_argument('--frames', type=int, nargs='+')
    parser.add_argument('--actors', nargs='+', default=CASTERS+DEFENDERS+GUARDS,
                        choices=CASTERS+DEFENDERS+GUARDS+['defenders'])
    args = parser.parse_args()
    if any(n is not None and n <= 0 for n in (args.width, args.samples)):
        parser.error('use positive image dimensions and sample counts')
    actors = dict.fromkeys(name for role in args.actors
                           for name in (DEFENDERS if role == 'defenders' else [role]))
    for actor in actors:
        if args.frames and any(n not in range(pose_count(actor)) for n in args.frames):
            parser.error(f'frame out of range for {actor}')
    args.out.mkdir(parents=True, exist_ok=True)
    for actor in actors:
        render(args, actor)


if __name__ == '__main__':
    main()
