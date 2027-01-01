"""Seat the throat inside the moving jaw and soften its surface transition."""
import numpy as np
from player import Throat
from wardrobe import THROAT_SWEEP
from .sitter import gate


class JawJoin(Throat):
    def points(self, n):
        points = super().points(n).reshape(24, 64, 3)
        if self.c.index not in (3, 8):
            return points.reshape(-1, 3)
        t = np.linspace(0., 1., 24)[:, None]
        inside = gate(t, .61, 1.)
        side = gate(t, .51, 1.)
        centre = points.mean(axis=1, keepdims=True)
        p = points-centre
        # Blend the very top of the attachment into the space behind the
        # mandible. The lower end remains the same mesh and animation.
        p[:, :, 0] *= 1.-.148*side
        p[:, :, 1] *= 1.-.094*inside
        p[:, :, 2] += inside*.013
        neck = centre+p
        # Turn the top lip of the neck inside the head. Otherwise
        # the back of the neck shows through a slit just below the
        # near earlobe when the face turns down in surrender.
        pose = self.take.poses[n]
        rotation = np.asarray(pose.neck.to_matrix())
        local = (neck-np.asarray(pose.eyes()))@rotation
        inside = gate(t, .827, 1.)[:, :, None]
        root = local[-1]-local[-1].mean(axis=0)
        buried = root*[.746, .712, .274]+[0., .082, -.031]
        neck += (inside*(buried-local))@rotation.T
        return neck.reshape(-1, 3)


