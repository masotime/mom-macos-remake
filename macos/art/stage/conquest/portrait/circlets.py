"""Insignia and suspended ornaments. Model in mm in the eye frame."""
from math import tau
import numpy as np
from mathutils import Vector
from scipy.sparse import csr_matrix
from scipy.sparse.csgraph import connected_components

from brocade import fabric_mesh
from craft import (bsdf, cord, ellipsoid, grid, lathe, link, mesh, mix, rgb_ramp,
                   shader_node, subdiv, surface, variation)
from faces import template, vertices_to_scalars
from regalia import spring
from .sitter import g, gate


def rim(head, name, line, r, mat):
    return cord(name, np.asarray(line)*.001, r*.001, mat, head, res=2, sides=2)


def upper_jaw(library):
    """Select the cranium by connected shell and height, without the mandible."""
    v, faces, _ = template(library, 'Skull - Realistic')
    v = v*1000.  # template is shared by every sitter built in this process.
    a, b = zip(*[(x, y) for f in faces for x, y in zip(f, f[1:]+f[:1])])
    graph = csr_matrix((np.ones(len(a)), (a, b)), shape=(len(v), len(v)))
    count, group = connected_components(graph, directed=False)
    # The tips of the two central incisors sit just below the other
    # teeth. Keep the entire upper arch, including the two canines.
    upper = np.array([v[group == i, 2].min() > -71. for i in range(count)])
    if np.count_nonzero(upper & (np.bincount(group) > 1)) != 15:
        raise ValueError("Expected a cranium and fourteen separate upper teeth")
    use = upper[group]
    lookup = np.cumsum(use)-1
    f = [tuple(lookup[list(face)]) for face in faces if use[face[0]]]
    return v[use], f


def carve(points, base, eyes, socket, nose):
    """Deep sockets and worn ridges of the bone piece on Sharee's turban."""
    x, y, z = base.T
    front = gate(y, -34., -61.)
    wing = gate(np.abs(x), 39., 21.)*gate(z, 8., -17.)*front
    points[:, 0] *= 1.+.081*wing
    points[:, 2] += 4.11*gate(z, -52., -13.)*wing
    points[:, 1] -= 2.51*gate(z, 3., 18.)*gate(z, 52., 29.)*front
    points[:, 1] -= 1.61*gate(z, -9., -22.)*wing
    a = np.abs(x)
    outer = gate(y, -18., -61.)
    orbit = g(a, 37., 41.)*g(z, 11., 38.)*outer*gate(a, 7., 19.)
    points[:, 0] += np.sign(x)*orbit*(.23*(a-31.)+1.08)
    points[:, 2] -= .095*(z-8.)*orbit
    points[:, 2] += gate(z, -35., 25.)*g(z, 18., 62.)*4.58*outer
    # Recess the interior and undercut the rim of the socket.
    lid = 23.8+.11*(a-33.)
    arch = g(z, lid, 7.8)*g(a, 29., 23.)*front
    points[:, 1] -= 7.54*arch
    points[:, 2] += 2.76*arch*gate(a, 12., 25.)
    points[:, 1] -= 4.72*g(z, -8.4, 5.69)*g(a, 32., 17.)*outer
    points[:, 1] += 5.61*g(z, -20., 8.7)*g(a, 30., 11.)*outer
    cheek = g(a, 42., 11.)*g(z, -12., 9.)*outer
    points[:, 1] -= 4.18*cheek+2.34*g(a, 14., 6.)*g(z, -24., 21.)*front
    points[:, 0] += 3.43*np.sign(x)*cheek
    # Shallow nicks along the teeth and along the edge of the carving.
    points[:, 2] += gate(z, -52., -65.)*(1.84*np.sin(x*.449)+1.13*np.cos(1.3*y))
    points[:, 1] += 1.02*np.sin(x*.381+z*.173)*np.cos(z*.337+y*.193)*outer
    socket *= gate(y, -72., -43.)
    nose *= gate(y, -78., -54.)
    nose = np.maximum(nose, g(a, .4, 6.83)*gate(z, -3., -16.)*gate(z, -38., -29.)*front)
    nose = np.maximum(nose, g(a, .1, 10.4)*gate(z, 1., -9.)*gate(z, -41., -32.)*outer)
    socket = np.maximum(socket, .47*g(eyes, 1.12, .31)*gate(y, -73., -58.))
    points[:, 2] -= 2.19*gate(z, -22., -38.)*wing
    points[:, 1] += 3.26*g(a, .0, 3.37)*g(z, -14., 10.)*outer
    points[:, 1] -= 1.64*g(a, 9., 4.)*g(z, -11., 18.)*outer
    points[:, 0] += np.sign(x)*1.51*g(a, 9., 5.42)*g(z, -24., 17.)*outer

    relief = np.maximum(.71*g(z, -20., 6.)*g(a, 35., 19.)*outer,
                        .66*g(z, 13., 5.)*g(a, 32., 25.)*outer)
    relief = np.maximum(relief, .35*gate(z, -44., -58.)*outer)
    relief = np.maximum(relief, .43*g(z, 33.-.39*(a-32.), 3.8)*g(a, 30., 28.)*front)
    relief = np.maximum(relief, .82*g(z, -39., 7.)*g(a, 26., 5.68)*outer)
    return socket, nose, relief


