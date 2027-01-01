"""The Draconian. Ribbed wings, balancing tail and temple regalia."""
from math import pi

import numpy as np

from anatomy import smooth
from brocade import fabric_mesh, fit
from clothwork import Doublet, Sleeve, closed, cloth, fitted, mantle
from craft import bsdf, cord, ellipsoid, link, mesh, surface
from drake import feet
from regalia import Panel, Sash, path, spring, tube
from wardrobe import rgb


def gorget(body, c, linen):
    """Raised fluting frames the white enamel and red seal on the throat."""
    def points(a, t):
        front = np.maximum(.0, np.cos(a))
        # Fold the thin gold into low, straight flutes. The inside slopes
        # away from the mandible across the throat and flares only at
        # the bottom, where it seats over the shoulders.
        fade = smooth((np.abs(a)-.29)/.25)
        ripple = (.0101*np.sin(pi*t)**.56+.0011)*fade
        r = .152-.01*t+ripple*np.abs(np.sin(10.*a))**5
        x = r*np.sin(a)
        y = .005-(r-.004+(.016-.023*t)*front)*np.cos(a)
        scoop = (.064-.023*t)*front**3+.035*front**6
        z = 1.493+.116*t-scoop
        z += .022*(1.-t)*np.minimum(.0, np.cos(a))
        return np.stack([x, y, z], axis=-1)
    a = np.linspace(-pi, pi, 364, endpoint=False)[None, :]
    t = np.linspace(.0, 1., 44)[:, None]
    gold = points(a, t)
    shell = fabric_mesh('Fluted gorget', gold, c.metal, body, thickness=.005)
    for j in (0, -1):
        closed(body, gold[j], c.gimp, .0032)
    white = points(np.linspace(-.328, .328, 54)[None, :], t)-[0., .004, .0]
    fabric_mesh('Enamel', white, linen, body, closed=False, thickness=.0037)
    for k in (0, -1):
        cord('Edge', white[:, k], .0024, c.gimp, body)
    red = surface('Seal', (.41, .009, .006), .327, .394, grain=113, depth=.0003)
    def glyph(name, coords):
        a, t = np.array(coords, dtype=float).T
        vertex = points(a/157., t)-[0., .009, .0]
        mesh(name, vertex, [tuple(range(len(vertex)))], red, body, smooth=False)
    glyph('Arrow', [(-8, .48), (-22, .48), (0, .111), (22, .48), (8, .48),
                   (8, .63), (-8, .63)])
    glyph('Lozenge', [(-11, .757), (0, .861), (11, .757), (0, .724)])
    for s in (-1, 1):
        u, v = path([(0., .614), (19., .619), (30., .661), (31., .711), (22., .77)], 28).T
        pts = points(s*u/157., v)-[0., .011, .0]
        cord('Horn', np.column_stack([pts, np.linspace(1.36, .34, len(u))]), .0047, red, body)
    return shell


