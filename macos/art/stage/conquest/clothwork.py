"""Construction and fitting tools for the standing costumes, in metres."""
from math import tau

import numpy as np
from mathutils import Matrix
from scipy.interpolate import CubicSpline

from anatomy import smooth, turn
from brocade import fabric_mesh, fit
from craft import cord, ellipsoid, lathe, link, mesh, subdiv, surface, thicken
from drape import unit
from regalia import contour_edges, path, waist
from wardrobe import rgb


def cloth(name, color, sheen=.16, rough=.513):
    return surface(name, rgb(color), rough, sheen=sheen, grain=189, depth=.000617, bruise=.273)


def fitted(figure, mat, mask):
    """Dress this part of the articulated mesh with a fitted lining."""
    ob = figure.skin.data
    slot = len(ob.materials)
    ob.materials.append(mat)
    indices = np.empty(len(ob.polygons), np.int32)
    ob.polygons.foreach_get('material_index', indices)
    for j, face in enumerate(figure.faces):
        if sum(mask[i] for i in face)*2 >= len(face):
            indices[j] = slot
    ob.polygons.foreach_set('material_index', indices)


def braid(body, line, mat, r=.0025):
    return cord('Passementerie', line, r, mat, body, sides=2)


def closed(body, line, mat, r=.0025):
    return braid(body, np.concatenate([line, line[:2]]), mat, r)


def brooch(body, at, metal, stone, r=.024, depth=1., spokes=12):
    ob = link('Fastening', pos=at, parent=body)
    ob.scale = (r, r*depth, r)
    ellipsoid('Mount', (0., 0., 0.), (1., .27, 1.), metal, ob, n=32)
    ellipsoid('Stone', (0., -.21, 0.), (.684, .31, .684), stone, ob, n=24)
    for j in range(spokes):
        a = tau*j/spokes
        ellipsoid('Granulation', (.872*np.cos(a), -.164, .872*np.sin(a)),
                  (.129,)*3, metal, ob, n=12)
    return ob


def seat(pin, point, span, clearance):
    """Set a clasp on the bias of the cloth between two courses.

    Keep the shank inside the cloth. Measure the lift along the local
    normal so the rolled edge of the setting stays clear of the fabric.
    """
    _, dy, dz = span
    normal = np.array((0., -dz, dy))/np.hypot(dy, dz)
    pin.rotation_euler.x = -np.arctan2(dy, dz)
    pin.location = point+clearance*normal


class BoundCloth:
    """Mark the seam in the bind pose, then seat it on the moving figure."""

    def __init__(self, root, figure, inside, mat, trim, name):
        # Interpolate each crossing once on the undressed mesh. An
        # entire face selected by its centre leaves steps along the edge.
        edges = {}
        faces = []
        def point(a, b):
            return edges.setdefault((min(a, b), max(a, b)), len(edges))
        for face in figure.faces:
            out = []
            for a, b in zip(face, face[1:]+face[:1]):
                if inside[a] > 0.:
                    out.append(point(a, a))
                if (inside[a] > 0.) != (inside[b] > 0.):
                    out.append(point(a, b))
            if len(out) > 2:
                faces.append(tuple(out))
        self.a, self.b = a, b = np.array(list(edges)).T
        self.t = np.divide(inside[a], inside[a]-inside[b],
                         out=np.zeros(len(a)), where=a != b)[:, None]
        self.figure = figure
        ob = self.ob = mesh(name, self.points(0), faces, mat, root)
        ob.data.materials.append(trim)
        subdiv(ob, 2)
        fit_skin = ob.modifiers.new('Fitted seams', 'SHRINKWRAP')
        fit_skin.target = figure.skin
        fit_skin.wrap_mode = 'ABOVE_SURFACE'
        fit_skin.offset = .005
        thicken(ob, .0039)
        ob.modifiers[-1].material_offset_rim = 1

    def points(self, n):
        v = self.figure.frames[n]
        return v[self.a]+(v[self.b]-v[self.a])*self.t

    def pose(self, n):
        fit(self.ob, self.points(n))


