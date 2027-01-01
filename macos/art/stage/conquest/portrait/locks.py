"""Long silver waves, a crown of ringlets, gathered braids and a curled bob."""
from math import cos, sin, pi, tau
from types import SimpleNamespace

import bpy

import numpy as np
from mathutils import Vector

from craft import cord, ellipsoid, lathe, link, surface
from drape import unit
from regalia import path
from tresses import lustre


def waves(style, c):
    # Tuck the side locks behind the swept-back point of each ear.
    # The forward curtain emerges below the lobe to clear the jaw.
    rng = style.rng
    front, back = [], []
    for side in (-1, 1):
        for k in range(8):
            # Give each lock its own fall, wavelength and tip position.
            # The shorter sections on the outside sweep over the shoulder.
            f = k/7.
            x = 61.+70.*f
            y = 43.*f-51.
            a = -216.+rng.uniform(-19., 22.)+25.*f
            turn = .77*k+.53*side
            for _ in range(16):
                u = f+rng.normal(0., .076)
                line = [(63., 86.+u*17., 27.), (80., 95.+u*22., 20.),
                        (86., 96.+u*25., -1.), (94.+u*11., 78.+u*32., -29.),
                        (x+22., 26.+u*39., -66.), (x+14., y+47., -104.),
                        (x+13., y+9., -132.), (x+9., y-12., a*.853),
                        (x*.846, y-21., a+rng.normal(0., 7.))]
                strand = np.array(line)
                w = np.arange(9)
                wave = np.sin(w*1.68+turn)*np.clip(w-2., 0., 1.)
                strand[:, 0] += rng.normal(0., 3.13)+wave*11.9
                strand[:, 0] *= side
                strand[:, 1] += rng.normal(0., 3.12, 9)-wave*5.02
                front.append(strand)
        for a in np.linspace(.0, pi*.504, 197):
            v = cos(a)
            x = side*(83.+rng.uniform(-9., 20.))*sin(a)
            y = 102.+v*rng.uniform(72., 94.)
            length = rng.uniform(182., 223.)-46.*np.clip((a-1.04)/.47, 0., 1.)
            strand = np.array([(x*.696, 85.+59.*v, 28.), (x*.878, 88.+81.*v, 22.),
                               (x*.962, y-6., 2.), (x*1.064, y+3., -29.),
                               (x*1.093, y+3., -70.), (x*1.18, y-5., -96.),
                               (x*1.235, y+5., -length*.658), (x*1.337, y-4., -length*.846),
                               (x*1.415, y-13., -length)])
            strand[:, 0] += np.sin(a*12.+np.arange(9)*1.72)*4.3
            strand[:, 1] += rng.normal(0., 3.43, 9)
            back.append(strand)
    style.draw('Waves', back, 48, bend=1.78, spread=5.1, kink=19., free=True, wave=True)
    style.draw('Waves', front, 46, bend=1.27, radius=.092, spread=4.31, kink=15., free=True, front=True, wave=True)


