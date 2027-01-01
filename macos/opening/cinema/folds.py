"""Cut and settle a pair of sleeves with the forearms crossed.

The actor keeps this pose throughout the approach and speech. Settle once
in the torso frame and reuse the resting folds at every camera angle. The
outstretched casting pose has its own moving pattern in drape.py.
"""
from functools import lru_cache
from math import cos, exp, pi, sin, tau

import bpy
from mathutils import Matrix, Vector
import numpy as np
from scipy.interpolate import CubicSpline

from craft import grid
from edit import FPS, ramp


def _settle(pattern, centers):
    # Solve on a coarser, closed mesh. The fine seams and embroidery are
    # sampled afterwards on the subdivided surface. Leave more slack at
    # the elbow and support the folded hands inside the cuffs.
    rest = pattern[::2, ::3].copy()
    rows, cols = rest.shape[:2]
    along = np.linspace(0., 1., rows)
    ease = np.interp(along, [0., .2, .42, .62, .72, 1.], [.006, .014, .006, .005, .004, .004])
    c = centers[::2]
    direction = rest-c
    radii = np.linalg.norm(direction, axis=-1, keepdims=True)
    support = c+direction*(1.-ease[:, None, None]/radii)

    scene = bpy.context.scene
    old_frame, old_fps = scene.frame_current, scene.render.fps
    temporary = []
    try:
        scene.render.fps = FPS
        arm = grid('Folded arm', support.reshape(-1, 3), cols, None, closed=True)
        temporary.append(arm)
        arm.modifiers.new('Sleeve support', 'COLLISION')
        arm.collision.thickness_outer = .0014
        arm.collision.cloth_friction = 9.
        arm.collision.use_culling = False
        arm.collision.use_normal = True
        panel = grid('Weave', rest.reshape(-1, 3), cols, None, closed=True)
        temporary.append(panel)
        pins = panel.vertex_groups.new(name='Shoulder and cuff')
        weights = np.interp(along, [0., .08, .16, .60, .677, .742, 1.],
                            [1., 1., 0., 0., .55, 1., 1.])
        for j, weight in enumerate(weights):
            if weight > 0.:
                pins.add(list(range(j*cols, (j+1)*cols)), float(weight), 'REPLACE')
        cloth = panel.modifiers.new('Velvet', 'CLOTH')
        cloth.point_cache.frame_start = 1
        cloth.point_cache.frame_end = 36
        fabric = cloth.settings
        fabric.vertex_group_mass = pins.name
        fabric.quality = 8
        fabric.mass = .002
        fabric.air_damping = 1.
        fabric.tension_stiffness = 34.
        fabric.compression_stiffness = 23.
        fabric.shear_stiffness = 8.
        fabric.bending_stiffness = .016
        fabric.bending_damping = .7
        fabric.tension_damping = 5.
        fabric.compression_damping = 4.
        fabric.shrink_min = -.026
        fabric.pin_stiffness = 1.
        contact = cloth.collision_settings
        contact.use_collision = True
        contact.distance_min = .0013
        contact.collision_quality = 5
        contact.use_self_collision = True
        contact.self_distance_min = .003
        contact.self_friction = 5.
        # Keep the still drape, suppressing the last small settling ripples.
        history = []
        for frame in range(1, cloth.point_cache.frame_end+1):
            scene.frame_set(frame)
            evaluated = panel.evaluated_get(bpy.context.evaluated_depsgraph_get())
            points = np.empty_like(rest)
            evaluated.data.vertices.foreach_get('co', points.ravel())
            history.append(points)
        motion = np.mean(history[-9:], axis=0)-rest
    finally:
        for obj in reversed(temporary):
            data = obj.data
            bpy.data.objects.remove(obj, do_unlink=True)
            bpy.data.meshes.remove(data)
        scene.render.fps = old_fps
        scene.frame_set(old_frame)
    # Periodic interpolation keeps the inside seam closed.
    height, width = pattern.shape[:2]
    motion = CubicSpline(np.arange(0, height, 2), motion)(np.arange(height))
    wrapped = np.concatenate([motion, motion[:, :1]], axis=1)
    return CubicSpline(np.arange(0, width+1, 3), wrapped, axis=1,
                       bc_type='periodic')(np.arange(width))


def _ridge(f, at, spread):
    w = (f-at)/spread
    return exp(-w*w)-.84*exp(-1.5*(w-1.21)**2)


