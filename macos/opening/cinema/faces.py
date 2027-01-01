"""Wizard sculpts, facial muscles and visemes.

The two neutral meshes come from Blender Studio's CC0 Human Base Meshes 1.4.1.
The sculpt and expression controls are in mm relative to the eyes before
conversion to metres. Facial hair follows the jaw, upper lip and brows.
"""
import math
from functools import lru_cache
from math import sin, cos, pi, tau
from random import Random

import bpy
import numpy as np
from scipy.spatial import cKDTree
from mathutils import Euler, Vector

from craft import (link, ellipsoid, strands, surface, shader_node, bsdf,
                   relief, rgb_ramp, variation, mix)
from edit import ramp, bell, FPS
from hairfall import Hair, long_lock
from drape import robe_section
from performance import attitude, challenge, mouth, tower_pose

BASE_HEAD = 'GEO-head_animation_realistic'
BASE_HAND = 'Hand  - Realistic'


@lru_cache(maxsize=2)
def template(library, key):
    # Only read geometry. Leave the asset library and any scripts in it alone.
    with bpy.data.libraries.load(str(library), link=False) as (_, data):
        data.objects = [key]
    obj = data.objects[0]
    vertices = np.array([v.co[:] for v in obj.data.vertices])
    faces = [p.vertices[:] for p in obj.data.polygons]
    edges = np.array([e.vertices[:] for e in obj.data.edges])
    bpy.data.objects.remove(obj, do_unlink=True)
    return vertices, faces, edges


def vertices_to_scalars(obj, label, values):
    attr = obj.data.attributes.new(label, 'FLOAT', 'POINT')
    attr.data.foreach_set('value', np.array(values, dtype=np.float32))


def expression(ob, label, points):
    key = ob.shape_key_add(name=label, from_mix=False)
    key.data.foreach_set('co', np.asarray(points, dtype=np.float32).ravel())
    return key


def flesh(elder, *, skin=None, lips=None):
    mat = surface('Porcelain & wind' if elder else 'Burnished umber',
                  (.49, .235, .141) if elder else (.335, .123, .057), .5)
    # Fine pores over a broader, uneven dye.
    base = skin or ((.55, .269, .158) if elder else (.346, .135, .07))
    wash = variation(mat, 85, 5, distortion=.12)
    base = mix(mat, tuple(.72*c for c in base), tuple(1.25*c for c in base), wash)
    red = lips or ((.482, .12, .092) if elder else (.29, .056, .035))
    tint = shader_node(mat, 'Attribute', attribute_name='flush').outputs['Fac']
    shade = shader_node(mat, 'Attribute', attribute_name='stubble').outputs['Fac']
    dye = mix(mat, mix(mat, base, red, tint), (.036, .014, .008), shade)
    pores = variation(mat, 1060, 2, distortion=.14)
    bsdf(mat, 'Base Color', dye)
    bsdf(mat, 'Specular IOR Level', .24)
    bsdf(mat, 'Roughness', rgb_ramp(mat, wash, [(.27, (.44,)*3), (.72, (.66,)*3)]))
    bsdf(mat, 'Subsurface Weight', .115)
    bsdf(mat, 'Subsurface Scale', .0037)
    normal = relief(mat, wash, .0017, .55)
    fleck = variation(mat, 375, 3, distortion=.14)
    rough = rgb_ramp(mat, fleck, [(.25, (.21,)*3), (.36, (.83,)*3), (.63, (1.,)*3)])
    bsdf(mat, 'Base Color', mix(mat, dye, rough, .58, 'MULTIPLY'))
    relief(mat, pores, .00045, .63, relief(mat, fleck, .00048, .49, normal))
    return mat


def unit(x):
    return np.clip(x, 0, 1)


def gauss(x, center, width):
    return np.exp(-np.square((x-center)/width))


