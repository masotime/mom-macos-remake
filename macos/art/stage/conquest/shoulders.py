"""The fabrics framing Jafar, Tauron, Horus and Ariel in the mirror.

Sections run from the roll at the nape over the clavicles and down the
chest. Each successive turn has a bias, depth and edge of its own.
"""
from math import pi, tau

import numpy as np

from brocade import fabric_mesh, fit
from drape import unit
from filigree import skin_at
from scipy.ndimage import gaussian_filter1d
from clothwork import braid, brooch, closed, cloth, mantle, seat
from craft import surface


class Stock:
    """Tauron's velvet collar sits between the neck and the standing cape.

    Follow the turning throat at the top edge. Let the pattern open out
    to the chest, with the lower edge tucked beneath the shoulder yoke.
    The piping and the two gold branches travel on the same fabric.
    """
    def __init__(self, body, velvet, gold):
        self.body, self.velvet, self.gold = body, velvet, gold
        a = np.arange(128)*tau/128.
        s, c = np.sin(a), np.cos(a)
        front = np.maximum(0., -c)
        self.spokes = np.column_stack((s, c, np.zeros_like(s)))
        self.height = .782-.017*front-.115*front**2
        self.base = np.column_stack((.133*s, .17*c, 1.497-.083*front**2.71))
        self.ease = .0087+.00084*np.sin(15.*a)
        self.t = np.linspace(0., 1., 40)[:, None, None]

    def bind(self, player):
        self.throat = player.throat
        self.head = player.look.bvh
        self.scale = player.head.scale.x
        form = self.points(0)
        self.band = fabric_mesh('Velvet collar', form, self.velvet, self.body, thickness=.0045)
        row, col = np.indices((39, 128))
        u = abs(col-63.5)
        inlay = (row >= 16) & (row < 20) & (u >= 5.) & (u < 15.)
        inlay |= ((row < 20) & (u == 10.5)) | (u == 1.5)
        self.band.data.materials.append(self.gold)
        self.band.data.polygons.foreach_set('material_index', inlay.astype(np.int32).ravel())
        self.cord = closed(self.body, form[0], self.gold, .0037)

    def points(self, n):
        neck = self.throat.points(n).reshape(24, 64, 3)
        # Neck rows run from the right side towards the nape, whereas
        # the seam of the collar is at the back and runs the other way.
        u = (16.-np.arange(128)*.5) % 64
        i = u.astype(int)
        pose = self.throat.take.poses[n]
        rotation, eyes, _, _ = pose.matrices()
        # Pin the velvet under the jaw, allowing room for the beard
        # and gold cord. Neighbouring folds take up the slack as the
        # near shoulder comes up in the bow.
        from mathutils import Vector
        def edge_at(h):
            j = h.astype(int)
            def station(col):
                return neck[j, col]+(neck[j+1, col]-neck[j, col])*(h-j)[:, None]
            one = station(i)
            return one+(station((i+1)%64)-one)*(u-i)[:, None]+self.spokes*self.ease[:, None]

        h = self.height*23.
        for _ in range(2):
            head = (edge_at(h)-eyes)@rotation*1000./self.scale
            gap = []
            for p in head:
                point, normal, _, _distance = self.head.find_nearest(p)
                gap.append(normal.dot(Vector(p)-point))
            press = np.maximum(0., 11.64-np.array(gap))
            h -= .167*gaussian_filter1d(press, 4., mode='wrap')
        edge = edge_at(h)
        t = self.t
        form = edge+(self.base-edge)*(.62*t+.38*t*t)
        form[:, :, 2] = (edge+(self.base-edge)*t)[:, :, 2]
        return form

    def pose(self, n):
        form = self.points(n)
        fit(self.band, form)
        edge = np.vstack((form[0], form[0, :2]))
        points = np.column_stack((edge, np.ones(len(edge))))
        self.cord.data.splines[0].points.foreach_set('co', points.astype(np.float32).ravel())
        self.cord.data.update_tag()


