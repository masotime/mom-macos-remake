"""Freya's amber hair, beadwork, fur and two articulated falcon wings."""
from math import cos, pi, sin, tau
from random import Random

from mathutils import Matrix
import numpy as np

from anatomy import smooth, turn
from blocking import FPS
from brocade import fabric_mesh, fit
from craft import cord, ellipsoid, grid, lathe, link, subdiv, surface
from filigree import BeadedCollar
from drape import unit
from plumage import vane
from regalia import Bands, Fleece, Wrap, spring
from tresses import lustre


def waves(look, length):
    """Long hair turns over the ears and behind both shoulders."""
    rng = Random(335)
    for side in (-1, 1):
        # Sweep from the part to a broad wave that turns over the ear.
        for i in range(111):
            u = (i+rng.random())/111.
            h = rng.uniform(-3., 4.)
            jitter = rng.uniform(-5., 5.)
            y = -18.+123.*u**1.47
            z = np.interp(y, [-16., -8., 5., 19., 44., 78.], [52., 68., 85., 96., 106., 112.])
            part = -26.+14.*u
            end = length*rng.uniform(.89, 1.16)
            x = 87.+jitter+6.*u
            depth = 47.+.78*y
            yield [(part, y+1., z+6.),
                   (part+side*(10.+7.*u), y-14., min(z+22., 117.)+h),
                   (side*(29.+12.*u), y-10., 105.+13.*u-13.*(1.-u)**3+h),
                   (side*(64.+14.*u), max(10., y+13.), 77.+h-14.*u),
                   (side*(x-6.), depth, 41.+h),
                   (side*(x+2.), depth+12., -39.+jitter),
                   (side*(x+4.), depth+4., -119.+jitter),
                   (side*(x+29.), depth+19., -191.+h),
                   (side*(x+44.), depth+59., -end)]
        # Fill the temple with a return behind the post of the earring.
        for i in range(44):
            u = (i+rng.random())/44.
            x = -26.+(68.*side+26.)*u
            z = 51.+11.*sin(1.14*pi*u)-16.*u**3
            y = look(x, z)
            k = rng.uniform(-4., 4.)
            d = 20.*u+k
            yield [(x, y+2., z),
                   (x+side*12., y-6., z+14.-21.*u),
                   (side*(47.+25.*u), -7.+d, z+22.-34.*u),
                   (side*(74.+6.*u), 23.+d, 61.-49.*u),
                   (side*83., 55.+d, 19.-39.*u),
                   (side*(93.+k), 73.+d, -46.+k),
                   (side*(95.+k), 68.+d, -103.+k),
                   (side*(127.+k), 75.+d, -179.+k),
                   (side*(154.+k), 111.+d, -length*(.77+.21*u))]
        # Two sweeps come out of the part. The long right sweep opens
        # over the ruby earring. The short left one crosses the temple.
        for i in range(34):
            t = (i+rng.random())/34.
            h = rng.uniform(-3., 3.)
            x = -15.+6.*t
            root = (x, -13.+10.*t, 56.+22.*t+h)
            if side == 1:
                yield [root, (-3.+7.*t, -39.+8.*t, 76.+20.*t+h),
                       (35.+12.*t, -36.+5.*t, 39.+38.*t+h),
                       (76.+12.*t, 22.+16.*t, 13.+41.*t+h),
                       (88.+11.*t, 68.+18.*t, 2.+33.*t+h),
                       (97.+10.*t, 85.+21.*t, -29.+41.*t+h),
                       (106.+4.*t, 66.+18.*t, -79.+21.*t+h),
                       (143.+12.*t, 68.+24.*t, -147.+12.*t),
                       (184.+17.*t, 113.+24.*t, -length*(.77+.08*t))]
            else:
                yield [root, (-36.+3.*t, -34.-4.*t, 67.+19.*t+h),
                       (-61.-3.*t, -26.-3.*t, 39.+31.*t+h),
                       (-81.-10.*t, 12.+13.*t, 8.+34.*t+h),
                       (-90.-10.*t, 54.+11.*t, -5.+21.*t+h),
                       (-99.-11.*t, 74.+17.*t, -34.+17.*t+h),
                       (-110.-14.*t, 88.+17.*t, -90.+21.*t+h),
                       (-138.-16.*t, 95.+17.*t, -154.+12.*t),
                       (-156.-14.*t, 124.+26.*t, -length*(.81+.09*t))]
        # Layered back of the head. These ends are free to lift in the gust.
        for i in range(62):
            q = (i+rng.random())/62.*pi*.5
            x, y = side*sin(q), cos(q)
            z = 112.*y
            k = rng.uniform(-6., 9.)
            j = rng.uniform(-7., 8.)
            yield [(x*74., 68.+k, z-8.), (x*79., 83.+k, z+7.+j),
                   (x*87., 110.+k, z+10.+j), (x*96., 99.+81.*y+k, z*.68+6.+j),
                   (x*101., 105.+85.*y+k, 26.+j), (x*111., 97.+109.*y+k, -46.+j),
                   (x*115., 105.+103.*y+k, -115.+j), (x*143., 114.+106.*y+k, -194.+j),
                   (x*148., 121.+124.*y+k, -length*rng.uniform(.89, 1.18))]