class Wing:
    """A single joint above the scapula carries five long fingers.

    Each section shares both its boundaries with the moving ribs. The
    trailing edge scallops into the membrane between successive fingers.
    Impressions radiate from the carpal joint, aligned to the webbing.
    """

    def __init__(self, body, take, side):
        self.take, self.side = take, side
        self.lag = spring(take, [[p.gust, p.spine.x, p.spine.z, p.breath] for p in take.poses], 39., 9.)
        web = surface('Wine membrane', rgb(0x530e3a), .544, .165,
                    grain=74, depth=.00091, bruise=.471, sheen=.096)
        bsdf(web, 'Subsurface Weight', .059)
        rib = surface('Purple spar', rgb(0x61103e), .437, .264,
                    grain=133, depth=.00076, bruise=.471, sheen=.131)
        self.parts = []
        for j, form in enumerate(self.forms(0)):
            skin = j >= 7
            self.parts.append(fabric_mesh('Membrane' if skin else 'Spar', form,
                web if skin else rib, body, closed=not skin, reverse=skin and side > 0,
                thickness=.003 if skin else 0.))

    def forms(self, n):
        side = self.side
        p = self.take.poses[n]
        gust, bow, swivel, inhale = self.lag[n]
        pressure = .112*gust/(1.+.187*abs(gust))
        seen = self.take.role
        guard = seen in ('defend', 'surrender')
        cast = seen == 'cast'
        # Fold the near leading edge while the body lunges. The tips
        # clear both the floor and the raised forearms during the strike.
        elbow = np.array([.291, .336, 1.754])
        wrist = np.array([.319, .467, 2.047])
        wrist += [.146*pressure+side*.09*swivel, .089*pressure, -.135*pressure]
        if seen == 'vision':
            wrist = [.223, .245, 2.021]
            elbow = [.143, .194, 1.737]
        if seen == 'study':
            wrist[2] -= .106
        if cast:
            wrist += [.019, -.09, .046]
        if guard:
            from blocking import FPS, response
            _, protect, recoil = response(min(n/FPS, 3.) if seen == 'surrender' else n/FPS)
            wrist[2] += .17*recoil-.147*protect
        lines = [path([wrist, elbow, (.227, .229, 1.591), (.102, .107, 1.336)], 49)]
        for i, (x, y, z) in enumerate(((.157, .28, 1.131), (.256, .443, .815),
                      (.363, .571, .576), (.514, .688, .372), (.676, .719, .178))):
            t = (i+1)/5.
            x += pressure*t*.18+side*t*.026*swivel
            y += pressure*t*.163
            z += pressure*.055
            if guard:
                x *= .891
                y *= .795
                z += .052*t
            if seen == 'vision':
                x *= 1.19
                y *= .611
            if cast and side > 0:
                x *= .974
                y *= .791
            # Sag the tips at rest. Fold forward as the spine flexes
            # during the bow so the surface cannot cross the floor.
            y += .062*bow
            z += .113*bow+.024*inhale
            knuckle = [.155+.477*t, .297+.273*t, 1.713+.13*t]
            mid = [.101+.647*t, y-.071, 1.277+.048*t]
            last = [x+.054*t, y, z+.404*t]
            lines.append(path([wrist, knuckle, mid, last, (x, y+.021, z)], 49))
        # Root and a little backward-hooking thumb.
        lines = np.stack(lines)*[side, 1., 1.]
        # Sweep the outside fingers back behind the body during combat.
        # Preserve the roots and fold each membrane with the spars.
        reach = smooth((1.993-lines[:, :, 2])/1.)*smooth((abs(lines[:, :, 0])-.106)/.447)
        if cast and side > 0:
            reach = smooth((2.134-lines[:, :, 2])/.401)*smooth((lines[:, :, 0]-.127)/.402)
            lines[:, :, 0] -= .263*reach
            lines[:, :, 1] -= .209*reach
            lines[:, :, 0] -= .064*smooth((1.477-lines[:, :, 2])/.928)
            lines[:, :, 1] -= .037*smooth((1.477-lines[:, :, 2])/.928)
        elif guard and side < 0:
            reach = smooth((2.1-lines[:, :, 2])/.497)*smooth((abs(lines[:, :, 0])-.098)/.423)
            fold = smooth((p.spine.x-.011)/.41)
            lines[:, :, 0] += (.158+fold*.038)*reach
            lines[:, :, 1] -= (.105+fold*.062)*reach
        f = np.linspace(0., 1., len(lines[0]))
        for i, line in enumerate(lines):
            r = .033-.016*f if i == 0 else (.019+.007*(i == 5))*(1.-f**2)+.0011
            yield tube(line, r, 16, axis=(0., -1., 0.))
        thumb = path([wrist, np.array(wrist)+[.021, .042, .049],
                    np.array(wrist)+[.069, .054, .084]], 18)*[side, 1., 1.]
        yield tube(thumb, np.linspace(.029, .001, len(thumb)), 16)
        t = f[:, None]
        s = np.linspace(0., 1., 39)[None, :]
        for i, (inner, outer) in enumerate(zip(lines, lines[1:])):
            g = np.sin(s*pi)**.82
            web = inner[:, None]+(outer-inner)[:, None]*s[:, :, None]
            web[:, :, 2] += (.144+.098*i/4.)*g*t**4
            billow = g*(.108+.027*i)*np.sin(pi*t)**.76
            web[:, :, 1] += billow*(.56+.215*np.cos(s*13.+t*2.+i))
            web[:, :, 0] += side*.013*t*g*np.cos(14.*s+2.4*t+.47*gust)
            yield web

    def pose(self, n):
        for part, field in zip(self.parts, self.forms(n)):
            fit(part, field)