class Breeches(BoundCloth):
    """Tuck the wool into the boots and gather it under the belt."""

    def __init__(self, root, figure, wool):
        x, y, z = figure.neutral.T
        arm = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
        inside = np.minimum.reduce([.32-arm, z-.427, 1.068-z])
        super().__init__(root, figure, inside, wool, wool, 'Breeches')
        # Set the folds in the bind pose. Their crests then follow the
        # same leg weights through both the stride and the bent knee.
        x, y, z = (figure.neutral[self.a]+self.t*(figure.neutral[self.b]-figure.neutral[self.a])).T
        a = np.arctan2(abs(x)-.103, .016-y)
        fade = smooth((z-.443)/.11)*smooth((1.073-z)/.051)
        waves = .63+.19*np.cos(63.*z+2.7*np.sin(3.*a))+.153*np.cos(5.*a-6.*z)
        waves *= 1.-.353*np.exp(-((z-.758)/.117)**2)
        weight = self.ob.vertex_groups.new(name='Ease')
        for i, value in enumerate(waves*fade):
            weight.add([i], float(value), 'REPLACE')
        fold = self.ob.modifiers.new('Gather', 'DISPLACE')
        fold.vertex_group = weight.name
        fold.strength = .022
        fold.mid_level = .0
        self.ob.modifiers.move(len(self.ob.modifiers)-1, len(self.ob.modifiers)-2)


class Jerkin(BoundCloth):
    """Trace the armholes on the body and keep them on the moving shoulder."""
    def __init__(self, root, figure, mat, trim, *, neck=1.528):
        x, y, z = figure.neutral.T
        arm = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
        bias = smooth((z-1.278)/.129)
        inside = np.minimum.reduce([.51-arm, (z-1.107)*12., (neck-z)*17.,
                                    (.195-.041*bias-abs(x))*21.])
        super().__init__(root, figure, inside, mat, trim, 'Bound armholes')


class Doublet:
    """Taut supporting courses across the torso, independent of the arms."""

    def __init__(self, figure):
        self.heights = np.linspace(1.025, 1.504, 53)
        indices = contour_edges(figure, figure.weights[:, 0] > .815)
        sections = np.stack([waist(figure, h, 0., indices) for h in self.heights])
        self.axis = np.arange(128)*tau/128.
        self.out = np.stack([np.sin(self.axis), np.cos(self.axis), np.zeros(128)], axis=1)
        self.radius = np.sum(sections*self.out, axis=2)

    def cut(self, body, mat, hem, neck, ease=.009, fold=.001, steps=51):
        t = np.linspace(0., 1., steps)[:, None]
        a = self.axis[None, :]
        z = (1.-t)*hem+t*neck+np.zeros_like(a)
        n = np.clip((z-1.025)*(len(self.heights)-1)/.479, 0., len(self.heights)-1.00001)
        j = n.astype(int)
        k = np.arange(128)
        radius = self.radius[j, k]+(self.radius[j+1, k]-self.radius[j, k])*(n-j)
        radius += ease+fold*(1.03+.53*np.sin(17.*a+2.3*t)+.39*np.sin(23.*a-3.*t))
        net = radius[:, :, None]*self.out
        net[:, :, 2] = z
        if mat is not None:
            fabric_mesh('Tailored panel', net, mat, body, thickness=.006, reverse=True)
        return net