def _pleats(f, s, u, v, cols, side):
    # The velvet narrows to the forearm and widens just over the tucked
    # fingers. Diagonal compression creases start inside the elbow.
    radius = .085-.026*ramp(f, .06, .38)+.002*ramp(f, .38, .53)+.007*ramp(s, -.036, .066)
    relief = ramp(f, 0., .23)
    slack = relief*(1.-ramp(f, .46, .71))
    ring = []
    for j in range(cols):
        a = j*tau/cols
        cut = .021*cos(6*a+1.7*f)+.023*sin(4*a+6*f)
        bulge = (.0053*_ridge(f, .23+.069*sin(a+.26), .024)
                 +.0061*_ridge(f, .35+.113*cos(a-.2), .027)
                 +.0069*_ridge(f, .44+.081*sin(a+.7), .025)
                 -.0040*_ridge(f, .54+.093*sin(a-.4), .025)
                 +.0044*_ridge(f, .706+.042*sin(2*a-.19), .021))
        r = radius+relief*(radius*cut+bulge)
        delta = r*(cos(a)*u+sin(a)*v)
        hang = max(0., -delta.z/radius)
        delta.z -= slack*.021*hang**2*(1.+.39*sin(22*f+3*a))
        delta.y += slack*.004*sin(8*a+4*f)
        # Past the elbow the weight of the excess velvet is close to
        # vertical, even though the wrist and clenched fingers turn up.
        # The upper sleeve spills over the lower, gathering at the elbow.
        fall = ramp(f, .45, .96)
        crown = max(0., delta.z/radius)
        delta.z -= .022*crown**1.82*ramp(f, .39, .65)*(1.-.74*ramp(s, -.039, .055))
        q = max(.0, .265-.735*delta.z/radius)
        drop = (.159*ramp(f, .37, .76)+.281*fall)*q**1.62
        fingers = ramp(s, -.133, -.004)
        front = ramp(drop, .011+.011*fingers, .083+.035*fingers)
        delta.z -= drop
        delta.y -= (.103 if side > 0 else .008)*front
        delta.y += .010*front*sin(37*f+2*q+2*a)
        delta.y += .008*front*sin(19*f+1.4*q+a)
        delta.y -= .009*front*_ridge(f, .837+.071*(q-.54), .039)
        delta.y += .011*front*_ridge(f, .642+.067*(q-.22), .046)
        delta.z -= .008*front*cos(19*f+1.4*q)
        ring.append(delta[:])
    return ring


@lru_cache(maxsize=2)
def folded_pattern(side, rows, cols, cap):
    shoulder = Vector((side*.184, (-.042 if side > 0 else .027), 1.454))
    if side < 0:
        elbow = Vector((-.275, -.198, 1.199))
        target = Vector((.038, -.244, 1.147))
        turn = (-1.645, -.11, 1.271)
    else:
        elbow = Vector((.236, -.333, 1.281))
        target = Vector((-.085, -.318, 1.286))
        turn = (-1.737, .02, -1.295)
    elbow = shoulder+.342*(elbow-shoulder).normalized()
    wrist = elbow+.306*(target-elbow).normalized()
    # Transport the section around a rounded elbow. The lower sleeve
    # reaches farther under the opposite upper arm to hide the hand.
    upper = (elbow-shoulder).normalized()
    reach = .149 if side > 0 else .294
    cuff = wrist+reach*(wrist-elbow).normalized()
    lower = (cuff-elbow).normalized()
    axis = upper.cross(lower).normalized()
    normal = axis.cross(upper)
    angle = upper.angle(lower)
    radius = .096
    length = radius*sin(angle)/(1.+cos(angle))
    before, after = elbow-length*upper, elbow+length*lower
    center = before+radius*normal
    first = (shoulder-before).length
    last = first+angle*radius
    extent = last+(cuff-after).length
    inward = Matrix.Rotation(-side*pi/2, 3, 'Z')@lower
    rings, centers = [], []
    for i in range(rows):
        f = i/(rows-1)
        distance = f*extent
        a = max(0., min(angle, (distance-first)/radius))
        tangent = upper*cos(a)+normal*sin(a)
        u, v = axis, tangent.cross(axis)
        p = center+v*radius+tangent*(min(0., distance-first)+max(0., distance-last))
        if i == 0:
            for k in range(cap):
                arc = (k-cap)*1.56/cap
                centers.append((p+.083*sin(arc)*tangent)[:])
                rings.append([(.085*cos(arc)*(cos(b)*u+sin(b)*v))[:]
                              for b in (tau*j/cols for j in range(cols))])
        # Take the cuff back towards the ribs past the wrist.
        s = distance-extent+reach
        d = max(0., s-(.112 if side > 0 else .078))
        arc = min(d/.122, .59 if side > 0 else 1.58)
        bend = Matrix.Rotation(-side*arc, 3, 'Z')
        p -= d*lower
        p += (.122*sin(arc))*lower+(.122*(1.-cos(arc)))*inward
        p += max(0., d-.122*arc)*(bend@lower)

        # Let the lip soften over the knuckles, past the last support.
        p.z += .006*ramp(s, -.08, .048)-(.019 if side > 0 else .031)*ramp(s, .062, reach+.014)
        if side > 0:
            p.y -= .021*ramp(s, .045, .139)
        centers.append(p[:])
        rings.append(_pleats(f, s, bend@u, bend@v, cols, side))
    centers = np.asarray(centers, np.float32)[:, None, :]
    rings = np.asarray(rings, np.float32)
    rings[cap:] += _settle(centers[cap:]+rings[cap:], centers[cap:])
    return wrist, turn, after-.041*lower, centers, rings