def challenger_teeth(root, jaw, close, hostile):
    from performers import crowns

    enamel = surface('Enamel', (.46, .375, .28), .32)
    gums = surface('Gums', (.115, .017, .016), .38)
    dark = surface('Inside mouth', (.009, .001, .0008), .82)
    throat = ellipsoid('Throat', (0, -.004, -.077), (.021, .006, .023), dark, root)
    tongue = ellipsoid('Tongue', (0, -.0122, -.083), (.014, .0079, .0036), gums, jaw, n=24)
    if close:
        # Keep the inside of the open mouth in shadow during the second flash.
        bsdf(enamel, 'Base Color', (.245, .201, .159, 1.))
        bsdf(enamel, 'Roughness', .45)
        bsdf(enamel, 'Specular IOR Level', .19)
        throat.scale = (1.14, 1., 1.16)
        bsdf(dark, 'Base Color', (.004, .00042, .00039, 1.))
        bsdf(dark, 'Specular IOR Level', .027)
        tongue.scale = (1.23, .9, 1.35)
        for v in tongue.data.vertices:
            v.co.z -= .0013*math.exp(-((v.co.x/.00233)**2))
        bsdf(gums, 'Specular IOR Level', .13)
        bsdf(gums, 'Roughness', .49)
        relief(gums, variation(gums, 72, 2), .00034)
    if hostile:
        # Leave the teeth just visible in the shadow of the hood.
        bsdf(enamel, 'Base Color', (.126, .101, .076, 1.))
        bsdf(enamel, 'Specular IOR Level', .14)
        bsdf(enamel, 'Roughness', .5)
    # Keep both rows readable under the hood. Leave space between
    # the moving tongue and the lower arch throughout the shout.
    bsdf(enamel, 'Emission Color', (.34, .212, .158, 1.))
    bsdf(enamel, 'Emission Strength', .162)
    throat.location.y = .005
    tongue.location.y, tongue.location.z = -.00394, -.071
    tongue.scale = (.832, .717, 1.301)
    crowns(root, jaw, enamel)
    return tongue


class Locks:
    """Comb a guide into tapered groups with a few finer flyaway hairs."""
    def __init__(self, seed):
        self.fall = Hair()
        self.guides = {}
        self.rng = Random(seed)
        shades = [(.24, .217, .202), (.501, .46, .452), (.692, .657, .614),
                  (.817, .807, .795), (.951, .92, .851)]
        self.shades = [surface('Pewter', c, .63, .03, sheen=.035)
                       for c in shades]
        self.paths = {}

    def guide(self, parent, points, radius, *, density=12, width=1., wisp=.29, wave=0., fall=False):
        if fall:
            index = self.fall.add(points)
        rnd = self.rng
        count = len(points)-1
        for i in range(density+1):
            core = i == 0
            theta = tau*rnd.random()
            seed = rnd.uniform(-1, 1)
            weight = 0 if core else (.31+.84*rnd.random())
            color = 0 if core else rnd.choices(range(5), [28, 33, 24, 12, 3])[0]
            group = self.paths.setdefault((parent, color), [])
            hair = []
            for j, p in enumerate(points):
                x, y, z = p[:3]
                f = j/count
                k = p[3] if len(p) == 4 else 1-f**2
                r = radius*(.27+.73*k)*weight
                x += r*cos(theta+wave*f)
                y += r*sin(theta+wave*f)
                z += wisp*r*seed
                if fall:
                    # A loose wave follows the long locks over the shoulder.
                    # The comb leaves adjacent sections at different phases.
                    turn = 2.32*j+.037*points[3][1]+.62*sin(index*.57)
                    amplitude = (13.2+2.9*sin(index*.71))*ramp(f, .18, .58)
                    x += math.copysign(1., points[3][0])*amplitude*sin(turn)
                    y += amplitude*.74*cos(turn)
                if not core:
                    x += wisp*rnd.uniform(-.8, .8)*radius
                    y += wisp*rnd.uniform(-.6, .6)*radius
                    z += (f*seed*radius*1.6+wisp*rnd.uniform(-.3, .3)*radius)
                w = radius*.61*k if core else k*width*(.107+.22*rnd.random())
                hair.append((.001*x, .001*y, .001*z, max(.008, w)))
            group.append(hair)
            if fall:
                self.guides.setdefault((parent, color), []).append(index)

    def bake(self):
        for (p, i), lines in self.paths.items():
            obj = strands('Locks', lines, .001, self.shades[i], p, sides=0, res=3)
            if (p, i) in self.guides:
                self.fall.bind(obj, lines, self.guides[p, i])