def forelocks():
    """Shorter waves turn away from the eyes and back in at the jaw."""
    rng = np.random.default_rng(9041)
    for side, count in ((-1., 122), (1., 78)):
        for i in range(count):
            t = i/count
            z = rng.uniform(-4., 4.)
            u = 5.8*sin(13.6*t)+rng.uniform(-2., 2.)
            x = -21.+9.*t
            length = 43.*t+14.*sin(8.71*t)
            # A low part on her left and a shorter return at the
            # opposite temple leave the dangling ear wires visible.
            if side < 0.:
                line = [(x, -11.+12.*t, 57.+23.*t),
                        (-45., -38.+6.*t, 68.+22.*t),
                        (-61.-11.*t, -30.+17.*t, 47.+21.*t),
                        (-79.-14.*t, -18.+27.*t, 16.+31.*t),
                        (-78.-17.*t, 4.+10.*t, -22.+18.*t),
                        (-69.-14.*t, 6.+16.*t, -49.+.39*length),
                        (-79.-5.*t, 14.+17.*t, -84.+.62*length),
                        (-82.-5.*t, 11.+22.*t, -124.+.87*length),
                        (-61.-26.*t, -8.+16.*t, -165.+length)]
            else:
                line = [(x, -11.+4.*t, 58.+17.*t),
                        (3., -35.+9.*t, 74.+9.*t),
                        (36.+6.*t, -34.+16.*t, 42.+22.*t),
                        (67.+10.*t, -6.+19.*t, 16.+18.*t),
                        (79.+6.*t, 32.+8.*t, -4.+21.*t),
                        (79.+6.*t, 37.+6.*t, -33.+.38*length),
                        (68.+8.*t, 20.+7.*t, -68.+.52*length),
                        (53.+14.*t, 3.+8.*t, -103.+.76*length),
                        (60.+19.*t, -8.+19.*t, -148.+length)]
            strand = np.asarray(line)
            e = np.linspace(0., 1., 9)
            strand[:, 0] += e*(u+5.42*np.sin(14.3*e+t*7.4))
            strand[:, 1] += e*(3.76*np.cos(11.8*e+t*11.9)+.68*u)
            strand[:, 2] += z+e*4.12*np.cos(t*47.)
            yield strand


