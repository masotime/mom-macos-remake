"""Body-space fittings, fur and articulated pendants for the standing poses."""
from math import pi, tau

import bpy
from mathutils import Matrix
import numpy as np
from scipy.interpolate import CubicSpline

from anatomy import smooth
from blocking import FPS
from brocade import fabric_mesh, fit
from craft import grid, link, subdiv
from drape import unit


def path(controls, steps=32):
    knots = np.linspace(0., 1., len(controls))
    return CubicSpline(knots, controls)(np.linspace(0., 1., steps))


def tube(line, radius, columns=24, oval=1., axis=(0., -1., 0.)):
    """Elliptical sections perpendicular to the centre line."""
    t = np.arange(columns)*tau/columns
    up = unit(np.gradient(line, axis=0))
    right = unit(np.cross(axis, up))
    normal = np.cross(up, right)
    offset = np.cos(t)[None, :, None]*right[:, None, :]+oval*np.sin(t)[None, :, None]*normal[:, None, :]
    return line[:, None, :]+np.asarray(radius).reshape(-1, 1, 1)*offset


class Fleece:
    """Tapered hairs rooted in a fitted surface, combed along its columns."""

    def __init__(self, parent, mat, form, count, length, width, seed, *, reverse=False, closed=True):
        rng = np.random.default_rng(seed)
        # Fixed barycentric anchoring keeps every strand in place as
        # the patch bends. The first sample is just inside the skin.
        v, u = form.shape[:2]
        j = rng.uniform(.04, .97, count)
        i = rng.random(count)
        self.row = j*(v-1)
        self.col = i*(u if closed else u-1)
        t = np.linspace(0., 1., 9)
        gain = rng.uniform(.6, 1.34, count)[:, None]
        self.ns = length*gain*(.56*np.sin(2.59*t)-.061)
        self.ds = length*gain*t*(1 if not reverse else -1)
        self.ws = length*t*(.19*rng.standard_normal((count, 1)) +
                            .07*np.sin(t*7.+tau*rng.random((count, 1))))
        self.obj = hairs = bpy.data.hair_curves.new('Guard hairs')
        hairs.add_curves([len(t)]*count)
        hairs.materials.append(mat)
        self.ob = link('Fleece', hairs, parent=parent)
        radii = width*rng.uniform(.47, 1.5, (count, 1))*(1.-.988*t**1.32)
        attr = hairs.attributes.new('radius', 'FLOAT', 'POINT')
        attr.data.foreach_set('value', radii.astype(np.float32).ravel())
        self.fit(form)

    def fit(self, form):
        v, u = form.shape[:2]
        j, i = self.row.astype(int), self.col.astype(int)
        a, b = (self.row-j)[:, None], (self.col-i)[:, None]
        start = form[j, i]*(1.-b)+form[j, (i+1)%u]*b
        end = form[j+1, i]*(1.-b)+form[j+1, (i+1)%u]*b
        anchor = start+(end-start)*a
        along = unit(end-start)
        across = unit(form[j, (i+1)%u]-form[j, i])
        out = unit(np.cross(across, along))
        p = (anchor[:, None, :]+self.ns[:, :, None]*out[:, None, :]+self.ds[:, :, None]*along[:, None, :]
             + self.ws[:, :, None]*across[:, None, :])
        self.obj.position_data.foreach_set('vector', p.astype(np.float32).ravel())
        self.obj.update_tag()


def spring(take, target, force=106., drag=13.):
    """Damped secondary motion in world space, including the loop overlap."""
    values = np.asarray(target)
    rest = values[0].copy()
    velocity = np.zeros_like(rest)
    result = []
    for value in values:
        for _ in range(4):
            velocity += (force*(value-rest)-drag*velocity)/(4*FPS)
            rest += velocity/(4*FPS)
        result.append(rest.copy())
    return take.settle(np.asarray(result))