def ringlets(style, c):
    # Stagger the whorls around overlapping shells. A curl is a bunch
    # of guides wound about the local radial axis, with its own radius,
    # handedness, pitch, loose end and changing depth towards the tip.
    rng = style.rng
    amber = lustre('Amber', (.328, .081, .008))
    gold, shade = [], []
    for layer, count in enumerate((9, 19, 24, 29, 31, 34, 33)):
        for j in range(count):
            a = (j+.314*layer+rng.uniform(-.39, .39))*tau/count
            forward = np.clip((cos(a)-.195)/.438, 0., 1.)
            depth = layer/6.
            radius = 16.+86.*np.sin(1.817*depth)+rng.uniform(-5., 9.)
            last = (1.-depth)*104.+depth*(-71.+103.*forward)+rng.uniform(-9., 13.)
            first = last+44.+9.*depth
            extent = rng.uniform(8.36, 14.56)
            outward = np.array([sin(a), -cos(a), 0.])
            across = np.array([cos(a), sin(a), 0.])
            axis = np.array([0., 0., 1.])
            phase = rng.random()*tau
            twist = rng.choice([-1, 1])*rng.uniform(8.02, 12.21)
            t = np.linspace(0., 1., 9)
            target = shade if rng.random() < .277 else gold
            sweep = rng.uniform(-24., 24.)
            for _ in range(rng.integers(6, 12)):
                loop = phase+t*twist+rng.normal(0., .194)
                r = (extent+rng.normal(0., 2.41))*(.39+.68*np.sin(t*2.03))
                height = (1.-t)*first+t*last+r*np.sin(loop)+rng.normal(0., 2.46)
                rim = radius*(.82+.18*np.sin(2.66*t))+.31*r*np.cos(loop)+rng.normal(0., 4.4)
                p = outward[None, :]*rim[:, None]+axis[None, :]*height[:, None]
                p += across[None, :]*(r*np.cos(loop)+rng.normal(0., 1.67)+(t-.41)*sweep)[:, None]
                p[:, 1] = 76.+p[:, 1]*(1.157+.043*forward)
                p[:, 2] = np.minimum(105., p[:, 2])+.51*np.maximum(0., p[:, 2]-105.)
                p[:, 2] -= .00437*p[:, 0]**2*np.clip((p[:, 2]-45.)/64., 0., 1.)
                p[:, 0] *= 1.-np.clip((-p[:, 2]-21.)/48., 0., 1.)**2*.217
                p[0] = style.scalp((p[1]-[0., 76., 22.])/[81., 96., 96.], -1.4)
                target.append(p)
    # Interleave smaller, oblique curls over the two temples. Soften the
    # turn from the front fringe to the side locks covering the ears.
    for side in (-1, 1):
        for _ in range(34):
            y = rng.uniform(-5., 133.)
            z = rng.uniform(-14., 84.)
            phi = rng.uniform(0., tau)
            x = (105.-.0033*(z+2.)**2-.0031*(y-69.)**2)*side
            direction = rng.choice([-1., 1.])
            for _ in range(9):
                w = phi+direction*10.*t
                p = np.column_stack((x+7.*np.sin(w)+rng.normal(0., 4.43),
                                   y+15.*np.cos(w)+rng.normal(0., 4.11),
                                   z+30.-49.*t+10.*np.sin(w)+rng.normal(0., 3.64)))
                p[:, 2] -= np.clip((p[:, 2]-66.)/41., 0., 1.)*19.1
                p[0] = style.scalp((p[1]-[0., 76., 22.])/[81., 96., 96.], -1.2)
                gold.append(p)
    for guides, mat in ((gold, style.mat), (shade, amber)):
        style.draw('Ringlets', guides, 24, mat=mat, radius=.128, bend=1.29, spread=3.74, kink=14.33)


def braid(style, c, points, width, turns, *, bands=()):
    """Braid three real bundles of fibres in the moving guide frame.

    The three strands cross at alternating depths. Bracelets share the
    tangent and translation at their station, even under acceleration.
    """
    rng = style.rng
    length = 137
    u = np.linspace(0., 1., length)
    fibres = 1212 if style.take.role == 'vision' else 717
    rings = []
    radius = np.full(length, width)
    for k in bands:
        radius *= 1.-.378*np.exp(-((u-k)/.031)**2)
        setting = link('Binding', parent=style.head)
        scale = width*.001
        lathe('Gold tie', (0, 0, 0), [(z*scale, r*scale) for z, r in
              [(-.42, .62), (-.482, .81), (-.42, .87), (-.36, .89), (-.23, .789),
               (.22, .789), (.32, .897), (.42, .875), (.481, .79), (.44, .66)]], c.gimp, setting)
        rings.append((int(round(k*(length-1))), setting))
    if bands:
        radius *= np.clip(1.-(u-.8)*3.86, .21, 1.)
    curves = bpy.data.hair_curves.new('Interlaced hair')
    curves.add_curves([length]*fibres)
    curves.materials.append(style.mat)
    link('Three strands', curves, parent=style.head)
    attr = curves.attributes.new('radius', 'FLOAT', 'POINT')
    taper = (.137 if bands else .176)*.001*np.clip((1.-u)*32., .09, 1.)
    r = rng.uniform(.52, 1.42, (fibres, 1))*taper
    attr.data.foreach_set('value', r.astype(np.float32).ravel())
    phase = tau*np.arange(fibres)[:, None]/3.+u*turns*tau
    a = rng.uniform(0., tau, (fibres, 1))+u*8.
    b = np.sqrt(rng.random((fibres, 1)))*.523
    drift = rng.uniform(0., tau, (fibres, 1))+u*rng.uniform(24., 86., (fibres, 1))
    X = radius*(.579*np.sin(phase)+b*np.cos(a)+.04*np.sin(drift))
    Y = radius*(.334*np.sin(2.*phase)+b*np.sin(a)+.052*np.cos(drift))
    def fit_braid(line):
        spine = path(line, length)
        tangent = unit(np.gradient(spine, axis=0))
        x = unit(np.cross((0., -1., 0.), tangent))
        y = np.cross(tangent, x)
        pts = spine+X[:, :, None]*x+Y[:, :, None]*y
        curves.position_data.foreach_set('vector', (pts*.001).astype(np.float32).ravel())
        curves.update_tag()
        for j, ring in rings:
            ring.location = spine[j]*.001
            ring.rotation_euler = Vector(tangent[j]).to_track_quat('Z', 'Y').to_euler()
    if bands:
        # Move the braid as one rope. Keep both clasps on the same turn.
        strand = SimpleNamespace(rest=np.array([points])*.001)
        if points[0][0] < 0.:
            style.prepare(strand, True)
            frames = style.bundles.pop()[1]
        else:
            frames = tuck(style, strand.rest)
        style.braids.append(frames[:, 0])
        style.pins.append(lambda n: fit_braid(frames[n, 0]*1000))
    fit_braid(points)


