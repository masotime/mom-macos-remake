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
from scipy.sparse import csr_matrix
from scipy.sparse.csgraph import dijkstra
from mathutils import Euler, Vector
from mathutils.bvhtree import BVHTree

from craft import (link, mesh, subdiv, ellipsoid, strands, surface, shader_node, bsdf,
                   relief, rgb_ramp, variation, mix, grid, cord)
from edit import ramp, bell, FPS
from hairfall import Hair, long_lock
from performance import attitude, challenge, mouth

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


def sculpt(library, root, elder, hostile, *, portrait=None):
    v, faces, edges = template(library, BASE_HEAD)
    if len(v) != 3242:
        raise ValueError("Expected the animation head from Human Base Meshes v1.4.1")
    v = v*900+[0., 103.843, -279.034]
    x, y, z = v.T.copy()
    a, sign = np.abs(x), np.sign(x)
    front = unit((36-y)/34)
    lip = gauss(a, 0, 23)*gauss(z, -72, 15)*unit((-y-8)/9)
    side = gauss(a, 24, 12)*gauss(z, -72, 15)*front
    eye = gauss(a, 32, 18)*gauss(z, -1, 9)*front
    # Weathered cheekbones, temples, orbital arch, cleft chin and hooked nose.
    cheek = gauss(a, 46, 20)*gauss(z, -23, 14)*front
    hollow = gauss(a, 41, 12)*gauss(z, -58, 18)*front
    breast = gauss(a, 14, 17)*gauss(z, 12, 10)*front
    brow = gauss(a, 32, 27)*gauss(z, 16, 12)*front
    ridge = gauss(a, 0, 10)*gauss(z, -19, 23)*front
    jaw = unit((-z-48)/43)*unit((z+175)/48)*unit((57-y)/36)
    chin = gauss(a, 4, 29)*gauss(z, -106, 14)*front
    nasolabial = gauss(a, 20-(z+47)*.275, 3.8)*gauss(z, -57, 19)*front
    frown = gauss(a, 4.9+(.36 if elder else .18)*(z-18), 2.9)*gauss(z, 25, 9)*front
    folds = gauss(a, 29, 17)*gauss(z, -11-(a-29)*.14, 2.7)*front
    v[:, 0] += x*((.075 if elder else .19)*jaw+.054*lip+.062*side+.032*cheek)
    v[:, 1] += -4.2*cheek+5.7*hollow-4.4*breast-3.1*brow-5*ridge-6.7*chin
    v[:, 1] += 3.8*nasolabial+3.8*frown+1.7*folds+2.2*gauss(a, 0, 3)*chin
    v[:, 2] += 1.5*cheek-1.7*jaw-(2.2 if elder else 4.)*breast-1.7*side
    # Small left-right differences are especially visible in the scream.
    v[:, 2] += sign*(.88*brow+.57*side)
    v[:, 1] += 2.2*lip
    if elder:
        v[:, 1] += 4.3*hollow-2.8*cheek+1.9*nasolabial+1.4*folds-2.*ridge
        v[:, 2] -= 6.0*ridge+4*side+1.6*cheek
    else:
        v[:, 0] += sign*3*gauss(a, 36, 15)*chin
        v[:, 2] -= 1.3*brow
        # The template extends into a pair of shoulders. Fit the neck
        # inside the fixed stand collar below the jaw.
        neck = unit((-z-112)/63)
        v[:, 0] *= 1.-.62*neck
        v[:, 1] -= (v[:, 1]-40)*.56*neck
    # Subtle hollows above the orbital ridge and a heavier upper lid.
    v[:, 2] += (1.4-2.7*unit((z+2)/3))*eye
    flush = unit(lip*.98+.42*cheek+.34*ridge+.42*gauss(z, -42, 10)*front+.22*eye)
    stubble = unit((.47*jaw+.22*gauss(z, -59, 24)*front)*(1-unit(lip*1.7))
                   +.24*hollow+.56*eye+.44*folds+.33*frown+.27*nasolabial)
    if hostile:
        stubble = unit(stubble+.42*eye+.36*frown)
    if elder and portrait is None:
        # From the balcony the bridge and beard read in profile.
        v[:, 0] *= 1.+.043*jaw+.051*cheek
        v[:, 1] += 3.4*folds+3.83*nasolabial-5.33*cheek-2.29*ridge-2.4*brow
        v[:, 2] -= 1.69*gauss(a, 9., 12.)*gauss(z, -31., 15.)*front
        stubble[:] = unit(stubble+.28*frown+.164*eye+.16*folds)
    if portrait:
        # Fit individual bone structure before binding expressions, hair
        # roots and lip weights to this particular face.
        mat = portrait(v, np.column_stack((x, y, z)), flush, stubble)
    else:
        mat = flesh(elder)
    head = subdiv(mesh('Countenance', v*.001, faces, mat, root), 3)
    vertices_to_scalars(head, 'flush', flush)
    vertices_to_scalars(head, 'stubble', stubble)

    # Across the opening of the mouth nearest neighbours in space can be on
    # opposite lips. Use distances along skin from the opposing vermilion edges.
    length = np.linalg.norm(v[edges[:, 0]]-v[edges[:, 1]], axis=1)
    net = csr_matrix((length, (edges[:, 0], edges[:, 1])), shape=(len(v),)*2)
    top, bottom = dijkstra(net, directed=False, indices=[3101, 3083])
    low = unit(.5+(top-bottom)/24)
    low = low*unit((z+102)/12) + (1-unit((z+102)/12))*unit((-z-53)/43)
    low *= unit((z+201)/72)*unit((74-y)/65)*unit((-z-52)/18)
    upper = unit(.5+(bottom-top)/20)*gauss(z, -71, 12)*gauss(a, 0, 23)*front
    # A small tilt for rounded lips, a separate lift of the upper lip when angry.
    drivers = {}
    head.shape_key_add(name='Rest')
    def shape(name, dx=0., dy=0., dz=0.):
        moved = v.copy()
        moved[:, 0] += dx
        moved[:, 1] += dy
        moved[:, 2] += dz
        drivers[name] = expression(head, name, moved*.001)

    if elder:
        # Open on an arc about the jaw hinge. The lower lip follows the
        # jaw while the corner of the mouth stays attached to the cheek.
        angle = .196
        retreat = (y-75)*(cos(angle)-1)-(z+19)*sin(angle)
        drop = (y-75)*sin(angle)+(z+19)*(cos(angle)-1)
        shape('open', -x*.079*lip, (.54*retreat+2.)*low-1.7*upper, drop*low+2.9*upper)
    else:
        shape('open', -x*.095*lip, (7.-.05*y)*low-1.7*upper, -(22.-.075*y)*low+3.2*upper)
    # The subdivided rest pose parts the lips slightly. Bring the two
    # inner rims together on bilabials, tapering to zero at the corners.
    seam = gauss(z, -72.6, 6.9)*gauss(a, 0, 16.)*unit((-y-15)/5)
    shape('seal', 0., -.46*seam, 1.21*seam*(2*low-1))
    shape('round', -x*(.27*lip+.21*side), -5.4*lip, -1*upper)
    shape('wide', sign*(2*lip+3.3*side), 2.1*side, 2.6*upper+2.4*side)
    shape('sneer', sign*1.2*side, -2.3*cheek, 4.4*upper+2.1*cheek+3.1*side*unit(x/12))
    shape('raise', 0., 1.3*breast, 6.6*brow+3.7*breast+2.1*eye)
    shape('anger', 0., -1.9*brow, -3.6*breast-1.6*brow+1.5*cheek)
    # Use one arc per eye, leaving both lacrimal corners in place.
    span = unit(1-((a-32)/14.9)**2)*unit((3-y)/8)
    middle = -1.5+(a-32)*.095
    top_lid = unit((z-middle+1)/2)
    margin = span*gauss(z, middle, 8.9)
    shape('blink', 0., -2.17*margin, (-10.2*top_lid+3.55*(1-top_lid))*margin)
    shape('alarm', 0., .35*margin, (top_lid*3.5-1.16*(1-top_lid))*margin)
    if hostile:
        inside = gauss(a, 16., 19.)*gauss(z, 13., 11.)*front
        shape('gather', -sign*2.12*inside, -2.2*inside+1.8*frown, -2.6*inside)
        # The lower lid rises into a squint while the inner top corner
        # bears down on the eye. Keep both corners attached to the face.
        shape('narrow', 0., -1.63*margin,
              (2.84-8.38*top_lid+.102*(a-32))*margin)
    # Y at the camera-facing skin, used only while placing strand roots.
    skin = BVHTree.FromPolygons(v, faces)
    def look(x, z):
        pos = skin.ray_cast((x, -140, z), (0, 1, 0))[0]
        return 0 if pos is None else pos.y
    return drivers, mat, look