def hair(root, look, breeze):
    groom = Locks(401)
    g, rnd = groom.guide, groom.rng
    beard = link('Beard', parent=root)
    def depth(x, z):
        return float(look(x, z))

    ellipsoid('Hair cap', (0, .065, .058), (.073, .073, .064), groom.shades[0], root)
    ellipsoid('Nape', (0, .097, .012), (.075, .081, .105), groom.shades[0], root)
    # Centre forelock conceals the scalp at steep angles.
    for j in range(18):
        f = j/17
        x = 16*(f-.48)
        z = 53+abs(x)*1.026+rnd.uniform(-4, 3)
        y = depth(x, z)-1.4
        g(root, [(x+10, .5, z+29, 1.), (x+4, y-3, z+20, 1.14),
                 (x-2, y-4, z+12, .97), (x, y-7, z+1, .65),
                 (x+3, y-5, z-rnd.uniform(6, 14), .017)], 2.53, density=12)
    for sign in (-1, 1):
        # The short, combed locks close the part down to the scalp.
        bridge = Locks(343+sign)
        for i in range(24):
            x = sign*(.55+i*.91)
            high = 103+4*sin(i*.83)
            bridge.guide(root, [(x, -5, 74, .8), (x+sign*4, -8, 91, 1.),
                                (x+sign*5, 36, high+10, 1.),
                                (x+sign*12, 85, high-1, .94),
                                (x+sign*23, 128, 68, .65),
                                (x+sign*32, 144, 24, .03)],
                         5.3, density=8, width=1.1, wave=.41)
        bridge.bake()
        # Temple hair, centre part, wind off the left side of the tower.
        for i in range(26):
            f = i/25
            h = rnd.uniform(-4, 5)
            x = sign*(1.2+f*58)
            z = 48+28*sin(1.065*pi*f) + h
            y = depth(x, z)
            path = [(x, y+6, z-1, .69), (x+sign*8, y-9, z+12, 1.1),
                    (x*.94+sign*14, y+4, z+34, 1.3),
                    (x*.80+sign*20, 40, z+55, 1.18),
                    (x*.65+sign*22, 99, z+33, 1.), (x*.72+sign*26, 145, 16, .4)]
            g(root, path, rnd.uniform(4.6, 8.2), density=14, wave=.6, width=1.3, wisp=.32)
        for i in range(34):
            f = i/33
            y = 21+f*109
            x = 69+9*sin(f*pi)+rnd.uniform(-3, 5)
            k = rnd.uniform(-19, 18)
            g(breeze, long_lock(sign, f, x, y, k), rnd.uniform(8., 12.5),
              density=29, width=2.1, wave=.8, wisp=.35, fall=True)
        # The beard moves with the chin. Keep the silhouette forked below
        # the central lock and break up the outer contour with stray hairs.
        for i in range(65):
            f = i/64.
            x = (.24+f*56)*sign
            z = -89-12*sin(f*pi)+38*f**3+rnd.uniform(-4, 3)
            y = depth(x, z)
            k = rnd.uniform(-16, 16)+f*37
            path = [(x, y+3, z+4, .65), (x*1.15, y-10, z-4, 1.1),
                    (x*1.03, y-29, z-25, 1.35),
                    (x*.978+4, y-49, -132+f*17, 1.22),
                    (x*.989, y-56, -163+k, 1.08),
                    (x*.847-4, y-59, -192+k, .8),
                    (x*.573, y-56, -209+k, .58),
                    (x*.34+3*sign, y-50, -222+k, .01)]
            g(beard, path, rnd.uniform(3.6, 6.9), density=17, width=1.6, wave=1.38)
        for i in range(26):
            f = i/25
            x = (36+16*f)*sign
            z = -73+21*f+rnd.uniform(-5, 4)
            y = depth(x, z)
            g(beard, [(x, y+2, z+1, .23), (x-sign, y-1, z-5, .69),
                      (x, y-5, z-20, 1.1), (x*.90, y-9, z-43, 1.2),
                      (x*.67, y-6, z-95, .07)],
              rnd.uniform(3.5, 5.9), density=10, width=1.12)
        # Bridge the lip, jawline and temples with overlapping locks.
        # Their roots are spread over the cheek rather than suspended
        # along a single movable seam at the bottom of the chin.
        for i in range(78):
            u = i/77
            x = sign*(22+30*u)
            z = -69+19*u+rnd.uniform(-14, 1)
            y = depth(x, z)
            offset = rnd.uniform(-19, 19)
            g(beard, [(x, y+1.5, z, .22), (x+.7*sign, y-2, z-6, .85),
                      (x+3*sign, y-10, z-22, 1.19), (x, y-14, z-43, 1.11),
                      (.988*x, -50+u*31, -143+u*26, 1.16),
                      (.817*x, -53+u*31, -186+u*32+offset, .96),
                      (.536*x, -56+u*32, -209+u*43+offset, .03)],
              rnd.uniform(3.5, 6.), density=12, width=1.53, wave=1.47)
        # Feather the cheek into the thicker growth below the lip. Start
        # these short hairs on the skin, with no hard shelf at the edge.
        edge = Locks(2169+sign)
        for i in range(113):
            u = i/112
            x = sign*(29+28*u)
            z = -64+19*u+edge.rng.uniform(-8, 5)
            y = depth(x, z)
            edge.guide(beard, [(x, y+.65, z, .08), (x, y-1.32, z-5, .5),
                                (x-sign, y-4, z-11, .64), (x-2*sign, y-6, z-29, .027)],
                       edge.rng.uniform(.76, 2.1), density=6, width=.88, wave=.86)
        edge.bake()
    groom.bake()
    return beard, groom.fall


