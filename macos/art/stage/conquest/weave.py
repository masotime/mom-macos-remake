"""Cloth response over the articulated underskirt."""
import bpy
import numpy as np
from scipy.interpolate import CubicSpline

from craft import grid


def simulate(targets):
    n, rows, cols, _ = targets.shape
    # Run the solver on alternate rings and panels, then interpolate the
    # displacement to keep the small pleats in the rendered mesh.
    guide = targets[:, ::2, ::2].copy()
    across = guide.shape[2]
    scene = bpy.context.scene
    frame = scene.frame_current
    start = 21  # settle before the reach
    silk = grid('Taffeta', guide[0].reshape(-1, 3), across, None, closed=True)
    silk.shape_key_add(name='Rest')
    try:
        for k, form in enumerate(guide[1:], 1):
            key = silk.shape_key_add(name=f'Knee {k}', from_mix=False)
            key.data.foreach_set('co', form.ravel())
            for f, strength in ((k-1, 0.), (k, 1.), (k+1, 0.)):
                key.value = strength
                key.keyframe_insert(data_path="value", frame=start+f)
        stay = silk.vertex_groups.new(name='Waist and hem')
        for i, f in enumerate(np.linspace(0, 1, guide.shape[1])):
            strength = np.interp(f, [0., .1, .26, .45, .71, .87, .97, 1.],
                                 [1., .94, .48, .65, .5, .72, 1., 1.])
            stay.add(list(range(i*across, (i+1)*across)), float(strength), 'REPLACE')
        drape = silk.modifiers.new('Linen', 'CLOTH')
        drape.point_cache.frame_start = 1
        drape.point_cache.frame_end = start+n-1
        s = drape.settings
        s.vertex_group_mass = stay.name
        s.quality = 7
        s.mass = .0018
        s.air_damping = 1.9
        s.tension_stiffness = 23.
        s.compression_stiffness = 17.
        s.shear_stiffness = 7.
        s.bending_stiffness = .057
        s.bending_damping = 1.2
        s.tension_damping = 5.
        s.compression_damping = 4.
        s.pin_stiffness = 1.
        drape.collision_settings.use_collision = False
        disp = []
        for i in range(1, start+n):
            scene.frame_set(i)
            ev = silk.evaluated_get(bpy.context.evaluated_depsgraph_get())
            if i >= start:
                p = np.empty_like(guide[i-start])
                ev.data.vertices.foreach_get('co', p.ravel())
                disp.append(p-guide[i-start])
    finally:
        data = silk.data
        bpy.data.objects.remove(silk, do_unlink=True)
        bpy.data.meshes.remove(data)
        scene.frame_set(frame)
    disp = np.array(disp)
    move = CubicSpline(np.arange(0, rows, 2), disp, axis=1)(np.arange(rows))
    loop = np.concatenate((move, move[:, :, :1]), axis=2)
    result = CubicSpline(np.arange(0, cols+1, 2), loop, axis=2, bc_type='periodic')(np.arange(cols))
    return targets+result