def irises(root, elder, close, hostile, *, green=False):
    from craft import emitter
    eye_white = surface('Ivory', (.242, .198, .155), .19)
    glint = emitter('Sky catchlight', (.92, .96, 1.), 2.8)
    iris = surface('Iris', (.08, .14, .057), .23)
    pigment = shader_node(iris, 'Attribute', attribute_name='pigment')
    bsdf(iris, 'Base Color', pigment.outputs['Color'])
    # Soften the broad reflection from the fire in the extreme close-up.
    if close:
        bsdf(eye_white, 'Base Color', (.186, .149, .12, 1.))
        bsdf(eye_white, 'Specular IOR Level', .23)
        bsdf(eye_white, 'Roughness', .28)
        bsdf(iris, 'Specular IOR Level', .17)
        bsdf(iris, 'Roughness', .29)
    controls = []
    if hostile:
        bsdf(eye_white, 'Base Color', (.124, .099, .083, 1.))
        bsdf(eye_white, 'Roughness', .37)
        bsdf(iris, 'Specular IOR Level', .13)
    rng = Random(831)
    for side in (-1, 1):
        ob = link('Gaze', pos=(side*.03229, .00018, -.00072), parent=root)
        controls.append(ob)
        ellipsoid('Sclera', (0, 0, 0), (.01228,)*3, eye_white, ob, n=56)
        vs, colors = [], []
        base = (.064, .129, .2) if elder else (.065, .083, .018)
        if green:
            base = (.035, .137, .041)
        radii = [0., .00227, .00236, .003, .0041, .005, .00545, .00586, .0062]
        ring = [0., 0., 1.32, .96, 1.16, .98, .59, .16, .06]
        fib = [rng.uniform(.28, 1.4) for i in range(144)]
        for r, k in zip(radii, ring):
            for i, f in enumerate(fib):
                t = tau*i/len(fib)
                vs.append((r*cos(t), -.0133+56*r*r, r*sin(t)))
                colors.append([*(.0017+c*k*f*rng.uniform(.66, 1.19) for c in base), 1])
        cornea = grid('Radial filaments', vs, len(fib), iris, ob, closed=True, reverse=True)
        data = cornea.data.color_attributes.new(name='pigment', type='FLOAT_COLOR', domain='POINT')
        data.data.foreach_set('color', np.array(colors, dtype=np.float32).ravel())
        light = ellipsoid('Reflection', (-.0024, -.01294, .002), (.00062, .00022, .00044),
                          glint, ob, n=12)
        if close:
            light.scale = (.77, .84, .86)
        if hostile:
            light.scale = (.92, .88, 1.04)
            light.location = (-.00181, -.01336, -.00152)
    return controls


