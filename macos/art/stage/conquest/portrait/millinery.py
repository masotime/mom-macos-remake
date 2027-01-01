"""Wound linen, knotted court silk and two recurved fans of blue plumes."""
from math import pi

import numpy as np

from brocade import fabric_mesh, fit
from craft import ellipsoid, lathe, link, strands, subdiv, surface
from drape import unit
from regalia import spring
from .circlets import rim
from .sitter import gate


def turban(head, c):
    white = c.index == 4
    colors = ((.614, .527, .489), (.441, .375, .337), (.842, .731, .651)) if white else (
        (.384, .006, .009), (.175, .001, .006), (.532, .018, .013))
    silks = [surface('Twill', color, .627, sheen=.135, grain=438, depth=.00037, bruise=.164)
           for color in colors]
    # The base is fully lined up to the crown. Draw each separate length
    # of fabric on a bias over it, picking up the folded selvage on the way.
    shape = [(15., 73., 91.), (27., 88., 112.), (54., 96., 116.), (83., 91., 112.),
           (111., 74., 89.), (129., 43., 56.), (138., 0., 0.)]
    if white:
        shape[-3:] = [(111., 79., 99.), (132., 57., 68.), (145., 0., 0.)]
    else:
        shape = [(h, w*.937, d*.973) for h, w, d in shape]
    lining = subdiv(lathe('Lining', (0., .071, 0.), np.array(shape)*.001, silks[1], head, n=96), 1)
    for point in lining.data.vertices:
        x, y, z = point.co
        forward = gate(-y, -.01, .093)
        point.co.z += forward*(.023 if white else .04)*float(gate(z, .118, .016))
        point.co.x *= 1.042 if white else .978
        point.co.y *= 1.011 if white else .963
    a = np.linspace(-pi, pi, 168, endpoint=False)[None, :]
    t = np.linspace(-1., 1., 25)[:, None]
    sn, cs = np.sin(a), np.cos(a)
    for j in range(8):
        # Higher turns cross under the lower broad diagonal in front.
        h = 35.+j*13.2
        tilt = (5.1, -10., 15., 24., -19., 15., -14., 7.)[j]
        if white and j in (2, 3):
            h -= 7.
        w = (17.5 if white else 14.7)*(1.+.138*np.cos(3.*a+j))
        field = t*w
        if white:
            z = h+tilt*sn+7.37*np.sin(2.*a+j)*np.sin(a*.5)**2+field+11.7*cs*np.exp(-j*.21)
            z -= 14.8*(1.-cs)*np.exp(-j*.37)
            if j == 2:
                z += 13.*sn-3.2*cs
        else:
            z = h+22.*cs-7.1*(1.-cs)+tilt*.27*sn-14.*sn*sn+field+11.7*cs*np.exp(-j*.317)
        u = t+.162*np.sin(a*4.+j)
        pleats = (1.86*np.sin(6.33*u+np.sin(a*2.-.3*j))+.73*np.cos(14.8*u-a)
                + .47*np.sin(24.7*u+a*5.+j*4.)+.23*np.cos(33.*u+6.*a))
        fold = 6.94*(1.-t**4)+pleats+1.9*np.cos(5.*a+2.3*j+t)
        if white and j == 2:
            fold += 8.42*cs**3
        width = 101.1 if white else 84.
        breadth = 118. if white else 109.
        dome = np.sqrt(np.clip(1.-((z-62.)/92.)**2, .009, 1.))
        x = (width*dome+fold)*sn
        y = 71.-(breadth*dome+fold)*cs
        z -= np.clip(z-143., 0., 54.)*.91
        z += 2.6*np.sin(2.*a+j*.6)*gate(z, 105., 146.)
        fabric_mesh('Crossed fold', np.stack((x, y, z), axis=2)*.001,
                    silks[(1, 0, 2, 0, 1, 0, 2, 0)[j]], head, thickness=.0023)
    if white:
        # The gathered top faces the camera in the surrender. Cross
        # two bias pleats over it and tuck the edges into the last turn.
        u = np.linspace(0., 1., 57)[:, None]
        x = (1.-u)*74.*sn
        y = 71.-(1.-u)*87.*cs
        crest = np.sin(5.*a+u*3.)+np.sin(11.*a-u*5.)*.53
        z = 150.4-26.*(1.-u)**2+crest*np.sin(pi*u)*2.46
        z += 1.57*np.sin(x*.186+y*.062)+.61*np.sin(x*.177+y*.203)
        fabric_mesh('Crossed crown', np.stack((x, y, z), axis=2)*.001,
                    silks[0], head, thickness=.0025)
    else:
        # The topmost turns gather across the crown. Stagger their
        # creases so the back of the headdress reads as folded silk.
        u = np.linspace(0., 1., 47)[:, None]
        x = (1.-u)*72.*sn
        y = 71.-(1.-u)*88.*cs
        folds = np.sin(8.*a+u*3.)+np.sin(17.*a-u*7.)*.58
        z = 144.-34.*(1.-u)**2+folds*np.sin(pi*u)*3.16+sn*3.*(1.-u)
        fabric_mesh('Gathered crown', np.stack((x, y, z), axis=2)*.001, silks[0],
                    head, thickness=.0024)
    if white:
        gem = surface('Garnet', (.388, .0017, .008), .099, .57, glow=.023)
        centre = link('Red seal', pos=(.001, -.061, .055), rot=(.09, .083, -.044), parent=head)
        ellipsoid('Bezel', (0, 0, 0), (.0104, .00711, .0157), c.metal, centre)
        ellipsoid('Garnet', (0., -.0027, 0.), (.0093, .00647, .0142), gem, centre)
        return silks[2]