class Tail:
    def __init__(self, root, c, f):
        self.f = f
        self.guide = spring(f.take, [[p.hip.x, p.hip.y, p.spine.z, p.gust] for p in f.take.poses], 28., 7.)
        self.body = fabric_mesh('Tail', self.points(0), c.skin, root, thickness=.0)

    def points(self, n):
        spine = self.f.poses[n]
        x, y, yaw, g = self.guide[n]
        sweep = .041*np.sin(1.227*g)+.16*yaw
        a = spine.spin@[0., .079, .937]+spine.origin
        b = spine.spin@[0., .219, .875]+spine.origin
        role = self.f.take.role
        k = .672 if role in ('defend', 'surrender') else 1.
        line = path([a, b, (-.108+x, .417+y, .756), (-.247+.38*x, .543, .726),
                   (-.411+.18*x, .682, .547), (-.451, .768, .257),
                   (-.392+sweep, .859, .123), (-.284+.47*sweep, .849, .074),
                   (-.349-sweep, .796, .063), (-.536-sweep, .817, .079)], 86)
        line[:, 1] *= 1.+(k-1.)*smooth((line[:, 1]-.271)/.36)
        t = np.linspace(0., 1., len(line))
        r = .091*(1.-t)**.886+.001
        return tube(line, r, 21, axis=(1., 0., .311))

    def pose(self, n):
        fit(self.body, self.points(n))


class Tabard(Panel):
    def points(self, n):
        panel = super().points(n)
        # Bunch cloth that would pool on the floor up into the last
        # few folds as he takes the weight on his bent knee.
        hem = panel[-1, :, 2]
        t = np.linspace(0., 1., len(panel))[:, None]
        panel[:, :, 2] += np.maximum(.116-hem, 0.)*smooth(t)**2
        panel[:, :, 1] -= np.maximum(.094-hem, 0.)*.39*np.sin(t*5.*pi)*t
        return panel


class Pauldron:
    """Three forged plates pivot on a rivet just under the collar."""
    def __init__(self, body, figure, c, side):
        self.side = side
        self.f = figure
        self.mount = link('Pauldron', pos=(side*.129,.02,1.55), parent=body)
        a = np.linspace(0., 2.*pi, 88, endpoint=False)[None, :]
        # A flattened arch with the front face long and almost straight.
        def bevelled(v):
            return np.sign(v)*np.abs(v)**.667
        # Crown the uppermost plate and turn each edge over a raised lip.
        for j in range(3):
            u, z = path([(.0,.027),(.41,.024),(.73,.018),(.96,.004),
                         (1.,-.013),(1.017,-.02),(.994,-.024)], 24).T[:, :, None]
            x = (.109-.006*j)*u*bevelled(np.sin(a))
            y = (.122-.005*j)*u*bevelled(np.cos(a))
            high = z-.024*j-.13*side*x
            net = np.stack([side*(.077+.009*j)+x, y, high], axis=2)
            fabric_mesh('Shoulder lame', net, c.metal, self.mount, thickness=.004)
            closed(self.mount, net[-3], c.gimp, .002)
        self.pose(0)

    def angle(self, n):
        p = self.f.poses[n]
        a, b, _ = p.arms[self.side]
        z = ((b-a)@p.spin)[2]/.342
        lift = smooth((z+.225)/.755)
        return self.side*(.062-.535*lift)

    def underside(self, n, points):
        """Compress the padding against the arched underside and rolled rim."""
        p = self.f.poses[n]
        angle = self.angle(n)
        c, s = np.cos(angle), np.sin(angle)
        tilt = np.array([[c,0.,s],[0.,1.,0.],[-s,0.,c]])
        mount = np.asarray(self.mount.location)
        axes = p.spin@tilt
        panel = (points-(mount@p.spin.T+p.origin))@axes
        x, y, z = np.moveaxis(panel, -1, 0)
        dx = self.side*x-.095
        u = (abs(dx/.106)**3+abs(y/.115)**3)**(1./3.)
        edge = smooth((u-.54)/.40)
        h = -.033-.013*np.minimum(u, 1.)**2-.041*edge-.13*dx
        drape = smooth((1.84-u)/.69)
        # Taper the pressure over the shoulder and ease the squeezed
        # fabric back out beyond the metal, without a crease at the lip.
        give = .024
        push = give*np.logaddexp(0., (z-h)/give)
        return points-(drape*push)[...,None]*axes[:, 2]

    def pose(self, n):
        self.mount.rotation_euler.y = self.angle(n)


