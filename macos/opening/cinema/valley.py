"""Layered mountain ridges and fractured ground in the storm valley."""
import numpy as np

from craft import grid, link, mesh, surface, bsdf, relief, variation, rgb_ramp, shader_node, paint, mix


def noise(x, y, seed=393):
    """Deterministic, smooth, signed two-dimensional value noise."""
    lut = np.random.default_rng(seed).uniform(-1., 1., (256, 256))
    i, j = np.floor(x).astype(np.int32), np.floor(y).astype(np.int32)
    u, v = x-i, y-j
    u, v = u*u*(3-2*u), v*v*(3-2*v)
    def row(r):
        return (1-u)*lut[r % 256, i % 256]+u*lut[r % 256, (i+1) % 256]
    return (1-v)*row(j)+v*row(j+1)


def crags(x, y, seed, octaves=7):
    """Ridges displaced along faults. Compress the finer bands near the valleys."""
    n = 0.
    a = 1.
    x = x+.48*noise(x*1.09, y*1.26, seed+1)
    y = y+.41*noise(y*1.61, x*2.41, seed+2)
    for i in range(octaves):
        v = noise(x, y, seed+3+i)
        r = (.84-np.abs(v))**2
        n += (r-.24)*a
        a = a*(.36+.48*r)
        x, y = 1.73*x+.984*y+2.45, -.984*x+1.73*y-1.87
    return n


def mountains(cam, skyline, depth=120., seed=1, scale=1.):
    """Sculpt successive folds of mountains behind a given camera position.

    The horizon guide is specified as screen-space (u, v) samples at the start
    of the shot. The terrain stays in world space as the camera moves.
    """
    anchor = link('Far pass', pos=cam.location, rot=cam.rotation_euler)
    w, h = 451, 78
    cols = np.linspace(-.31, 1.31, w)
    x, y = np.meshgrid(cols, np.linspace(-1., 1., h))
    u, v = np.array(skyline).T
    base = np.interp(cols, u, v)
    for i, mist in enumerate(((.079, .073, .076), (.043, .046, .057), (.014, .019, .027))):
        d = depth*(1.6-.43*i)
        width = 36*d/cam.data.lens
        z = -d*(1+.143*y)
        slope = np.abs(y+.135*np.cos(x*13.+i))**1.34
        rough = crags(6.67*x, y*.865, seed+121*i)
        top = base+(.062*i-.03)*scale+.059*np.cos(18*x+i*1.8)*scale
        height = (.5-top+(.093*rough-.106*slope)*scale)-.205*np.maximum(0., -y-.5)
        vs = np.stack(((x-.5)*width, height*width*9/16, z), axis=-1)
        granite = surface('Haze', (.103, .109, .087), .94)
        # A raking moon only catches the upper facets of distant crags.
        normal = shader_node(granite, 'NewGeometry').outputs['Normal']
        facing = shader_node(granite, 'VectorMath', operation='DOT_PRODUCT')
        paint(granite, facing.inputs[0], normal)
        paint(granite, facing.inputs[1], (-.685, .31, .66))
        rim = rgb_ramp(granite, facing.outputs['Value'], [
            (.15, (.0, .0, .0)), (.63, (.021, .024, .033)), (.97, (.074, .077, .073))])
        bsdf(granite, 'Emission Color', mix(granite, mist, rim, .74, 'ADD'))
        bsdf(granite, 'Emission Strength', .65)
        veins = variation(granite, .58, detail=6)
        bsdf(granite, 'Base Color', rgb_ramp(granite, veins, [
            (.24, (.018, .021, .015)), (.57, (.122, .128, .083)), (.79, (.361, .34, .267))]))
        relief(granite, veins, .58, .62)
        grid('Sawtooth ridge', vs.reshape((-1, 3)).tolist(), w, granite, anchor)