def earrings(head, c, look):
    red = surface('Ruby', (.643, .003, .036), .23, .299, glow=.046)
    blue = surface('Lapis', (.012, .173, .968), .21, .266, glow=.122)
    for side in (-1, 1):
        # Locate the fleshy lower lobe on each side of the actual head.
        lobe = look.bvh.ray_cast((137.*side, 78., -36.8), (-side, 0., 0.))[0]
        hook = link('Ear wire', pos=lobe*.001, rot=(0., 0., side*.644), parent=head)
        ellipsoid('Setting', (0., -.001, 0.), (.0064, .005, .0063), c.gimp, hook, n=16)
        cord('Wire', [(0., .006, .003), (0., -.001, 0.), (0., -.012, -.011)], .0018, c.gimp, hook)
        pivot = link('Drop', pos=(0., -.012, -.011), parent=hook)
        for j in range(3):
            ellipsoid('Ruby', (0., 0., -.012*j), (.0074, .007, .0074), red, pivot, n=18)
        for h in (-.032, -.078):
            ellipsoid('Cap', (0., 0., h), (.0082, .0082, .0033), c.gimp, pivot, n=16)
        lathe('Lapis drop', (0., 0., -.079), [(0., .004, .004), (.006, .009, .009),
              (.039, .007, .007), (.05, .003, .003)], blue, pivot, n=12)
        yield pivot


def plumb(take, stiffness, drag, wind):
    """Damped pendulum, integrated in the plane of the bow."""
    velocity = 0.
    swing = []
    for j in range(-24, take.count*4):
        p = take.place(max(0., j/(4*FPS)))
        aim = -p.spine.x-p.neck.x
        if j == -24:
            tilt = aim
        velocity += ((aim-tilt)*stiffness-drag*velocity+wind*p.gust)/(4*FPS)
        tilt += velocity/(4*FPS)
        if j >= 0 and j%4 == 0:
            swing.append(tilt)
    return take.settle(swing)


def hang(take, curl):
    """Bend the loose ends away from the ear wires on a bow.

    The short curl retains its side-to-side spring. Distribute gravity
    over the five free spans, so the strands by the brow hold their
    set while the tips fall clear of the lapis drops and beadwork.
    """
    motion = np.stack([curl.points(n) for n in range(take.count)])
    swing = np.asarray(plumb(take, 196., 18.2, .58))
    angle = swing[:, None, None]*np.array([.16, .39, .65, .82, 1.])
    sn, cs = np.sin(angle), np.cos(angle)
    dy, dz = np.diff(motion[:, :, 3:, 1:], axis=2).transpose(3, 0, 1, 2)
    bent = np.stack((dy*cs-dz*sn, dy*sn+dz*cs), axis=3)
    motion[:, :, 4:, 1:] = motion[:, :, 3:4, 1:]+np.cumsum(bent, axis=2)
    return motion


class Earrings:
    def __init__(self, head, take, c, look):
        self.pendants = list(earrings(head, c, look))
        self.swing = plumb(take, 167., 13.4, .62)

    def pose(self, n):
        for drop in self.pendants:
            h = drop.parent.rotation_euler.z
            drop.rotation_euler = (self.swing[n]*cos(h), -self.swing[n]*sin(h), .0)


