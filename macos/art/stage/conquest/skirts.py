"""Pleated gowns and lined trains. Waist, knee and ankle are separate guides.

Transport the folds in material space through the crouch. The lower skirt
stays planted around the feet, while the free back of a mantle can rise with
the gust. The same poses drive the visible figure and its contact surfaces.
"""
from math import pi, tau
import numpy as np
from scipy.ndimage import gaussian_filter1d

from anatomy import align, smooth
from drape import unit
from brocade import fabric_mesh, fit
from regalia import spring


class Tunic:
    """A short garment suspended from a moving sash, with optional panels."""

    def __init__(self, root, figure, belt, cloth, drop, *, trousers=(), panels=()):
        self.figure, self.belt, self.drop = figure, belt, drop
        self.trousers = trousers
        self.panels = []
        self.axis = belt.axis[None, :]
        self.t = np.linspace(0., 1., 39)[:, None]
        self.planes = np.stack((np.cos(np.arange(40)*tau/40), np.sin(np.arange(40)*tau/40)))
        z = figure.neutral[:, 2]
        arms = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
        self.contact = (arms < .05) & (z > .299) & (z < 1.206)
        shape = self.points(0)
        # For the loincloth, use the hip and thigh envelope solely as
        # support for the two panels. No circumferential skirt is cut.
        self.wrap = (fabric_mesh('Pleated tunic', shape, cloth, root, thickness=.007)
                     if cloth is not None else None)
        for back, width, length, face, lining in panels:
            form = self.panel(0, shape, back, width, length)
            net = fabric_mesh('Hip panel', form, face, root, inside=lining,
                              closed=False, thickness=.004)
            self.panels.append((net, back, width, length))

    def support(self, n, hinge, frame, levels):
        """Project the torso and both thighs onto the same set of planes."""
        f = self.figure
        p = f.poses[n]
        raw = f.frames[n, self.contact]
        z = f.neutral[self.contact, 2]
        if self.trousers:
            # The upper gathers must also fit inside the red hem.
            extra = np.vstack([leg.points(n)[31::2, ::2].reshape(-1, 3)
                               for leg in self.trousers])
            raw = np.vstack((raw, extra))
            z = np.r_[z, np.full(len(extra), .695)]
        skin = ((raw-p.origin)@p.spin-hinge)@frame
        # Sample at regular intervals, then interpolate at the actual
        # height of each of the 128 meridians.
        grid = np.linspace(levels.min()-.008, levels.max()+.008, 54)
        support = skin[:, :2]@self.planes
        hull = []
        for h in grid:
            delta = abs(skin[:, 2]-h)
            near = delta < .221
            bias = 11.7*delta[near]**2+10.*np.maximum(0., abs(z[near]-.937-h)-.42)**2
            hull.append((support[near]-bias[:, None]).max(axis=0))
        hull = gaussian_filter1d(np.array(hull), 1.03, axis=0)
        index = (levels-grid[0])/(grid[1]-grid[0])
        lo = index.astype(int)
        return hull[lo]+(index-lo)[:, :, None]*(hull[lo+1]-hull[lo])

    def points(self, n):
        p = self.figure.poses[n]
        belt = self.belt
        waist = belt.points(n)[-3]-.0041*belt.out
        legs = np.array([(k-h)@p.spin for h, k, _ in p.legs.values()])
        up = np.array([0., 0., 1.])
        down = unit(legs.mean(axis=0))
        bend = np.arccos(np.clip(-down[2], -1., 1.))
        # Bisect the hip bend with a small bias towards the torso.
        # Rotating each section independently can fold the cloth back
        # through itself where the knee approaches the chest.
        frame = align(up, up-.85*down)
        hinge = np.array([0., .017, .937])
        top = (waist-hinge)@frame
        angle, t = self.axis, self.t
        front = .5-.5*np.sin(angle)
        hem = self.drop+.009*np.sin(5.*angle+.6)**2
        hem -= smooth((bend-.42)/1.11)*front*(.047+.174*self.drop)
        hem += .01*(.5-np.cos(angle)**2)
        hem = np.maximum(hem, .095-top[:, 2])
        levels = (1.-t)*top[:, 2]-t*hem
        dist = self.support(n, hinge, frame, levels)
        # Preserve spacing along the belt and aim the folds at the hem.
        rise = top[:, :2].mean(axis=0)
        c = down@frame
        f = t[:, :, None]
        pivot = rise*(1.-f)+f*hem[:, :, None]*c[:2]/-c[2]
        raw = top[:, :2]-rise
        ray = unit(unit(raw)*(1.-f)+f*belt.out[:, :2])
        pleat = (.004+.007*t)*(.864*np.cos(14.*angle+.56*t)+.57*np.sin(23.*angle-1.39*t))
        ease = .015+.018*t+pleat
        if self.figure.take.index in (3, 10):
            ease = .008+.004*t+.49*pleat
        reach = np.maximum(.057, dist-pivot@self.planes)+ease[:, :, None]
        r = np.min(reach/np.maximum(.001, ray@self.planes), axis=2)
        radius = gaussian_filter1d(r, 1.24, axis=1, mode='wrap')
        start = np.linalg.norm(raw, axis=1)
        radius = start+smooth(t/.091)*(radius-start)
        v = np.dstack((pivot+ray*radius[:, :, None], levels))
        return (hinge+v@frame.T)@p.spin.T+p.origin

    def panel(self, n, shape, back, width, length):
        """Follow the pleats over the raised knee. Free the tip at the hem."""
        p = self.figure.poses[n]
        axis = np.linspace(-1., 1., 31)[None, :]
        # Interpolate in arc length to keep a flat strip on a flared skirt.
        section = shape[:, (0 if back else 64)+np.arange(-22, 23)]
        lengths = np.linalg.norm(np.diff(section, axis=1), axis=2)
        lengths = gaussian_filter1d(lengths, 1.46, axis=0)
        s = np.cumsum(lengths, axis=1)
        s = np.column_stack((np.zeros(len(s)), s))-s[:, 21:22]
        offset = (1.-.061*self.t)*axis*width
        cols = np.stack([np.interp(x, u, np.arange(len(u))) for x, u in zip(offset, s)])
        j = np.minimum(cols.astype(int), section.shape[1]-2)
        i = np.arange(len(shape))[:, None]
        strip = section[i, j]+(cols-j)[:, :, None]*(section[i, j+1]-section[i, j])
        wide = strip[:, -1]-strip[:, 0]
        # Ease the turn over the belt. An offset measured against
        # individual pleats can crease back through the neighbouring row.
        tangent = gaussian_filter1d(np.gradient(strip, axis=0), 4.2, axis=0)
        local = gaussian_filter1d(tangent, 3., axis=1)
        normal = unit(np.cross(wide[:, None], local))
        fold = .0037*np.cos(7.3*axis-.71*self.t)
        apron = strip+normal*(.018+fold)[:, :, None]
        # Start at the belt and ease over the first pleat.
        apron[0] = strip[0]+normal[0]*.008
        t = np.linspace(0., 1., 19)[1:, None, None]
        free = apron[-1]+t*(0., 0., -length)
        free += (.028+.153*length)*np.sin(t*1.44)*normal[-1]
        free += .004*t*np.sin(2.4*t+7.*axis[:, :, None])*p.spin[:, 1]
        return np.concatenate((apron, free))

    def pose(self, n):
        shape = self.points(n)
        if self.wrap is not None:
            fit(self.wrap, shape)
        for mesh, back, width, length in self.panels:
            fit(mesh, self.panel(n, shape, back, width, length))