def terrain(x, y):
    """Sloping track from the gatehouse down a series of rock shelves."""
    along = np.maximum(0., -y-3.25)
    road = np.minimum(1., np.abs(x-.113*along*np.sin(.142*along))/3.4)
    rough = crags(x*.16, y*.182, 525)
    terrace = y+noise(.12*x, .087*y, 196)*1.62
    drop = along*.385 + np.maximum(0., np.abs(x)-20)*.49
    shelves = (.51*np.sin(.99*terrace)+.13*np.sin(2.48*terrace))*road
    return -.16-drop+(shelves+rough*(1.1+road*.814))*(.48+.52*road)


def escarpment(length=120., width=124.):
    cols = 496
    x, y = np.meshgrid(np.linspace(-width/2, width/2, cols),
                       np.linspace(-length+25., 25., round(cols*length/width)))
    height = terrain(x, y)
    verts = np.stack([x, y, height], axis=-1)
    slate = surface('Weathered escarpment', (.125, .124, .105), .822)
    coord = shader_node(slate, 'TexCoord').outputs['Object']
    bed = shader_node(slate, 'VectorMath', operation='MULTIPLY')
    paint(slate, bed.inputs[0], coord)
    paint(slate, bed.inputs[1], (.679, .79, 2.366))
    fault = variation(slate, .69, 7, bed.outputs[0], distortion=.72, rough=.665)
    shale = rgb_ramp(slate, fault, [(.26, (.03, .024, .019)), (.40, (.069, .057, .049)),
                     (.479, (.116, .108, .117)), (.57, (.283, .269, .221)),
                     (.599, (.159, .14, .138)), (.63, (.237, .214, .181)),
                     (.77, (.387, .357, .294))])
    slope = shader_node(slate, 'SeparateXYZ')
    paint(slate, slope.inputs[0], shader_node(slate, 'NewGeometry').outputs['Normal'])
    humid = variation(slate, .397, detail=6, distortion=.816)
    moss = rgb_ramp(slate, humid, [(.25, (.033, .031, .016)), (.36, (.078, .076, .034)),
                    (.56, (.135, .154, .062)), (.658, (.289, .227, .097)),
                    (.825, (.419, .39, .235))])
    cover = rgb_ramp(slate, slope.outputs[2], [(.575, (0.,)*3), (.915, (.84,)*3)])
    bsdf(slate, 'Base Color', mix(slate, shale, moss, cover))
    exposed = relief(slate, fault, .242, .81)
    breakup = variation(slate, 4.03, detail=8)
    relief(slate, breakup, .069, .72, exposed)
    grid('Volcanic plug', verts.reshape((-1, 3)).tolist(), cols, slate)
    rubble(slate)
    brush()