def tuck(style, rest):
    """Carry the far braid below the ear and into the open neckline."""
    frames = []
    for pose in style.take.poses:
        neck, eye, _, _ = pose.matrices()
        hair = rest[0]@neck.T*style.scale+eye
        turn = np.array([.073, .066, 1.536])
        hair[4] = .56*hair[3]+.44*turn+np.array([.011, .004, .0])
        hair[5] = turn
        hair[6:] = [(.059, .092, 1.503), (.047, .11, 1.469), (.037, .121, 1.434)]
        frames.append((hair-eye)@neck/style.scale)
    return np.array(frames)[:, None]


def plaits(style, c):
    rng = style.rng
    style.braids = []
    crown = np.linspace(-2.51, 2.51, 49)
    def cap(a, d):
        return (86.2*sin(a), 44.-49.*cos(a)+d+28.*max(0., abs(a)-1.4),
                15.+95.*cos(a)-d*.17+54.*max(0., abs(a)-1.55)**2)
    braid(style, c, [cap(a, 29.) for a in crown], 17.85, 5.88)
    braid(style, c, [cap(a, 0.) for a in crown], 16.6, 5.29)
    for s in (1., -1.):
        locks = []
        for _ in range(96):
            a = rng.random()
            roots = [(s*1.4, -8., 66.), (s*33., -21., 64.), (s*55., -13., 51.),
                   (s*69., -1., 29.), (s*76., 12., 14.), (s*81., 27., -5.), (s*81., 47., -35.)]
            root = path(roots, 9)
            root[:, 2] += a*23.
            root[:, 1] += 14.*a+.97*rng.normal(size=9)
            root[:, 0] += 6.*s*np.sin(a*4.32+np.arange(9)*1.76)
            locks.append(root)
        style.draw('Pinned curls', locks, 31, radius=.119, bend=1.41, spread=3.64)
        tendril(style, s)
        # The forward plait passes in front of the ear. Route the far
        # braid and its ring behind the helix before tucking it away.
        tail = [(s*77., 32., 23.), (s*86., 40., 17.), (s*86., 43., -7.),
                (s*85., 44., -32.)]
        if s < 0.:
            tail.extend([(s*86., 34., -77.), (s*83., 12., -124.),
                         (s*78., -27., -171.), (s*71., -53., -218.), (s*64., -72., -264.)])
        else:
            tail = [(s*77., 98., 28.), (s*88., 107., 12.), (s*87., 109., -11.),
                    (s*84., 108., -39.), (s*86., 117., -85.), (s*91., 146., -124.),
                    (s*84., 172., -171.), (s*74., 194., -219.), (s*68., 201., -262.)]
        braid(style, c, tail, 13.7, s*3.21, bands=(.274, .591, .765))
    for r in (0., 9.1):
        arc = [((81.+.479*r)*sin(a), 18.-44.7*cos(a)+.432*r+26.*sin(a)**6, 14.+(59.+r)*cos(a))
             for a in np.linspace(-1.547, 1.547, 54)]
        cord('Gold fillet', np.array(arc)*.001, .00392, c.metal, style.head, sides=4)

    fringe(style)


