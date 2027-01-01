"""An ocular globe, wet margin, caruncle, limbal ring and articulated iris.
The iris grid tracks a point in space sliding on the curved corneal surface.
No painted or camera-facing cards.
"""
import numpy as np
from math import pi, cos, sin
from craft import bsdf, ellipsoid, emitter, grid, shader_node, surface
from .features import capsule, aperture
from .sitter import gate, g


def color_data(ob, name, c):
    a = ob.data.color_attributes.new(name=name, type='FLOAT_COLOR', domain='POINT')
    a.data.foreach_set('color', np.asarray(np.column_stack((c, np.ones(len(c)))), np.float32).ravel())


def setcolor(m, label):
    node = shader_node(m, 'Attribute', attribute_name=label)
    bsdf(m, 'Base Color', node.outputs['Color'])
    return node.outputs['Color']


def eyeball(s, head, side):
    base = surface('Scleral tissue', (.48, .42, .34), .20)
    color = setcolor(base, 'sclera')
    bsdf(base, 'Specular IOR Level', .14)
    bsdf(base, 'Subsurface Weight', .105)
    bsdf(base, 'Subsurface Scale', .00122)
    bsdf(base, 'Coat Weight', .12)
    bsdf(base, 'Coat Roughness', .16)
    bsdf(base, 'Emission Color', color)
    bsdf(base, 'Emission Strength', .091 if s.index == 11 else .031)
    # A shallow corneal arc continuous into a recessed sclera to reach
    # the lateral canthus. Hidden rear cap closes inside the orbit.
    count = 136
    t, v = np.meshgrid(np.arange(count)*np.pi*2/count, np.linspace(.002, 1, 49))
    t, v = t.ravel(), v.ravel()
    dx = 17.45*v*np.cos(t)
    dz = 12.4*v*np.sin(t)
    x = side*(32.3+dx)
    z = dz-.25
    reach = gate(-dx, 8., 16.)*g(dz, 0, 9)
    y = capsule(s, x, z)-.012-3.61*reach+gate(v, .913, 1)*6.42+gate(dx, 14., 17.45)*1.41
    # Tuck the medial cap below the closed upper lid. Keep the
    # waterline at the corner fully supported.
    y += gate(-dx, 11.8, 15.4)*gate(z, -2.78, -.74)*s.of(.18, .23, .875, .25)
    ob = grid('Sclera', np.column_stack((x, y, z))*.001, count, base, head, closed=True, reverse=side > 0)
    m = gate(abs(dx), 5.4, 14.5)
    c = (np.array([.547, .474, .441])*(1-m[:, None]*.78)+np.array([.068, -.027, -.04])*m[:, None])
    c *= s.of(.461, .703, .577, .665)
    g0 = np.clip((dx-s.lo+32.3)/(s.hi-s.lo), 0., 1.)
    low = aperture(s, g0, side, False)
    high = aperture(s, g0, side, True)
    cloud = gate(z, high-3.72, high+.59)*.65+gate(z, low+2.01, low-.22)*.19
    moisture = .059*np.cos(dx*2.16+dz*.42)*np.cos(dz*.82)*m
    c *= (1.-cloud-moisture)[:, None]
    c += m[:, None]*np.array([.053, .012, .009])
    c *= np.maximum(.31, 1.-.31*(np.abs(dz)/5.)**1.33)[:, None]
    if s.index == 3:
        c *= np.array([.776, .69, .646])
    color_data(ob, 'sclera', c)
    pink = surface('Tear duct', (.298, .074, .052), .217)
    bsdf(pink, 'Subsurface Weight', .32)
    bsdf(pink, 'Subsurface Scale', .0014)
    # A small tapering wet crescent at the inside corner, tucked under
    # the lower lid. Most of the curved surface lies inside the globe.
    cols = 23
    t, p = np.meshgrid(np.linspace(-.061, .175, 28), np.arange(cols)*2.*np.pi/cols, indexing='ij')
    t, p = t.ravel(), p.ravel()
    k = np.clip((t+.061)/.236, 0., 1.)
    X = side*(s.lo+(s.hi-s.lo)*t)
    low = aperture(s, np.clip(t, 0, 1), side, False)
    u = np.sqrt(np.maximum(0., 1.-(2.*k-1.)**2))
    H = 1.31 if s.index == 11 else s.of(.73, .57, .968, .73)
    Z = low-.67+H*u*(np.sin(p)+.24)*(1.68-1.12*k)
    Y = capsule(s, X, Z)-3.44*(1.-t)**6-.43+u*.45*np.cos(p)+1.4*k**3
    grid('Lacrimal corner', np.stack([X, Y, Z], axis=1)*.001, cols, pink, head, closed=True, reverse=side < 0)
    return ob