class Scarf:
    """A soft wrap round Jafar's neck, carried by his shoulders and brooch."""

    def __init__(self, body, figure, linen, metal, shirt):
        self.figure = figure
        v = figure.neutral
        up = (v[:, 2] > 1.263)&(abs(v[:, 0]) < .295)
        self.faces = [f for f in figure.faces if up[f[0]]]
        indigo = cloth('Indigo', 0x231c38, .134)
        cotton = cloth('Muslin', 0xfff9f1, .163)
        shade = cloth('Ecru', 0xe1cfc1, .126)
        garnet = surface('Garnet enamel', (.244, .009, .007), .29, .423)
        # The dark underlayer is tucked into the front opening. Return
        # the sides under the veil, leaving just the white linen at back.
        az = np.linspace(-1.64, 1.64, 72)[None, :]
        down = np.linspace(0., 1., 21)[:, None]
        x = (.081+.037*down)*np.sin(az)
        y = -.001-(.1+.031*down)*np.cos(az)+.0031*np.sin(11.*az+down)
        z = 1.557-.151*down-.029*np.cos(az)
        fabric_mesh('Indigo neck', np.stack((x, y, z), axis=2), indigo,
                    body, thickness=.0042, closed=False, reverse=True)
        # Five sections follow each moving shoulder from the neck to the
        # deltoid. Leave the back low against the base of the skull.
        a = np.arange(144)[None, :]*tau/144.
        cs, sn = np.cos(a), np.sin(a)
        front, rear = np.maximum(0., cs), np.maximum(0., -cs)
        t = np.linspace(0., 1., 5)[:, None]
        pin = front**16
        x = (.099+.094*t)*sn
        y = .009-(.117+.028*t)*cs-.013*front-.014*pin*(1.-t)
        y -= (.028+.037*(1.-t))*rear**3
        z = 1.565-.059*t+.006*rear**2-.05*t*rear-.012*sn**2
        z -= (.104+.015*t)*front**2.56+.022*pin
        z += .0071*sn*(1.-t)+.0045*np.sin(6.*a+t)
        self.last = np.stack((x, y, z), axis=2)
        # Leave room for the lining at the nape and over the deltoid.
        self.ease = .0105+.004*rear**2+.013*sn**6
        self.out = unit(np.stack([sn, -cs, .56+1.81*sn**2+.106*rear], axis=-1))
        self.base = self.support(self.coat(shirt), .021)
        self.turns = []
        for j in range(3):
            u = np.linspace(.0, 1., 24)[:, None]
            step = np.clip(j*.313+.374*u+.024*np.sin(3.*a+2.*j), 0., 1.)
            fold = .0061*np.sin(pi*u)+.003*np.cos(5.*a+7.8*step)
            fold += .0022*np.sin(9.*a+3.9*step)+.0028*np.cos(17.*a+5.3*step)
            fold += .0026*np.sin(3.*pi*u)+.0015*j
            relief = self.out*fold[:, :, None]
            relief[:, :, 2] += .004*sn*np.cos(11.*step)+.004*np.sin(8.*a+3.*u)
            self.turns.append((step*4., relief))
        # A continuous lining connects the overlapping turns.
        self.turns.append((np.broadcast_to(np.linspace(0., 4., 24)[:, None], (24, 144)),
                           -.0029*self.out))
        self.veils = [fabric_mesh('Folded muslin', form, mat, body, thickness=.0034, reverse=True)
                      for form, mat in zip(self.points(0), (shade, linen, cotton, linen))]
        self.clasp = brooch(body, (0., 0., 0.), garnet, metal, .0405, .89)
        self.clasp.scale.z *= 1.095
        self.pose(0)

    @staticmethod
    def coat(v):
        from mathutils.bvhtree import BVHTree
        a = np.arange(v.shape[0]*v.shape[1]).reshape(v.shape[:2])
        b = np.roll(a, -1, axis=1)
        faces = np.stack([a[:-1], a[1:], b[1:], b[:-1]], axis=-1)
        return BVHTree.FromPolygons(v.reshape(-1, 3), faces.reshape(-1, 4))

    def support(self, tree, padding):
        lift = np.zeros(self.last.shape[:2])
        ease = np.broadcast_to(padding, lift.shape)
        for i, row in enumerate(self.last):
            for j, (p, d) in enumerate(zip(row, self.out[0])):
                gap = tree.ray_cast(p+.124*d, -d, .214)[3]
                if gap is not None:
                    lift[i, j] = max(.0, .124+ease[i, j]-gap)
        return lift

    def points(self, n):
        tree = skin_at(self.figure, self.faces, n)
        # The brooch fastens the cloth to the coat. The sides ride
        # over the shoulders as the arms lift.
        lift = np.maximum(self.base, self.support(tree, self.ease))
        support = gaussian_filter1d(lift, 2.64, axis=1, mode='wrap')
        support = gaussian_filter1d(support, .63, axis=0, mode='nearest')
        # Smoothing can press the outer seam into a raised shoulder.
        # Keep most of the peak while rounding off its sides.
        loss = np.maximum(0., lift-support-.004)
        support += gaussian_filter1d(loss, 1.06, axis=1, mode='wrap')
        net = self.last+self.out*support[:, :, None]
        for step, waves in self.turns:
            i = np.minimum(3, step.astype(int))
            j = np.arange(net.shape[1])
            yield net[i, j]+(net[i+1, j]-net[i, j])*(step-i)[:, :, None]+waves

    def pose(self, n):
        forms = list(self.points(n))
        for ob, form in zip(self.veils, forms):
            fit(ob, form)
        # Follow the breadth of the folds, avoiding the small ripples
        # that run across a single turn. The fastener bridges all three.
        ridge = [v[4:18, [-1, 0, 1]].mean(axis=(0, 1)) for v in forms[:3]]
        seat(self.clasp, ridge[1], ridge[0]-ridge[2], .0119)