class Beadwork(BeadedCollar):
    """A five-strand collar seated on the moving neck and shoulders.

    Start at the short green strand against the nape. Walk down the
    breastbone and over the shoulders at right angles to the preceding
    strand. Each course follows its own length of gold thread.
    """
    counts = (37, 39, 42, 46, 50)
    radius = .00593
    offset = .00741
    step = .01291

    def __init__(self, body, figure, gold):
        from filigree import shoulders, skin_at
        self.figure = figure
        self.faces = shoulders(figure)
        a = np.arange(161)*tau/161.
        cs, sn = np.cos(a), np.sin(a)
        d = .5*(1.-cs)
        z = 1.497+.016*np.sqrt(d)+.023*d+.011*sn**2
        self.first = np.stack([.061*sn, .012-.064*cs, z], axis=1)
        slope = .416+1.138*sn**2+.49*d
        self.aim = unit(np.stack([sn, -cs, slope], axis=1))
        self.lower = unit(np.stack([slope*sn, -slope*cs, -np.ones_like(sn)], axis=1))
        self.frames = np.array([self.seat(skin_at(figure, self.faces, n))
                                for n in range(figure.take.count)])
        colors = [surface('Gem', rgb, .212, .208, glow=.112) for rgb in (
            (.011, .436, .054), (.924, .876, .814), (.014, .591, .982), (.016, .243, .886),
            (.903, .006, .038), (.668, .042, .373))]
        self.cords, self.stones = [], []
        for row, strand in enumerate(self.rows(0)):
            thread = cord('Strung gold', strand, .00151, gold, body)
            thread.data.splines[0].use_cyclic_u = True
            self.cords.append(thread)
            for j, p in enumerate(strand):
                # A blue and white lozenge with two garnets at the
                # corners. The red edge meets a pale crystal drop.
                k = min(j, len(strand)-j)
                index = row
                if k <= 3 and row < 4:
                    index = (2 if (row+k)%2 else 3) if (3*row+k)%5 else 1
                elif row in (2, 3) and k > 4:
                    index = 1 if row == 2 else 4
                if (row, k) in ((1, 4), (2, 3)):
                    index = 5
                if row == 4 and k in (1, 4):
                    index = 1 if k == 1 else 3
                self.stones.append(ellipsoid('Bead', p, (self.radius,)*3, colors[index], body, n=14))
        crystal = surface('Quartz', (.684, .814, .981), .173, .186, glow=.114)
        self.drop = link('Drop', rot=(-.638, 0., 0.), parent=body)
        ellipsoid('Socket', (0., 0., -.006), (.0085, .0071, .006), gold, self.drop, n=16)
        lathe('Pendant', (0., 0., -.048), [(0., .001, .001), (.009, .009, .009),
              (.032, .011, .011), (.043, .003, .003)], crystal, self.drop, n=12, flutes=6)
        self.pose(0)

    def pose(self, n):
        super().pose(n)
        self.drop.location = self.frames[n, -self.counts[-1]]


def cutaway(c):
    return smooth((.666+c)/.501)*smooth((.87-c)/.458)


class Bodice:
    """Fitted fur with the armholes cut below the shoulder folds."""

    def __init__(self, body, figure, hide, fur, skin):
        self.figure = figure
        self.form, weight = fur_panel(body, figure, skin[0])
        # Anchor the sides to the rib cage once. The folds move several
        # centimetres as she reaches up. The front stays taut under the
        # necklace and blends into those moving panels below the arms.
        self.columns = cols = np.flatnonzero(weight)
        self.blend = weight[0, cols][None, :, None]
        tree, triangles = skin
        outward = self.form[:, cols].copy()
        outward[:, :, 2] = 0.
        outward = unit(outward)
        hits = [tree.ray_cast((0., 0., point[2]), direction)
                for point, direction in zip(self.form[:, cols].reshape(-1, 3), outward.reshape(-1, 3))]
        if any(point is None for point, _, _, _ in hits):
            raise ValueError("Open seam beneath Freya’s arm")
        self.indices = triangles[[index for _, _, index, _ in hits]]
        a, b, c = figure.neutral[self.indices].transpose(1, 0, 2)
        contact = np.array([tuple(point) for point, _, _, _ in hits])
        frame = np.stack((b-a, c-a), axis=2)
        u, v = (np.linalg.pinv(frame)@(contact-a)[:, :, None])[:, :, 0].T
        self.weights = np.column_stack((1.-u-v, u, v))[:, :, None]
        ease = .0066+.003*np.sin(np.linspace(0., pi, len(self.form)))
        self.offset = outward*ease[:, None, None]

        self.panel = fabric_mesh('Fur bodice', self.form, hide, body, thickness=.007)
        self.pile = Fleece(body, fur, self.form, 14411, .026, .00034, 567)
        self.tips = Fleece(body, fur, self.form[:8], 4806, .0185, .00032, 378, reverse=True)

    def points(self, n):
        from scipy.ndimage import gaussian_filter1d

        pose = self.figure.poses[n]
        skin = (self.figure.frames[n]-pose.origin)@pose.spin
        contact = (skin[self.indices]*self.weights).sum(axis=1)
        target = contact.reshape(self.offset.shape)+self.offset
        delta = np.zeros_like(self.form)
        delta[:, self.columns] = self.blend*(target-self.form[:, self.columns])
        return self.form+gaussian_filter1d(delta, .91, axis=1, mode='wrap')

    def pose(self, n):
        form = self.points(n)
        fit(self.panel, form)
        self.pile.fit(form)
        self.tips.fit(form[:8])