class Gown:
    def __init__(self, root, f, belt, cloth, edge, *, shoes, width, depth, lift=.058, flutes=19, trim=True):
        self.f, self.belt = f, belt
        self.shoes = shoes
        self.width, self.depth, self.lift = width, depth, lift
        self.flutes = flutes
        self.trim = trim
        self.t = np.linspace(0., 1., 55)[:, None]
        self.angle = np.arange(128)[None, :]*tau/128.
        self.drift = spring(f.take, [[p.hip.x, p.hip.y, p.gust, p.spine.z] for p in f.take.poses],
                          force=53., drag=9.)
        # Each row follows the envelope of the legs. Sample the skinned
        # surface, not just a cylinder along the long axis of each bone.
        self.legs = (f.neutral[:, 2] < 1.138)&(np.sum(f.weights[:, [1, 2, 6, 7]], axis=1) < .032)
        self.skin = f.frames[:, self.legs].astype(float)
        form = self.points(0)
        self.form = form
        self.gown = fabric_mesh('Pleated skirt', form, cloth, root, thickness=.0067)
        self.trims = [fabric_mesh('Brocaded hem', stripe, edge, root, thickness=.0036)
                    for stripe in self.edges(form)] if trim else []

    def points(self, n):
        t = self.t
        knee = self.f.poses[n]
        waist = self.belt.points(n)[8]@knee.spin.T+knee.origin
        pivot = waist.mean(axis=0)
        left, right = knee.legs.values()
        x, y, swell, twist = self.drift[n]
        offset = np.array([x, y, 0.])-np.asarray(self.f.take.poses[n].hip)
        # Move the upper folds with the belt. Add fullness and a little
        # trailing motion across the bias on the way to the hem.
        weight = smooth((t-.39)/.52)
        z = self.lift+.012*np.sin(self.angle*5.+1.31)+.012*np.sin(self.angle*3.)
        z -= np.maximum(.0, np.cos(self.angle))*.021
        if self.f.take.index == 5:
            # The front is lifted over the insteps and the right knee.
            # Leave the back long and keep the gold border on the fold.
            z += .062-.062*np.cos(self.angle)
            z += .078*(.5+.5*np.cos(self.angle-2.71))**5
        levels = waist[None, :, 2]*(1.-t)+t*z
        centre = (1.-t)*pivot[:2]
        centre += np.sin(t*pi)*((left[1]+right[1])*.5-pivot*.5)[:2]*.739
        centre += t*(left[2]+right[2])[:2]*.5
        centre += np.sin(pi*t)*offset[:2]*.52
        centre[:, 1] += .023*t[:, 0]**2
        angle = self.angle-twist*(1.-weight)+.053*np.sin(4.1*t+swell*.359)*np.sin(t*pi)
        ray = np.stack((np.sin(angle), np.cos(angle)), axis=2)
        raw = np.vstack([self.skin[n], *(shoe.contact(n) for shoe in self.shoes)])
        # A moving set of horizontal support planes mirrors the leg flexion
        # without a simulation cache. Round the contact over several pleats.
        a = np.arange(32)*tau/32
        normals = np.stack((np.sin(a), np.cos(a)))
        projection = raw[:, :2]@normals
        planes = []
        for h, xy in zip(levels.mean(axis=1), centre):
            delta = raw[:, 2]-h
            near = abs(delta) < .137
            if not near.any():
                raise ValueError('No support for skirt course')
            planes.append((projection[near]-9.37*delta[near, None]**2).max(axis=0)-xy@normals)
        planes = gaussian_filter1d(np.array(planes), 1.44, axis=0)
        support = np.min((planes[:, None]+.024)/np.maximum(.001, ray@normals), axis=2)
        support = gaussian_filter1d(support, 1.78, axis=1, mode='wrap')
        w = .195+(self.width-.195)*t
        d = .149+(self.depth-.149)*t
        lower = 1./np.sqrt((ray[:, :, 0]/w)**2+(ray[:, :, 1]/d)**2)
        r = .5*(support+lower+np.hypot(support-lower, .038))
        phase = self.flutes*self.angle+.731*np.sin(self.angle*5.+t*3.62)
        shift = .21*swell*np.sin(pi*t)+1.92*t+.68*np.sin(self.angle*3.13)
        fold = .725*np.sin(phase+shift)+.22*np.cos(phase*2.+2.*shift)+.27*np.cos(self.angle*11.+5.*t)
        r += (.013+.021*t)*(.86+fold)
        out = centre[:, None, :]+r[:, :, None]*ray
        form = np.dstack((out, levels))
        attach = smooth(t/.187)[:, :, None]
        return waist*(1.-attach)+form*attach

    def edges(self, net):
        centre = net.mean(1, keepdims=True)
        return [(net[k]-centre[k])*[1.009, 1.009, 1.]+centre[k]
                for k in (slice(-7, -5), slice(-4, None))]

    def pose(self, n):
        form = self.points(n)
        self.form = form
        fit(self.gown, form)
        for stripe, v in zip(self.trims, self.edges(form)):
            fit(stripe, v)