def bind_beard(beard, muscles):
    """Bind each follicle to the animated skin and let free lengths trail it."""
    def coords(key):
        xyz = np.empty((len(key.data), 3), np.float32)
        key.data.foreach_get('co', xyz.ravel())
        return xyz

    surface = coords(muscles['open'].relative_key)
    tree = cKDTree(surface)
    names = ('open', 'wide', 'round', 'sneer', 'seal', 'corners')
    deltas = {k: coords(muscles[k])-surface for k in names}
    poses, tips = [], []
    for lock in beard.children:
        sizes = np.array([len(s.points) for s in lock.data.splines])
        first = np.cumsum(sizes)-sizes
        rest = coords(lock.shape_key_add(name='Rest'))
        roots = rest[first]
        distance, index = tree.query(roots, 5)
        weight = 1./(.000006+distance**2)
        weight /= np.sum(weight, axis=1, keepdims=True)
        # Falloff over the actual length of each guide, preserving full
        # skin motion at the root and a softer arc as the hair descends.
        reach = np.linalg.norm(rest-np.repeat(roots, sizes, axis=0), axis=1)
        loose = np.clip((reach-.013)/.132, 0., 1.)[:, None]
        loose = loose*loose*(3.-2.*loose)
        drop = expression(lock, 'Fall', rest)
        drop.value = 1.
        off = rest-np.repeat(roots, sizes, axis=0)
        tips.append((drop, rest, off, loose))
        for name, offsets in deltas.items():
            anchors = np.sum(weight[:, :, None]*offsets[index], axis=1)
            motion = np.repeat(anchors, sizes, axis=0)
            if name == 'open':
                # A small sweep out from the throat follows the chin.
                sweep = motion*loose
                sweep[:, 1] += .54*sweep[:, 2]
                poses.append((expression(lock, 'Trailing ends', rest+.66*sweep), 'trail'))
            poses.append((expression(lock, name, rest+motion*(1.-.87*loose)), name))
    return poses, tips


def hang(tips, shot, t):
    """The beard turns at the chin, with the longest locks resting on the coat."""
    from mathutils import Euler
    head, pivot = head_transform(shot, t)
    spine, _ = tower_pose(shot, t)
    neck = np.array(head.to_matrix())
    body = np.array(Euler(spine).to_matrix())
    # Counter the pitch and side lean about each follicle. Preserve the
    # turn about the vertical, so a glance carries the fork with the jaw.
    world = body@neck
    vertical = np.asarray(Euler((.0, .0, spine[2]+head.z)).to_matrix())
    swing = vertical.T@world-np.eye(3)
    for key, rest, span, loose in tips:
        placed = rest+loose*.94*(span@swing)
        chest = placed@neck.T+pivot[:]
        # At the base of the jaw the bundles pass between the facings.
        # At the chest their outer tips start to climb the velvet.
        x, y, z = chest.T
        z -= .008*loose[:, 0]
        y += .026*loose[:, 0]
        width, depth, flute, gap = robe_section(np.minimum(1.6, z)).T
        reach = np.sqrt(np.maximum(0., 1.-(x/width)**2))
        roll = np.clip((abs(x)-gap+.027)/.026, 0., 1.)
        front = .038-(depth*(1.+flute)-.011+.021*roll)*reach-.003
        y -= np.maximum(.0, y-front)*np.minimum(1., loose[:, 0]*2.)
        key.data.foreach_set('co', np.asarray((chest-pivot[:])@neck, np.float32).ravel())


def head_transform(shot, t):
    """Rotate around the joint under the ears. The mesh origin is at eye level."""
    angles, retreat = attitude(shot, t)
    turn = Euler(angles)
    pivot = Vector((0., .029, -.074))
    shift = pivot-turn.to_matrix() @ pivot
    shift.y += retreat
    if shot in (6, 7, 10):
        # Preserve the neck join on the taller body, including its downward look.
        rest = Euler(attitude(shot, 0.)[0])
        shift += Vector((0., -.069, 1.701))-pivot+rest.to_matrix() @ pivot
    return turn, shift


