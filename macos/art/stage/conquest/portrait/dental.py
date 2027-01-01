"""Dental arches in millimetres relative to the axis of the eyes."""
import numpy as np
from math import pi, cos, sin, exp
from craft import surface, bsdf, ellipsoid, grid, link, subdiv


def rim(x):
    return .0188*x**2+.0000144*x**4


def form():
    # Parametrize by distance along the alveolar arch.
    x = np.linspace(-29., 29., 2901)
    h = 22.2-rim(x)
    t = np.r_[0., np.cumsum(np.hypot(np.diff(x), np.diff(h)))]
    t -= t[len(t)//2]
    def arc(u):
        return np.interp(u, t, x)
    for side in [-1., 1.]:
        u0 = -.54
        for j, (w, height) in enumerate([(8.24, 10.14), (6.72, 9.29), (6.46, 9.54), (5.39, 8.41)]):
            c = u0+side*.5*w
            u0 += side*w
            # The lateral incisor stops slightly higher than the front pair.
            d0 = 62.41+.052*side-[0., .69, .76, 1.51][j]
            crown = []
            n = 32
            for z, r in [
                (-.054, .58), (.156, .784), (.47, .919), (.97, .991), (1.61, .997),
                (3.57, .993), (height*.65, .951), (height*.85, .914), (height, .77)
            ]:
                for q in np.arange(n)*pi*2./n:
                    du = .5*w*r*np.sign(cos(q))*abs(cos(q))**.42
                    y = 1.72*r*np.sign(sin(q))*abs(sin(q))**.55
                    xx = arc(c+du)
                    d = d0-z+.024*side*du-.021*du**2-.05*du*sin(j*3.78+side*1.49)
                    hh = 22.16-rim(xx)-y-.065*(d-58.7)**2-2.49*np.clip((abs(xx)-17.)/4.39, 0., 1.)**2
                    hh += .143*cos(1.6*j+side*.67)+.023*side*du-.032*z
                    hh -= .037*np.cos(1.68*du+.47*z+.14*j)
                    crown.append((xx, -hh, -d))
            yield j, n, np.array(crown)


def incisor(kind, parent, n, points, mat):
    """Cap each crown so it catches a continuous highlight on the edge."""
    xyz = points*.001
    ob = grid(kind+' incisor', list(map(tuple, xyz)), n, mat, parent, closed=True)
    data = ob.data
    faces = [list(a.vertices) for a in data.polygons]
    faces += [list(range(n))[::-1], list(range(len(xyz)-n, len(xyz)))]
    data.clear_geometry()
    data.from_pydata(xyz.tolist(), [], faces)
    data.polygons.foreach_set('use_smooth', np.ones(len(faces), np.bool_))
    subdiv(ob, 1)
    return ob


def seat(s, head):
    throat = surface('Oral cavity', (.091, .011, .008), .77, glow=.105)
    ellipsoid('Oral cavity', (0, -.0052, s.seam*.001), (.019, .0033, .014), throat, head, n=28)
    enamel = []
    for k, value in enumerate([1., .869, .404, .19]):
        mat = surface('Pearl '+str(k+1), tuple(value*x for x in (.827, .638, .521)), .238, glow=.181*value)
        bsdf(mat, 'Subsurface Weight', .28)
        bsdf(mat, 'Subsurface Scale', .00169)
        bsdf(mat, 'Coat Weight', .39)
        bsdf(mat, 'Coat Roughness', .234)
        enamel.append(mat)
    gum = surface('Gum', (.273, .051, .047), .52)
    ellipsoid('Gum bed', (0, -.0127, -.0481), (.020, .0061, .0078), gum, head, n=24)
    for j, n, xyz in form():
        incisor('Upper', head, n, xyz, enamel[j])
    lower(head)


def lower(head):
    # Simple property drivers work when the scene is reopened in Blender.
    jaw = None
    if head:
        jaw = next(o for o in head.children if o.name.startswith('Freya • face')).data.shape_keys
    def follow(ob, distance):
        if jaw is None:
            return
        for j, travel in [(1, .0051), (2, -.001*distance)]:
            base = ob.location[j]
            fc = ob.driver_add('location', j)
            d = fc.driver
            d.type = 'AVERAGE'
            var = d.variables.new()
            var.name = 'open'
            var.type = 'SINGLE_PROP'
            target = var.targets[0]
            target.id_type = 'KEY'
            target.id = jaw
            target.data_path = 'key_blocks["open"].value'
            mod = fc.modifiers.new('GENERATOR')
            mod.poly_order = 1
            mod.coefficients = (base, travel)
        return ob
    tint = surface('Inner lip', (.269, .051, .049), .56, glow=.057)
    pad = ellipsoid('Soft tissue', (0, -.0095, -.0668), (.0139, .004, .00486), tint, head, n=28)
    follow(pad, 9.81)
    albedo = (.397, .298, .236)
    lower = surface('Lower enamel', albedo, .371, glow=.053)
    bsdf(lower, 'Subsurface Weight', .21)
    bsdf(lower, 'Subsurface Scale', .0016)
    for j, n, xyz in mandibular():
        follow(incisor('Lower', head, n, xyz, lower), 12.14)


def mandibular():
    for side in (-1., 1.):
        for j, w in enumerate([5.47, 5.74, 5.94]):
            c = [2.78, 8.43, 14.33][j]
            n = 24
            xyz = []
            d0 = 62.98+side*.111-[0., .23, .21][j]
            for dh, r in [(7.8, .739), (6., .867), (3.3, .991), (1.46, 1.), (.78, .96), (.24, .85), (.0, .59)]:
                for q in np.arange(n)*pi*2./n:
                    u = .5*w*r*np.sign(cos(q))*abs(cos(q))**.445
                    v = 1.2*r*np.sign(sin(q))*abs(sin(q))**.66
                    t = c*side+u+.23
                    x = t*(1.-.00049*t*t)
                    d = d0+dh-.04*u*side+.032*u**2
                    h = 17.1-.0216*x*x-.000021*x**4-.057*dh-.02*dh**2-v
                    xyz.append((x, -h, -d))
            yield j, n, np.array(xyz)


def arches(upper, lower, enamel, scale, depth, level, curve):
    """Place the upper and lower rows relative to the central incisors."""
    for j, n, xyz in form():
        xyz[:, 0] *= scale
        xyz[:, 1] += depth+curve*xyz[:, 0]**2
        xyz[:, 2] += level
        incisor('Upper', upper, n, xyz, enamel[j])
    for j, n, xyz in mandibular():
        xyz[:, 0] *= scale
        xyz[:, 1] += depth-1.7+curve*xyz[:, 0]**2
        xyz[:, 2] += level+.96
        incisor('Lower', lower, n, xyz, enamel[min(j+1, 3)])


class Bite:
    """Seat the arches behind the lip rolls, measured in the rest mesh."""

    def __init__(self, s, head, *, speaking=False):
        from .sitter import UIN
        inner = s.p[s.both(UIN)]
        front = inner[np.argmin(abs(inner[:, 0])), 1]
        scale = .79+.21*s.width/26.
        # The upper incisors overlap the lower ones in repose. As the jaw
        # drops, reveal the enamel very gradually under the upper lip.
        # The front-to-back depth measured at the centre of the lip
        # does not describe the return at the canines. Carry both arches
        # along the same curve, preserving the overbite and tooth spacing.
        recess, curve = {
            0: (4.73, .009), 1: (4.64, .009), 12: (4.51, .011),
            2: (2.52, .001), 3: (5.38, .017), 4: (4.14, .016),
            5: (4.49, .013), 8: (6.03, .006), 10: (5.91, .008),
            11: (2.87, .002), 13: (2.89, .002),
        }[s.index]
        level = s.seam-.57
        depth = front+6.19+recess
        # A little reflected light separates the tongue from the back
        # of the mouth on the open vowels of an audience.
        cavity = surface('Oral cavity', (.067, .006, .005), .75, glow=.27 if speaking else .141)
        ellipsoid('Oral cavity', (0., (depth+28.)*.001, (level-3.)*.001),
                  (.028, .0033, .016), cavity, head, n=28)
        self.jaw = jaw = link('Mandible', parent=head)
        gum = surface('Gingiva', (.19, .026, .021), .67, glow=.44 if speaking else .07)
        tongue = ellipsoid('Tongue', (0., (depth+14.35)*.001, (level-6.)*.001),
                         (.016, .0054, .006), gum, jaw, n=28)
        self.tongue = tongue if speaking else None
        if speaking:
            self.rest = tongue.location.copy()
        for v in tongue.data.vertices:
            v.co.y += 1000.*(.013+curve)*v.co.x**2
            if speaking:
                # A shallow midline furrow between the two curved sides.
                x, _, z = 1000*v.co
                v.co.z += .001*(.33-.851*exp(-.153*x*x))*(max(0., z)/6.)**1.42
        enamel = []
        for k, q in enumerate((1., .825, .462, .202)):
            m = surface('Enamel '+str(k+1), tuple(q*x for x in (.73, .573, .446)),
                      .297, glow=(.111 if speaking else .087)*q)
            bsdf(m, 'Subsurface Weight', .21)
            bsdf(m, 'Subsurface Scale', .00114)
            bsdf(m, 'Coat Weight', .28)
            enamel.append(m)
        arches(head, jaw, enamel, scale, depth+22.16, level+62.41, curve)

    def pose(self, amount, rounded=0., spread=0.):
        # Translation at the incisal edge in the eye frame. The lower
        # outer lip travels a little farther than the underlying teeth.
        self.jaw.location = (0., .00487*amount, -.0141*amount)
        if self.tongue is not None:
            self.move_tongue(amount, rounded, spread)

    def move_tongue(self, amount, rounded, spread):
        # The tongue rides the lower jaw, rising behind the incisors
        # on a spread vowel and drawing back as the lips round.
        x, y, z = self.rest
        self.tongue.location = (x, y-.00173-.00247*spread+.0012*rounded,
                                z+.01167*amount+.00064+.00195*spread-.00067*rounded)
