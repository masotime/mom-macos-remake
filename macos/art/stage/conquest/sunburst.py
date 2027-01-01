"""Oberic's open cloth of gold, paired clasps and three mulberry purses."""
from math import pi

import numpy as np
from scipy.ndimage import gaussian_filter1d, map_coordinates

from anatomy import smooth
from brocade import fabric_mesh, fit
from clothwork import braid, brooch
from craft import surface
from drape import unit
from regalia import path, spring


class Robe:
    """Turned lapels. The exposed V is the chest of the moving figure."""
    def __init__(self, court, cloth, enamel):
        body = court.body
        rows = court.cut.cut(body, None, 1.037, 1.442, .012, .0034, steps=54)
        phase = court.cut.axis[None, :]
        sn, cs = np.sin(phase), np.cos(phase)
        h, w, d, y, dip = path([(1.452, .218, .127, .017, .001),
                (1.488, .224, .122, .027, .009), (1.509, .194, .11, .028, .017),
                (1.528, .134, .098, .027, .021), (1.537, .09, .086, .013, .018)],
                27).T[:, :, None]
        folding = .0031*np.cos(18.*phase)
        yoke = np.stack(((w+folding)*sn, y+(d+folding)*cs, h-dip*np.maximum(0., -cs)), axis=2)
        rows = np.vstack([rows, yoke])
        rows[39:63] = gaussian_filter1d(rows, 2.53, axis=0)[39:63]
        # A slit in front becomes a deep curve over the clavicles.
        # Keep the lower halves touching under the waist wrapping.
        u = np.arange(len(rows))[:, None]
        part = (.292*smooth((u-25.)/20.)+.237*smooth((u-43.)/22.)+
                1.24*smooth((u-64.)/16.))
        a = np.linspace(-1., 1., 137)[None, :]*(pi-part)
        j = a*64./pi
        k = j.astype(int)-np.where(j < 0., 1, 0)
        lap = rows[u, k]+(j-k)[:, :, None]*(rows[u, k+1]-rows[u, k])
        # The middle seam is turned over, the open facing eased out
        # and then curled back over the shoulder toward the nape.
        out = np.stack((np.sin(a), np.cos(a), np.zeros_like(a)), axis=2)
        border = np.minimum(np.arange(137), np.arange(136, -1, -1))
        roll = np.exp(-((border[None, :]-2.)/2.)**2)
        # Soft vertical flutes spring from the binding, disappearing
        # under the arm. Give the mantle room to roll over the chest.
        bias = smooth((u-18.)/36.)*smooth((73.-u)/19.)
        drift = .87*np.sin(a*2.1+u*.013)
        box = np.sin(17.*a+drift)+.39*np.cos(34.*a+drift*2.)
        gathers = .008*bias*box*smooth((border-3.)/8.)
        lap += out*(.007*roll+.005*smooth((u-31.)/24.)+gathers)[:, :, None]
        lap[-13:, :, 2] += .005*np.sin(np.linspace(0., pi, 13))[:, None]*roll
        self.cloak = fabric_mesh('Open robe', lap, cloth, body, closed=False,
                                 thickness=.0058, reverse=True)
        gold = surface('Drawn gold', (.852, .478, .102), .437, .533, grain=300, depth=.00034)
        self.cloak.data.materials.append(gold)
        mask = np.zeros((len(lap)-1, lap.shape[1]-1), np.int32)
        mask[:, :4] = mask[:, -4:] = mask[-4:] = 1
        self.cloak.data.polygons.foreach_set('material_index', mask.ravel())
        for edge, direction in ((lap, out), (lap[:, ::-1], out[:, ::-1])):
            braid(body, edge[:, 0], court.lace, .00259)
            braid(body, edge[:, 4], court.gold, .00207)
            # Running scroll stitched between the two cords.
            line = np.arange(11, len(lap)-1, .24)
            for sign in (-1., 1.):
                m = 1.97+sign*(1.32*np.cos(line*1.169))
                pts = edge[:, :6]+.001*direction[:, :6]
                weave = np.column_stack([map_coordinates(x, (line, m)) for x in pts.T.swapaxes(1, 2)])
                braid(body, weave, court.lace, .00115)
        braid(body, lap[-1], court.lace, .002)
        # The braid hangs between the studs with enough slack to dip
        # beneath them. Each ply goes over and under its neighbour.
        anchors = lap[45, [-3, 2]]+[0., -.006, .001]
        for p in anchors:
            brooch(body, p, enamel, court.gold, .018, spokes=8)
            brooch(body, p+[0., -.005, 0.], court.gold, enamel, .011, spokes=6)
        self.anchors = anchors
        t = np.linspace(0., 1., 162)
        arc = 4.*t*(1.-t)
        self.fall = anchors[0]+t[:, None]*(anchors[1]-anchors[0])
        self.fall[:, 1] -= .004*arc
        self.fall[:, 2] -= .017*arc
        for i in range(3):
            turn = (10.*t+i/3.)*2.*pi
            line = self.fall+.00173*np.stack((np.zeros_like(t), np.sin(turn), np.cos(turn)), axis=1)
            braid(body, line, court.lace if i == 1 else gold, .00167)