class ShoulderFall:
    """A pleated length of silk secured under the lowest gold plate.

    The top follows the rivet as the arm lifts. The rest hangs in world
    gravity, with the loose edge following the shoulder a little later.
    """
    def __init__(self, root, f, plate, linen):
        self.f = f
        self.side = plate.side
        self.plate = plate
        self.u = np.linspace(-1., 1., 27)[None, :]
        self.t = np.linspace(0., 1., 34)[:, None]
        # In the guard the elbow swings forward. Keep the panel in the
        # armpit and let the folds close up as the space narrows.
        height = np.array([self.space(p) for p in f.poses])
        self.open = .79*height+.21*spring(f.take, height, force=149., drag=17.)
        self.pins = np.stack([self.seam(n) for n in range(f.take.count)])
        drift = spring(f.take, self.pins, force=106., drag=15.)-self.pins
        self.drift = drift/np.sqrt(1.+(drift/.117)**2)
        self.silk = fabric_mesh('Side fall', self.points(0), linen, root,
                                closed=False, reverse=self.side < 0, thickness=.0027)

    def seam(self, n):
        # The topstitching stays under the inboard half of the lowest
        # plate. The folded return at the back can open diagonally
        # across its underside, always on the body side of the arm.
        p, side = self.f.poses[n], self.side
        u = .5*(self.u[0]+1.)
        slack = self.open[n]
        dx = -.083+.011*u+slack*(.019+.092*u)
        dy = -.075+.142*u-slack*(.011+.131*u)
        pts = np.stack([side*(.095+dx), dy, -.054-.13*dx], axis=1)
        angle = self.plate.angle(n)
        c, s = np.cos(angle), np.sin(angle)
        top = pts@np.array([[c,0.,-s],[0.,1.,0.],[s,0.,c]])+self.plate.mount.location[:]
        return top@p.spin.T+p.origin

    def space(self, p):
        arm = (p.arms[self.side][1]-p.arms[self.side][0])@p.spin
        return smooth((arm[2]+.29)/.255)*smooth((arm[1]+.26)/.175)

    def points(self, n):
        t, u = self.t, self.u
        p, side = self.f.poses[n], self.side
        freedom = self.open[n]
        b = (u+1.)*.5
        # Suspended from the arched rim of the shoulder. Pull the outer
        # end in before lowering the upper arm over the gathered silk.
        x = .13+.038*b+(.021+.109*b)*freedom
        y = -.124+.051*b+.164*b**1.5*(1.-freedom)
        fold = .007*np.sin(u*8.7+.87*side+t)+.005*np.sin(u*13.4-t*1.41)
        x = x+(.004+.014*b*freedom)*t + (.94-freedom*.63)*fold*b
        y = y+fold-.017*(1.-b)+.031*t
        # Resolve the width of each fold against the ribs.
        y += .019*np.sin(t*pi)*(b-.65)+.032*np.sin(b*pi)
        x += .017*np.sin(t*pi)*b-.022*np.sin(b*pi)*(1.-freedom)
        top = (self.pins[n]-p.origin)@p.spin
        local = np.broadcast_to(top, (len(t), len(top), 3)).copy()
        release = smooth(t/.48)
        local[:, :, 0] += release*(side*x-top[:, 0])
        local[:, :, 1] += release*(y-top[:, 1])
        z = .39+.008*np.cos(u*3.7)+.008*u
        local[:, :, 2] -= z*t+.62*t*(top[:, 2]-1.478)
        cloth = local@p.spin.T+p.origin
        # Allow free swing under gravity below the arm. Limit the return
        # against the body on the long backward lean of the attack.
        weight = t**1.72
        cloth += (weight*.129)[:, :, None]*(p.spin[:, 2]-[0.,0.,1.])
        cloth += weight[:, :, None]*self.drift[n]*.46
        gust = 3.1*np.tanh(self.f.take.poses[n].gust/3.1)
        cloth[:, :, :2] += (gust*weight)[:, :, None]*[-.016, .013]
        # Let the loose panel slide around the linen as the upper
        # arm swings over it. The first rows stay sewn beneath the plate.
        shoulder, elbow, _ = p.arms[side]
        bone = elbow-shoulder
        offset = cloth-shoulder
        along = np.clip((offset@bone)/(bone@bone), 0., 1.)
        away = offset-along[:, :, None]*bone
        gap = np.linalg.norm(away, axis=2)
        radius = .083-.019*smooth((along-.53)/.41)
        pressure = .009*np.logaddexp(0., (radius-gap)/.009)*smooth((t-.09)/.19)
        cloth += (pressure/np.maximum(.001, gap))[:, :, None]*away
        # Swing uses up the drop of the silk, even on a violent recoil.
        # Keep the top stitch fixed as each pleat takes its own weight.
        travel = np.linalg.norm(np.diff(cloth, axis=0), axis=-1).sum(axis=0)
        return cloth[:1]+(cloth-cloth[:1])*(.403/travel)[:, None]

    def pose(self, n):
        fit(self.silk, self.points(n))