def fur_panel(body, figure, skin):
    from clothwork import Doublet
    from scipy.ndimage import gaussian_filter1d

    cut = Doublet(figure)
    a = cut.axis[None, :]
    t = np.linspace(0., 1., 31)[:, None]
    s, c = np.sin(a), np.cos(a)
    front = np.maximum(0., -c)
    dip = front**8
    arch = np.sin(2.*a)**2*front
    side = cutaway(c)
    upper = 1.403+.029*front-.04*dip+.019*arch-.069*side
    lower = 1.28+.029*s*s+.012*dip-.019*arch-.013*side
    courses = cut.cut(body, None, lower, upper, ease=0., steps=len(t))[::-1]

    # Narrow seam allowances under the pile. Turn in the top edge
    # before combing the guard hairs up towards the necklace.
    slack = .005+.005*np.sin(pi*t)**1.16
    ripple = .0026*np.sin(15.*a+3.*t)+.00152*np.sin(21.*a-2.*t)
    form = courses+(slack+ripple*smooth(t/.32))[:, :, None]*cut.out
    # The taut courses bridge the hollow under the pearl. Work the
    # facing into that hollow above the first full row of the pile.
    for j in range(11):
        for point in form[j, 54:75]:
            x, y, z = point
            q = skin.ray_cast((x, -.21, z), (0., 1., 0.))[0]
            w = smooth((.053-abs(x))/.029)*smooth(1.-j/11.)
            point[1] += w*(q.y-.0068-y)
    form = gaussian_filter1d(form, 1.05, axis=1, mode='wrap')
    return form, smooth((.732+c)/.27)*smooth((.93-c)/.26)


class Skirt(Wrap):
    """Fit the gold belt and its nine hammered scales to the fur waist."""

    def __init__(self, root, figure, hide, fur, gold, edge):
        super().__init__(root, figure, hide, 1.052, .186, fur=fur)
        net = self.band(0, self.points(0))
        self.girdle = fabric_mesh('Girdle', net, gold, root, thickness=.006)
        self.scales = []
        for j in range(9):
            scale = lathe('Belt scale', (0., 0., 0.), [(-.032, .002, .002), (-.021, .014, .01),
                          (.017, .012, .008), (.023, .005, .005)], edge, root, n=14)
            scale.rotation_mode = 'QUATERNION'
            self.scales.append((40+6*j, scale))

    def band(self, n, net):
        # Follow the low V in the front of the wrap. Turn back both edges,
        # keeping the lower lip above the guard hairs as the hips rotate.
        spin = self.figure.poses[n].spin
        a = pi/2-np.arange(net.shape[1])*tau/net.shape[1]
        out = np.stack([np.cos(a), np.sin(a), np.zeros_like(a)], axis=1)@spin.T
        h = np.linspace(0., 1., 13)[:, None, None]
        band = net[0]+(net[3]-net[0])*h+(.031-.031*h)*spin[:, 2]
        band += out*(.001+.011*h)
        band[[0, 1, -2, -1]] += .0035*out
        return band

    def pose(self, n):
        net = self.points(n)
        fit(self.wrap, net)
        self.pile.fit(net)
        band = self.band(n, net)
        fit(self.girdle, band)
        for i, scale in self.scales:
            z = unit(band[0, i]-band[-1, i])
            y = unit(np.cross(band[6, i+2]-band[6, i-2], z))
            scale.location = band[6, i]-.008*y
            scale.rotation_quaternion = Matrix(np.column_stack([np.cross(y, z), y, z])).to_quaternion()


