"""Brow silhouettes in the head frame, and lashes on the moving lid margin."""
from .sitter import gate, halfway, sat
from .features import aperture
from mathutils import Vector
from craft import link, strands, surface
from math import pi
from scipy.spatial import cKDTree
from scipy.interpolate import PchipInterpolator as P
import numpy as np


def envelope(s, side):
    i = s.form
    if s.fit:
        b = s.fit.brow
        xx, z, h = b.x, np.asarray(b.height)+side*.36, b.thickness
    elif i == 0:
        xx = [6.11, 9.76, 14.56, 21, 30, 38, 46, 52, 58, 62]
        if side < 0:
            z = [4.53, 5.06, 6.36, 8.92, 12.17, 14.76, 15.76, 14.93, 13.03, 9.51]
            h = [.41, 7.31, 10.15, 10.2, 10.36, 10.7, 10.3, 8.9, 5.1, .4]
        else:
            z = [4.42, 5.13, 6.35, 9.94, 16.07, 22.21, 25.28, 23.93, 19.6, 13.14]
            h = [.23, 7.1, 10.1, 10.6, 10.79, 10.82, 9.6, 8.3, 5.5, .4]
        z = np.asarray(z)+np.array([.47, .41, .43, .55, .91, 1.31, 1.09, .85, .46, .22])
        h = np.asarray(h)*1.12
    elif i == 1:
        xx = [10.49, 12.67, 17, 22, 31, 41, 47, 52, 56.31, 58.34]
        z = [5.13, 5.98, 7.03, 8.26, 9.91, 11.48, 12.17, 11.73, 10.77, 8.62]
        h = [.38, 4.11, 5.12, 5.63, 5.42, 5.19, 5.02, 4.68, 3.61, .22]
        z = np.array(z)+side*.36+.41
    elif i == 9:
        xx = [10.51, 12.63, 16.74, 22.94, 31.98, 38.5, 44, 49.2, 56.4]
        z = [7.66, 8.74, 10.27, 13.06, 15.82, 16.67, 15.94, 14.1, 11.22]
        h = [.38, 4.04, 5.36, 5.81, 4.81, 4.16, 3.52, 2.21, .23]
        z = np.array(z)+side*.81+.12
    elif i == 12:
        xx = [10.03, 12.71, 18.4, 25.8, 34.6, 43.8, 50., 55., 57.3]
        z = [4.76, 5.11, 6.64, 8.01, 10.58, 12.11, 12.91, 12.36, 10.41]
        h = [.36, 4.21, 5.57, 6.04, 6.51, 6.43, 6.19, 4.71, .37]
        z = np.array(z)+side*.24+.37
    return xx, P(xx, z), P(xx, h)


def browpigment(s, color):
    x, y, z = s.p.T
    for side in [-1, 1]:
        knots, curve, height = envelope(s, side)
        a = x*side
        u = np.clip(a, knots[0], knots[-1])
        h = height(u)
        m = gate(y, 36, 11)*gate(a, knots[0]-.91, knots[0]+1.55)*gate(a, knots[-1]+2, knots[-1]-1.4)
        m *= gate(abs(z-curve(u))-.5*h, 1.21, -.97)
        dark = s.of((.266, .169, .099), (.028, .006, .004), (.341, .110, .020), (.021, .006, .002))
        if s.fit:
            dark = s.fit.brow.tints[0]
        color[:] += sat(m[:, None]*(.46 if s.fit else s.of(.61, .91, .72, .9)))*(np.array(dark)-color)
    return color


def browpaths(s, look, side):
    rng = np.random.default_rng(375+side+13*s.index)
    take = s.of
    xx, arc, h = envelope(s, side)
    N = take(1091, 751, 561, 693)
    u = rng.uniform(0., 1., (N, 1))**1.21
    span = xx[-1]-xx[0]
    x = xx[0]+(span-2.3)*u
    v = rng.uniform(-.515, .53, (N, 1))
    flare = (rng.random((N, 1)) < take(.212, .119, .065, .103))
    v += rng.normal(0, take(.109, .089, .107, .092), (N, 1))+flare*rng.normal(0, .167, (N, 1))
    n = 9
    t = np.linspace(0, 1, n)[None, :]
    length = take(12.63, 8.59, 6.32, 7.92)*rng.uniform(.55, 1.31, (N, 1))
    speed = .66+.34*gate(u, .03, .42)
    U = np.minimum(x+length*t*speed, xx[-1]+1.24)
    U = halfway(U, x+(xx[-1]+rng.uniform(-.83, 1.91, (N, 1))-x)*t, gate(x+length*speed, xx[-1], xx[-1]+4.))
    d = gate(u, .37, .02)
    alpha = -v*.81+.13+d*(.67-.65*v)-.23*gate(u, .2, .79)
    V = v+t*(alpha+rng.normal(0, .142, (N, 1)))*.79
    H = h(np.clip(U, xx[0], xx[-1]))
    Z = arc(np.clip(U, xx[0], xx[-1]))+H*V
    Z += np.sin(t*pi)*(.18+np.cos(u*45)*.214)+rng.uniform(-.21, .21, (N, 1))*np.sin(t*6.)
    Z += flare*rng.normal(0, 1.04, (N, 1))*t
    if s.fit:
        Z += .31*np.sin(t*6.4+u*10.1)+rng.normal(0., .32, (N, 1))*(1.6-t)
    radius = rng.uniform(.71, 1.31, (N, 1))*take(.133, .079, .076, .084)
    radius *= (1.+.25*flare)
    if s.fit and s.index != 5:
        radius *= .814
    R = radius*(.65+.56*np.sin(t*pi)**.54)*(1.-t**4.2)+.009
    # Follow the skin at each station. A loft of only a couple millimetres
    # keeps the darkest strands close to the ridge on the outer face.
    loft = rng.uniform(.58, 1.6, (N, 1))*take(2.83, 1.11, .91, 1.16)
    Y = np.fromiter((look(side*x, z) for x, z in zip(U.ravel(), Z.ravel())), float).reshape(U.shape)
    Y += .12-loft*np.minimum(1., t*5.)*(1.1-.44*t+.13*np.sin(t*6.+11.*u))
    Y -= .27*flare*t
    curves = np.stack((side*U*.001, Y*.001, Z*.001, R), axis=2)
    colors = rng.choice(3, N, p=[.31, .55, .14])
    return [curves[colors == k] for k in range(3)]