class Peplum:
    """Carry Ariel's short blue overskirt on the pleats beneath it."""

    def __init__(self, root, gown, cloth, lace):
        self.gown = gown
        self.parts = [fabric_mesh(name, v, mat, root, thickness=.0035)
                    for name, v, mat in zip(('Peplum', 'Hem'), self.forms(), (cloth, lace))]

    def forms(self):
        pleats = self.gown.form[2:10]
        # The belt and the seat move independently. Attach to the same
        # courses of the long skirt through the whole bow.
        axis = pleats-pleats.mean(axis=1, keepdims=True)
        axis[:, :, 2] = 0.
        out = axis/np.linalg.norm(axis, axis=2, keepdims=True)
        t = np.linspace(0., 1., len(pleats))[:, None]
        folds = .026+.004*np.cos(21.*self.gown.angle-.63*t)
        cloth = pleats+out*(.008+t*folds)[:, :, None]
        return cloth, cloth[-2:]+out[-2:]*.003

    def pose(self, n):
        for ob, v in zip(self.parts, self.forms()):
            fit(ob, v)


class Train:
    """An open-backed coat train or a long shoulder cape with a satin reverse."""

    def __init__(self, root, f, outer, inner, edge, *, width=.393, length=1.34, neck=1.49,
                 shoulder=.232, lining=.17, trim=.005):
        self.f = f
        self.width, self.length, self.neck = width, length, neck
        self.shoulder, self.lining, self.trim = shoulder, lining, trim
        self.air = spring(f.take, [[p.hip.x, p.hip.y, p.spine.z, p.gust] for p in f.take.poses],
                        force=42., drag=8.6)
        form = self.points(0)
        self.train = fabric_mesh('Train', form, outer, root, inside=inner,
                               reverse=False, closed=False, thickness=.008)
        self.strips = [fabric_mesh('Bound edge', v, edge, root, closed=False, thickness=.004)
                     for v in self.borders(form)]

    def points(self, n):
        p = self.f.poses[n]
        x, y, spin, gust = self.air[n]
        u = np.linspace(-1., 1., 87)[None, :]
        t = np.linspace(0., 1., 61)[:, None]
        # A circular shoulder yoke opens into two free edges.
        a = u*1.753
        start = np.column_stack((self.shoulder*np.sin(a[0]), .018+self.lining*np.cos(a[0]),
                              self.neck-.021*u[0]**2))
        top = start@p.spin.T+p.origin
        fall = np.minimum(self.length, top[:, 2]-.069)
        z = top[:, 2]-t*fall+.029*t*np.cos(14.1*u)+.0035*gust*t*t
        w = self.shoulder+(self.width-self.shoulder)*t**1.17
        fullness = .021*t*np.sin(5.*t+6.*u+.45*gust)+.027*t**2
        wind = t**1.82*gust/(1.+.137*abs(gust))
        xx = w*np.sin(u*1.334)+.009*np.sin(22.*u+3.1*t)-.013*wind
        yy = .348+.116*t+(.038+.023*t)*np.sin(19.91*u+1.4*t)
        yy += .018*wind+fullness-(.281+.064*t)*u**4
        if self.f.take.role == 'cast':
            # Wind carries the train towards the chamber wall.
            yy -= .093*t
            xx -= .114*smooth(t/.67)
        angle = spin*(1.-.481*t)
        a = np.cos(angle)
        b = np.sin(angle)
        midx = x*(1.-.33*t)
        midy = y*(1.-.34*t)
        gx = midx+a*xx-b*yy
        gy = midy+b*xx+a*yy
        target = np.stack((gx, gy, z), axis=2)
        base = top[None, :, :]+np.stack([np.zeros_like(z), np.zeros_like(z), z-top[:, 2]], axis=2)
        return base+(target-base)*smooth(t/.317)[:, :, None]

    def borders(self, net):
        for s in (-1, 1):
            v = net[:, 0:3] if s == -1 else net[:, -3:]
            yield v+[s*self.trim*.317, -self.trim, .0]

    def pose(self, n):
        net = self.points(n)
        fit(self.train, net)
        for edge, p in zip(self.strips, self.borders(net)):
            fit(edge, p)