def skull(head, library):
    """Bone carving on Sharee's turban."""
    base, f = upper_jaw(library)
    x, y, z = base.T
    eyes = ((abs(x)-33.)/18.9)**2+((z-8.)/17.4)**2
    socket = gate(y, -69., -53.)*gate(eyes, 1.81, .87)
    nose = gate(y, -76., -61.)*gate(abs(x), 16., 9.)*gate(z, 0., -14.)*gate(z, -39., -29.)
    aged = (.529, .293, .14)
    mat = surface('Carved bone', aged, .457, .0, grain=159., depth=.00393)
    scale = (.625, .46, .593)
    origin = (0., -61., 88.4)
    points = base*scale+origin
    points[:, 1] -= np.clip(y-11., 0., 117.)*scale[1]*.62
    socket, nose, relief = carve(points, base, eyes, socket, nose)
    ob = subdiv(mesh('Device', points*.001, f, mat, head), 1)
    vertices_to_scalars(ob, 'Inlay', np.maximum(socket, nose))
    for side in (-1, 1):
        ellipsoid('Socket', (side*.0217, -.0798, .094), (.0137, .0037, .0103),
                  surface("Recess", (.015, .0034, .0014), .856, grain=236., depth=.0034), head)
    channel = shader_node(mat, 'Attribute', attribute_name='Inlay').outputs['Fac']
    bone = rgb_ramp(mat, variation(mat, 161., 4), [
        (.23, tuple(.154*q for q in aged)), (.487, aged), (.817, tuple(q*1.3 for q in aged))])
    vertices_to_scalars(ob, 'Patina', relief)
    patina = shader_node(mat, 'Attribute', attribute_name='Patina').outputs['Fac']
    bone = mix(mat, bone, (.129, .049, .011), patina)
    bsdf(mat, 'Base Color', mix(mat, bone, (.019, .005, .004), channel))


def triangle(parent, c):
    # Small rounded corners on a broad tapered hoop. The cross section
    # widens at the foot but stays thin enough to pass through the ear.
    outer = np.array([[-2., 0.], [2., 0.], [5., -3.], [10., -22.], [20., -67.],
                    [19., -73.], [15., -76.], [-15., -76.], [-19., -73.],
                    [-20., -67.], [-10., -22.], [-5., -3.]])
    anchor = (0., -35.)
    inner = np.array([.611, .719])*(outer-anchor)+anchor
    rows = []
    for u, y in ((0., 1.), (.0, -1.), (.121, -4.6), (.393, -6.1), (.83, -4.9),
                (1., -1.5), (1., 1.71), (.68, 3.7), (.31, 4.2), (.07, 2.), (.0, 1.)):
        v = outer+u*(inner-outer)
        rows.extend((x, y, z) for x, z in v)
    subdiv(grid('Triangular drop', np.array(rows)*.001, len(outer), c.metal, parent, closed=True), 2)
    rim(parent, 'Hammered edge', [(x, -5.41, z) for x, z in .79*outer+.21*inner], .91, c.gimp)


def cascade(parent, c):
    ellipsoid('Pearl', (0., -.002, -.008), (.0066, .0053, .0079), c.gimp, parent, n=24)
    for i in range(-3, 4):
        a = abs(i)
        x = i*.0041
        y = -.0039+.0028*a
        bottom = -.077+a*.00991
        line = [(x*t, y*t, .001+bottom*.77*t) for t in np.linspace(.22, .91, 17)]
        cord('Thread', line, .00072, c.gimp, parent, sides=2)
        for j in range(3):
            z = bottom*(.79-.193*j)
            lathe('Chime', (x*(.91-.11*j), y, z),
                  [(-.013, .0003), (-.009, .002), (.004, .00293), (.007, .00123), (.008, .0001)],
                  c.metal, parent, n=12, flutes=6)
            ellipsoid('Link', (x*(.91-.11*j), y, z+.008), (.00243,)*3, c.gimp, parent, n=10)