def lashpaths(s, look, side, upper):
    rng = np.random.default_rng(91181+side+19*s.index+13*upper)
    take = s.of
    dark = s.form == 9
    N = (128 if dark else 91) if upper else (96 if dark else 57)
    t = np.linspace(0., 1., 7)[None, :]
    r = np.linspace(.079 if upper else .16, .992 if upper else .97, N)
    r += rng.uniform(-.003, .003, N)
    x = side*(s.lo+(s.hi-s.lo)*r)
    c = aperture(s, r, side, upper)
    thick = take(1.13, .998, 1.44, 1.03) if upper else take(.72, .68, .84, .76)
    sg = 1 if upper else -1
    z = c+sg*rng.uniform(.46, thick, N)*np.sin(r*pi)**.27
    y = np.array([look(xx, zz) for xx, zz in zip(x, z)])+.102
    length = (take(4.03, 4.29, 5.58, 4.24) if upper else take(2.63, 2.46, 4.16, 2.42))
    length *= rng.uniform(.72, 1.15, (N, 1))*np.maximum(0., np.sin(r[:, None]*2.23-.17))**.55
    fan = .78 if upper else .63
    d = (fan*(r[:, None]-.43)*1.68+rng.normal(0., .105, (N, 1)))
    X = x[:, None]+side*length*(d*t+.041*np.sin(4*t+r[:, None]*31.))
    if s.index == 11 and upper:
        # The outer lashes fan over the last third of the upper lid.
        X += side*5.13*t*t*gate(r[:, None], .51, .87)
    Y = y[:, None]-length*(t-.26*t**2)
    Z = z[:, None]+sg*length*(.641*t**1.89+t*rng.uniform(-.249, -.023, (N, 1)) if upper else .42*t+.13*t**2)
    if dark and upper:
        Z += t*r[:, None]**2*.42
    radii = (1.-t**2.73)*rng.uniform(.66, 1.32, (N, 1))*((.086 if dark else .071) if upper else (.065 if dark else .054))
    if s.index == 11:
        radii *= .91 if upper else .79
    curves = np.stack((.001*X, .001*Y, .001*Z, radii), axis=2)
    return curves


def bind(ob, s, muscles, names, hinge=False):
    points = []
    offset = []
    for curve in ob.data.splines:
        root = Vector(curve.points[0].co[:3])
        for p in curve.points:
            points.append(tuple(root if hinge else Vector(p.co[:3])))
            offset.append(tuple(Vector(p.co[:3])-root))
    origin = np.array(points)*1000
    distance, index = cKDTree(s.p).query(origin, k=4)
    w = 1./(.19+distance**2)
    w /= w.sum(axis=1, keepdims=True)
    ob.shape_key_add(name='Rest', from_mix=False)
    out = []
    for k in names:
        key = ob.shape_key_add(name=k, from_mix=False)
        delta = np.sum(s.keys[k][index]*w[:, :, None], axis=1)*.001
        if k == 'blink' and hinge:
            x, y, z = np.array(offset).T
            delta[:, 1] += -.32*z-.07*y
            delta[:, 2] += .46*y-.18*z
        for point, shift in zip(key.data, delta):
            point.co = Vector(point.co)+Vector(shift)
        out.append((key, k))
    return out


def trim(s, head, look, muscles):
    colors = s.of(
        ((.181, .141, .106), (.583, .519, .477), (.936, .898, .817)),
        ((.023, .0091, .0047), (.042, .017, .0083), (.073, .029, .0152)),
        ((.211, .059, .004), (.613, .228, .029), (.843, .524, .127)),
        ((.017, .0062, .0031), (.031, .011, .0062), (.060, .024, .0092)))
    eyes = s.of((.042, .019, .012), (.016, .0047, .0022), (.029, .008, .005), (.012, .004, .002))
    if s.fit:
        colors = s.fit.brow.tints
        if s.index == 5:
            eyes = colors[0]
        if s.index == 11:
            eyes = (.049, .0123, .0057)
    mats = [surface('Brow • '+name, c, .49, sheen=.061,
                  glow=.53 if s.index == 5 and name != 'root' else 0.)
          for name, c in zip(('root', 'body', 'tips'), colors)]
    mascara = surface('Lashes', eyes, .51)
    out = []
    for side in [-1, 1]:
        group = link('Brows and lashes • '+('left' if side < 0 else 'right'), parent=head)
        for paths, m in zip(browpaths(s, look, side), mats):
            ob = strands('Brows', paths, .001, m, group, res=2, sides=0)
            names = ['raise', 'anger']
            if 'gather' in s.keys:
                names += ['gather', 'arch']
            out.extend(bind(ob, s, muscles, names))
        for upper in [True, False]:
            ob = strands('Upper lashes' if upper else 'Lower lashes', lashpaths(s, look, side, upper),
                         .001, mascara, group, res=2, sides=0)
            names = ['blink', 'narrow'] if 'narrow' in s.keys else ['blink']
            out.extend(bind(ob, s, muscles, names, hinge=True))
    return out