class Purse:
    """A gathered purse carried by two short tabs over the belt."""

    def __init__(self, root, gown, centre, plum, berry, welt, gold):
        self.gown = gown
        self.centre = centre
        self.extra = {43: .036, 64: .044, 85: .031}[centre]
        self.pattern = self.cut()
        self.pieces = []
        self.stud = brooch(root, (0., 0., 0.), gold, welt, .0078, depth=1.4, spokes=6)
        poses = gown.f.poses
        pins = np.array([gown.belt.points(n)[8, centre]@p.spin.T+p.origin
                         for n, p in enumerate(poses)])
        lag = spring(gown.f.take, pins, force=96., drag=13.)-pins
        self.sway = .022*np.tanh(lag/.066)
        names = ('Purse', 'Drawstring', 'Cord edge', 'Belt tab', 'Belt tab')
        fabric = (berry, welt, plum, plum, plum)
        for j, (name, mat, net) in enumerate(zip(names, fabric, self.forms(0))):
            ob = fabric_mesh(name, net, mat, root, closed=j in (0, 1, 2), reverse=j >= 3,
                             thickness=.0034 if j == 0 or j > 2 else 0.)
            self.pieces.append(ob)

    def cut(self):
        # A lightly pinched mouth above the drawstring. The pleats
        # open below the knot into the round, weighted body of the purse.
        a = np.arange(80)[None, :]*pi/40.
        h, w, d = path([(.002,.048,.025), (.016,.044,.021), (.031,.036,.017),
                        (.051,.048,.026), (.082,.063,.037), (.112,.062,.036),
                        (.134,.046,.029), (.145,.024,.017), (.148,.0001,.0001)], 52).T[:, :, None]
        phase = a+2.7*h+.61*self.centre
        pleat = (.0051*np.cos(10.*phase)+.0029*np.sin(6.*a-11.*h)
                 +.00171*np.cos(16.*a+.68*np.sin(18.*h)))
        gather = (.96-.45*smooth((h-.044)/.076))*smooth((.148-h)/.05)
        gather *= .31+.69*smooth(abs(h-.031)/.023)
        x = (w+pleat*gather)*np.cos(a)
        y = .034+(d+pleat*gather)*np.sin(a)
        z = h+.0038*np.sin(7.*phase)*np.exp(-h/.016)+.003*np.cos(a)*np.sin(21.*h)
        # Vary the weight and direction of the fall under the knot.
        bias = {43: -.082, 64: .021, 85: .066}[self.centre]
        load = {43: .91, 64: 1.04, 85: .96}[self.centre]
        taper = smooth((h-.032)/.061)
        x += taper*((load-1.)*x+bias*h)
        z += taper*(load-1.)*h
        pouch = np.stack((x, y, z), axis=2)
        # Two turns of the cord around the gathered neck.
        u = np.linspace(0., 2.*pi, 73)[:, None]
        v = np.linspace(0., 2.*pi, 16, endpoint=False)[None, :]
        def cord(drop, padding):
            width = .042+padding*np.cos(v)
            depth = .023+padding*np.cos(v)
            return np.stack([width*np.cos(u), .034+depth*np.sin(u),
                             drop+padding*np.sin(v)+.002*np.sin(4.*u)], axis=2)
        return pouch, cord(.03, .005), cord(.023, .0032)

    def forms(self, n):
        from mathutils import Matrix
        k = self.centre
        cloth = self.gown.form
        p = self.gown.f.poses[n]
        belt = self.gown.belt
        band = belt.points(n)@p.spin.T+p.origin
        anchor = band[8, k]
        across = unit(band[8, k-2]-band[8, k+2])
        fall = cloth[10, k-2:k+3].mean(axis=0)-anchor
        fall += self.sway[n]+[0., 0., -.037]
        down = unit(fall-across*(across@fall))
        out = np.cross(down, across)
        basis = np.stack((across, out, down))
        # The back rests against the high points of the gathered gown.
        # Follow its changing pitch when the knee comes up or the hip turns.
        area = (cloth[:22, k-15:k+16].reshape(-1, 3)-anchor)@basis.T
        x, y, z = area.T
        levels = np.linspace(0., .205, 30)
        pressure = y+1.3*x*x-31.*np.maximum(0., abs(x)-.054)**2
        reach = (pressure-16.*(levels[:, None]-z)**2).max(axis=1)
        reach = gaussian_filter1d(reach, 1.86)
        drift = np.clip(self.sway[n]@across, -.014, .014)

        def hang(net):
            x, y, z = np.moveaxis(net, -1, 0)
            z = z+self.extra
            x = x+drift*smooth(z/.18)
            back = .008+np.interp(z, levels, reach)-1.3*x*x
            return anchor+np.stack((x, back+y, z), axis=-1)@basis

        pouch, banding, trim = [hang(net) for net in self.pattern]
        self.stud.location = banding[18, 0]+.002*out
        self.stud.rotation_euler = Matrix(np.stack((across, -out, -down)).T).to_euler()
        yield pouch
        yield banding
        yield trim
        t = np.linspace(0., 1., 16)[:, None, None]
        for side in (-1, 1):
            along = np.arange(1, 5) if side > 0 else -np.arange(4, 0, -1)
            tab = band[:, k-along]+.0049*(belt.out[k-along]@p.spin.T)
            # Turn out early as the belt tips forward over the knees.
            # Ease the tab around the seam between belt and gown.
            bend = .0021+.0048*(1.-out@(p.spin@belt.out[k]))
            tab[4:9] += np.linspace(0., 1., 5)[:, None, None]**2*bend*out
            join = pouch[8:14, 60+2*along].copy()
            join += np.linspace(-.0026, .0014, len(join))[:, None, None]*out
            turn = hang(np.stack([.009*along, np.full(4, .004), np.full(4, -.015)], axis=1))
            turn += .011*out-.012*down
            loop = (1.-t)**2*tab[8:9]+2.*t*(1.-t)*turn+t*t*join[0]
            u, v, h = np.moveaxis((loop-anchor)@basis.T, -1, 0)
            gap = np.interp(h, levels, reach)-1.3*u*u-v+.004
            lift = .003*np.logaddexp(0., gap/.003)
            release = smooth(t/.47)*smooth((1.-t)/.32)
            loop += release*lift[:, :, None]*out
            yield np.concatenate((tab[:8], loop[:-1], join))

    def pose(self, n):
        for part, points in zip(self.pieces, self.forms(n)):
            fit(part, points)


class Purses:
    """Three belt pockets and a round clasp centred above the largest purse."""

    def __init__(self, root, gown, plum, berry, welt, gold):
        self.gown = gown
        self.bags = [Purse(root, gown, k, plum, berry, welt, gold) for k in (43, 64, 85)]
        self.pin = brooch(root, (0., 0., 0.), welt, berry, .036, depth=1.21, spokes=8)
        self.pose(0)

    def pose(self, n):
        for bag in self.bags:
            bag.pose(n)
        p = self.gown.f.poses[n]
        band = self.gown.belt.points(n)
        self.pin.location = (band[6, 64]-[0., .017, 0.])@p.spin.T+p.origin
        self.pin.rotation_euler = self.gown.f.take.poses[n].spine