class LinenSleeve(Sleeve):
    """Soft flutes from the plate to a narrow turned cuff."""

    def __init__(self, root, plate, linen):
        self.plate = plate
        super().__init__(root, plate.f, plate.side, linen, linen,
                         [(-.054,.059), (.015,.088), (.082,.094), (.163,.087),
                          (.205,.084), (.23,.078), (.249,.077)])
        # The fitted lining sits on the same animated upper arm.
        mask = (plate.f.neutral[:, 2] > 1.07) & (plate.side*plate.f.neutral[:, 0] > .043)
        for n, frame in enumerate(plate.f.frames):
            frame[mask] = plate.underside(n, frame[mask])

    def forms(self, n):
        # The inside of the sleeve gathers above a bent elbow.
        p = self.f.poses[n]
        a, b, c = p.arms[self.side]
        arm = (b-a)/np.linalg.norm(b-a)
        forearm = (c-b)/np.linalg.norm(c-b)
        across = np.cross(p.rotations[self.side_index][:, 1], arm)
        across /= np.linalg.norm(across)
        angle = 2.*pi*np.arange(72)/72.
        ray = across*np.cos(angle[:, None])+np.cross(arm, across)*np.sin(angle[:, None])
        bend = arm@forearm
        inner = smooth((ray@forearm+.074)/.873)
        crease = inner*smooth((.17-bend)/.62)
        along = self.arc[:, None]
        t = smooth((along-self.arc[0])/(self.arc[-1]-self.arc[0]))
        bias = self.side*angle+.092*np.sin(17.*along)-.55*along
        # Let the pleats open on the upper arm, collecting just enough
        # fullness at the binding to keep the upper fabric loose.
        fold = (.7*np.cos(11.*bias)+.32*np.sin(16.*bias+.74)
                +.43*np.cos(5.*angle-6.*along))
        tuck = np.sin(along*73.+3.*angle)*t*(.35+crease)
        flute = smooth((along+.046)/.063)*smooth((.227-along)/.033)
        width = self.radius+flute*(.0071*fold+.0031*tuck)
        s = along-.039*t**1.68*crease
        fabric = a+s[:, :, None]*arm+width[:, :, None]*ray
        facing = fabric[-4:]+.0032*ray
        welt = fabric[-5:-3]+.0049*ray
        return [self.plate.underside(n, v) for v in (fabric, facing, welt)]


class Raiment:
    def __init__(self, root, body, c, f):
        linen = cloth('Ivory silk', 0xf0e3cf, .192, .537)
        green = surface('Green leather', (.017, .164, .057), .493, .116, grain=94, depth=.00063)
        z = f.neutral[:, 2]
        bodice = f.weights[:, [1, 2, 6, 7]].sum(axis=1) < .52
        fitted(f, linen, (bodice & (z > 1.006)) | (~bodice & (z > 1.267)))
        fitted(f, green, bodice&(z <= 1.006)&(z > .852))
        Doublet(f).cut(body, linen, .993, 1.46, .012, .0042)
        mantle(body, [(1.553, .085, .096, .01, .017), (1.517, .166, .131, .014, .051),
                     (1.439, .208, .152, .012, .075), (1.416, .202, .143, .017, .104)],
               linen, flutes=16., fold=.0054)
        self.collar = gorget(body, c, linen)
        belt = Sash(body, f, green, c.gimp, ease=.028)
        self.parts = [belt, Tabard(root, f, belt, linen, c.gimp, width=.103, drop=.837, y=.158, level=1.066)]
        self.studs = []
        self.feet = {}
        for j in range(0, 128, 6):
            ob = ellipsoid('Belt stud', (0., 0., 0.), (.0131,)*3, c.metal, body, n=16)
            self.studs.append((j, ob))
        for i, side in enumerate((-1, 1)):
            self.parts.append(Wing(body, f.take, side))
            plate = Pauldron(body, f, c, side)
            sleeve = LinenSleeve(root, plate, linen)
            self.parts.extend([plate, ShoulderFall(root, f, plate, linen), sleeve])
            foot = link('Foot', pos=tuple(f.ankles[side][:2])+(.001,),
                      rot=(0., 0., f.shape.stance[i][2]), parent=root)
            foot.scale = (.893, .708, .858)
            feet(foot, c)
            self.feet[side] = foot
        self.parts.append(Tail(root, c, f))

    def pose(self, n):
        for part in self.parts:
            part.pose(n)
        belt = self.parts[0].points(n)
        for j, ob in self.studs:
            ob.location = belt[7, j]