def teeth(root, jaw, close, hostile):
    enamel = surface('Enamel', (.46, .375, .28), .32)
    gums = surface('Gums', (.115, .017, .016), .38)
    dark = surface('Inside mouth', (.009, .001, .0008), .82)
    throat = ellipsoid('Throat', (0, -.004, -.077), (.021, .006, .023), dark, root)
    tongue = ellipsoid('Tongue', (0, -.0122, -.083), (.014, .0079, .0036), gums, jaw, n=24)
    if close:
        # Keep the inside of the open mouth in shadow during the second flash.
        rnd = Random(3302)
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
        # Leave the two low-angle speaking shots in silhouette inside
        # the mouth. The close-up has its own lit teeth and gums.
        return tongue
    for p, bottom in ((root, False), (jaw, True)):
        for j in range(8):
            t = (j-3.5)*.284
            x = .026*sin(t)
            y = -.0228+.031*(1-cos(t)) + (.0009 if bottom else 0.)
            z = -.0811 if bottom else -.0673
            w = .00398 if abs(t) < .35 else .00355
            dz = .0055 if bottom else .0068
            tooth = ellipsoid('Tooth', (x, y, z), (w, .0029, dz),
                              enamel, p, n=16, rot=(0, 0, t))
            # Rounded corners, broad contact surfaces.
            for v in tooth.data.vertices:
                for i, r in enumerate((w, .0029, dz)):
                    v.co[i] = math.copysign(r*(abs(v.co[i])/r)**.57, v.co[i])
            if close:
                # Shorter lateral incisors and an uneven edge at this distance.
                factor = .954 if abs(x) < .007 else .85 if abs(x) < .015 else 1.
                tooth.scale.z = factor*rnd.uniform(.94, 1.06)
                tooth.scale.x = rnd.uniform(.91, 1.)
                tooth.rotation_euler.y = rnd.uniform(-.079, .087)
                tooth.location.y += rnd.uniform(.00023, .00065)
                tooth.location.z += (.00115 if bottom else -.00034)+rnd.uniform(-.00023, .00023)
    return tongue