class Swallowtail(Train):
    """Lo Pan's two satin tails part at the belt and pool behind his shoes."""

    def __init__(self, root, f, side, outer, lining, edge):
        self.side = side
        super().__init__(root, f, outer, lining, edge, width=.218, length=1.19,
                         neck=1.053, shoulder=.146, lining=.112, trim=.0026)

    def points(self, n):
        coat = super().points(n)
        tail = coat[:, :44] if self.side < 0 else coat[:, 43:]
        t = np.linspace(0., 1., len(tail))[:, None]
        u = np.linspace(0., 1., tail.shape[1])[None, :]
        outside = (1.-u) if self.side < 0 else u
        # Give the centre a deep vent. The outside corners taper on the
        # bias and the two tips meet the floor at different distances.
        tip = np.sin(pi*outside**.87)
        # Carry most of the slack just above the floor. Above the knees
        # let the weight of the tail act directly below the back seam.
        plumb = (1.-smooth((t-.307)/.541))*.573
        at = tail[0:1, :, :2]
        clearance = np.stack([self.side*.024*outside, .164-.047*outside], axis=2)
        fall = at+smooth(t/.413)[:, :, None]*clearance
        tail[:, :, :2] += plumb[:, :, None]*(fall-tail[:, :, :2])
        loose = smooth((t-.176)/.694)
        tail[:, :, 0] += self.side*loose*(.014+.067*t*(1.-outside))
        tail[:, :, 1] += loose*(.012+.201*outside**4)
        tail[:, :, 2] += .322*t*t*(1.-outside)**2+.043*t**2*outside**8
        contact = smooth((t-.793)/.207)*smooth(tip*1.34)
        curl = .011+.005*np.cos(17.*u-5.2*t)
        tail[:, :, 2] += contact*(curl-tail[:, :, 2])
        trail = (.322 if self.side < 0 else .224)*tip
        tail[:, :, 1] += contact*trail
        tail[:, :, 0] += self.side*contact*.084*tip
        # The silk on the floor slides only a little as he recoils.
        # Carry the slack above it instead of sweeping it out of shot.
        anchor = smooth((t-.503)/.497)
        x = self.side*(.082+.142*outside+.055*tip)
        y = .387+trail-.038*outside+.019*np.cos(21.*u)
        if self.f.take.ritual:
            # He sets the near foot further forward in the casting stance.
            y += .109*tip
            x += self.side*.063*tip
        tail[:, :, 0] += .928*anchor*(x-tail[:, :, 0])
        tail[:, :, 1] += .912*anchor*(y-tail[:, :, 1])
        return tail