def hood(body, wool, suede, linen):
    """Horus has let his hood down. The folded peak rests over the nape
    and the roll dips into the silver clasp at the front of the neck.
    """
    silver = surface('Silver', (.774, .763, .793), .281, .775, grain=137, depth=.00019)
    agate = surface('Moonstone', (.562, .713, .843), .176, .277, glow=.113)
    mantle(body, [(1.546, .098, .103, .009, .068), (1.498, .135, .128, .004, .052),
                  (1.45, .148, .136, .001, .054)], linen, linen, fold=.0014)
    a = np.arange(144)[None, :]*tau/144
    cs, sn = np.cos(a), np.sin(a)
    t = np.linspace(0., 1., 73)[:, None]
    front = np.maximum(0., -cs)
    rear = np.maximum(0., cs)
    # The opening has to span the shirt. Broaden each successive fold
    # over the shoulders, leaving the outer crease below the fastening.
    ripple = .0027*np.sin(6*a+3.2*t+.296)+.0017*np.sin(14.*a+4.1*t)
    u = t+.045*np.cos(a*3.+3.*t)+.018*np.cos(8.*a)-.031*sn
    roll = .0085*np.cos(5.*pi*u)+.0029*np.sin(9.*pi*u+.66)
    bulge = ripple+roll*(1.-.454*front**8)
    w = .111+.093*t+.012*np.sin(pi*t)+.75*bulge
    w += .028*t*sn**6
    d = .137+.051*t+.013*np.sin(pi*t)+bulge
    x = w*sn
    y = .012-.014*front**2+d*cs
    z = 1.563-.074*t-.099*front**2-.077*t*front**3
    z += .016*rear-.071*t*rear**3+.64*bulge+.004*np.sin(4.*a-1.8*t)
    z += .016*t*sn**8-.019*front**6*(1.-t)
    # At the shoulder let the roll turn under the linen sleeve cap.
    # Bringing the fore and aft quarters together hides the seam
    # when he lifts the arm all the way past his ear.
    pinch = np.clip((abs(sn)-.75)/.25, .0, 1.)
    x *= 1.-.181*pinch*t**1.56
    y *= 1.-.281*pinch*t**1.56
    form = np.stack((x, y, z), axis=2)
    fabric_mesh('Folded hood', form, wool, body, thickness=.008)
    closed(body, form[0], suede, .0046)
    closed(body, form[-1], suede, .0028)
    # A round silver pin comes through the lip of the turned hood.
    from craft import ellipsoid
    at = form[10, 72]+[0., -.010, -.009]
    for side in (-1, 1):
        hem = form[0, 72+side*np.arange(14)]
        chain = hem+[0., -.0035, .004]
        # Turn the silver cord under the rolled binding at each end.
        chain[-6:, 1] += .010*np.linspace(0., 1., 6)
        chain[-6:, 2] -= .011*np.linspace(0., 1., 6)
        bridge = np.linspace(at+[side*.0015, -.001, .013], chain[0], 6)
        braid(body, np.vstack([bridge[:-1], chain]), silver, .00184)
    ellipsoid('Bail', at+[0., -.001, .019], (.004, .0047, .0069), silver, body, n=16)
    stone = brooch(body, at, silver, agate, .0167, spokes=18)
    stone.scale.z *= 1.263
    stone.rotation_euler.x = -.347
    return silver