def spider(head, look):
    """Kali's repoussé spider. The fillet carries both halves of the body."""
    from regalia import path, tube

    gold = surface('Chased gold', (.988, .568, .107), .259, .815,
                   grain=341., depth=.00013, glow=.075)
    mount = link('Spider', parent=head)
    # Face the little head down, with the large, bright abdomen above it.
    # Both backs sit in the band. Follow the forehead around the part.
    def boss(name, x, z, relief, w, d, h):
        centre = np.array([x, look(x, z)-relief, z])*.001
        ellipsoid(name, centre, np.array([w, d, h])*.001, gold, mount, n=48)

    boss('Abdomen', 0., 35.3, 6.45, 5.07, 4.27, 6.39)
    boss('Thorax', 0., 26.5, 5.95, 3.19, 3.73, 3.17)
    boss('Palps', 0., 23.45, 6.1, 1.27, 1.53, 1.37)

    # Sweep each tapered leg away from the body and turn it back
    # towards the band at the last joint. Keep daylight between pairs.
    legs = (
        [(2.1, 28.), (6.3, 31.1), (9.4, 35.4), (9.6, 39.1), (8.1, 42.5)],
        [(2., 27.7), (6.8, 29.8), (10.7, 31.4), (13.7, 33.2), (15.1, 35.7)],
        [(2., 27.), (7.7, 27.4), (11.9, 27.6), (14.3, 25.8), (15.1, 22.3)],
        [(2.1, 25.8), (6.7, 23.5), (9.4, 20.7), (9., 17.2), (7.6, 14.9)],
    )
    t = np.linspace(0., 1., 41)
    lift = np.interp(t, (0., .48, .86, 1.), (6.4, 7.62, 5.98, 4.89))
    width = (1.03-.46*t+.24*g(t, .52, .1))*np.sqrt(1.-t**12)
    for sign in (-1, 1):
        def cast(name, plan, depth, radius):
            x, z = path(plan, len(t)).T
            x *= sign
            y = np.array([look(i, j) for i, j in zip(x, z)])-depth
            form = tube(np.column_stack([x, y, z]), radius, columns=14)
            grid(name, form.reshape(-1, 3)*.001, 14, gold, mount, closed=True)
        for leg in legs:
            cast('Leg', leg, lift, width)
        cast('Fang', [(1.4, 24.9), (2.5, 23.4), (2.4, 21.5), (1.16, 20.)],
             6.85, .71*width)


def coronet(head, c, look):
    # Run the hammered fillet along the measured forehead below the part.
    a = np.linspace(-1.243, 1.243, 91)
    x = 69.*np.sin(a)
    rows = []
    for h in np.linspace(-1., 1., 11):
        z = 29.45+11.7*np.abs(np.sin(a))**2+h*6.7
        y = np.array([look(i, j) for i, j in zip(x, z)])-3.22-.87*(1.-h*h)
        # Ease the ends out along the temple. An offset along Y alone
        # leaves no room for the inner edge when the brow turns away.
        flare = gate(abs(x), 38., 62.)
        rows.append(np.column_stack((x+1.29*np.sign(x)*flare, y-.63*flare, z)))
    band = c.metal.copy()
    diadem = fabric_mesh('Broad diadem', np.array(rows)*.001, band, head,
                         closed=False, thickness=.0017)
    # A burnished recess under the raised legs keeps the openwork
    # legible where the band catches the same light as the spider.
    vertices_to_scalars(diadem, 'Recess', np.tile(gate(abs(x), 22., 9.), len(rows)))
    shade = shader_node(band, 'Attribute', attribute_name='Recess').outputs['Fac']
    gold = band.node_tree.nodes['Principled BSDF'].inputs['Base Color'].links[0].from_socket
    bsdf(band, 'Base Color', mix(band, gold, (.254, .088, .009), shade))
    for edge in (rows[0], rows[-1]):
        rim(head, 'Reeding', edge, 1.05, c.gimp)
    spider(head, look)


class Earrings:
    def __init__(self, head, take, c):
        self.pairs = []
        for side in (-1, 1):
            at = (side*.075, .067, -.037) if c.index == 2 else (side*.0765, .074, -.039)
            root = link('Piercing', pos=at, parent=head)
            ellipsoid('Stud', (0., -.005, 0.), (.0048, .0068, .0048), c.gimp, root, n=18)
            rim(root, 'Bail', [(0., -3.+6.*np.cos(t), -2.+5.*np.sin(t))
                             for t in np.linspace(0., tau, 36)], 1.02, c.metal)
            drop = link('Earring', parent=root, pos=(0., -.008, -.004))
            (triangle if c.index == 2 else cascade)(drop, c)
            target = []
            for p in take.poses:
                neck, _, body, _ = p.matrices()
                # Keep the lower edge just clear of the neck as the head
                # nods. The thin chains react faster than the solid hoops.
                gravity = np.array([.137*side, -.073, -1.])@body@neck
                target.append(gravity)
            motion = spring(take, target, 164. if c.index == 2 else 226., 14.3)
            if c.index == 2:
                # The inner rim of Sharee's broad hoop meets her cheek
                # as the bow carries it forwards. Limit the inward swing
                # at the tangent of the cheek in the ear frame. Round
                # the stop over the last degree so it comes to rest
                # without snapping or turning the hoop edge-on.
                length = np.linalg.norm(motion, axis=1)
                gap = (side*motion[:, 0]+.41*motion[:, 1])/length+.377
                ease = .018
                lift = np.maximum(-gap, 0.)+np.maximum(ease-abs(gap), 0.)**2/(4.*ease)
                motion[:, 0] += side*length*lift
            self.pairs.append((drop, motion, side))

    def pose(self, n):
        for drop, motion, side in self.pairs:
            # The swing fixes the vertical but leaves a free twist about
            # the ear wire. Keep the broad face of the jewels visible.
            v = Vector(motion[n]).normalized()
            drop.rotation_euler = Vector((0., 0., -1.)).rotation_difference(v).to_euler()
            drop.rotation_euler.rotate_axis('Z', side*.18)