def tendril(style, side):
    """Two loose corkscrews descend from the part to the inner brows."""
    rng = style.rng
    count, n = 413, 89
    def noise():
        return rng.normal(0., 1., (count, 1))
    u = np.linspace(0., 1., n)[None, :]
    t = u*rng.uniform(.924, 1.059, (count, 1))
    phase = 15.39*t-1.81+side*.25+noise()*.174
    turn = t*6.1+rng.uniform(0., tau, (count, 1))
    radius = rng.random((count, 1))**.5*(4.32-3.27*t)
    start = 1.-np.exp(-(t/.133)**2)
    x = 3.12+start*(12.55+4.7*np.sin(phase))
    x += radius*np.cos(turn)+noise()*.36
    y = -6.-start*(17.9+3.06*np.cos(phase)+3.6*np.sin(t*2.6))
    y += radius*np.sin(turn)+noise()*.59
    z = 66.7-t*55.9+noise()*1.43+.47*np.sin(turn)
    coords = np.stack((side*x, y, z), axis=2)
    curves = bpy.data.hair_curves.new('Corkscrew')
    curves.add_curves([n]*count)
    curves.materials.append(style.mat)
    link('Corkscrew', curves, parent=style.head)
    attr = curves.attributes.new('radius', 'FLOAT', 'POINT')
    taper = rng.uniform(.05, .123, (count, 1))*(1.-u**4.51)
    attr.data.foreach_set('value', (taper*.001).astype(np.float32).ravel())
    def place(points):
        curves.position_data.foreach_set('vector', points.astype(np.float32).ravel())
        curves.update_tag()
    rest = coords*.001
    place(rest)
    style.flex(rest, place, 1.14)


def fringe(style):
    """Sweep fine waves over the roots and leave a loose lock below each temple."""
    rng = np.random.default_rng(2169)
    waves = []
    curls = []
    for side in (-1., 1.):
        t = np.linspace(0., 1., 9)
        for i in range(114):
            phase = rng.uniform(-1.06, 2.64)
            height = rng.uniform(-4.3, 7.17)
            depth = rng.uniform(-1.9, 3.43)
            line = np.array([
                (3., -7., 65.), (16., -15., 58.), (30., -14., 50.),
                (39., -12., 42.), (49., -5., 37.), (58., 4., 27.),
                (66., 11., 19.), (69., 18., 12.), (77., 23., .4)])
            line[:, 0] += np.sin(t*10.7+phase)*2.78+rng.normal(0., 1.78)
            line[:, 1] += depth+np.sin(t*15.4+phase)*1.61
            line[:, 2] += height+np.sin(t*14.6+phase)*2.45
            line[:, 0] *= side
            waves.append(line)
        for i in range(36):
            v = rng.uniform(-.32, 1.41)
            line = np.array([
                (58., 10., 34.), (70., 14., 14.), (64., 14., -.1),
                (61., 15., -13.), (61., 17., -24.), (65., 21., -35.),
                (62., 24., -42.), (62., 35., -59.), (68., 51., -67.)])
            line[:, 0] += np.sin(t*14.8+v)*1.59+rng.normal(0., 1.01)
            line[:, 1] += rng.uniform(-5., 5.)
            line[:, 2] += rng.uniform(-5., 3.)
            line[:, 0] *= side
            curls.append(line)
    style.draw('Forehead waves', waves, 15, spread=1.48, radius=.086, bend=1.21)
    style.draw('Loose ringlets', curls, 11, spread=1.29, radius=.077, bend=.72, curl=1.25)


