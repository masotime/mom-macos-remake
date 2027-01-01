"""Goldwork fitted to the animated neck and clavicles."""
from math import tau

from mathutils.bvhtree import BVHTree
import numpy as np
from scipy.interpolate import CubicSpline
from scipy.ndimage import gaussian_filter1d

from brocade import fabric_mesh, fit
from craft import mesh, surface
from drape import unit


def shoulders(figure):
    v = figure.neutral
    neck = (v[:, 2] > 1.344)&(abs(v[:, 0]) < .172)
    return [f for f in figure.faces if neck[f[0]]]


def skin_at(figure, faces, n):
    pose = figure.poses[n]
    skin = (figure.frames[n]-pose.origin)@pose.spin
    return BVHTree.FromPolygons(skin, faces)


def outward(sn, cs):
    dz = .36+.97*sn**2+.45*(1.-cs)
    return unit(np.stack((sn, -cs, dz), axis=-1))


def clearance(tree, row, directions):
    """Meet the outer surface, including the turn over the shoulders."""
    relief = []
    for centre, normal in zip(row, directions):
        depth = tree.ray_cast(centre+.064*normal, -normal, .13)[3]
        if depth is None:
            raise ValueError('Goldwork misses the neckline')
        relief.append(.064-depth)
    return relief


class BeadedCollar:
    """Close parallel courses around the neck on the posed skin.

    Each design defines the path of the first row, the vertical stride
    between rows and the distance to the centres of the stones.
    """

    def seat(self, tree):
        from scipy.spatial import cKDTree

        def project(row):
            relief = gaussian_filter1d(clearance(tree, row, self.aim), 1.7, mode='wrap')
            return row+self.aim*relief[:, None]

        base, down = project(self.first), self.lower
        rows = []
        for count in self.counts:
            right = unit(np.roll(base, -1, axis=0)-np.roll(base, 1, axis=0))
            probe = project(base+.002*down)-base
            out = unit(np.cross(probe, right))
            down = unit(np.cross(right, out))
            centre = base+self.offset*out
            line = np.concatenate([centre, centre[:1]])
            length = np.r_[0., np.cumsum(np.linalg.norm(np.diff(line, axis=0), axis=1))]
            curve = CubicSpline(length, line, bc_type='periodic')
            rows.append(curve(np.arange(count)*(length[-1]/count)))
            if len(rows) < len(self.counts):
                base = project(base+self.step*down)
        # Neighbouring courses curve at different rates. Bring the
        # stones to the shoulder first, then resolve tight pairs along
        # the skin tangent to keep the spacing through the turn.
        beads = np.concatenate(rows)
        spacing = self.radius*2.+.00037
        for step in range(12):
            if step in (0, 4, 8):
                support = np.array([tree.find_nearest(p)[0] for p in beads])
                normal = unit(beads-support)
                beads = support+(self.offset+.00015)*normal
            pairs = cKDTree(beads).query_pairs(spacing, output_type='ndarray')
            if not len(pairs):
                break
            a, b = pairs.T
            delta = beads[a]-beads[b]
            correction = .51*(spacing*unit(delta)-delta)
            shift = np.zeros_like(beads)
            np.add.at(shift, a, correction)
            np.add.at(shift, b, -correction)
            beads += shift-normal*np.sum(shift*normal, axis=1, keepdims=True)
        # A sideways adjustment can carry a bead over the edge between
        # two triangles at the base of the neck. Check the new surface
        # normal, keeping the stone just clear of the clavicle.
        for p in beads:
            hit, direction, _, _ = tree.find_nearest(p)
            gap = np.dot(p-hit, direction)-self.radius
            if gap < .0001:
                p += np.asarray(direction)*(.0001-gap)
        return beads

    def rows(self, n):
        return np.split(self.frames[n], np.cumsum(self.counts)[:-1])

    def pose(self, n):
        rows = self.rows(n)
        for line, centres in zip(self.cords, rows):
            path = line.data.splines[0].points
            path.foreach_set('co', np.c_[centres, np.ones(len(centres))].astype(np.float32).ravel())
            line.data.update_tag()
        for ob, centre in zip(self.stones, self.frames[n]):
            ob.location = centre


