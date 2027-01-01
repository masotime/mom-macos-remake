"""Private turntables and tight camera gates for inspecting the chamber cast.

Use the same bodies, texture coordinates, acting, lights and camera axes as
the game takes. By default the entire costume stays on the head even in profile.
"""
import argparse
from math import atan2, radians
from pathlib import Path

import numpy as np

from render import CAMERA, CAST, bpy, stage
from craft import project
from mathutils import Vector
from performance3d import Actor, stage_actor
from review import ROLES, close_ups


def camera_detail(scene, head, index):
    """Zoom around the eyes without changing perspective on the face."""
    cam = scene.camera
    lens = cam.data
    target = head.matrix_world @ Vector((0., -.053 if index == 7 else -.011, -.017))
    span = {0: .288, 6: .352, 7: .472}.get(index, .279)
    scene.render.resolution_y = scene.render.resolution_x
    lens.shift_x = lens.shift_y = 0.
    if lens.type == 'ORTHO':
        lens.ortho_scale = span
    else:
        distance = -(cam.matrix_world.inverted() @ target).z
        lens.lens = distance*lens.sensor_width/span
    bpy.context.view_layer.update()
    x, y = project(target)
    lens.shift_x, lens.shift_y = x-.5, .5-y
    bpy.context.view_layer.update()
    if not np.allclose(project(target), .5, atol=.0001):
        raise ValueError(f'Camera slipped on {CAST[index].name}')


def expose(scene, path):
    scene.render.filepath = str(path)
    bpy.ops.render.render(write_still=True)
    print('Detail', path.parent.name, path.name, flush=True)


# Width of a square bust study and height of the crown above the head
# pivot, in metres. Frame the same vertical axis through the turn. Measure
# to the feather tips on Raven and Tlaloc, and to the horns on Sss'ra.
BUST = (
    (.546, .152), (.655, .173), (.511, .163), (.502, .161),  # Merlin to Lo Pan
    (.529, .167), (.582, .190), (.435, .135), (.579, .159),  # Jafar to Sss'ra
    (.417, .137), (.582, .162), (.447, .149), (.448, .142),  # Tauron to Ariel
    (.858, .255), (.445, .159),
)


HELD = (0, 1, 9, 12)


def hold_back(actor, index, frame):
    """Uncover the profile on a disposable inspection rig."""
    from portrait.sitter import gate

    if index in (0, 9):
        # Leave the roots alone, lifting just the locks over the temples.
        groom, keys = actor.player.hair.bundles[0]
        guide = keys[frame].copy()
        x, y, z = guide.transpose(2, 0, 1).copy()
        mask = gate(np.arange(guide.shape[1])[None, :], 0., 3.1)*gate(z, .068, .004)
        strength, depth, spread = (.91, .062, .225) if index == 9 else (.65, .042, .125)
        pull = strength*np.maximum(0., depth-y)*mask
        guide[:, :, 1] += pull
        guide[:, :, 0] += np.sign(x)*pull*spread
        groom.set_guide(guide)
    elif index == 1:
        # Take the hood back from the cheek without disturbing the face.
        # Each lower tail and its guard hairs share the same hinge.
        for anchor in actor.player.drape.parts[0].folds:
            anchor.rotation_euler.x += .64
    elif index == 12:
        # Fold the ends of the rim behind the brim, then pull the posts
        # and their hanging feathers behind the jaw.
        for part in actor.head.children:
            if part.name.startswith('Rim'):
                shape = np.empty(3*len(part.data.vertices), np.float32)
                part.data.vertices.foreach_get('co', shape)
                z = shape[2::3]
                low = z < .052
                z[low] = .052-(.052-z[low])*(.031/.075)
                part.data.vertices.foreach_set('co', shape)
                part.data.update()
            elif part.name.startswith('Ear post'):
                part.location.y += .062
                part.rotation_euler.z *= 2.35
                part.location.x *= 1.073
            elif part.name.startswith('Quetzal fringe'):
                part.rotation_euler.x += .19
                part.location.y += .038
    else:
        raise ValueError(f'No hair or headdress fitting for {index}')
    bpy.context.view_layer.update()