def scatter(n, rng):
    """Scatter in clusters, with the gatehouse track kept clear."""
    cx, cy = rng.uniform(-39., 30., n//13), rng.uniform(-52., 1., n//13)
    j = rng.integers(0, len(cx), n)
    x, y = cx[j]+rng.normal(size=n)*1.448, cy[j]+rng.normal(size=n)
    z = terrain(x, y)
    track = x-.113*y*np.sin(.142*y)
    weight = np.clip((abs(track)-1.35)*.55, .0, 1.)
    visible = (weight > .1) & ((y < -3.22) | (abs(x) > 23.))
    return np.stack((x, y, z, weight), axis=-1)[visible]


def rubble(slate):
    """Clusters of strata, split angular boulders and smaller scree."""
    from math import cos, sin, tau
    rng = np.random.default_rng(574)
    verts, faces = [], []
    for x, y, z, presence in scatter(3627, rng):
        scale = (.033+rng.random()**5*1.253)*presence
        size = scale*rng.uniform(.44, .95)
        tall = scale*rng.uniform(.21, .91)
        sides = int(rng.integers(5, 9))
        bearing = rng.normal()*.47
        slip = rng.uniform(-.32, .36)
        start = len(verts)
        for s in range(sides):
            a = (s+rng.uniform(-.28, .26))*tau/sides
            r = rng.uniform(.79, 1.23)
            i, j = cos(a)*scale*r, sin(a)*size*r
            u, v = i*cos(bearing)-j*sin(bearing), i*sin(bearing)+j*cos(bearing)
            t = z+u*slip+v*.326
            verts.extend(((x+u, y+v, t-tall*1.73),
                          (x+u*1.06, y+v, t+rng.uniform(.29, .68)*tall),
                          (x+u*.767, y+v*.801, t+rng.uniform(.72, 1.)*tall)))
        faces.append(tuple(start+3*k+2 for k in range(sides)))
        for s in range(sides):
            a, b = start+3*s, start+3*((s+1) % sides)
            faces.extend(((a, b, b+1, a+1), (a+1, b+1, b+2, a+2)))
    mesh('Scree', verts, faces, slate, smooth=False)


def brush():
    """Thorns and wind-flattened tussocks in the lee of the rocks."""
    from math import cos, sin, tau
    rng = np.random.default_rng(1432)
    for i, colour in enumerate(((.047, .053, .012), (.212, .166, .056), (.275, .156, .041))):
        m = surface('Broom', colour, .816)
        verts, faces = [], []
        for x, y, z, presence in scatter((3454, 2818, 1829)[i], rng):
            r = presence*rng.uniform(.063, .309)
            for j in range(16):
                a = rng.random()*tau
                h = r*rng.uniform(.47, 1.43)
                dx, dy = cos(a), sin(a)
                u, v = x+dx*.57*r, y+dy*.52*r
                b = len(verts)
                verts.extend(((u+dy*.12*r, v-dx*.12*r, z-r*.31),
                              (u-dy*.12*r, v+dx*.12*r, z-r*.31),
                              (u+h*(dx+.57), v+dy*h, z+h)))
                faces.append((b, b+1, b+2))
        mesh('Briar', verts, faces, m, smooth=False)


def rowan(xyz, height, gold=False, seed=51):
    """A crooked, wind-bent tree on a foreground shoulder of the pass."""
    from math import cos, sin, tau
    from mathutils import Vector
    from random import Random
    from craft import strands

    rng = Random(seed)
    root = link('Rowan', pos=xyz)
    root.scale = (height,)*3
    paths = []
    verts = [[] for _ in range(3)]
    twig = surface('Fissured bark', (.071, .055, .04), .91, grain=22, depth=.007)
    hues = ((.251, .063, .003), (.386, .113, .006), (.593, .224, .008)) if gold else (
        (.041, .036, .023), (.082, .055, .025), (.134, .098, .056))
    foliage = [surface('Autumn', c, .787, glow=.063) for c in hues]

    def branch(start, direction, thick, level):
        path = [(*start, thick)]
        for k in range(5):
            u = k*.25
            p = start+u*direction
            if k:
                p.x += .032*u*u+direction.length*rng.uniform(-.046, .046)
                p.y += direction.length*rng.uniform(-.07, .07)
                path.append((*p, thick*(1-.917*u)))
            if k < 2:
                continue
            if level:
                for _ in range(rng.randint(1, 3)):
                    a = rng.random()*tau
                    aim = Vector((cos(a), sin(a), rng.uniform(-.32, 1.36)))
                    aim = aim.lerp(direction.normalized(), .31 if level < 3 else .146)
                    length = (.0, .082, .165, .332)[level]*rng.uniform(.66, 1.27)
                    branch(p.copy(), aim.normalized()*length, thick*.372, level-1)
            elif rng.random() > .25:
                colour = rng.randrange(3)
                for _ in range(rng.randint(7, 18)):
                    d = Vector((rng.uniform(-.035, .035), rng.uniform(-.043, .043),
                                rng.uniform(-.029, .031)))
                    a = rng.random()*tau
                    b = Vector((cos(a), sin(a), .44))*rng.uniform(.006, .022)
                    c = Vector((b.y, -b.x, rng.uniform(-.011, .009)))*.61
                    tip = p+d
                    verts[colour].extend([(tip-b)[:], (tip+c)[:], (tip+b)[:], (tip-c)[:]])
        paths.append(path)

    branch(Vector((0., 0., -.063)), Vector((-.05, .013, .706)), 1., 3)
    strands('Trunk and twigs', paths, .026, twig, root, res=2, sides=1)
    for v, mat in zip(verts, foliage):
        faces = [(i, i+1, i+2, i+3) for i in range(0, len(v), 4)]
        mesh('Leaves', v, faces, mat, root, smooth=False)
    return root