def lining(figure, hide, leather):
    """Continuous leather lining below the pile, including in silhouette."""
    figure.skin.data.materials.append(hide)
    figure.skin.data.materials.append(leather)
    arm = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
    ids = []
    for face in figure.faces:
        k = list(face)
        z = figure.neutral[k, 2].mean()
        layer = 0
        if arm[k].mean() < .24:
            x, y = figure.neutral[k, :2].mean(axis=0)
            radius = max(.001, np.hypot(x, y))
            front = max(0., -y/radius)
            side = abs(x/radius)
            # The lining belongs to the ribs. A quad spanning the armpit
            # can have a low average weight while one corner rises with
            # the shoulder, showing a triangle of hide above the pile.
            chest = 1.293 < z < 1.392-.085*cutaway(y/radius) and arm[k].max() < .12
            if chest or .813+.097*side**3 < z < 1.024-.072*front**4:
                layer = 1
            if z < .433:
                layer = 2
        ids.append(layer)
    figure.skin.data.polygons.foreach_set('material_index', np.asarray(ids, np.int32))


def foot(parent, side, heel, leather, welt):
    """Soft leather upper closed over the toe. The sole rests on the floor."""
    # Each section runs from the toe to the heel around the shoe's last.
    outlines = np.array([
        [-215, 24, 2, 26, 24], [-207, 24, 26, 37, 12], [-188, 30, 42, 47, 3], [-152, 36, 52, 56, 0],
        [-114, 34, 52, 68, 0], [-85, 30, 52, 92, 0], [-48, 19, 48, 133, 0], [-22, 13, 45, 148, 0],
        [3, 7, 44, 151, 0], [31, 4, 42, 124, 0], [49, 1, 37, 93, 0], [65, 1, 21, 74, 2], [69, 0, 2, 49, 27]])*.001
    a = (np.arange(52)*tau/52)[None, :]
    y, offset, r, top, bottom = outlines.T[:, :, None]
    c, s = np.cos(a), np.sin(a)
    x = offset*side+r*c*(1.-.056*s)
    arc = np.clip(1.34*(s+.94)/2.51, 0., 1.)
    arc = np.where(s < -.63, 0., arc)
    z = bottom+(top-bottom)*arc-heel+.002
    form = np.stack([x, y+0.*a, z], axis=2)
    subdiv(grid('Moccasin', form.reshape(-1, 3), 52, leather, parent, closed=True, reverse=True), 2)
    outline = []
    for k in (-1, 1):
        outline.extend([(u*side+k*r, y, b-heel+.013) for y, u, r, h, b in outlines[::k]])
    cord('Sole', outline+[outline[0]], .005, welt, parent, sides=3)