class Necklace:
    links, steps, bevel = 44, 24, 10

    def __init__(self, body, figure, gold):
        self.figure = figure
        self.faces = shoulders(figure)
        a = np.arange(96)*tau/96
        sn, cs = np.sin(a), np.cos(a)
        self.out = outward(sn, cs)
        self.last = np.stack((.058*sn, .004-.066*cs,
                    1.485+.031*(1.-cs)+.014*sn**2), axis=1)
        trace = [self.seat(tree) for tree in self.support()]
        figure.pose(0)
        self.centres, self.normal = np.moveaxis(np.asarray(trace), 1, 0)
        # The wire is closed in both directions on every link. Adjacent
        # links have perpendicular planes, each tipped towards the chest.
        a = np.arange(self.links*self.steps*self.bevel).reshape(self.links, self.steps, self.bevel)
        b = np.roll(a, -1, axis=1)
        faces = np.stack([a, b, np.roll(b, -1, axis=2), np.roll(a, -1, axis=2)], axis=-1)
        self.chain = mesh('Gorget chain', self.points(0), faces.reshape(-1, 4).tolist(), gold, body)

    def support(self):
        """Subdividing the shoulders fills hollows under the fine wire."""
        import bpy
        f = self.figure
        graph = bpy.context.evaluated_depsgraph_get()
        for n, pose in enumerate(f.poses):
            f.pose(n)
            graph.update()
            skin = f.skin.evaluated_get(graph).data
            if n == 0:
                raw = np.empty(3*len(skin.vertices), np.float32)
                raw_faces = np.empty(4*len(skin.polygons), np.int32)
                skin.polygons.foreach_get('vertices', raw_faces)
                quads = raw_faces.reshape(-1, 4)
            skin.vertices.foreach_get('co', raw)
            points = raw.reshape(-1, 3)
            if n == 0:
                x, _, z = ((points-pose.origin)@pose.spin).T
                keep = (abs(x) < .164)&(z > 1.39)
                indices, faces = np.unique(quads[keep[quads[:, 0]]], return_inverse=True)
                faces = faces.reshape(-1, 4).tolist()
            yield BVHTree.FromPolygons((points[indices]-pose.origin)@pose.spin, faces)

    def seat(self, tree):
        # Bridge hollows between the tendons, leaving room for the wire.
        r = clearance(tree, self.last, self.out)
        r = gaussian_filter1d(r, 1.48, mode='wrap')
        path = self.last+self.out*(r[:, None]+.00608)
        # Over the sloping shoulder, radial clearance alone lets the
        # underside sink into the flesh. Correct along the local normal.
        for i, point in enumerate(path):
            at, normal, _, _ = tree.find_nearest(point)
            distance = np.dot(point-np.asarray(at), normal)
            # Also take up slack where the line bridges a tendon.
            path[i] += np.asarray(normal)*(np.clip(distance, .00604, .0062)-distance)
        path = np.vstack((path, path[0]))
        length = np.r_[0., np.linalg.norm(np.diff(path, axis=0), axis=1).cumsum()]
        # Reparametrise after smoothing. The distance on the curve and
        # the length of a straight link differ most at the shoulder.
        line = CubicSpline(length, path, bc_type='periodic')
        t = np.linspace(0., length[-1], self.links*10+1)
        arclength = np.r_[0., np.linalg.norm(np.diff(line(t), axis=0), axis=1).cumsum()]
        pitch = np.arange(self.links)/self.links*arclength[-1]
        centres = line(np.interp(pitch, arclength, t))
        normals = np.array([tree.find_nearest(p)[1] for p in centres])
        return centres, unit(gaussian_filter1d(normals, 1.37, axis=0, mode='wrap'))

    def points(self, n):
        c = self.centres[n]
        axis = unit(np.roll(c, -1, axis=0)-np.roll(c, 1, axis=0))
        # Tip each link halfway off the skin. Using the floor as
        # reference puts every other link on edge at the shoulder.
        up = unit(np.cross(self.normal[n], axis))
        plane = np.cross(axis, up)
        tilt = unit(plane+up*np.where(np.arange(self.links)[:, None]%2, 1., -1.))
        normal = np.cross(axis, tilt)
        t = (np.arange(self.steps)*tau/self.steps)[None, :, None]
        r = (np.arange(self.bevel)*tau/self.bevel)[None, None, :, None]
        x = axis[:, None, :]*np.cos(t)
        y = tilt[:, None, :]*np.sin(t)
        spine = c[:, None, :]+.00798*x+.00507*y
        out = unit(.00507*x+.00798*y)
        wire = np.cos(r)*out[:, :, None, :]+np.sin(r)*normal[:, None, None, :]
        return (spine[:, :, None, :]+wire*.00159).reshape(-1, 3)

    def pose(self, n):
        fit(self.chain, self.points(n))