def mantle(body, courses, mat, edge=None, flutes=15., fold=.004, steps=40, trim=(0, -1), inlay=None):
    """Biased rings. Courses give level, width, depth, centre, front drop.

    An optional boolean inlay picks out the gilt faces on the cloth before
    subdivision. One row per interval, one column per spoke.
    """
    h, w, d, y, dip = path(courses, steps).T[:, :, None]
    a = np.linspace(0., tau, 128, endpoint=False)[None, :]
    t = np.linspace(0., 1., steps)[:, None]
    f = fold*(.61*np.sin(flutes*a+2.14*t)+.46*np.sin((flutes+8.)*a-5.1*t))
    x = (w+f)*np.sin(a)
    y = y+(d+f)*np.cos(a)
    z = h-dip*np.maximum(0., -np.cos(a))**2.71+.41*f
    form = np.stack((x, y, z), axis=2)
    panel = fabric_mesh('Mantle', form, mat, body, thickness=.0054)
    if inlay is not None:
        if edge is None or inlay.shape != (steps-1, len(a[0])):
            raise ValueError('Gilt facing must follow the mantle courses')
        panel.data.materials.append(edge)
        panel.data.polygons.foreach_set('material_index', inlay.astype(np.int32).ravel())
    if edge:
        for k in trim:
            closed(body, form[k], edge, .0037)
    return form


def ring(body, shape, mat, rounding=1):
    # Course profiles are ordered around the section, including its return.
    pts = lathe('Course', (0., 0., 0.), shape, mat, body, n=96)
    return subdiv(pts, rounding) if rounding else pts


class Sleeve:
    """Curved rings about a moving elbow, carrying their seam round the bend."""

    def __init__(self, root, f, side, material, edge, profile, fold=.0045, band=.058, hem=True, drop=0.):
        self.f, self.side = f, side
        # The material follows the arm, not a world-space vertical vector.
        # Axis distance starts at zero at the shoulder and ends at .648.
        self.side_index = 1 if side < 0 else 6
        s, r = np.array(profile).T
        self.arc = np.linspace(s[0], s[-1], 57)
        self.radius = CubicSpline(s, r, bc_type='natural')(self.arc)[:, None]
        self.fold = fold
        self.band = band
        self.hem = hem
        self.drop = drop
        forms = self.forms(0)
        self.parts = [fabric_mesh(name, v, material if j == 0 else edge, root,
                     thickness=.0054 if j == 0 else .0038, reverse=True)
                    for j, (name, v) in enumerate(zip(('Sleeve', 'Braid', 'Piping'), forms))]

    def forms(self, n):
        return self.tube(n, self.drop)

    def tube(self, n, drop):
        p = self.f.poses[n]
        a, b, c = p.arms[self.side]
        upper, lower = unit(b-a), unit(c-b)
        s = self.arc[:, None]
        # Round off the join of the two bones over the elbow.
        hinge = np.maximum(.0, s-.342)
        hinge += np.maximum(.0, .06-np.abs(s-.342))**2/.24
        mid = a+s*upper+hinge*(lower-upper)
        z = unit(np.gradient(mid, axis=0))
        # Transport a frame from the bind pose along this centreline.
        r = p.rotations[self.side_index]
        first = unit(np.cross(r[:, 1], upper))
        denom = 1.+z@upper
        x = first-(upper+z)*((z@first)/denom)[:, None]
        y = np.cross(z, x)
        t = np.arange(52)*tau/52
        out = x[:, None]*np.cos(t)[None, :, None]+y[:, None]*np.sin(t)[None, :, None]
        length = self.arc[-1]
        f = self.fold*(.71*np.cos(7.*t-11.*s)+.46*np.sin(13.*t+17.*s) +
                     .793*np.sin(89.*s+2.17*np.sin(4.*t)))
        f *= smooth((s-self.arc[0])/.08)*smooth((length-s)/.023)
        radius = self.radius+f
        form = mid[:, None]+out*radius[:, :, None]
        if drop:
            # A bell sleeve falls from the elbow. As the arm goes
            # overhead, the extra cloth collects around the upper arm.
            low = np.maximum(0., -out[:, :, 2])
            drape = smooth(s/length)
            fall = .9*low**1.42+.1*z[:, 2, None]**2
            form[:, :, 2] -= drop*fall*drape*(1.+.047*np.cos(8.*t-6.*s))
        forms = [form]
        if self.hem:
            m = max(3, round(self.band*56./(length-self.arc[0])))
            forms.append(form[-m:]+.0036*out[-m:])
            forms.append(form[-m-2:-m]+out[-m-2:-m]*.005)
        return forms

    def pose(self, n):
        for ob, v in zip(self.parts, self.forms(n)):
            fit(ob, v)