def chignon(style, c):
    # Lift at the part and turn each roll down the temple. The shorter
    # inside pair curls towards the skull, clear of the eye and lashes.
    rng = style.rng
    rolls = [
        [(1, -3, 56), (8, -26, 63), (19, -36, 54), (27, -35, 36), (24, -33, 24), (17, -33, 13)],
        [(1, 3, 66), (30, -24, 75), (53, -25, 58), (62, -16, 27), (55, -14, 0), (43, -17, -19)],
        [(6, 26, 84), (48, -15, 77), (67, -19, 48), (71, -4, 16), (62, -9, -7), (47, -15, -28)],
        [(10, 26, 87), (51, 0, 86), (74, -1, 64), (79, 9, 20), (70, -5, -16), (49, -11, -38)],
        [(24, 39, 96), (63, 12, 86), (84, 13, 66), (93, 12, 39), (83, 21, 4), (70, 18, -19), (58, 9, -30)],
        [(24, 34, 85), (58, 19, 78), (77, 8, 61), (96, 19, 38), (87, 29, 2), (65, 18, -35)],
        [(18, 52, 86), (54, 38, 88), (85, 37, 64), (93, 54, 30), (81, 44, -9), (68, 22, -39)],
        [(34, 66, 73), (69, 70, 77), (88, 82, 52), (95, 75, 15), (85, 60, -15), (74, 42, -30)],
        [(37, 111, 62), (62, 122, 58), (77, 129, 38), (83, 124, 4), (78, 104, -26), (74, 84, -39)]]
    t = np.linspace(0., 1., 9)
    for side in (-1., 1.):
        plume = []
        for j, control in enumerate(rolls):
            limit = 5. if j == 0 else 7. if j in (1, 5) else 10.8
            for _ in range(42 if j == 0 else 59):
                shape = path(control, 9)
                a = rng.uniform(0., tau)
                phase = a+3.47*t
                u = limit*rng.random()**.5*(.27+.73*np.sin(t*pi)**.51)
                shape[:, 0] += u*np.sin(phase)+1.5*np.sin(11.*t+side)*j*.22
                shape[:, 1] += u*np.cos(phase)+12.*(j != 0)*np.exp(-(shape[:, 2]/17.)**2)
                shape[:, 2] += u*np.sin(phase+.93)+rng.uniform(-3., 2.)+side*1.62*sin(j)
                if j > 1:
                    # Break the common highlight into crossing waves and
                    # let the ends of each curl fan into the next one.
                    bow = np.sin(pi*t)**.6
                    shape[:, 0] += bow*(3.33*np.sin(11.2*t+j*.42+side*.43)+2.26*sin(a))
                    shape[:, 1] += bow*(7.17*np.cos(11.*t+j*.93)+5.67*cos(a))
                    shape[:, 1] += t**3*9.42*cos(a-.27)
                shape[-1, 0] += 1.86*sin(a+.46)
                shape[-1, 2] += (1.13 if not j else 3.71)*cos(a-.26)
                shape[:, 0] *= side
                plume.append(shape)
        style.draw('Spit curls', plume, 23, bend=1.19, spread=3.55, radius=.103, kink=16.8, curl=1.14)
        fill = []
        for _ in range(114):
            u = rng.random()
            y = 17.+102.*u
            x = side*(79.+rng.normal(0., 4.6))
            end = side*rng.uniform(65., 76.)
            p = path([(side*28., y, 61.), (x*.69, y+6., 71.), (x, y+2., 50.),
                    (x*1.051, y-6., 26.), (x*.99, y-14., -4.),
                    (end, y-19., -31.+rng.uniform(-7., 8.))], 9)
            fill.append(p)
        for _ in range(56):
            h = rng.uniform(39., 89.)
            fill.append(path([(0., -1., h), (side*18., -17., h+8.),
                              (side*42., -3., h+1.), (side*69., 14., h-17.)], 9))
        style.draw('Temple rolls', fill, 22, bend=1.27, spread=3.69, radius=.091, kink=13.2, curl=.84)
    # Finer waves across the part catch the rim light. Comb them down
    # into the short cheek pieces, with a different fall on either side.
    silk = lustre('Mulberry', (.063, .028, .035))
    waves = []
    for side in (-1., 1.):
        for j in range(5):
            line = path([(1., 14.+j*4., 81.), (31., -16.+j*4., 90.+side*1.8),
                         (61., -19.+j*6., 72.), (70.+j*6.6, -17.+j*7., 41.),
                         (60.+j*7.6, -4.+j*8., 3.), (45.+j*7., -13.+j*11., -19.-j*4.)], 9)
            for _ in range(14):
                a = rng.uniform(0., tau)
                p = line.copy()
                p[:, 0] += 5.84*np.sin(t*14.2+j*.87+side*.79)+2.16*np.sin(t*10.3+a)
                p[:, 1] += 5.42*np.cos(t*10.1+j*.13)+3.28*cos(a)+.89*side
                p[:, 2] += 3.4*np.sin(t*10.8+a)+rng.uniform(-4.23, 3.6)
                p[:, 0] *= side
                waves.append(p)
    style.draw('Cheek waves', waves, 9, bend=1.09, spread=1.72, radius=.075, mat=silk, curl=1.09)
    # A second, higher twist bound by gold, visible over the part.
    knot = []
    for a in np.linspace(0., tau, 326):
        q = np.linspace(.0, pi*.917, 9)
        u = a+.847*q
        r = rng.uniform(41., 56.)*np.sin(q)
        knot.append(np.column_stack((r*np.cos(u), 96.+r*np.sin(u),
                                      101.-rng.uniform(38., 48.)*np.cos(q))))
    style.draw('Knot', knot, 33, bend=1.31, spread=3.56)
    circ = link('Knot clasp', pos=(0., .093, .102), rot=(-.348, 0., 0.), parent=style.head)
    lathe('Fillet', (0, 0, 0), [(-.007, .057), (-.006, .064), (.001, .065), (.008, .064), (.009, .059)], c.metal, circ, n=88)
    stone = surface('Amethyst', (.216, .017, .24), .161, .472)
    ellipsoid('Setting', (0., -.062, 0.), (.017, .011, .012), c.gimp, circ)
    ellipsoid('Amethyst', (0., -.068, 0.), (.014, .008, .009), stone, circ)