class Greatcoat(Train):
    """Tauron's mantle turns back to show two long panels of ash silk."""

    def __init__(self, root, f, pile, dark, ash, gold):
        super().__init__(root, f, pile, dark, gold, width=.399, length=1.175, trim=.0036)
        # The dark lining recedes behind the legs. The turns in front
        # of it are cut from a lighter silk, inside and out.
        self.train.data.materials.append(ash)
        self.train.data.materials.append(ash)
        self.train.data.polygons.foreach_set('material_index',
            np.broadcast_to(np.where(abs(np.arange(86)-42.5) > 23., 2, 0), (60, 86)).ravel().astype(np.int32))

    def points(self, n):
        net = super().points(n)
        pose = self.f.poses[n]
        t = np.linspace(0., 1., len(net))[:, None]
        u = np.linspace(-1., 1., net.shape[1])[None, :]
        # Open the folds at the shoulder. Keep the ash panels at
        # the back of the legs when the wearer takes a long stride.
        spread = smooth(t/.293)*smooth((abs(u)-.44)/.56)
        net += (.053*spread*(1.-t)**.51*np.sign(u))[:, :, None]*pose.spin[:, 0]
        net += ((.063+.176*abs(u)**4)*spread)[:, :, None]*pose.spin[:, 1]
        net[:, :, 2] -= .187*abs(u)**3*(1.-t)*smooth(t/.4)
        return net