def folds():
    """Carry the crossing folds over the shoulders and round the nape."""
    a = np.arange(192)[None, :]*tau/192.
    t = np.linspace(0., 1., 64)[:, None]
    sn, cs = np.sin(a), np.cos(a)
    front = np.maximum(0., -cs)
    for side in (-1, 1):
        # Both folds share a sloping shoulder. At each height, put
        # the ivory silk a hand's breadth below the mint at one end,
        # and let the folds trade places at the opposite shoulder.
        z = 1.525-.093*t-(.078+.008*t)*front**3-.026*sn**2
        z += side*sn*front*.072+.0032*np.sin(4.*a+3.2*t)
        z -= .032*t*np.maximum(.0, cs)**2
        u = t+.038*np.sin(5.*a-1.41*t)+.083*side*sn
        fold = .0034*np.sin(4.3*pi*u+sn)+.0013*np.sin(8.6*pi*u+.471)
        fold += .0022*np.sin(11.*a-t*4.3)
        level = (1.556-.041*front-z)/.176
        offset = .0086*(1.+side)
        w = .091+.107*level+.022*sn**2+.771*fold+offset
        d = .092+.061*level+.011*front+.771*fold+offset
        # Leave a channel under the folds at the nape for the short braid.
        d += .0092*np.maximum(0., cs)**1.46
        drape = np.stack((w*sn, .019+d*cs, z), axis=2)
        yield drape


def plait_support():
    """Support the braid against the actual shoulder folds.

    Build a depth map in the chest frame. The top of the wrap curls
    over, so several layers can be present at a single height. Only
    the outermost layer on the braid's side supports the hair.
    """
    from scipy.ndimage import grey_dilation, gaussian_filter, map_coordinates
    spacing = .003
    origin = np.array([-.24, 1.227])
    height = np.zeros((161, 151))
    cloth = np.vstack(list(folds())).reshape(-1, 3)
    at = np.rint((cloth[:, (0, 2)]-origin)/spacing).astype(int)
    np.maximum.at(height, tuple(at.T), -cloth[:, 1])
    # Allow space for the diameter of the plait. Round the top of
    # the support so the free length drapes over the edge of the silk.
    k = np.arange(-22., 23.)*spacing
    height = grey_dilation(height, structure=-20.*k[:, None]**2)
    height = grey_dilation(height, structure=-13.*k[None, :]**2)
    height = gaussian_filter(height, 1.93)
    def support(x, z):
        coords = np.stack((x-origin[0], z-origin[1]))/spacing
        return map_coordinates(height, coords, order=1, mode='nearest')+.0207
    return support


def fichu(body, mint, linen, gold, trim):
    a = np.arange(192)[None, :]*tau/192.
    sn, cs = np.sin(a), np.cos(a)
    shell = list(folds())
    for side, drape in zip((-1, 1), shell):
        fabric_mesh('Crossed fichu', drape, mint if side < 0 else linen,
                    body, thickness=.0045)
        radial = np.stack((sn, cs, np.zeros_like(cs)), axis=-1)[0]
        for row, material, radius in [(0, mint, .0041), (3, trim, .00132), (-1, mint, .0032)]:
            line = drape[row]+.0027*radial
            closed(body, line, material, radius)
        # One continuous undulating gold thread is visible on the mint.
        if side < 0:
            edge = 17.+8.41*np.sin(17.*a[0]+.72)
            k = edge.astype(int)
            j = np.arange(len(k))
            thread = drape[k,j]+(edge-k)[:,None]*(drape[k+1,j]-drape[k,j])
            closed(body, thread+.003*radial, gold, .00221)
    return shell
