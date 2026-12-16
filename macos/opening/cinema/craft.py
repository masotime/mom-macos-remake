"""Small mesh and material builders for the opening sets. Distances in metres."""
from math import cos, pi, sin, tau

import bpy
import numpy as np
from mathutils import Vector


def link(name, data=None, pos=(0, 0, 0), parent=None, rot=(0, 0, 0)):
    ob = bpy.data.objects.new(name, data)
    bpy.context.scene.collection.objects.link(ob)
    ob.parent = parent
    ob.location = pos
    ob.rotation_euler = rot
    return ob


def mesh(name, verts, faces, material, parent=None, smooth=True, pos=(0, 0, 0)):
    data = bpy.data.meshes.new(name)
    data.from_pydata(verts, [], faces)
    data.update()
    if material:
        data.materials.append(material)
    if smooth:
        data.polygons.foreach_set('use_smooth', np.ones(len(faces), dtype=np.bool_))
    return link(name, data, pos, parent)


def grid(name, vs, w, mat, parent=None, closed=False, reverse=False, smooth=True):
    faces = []
    assert len(vs) % w == 0
    for j in range(0, len(vs)-w, w):
        for i in range(w if closed else w-1):
            a, b = j+i, j+(i+1) % w
            faces.append((a, a+w, b+w, b) if reverse else (a, b, b+w, a+w))
    return mesh(name, vs, faces, mat, parent, smooth)


def subdiv(ob, level=2):
    mod = ob.modifiers.new('Finish', 'SUBSURF')
    mod.render_levels = mod.levels = level
    return ob


def bevel(ob, r, steps=3):
    if r:
        mod = ob.modifiers.new('Caught edges', 'BEVEL')
        mod.width = r
        mod.segments = steps
        mod.harden_normals = True
    return ob


def thicken(ob, r):
    mod = ob.modifiers.new('Lining', 'SOLIDIFY')
    mod.thickness = r
    return ob


def paint(material, param, value):
    if isinstance(value, bpy.types.NodeSocket):
        material.node_tree.links.new(value, param)
    else:
        param.default_value = value


def shader_node(mat, kind, **settings):
    node = mat.node_tree.nodes.new("ShaderNode"+kind)
    for k, v in settings.items():
        setattr(node, k, v)
    return node


def bsdf(mat, name, value):
    paint(mat, mat.node_tree.nodes['Principled BSDF'].inputs[name], value)


def variation(mat, scale, detail=4, vector=None, distortion=0., rough=.6):
    noise = shader_node(mat, 'TexNoise')
    noise.inputs['Scale'].default_value = scale
    noise.inputs['Detail'].default_value = detail
    noise.inputs['Roughness'].default_value = rough
    noise.inputs['Distortion'].default_value = distortion
    if vector is None:
        vector = shader_node(mat, 'TexCoord').outputs['Object']
    paint(mat, noise.inputs[0], vector)
    return noise.outputs['Fac']


def rgb_ramp(m, factor, points):
    node = shader_node(m, 'ValToRGB')
    paint(m, node.inputs[0], factor)
    ramp = node.color_ramp
    ramp.elements.remove(ramp.elements[1])
    for i, (t, rgb) in enumerate(points):
        e = ramp.elements.new(t) if i else ramp.elements[0]
        e.position, e.color = t, (*rgb, 1)
    return node.outputs[0]


def mix(m, a, b, f, mode='MIX'):
    node = shader_node(m, 'MixRGB', blend_type=mode)
    for p, v in zip(node.inputs, (f, a, b)):
        paint(m, p, (*v, 1) if isinstance(v, tuple) and len(v) == 3 else v)
    return node.outputs[0]


def relief(mat, height, depth, strength=.4, normal=None):
    bump = shader_node(mat, 'Bump')
    bump.inputs['Strength'].default_value = strength
    bump.inputs['Distance'].default_value = depth
    paint(mat, bump.inputs['Height'], height)
    if normal is not None:
        paint(mat, bump.inputs['Normal'], normal)
    bsdf(mat, 'Normal', bump.outputs[0])
    return bump.outputs[0]


def surface(name, rgb, rough=.55, metal=0., *, grain=0., depth=0., sheen=0.,
            bruise=.32, glow=0.):
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    mat.diffuse_color = (*rgb, 1)
    bsdf(mat, 'Base Color', (*rgb, 1))
    bsdf(mat, 'Roughness', rough)
    bsdf(mat, 'Metallic', metal)
    if grain:
        cloud = variation(mat, grain, 5)
        fleck = variation(mat, grain*14, 2)
        dark = tuple(c*(1-bruise) for c in rgb)
        light = tuple(c*(1+bruise) for c in rgb)
        bsdf(mat, 'Base Color', rgb_ramp(mat, cloud, [(.25, dark), (.74, light)]))
        if depth:
            n = relief(mat, cloud, depth)
            relief(mat, fleck, depth*.115, .4, n)
    if glow:
        bsdf(mat, 'Emission Color', (*rgb, 1))
        bsdf(mat, 'Emission Strength', glow)
    if sheen:
        bsdf(mat, 'Sheen Weight', sheen)
        bsdf(mat, 'Sheen Tint', (*(max(.04, c)**.48 for c in rgb), 1))
    return mat


def emitter(name, rgb, power):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    n = shader_node(m, 'Emission')
    n.inputs[0].default_value = (*rgb, 1)
    n.inputs[1].default_value = power
    paint(m, m.node_tree.nodes['Material Output'].inputs['Surface'], n.outputs[0])
    return m


def radiance(mat, power):
    mat.node_tree.nodes['Emission'].inputs[1].default_value = power


