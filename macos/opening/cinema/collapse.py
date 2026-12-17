"""Tumble the broken crown over actual courses of masonry and scree."""
import bpy
from mathutils import Quaternion

from craft import link
from edit import FPS, SHOTS, TURRET_HIT


# Use the original coarse faces of the blocks under their cosmetic bevels.
# The low radial scatter of the blast can reach the next two piers.
COLLIDERS = {'Volcanic plug', 'Scree', 'Core', 'Buttress', 'Coping', 'Keep',
             'Flank', 'Bracket', 'Jagged stone', 'Curtain', 'Upper deck',
             'String course'}


def bodies(models, kind):
    bpy.ops.object.select_all(action='DESELECT')
    copies = []
    for source in models:
        proxy = link('Collision', source.data)
        proxy.matrix_world = source.matrix_world
        proxy.select_set(True)
        copies.append(proxy)
    bpy.context.view_layer.objects.active = copies[0]
    bpy.ops.rigidbody.objects_add(type=kind)
    for obj in copies:
        body = obj.rigid_body
        body.mesh_source = 'BASE'
        body.use_margin = True
        body.collision_margin = .001
        if kind == 'PASSIVE':
            body.collision_shape = 'MESH'
            body.friction = .87
            body.restitution = .58
        else:
            body.collision_shape = 'CONVEX_HULL'
            body.friction = .64
            body.restitution = .49
            body.linear_damping = .044
            body.angular_damping = .225
            body.use_deactivation = True
            body.deactivate_linear_velocity = .085
            body.deactivate_angular_velocity = .14
    return copies


def simulate(shot, root, intact, shards):
    """Bake transforms once so isolated, skipped and resumed frames agree.

    Driven frames give Bullet the linear and angular impulse at release.
    Simulate from the strike for each camera, keeping the requested interval
    only. The render objects never depend on the playhead or the point cache.
    """
    scene = bpy.context.scene
    start = SHOTS[shot].start-SHOTS[9].start-TURRET_HIT
    stop = start+SHOTS[shot].count
    scene.render.fps = FPS
    scene.frame_set(1)
    bpy.ops.rigidbody.world_add()
    world = scene.rigidbody_world
    world.substeps_per_frame = 24
    world.solver_iterations = 12
    world.point_cache.frame_end = stop+5
    base = root.matrix_world.copy()
    inv = base.inverted()
    lost = set(intact.children_recursive)
    terrain = sorted((o for o in scene.objects if o.type == 'MESH' and o not in lost and
                      o.name.partition('.')[0] in COLLIDERS), key=lambda o: o.name)
    fixed = bodies(terrain, 'PASSIVE')
    moving = bodies((shard[0] for shard in shards), 'ACTIVE')
    for obj, (_, pos, v, omega) in zip(moving, shards):
        body = obj.rigid_body
        x, y, z = obj.dimensions
        body.mass = max(.05, 2330.*x*y*z)
        body.kinematic = True
        obj.rotation_mode = 'QUATERNION'
        for f in (1, 2, 3, 4, 5):
            dt = (f-5)/FPS
            obj.location = base @ (pos+dt*v)
            obj.rotation_quaternion = Quaternion(omega, dt*omega.length)
            obj.keyframe_insert(data_path='location', frame=f)
            obj.keyframe_insert(data_path='rotation_quaternion', frame=f)
            body.keyframe_insert(data_path='kinematic', frame=f)
        body.kinematic = False
        body.keyframe_insert(data_path='kinematic', frame=6)

    samples = {}
    for f in range(1, stop+5):
        scene.frame_set(f)
        local = f-5-start
        if local >= 0 and f > 5:
            samples[local] = [inv @ o.matrix_world for o in moving]
    bpy.ops.rigidbody.world_remove()
    bpy.data.batch_remove(ids=fixed+moving)
    scene.frame_set(1)
    return samples