class Face:
    def __init__(self,library,parent,elder=False,close=False,hostile=False):
        from performers import Speaker

        self.head = link('Merlin' if elder else 'Tauron', parent=parent)
        self.portrait = Speaker(self.head, library, 0 if elder else 8)
        self.muscle = self.portrait.muscle
        self.skin = flesh(True) if elder else self.portrait.skin
        if elder:
            self.jaw = self.portrait.bite.jaw
            self.tongue = self.portrait.bite.tongue
        else:
            self.jaw = link('Chin', parent=self.head)
            self.tongue = challenger_teeth(self.head, self.jaw, close, hostile)
        self.beard, self.fall = [], None
        if elder:
            breeze = link('Hair tips', parent=self.head)
            beard, self.fall = hair(self.head, self.portrait.look, breeze)
            self.beard, self.tips = bind_beard(beard, self.muscle)
        self.frown = hostile

    def perform(self, shot, frame):
        t = frame/FPS
        self.head.rotation_euler, self.head.location = head_transform(shot, t)
        o, r, w, s = mouth(shot, frame)
        anger = {5: .33+.53*bell(t, 2.72, .6), 8: .45+.54*bell(t, 3.6, .81),
                 7: .15, 10: .73, 12: .29+.6*bell(t, 1.35, .33)+.23*ramp(t, 1.48, 1.96)}.get(shot, 0.)
        lift = {5: .48*bell(t, .44, .51), 8: .61*bell(t, 1.13, .62),
                7: .29*bell(t, 2.45, .4), 12: .73*bell(t, .63, .4)+.67*ramp(t, 1.44, 1.86)}.get(shot, 0.)
        blink = {5: 1.019, 7: .81, 8: 1.686, 10: 4.975}.get(shot, -2.)
        blink = .80*bell(t, blink, .054)
        alarm = .11*lift
        if self.beard:
            o *= .78
        if self.frown:
            press, arch = challenge(shot, frame)
            self.muscle['arch'].value = arch
            self.muscle['gather'].value = press
            self.muscle['narrow'].value = (.219+.176*press)*(1.-blink)
            anger, lift, alarm = .21+.79*press, .16*arch, 0.
            o, w, s = .84*o, .57*w, .59*s
        if shot == 12:
            alarm = .56*bell(t, .58, .32)+.65*ramp(t, 1.41, 1.72)
            blink = .76*bell(t, 1.19, .071)
            self.tongue.location.z = -.07054+.0054*o-.001*bell(t, 1.3, .17)
            self.tongue.location.y = -.0042-.0011*o
            r += .21*o
            w *= .77
            o *= .95
            anger += .1*o
            s *= .83
        for name, val in zip(('open', 'round', 'wide', 'sneer', 'raise', 'anger', 'blink', 'alarm'),
                             (o, r, w, s, lift, anger, blink, alarm)):
            self.muscle[name].value = val
        self.muscle['seal'].value = 0. if shot == 12 else 1.-ramp(o+.17*w+.15*s, .03, .16)
        if self.beard:
            self.muscle['corners'].value = o
            # Compute from the take for arbitrary frame access, including
            # isolated studies and interrupted renders.
            hang(self.tips, shot, t)
            trail = sum(weight*.78*mouth(shot, max(0, frame-i))[0]
                        for i, weight in enumerate((.11, .24, .28, .2, .11, .06)))
            for key, name in self.beard:
                key.value = trail if name == 'trail' else self.muscle[name].value
            # Keep the chamber articulation in the moving jaw's local space.
            # Here the lower row rotates about the joint behind the cheek.
            self.portrait.bite.move_tongue(o, r, w)
            self.jaw.rotation_euler.x = .196*o
            hinge = Vector((0., .075, -.019))
            self.jaw.location = hinge-self.jaw.rotation_euler.to_matrix() @ hinge
        else:
            self.jaw.location = (0, o*.0067, -o*.01834)
        if self.fall:
            self.fall.pose(shot, frame, head_transform)
        # Hold the eyeline through the small head turn. A single brief glance
        # toward the raised hand precedes the visible spell.
        neutral = attitude(shot, 0.)[0]
        pitch, _, yaw = self.head.rotation_euler
        glance = {5: .016*bell(t, 1.12, .17), 7: -.022*bell(t, 1.77, .17),
                  8: -.025*bell(t, 2.26, .22), 10: -.046*bell(t, .33, .25)}.get(shot, 0.)
        rx = (.045 if shot in (6, 7, 10) else -.042)-.09*alarm-.74*(pitch-neutral[0])
        rz = glance-.78*(yaw-neutral[2])
        if shot == 12:
            rz += .099*bell(t, .94, .2)-.076*bell(t, 1.34, .19)
        self.portrait.pose(rx, rz)