class PaddedSleeve(Sleeve):
    """Keep the shoulder cap on the outside of Tauron's stiff collar."""

    def forms(self, n):
        forms = super().forms(n)
        pose = self.f.poses[n]
        shoulder = (forms[0]-pose.origin)@pose.spin
        x, y, z = shoulder.transpose(2, 0, 1)
        height = smooth((z-1.419)/.158)
        width = .148+.087*height-.037*((y-.016)/.15)**2
        room = self.side*x-width
        # Fair the inside of the cap around the rigid turn of the collar.
        offset = .5*(np.hypot(room, .023)-room)
        weight = smooth((z-1.382)/.072)*smooth((.304-self.arc[:, None])/.109)
        forms[0] += self.side*(weight*offset)[:, :, None]*pose.spin[:, 0]
        return forms


class Trouser:
    """Gather the silk over Lo Pan's low shoes and carry it around the knee."""

    def __init__(self, root, f, side, mat):
        self.f, self.side = f, side
        self.across = turn(f.shape.stance[(side+1)//2][2])[:, 0]
        self.net = fabric_mesh('Gathered silk', self.points(0), mat, root, thickness=.004)

    def points(self, n):
        h, k, a = self.f.poses[n].legs[self.side]
        t = np.linspace(.07, 1.547, 62)[:, None]
        # One unit per bone, with a continuous tangent across the kneecap.
        bend = np.maximum(t-1., 0.)+np.maximum(.12-abs(t-1.), 0.)**2/.48
        centre = a+(k-a)*t+(h-2.*k+a)*bend
        z = unit(np.gradient(centre, axis=0))
        y = unit(np.cross(z, self.across))
        x = np.cross(y, z)
        w = np.arange(56)[None, :]*tau/56
        axis = x[:, None]*np.cos(w)[:, :, None]+y[:, None]*np.sin(w)[:, :, None]
        # The folds gather above each shoe, then soften over the thigh.
        r = CubicSpline([.07, .156, .214, .327, .67, .98, 1.23, 1.547],
                      [.052, .064, .089, .079, .087, .087, .101, .111], bc_type='natural')(t)
        r = r+.0053*np.cos(9.*w+1.94*t)+.004*np.cos(6.*w-4.*t)
        r += .008*np.exp(-((t-.311)/.268)**2)*np.cos(58.*t+2.4*np.sin(3.*w))
        centre += .008*x*self.side+.013*y
        return centre[:, None]+axis*r[:, :, None]

    def pose(self, n):
        fit(self.net, self.points(n))


class Shoe:
    """A folded boot following the shin and a last planted at the ankle."""

    def __init__(self, root, f, side, mat, welt, *, size=1., height=.341, greave=False):
        from freya import foot
        angle = f.shape.stance[(side+1)//2][2]
        ankle = f.ankles[side]
        shoe = link('Boot', pos=ankle, rot=(0., 0., angle), parent=root)
        shoe.scale = (size, size, 1.)
        foot(shoe, side, ankle[2], mat, welt)
        self.f, self.side = f, side
        self.shaft = link('Shaft', parent=root)
        self.shaft.rotation_mode = 'QUATERNION'
        self.ahead = turn(angle)[:, 1]
        a = np.arange(56)[None, :]*tau/56
        z = np.linspace(-.039, height, 75)[:, None]
        h = (z+.039)/(height+.039)
        radius = np.interp(h, [0., .084, .216, .49, .766, .939, 1.],
                          [.053, .049, .043, .052, .064, .066, .071])*size
        r = radius+.0034*np.sin(104.*z+1.4*np.cos(3.*a))+.002*np.cos(9.*a-22.*z)
        if greave:
            # Burnished greaves with a gold ridge along the shin. Just
            # the short leather fold over the instep remains flexible.
            lower = 1.-smooth((h-.134)/.243)
            r = radius+.0011*np.cos(4.*a)+lower*(r-radius)
            r += (.0026+.0065*np.maximum(.0, -np.sin(a))**4)*h**1.3
        x = side*(.007+.009*smooth(h*1.54))+np.cos(a)*r
        y = .016+np.sin(a)*r
        z = z+.014*np.sin(a)*h**5
        net = np.stack((x, y, z), axis=2)
        fabric_mesh('Leather', net, mat, self.shaft, thickness=.005)
        out = np.stack((np.cos(a), np.sin(a), a*0.), axis=2)
        if greave:
            stripe = net[12:-4, 41:44]+.0042*out[:, 41:44]
            fabric_mesh('Shin ridge', stripe, welt, self.shaft, thickness=.0027, closed=False)
        for k in (slice(10, 14), slice(-11, -8), slice(-4, None)):
            fabric_mesh('Cuff', net[k]+.004*out, welt, self.shaft, thickness=.0037)
        # Include the flared welt in the contact surface under a long gown.
        self.outline = (net[::6, ::2]+.005*out[:, ::2]).reshape(-1, 3)
        self.outline = np.vstack((self.outline, net[-1]+.005*out[0]))
        self.pose(0)

    def frame(self, n):
        _, k, a = self.f.poses[n].legs[self.side]
        z = unit(k-a)
        x = unit(np.cross(self.ahead, z))
        return a, np.column_stack([x, np.cross(z, x), z])

    def contact(self, n):
        at, basis = self.frame(n)
        return self.outline@basis.T+at

    def pose(self, n):
        at, basis = self.frame(n)
        self.shaft.location = at
        self.shaft.rotation_quaternion = Matrix(basis).to_quaternion()



class HangingSleeve(Sleeve):
    """A continuous open sleeve with the spare cloth on its underside.

    The binding stays sewn to one ring. Cloth below the forearm falls
    vertically even when the forearm points up. Let the excess gather
    toward the elbow when the arm is raised above the shoulder.
    """
    def __init__(self, root, f, side, material, lining, trim, profile, *,
                 drop, fold=.003, band=.015):
        # Sleeve.tube winds the support rings toward the arm. The
        # solidify modifier builds the outside on the second material.
        super().__init__(root, f, side, lining, trim, profile, fold, band, drop=drop)
        cuff = self.parts[0]
        cuff.data.materials.append(material)
        cuff.modifiers[-1].material_offset = 1
        cuff.modifiers[-1].material_offset_rim = 1

    def forms(self, n):
        # Construct the tubes on a parallel-transport frame, so a vertical
        # forearm can pass the zenith without a discontinuity in the weave.
        extra = self.drop
        form, edge, piping = self.tube(n, 0.)
        s = self.arc[:, None]
        a = np.arange(form.shape[1])*tau/form.shape[1]
        arm = self.f.poses[n].arms[self.side]
        axis = unit(arm[2]-arm[1])
        out = unit(form-form.mean(axis=1, keepdims=True))
        rise = axis[2]
        length = smooth((s-.163)/(s[-1]-.163))
        # Broaden the underside into a teardrop. Clamp the fulling on the
        # high side so the back of the hand is always clear of the edge.
        gathered = smooth((rise-.45)/.56)
        upper = unit(arm[1]-arm[0])
        direction = np.array([0., 0., -1.])+.847*gathered*upper
        below = smooth((.065+out@direction)/.93)
        elbow = smooth((s-.112)/.242)
        fall = extra*(length*(below*(1.-.22*gathered)+.136*gathered)+
                      .58*(elbow-length)*below*gathered)
        fall *= 1.+.041*np.cos(7.*a-3.*s)+.028*np.sin(11.*a+5.*s)
        change = (self.fold*np.cos(8.*a+3.9*s)*below*length)[:, :, None]*out
        change += out*(.153*fall*gathered)[:, :, None]
        change[:, :, 2] -= fall
        # The back edge trails the front a little at the hand.
        change -= axis*(.12*fall[:, :, None])
        m = len(edge)
        return [form+change, edge+change[-m:], piping+change[-m-2:-m]]