class Sash:
    """A fitted leather belt that rides up when a thigh meets the waist."""
    first = 1.025
    interval = .005

    def __init__(self, parent, figure, leather, gold, *, ease=.0085, width=.073):
        self.figure = figure
        self.width = width
        self.axis = pi/2-np.arange(128)*tau/128
        self.out = np.stack([np.cos(self.axis), np.sin(self.axis), np.zeros(128)], axis=1)
        indices = contour_edges(figure, figure.weights[:, 0] > .9)
        heights = self.first+self.interval*np.arange(27)
        self.samples = np.stack([waist(figure, h, ease, indices) for h in heights])
        net = self.points(0)
        self.belt = fabric_mesh('Belt', net, leather, parent, thickness=.005)
        self.trim = [fabric_mesh('Welt', v, gold, parent, thickness=.003)
                     for v in self.edges(net)]

    def points(self, n):
        p = self.figure.poses[n]
        direction = unit(np.mean([k-h for h, k, _ in p.legs.values()], axis=0))
        bend = np.arccos(np.clip(-direction@p.spin[:, 2], -1., 1.))
        lift = smooth((bend-.69)/.85)
        t = np.linspace(0., 1., 15)[:, None]
        front = smooth((.45-np.sin(self.axis))/.81)
        height = 1.104-.073*t-(.073-self.width)*(1.-t)+(.034+.042*t)*lift*front
        level = (height-self.first)/self.interval
        i = level.astype(int)
        j = np.arange(len(self.axis))
        v = self.samples[i, j]+(level-i)[:, :, None]*(self.samples[i+1, j]-self.samples[i, j])
        return v+.0015*np.cos(tau*t)[:, :, None]*self.out

    def edges(self, net):
        return net[:2]+.0015*self.out, net[-2:]+.0015*self.out

    def pose(self, n):
        net = self.points(n)
        fit(self.belt, net)
        for ob, v in zip(self.trim, self.edges(net)):
            fit(ob, v)


class Panel:
    """Free apron worn over trousers or kilt. Local -Y faces the viewer."""

    def __init__(self, root, figure, sash, cloth, edge, *, width, drop, y, level, back=False):
        self.figure = figure
        self.sash = sash
        legs = figure.weights[:, [1, 2, 6, 7]].sum(axis=1) < .01
        z = figure.neutral[:, 2]
        self.contact = legs & (z > .367) & (z < 1.107)
        self.width, self.drop = width, drop
        self.y, self.level = y, level
        self.sign = 1. if back else -1.
        self.drift = spring(figure.take, [
            [p.hip.x+.009*p.gust, p.hip.y+.018*p.gust] for p in figure.take.poses])
        self.net = fabric_mesh('Apron', self.points(0), cloth, root, inside=edge,
                               closed=False, reverse=not back, thickness=.004)

    def points(self, n):
        p = self.figure.poses[n]
        s = self.sign
        a = np.linspace(-1., 1., 35)[None, :]
        t = np.linspace(0., 1., 43)[:, None]
        x = a*self.width*(.87+.17*t)
        reach = (.022 if s < 0 else .037)*t+.018*np.sin(t*2.33)
        y = s*(self.y-.027*a*a+reach)
        y += (.004+.007*t)*np.cos(10.*a+.53*t)
        z = self.level-self.drop*t+.017*t*(a*a-.54)+.008*np.sin(a*6.)*t
        # The cloth is secured to the top edge. The free end falls under
        # gravity even when the torso pitches forward during the recoil.
        local = np.stack([x, y, z], axis=2)
        panel = local@p.spin.T+p.origin
        gravity = np.array([0., 0., -1.])+p.spin[:, 2]
        panel += gravity*self.drop*t[:, :, None]**1.38
        panel += p.spin[:, 1]*s*(.029 if s < 0 else .04)*np.sqrt(t)[:, :, None]
        delta = self.drift[n]-np.array(self.figure.take.poses[n].hip)[:2]
        panel[:, :, :2] += t[:, :, None]**2*delta*.56
        # Attach both flaps inside the same strip of the belt. Its seam
        # is at column zero on the back, half a turn from the checks.
        ring = self.sash.points(n)[6]
        column = (0. if s > 0 else 64.)+s*15.*a[0]
        idx = np.floor(column).astype(int)
        at = ring[idx]+(ring[idx+1]-ring[idx])*(column-idx)[:, None]
        at[:, 1] -= s*.002
        attached = at@p.spin.T+p.origin
        panel += (attached-panel[0])*(1.-t[:, :, None])**3
        # Sample the skin in the vertical plane of the hanging panel.
        # Each vertex can lift the cloth nearby. A quadratic falloff
        # blends contact around the knee. Work in four smaller blocks.
        u = panel.reshape(-1, 3)
        skin = self.figure.frames[n, self.contact].astype(float)
        gap = np.full(len(u), -np.inf)
        for v in np.array_split(skin, 4):
            d2 = (v[:, 0]-u[:, 0:1])**2+(v[:, 2]-u[:, 2:3])**2
            gap = np.maximum(gap, np.max(s*v[:, 1]-12.*d2, axis=1))
        diff = gap.reshape(panel.shape[:2])-s*panel[:, :, 1]+.011
        panel[:, :, 1] += s*smooth(t/.073)*.5*(diff+np.hypot(diff, .014))
        return panel

    def pose(self, n):
        fit(self.net, self.points(n))