def roughen(ob, amplitude, size, *, kind='CLOUDS'):
    tex = bpy.data.textures.new(ob.name+' wear', type=kind)
    tex.noise_scale = size
    mod = ob.modifiers.new('Wear', 'DISPLACE')
    mod.texture, mod.strength, mod.texture_coords = tex, amplitude, 'LOCAL'
    return ob


def ellipsoid(name, xyz, radii, mat, parent=None, n=32, rot=(0, 0, 0)):
    w = n//2
    verts, faces = [], []
    for j in range(1, w):
        a = -pi/2+pi*j/w
        for i in range(n):
            b = tau*i/n
            verts.append((radii[0]*cos(b)*cos(a), radii[1]*sin(b)*cos(a), radii[2]*sin(a)))
            if j > 1:
                v, u = (j-2)*n+i, (j-2)*n+(i+1) % n
                faces.append((v, u, u+n, v+n))
    end = len(verts)
    verts.extend([(0, 0, -radii[2]), (0, 0, radii[2])])
    for i in range(n):
        k = (i+1) % n
        faces.extend([(k, i, end), (i+end-n, k+end-n, end+1)])
    ob = mesh(name, verts, faces, mat, parent, pos=xyz)
    ob.rotation_euler = rot
    return ob


def lathe(name, center, profile, mat, parent=None, n=48, flutes=0, twist=0.):
    """Profile rows are (z, radius[, depth radius[, fluting amplitude]])."""
    v = []
    for row in profile:
        z, x, *more = row
        y = more[0] if more else x
        for i in range(n):
            a = i*tau/n
            f = 1+(more[1]*cos(a*flutes+z*twist) if len(more) > 1 else 0)
            v.append((f*x*cos(a), f*y*sin(a), z))
    ob = grid(name, v, n, mat, parent, closed=True)
    ob.location = center
    return ob


class Masonry:
    """Batch independent blocks to keep the scene graph small."""
    def __init__(self):
        self.v, self.f = [], []

    def add(self, center, size, angle=0., slope=0.):
        off = len(self.v)
        s, c = sin(angle), cos(angle)
        for z in (-.5, .5):
            for x, y in ((-.5, -.5), (.5, -.5), (.5, .5), (-.5, .5)):
                a, b = x*size[0], y*size[1]
                self.v.append((center[0]+a*c-b*s, center[1]+b*c+a*s, center[2]+z*size[2]+slope*a))
        for face in ((3, 2, 1, 0), (4, 5, 6, 7), (0, 1, 5, 4),
                     (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7)):
            self.f.append(tuple(off+i for i in face))

    def build(self, name, mat, parent=None, radius=0., steps=2):
        return bevel(mesh(name, self.v, self.f, mat, parent, False), radius, steps)


def block(name, xyz, size, mat, parent=None, radius=0., rot=(0, 0, 0)):
    group = Masonry()
    group.add((0, 0, 0), size)
    ob = group.build(name, mat, parent, radius)
    ob.location, ob.rotation_euler = xyz, rot
    return ob


def strands(name, paths, width, mat, parent=None, res=3, sides=2, kind='NURBS'):
    """Tapered tubes. One object per colour, including the beards and locks."""
    data = bpy.data.curves.new(name, 'CURVE')
    data.dimensions = '3D'
    data.bevel_depth = width
    data.bevel_resolution = sides
    data.resolution_u = res
    data.use_fill_caps = True
    data.materials.append(mat)
    for path in paths:
        spline = data.splines.new(kind)
        spline.points.add(len(path)-1)
        if kind == 'NURBS':
            spline.order_u = min(3, len(path))
            spline.use_endpoint_u = True
        for p, v in zip(spline.points, path):
            p.co = (*v[:3], 1.)
            if len(v) > 3:
                p.radius = v[3]
    return link(name, data, parent=parent)


def cord(name, path, width, mat, parent=None, **opts):
    return strands(name, [path], width, mat, parent, **opts)


def orient(ob, target, track='-Z'):
    ob.rotation_euler = (Vector(target)-ob.location).to_track_quat(track, 'Y').to_euler()
    return ob


def lamp(name, loc, color, energy, size=.1, target=None, parent=None, angle=None):
    data = bpy.data.lights.new(name, 'POINT' if target is None else 'AREA')
    data.color, data.energy = color, energy
    ob = link(name, data, loc, parent)
    if target is not None:
        data.size, data.shape = size, 'DISK'
        if angle:
            data.spread = angle
        return orient(ob, target)
    data.shadow_soft_size = size
    return ob


def camera(loc, at, lens, aperture=0., focus=None, near=.02, far=1500):
    data = bpy.data.cameras.new('Principal camera')
    data.clip_start, data.clip_end, data.lens = near, far, lens
    data.sensor_width = 36.
    if aperture:
        data.dof.use_dof = True
        data.dof.aperture_fstop = aperture
        data.dof.aperture_blades = 9
        data.dof.focus_distance = (Vector(focus or at)-Vector(loc)).length
    cam = link('Principal camera', data, loc)
    bpy.context.scene.camera = cam
    return orient(cam, at)


def sky(color):
    world = bpy.data.worlds.new('Skylight')
    bpy.context.scene.world = world
    world.color = color


def project(ob):
    """World point or object origin to upper-left normalized frame coordinates."""
    from bpy_extras.object_utils import world_to_camera_view
    s = bpy.context.scene
    v = ob.matrix_world.translation if hasattr(ob, 'matrix_world') else Vector(ob)
    q = world_to_camera_view(s, s.camera, v)
    return (q.x, 1-q.y)