def turn(scene, actor, index, angles, out, prefix='turn'):
    """Turn the whole figure about the vertical axis."""
    facing = actor.head.matrix_world.to_3x3() @ Vector((0., -1., 0.))
    straight = actor.root.rotation_euler.z-atan2(facing.x, -facing.y)
    cam = scene.camera
    width, top = BUST[index]
    cam.data.ortho_scale = width
    centre = actor.head.matrix_world @ Vector((0., -.019 if index == 7 else .043, 0.))
    cam.data.shift_y = .06-project(centre+Vector((0., 0., top)))[1]
    for angle in angles:
        actor.root.rotation_euler.z = straight+radians(angle)
        bpy.context.view_layer.update()
        centre = actor.head.matrix_world @ Vector((0., -.019 if index == 7 else .043, 0.))
        cam.location.x = centre.x
        expose(scene, out/f'{prefix}-{angle+90:03}.png')


def inspect(args, index, role):
    w, h = CAMERA[role]
    out = args.out / f'{index:02}'
    out.mkdir(parents=True, exist_ok=True)
    scene = stage(args, args.width, round(args.width*h/w), 64)
    actor = Actor(role, index, args.base)
    pose = stage_actor(scene, actor, aperture=False)
    camera = scene.camera
    for key, frame in close_ups(role):
        # Do the hand and lightning registration in the production gate.
        # In particular, restore that gate between the two defense poses.
        original = camera.data
        camera.data = original.copy()
        bpy.context.view_layer.update()
        pose(frame)
        if role == 'vision' and args.angles:
            if getattr(args, 'hold_back', False):
                hold_back(actor, index, frame)
                turn(scene, actor, index, args.angles, out, prefix='held')
                return
            yaw, offset = actor.root.rotation_euler.z, camera.location.x
            turn(scene, actor, index, args.angles, out)
            actor.root.rotation_euler.z = yaw
            camera.location.x = offset
            camera.data.ortho_scale = original.ortho_scale
            camera.data.shift_y = original.shift_y
            bpy.context.view_layer.update()
        camera_detail(scene, actor.head, index)
        expose(scene, out/f'{key}.png')
        camera.data = original
        scene.render.resolution_y = round(args.width*h/w)
        bpy.context.view_layer.update()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--base', type=Path, required=True)
    p.add_argument('--out', type=Path, required=True)
    p.add_argument('--device', default='METAL')
    p.add_argument('--width', type=int, default=672)
    p.add_argument('--samples', type=int, default=64)
    p.add_argument('--wizards', type=int, nargs='+', choices=range(len(CAST)))
    roles = [tag for tag, _, _ in ROLES]
    p.add_argument('--roles', nargs='+', choices=roles)
    p.add_argument('--hold-back', action='store_true',
                   help='turn Merlin, Raven, Freya or Tlaloc with the hair or headgear held back')
    angles = p.add_mutually_exclusive_group()
    angles.add_argument('--angles', type=int, nargs='+', default=[],
                        help='view angles in degrees for the vision take')
    angles.add_argument('--step', type=int, choices=range(1, 91), metavar='N',
                        help='render every N degrees from -90 to 90')
    args = p.parse_args()
    if args.step:
        args.angles = range(-90, 91, args.step)
    if any(abs(x) > 90 for x in args.angles):
        p.error('angles must be between -90 and 90')
    if args.hold_back:
        args.wizards = args.wizards or HELD
        args.roles = args.roles or ['vision']
        if args.roles != ['vision'] or not args.angles or not set(args.wizards).issubset(HELD):
            p.error('--hold-back requires angles for the vision pose of wizards 0, 1, 9 or 12')
    for index in args.wizards or range(len(CAST)):
        for role in args.roles or roles:
            inspect(args, index, role)


if __name__ == '__main__':
    main()