def clear_crown(form, look, gap):
    """Keep an asymmetric cut outside the actual scalp, in millimetres."""
    origin = np.array([0., 74., 25.])
    ray = form-origin
    dist = np.linalg.norm(ray, axis=-1)
    direction = ray/dist[:, :, None]
    contact = np.array([look.bvh.ray_cast(origin, d)[3] for d in direction.reshape(-1, 3)])
    spare = contact.reshape(dist.shape)+gap-dist
    return form+direction*(.5*(spare+np.hypot(spare, 1.23)))[:, :, None]


def court(head, c, look):
    # Construct a soft folded cap above a comparatively stiff gold band.
    blue = surface('Cobalt silk', (.018, .013, .117), .69, .03, sheen=.16, grain=207, depth=.00119)
    red = surface('Crimson', (.386, .006, .007), .463, .12, grain=324, depth=.00029)
    a = np.linspace(-pi, pi, 147, endpoint=False)[None, :]
    t = np.linspace(0., 1., 57)[:, None]
    sn, cs = np.sin(a), np.cos(a)
    base = 26.1+16.2*cs-1.4*sn**2
    # The silk folds over the band on his right, then comes back on
    # itself. Profile the two sides separately to leave a low pocket
    # at one temple and a rounded ridge over the other.
    from regalia import path
    z, r, d, sag, offset = path([
        (29., 82., 102., .0, 0.), (42., 84., 101., 1., 0.),
        (55., 85., 100., 4., -2.), (58., 96., 105., 12., -8.),
        (75., 104., 111., 17., -4.), (91., 99., 109., 17., 2.),
        (108., 84., 99., 14., 6.), (119., 68., 82., 9., 9.),
        (123., 46., 54., 8., 12.), (120., 25., 33., 4., 12.),
        (125., 0., 0., 0., 13.)], len(t)).T[:, :, None]
    fold = (3.23*np.sin(a*6.+3.8*t)+4.27*np.cos(4.*a-6.*t)
           +2.82*np.cos(16.*t-3.*a)+2.11*np.cos(11.*a+1.47*t))*np.sin(pi*t)**.69
    lip = np.exp(-((t-.388)/.146)**2)*np.maximum(-sn, .0)**2
    x = (r+fold+6.7*lip)*sn+offset
    y = 73.-(d+fold)*cs-7.*lip
    z = z+sag*sn+gate(t, .46, .0)*(base-25.)-8.*lip
    z += (3.16*np.cos(3.*a+7.*t)+1.41*fold)*np.sin(pi*t)
    z -= 7.81*np.exp(-((t-.721)/.142)**2)*np.maximum(-sn, .0)**2
    silk = clear_crown(np.stack((x, y, z), axis=2), look, 4.96)
    fabric_mesh('Court silk', silk*.001, blue, head, thickness=.00231)
    for index, (lo, hi, material) in enumerate([(-4., 29., red), (1., 24., c.metal)]):
        v = np.linspace(0., 1., 13)[:, None]
        x = (84.6+1.97*v+1.63*index+.842*np.sin(pi*v))*sn
        y = 73.-(102.1+1.32*v+1.67*index+1.16*np.sin(pi*v))*cs
        z = base+lo+(hi-lo)*v
        rows = clear_crown(np.stack((x, y, z), axis=2), look, 4.311+index*2.1)
        fabric_mesh('Binding', rows*.001, material, head, thickness=.0025)
        if index:
            for line in (rows[0], rows[-1]):
                rim(head, 'Rolled hem', np.vstack((line, line[:2])), 1.27, c.metal)
    for s in (-1., 1.):
        ellipsoid('Knot', (s*.078, .117, .034), (.012, .013, .014), red, head, n=20)
    return red