class Lens:
    def __init__(self, s, head, side):
        self.side = side
        self.s = s
        eyeball(s, head, side)
        # Per-eye radial collarette, iris crypts, furrows, pigment and limbus.
        mat = surface('Iris • '+s.name, (.05, .041, .024), .264)
        socket = setcolor(mat, 'fibres')
        bsdf(mat, 'Specular IOR Level', .036)
        bsdf(mat, 'Coat Weight', .044)
        bsdf(mat, 'Coat Roughness', .123)
        bsdf(mat, 'Emission Color', socket)
        bsdf(mat, 'Emission Strength', s.of(.021, .054, .12, .055))
        n = 344
        rng = np.random.default_rng(4400+s.index+side)
        self.R = s.of(6.07, 6.19, 7.11, 6.07)
        if s.fit:
            self.R = s.fit.eyes.radius
        self.P = {4: .424, 5: .417, 10: .441, 11: .416, 13: .413}.get(s.index, s.of(.49, .481, .461, .477))
        ring = np.r_[.0001, .219, self.P-.019, np.linspace(self.P, 1., 49)]
        v, t = np.meshgrid(ring, np.arange(n)*pi*2/n, indexing='ij')
        sh = t+.024*np.sin(t*9+v*7)
        grain = rng.uniform(.82, 1.11, v.shape)
        islands = .49+.23*np.sin(11*sh+v*5)+.17*np.sin(5*sh-v*7)+.14*np.sin(39*sh+v*11.3)
        depth = 1.22+.36*np.sin(64*sh-4.3*v)+.23*np.sin(78*sh+4.1*v)+rng.uniform(-.31, .33, (1, n))
        p = (v-self.P)/(1-self.P)
        fibre = depth*(.53+.76*islands)*grain
        band = np.clip(p+.11*np.sin(27*sh)+.07*np.sin(54*sh), 0, 1)
        inner = np.array(s.of((.047, .051, .009), (.062, .017, .004), (.041, .087, .219), (.08, .032, .007)))
        radial = np.array(s.of((.024, .044, .016), (.048, .016, .005), (.039, .082, .195), (.057, .021, .006)))
        if s.fit:
            inner, radial = np.asarray(s.fit.eyes.core), np.asarray(s.fit.eyes.iris)
        mid = gate(band, .06, .52)[:, :, None]
        pigment = inner*(1.-mid)+radial*mid
        luma = (.48+1.02*np.exp(-((p-.4)/.59)**2))*fibre
        luma *= 1.-.86*gate(band, .72, .98)
        luma *= .814-.26*np.sin(t)
        luma *= 1.-s.of(.21, .23, .34, .21)*gate(np.sin(t)*v, -.16, .46)
        # Vary the ring radii with the individual bundles. No perfectly
        # concentric gradients aside from the pupil at the very centre.
        luma *= 1.+.17*np.sin(32*v+2*np.sin(t*18.))*np.cos(7*t+v*5)
        color = pigment*luma[:, :, None]
        pupil = np.array([.0027, .0014, .0011])
        color = np.where((v < self.P)[:, :, None], pupil, color)
        color = np.where((v > .978)[:, :, None], (.005, .0029, .0022), color)
        self.u = (np.cos(t)*v*self.R).ravel()
        self.v = (np.sin(t)*v*self.R).ravel()
        self.zeta = (.109+.353*(1.-v*v)).ravel()
        ob = self.obj = grid('Iris and pupil', self.coords(0, 0), n, mat, head, closed=True, reverse=True)
        color_data(ob, 'fibres', color.reshape(-1, 3))
        self.reflections = []
        for name, pos, rad, brightness in [
            ('Catch of the high window', (-1.42, .83), s.of(.552, .448, .708, .473),
             s.of(2.61, 3.11, 4.81, 3.03)),
            ('Lower reflection', (2.14, -1.47), .245, 2.1),
            ('Soft key', (-2.38, .87), .23, 2.14)
        ]:
            ob = ellipsoid(name, (0, 0, 0), (.001*rad, .00026*rad, .000778*rad),
                           emitter(name, (1., .948, .884), brightness), head, n=16)
            ob.visible_shadow = False
            ob.visible_diffuse = False
            ob.visible_glossy = False
            self.reflections.append((ob, pos))
        self.aim(0., 0.)

    def coords(self, az, el):
        s = self.s
        self.cx = self.side*32.3+13.32*sin(az)
        self.cz = -.25+12.9*sin(el)
        x = self.cx+cos(az)*self.u
        z = self.cz+cos(el)*self.v
        y = capsule(s, x, z)-self.zeta-.18
        return .001*np.column_stack((x, y, z))

    def aim(self, az, el):
        self.obj.data.vertices.foreach_set('co', np.asarray(self.coords(az, el), np.float32).ravel())
        self.obj.data.update()
        for ob, (u, v) in self.reflections:
            x = self.cx+u-.43*sin(az)
            z = self.cz+v-.93*sin(el)
            y = capsule(self.s, x, z)-.785
            ob.location = (.001*x, .001*y, .001*z)
            ob.rotation_euler.z = az


def ivory(s, head):
    if s.fit:
        from .dental import Bite
        return Bite(s, head)
    if s.index == 9:
        from .dental import seat
        return seat(s, head)
    throat = surface('Oral cavity', (.006, .0014, .002), .82)
    ellipsoid('Oral cavity', (0, -.009, s.seam*.001), (.029, .006, .016), throat, head, n=32)
