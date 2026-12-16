"""Render selected shots into linear, ungraded half-float OpenEXR files."""
import argparse
import json
import time
from pathlib import Path

import bpy

from edit import WIDTH, HEIGHT, FPS, SHOTS, parse_range
from craft import project


def setup(args):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene = bpy.context.scene
    scene.render.engine = 'CYCLES'
    if args.device != 'CPU':
        p = bpy.context.preferences.addons["cycles"].preferences
        p.compute_device_type = args.device
        p.refresh_devices()
        for d in p.devices:
            d.use = d.type == args.device
        if not any(d.use for d in p.devices):
            raise SystemExit("Requested GPU unavailable. Use --device CPU for a software render.")
        scene.cycles.device = 'GPU'
    scene.render.fps = FPS
    scene.render.use_persistent_data = True
    scene.cycles.samples = args.samples
    scene.cycles.use_denoising = True
    scene.cycles.use_adaptive_sampling = True
    scene.cycles.adaptive_threshold = .024
    scene.cycles.max_bounces = 5
    scene.cycles.diffuse_bounces = 2
    scene.cycles.glossy_bounces = 3
    scene.cycles.sample_clamp_indirect = 8.
    scene.cycles.use_animated_seed = False
    scene.cycles.seed = 84
    scene.render.resolution_x = args.width
    scene.render.resolution_y = round(args.width*HEIGHT/WIDTH)
    scene.render.resolution_percentage = 100
    scene.render.film_transparent = True
    scene.render.image_settings.file_format = 'OPEN_EXR'
    scene.render.image_settings.color_mode = 'RGBA'
    scene.render.image_settings.color_depth = '16'
    scene.render.image_settings.exr_codec = 'PIZ'
    scene.view_settings.view_transform = 'AgX'
    scene.view_settings.look = 'AgX - Medium High Contrast'
    if args.preview:
        scene.render.image_settings.file_format = 'PNG'
        scene.render.image_settings.color_depth = '8'
        scene.render.image_settings.compression = 8
        scene.render.film_transparent = False
    return scene


def distance_pass(scene, out):
    """A camera distance plate for occluding the light volumes in compositing."""
    scene.view_layers[0].use_pass_z = True
    scene.use_nodes = True
    tree = scene.node_tree
    layers = next(n for n in tree.nodes if n.type == 'R_LAYERS')
    sink = tree.nodes.new('CompositorNodeOutputFile')
    sink.base_path = str(out)
    sink.format.file_format = 'OPEN_EXR'
    sink.format.color_mode = 'RGB'
    sink.format.color_depth = '16'
    sink.format.exr_codec = 'ZIP'
    tree.links.new(layers.outputs['Depth'], sink.inputs[0])
    return sink.file_slots[0]


def shoot(args):
    scene = setup(args)
    shot = SHOTS[args.shot]
    out = args.out / ('title' if args.inscription else f'{shot.number:02}')
    out.mkdir(parents=True, exist_ok=True)
    if args.inscription or args.shot in (1, 2):
        from cards import build
    elif args.shot in (5, 8, 12):
        from challenger import build
    elif args.shot == 4:
        from ridge import build
    elif args.shot in (6, 7, 10):
        from balcony import build
    else:
        from keep import build
    pose = build(args)
    depth = distance_pass(scene, out) if args.shot == 10 and not args.preview else None
    for frame in parse_range(args.frames, shot):
        dest = out / f'{frame:03}'
        ext = '.png' if args.preview else '.exr'
        if (not args.replace and dest.with_suffix(ext).is_file()
                and dest.with_suffix('.json').is_file()
                and (not depth or dest.with_suffix('.z.exr').is_file())):
            continue
        started = time.monotonic()
        scene.frame_set(frame+1)
        if depth:
            depth.path = 'distance-###'
        marks = pose(frame) or {}
        bpy.context.view_layer.update()
        positions = {key: project(value) for key, value in marks.items()}
        if depth:
            pos = scene.camera.matrix_world.translation
            positions['distance'] = {k: (v.matrix_world.translation-pos).length
                                     for k, v in marks.items() if hasattr(v, 'matrix_world')}
        print(f'SHOT {shot.number:02} FRAME {frame:03} {positions}', flush=True)
        scene.render.filepath = str(dest.with_suffix('.tmp'+ext))
        bpy.ops.render.render(write_still=True)
        if depth:
            (out/f'distance-{frame+1:03}.exr').replace(dest.with_suffix('.z.exr'))
        dest.with_suffix('.tmp'+ext).replace(dest.with_suffix(ext))
        dest.with_suffix('.json').write_text(json.dumps(positions))
        print(f'DONE {shot.number:02}/{frame:03} in {time.monotonic()-started:.2f}s', flush=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--base', type=Path, help='Human Base Meshes 1.4.1 .blend')
    p.add_argument('--out', type=Path, required=True)
    p.add_argument('--shot', type=int, choices=SHOTS, required=True)
    p.add_argument('--frames', default='all', help='e.g. 0,30,60:110:5,-1')
    p.add_argument('--samples', type=int, default=32)
    p.add_argument('--width', type=int, default=WIDTH)
    p.add_argument('--device', default='METAL')
    p.add_argument('--preview', action='store_true', help='AgX stills for lighting tests')
    p.add_argument('--replace', action='store_true')
    p.add_argument('--inscription', action='store_true', help='Shoot the title layer of shot 3')
    args = p.parse_args()
    if args.inscription and args.shot != 3:
        p.error("Only shot 3 has a separate title layer")
    if args.shot in (4, 5, 6, 7, 8, 10, 12) and not (args.base and args.base.is_file()):
        p.error("Give --base for shots with actors")
    shoot(args)


if __name__ == '__main__':
    main()