def shells(head, c):
    for side in (-1., 1.):
        v = np.linspace(0., 1., 13)[:, None]
        u = np.linspace(-1., 1., 17)[None, :]
        x = side*(23.+60.*v)+0.*u
        y = -61.+41.*v-11.*v*(1.-v)-8.*(1.-u*u)
        z = 91.2+19.*v+u*28.*(1.-v**1.69)
        points = np.stack((x, y, z), axis=2)
        fabric_mesh('Winged setting', points*.001, c.metal, head, closed=False, thickness=.004)
        for edge in (points[:, 0], points[:, -1]):
            rim(head, 'Gold edge', edge, 2.11, c.gimp)


def plume(parent, mat, rib, rng, length, height, fall, width):
    # Crescent centreline. The quill rises out of its setting before the
    # weight of the vane takes the tip back down to the line of the ear.
    t = np.linspace(.0, 1., 58)
    a = t*rng.uniform(1.368, 1.789)
    x = length*np.sin(a)
    y = rng.uniform(-7., 53.)*t+15.*np.sin(3.7*t)
    z = height*np.sin(2.36*t)-fall*t**2.21+3.4*np.sin(5.63*t)
    line = np.column_stack((x, y, z))
    w = width*np.sin(pi*t)**.656*(1.191-.38*t)
    across = unit(np.cross(np.gradient(line, axis=0), (rng.uniform(-.69, .67), -1., rng.uniform(-.52, .47))))
    u = np.linspace(-1., 1., 11)
    cuts = np.ones((len(t), len(u)))
    for _ in range(29):
        j = rng.integers(6, 56)
        cuts[j] -= rng.uniform(.21, .74)*np.clip(u*rng.choice([-1., 1.]), 0., 1.)**1.5
    fan = w[:, None]*u[None, :]*cuts
    p = line[:, None, :]+across[:, None, :]*fan[:, :, None]
    p[:, :, 1] += u*u*w[:, None]*.47
    tangent = unit(np.gradient(line, axis=0))
    p += tangent[:, None, :]*(abs(fan)*.94)[:, :, None]
    fabric_mesh('Sapphire vane', p*.001, mat, parent, closed=False, thickness=.00047)
    rim(parent, 'Quill', line, 1.02, rib)
    barbs = []
    for j in range(3, 56):
        for side in (-1, 1):
            sample = p[j, 5+side*np.arange(6)]-[0., .42, 0.]
            # Stray barbs part around the worn nicks in the outer edge.
            sample[3:] += np.linspace(.0, 1., 3)[:, None]*(tangent[j]*rng.uniform(2., 12.)
                                + side*across[j]*rng.uniform(-1., 4.))
            barbs.append([(*pt, .82-.148*k) for k, pt in enumerate(sample*.001)])
    strands('Vane ridges', barbs, .000347, rib, parent, res=1, sides=0)