class Boot:
    """A fur cuff and crossed rawhide laces over the moving shin."""

    def __init__(self, root, figure, side, hide, fur, leather, welt):
        self.figure, self.side = figure, side
        angle = figure.shape.stance[(side+1)//2][2]
        ankle = figure.ankles[side]
        self.ahead = turn(angle)[:, 1]
        shoe = link('Boot', pos=ankle, rot=(0., 0., angle), parent=root)
        foot(shoe, side, ankle[2], leather, welt)
        self.upper = link('Shaft', parent=root)
        self.upper.rotation_mode = 'QUATERNION'
        a = np.arange(56)[None, :]*tau/56
        def section(z, a, r):
            d = side*(.008+.009*np.minimum(1., z/.236))
            return np.stack([d+np.cos(a)*r, .008+np.sin(a)*r,
                             z+np.zeros_like(r)+0.*a], axis=-1)
        z = np.linspace(-.039, .397, 93)[:, None]
        f = np.interp(z, [-.04, .03, .069, .14, .232, .294, .397], [.041, .043, .039, .045, .055, .061, .058])
        r = f+.003*np.sin(125.*z+3.*np.sin(2.*a))+.002*np.cos(9*a-25.*z)
        fabric_mesh('Leather', section(z, a, r), leather, self.upper, thickness=.004)
        for path in (-1., 1.):
            h = np.linspace(.013, .322, 179)
            t = path*(h*62.+.22)-pi/2
            line = section(h, t, np.interp(h, z[:, 0], f[:, 0])+.004+.0012*path)
            cord('Rawhide', line, .0047, welt, self.upper, sides=2, res=1)
        u = np.linspace(0., 1., 22)[:, None]
        k = -a
        h = .394-.074*u+.012*np.sin(k)+.006*np.cos(4.*k-2*u)
        cuff = section(h, k, .061+.013*np.sin(u*2.2)+.003*np.cos(15*k+4.*u))
        fabric_mesh('Cuff', cuff, hide, self.upper, thickness=.007)
        Fleece(self.upper, fur, cuff, 5385, .038, .00045, 383)

    def pose(self, n):
        _, k, a = self.figure.poses[n].legs[self.side]
        z = unit(k-a)
        x = unit(np.cross(self.ahead, z))
        self.upper.location = a
        self.upper.rotation_quaternion = Matrix(np.column_stack([x, np.cross(z, x), z])).to_quaternion()


class Wing:
    """Two overlapping courses. Each socket follows the underside of the
    forearm or upper arm. The free tips swing under gravity and in the gust.
    """

    @staticmethod
    def quill(figure, side, station, socket, skin):
        # Anchor to a triangle once, in the same bind pose on both sides
        # of the cut. Casting a new ray at every frame lets the shaft slip
        # along the arm, or miss completely at a tightly folded elbow.
        tree, triangles = skin
        bones = figure.bind[side]
        start, end = bones[station:station+2]
        axis = unit(end-start)
        source = start+socket*(end-start)
        ray = np.array([0., .956, -.543])
        radial = unit(ray-(ray@axis)*axis)
        hit, _, face, _ = tree.ray_cast(source, radial, .133)
        if hit is None:
            raise ValueError(f'Open arm at {side}, {station}, {socket}')
        tri = triangles[face]
        a, b, c = figure.neutral[tri]
        u, v = np.linalg.lstsq(np.stack([b-a, c-a], axis=1), np.asarray(hit)-a, rcond=None)[0]
        a, b, c = figure.frames[:, tri].transpose(1, 0, 2)
        return a+(b-a)*u+(c-a)*v-.002*unit(np.cross(b-a, c-a))

    def __init__(self, root, figure, side, skin):
        rng = Random(713+side)
        take = figure.take
        self.sockets = []
        colors = [surface('Falcon', color, .452, sheen=.174, grain=166, depth=.00033)
                  for color in ((.09, .094, .112), (.152, .15, .164), (.193, .184, .19), (.109, .108, .121))]
        shaft = surface('Spine', (.213, .186, .147), .53)
        joints = np.array([p.arms[side] for p in figure.poses])
        gust = np.array([p.gust for p in take.poses])[:, None]
        casting = take.role == 'vortex'
        if casting:
            # The far wrist already starts above the shoulder. Open each
            # fan over the remainder of its own upward sweep.
            lift = joints[:, 2, 2]-joints[:, 0, 2]
            high = smooth((lift-.012)/.292 if side < 0 else (lift-.211)/.102)
        for tier in range(2):
            count = 13-tier*2
            for j in range(count):
                u = j/(count-1)
                distance = .098+.517*u
                if take.role == 'cast' and side < 0:
                    # Leave clearance for the bent wrist on the upswing.
                    distance -= .035*u*u
                if distance < .342:
                    a, b = joints[:, 0], joints[:, 1]
                    t = distance/.342
                else:
                    a, b = joints[:, 1], joints[:, 2]
                    t = (distance-.342)/.306
                axis = unit(b-a)
                # Roots run along a dark binding down the back of each arm.
                normal = np.array([0., .813, -.747])
                radial = unit(normal-(axis@normal)[:, None]*axis)
                line = self.quill(figure, side, int(distance >= .342), t, skin)
                delay = spring(take, line, 84.+31.*tier, 12.54)-line
                forward = np.clip(delay, -.166, .166)*1.73
                flare = .079+.327*u**2+rng.uniform(-.076, .075)
                drift = .026*gust+(.19 if not tier else .049)+.048*np.sin(3.*u)
                if casting:
                    angle = np.arctan(flare)+high*(.65+.541*u)
                    direction = np.column_stack([side*np.sin(angle)-.021*gust[:, 0],
                                                 drift[:, 0]*(1.-.51*high), -np.cos(angle)])
                    if tier:
                        # Fold the shorter coverts out around the elbow.
                        ease = .467+.51*np.exp(-((u-.647)/.153)**2)
                        direction[:, :2] += ease*radial[:, :2]
                else:
                    direction = np.column_stack([side*flare-.063*gust[:, 0], drift[:, 0], -np.ones(len(a))])
                down = unit(direction+forward)
                front = np.array([.16*side, -1., -.121])
                right = unit(np.cross(front, down))
                basis = np.stack([right, np.cross(down, right), down], axis=2)
                linkpoint = link('Pinion', parent=root)
                linkpoint.rotation_mode = 'QUATERNION'
                self.sockets.append((linkpoint, line, basis))
                length = (.164+.163*u+.018*np.sin(u*7.))*(.652 if tier else 1.)
                shade = colors[(j+2*tier)%4]
                width = .0397 if casting else .035 if tier else .032
                vane(linkpoint, shade, shaft, rng, length*rng.uniform(.87, 1.079), width, False, arch=-.152)

    def pose(self, n):
        for quill, base, basis in self.sockets:
            quill.location = base[n]
            quill.rotation_quaternion = Matrix(basis[n]).to_quaternion()


class Freya:
    def __init__(self, root, body, c, figure):
        hide = surface('Sable', (.072, .023, .008), .85, sheen=.16, grain=147, depth=.0014)
        fur = lustre('Chestnut', (.132, .036, .016))
        leather = surface('Leather', (.143, .048, .021), .573, grain=187, depth=.00069)
        gold = surface('Gold', (.985, .504, .062), .332, .69, grain=192, depth=.00036)
        welt = surface('Laces', (.316, .156, .06), .68, grain=106, depth=.00056)
        from court import neckline
        neckline(figure)
        lining(figure, hide, leather)
        from mathutils.bvhtree import BVHTree
        triangles = np.array([(face[0], a, b) for face in figure.faces
                     for a, b in zip(face[1:-1], face[2:])])
        skin = (BVHTree.FromPolygons(figure.neutral, triangles, all_triangles=True), triangles)
        self.bodice = Bodice(body, figure, hide, fur, skin)
        self.parts = [self.bodice, Skirt(root, figure, hide, fur, gold, c.gimp), Beadwork(body, figure, gold)]
        for side in (-1, 1):
            self.parts.extend([Boot(root, figure, side, hide, fur, leather, welt), Wing(root, figure, side, skin)])
            self.parts.append(Bands(root, figure, side, True, [
                (.113, .174, .051, gold), (.114, .122, .053, c.gimp), (.164, .173, .053, c.gimp)]))
            self.parts.append(Bands(root, figure, side, False, [
                (.262, .298, .033, gold), (.268, .279, .035, c.gimp)]))

    def pose(self, n):
        for piece in self.parts:
            piece.pose(n)