class Contact:
    """Continue the skin below the jaw into the posed throat.

    Work in the head frame and use millimetres throughout. The unbroken
    surface reaches the shoulders on exposed necks. Shorter joins under
    collars use a return behind the mandible.
    """

    @staticmethod
    def continuous(s):
        return s.index == 0 or s.index in THROAT_SWEEP

    @staticmethod
    def courses(s):
        _, y, z = s.orig.T
        return -z+.537*(y-90.)

    @staticmethod
    def exterior(s, course, start):
        """Find the connected outer skin below a course, omitting the mouth lining."""
        from scipy.sparse import csr_matrix
        from scipy.sparse.csgraph import connected_components

        quads = np.asarray(s.faces)
        a, b = quads.ravel(), np.roll(quads, -1, axis=1).ravel()
        edges = csr_matrix((np.ones(len(a)), (a, b)), shape=(len(course),)*2)
        candidates = np.flatnonzero(course > start)
        _, groups = connected_components(edges[candidates][:, candidates], directed=False)
        return candidates[groups == np.bincount(groups).argmax()], edges

    def __init__(self, lead, shoulders=None):
        from craft import shader_node, paint, variation, rgb_ramp
        self.lead = lead
        self.blend = shoulders is not None
        # Merlin's robe is closed over the chest. Carry the head mesh
        # directly inside the rolled neckline, in the frame of the chest.
        self.robe = lead.s.index == 0
        if self.robe:
            neck = lead.head.parent
        else:
            self.body = neck = shoulders.skin if self.blend else lead.throat.neck
            self.poly = [list(p.vertices) for p in neck.data.polygons]
            self.coords = np.zeros(len(neck.data.vertices)*3, np.float32)
            self.normal = np.zeros((len(lead.s.p), 3), np.float32)
            self.normal[:, 1] = -1
        self.data = data = lead.face.data
        self.xyz = points = lead.s.p
        x, y, z = points.T
        self.weight = np.zeros(len(x), np.float32)
        data.attributes.new('Jaw return', 'FLOAT', 'POINT')
        if not self.robe:
            data.attributes.new('Contact normal', 'FLOAT_VECTOR', 'POINT')
        if lead.continuous:
            # The neutral head includes continuous skin from chin to
            # sternum. Use its oblique courses under the jaw, even for
            # a sculpt whose rest shape was closed off behind the ear.
            x, y, z = lead.s.orig.T
            course = self.courses(lead.s)
            if self.blend:
                self.support = shoulders.throat
            skin, edges = self.exterior(lead.s, course, 46.)
            self.k = skin[course[skin] < 175.]
            self.join = lead.face.shape_key_add(name='Throat', from_mix=False)
            self.join.value = 1.
            self.course = course[self.k]
            self.phi = np.arctan2(x, .914*(88.+.227*(-z-100.)-y))[self.k]
            near = edges[self.k][:, self.k]
            self.ring = near.multiply(1./np.maximum(1., near.sum(axis=1))).tocsr()
        else:
            # Lo Pan and Tauron have a separate neck inside a high collar.
            # The ear and the sideburn leave part of the nape visible.
            self.opacity = gate(z, -19., -44.)*gate(y, 10., 30.)*gate(y, 158., 133.)*gate(abs(x), 70., 59.)
            self.k = np.flatnonzero(self.opacity)
            # Ease the undercut behind the mandibular angle into the
            # moving neck. Displace laterally so the fold has no shelf.
            self.join = lead.face.shape_key_add(name='Mastoid', from_mix=False)
            self.join.value = 1.
            self.zone = (gate(z, -29., -44.)*gate(y, 22., 47.)*gate(y, 135., 103.)
                       * gate(abs(x), 10., 34.)*gate(abs(x), 70., 62.))
            self.ring = np.flatnonzero(self.zone)
        self.alpha = data.attributes['Jaw return']
        if self.robe:
            self.weight[self.k] = gate(self.course, 57., 113.)
            self.alpha.data.foreach_set('value', self.weight)
        else:
            self.direction = data.attributes['Contact normal']
        m = lead.skin
        color = lead.costume.tone
        rough, grain, depth, bruise = getattr(lead.costume, 'finish', (.547, 176, .00023, .096))
        # Share the coordinate space and variation of the existing neck.
        xyz = shader_node(m, 'TexCoord', object=neck).outputs['Object']
        cloud = variation(m, grain, 5, xyz)
        fleck = variation(m, grain*14, 2, xyz)
        dark = tuple(c*(1-bruise) for c in color)
        light = tuple(c*(1+bruise) for c in color)
        tint = rgb_ramp(m, cloud, [(.25, dark), (.74, light)])
        factor = shader_node(m, 'Attribute', attribute_name='Jaw return').outputs['Fac']
        if self.robe:
            norm = shader_node(m, 'NewGeometry').outputs['Normal']
        else:
            N = shader_node(m, 'Attribute', attribute_name='Contact normal').outputs['Vector']
            xf = shader_node(m, 'VectorTransform', vector_type='NORMAL', convert_from='OBJECT', convert_to='WORLD')
            paint(m, xf.inputs[0], N)
            norm = xf.outputs[0]
        for height, bump_depth in [(cloud, depth), (fleck, .115*depth)]:
            bump = shader_node(m, 'Bump')
            bump.inputs['Strength'].default_value = .4
            bump.inputs['Distance'].default_value = bump_depth
            paint(m, bump.inputs['Height'], height)
            paint(m, bump.inputs['Normal'], norm)
            norm = bump.outputs[0]
        contact = shader_node(m, 'BsdfPrincipled')
        paint(m, contact.inputs['Base Color'], tint)
        paint(m, contact.inputs['Roughness'], rough)
        paint(m, contact.inputs['Normal'], norm)
        mix = shader_node(m, 'MixShader')
        paint(m, mix.inputs[0], factor)
        paint(m, mix.inputs[1], m.node_tree.nodes['Principled BSDF'].outputs[0])
        paint(m, mix.inputs[2], contact.outputs[0])
        paint(m, m.node_tree.nodes['Material Output'].inputs[0], mix.outputs[0])

    def fillet(self, tree):
        v = self.xyz.copy()
        xs = v[self.ring]
        side = np.sign(xs[:, 0])
        bound = []
        for (_, y, z), s in zip(xs, side):
            q = tree.ray_cast((100.*s, y, z), (-s, 0., 0.))[0]
            bound.append(abs(q.x) if q else 0.)
        # Join the two profiles along each transverse section with a
        # quadratic tangent to the surface at either end of the overlap.
        d = abs(xs[:, 0])-bound
        w = 14.
        t = np.clip((w-d)/(2.*w), 0., 1.)
        lift = np.maximum(0., w*t*t-.32)*gate(d, -28., -14.)
        v[self.ring, 0] += self.zone[self.ring]*side*lift
        self.join.data.foreach_set('co', np.asarray(v*.001, np.float32).ravel())

    def underjaw(self, tree, posed, rotation):
        """Follow the axis of the moving neck from under the ear to the chest."""
        c, angle = self.course, self.phi
        sn, cs = np.sin(angle), np.cos(angle)
        # The front passes under the chin, higher at the nape. Leave
        # the lobes and the small pad behind the lower lip free.
        start = 53.+13.*cs
        end = 90.+4.*cs
        t = gate(c, start, end)
        bowed = .5*(rotation[2, 1]+np.hypot(rotation[2, 1], .015))
        give = bowed*.44*gate(cs, .13, 1.)*gate(c, 136., 92.)
        fraction = np.clip(.245+(c-70.)*.0066+.111*cs+give, .12, .73)[:, None]
        top = np.array([0., 72., -28.])
        head = self.lead.head
        base = ([0., .014, 1.463]-np.array(head.location))@rotation*1000./head.scale.x
        centre = top+fraction*(base-top)
        spoke = np.column_stack((sn, -cs, np.zeros_like(cs)))
        spoke += fraction*(spoke@rotation-spoke)
        spoke /= np.linalg.norm(spoke, axis=1)[:, None]
        # Cast against the same shoulder and throat contours used by
        # the clothing. Feather the last few courses into the torso.
        d = np.full(len(c), 48.)
        norm = spoke.copy()
        for i in np.flatnonzero(c > start-5.):
            hit, normal, _, length = tree.ray_cast(centre[i], spoke[i], 136.)
            if hit is not None:
                d[i] = length
                norm[i] = normal
        pad = 3.8-5.7*gate(c, 93., 129.)
        if self.lead.s.index == 2:
            pad = 3.8-7.6*gate(c, 65., 96.)
        d = (d+pad)*(1.-.67*gate(c, 130., 161.))
        tgt = centre+d[:, None]*spoke
        if self.lead.s.index in (1, 5, 9, 10, 11, 13):
            # Keep the front of the throat above and behind the chin
            # point, fading into the base of the neck as the head turns.
            lift = gate(cs, .45, .96)*gate(c, 58., 76.)*gate(c, 111., 74.)
            height = {1: 9.3, 5: 9.4, 9: 13.9, 10: 9.75}.get(self.lead.s.index, 12.8)
            if self.lead.s.index == 13:
                # Keep the central lift. Ease off towards the angle so
                # the skin can compress on one side in the low bow.
                height = 7.3+5.5*gate(cs, .83, .98)
            tgt[:, 2] += height*lift
            tgt[:, 1] += 4.3*lift
        v = posed+t[:, None]*(tgt-posed)
        relax = (.68*gate(c, start-3., start+9.)*gate(c, 137., 101.))[:, None]
        for _ in range(32):
            v += relax*(self.ring@v-v)
        for _ in range(3):
            norm = .37*norm+.63*(self.ring@norm)
        self.normal[self.k] = norm
        if self.blend and self.lead.s.index in (11, 13):
            self.neckline(v, rotation)
        self.weight[self.k] = gate(c, start+3., 97.)
        return v

    def neckline(self, points, rotation):
        """Blend the lighting at the exposed join above the bodice.

        The fitting surface continues up inside the jaw. At the base use
        the moving shoulder itself, with its smooth vertex normals. Flat
        polygon normals leave a visible line in light across the neck.
        """
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree
        from mathutils.geometry import barycentric_transform

        mesh = self.body.data
        head = self.lead.head
        chest = head.parent
        spin = np.asarray(chest.rotation_euler.to_matrix())
        mesh.vertices.foreach_get('co', self.coords)
        v = (self.coords.reshape(-1, 3)-np.asarray(chest.location))@spin
        v = (v-np.asarray(head.location))@rotation*1000./head.scale.x
        mesh.vertices.foreach_get('normal', self.coords)
        normals = self.coords.reshape(-1, 3)@spin@rotation
        tris = np.empty(3*len(mesh.loop_triangles), np.int32)
        mesh.loop_triangles.foreach_get('vertices', tris)
        tris = tris.reshape(-1, 3)
        tris = tris[self.support[0][tris].any(axis=1)]
        tree = BVHTree.FromPolygons(v, tris, all_triangles=True)
        use = np.flatnonzero(self.course > 93.)
        gap = np.empty(len(use))
        shade = np.empty((len(use), 3))
        for j, point in enumerate(points[use]):
            hit, _, k, gap[j] = tree.find_nearest(point)
            a, b, c = tris[k]
            shade[j] = barycentric_transform(hit, Vector(v[a]), Vector(v[b]), Vector(v[c]),
                                             Vector(normals[a]), Vector(normals[b]), Vector(normals[c]))
        weight = (gate(self.course[use], 93., 108.)*gate(gap, 9., 3.))[:, None]
        ids = self.k[use]
        self.normal[ids] += weight*(shade-self.normal[ids])

    def cowl(self, posed, rotation):
        """Carry Merlin's own nape through the round opening in his coat."""
        c, angle = self.course, self.phi
        sn, cs = np.sin(angle), np.cos(angle)
        join = gate(c, 59.+10.*cs, 102.+3.*cs)
        # The sloping top follows the skull, the foot stays below the
        # coat in chest coordinates as the head turns and bows.
        crest = np.column_stack((56.*sn, 84.-62.*cs, -81.-38.*cs))
        collar = np.column_stack((.074*sn, .011-.066*cs, np.full_like(c, 1.499)))
        head = self.lead.head
        foot = (collar-np.asarray(head.location))@rotation*1000./head.scale.x
        run = ((c-74.)/73.)[:, None]
        target = crest+run*(foot-crest)
        v = posed+join[:, None]*(target-posed)
        relax = (.6*gate(c, 52.+12.*cs, 73.+6.*cs)*gate(c, 142., 118.))[:, None]
        for _ in range(16):
            v += relax*(self.ring@v-v)
        return v

    def contour(self, n, R):
        from mathutils.bvhtree import BVHTree
        mesh = self.body.data
        mesh.vertices.foreach_get('co', self.coords)
        head = self.lead.head
        v = self.coords.reshape(-1, 3)
        if self.blend:
            use, guide = self.support
            v[use] = guide[n, :, :]
            # Figure vertices are in the root frame. Transform through
            # the spine into the chest frame shared by head and throat.
            chest = head.parent
            v = (v-np.asarray(chest.location))@np.asarray(chest.rotation_euler.to_matrix())
        p = (v-np.array(head.location))@R*1000./head.scale.x
        return BVHTree.FromPolygons(p, self.poly)

    def match(self, n):
        # Local orientations avoid a dependency on the world transform
        # while the actor and the camera are still being posed.
        R = np.asarray(self.lead.head.rotation_euler.to_matrix())
        tree = None if self.robe else self.contour(n, R)
        if self.lead.continuous:
            q = self.xyz[self.k]
            for name, value in self.lead.muscles.items():
                if value.value:
                    q += value.value*self.lead.s.keys[name][self.k]
            moved = self.cowl(q, R) if self.robe else self.underjaw(tree, q, R)
            points = self.xyz.copy()
            points[self.k] += moved-q
            self.join.data.foreach_set('co', np.asarray(points*.001, np.float32).ravel())
        else:
            self.fillet(tree)
            q = self.xyz[self.k]
            ns = []
            ds = []
            for point in q:
                at, N, _, dist = tree.find_nearest(point)
                ns.append(tuple(N))
                ds.append((point-np.asarray(at))@np.asarray(N))
            self.normal[self.k] = np.array(ns)
            self.weight[self.k] = gate(np.array(ds), 18., 3.9)*self.opacity[self.k]
        if not self.robe:
            self.alpha.data.foreach_set('value', self.weight)
            self.direction.data.foreach_set('vector', self.normal.ravel())
        self.data.update()