class Gorget:
    """Sharee's five nested bands rise at the shoulder and close at the nape."""
    bands, sides = 5, 96

    def __init__(self, body, figure, gold):
        self.figure = figure
        self.faces = shoulders(figure)
        # Construct a last for the six turned edges, in the chest frame.
        a = np.arange(self.sides)[None, :]*tau/self.sides
        sn, cs = np.sin(a), np.cos(a)
        u = np.linspace(0., 1., self.bands+1)[:, None]
        x = (.053+.013*(1.-u)**2.8)*sn
        y = -.002-.018*u-(.062-.006*u)*cs
        # Drop the courses under both angles of the jaw. The point of
        # the chin clears the front even when she turns into the bow.
        z = 1.460+.077*u+.020*(1.-cs)+(.011-.002*u)*sn**2
        self.last = np.stack((x, y, z), axis=-1)
        # Start the search outside and above the trapezius. At the
        # shoulder point a horizontal ray would run into the deltoid.
        self.out = unit(np.stack((sn[0], -cs[0], .31+.37*sn[0]**2+.22*(1.-cs[0])), axis=1))
        self.rest = np.array([self.seat(n) for n in range(figure.take.count)])
        goldleaf = surface('Hammered gold', (.807, .339, .042), .336, .783,
                         grain=314, depth=.00051)
        self.rings = []
        for j in range(self.bands):
            ob = fabric_mesh('Collar', self.points(0, j), goldleaf, body, thickness=.00195)
            ob.data.materials.append(gold)
            for p in ob.data.polygons:
                if p.index//self.sides in (1, 2, 3, 10, 11):
                    p.material_index = 1
            self.rings.append(ob)

    def seat(self, n):
        tree = skin_at(self.figure, self.faces, n)
        distance = [clearance(tree, row, self.out) for row in self.last]
        # Blend the two shoulders into continuous courses. Leave room
        # for the return on the wire even at a change of slope.
        r = gaussian_filter1d(distance, 1.69, axis=1, mode='wrap')
        r = gaussian_filter1d(r, .48, axis=0, mode='nearest')
        # Turn the last lip away from the cheek at the top of the stack.
        edge = np.linspace(0., 1., len(r))[:, None, None]
        return self.last+self.out*(r[:, :, None]+.00487+.0015*edge**4)

    def points(self, n, j):
        low, high = self.rest[n, j:j+2]
        t = np.array([0., .022, .067, .105, .142, .238, .381, .5, .633, .786,
                    .869, .925, .97, 1.])[:, None, None]
        lip = np.array([0., .86, 1.64, 1.7, .81, .77, 1.08, 1.18, 1.22, .91,
                      .73, 1.28, .82, .0])[:, None, None]*.001
        return low+t*(high-low)+self.out*lip

    def pose(self, n):
        for j, ob in enumerate(self.rings):
            fit(ob, self.points(n, j))