class Dress:
    def __init__(self, head, take, c, look):
        self.parts = []
        self.tails = []
        self.veils = []
        self.poses = take.poses
        self.scale = head.scale[0]
        if c.index == 3:
            red = court(head, c, look)
            target = []
            for p in take.poses:
                neck, _, body, _ = p.matrices()
                down = np.array([-.007*p.gust, .011*p.gust, -1.])@body@neck
                target.append(down)
            self.gravity = spring(take, target, 64., 9.)
            for s in (-1., 1.):
                panel = fabric_mesh('Silk streams', self.stream(s, 0), red, head, closed=False,
                                  thickness=.0017)
                self.tails.append((panel, s))
        else:
            silk = turban(head, c)
            if c.index == 4:
                for side in (-1., 1.):
                    veil = fabric_mesh('Head veil', self.veil(side, 0), silk, head,
                                       closed=False, thickness=.0033)
                    self.veils.append((veil, side))
        if c.index == 2:
            shells(head, c)
            self.plumes(head, take)

    def plumes(self, head, take):
        rng = np.random.default_rng(3531)
        mats = [surface('Lapis', color, .472, .19, sheen=.21) for color in (
            (.011, .022, .216), (.017, .055, .411), (.036, .018, .221),
            (.041, .169, .643), (.039, .087, .329))]
        target = np.array([[p.gust, p.neck.x, p.neck.y] for p in take.poses])
        following = spring(take, target, 166., 11.4)
        self.sway = (following-target)*np.array([.041, .526, .614])
        self.sway += target*np.array([.009, .01, .0])
        for side in (-1., 1.):
            for j in range(22):
                u = j/21.
                pivot = link('Sapphire spray', pos=(side*.064, -.022+.004*j, .102-.0017*j),
                           parent=head)
                pivot.scale.x = side
                length = rng.uniform(98., 116.)-19.*u
                h = 42.-19.*u+rng.uniform(-11., 10.)
                fall = 41.+85.*u+rng.uniform(-25., 22.)
                plume(pivot, mats[(j*3)%5], mats[(j+1)%5], rng, length, h, fall,
                      rng.uniform(11.7, 18.3))
                self.parts.append((pivot, side, u))

    def stream(self, side, n):
        """Two bias-cut drops pinned under the binding behind the ears."""
        k = self.gravity[n]
        t = np.linspace(0., 1., 49)[:, None]
        u = np.linspace(-1., 1., 25)[None, :]
        phi = 9.*t+.5*side+1.36*k[0]
        width = .008+.029*gate(t, .0, .24)+.009*t
        hem = .009*gate(t, .57, .92)*np.cos(3.5*u+phi)
        # Open from a gathered knot into a broad, pleated end. The first
        # fold clears the ear. The lower folds turn onto the back.
        roll = .71+.64*gate(t, .21, .84)
        pleat = (.0059*np.cos(7.65*u+1.7*t)+.0027*np.sin(14.9*u+phi))*gate(t, .01, .2)
        x = .077+.02*gate(t, .0, .41)+.014*t*t+.009*t*np.sin(phi)
        y = .117+.015*gate(t, .0, .52)+.066*gate(t, .49, 1.)+.0035*np.sin(2.*phi)
        x = side*(x+u*width*np.sin(roll)+pleat*np.cos(roll))+k[0]*.063*t**1.5
        y = y-u*width*np.cos(roll)+pleat*np.sin(roll)+k[1]*.079*t**1.6
        z = .036-.242*t+.012*t**3*abs(u)+hem+.003*u
        R, eye, _, _ = self.poses[n].matrices()
        local = np.stack((x, y, z), axis=2)
        # Below the ear the folded end beds on the shoulder blade. It
        # can slide a little with the head, but never stands out behind it.
        tip = np.stack([side*(.119+width*u+.008*t)+k[0]*.012,
                      .056+.091*gate(t, .447, .975)+pleat+.013*u-.047*u*u*t*t,
                      1.681-.251*t+hem-.013*u], axis=-1)
        w = gate(t, .307, 1.)[:, :, None]
        return local*(1.-w)+w*((tip-eye)@R/self.scale)

    def veil(self, side, n):
        """Pin the upper edge to the turban and tuck the ends into the wrap."""
        R, eye, _, _ = self.poses[n].matrices()
        t = np.linspace(.0, 1., 51)[:, None]
        u = np.linspace(-1., 1., 33)[None, :]
        roll = .004*np.sin(7.7*u+3.*t)+.0028*np.cos(11.6*u+t)
        x = .079+.013*np.sin(3.75*t)+.011*u+roll
        x += .0042*np.sin(8.6*t+u)-.025*(1.-t)**7
        y = .065-.051*t+(.046+.012*t)*u+.009*np.sin(5.*u-5.*t)
        z = .049-.234*t+.005*u+.0026*np.cos(11.*u)
        y -= .011*gate(t, .26, .0)
        x -= .005*gate(t, .22, .0)
        at = np.stack((x*side, y, z), axis=2)
        # Fold round the sides of the beard before letting the muslin
        # turn onto the collar. Give the chin room in the deep bow.
        edge = np.stack((side*(.086+.023*u+roll-.014*t),
                        -.069-.033*t+.054*u+roll,
                        1.591-.174*t+.035*u+.023*t**4), axis=2)
        f = gate(t, .231, .964)[:, :, None]
        return at+f*((edge-eye)@R/self.scale-at)

    def pose(self, n):
        for panel, side in self.veils:
            fit(panel, self.veil(side, n))
        for panel, side in self.tails:
            fit(panel, self.stream(side, n))
        if self.parts:
            air, tilt, lean = self.sway[n]
            for plume, side, u in self.parts:
                f = .61+.48*u
                plume.rotation_euler = (tilt*f-.119+.154*u, (air-side*lean)*f, side*(air*f+.581*u-.37))