class Panoply:
    """Scarlet hanging sleeve sewn along the underside of the lifted arm."""

    def __init__(self, root, sleeve, outer, ash, gold):
        self.sleeve = sleeve
        f = self.f = sleeve.f
        side = self.side = sleeve.side
        self.lag = spring(f.take, [[*p.arms[side][-1], k.gust]
                                  for p, k in zip(f.poses, f.take.poses)], 66., 10.)
        self.use = f.weights[:, [1, 2, 6, 7]].sum(axis=1) < .11
        net = self.points(0)
        self.shell = fabric_mesh('Hanging sleeve', net, outer, root, closed=False,
                                 thickness=.0048, reverse=side > 0)
        self.shell.data.materials.append(gold)
        self.shell.data.materials.append(ash)
        row, col = np.indices((len(net)-1, net.shape[1]-1))
        dye = np.where(col < 13, 2, (col == net.shape[1]-2) | (row == len(net)-2))
        self.shell.data.polygons.foreach_set('material_index', dye.astype(np.int32).ravel())

    def points(self, n):
        pose = self.f.poses[n]
        out = self.side*pose.spin[:, 0]
        back = pose.spin[:, 1]
        w = pose.arms[self.side][-1]
        skin = self.sleeve.forms(n)[0][15:55]
        s = np.linspace(0., 1., len(skin))[:, None]
        t = np.linspace(0., 1., 45)[:, None, None]
        # A continuous seam on the actual sleeve, including the hinge
        # at the elbow. Push the pleats out as the arm comes to the side.
        middle = skin.mean(axis=1)
        radial = unit(skin-middle[:, None])
        direction = unit(np.array([0., 0., -.975])+.39*back+.67*out)
        score = radial@direction
        weight = np.exp(167.*(score-score.max(axis=1, keepdims=True)))
        top = np.sum((weight/weight.sum(axis=1, keepdims=True))[:, :, None]*skin, axis=1)
        net = top[None]+unit(top-middle)[None]*(.023*smooth(t/.148))
        push = self.lag[n, :3]-w
        raised = smooth((w[2]-1.113)/.541)
        pleat = .019*np.sin(s*19.+t*2.1)+.006*np.sin(s*42.+t*1.39)
        net += back*(.039*t+pleat*smooth(t/.33)+.017*self.lag[n, 3]*t)
        net += t*t*push*.31
        net += out*(.013*t+(.104*(1.-raised)+.041*raised)*s*smooth(t/.617))
        # The lining continues to the calf inside the shorter
        # scarlet sleeve. Leave a step where the two panels meet.
        lined = 1.-smooth((s-.30)/.041)
        length = np.minimum(.649+.143*raised+.276*lined, top[:, 2:3]-.199)
        net[:, :, 2] -= (length*t)[:, :, 0]
        # When the cloth touches the hip or passes a bent knee, let
        # the side hang outside the silhouette of the moving wearer.
        side = unit(out*[1., 1., 0.])
        body = self.f.frames[n, self.use]
        grid = np.linspace(.0, 1.6, 161)
        at = np.clip(np.rint(body[:, 2]*100).astype(int), 0, 160)
        support = np.full(len(grid), -2.)
        np.maximum.at(support, at, body@side)
        support = np.max(support-6.7*(grid[:, None]-grid)**2, axis=1)
        limit = np.interp(net[:, :, 2], grid, support)+.029
        diff = limit-net@side
        net += (.5*(diff+np.hypot(diff, .018)))[:, :, None]*smooth(t/.119)*side
        return net

    def pose(self, n):
        fit(self.shell, self.points(n))