class Bands:
    """A set of cuffs along an articulated limb, with a weighted attachment."""

    def __init__(self, root, figure, side, upper, profile):
        self.body = link('Armlet' if upper else 'Wrap', parent=root)
        self.body.rotation_mode = 'QUATERNION'
        ends = []
        for p in figure.poses:
            joints = p.arms[side]
            a, b = joints[:2] if upper else joints[1:]
            ends.append([a, b])
        self.endpoints = np.array(ends)
        self.tie = None
        # Bind a little skin under the jewellery. The scan is elliptical
        # and off-axis here. Keep it just inside the metal in every pose,
        # including when the upper arm rolls forward over the ribs.
        bone = (1 if side < 0 else 6)+(0 if upper else 1)
        keep = figure.weights[:, bone] > .53
        lo, hi, r, _ = profile[0]
        a, b = self.endpoints.transpose(1, 0, 2)
        z = unit(b-a)
        radial = figure.frames[:, keep]-a[:, None, :]
        t = (radial*z[:, None, :]).sum(axis=-1)
        falloff = .037 if upper else .026
        margin = np.maximum(lo-t, t-hi)
        gain = smooth(1.-margin/falloff)
        radial -= t[:, :, None]*z[:, None, :]
        radius = np.maximum(.001, np.linalg.norm(radial, axis=2))
        pressure = np.clip(1.-(r-.0027)/radius, -.086, .259)*gain
        figure.frames[:, keep] -= radial*pressure[:, :, None]
        k = np.arange(48)*tau/48
        for start, end, radius, material in profile:
            rows = [(start, radius*.48), (start, radius*.977), (start+.002, radius),
                    (end-.002, radius), (end, radius*.977), (end, radius*.48)]
            pts = [(r*np.cos(t), r*np.sin(t), z) for z, r in rows for t in k]
            subdiv(grid('Binding', pts, 48, material, self.body, closed=True), 2)
        self.pose(0)

    def pose(self, n):
        a, b = self.endpoints[n]
        z = unit(b-a)
        y = unit(np.cross(z, [0., 0., -1.] if self.tie is None else self.tie[n]))
        x = np.cross(y, z)
        self.body.location = a
        self.body.rotation_quaternion = Matrix(np.column_stack([x, y, z])).to_quaternion()


def contour_edges(figure, mask):
    """Edges crossing a section of the body, indexed in the neutral mesh."""
    links = set()
    for face in figure.faces:
        if mask[face[0]]:
            for i, j in zip(face, (*face[1:], face[0])):
                links.add((min(i, j), max(i, j)))
    return np.asarray(sorted(links)).T


def contour(edges, ray, height, ease):
    """Wrap a taut band around the section, bridging small depressions."""
    lo, hi = edges
    crosses = (lo[:, 2] > height) != (hi[:, 2] > height)
    start = lo[crosses]
    step = hi[crosses]-start
    cut = start[:, :2]+step[:, :2]*((height-start[:, 2:])/step[:, 2:])
    projection = np.maximum(.001, ray@ray.T)
    radius = np.min(((cut@ray.T).max(axis=0)+ease)/projection, axis=1)
    return ray*radius[:, None]


def waist(figure, height, ease, indices=None):
    """Measure the top edge just above the hip bend in torso space."""
    if indices is None:
        indices = contour_edges(figure, figure.weights[:, 0] > .9)
    a = pi/2-np.arange(128)*tau/128
    ray = np.stack([np.cos(a), np.sin(a)], axis=1)
    xy = contour(figure.neutral[indices], ray, height, ease)
    return np.column_stack([xy, np.full(len(a), height)])