class Locks:
    """Comb a guide into tapered groups with a few finer flyaway hairs."""
    def __init__(self, elder, seed):
        self.fall = Hair() if elder else None
        self.guides = {}
        self.rng = Random(seed)
        if elder:
            shades = [(.24, .217, .202), (.501, .46, .452), (.692, .657, .614),
                      (.817, .807, .795), (.951, .92, .851)]
        else:
            shades = [(.009, .003, .002), (.02, .007, .0035), (.041, .014, .006),
                      (.097, .035, .014), (.13, .062, .019)]
        self.shades = [surface('Pewter' if elder else 'Sable', c, .63, .03, sheen=.035)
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


def hair(root, elder, look, jaw, lips, brows, breeze):
    groom = Locks(elder, 401 if elder else 5)
    g, rnd = groom.guide, groom.rng
    beard = link('Beard', parent=root) if elder else None
    def depth(x, z):
        return float(look(x, z))

    ellipsoid('Hair cap', (0, .065, .058), (.073, .073, .064), groom.shades[0], root)
    ellipsoid('Nape', (0, .097, .012), (.075, .081, .105), groom.shades[0], root)
    # Centre forelock conceals the scalp at steep angles.
    for j in range(18):
        f = j/17
        x = (16 if elder else 24)*(f-.48)
        y = -18.2+2*f
        z = (53+abs(x)*1.026 if elder else 57)+rnd.uniform(-4, 3)
        if elder:
            y = depth(x, z)-1.4
        g(root, [(x+10, .5, z+29, 1.), (x+4, y-3, z+20, 1.14),
                 (x-2, y-4, z+12, .97), (x, y-7, z+1, .65),
                 (x+3, y-5, z-rnd.uniform(6, 14), .017)], 2.53, density=12)
    for sign in (-1, 1):
        # A swept brow. The roots sit below the long covering fibres.
        for i in range(126):
            f = i/126
            x = (9+f*47+rnd.uniform(-1, 1))*sign
            z = ((11 if elder else 7)+12*f+2*sin(pi*f)+rnd.uniform(-2.6, 3.35)+sign*.8)
            y = depth(x, z)-3.3
            h = rnd.uniform(1, 5)
            length = rnd.uniform(6, 15)
            x2 = sign*min(62, abs(x)+length)
            y2 = depth(x2, z+h-1)-1
            g(brows, [(x, y, z, .85), (x+3*sign, y-3, z+h*.75, 1.1),
                      (.42*x+.58*x2, (.6*y2+.4*y)-3.5, z+h, .88),
                      (x2, y2, z+h-3, .02)], rnd.uniform(.53, 1.)*(1.32 if elder else 1),
              density=3, width=.85, wisp=.51)
        # The short, combed locks close the part down to the scalp.
        if elder:
            bridge = Locks(True, 343+sign)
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
            z = (48+28*sin(1.065*pi*f) if elder else 53+10*sin(pi*f)-18*f**4) + h
            y = depth(x, z)
            path = [(x, y+6, z-1, .69), (x+sign*8, y-9, z+12, 1.1),
                    (x*.94+sign*14, y+4, z+34, 1.3),
                    (x*.80+sign*20, 40, z+55, 1.18),
                    (x*.65+sign*22, 99, z+33, 1.), (x*.72+sign*26, 145, 16, .4)]
            g(root, path, rnd.uniform(4.6, 8.2), density=14, wave=.6, width=1.3, wisp=.32)
            if not elder:
                # A few locks hanging from the hairline under the hood.
                g(root, [(x, y-2, z+6), (x+sign*1, y-5, z+1),
                         (x+sign*3, y-4, z-2), (x+sign*1, y-4, z-rnd.uniform(4, 13))],
                  1.62, density=8, width=.86)
        for i in range(34):
            f = i/33
            y = 9+f*119
            x = 69+9*sin(f*pi)+rnd.uniform(-3, 5)
            if elder:
                k = rnd.uniform(-19, 18)
                g(breeze, long_lock(sign, f, x, y, k), rnd.uniform(8., 12.5),
                  density=29, width=2.1, wave=.8, wisp=.35, fall=True)
            else:
                g(root, [(sign*(x-12), y, 41), (sign*(x+3), y-7, 20),
                         (sign*(x+3), y+9, -13), (sign*(x-5), y, -76)],
                  6.1, density=5, width=1.1)
        # Moustache hairs arc to either side, clear of the speaking lips.
        for i in range(36):
            f = i/35.
            x = sign*(.3+f*18)
            z = -54.5-5*f+rnd.uniform(-3.8, 1.)
            y = min(-24., depth(x, z)-2.1)
            if elder:
                path = [(x, y, z, .67), (x+3*sign, -34, z-6, 1),
                        (16*sign, -35, -62-6*f, 1.25), (32*sign, -29+6*f, -68-11*f, 1.14),
                        (41*sign, -28+9*f, -97-5*f, .95),
                        ((34+12*f)*sign, -36, -127-30*f, .04)]
            else:
                path = [(x, y+.6, z-2., .74), (x+3*sign, y-5, z-6, 1.),
                        (sign*(10+9*f), -34+5*f, -62-4*f, .9),
                        (sign*22, -30, -62-6*f, .92), (sign*32, -22, -69-11*f, .75),
                        (sign*(36+6*f), -17, -65-19*f, .04)]
            g(beard if elder else lips, path, rnd.uniform(1.7, 2.7) if elder else rnd.uniform(.76, 1.36),
              width=1.28, density=14, wisp=.44, wave=.95)
        # The beard moves with the chin. Keep the silhouette forked below
        # the central lock and break up the outer contour with stray hairs.
        for i in range(65):
            f = i/64.
            x = (.24+f*56)*sign
            z = -89-12*sin(f*pi)+38*f**3+rnd.uniform(-4, 3)
            if not elder and .215 < f < .58:
                z -= 11
            y = depth(x, z)
            if elder:
                k = rnd.uniform(-16, 16)+f*37
                path = [(x, y+3, z+4, .65), (x*1.15, y-10, z-4, 1.1),
                        (x*.98, y-21, z-25, 1.35),
                        (x*.937+5, y-38, -132+f*17, 1.22),
                        (x*.945, y-55, -163+k, 1.08),
                        (x*.721-4, y-58, -192+k, .8),
                        (x*.392, y-61, -213+k, .58),
                        (x*.27+4*sign, y-63, -226+k, .01)]
                g(beard, path, rnd.uniform(3.6, 6.9), density=17, width=1.6, wave=1.38)
            else:
                h = rnd.uniform(-5, 5)
                length = (29+24*bell(f, .07, .18)+21*bell(f, .67, .12))
                y = min(y, -19+f*f*28)
                path = [(x, y, z+3, .53), (x*.93, y-7, z-4, 1.05),
                        (x*.88, y-5, z-14, 1.2), (x*.7, y+3, z-length*.66, 1.17),
                        (x*.55+4*sign, y-5, z-length+h, .1)]
                g(jaw, path, rnd.uniform(2.4, 3.35), density=13, wave=.9, width=1.15)
        for i in range(26):
            f = i/25
            x = (39+20*f)*sign
            z = -73+31*f+rnd.uniform(-9, 8)
            y = depth(x, z)
            g(beard if elder else root, [(x, y+2, z+3, .49), (x, y-5, z-3, 1.),
                     (x, y-3, z-23, 1.2), (x*.86, y-9, z-46, 1.2),
                     (x*.65, y-6, z-(105 if elder else 66), .07)],
              rnd.uniform(4.6, 7.3), density=10, width=1.5)
        if elder:
            # Bridge the lip, jawline and temples with overlapping locks.
            # Their roots are spread over the cheek rather than suspended
            # along a single movable seam at the bottom of the chin.
            for i in range(78):
                u = i/77
                x = sign*(24+36*u)
                z = -69+30*u+rnd.uniform(-19, 1)
                y = depth(x, z)
                offset = rnd.uniform(-19, 19)
                g(beard, [(x, y+1, z, .48), (x+2*sign, y-5, z-4, 1.1),
                          (x+4*sign, y-12, z-22, 1.24), (x, y-14, z-43, 1.11),
                          (.94*x, -39+u*35, -143+u*26, 1.16),
                          (.81*x, -44+u*38, -186+u*32+offset, .96),
                          (.51*x, -61+u*42, -209+u*38+offset, .03)],
                  rnd.uniform(3.5, 6.), density=12, width=1.53, wave=1.47)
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
    deltas = {k: coords(muscles[k])-surface for k in ('open', 'wide', 'round', 'sneer', 'seal')}
    poses = []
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
        for name, offsets in deltas.items():
            anchors = np.sum(weight[:, :, None]*offsets[index], axis=1)
            motion = np.repeat(anchors, sizes, axis=0)
            if name == 'open':
                # A small sweep out from the throat follows the chin.
                sweep = motion*loose
                sweep[:, 1] += .54*sweep[:, 2]
                poses.append((expression(lock, 'Trailing ends', rest+.66*sweep), 'trail'))
            poses.append((expression(lock, name, rest+motion*(1.-.87*loose)), name))
    return poses



def age_lines(head, elder, look, brows):
    """Furrows over the bridge, fine lid margins and short crow's feet."""
    pin = surface('Soft creases', (.262, .119, .067) if elder else (.143, .045, .022), .71)
    for sign in (-1, 1):
        for j in range(5 if elder else 3):
            path = []
            for i in range(13):
                t = i/12
                x = (43.1+13*t+.9*j)*sign
                z = -.9-j*.68+(1.8-j*2.38)*t+sin(pi*t)*.94
                path.append((x*.001, .001*(look(x, z)-.54), z*.001, .1+.85*sin(t*pi)))
            cord('Crow’s feet', path, .00021 if elder else .000155, pin, head)
        for j in range(2):
            path = []
            for i in range(13):
                t = i/12
                x = sign*(4.21+4.8*t+1.3*j+1.6*t*t)
                z = 12+18*t+j*5
                path.append((x*.001, (look(x, z)-.7)*.001, z*.001, sin(pi*t)))
            cord('Bridge furrow', path, .000155, pin, head)
    for j in range(5 if elder else 2):
        path = []
        for i in range(39):
            t = i/38
            x = (t-.5)*(54+4*j)
            z = 31+4.8*j+2.2*cos(x*.13)+.6*cos(x*.31)+.5*sin(.7*x)
            path.append((x*.001, (look(x, z)-.3)*.001, z*.001, sin(pi*t)))
        cord('Forehead', path, .00023 if elder else .000142, pin, head)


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


def knit(brows):
    """Pull the roots together at the bridge while the outer hair lifts."""
    drivers = []
    for ob in brows.children:
        ob.shape_key_add(name='Rest')
        press = ob.shape_key_add(name='Draw together', from_mix=False)
        arch = ob.shape_key_add(name='Outer arch', from_mix=False)
        for p, q in zip(press.data, arch.data):
            x = abs(p.co.x)*1000
            inside = 1.-ramp(x, 12., 51.)
            p.co.x -= math.copysign(.0037*inside, p.co.x)
            p.co.z -= .00084+.0032*inside
            p.co.y -= .0018*inside
            q.co.z += .0086*bell(x, 44., 18.)
        drivers.append((press, arch))
    return drivers


class Face:
    def __init__(self, library, parent, elder=False, close=False, hostile=False):
        self.head = link('Merlin' if elder else 'The challenger', parent=parent)
        self.muscle, self.skin, look = sculpt(library, self.head, elder, hostile)
        self.jaw = link('Chin', parent=self.head)
        self.lips = link('Philtrum', parent=self.head)
        self.brows = link('Forehead', parent=self.head)
        breeze = link('Hair tips', parent=self.head)
        self.gaze = irises(self.head, elder, close, hostile, green=elder)
        self.tongue = teeth(self.head, self.jaw, close, hostile)
        age_lines(self.head, elder, look, self.brows)
        beard, self.fall = hair(self.head, elder, look, self.jaw, self.lips, self.brows, breeze)
        self.beard = bind_beard(beard, self.muscle) if elder else []
        self.frown = knit(self.brows) if hostile else []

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
            for inner, outer in self.frown:
                inner.value, outer.value = press, arch
            self.muscle['gather'].value = press
            self.muscle['narrow'].value = (.219+.176*press)*(1.-blink)
            anger, lift, alarm = .21+.79*press, .16*arch, 0.
            o, w, s = .84*o, .57*w, .59*s
        if shot == 12:
            alarm = .56*bell(t, .58, .32)+.65*ramp(t, 1.41, 1.72)
            blink = .76*bell(t, 1.19, .071)
            self.tongue.location.z = -.083+.0084*o-.001*bell(t, 1.3, .17)
            self.tongue.location.y = -.0124-.00117*o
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
            # Compute from the take for arbitrary frame access, including
            # isolated studies and interrupted renders.
            trail = sum(weight*.78*mouth(shot, max(0, frame-i))[0]
                        for i, weight in enumerate((.11, .24, .28, .2, .11, .06)))
            for key, name in self.beard:
                key.value = trail if name == 'trail' else self.muscle[name].value
            self.jaw.rotation_euler.x = .196*o
            hinge = Vector((0., .075, -.019))
            self.jaw.location = hinge-self.jaw.rotation_euler.to_matrix() @ hinge
        else:
            self.jaw.location = (0, o*.006, -o*.0205)
        self.lips.location = (0, -.0034*r, .0028*o+.0022*s)
        self.brows.location = (0, -.0018*anger, .006*lift-.0022*anger)
        if self.fall:
            self.fall.pose(shot, frame, head_transform)
        # Hold the eyeline through the small head turn. A single brief glance
        # toward the raised hand precedes the visible spell.
        neutral = attitude(shot, 0.)[0]
        pitch, _, yaw = self.head.rotation_euler
        glance = {5: .016*bell(t, 1.12, .17), 7: -.022*bell(t, 1.77, .17),
                  8: -.025*bell(t, 2.26, .22), 10: -.046*bell(t, .33, .25)}.get(shot, 0.)
        for ob in self.gaze:
            ob.rotation_euler.x = (.045 if shot in (6, 7, 10) else -.042)-.09*alarm-.74*(pitch-neutral[0])
            ob.rotation_euler.z = glance-.78*(yaw-neutral[2])
            if shot == 12:
                ob.rotation_euler.z += .099*bell(t, .94, .2)-.076*bell(t, 1.34, .19)