class Wrap:
    """A closed hip wrap. Follow the hips at its top and both thighs at the hem."""

    def __init__(self, root, figure, material, top, drop, *, fur=None):
        self.figure, self.level, self.drop = figure, top, drop
        self.fur = fur
        arms = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
        z = figure.neutral[:, 2]
        self.contact = (arms < .01) & (z > top-drop-.25) & (z < top+.127)
        self.drift = spring(figure.take, [[p.hip.x, p.hip.y, p.gust] for p in figure.take.poses])
        form = self.points(0)
        self.wrap = fabric_mesh('Hip wrap', form, material, root, thickness=.007)
        if fur:
            self.pile = Fleece(root, fur, form, 10409, .031, .00039, 123)

    def points(self, n):
        p = self.figure.poses[n]
        # The near thigh can rise above the hips in the bow. Sweep the
        # fabric down the torso, around the hip hinge and onto the thighs.
        # The centre of each ring follows an arc tangent to both lines.
        legs = np.array([(k-h)@p.spin for h, k, _ in p.legs.values()])
        down = unit(legs.mean(axis=0))
        up = np.array([0., 0., 1.])
        bend = np.arccos(np.clip(-down[2], -1., 1.))
        ahead = unit(down-up*down[2])
        radius = .136
        rise = radius*np.tan(.5*bend)
        dist = np.linspace(0., self.drop+.147, 44)
        run = dist-self.level+.937+rise
        angle = np.clip(run/radius, 0., bend)[:, None]
        c, s = np.cos(angle), np.sin(angle)
        head = (rise-radius*s-np.minimum(run[:, None], 0.))*up
        shoulder = radius*(1.-c)*ahead
        tail = np.maximum(run[:, None]-bend*radius, 0.)*down
        centre = np.array([0., .017, .937])+head+shoulder+tail
        normal = c*up-s*ahead
        # Carry the rest directions around the bend without extra twist.
        basis = np.eye(3)[:2]+ahead[None, :2, None]*((c-1.)*ahead+s*up)[:, None, :]
        skin = (self.figure.frames[n, self.contact]-p.origin)@p.spin
        z = self.figure.neutral[self.contact, 2]
        contour = self.envelope(skin, z, dist, centre, normal, basis)
        # Start at the back. Cut the two sides higher than the front.
        a = (pi/2-np.arange(128)*tau/128)[None, :]
        f = np.linspace(0., 1., 34)[:, None]
        sn, cs = np.sin(a), np.cos(a)
        hem = (.151 if self.fur else .025)*(cs*cs-.5)+.005*np.cos(9.*a)
        if self.fur:
            hem += .018-.014*sn**14
        length = self.drop-hem+.083*(1.-np.cos(bend))
        # As the raised thigh compresses the front, carry the dipped
        # waistline up to the original horizontal support ring.
        start = .065*np.maximum(0., -sn)**4*(1.-smooth((bend-.43)/.56)) if self.fur else 0.
        t = (start*(1.-f)+f*length)/dist[-1]*(len(dist)-1)
        i = t.astype(int)
        col = np.arange(t.shape[1])[None, :]
        pts = contour[i, col]+(contour[i+1, col]-contour[i, col])*(t-i)[:, :, None]
        lag = self.drift[n]-np.array([*self.figure.take.poses[n].hip[:2], self.figure.take.poses[n].gust])
        drift = (.139*lag[0], .139*lag[1]-.002*lag[2], .001*lag[2])
        return pts@p.spin.T+p.origin+f[:, :, None]**2*drift

    def envelope(self, skin, z, dist, centre, normal, basis):
        """Fit each ring to smooth supporting planes around both legs."""
        a = np.arange(48)*tau/48
        normals = np.stack([np.cos(a), np.sin(a)])
        t = pi/2-np.arange(128)*tau/128
        rays = np.stack([np.cos(t), np.sin(t)], axis=1)
        ray_distance = np.maximum(.001, rays@normals)
        supports = []
        for h, axis, origin, frame in zip(dist, normal, centre, basis):
            # Exclude the far end of the leg when the knee doubles back
            # alongside the abdomen. Adjacent rows give a soft transition.
            v = skin-origin
            margin = 6.*(v@axis)**2+21.*np.maximum(0., np.abs(z-self.level+h)-.32)**2
            support = np.maximum(.05, ((v@frame.T)@normals-margin[:, None]).max(axis=0))
            supports.append(np.min(support/ray_distance, axis=1))
        f = np.minimum(dist[:, None]/self.drop, 1.)
        pleat = np.cos(14*t-.61*f)+.63*np.sin(23*t+1.4*f)
        # The longer, pleated kilt needs more room over the forward knee
        # as the hem swings back through the recoil.
        ease = .006+.015*f+(.019 if self.fur else .021)*f**1.7
        ease = ease+(.001+.005*f)*pleat*(1. if self.fur else 1.72)
        distance = np.array(supports)+ease
        return centre[:, None, :]+(distance[:, :, None]*rays)@basis

    def pose(self, n):
        net = self.points(n)
        fit(self.wrap, net)
        if self.fur:
            self.pile.fit(net)
