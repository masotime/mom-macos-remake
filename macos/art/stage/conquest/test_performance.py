"""Numerical checks for the common wizard rig. See README for the CC0 mesh."""
import argparse
import os
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[3]/"opening/cinema"))


class Delivery(unittest.TestCase):
    """Check the same garment classification as the cast viewers, without Blender."""

    def test_portraits(self):
        import struct
        from portrait.sittings import FITS
        from review import CAST, painting

        portraits = [painting(wizard) for wizard in range(len(CAST))]
        self.assertEqual(len(set(portraits)), len(CAST))
        for i, path in enumerate(portraits):
            with self.subTest(painting=path.name), path.open('rb') as f:
                self.assertEqual(f.read(8), b'\x89PNG\r\n\x1a\n')
                f.seek(16)
                width, height = struct.unpack('>II', f.read(8))
                self.assertGreaterEqual(min(width, height), 1024)
                if i in FITS:
                    # UV landmarks are on the full canvas. Cropping to a
                    # square in the source file misregisters Jafar's face.
                    canvas = FITS[i].canvas
                    self.assertEqual((width, height), canvas.size)
                    for x, y in (*canvas.eyes, *canvas.nose, *canvas.lips, canvas.chin):
                        self.assertTrue(0 < x < width and 0 < y < height)

    def test_close_ups(self):
        from review import CLOSE_UPS, ROLES, close_ups

        seen = set()
        for role, _, poses in ROLES:
            frames = [frame for _, frame in poses]
            self.assertEqual(frames, sorted(set(frames)), role)
            for key, frame in close_ups(role):
                self.assertNotIn(key, seen)
                self.assertIn(frame, frames, role)
                seen.add(key)
        self.assertEqual(seen, {role for role, _, _ in ROLES} | {'recoil'})
        self.assertEqual(seen, set(CLOSE_UPS))

    def test_full_body_costumes(self):
        from review import CAST, REELS, ROLES, STANDING, read_reel

        # All six moving-arm shots, including both branches of the siege,
        # must follow the same costume. Both close-ups end above the elbows.
        full_body = {'study', 'summon', 'cast', 'defend', 'surrender', 'vortex'}
        self.assertEqual({role for role, _, _ in ROLES}, full_body | {'vision', 'reply'})
        for wizard, dress in enumerate(CAST):
            for role, _, poses in ROLES:
                with self.subTest(wizard=dress.name, role=role):
                    _, one_piece = read_reel(REELS, wizard, role, poses)
                    self.assertEqual(one_piece, role in full_body and wizard not in STANDING)


class Tailoring(unittest.TestCase):
    """The contact checks must reject bad poses even without the external solver."""
    @classmethod
    def setUpClass(cls):
        try:
            import bpy  # noqa: F401  Registers mathutils.
        except ModuleNotFoundError:
            raise unittest.SkipTest('requires headless Blender')

    def test_anchors_and_floor(self):
        import numpy as np
        from tailoring import check

        points = np.array([[[0., 0., .6], [.1, 0., .11]],
                           [[.1, 0., .8], [.2, 0., .09]]])
        pattern = dict(pins=[0], seam=points[:, :1].copy())
        check(points, pattern)
        points[1, 1, 2] = -.001
        with self.assertRaisesRegex(ValueError, 'floor'):
            check(points, pattern)
        points[1, 1, 2] = .09
        points[1, 0, 2] += .01
        with self.assertRaisesRegex(ValueError, 'moving seam'):
            check(points, pattern)

    def test_contact(self):
        import numpy as np
        from contact import Contact
        from tailoring import DRESS

        # Two adjacent triangles make a horizontal square. Slide another
        # piece of cloth, then a solid obstacle, across the square.
        panel = np.array([[0., 0., .2], [0., 1., .2], [1., 1., .2], [1., 0., .2]])
        cross = np.array([[.25, .2, .4], [.25, .8, .1], [.25, .3, .05]])
        away = cross + [2., 0., 0.]
        config = dict(faces=np.array([[0, 1, 2], [0, 2, 3], [4, 5, 6]]),
                      body_faces=np.array([[0, 1, 2]]),
                      body=np.array([away]*(DRESS+1)+[cross]))
        inspector = Contact(config)
        clear = np.vstack((panel, away+[1., 0., 0.]))
        self.assertIsNone(inspector.intersection(clear, 0))
        self.assertIn('body', inspector.intersection(clear, 1))
        self.assertIn('cloth faces', inspector.intersection(np.vstack((panel, cross)), 0))

    def test_merlin_cuff(self):
        """The raised sleeve opens from the tip to the elbow in all three views."""
        import numpy as np
        from blocking import Take
        from tailoring import read
        for role, yaw in (('study', .583), ('summon', .624), ('vortex', .53)):
            take = Take(role, 0)
            sleeve = read(take)[1][take.start:]
            lip = sleeve[:, -1]
            length = np.linalg.norm(lip-np.roll(lip, 1, axis=1), axis=-1).sum(axis=1)
            self.assertGreater(length.min(), 1.43, role)
            self.assertLess(length.max(), 1.60, role)
            # Once the wrist is above the shoulder, the width a handspan
            # up from the tip should include the spread under the elbow.
            # A full-size cuff can still collapse into a narrow strip.
            high = np.flatnonzero(lip[:, 0, 2] > sleeve[:, 0, 0, 2])
            self.assertGreater(len(high), 90, role)
            across = sleeve[high, :, :, :2] @ [np.cos(yaw), -np.sin(yaw)]
            above = sleeve[high, :, :, 2]-lip[high, :, 2].min(axis=1)[:, None, None]
            for n, x, z in zip(high, across, above):
                self.assertGreater(np.ptp(x[z < .20]), .21, (role, n))
                self.assertGreater(np.ptp(x[z < .25]), .24, (role, n))

    def test_wrist_to_wrist(self):
        """One orientable surface, four finished edges, no open armhole."""
        from collections import Counter, defaultdict
        from surcoat import TRIM_FACES, NECK, WIDTH
        from tailoring import RING
        edges = Counter()
        connected = defaultdict(set)
        for a,b,c in TRIM_FACES.tolist():
            for x,y in ((a,b),(b,c),(c,a)):
                edges[x,y] += 1
                connected[x].add(y)
                connected[y].add(x)
        self.assertEqual(max(edges.values()),1)
        seen, stack = set(), [0]
        while stack:
            i = stack.pop()
            if i not in seen:
                seen.add(i)
                stack.extend(connected[i])
        self.assertEqual(seen,set(connected))
        free = {a:b for a,b in edges if (b,a) not in edges}
        self.assertEqual(len(free),sum((b,a) not in edges for a,b in edges))
        cuffs = []
        while free:
            start = i = next(iter(free))
            count = 0
            while True:
                count += 1
                i = free.pop(i)
                if i==start:
                    break
            cuffs.append(count)
        self.assertCountEqual(cuffs,[RING,RING,2*WIDTH,len(NECK)])

    def test_joined_roundtrip(self):
        import numpy as np
        from tempfile import TemporaryDirectory
        from types import SimpleNamespace
        from tailoring import path_for,read,write,SCALE,sleeves
        from surcoat import COUNT
        take = SimpleNamespace(index=3,role='study',count=7)
        points = np.zeros((take.count,COUNT,3))
        points[...,2] = 1.4
        points[...,1] = np.linspace(-.22,.17,COUNT)
        points[:,3,2] += np.arange(take.count)*.00012
        with TemporaryDirectory() as tmp:
            folder = Path(tmp)
            write(path_for(take,folder),points[None])
            full = read(take,folder,full=True)
            np.testing.assert_allclose(full,points,rtol=0.,atol=.5/SCALE)
            np.testing.assert_array_equal(read(take,folder),sleeves(full))

    def test_motion_roundtrip(self):
        import numpy as np
        from tempfile import TemporaryDirectory
        from types import SimpleNamespace
        from tailoring import path_for, read, write, RING, ROWS, SCALE

        take = SimpleNamespace(index=3, role='study', count=206)
        with TemporaryDirectory() as tmp:
            folder = Path(tmp)
            path = path_for(take, folder)
            points = np.zeros((2, take.count, ROWS, RING, 3))
            points[..., 2] = 1.
            points[:, :, :, :, 1] = np.linspace(-.8, .8, take.count)[None, :, None, None]
            points[1, :, :, :, 0] = -.34
            write(path, points)
            # Second differences must not accumulate rounding error.
            np.testing.assert_allclose(read(take, folder), points, rtol=0., atol=.5/SCALE)
            take.count += 1
            with self.assertRaisesRegex(ValueError, 'Incompatible'):
                read(take, folder)
            points[0, 0, 1, 1, 0] = 6.
            with self.assertRaisesRegex(ValueError, 'volume'):
                write(path, points)


@unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'requires Blender and CC0 mesh bundle')
class Performance(unittest.TestCase):
    def setUp(self):
        import bpy  # noqa: F401  Registers mathutils for the pose library.
        self.library = Path(os.environ['MOM_CINEMA_BASE'])

    def test_clear_profiles(self):
        """Check that inspection moves the occluder and leaves the posed face intact."""
        import bpy
        import numpy as np
        from blocking import LOOK
        from profiles import HELD, hold_back

        def face(actor):
            bpy.context.view_layer.update()
            rig = actor.player.face.evaluated_get(bpy.context.evaluated_depsgraph_get())
            points = np.empty(3*len(rig.data.vertices), np.float32)
            rig.data.vertices.foreach_get('co', points)
            return np.r_[np.array(rig.matrix_world).ravel(), points]

        def costume(actor, index):
            if index in (0, 9):
                groom, _ = actor.player.hair.bundles[0]
                points = np.empty(3*len(groom.curves.position_data), np.float32)
                groom.curves.position_data.foreach_get('vector', points)
                return points
            name = 'Split hide' if index == 1 else 'Ear post'
            return np.array([np.array(o.matrix_world) for o in actor.head.children_recursive
                             if o.name.startswith(name)])

        for i in HELD:
            with self.subTest(wizard=i):
                actor = self.stage('vision', i)
                actor.pose(LOOK)
                before = face(actor)
                layers = costume(actor, i)
                hold_back(actor, i, LOOK)
                np.testing.assert_array_equal(face(actor), before)
                self.assertGreater(np.abs(costume(actor, i)-layers).max(), .02)

    def test_profile_heights(self):
        """Check the bare sculpt against each full set of canvas landmarks."""
        from math import radians
        from mathutils import Matrix
        import numpy as np
        from portrait.actor import sculpt
        from portrait.sitter import UIN, LIN
        from portrait.sittings import FITS

        for i, fit in FITS.items():
            # Place the head at the painted angle before comparing heights.
            # Use the actual lip loops and nose tip. A texture can follow a
            # badly placed feature and hide the error until the head turns.
            p = sculpt(i, self.library).p
            x, y, _ = p.T
            jaw = p[(y < 12.) & (abs(x) < 15.)]
            nose = p[np.argmin(y)]
            mouth = p[[UIN[0], LIN[0]]].mean(axis=0)
            chin = jaw[np.argmin(jaw[:, 2])]
            eyes = [(-32.3, -13.4, 0.), (32.3, -13.4, 0.)]
            turn = Matrix.Rotation(radians(fit.yaw), 3, 'Z')
            tilt = Matrix.Rotation(-radians(fit.pitch), 3, 'X')
            view = np.asarray([*eyes, nose, mouth, chin]) @ np.asarray(turn @ tilt).T
            canvas = fit.canvas
            marks = np.asarray([*canvas.eyes, canvas.nose[1], canvas.lips[1], canvas.chin])

            def heights(points):
                # Express both projections in the model's 64.6 mm eye scale.
                scale = 64.6/(points[1, 0]-points[0, 0])
                return (points[2:, 1]-points[:2, 1].mean())*scale

            delta = heights(view[:, [0, 2]]*[1., -1.])-heights(marks)
            # The mouth seam is precise. Allow more leeway for the shaded
            # tip of a painted nose and the chin under a beard.
            for feature, distance, tolerance in zip(('nose', 'mouth', 'chin'), delta, (4., 2., 5.)):
                with self.subTest(wizard=i, feature=feature):
                    self.assertLess(abs(distance), tolerance)

    def test_horus_jaw(self):
        """Measure the jaw at the lips, below the angle and above the chin."""
        import numpy as np
        from portrait.actor import sculpt

        face = sculpt(10, self.library)
        eyes = np.asarray(face.fit.canvas.eyes)
        scale = 64.6/(eyes[1, 0]-eyes[0, 0])
        # Horus looks straight ahead. Intersect the subdivided surface
        # with three horizontal lines on the painting, using its eye
        # spacing as the scale. Stop in front of the nape and ear lobes.
        quads = np.asarray(face.faces)
        a = face.p[quads.ravel()]
        b = face.p[np.roll(quads, -1, axis=1).ravel()]
        for row, left, right in [(615, 426, 783), (675, 473, 734), (700, 501, 702)]:
            z = (eyes[:, 1].mean()-row)*scale
            hit = (a[:, 2]<z) != (b[:, 2]<z)
            start = a[hit]
            delta = b[hit]-start
            line = start + delta*((z-start[:, 2])/delta[:, 2])[:, None]
            width = np.ptp(line[line[:, 1]<54., 0])
            with self.subTest(row=row):
                self.assertAlmostEqual(width, (right-left)*scale, delta=8.)

    def test_coronet(self):
        """Check the gold spider's eight legs and the band beneath the fringe."""
        from blocking import LOOK
        actor = self.stage('vision', 13)
        actor.pose(LOOK)
        spider, = [p for p in actor.head.children if p.name.startswith('Spider')]
        band, = [p for p in actor.head.children if p.name.startswith('Broad diadem')]
        thorax, = [p for p in spider.children if p.name.startswith('Thorax')]
        legs = [p for p in spider.children if p.name.startswith('Leg')]
        self.assertEqual(len(legs), 8)
        core = self.surface_tree(thorax)[0]
        fillet = self.surface_tree(band)[0]
        self.assertTrue(core.overlap(fillet))
        for part in legs:
            self.assertTrue(core.overlap(self.surface_tree(part)[0]))
        for n in (0, LOOK, actor.take.count-1):
            actor.pose(n)
            face = self.surface_tree(actor.player.face)[0]
            for part in (band, *spider.children):
                self.assertFalse(face.overlap(self.surface_tree(part)[0]), (n, part.name))

    def test_tauron(self):
        """Keep the low sweep, upright cheeks and clearance for the eyelids."""
        import bpy
        import numpy as np
        from portrait.clearance import surface

        actor = self.stage('vision', 8)
        player = actor.player
        x, y, z = player.s.p.T
        # Measure the beard's supporting planes in the eye frame.
        # Stay forward of the ear and exclude the stock at the nape.
        for height, span in ((0., 133.), (-30., 121.), (-60., 115.), (-72., 110.)):
            here = (abs(z-height) < 1.1) & (y < 43.)
            self.assertAlmostEqual(np.ptp(x[here]), span, delta=4.)
        self.assertLess(z.max(), 95.)
        self.assertLess(z[(abs(x) < 15.) & (y < 12.)].min(), -103.)

        # A taper that reaches the outer canthus exposes the recessed
        # side of the globe even under the closed lid.
        player.expression(blink=1.)
        graph = bpy.context.evaluated_depsgraph_get()
        head = actor.head
        tree = surface(player.face, head, graph)[0]
        eyes = [o for o in head.children if o.name.startswith('Sclera')]
        self.assertEqual(len(eyes), 2)
        for eye in eyes:
            frame = head.matrix_world.inverted() @ eye.matrix_world
            for point in eye.data.vertices:
                p = (frame @ point.co) * 1000.
                if abs(p.x) > player.s.hi-6.:
                    self.assertIsNotNone(tree.ray_cast(p, (0., -1., 0.))[0])

    def test_chin_return(self):
        """The jaw rises into the throat in profile and in the Discovery close-up."""
        import bpy
        import numpy as np
        from review import CLOSE_UPS

        for i in (1, 5, 9, 10, 11, 13):
            for role in ('vision', 'study'):
                with self.subTest(wizard=i, role=role):
                    actor = self.stage(role, i)
                    actor.pose(CLOSE_UPS[role])
                    face = actor.player.face.evaluated_get(bpy.context.evaluated_depsgraph_get())
                    points = np.empty((len(face.data.vertices), 3), np.float32)
                    face.data.vertices.foreach_get('co', points.ravel())
                    # Measure the subdivided surface in the moving eye frame.
                    frame = np.asarray(actor.head.matrix_world.inverted() @ face.matrix_world)
                    x, y, z = (points @ frame[:3, :3].T + frame[:3, 3]).T * 1000.
                    chin = (abs(x) < 14.) & (y > -24.) & (y < 14.)
                    low = z[chin].min()
                    self.assertTrue(-18. < y[chin][z[chin].argmin()] < -7.)
                    arc = [z[chin & (abs(y-slice_y) < 1.)].min() for slice_y in (0., 6., 11.)]
                    self.assertTrue(low < arc[0] < arc[1] < arc[2])
                    self.assertGreater(arc[2]-low, 3.5)
                    if i in (11, 13):
                        self.check_neck_shading(actor, face)

    def check_neck_shading(self, actor, face):
        """A light moving past the jaw should see one surface across the join."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree

        skin = actor.figure.skin
        tree = BVHTree.FromObject(skin, bpy.context.evaluated_depsgraph_get())
        local = skin.matrix_world.inverted() @ face.matrix_world
        direction = local.to_3x3()
        blend = face.data.attributes['Jaw return'].data
        shade = face.data.attributes['Contact normal'].data
        angles = []
        # Compare the interpolated face normals to the independently
        # subdivided shoulders within half a millimetre of the front seam.
        for v in face.data.vertices:
            if not (-.173 < v.co.z < -.107 and v.co.y < .086 and blend[v.index].value > .999):
                continue
            _, normal, _, _ = tree.find_nearest(local @ v.co, .0005)
            if normal is not None:
                angles.append(normal.angle(direction @ shade[v.index].vector))
        self.assertGreater(len(angles), 60)
        self.assertLess(np.percentile(angles, 95), np.radians(7.))

    def test_lip_clearance(self):
        """The face must clear the teeth from repose to full recoil."""
        from portrait import clearance
        from portrait.sittings import FITS

        for i in (0, 1, 9, 12, *FITS):
            player = self.stage('defend', i).player
            for inhale, frown in [(0., 0.), (.022, .12), (.18, .65), (.36, .17),
                                   (.925, .86), (1., 1.)]:
                with self.subTest(wizard=i, inhale=inhale, frown=frown):
                    player.expression(inhale=inhale, frown=frown)
                    self.assertAlmostEqual(player.muscles['corners'].value, inhale*.52, places=6)
                    self.assertEqual(clearance.mouth(player.head, player.face), [])

    def test_replies(self):
        """The text box can change on any tick, including during a vowel."""
        import numpy as np
        from blocking import BREATH, LOOK
        from portrait import clearance
        from portrait.sitter import LIN, UIN
        from wardrobe import CAST
        from render import COUNTS

        def lip_travel(s, loop):
            ids = s.both(loop)
            ids = ids[s.p[ids, 0].argsort()]
            dz = s.keys['open'][ids, 2]+s.keys['corners'][ids, 2]
            return np.interp(np.array([-.68, 0., .68])*s.width, s.p[ids, 0], dz)

        self.assertEqual(COUNTS['reply'], BREATH)
        for i in range(len(CAST)):
            actor = self.stage('reply', i)
            speech = actor.reply.keys
            if i == 8:
                self.check_stock(actor)
            if i in (11, 13):
                self.check_curls(actor)
            if i == 9:
                self.check_forelocks(actor)
            if i == 12:
                actor.pose(0)
                self.check_pectoral(actor)
            self.assertEqual(len(speech), BREATH)
            self.assertEqual(len(actor.take.poses), LOOK+BREATH)
            self.assertTrue(np.isfinite(speech).all())
            self.assertTrue((speech >= 0).all() and (speech < 1).all())
            np.testing.assert_allclose(speech[[0, -1]], 0., atol=1.e-6)
            player = actor.player
            tongue = {}
            # Check the rest poses and the widest, roundest and most
            # open vowels of the individual line on the actual rig.
            for n in sorted({0, BREATH-1, *speech.argmax(axis=0)}):
                with self.subTest(wizard=i, exposure=n):
                    actor.pose(n)
                    if i in (1, 5, 9, 10, 11, 13):
                        self.check_skin_return(actor, LOOK+n)
                    if i == 6:
                        opening = player.creature.eyes[0].scale.z
                    elif i == 7:
                        opening = player.creature.hinge.rotation_euler.x
                    else:
                        opening = player.muscles['open'].value
                        if player.bite:
                            tongue[n] = player.bite.tongue.location.copy()
                        self.assertAlmostEqual(player.muscles['corners'].value, speech[n, 0], places=6)
                        if n == speech[:, 0].argmax():
                            # The jaw still opens fully at the centre, but
                            # the two margins approach each other at the sides.
                            s = player.s
                            left, centre, right = lip_travel(s, UIN)-lip_travel(s, LIN)
                            if player.continuous:
                                self.check_skin_return(actor, n+LOOK)
                            if i in (2, 4):
                                self.check_neckwear(actor, n+LOOK)
                            self.assertGreater(centre, 15.)  # mm per unit of jaw movement
                            self.assertGreater(min(left, right), 0.)
                            self.assertLess(max(left, right), .6*centre)
                        self.assertEqual(clearance.mouth(player.head, player.face), [])
                    if not n:
                        idle = opening
                    elif n == speech[:, 0].argmax():
                        self.assertGreater(opening, idle+.1)
                    elif n == BREATH-1:
                        self.assertAlmostEqual(opening, idle, delta=.01)
            if tongue:
                # Compare local coordinates under the moving jaw. The tip
                # rises into view on an open vowel and retracts for an O.
                opened, rounded, spread = speech[:, :3].argmax(axis=0)
                self.assertGreater(tongue[opened].z, tongue[0].z+.002)
                self.assertGreater(tongue[rounded].y, tongue[spread].y+.0005)
                np.testing.assert_allclose(tongue[0], tongue[BREATH-1], atol=.0002)

    def test_head_accents(self):
        """Different small turns for each line, with a quiet start and finish."""
        import numpy as np
        from blocking import BUILD, BREATH, FPS, LOOK, Take
        from portrait.reply import Reply

        tracks = []
        for i in range(len(BUILD)):
            take = Take('vision', i)
            Reply(take)
            moments = take.poses[LOOK:]
            self.assertEqual(len(moments), BREATH)
            neck = np.degrees([tuple(p.neck) for p in moments])
            turn = neck-neck[0]
            self.assertLess(np.abs(turn).max(), .6, i)
            self.assertGreater(np.abs(turn).max(), .15, i)
            np.testing.assert_allclose(turn[[0, 1, -2, -1]], 0., atol=1.e-5)
            self.assertLess(np.abs(np.diff(turn, axis=0)).max(), .075, i)
            self.assertLess(np.ptp([p.hip.z for p in moments]), .0006, i)
            blink = np.asarray([p.blink for p in moments])
            self.assertGreater(blink.max(), .9, i)
            self.assertLess(blink[[0, -1]].max(), .001, i)
            for j, track in enumerate(tracks):
                self.assertGreater(np.linalg.norm(track-turn, axis=1).max(), .1, (i, j))
            tracks.append(turn)
            for n in range(BREATH):
                p = take.place((LOOK+n)/FPS)
                np.testing.assert_allclose(p.neck[:], moments[n].neck[:], atol=1.e-6)

    def test_audience_eyes(self):
        """Sharee holds eye contact through the greeting and closing blink."""
        import bpy
        import numpy as np
        from math import atan2, hypot
        from blocking import BREATH

        actor = self.stage('reply', 2)
        bpy.context.view_layer.update()
        front = bpy.context.scene.camera.matrix_world.to_3x3().col[2]
        for n in range(BREATH):
            actor.pose(n)
            v = actor.head.matrix_world.to_quaternion().inverted()@front
            for eye in actor.player.eyes:
                yaw = np.arcsin((eye.cx-eye.side*32.3)/13.32)
                pitch = np.arcsin((eye.cz+.25)/12.9)
                self.assertAlmostEqual(yaw, atan2(v.x, -v.y), delta=.02)
                self.assertAlmostEqual(pitch, atan2(v.z, hypot(v.x, v.y)), delta=.04)

    def test_reach(self):
        import numpy as np
        from blocking import BUILD, FPS, LENGTH, Take

        for role, count in LENGTH.items():
            for wizard in range(len(BUILD)):
                take = Take(role, wizard)
                self.assertEqual(len(take.poses), take.start + count)
                for side in (-1, 1):
                    previous = None
                    for n, pose in enumerate(take.poses):
                        h, e, w, turn, curl = take.arm(side, n/FPS)
                        self.assertAlmostEqual(np.linalg.norm(h-e), .342, places=6)
                        self.assertAlmostEqual(np.linalg.norm(e-w), .306, places=6)
                        self.assertTrue(np.isfinite(turn).all())
                        self.assertTrue(0. <= curl <= 1.)
                        # A pole flipping sides can preserve both lengths.
                        # Check the elbow in world space including the bow.
                        arm = np.array([h, e, w]) @ np.asarray(pose.spine.to_matrix()).T + pose.chest()
                        where = (role, wizard, side, n)
                        self.assertGreater(arm[:, 2].min(), .306, where)
                        self.assertGreater(np.linalg.norm(w - pose.eyes()), .153, where)
                        if role in ('defend','surrender','cast'):
                            # Resting fingers should relax with the forearm.
                            # A credible elbow can still leave a wrist folded
                            # backwards through the silk during a surrender.
                            fingers = -np.array(take.wrist(side, turn).to_matrix())[:, 2]
                            cosine = np.dot(fingers, (w-e)/np.linalg.norm(w-e))
                            self.assertGreater(cosine, np.cos(np.deg2rad(72.)), where)
                        if previous is not None:
                            step = np.linalg.norm(arm - previous, axis=1)
                            self.assertLess(step.max(), .306/3, where)
                        previous = arm

    def stage(self, role, wizard=0):
        from performance3d import Actor, view
        from shoot import setup

        scene = setup(argparse.Namespace(device='CPU', samples=1, width=832, preview=True))
        scene.render.resolution_y = {'cast': 1014, 'defend': 1123, 'surrender': 1123, 'study': 832, 'vortex': 832,
                                     'vision': 832, 'reply': 832, 'summon': 832}[role]
        actor = Actor(role, wizard, self.library)
        self.assertEqual(scene.frame_current, 1)
        view(role, wizard)
        return actor

    def check_guides(self, actor):
        import numpy as np
        self.assertEqual(len(actor.hair.bundles), 4 if actor.take.index==3 else 2)
        for ob, positions in actor.hair.bundles:
            np.testing.assert_array_equal(positions[:, :, :4]-ob.rest[None, :, :4], 0.)
            delta = np.linalg.norm(np.diff(positions, axis=2), axis=3)
            length = np.linalg.norm(np.diff(ob.rest, axis=1), axis=2)
            self.assertLess(np.abs(delta-length).max(), 1.e-6)
            self.assertGreater(np.abs(positions[:, :, -1]-positions[0, :, -1]).max(), .01)
            self.assertLess(np.abs(np.diff(positions, axis=0)).max(), .093)
        if actor.skirt:
            import tailoring
            skirt = actor.skirt
            config = tailoring.pattern(actor.take,skirt.frames,tailoring.SIDES,joined=skirt.joined)
            frames = skirt.coat.frames if skirt.joined else skirt.sleeves.swapaxes(0,1)
            tailoring.check(frames,config)
        if actor.figure:
            return
        for bell in actor.arms:
            self.assertTrue(np.isfinite(bell.move).all())
            if actor.skirt:
                opening = bell.move[:,-1]
                free = opening[:,tailoring.RING//2]-opening[:,0]
                self.assertGreater(np.ptp(free,axis=0).max(),.01)
                # A moving cuff must agree with the actual mesh in the shot.
                for n in (0,actor.take.count//2,actor.take.count-1):
                    p = actor.take.poses[n]
                    world = bell.cloth(n)@np.asarray(p.spine.to_matrix()).T+np.asarray(p.chest())
                    np.testing.assert_allclose(world,bell.move[n],atol=1.e-6)
            else:
                self.assertGreater(np.abs(bell.move[:, -1]).max(), .01)
                np.testing.assert_allclose(bell.move[:, 0], 0., atol=1.e-7)

    def check_instep(self, actor):
        import numpy as np

        x,y,z = actor.skirt.frames.transpose(3,0,1,2)
        r = np.hypot(x,y)
        arch = (np.abs(x)*.586-y*.81 > r*.964) & (z > .121) & (z < .18)
        self.assertTrue(arch.any())
        self.assertGreater((r[arch] + .018-.018*np.sign(x[arch])).min(), .335)

    def test_continuous_robe(self):
        """During the bow the back pleats once poked through Lo Pan's sash."""
        import numpy as np
        from regalia import Sash
        from skirts import Tunic
        actor = self.stage('defend',3)
        self.check_guides(actor)
        self.check_wrap(actor)
        belt, = [part for part in actor.outfit.moving if isinstance(part,Sash)]
        skirt, = [part for part in actor.outfit.moving if isinstance(part,Tunic)]
        for n in (0,26,59,78,81,106,130,171,78,0):
            actor.pose(n)
            # Check the swept edge in the actual belt frame, including
            # the side that rises when the forward knee bends.
            p = actor.figure.poses[n]
            cut = (skirt.points(n)[0]-p.origin)@p.spin
            gap = np.linalg.norm(cut-belt.points(n)[-3],axis=1)
            self.assertGreater(gap.min(),.003,n)
            self.assertLess(gap.max(),.006,n)

    def check_sword(self, actor):
        """The leather loop and the drawstrings give way to a raised thigh."""
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from clothwork import HangingSleeve
        from court import SwordBelt, Tassels

        parts = actor.outfit.moving
        self.assertEqual(sum(isinstance(p, HangingSleeve) for p in parts), 2)
        carrier = next(p for p in parts if isinstance(p, SwordBelt))
        tassels = next(p for p in parts if isinstance(p, Tassels))
        sword = carrier.sword
        blade = next(o for o in sword.children if o.name.startswith('Sheath'))
        blade_points = np.array([v.co for v in blade.data.vertices])@np.array(sword.rotation_euler.to_matrix()).T
        def faces(ob):
            return [tuple(f.vertices) for f in ob.data.polygons]
        scabbard = faces(blade)
        cords = [faces(ob) for ob in tassels.parts]
        self.assertEqual(len(cords), 6)
        figure = actor.figure
        legs = [f for f in figure.faces if figure.neutral[f[0], 2] < 1.2]
        for n in range(actor.take.start, actor.take.count):
            p = figure.poses[n]
            body = BVHTree.FromPolygons(figure.frames[n], legs)
            skirt = carrier.shirt.points(n)
            cloth = BVHTree.FromPolygons(skirt.reshape(-1, 3), tassels.polygons)
            carrier.pose(n)
            where = (actor.take.role, n)
            sheath = (blade_points+sword.location)@p.spin.T+p.origin
            guard = BVHTree.FromPolygons(sheath, scabbard)
            self.assertFalse(guard.overlap(cloth) or guard.overlap(body), where)
            for patch, (name, net, _) in zip(cords, tassels.pieces(n)):
                cord = BVHTree.FromPolygons(net.reshape(-1, 3), patch)
                self.assertFalse(cord.overlap(body) or cord.overlap(cloth), (where, name))

    def test_curling_thumb(self):
        from skirts import Tunic
        actor = self.stage('surrender',4)
        self.check_wrap(actor)
        skirt, = [part for part in actor.outfit.moving if isinstance(part,Tunic)]
        for n in (actor.take.start,145,155,158,180,223):
            actor.pose(n)
            skirt_tree=self.surface_tree(skirt.wrap)[0]
            for arm in actor.arms:
                hand=self.check_hand(arm)
                self.assertFalse(hand.overlap(skirt_tree),(n,arm.side))

    def test_ground_and_reaction(self):
        import numpy as np
        actor = self.stage('defend')
        hem = actor.skirt.frames[:, 0]
        self.assertLess(np.abs(hem[:, :, 2]-hem[0, :, 2]).max(), .001)
        self.assertLess(np.abs(hem[:, :, :2]-hem[0, :, :2]).max(), .015)
        self.check_guides(actor)
        self.check_instep(actor)

        # The sandbox can seek backwards. Re-evaluating an exposure must
        # reproduce both the skeleton and the drape without a new solve.
        def pose(n):
            actor.pose(n)
            self.assertTrue(np.isfinite(actor.skirt.frames[n]).all())
            return actor.head.matrix_world.translation.z, actor.arms[1].cloth(n)

        before, _ = pose(0)
        shock, _ = pose(106)
        block, cloth = pose(91)
        self.assertLess(block, before-.15)
        self.assertGreater(shock, block+.08)
        self.assertAlmostEqual(pose(0)[0], before)
        np.testing.assert_array_equal(cloth, pose(91)[1])

    def test_surrender(self):
        import numpy as np
        from blocking import FPS, LENGTH, Take
        from craft import project
        actor = self.stage('surrender')
        self.check_guides(actor)
        self.check_instep(actor)
        # The expression continues from the same jaw as the shield pose.
        from portrait import clearance
        actor.pose(actor.take.start)
        self.assertAlmostEqual(actor.player.muscles['corners'].value,
                               actor.player.muscles['open'].value)
        self.assertEqual(clearance.mouth(actor.player.head, actor.player.face), [])
        # The raiders branch shares its run-up with the shield pose.
        # Start both simulations before the hands rise so that the
        # sleeves, beard, cloak and train have the same momentum.
        take = actor.take
        guard = Take('defend', 0)
        self.assertEqual(take.start, 93)
        self.assertEqual(take.count, take.start+LENGTH['surrender'])
        for n in range(take.start):
            for name, value in vars(guard.poses[n]).items():
                np.testing.assert_array_equal(np.asarray(getattr(take.poses[n],name)),np.asarray(value))
            for side in (-1,1):
                for a,b in zip(take.arm(side,n/FPS),guard.arm(side,n/FPS)):
                    np.testing.assert_array_equal(np.asarray(a),np.asarray(b))
        # The branch should inherit the same folds. Compare actual baked
        # vertices to the preceding action, including the moving wrist.
        import tailoring
        first = tailoring.read(guard)
        second = actor.skirt.sleeves
        n = take.start
        self.assertLess(np.linalg.norm(first[:,n-1]-second[:,n-1],axis=-1).max(),.012)
        self.assertLess(np.linalg.norm(first[:,n-1]-second[:,n],axis=-1).max(),.025)

        def body(n):
            actor.pose(take.start+n)
            return np.array([project(x)[1] for x in (actor.head, *(a.wrist for a in actor.arms))])

        shield, look, bow = body(0), body(26), body(120)
        self.assertLess(look[0], shield[0])
        self.assertGreater(bow[0], look[0]+.035)
        self.assertGreater(bow[1], shield[1]+.13)
        self.assertGreater(bow[2], shield[2]+.13)
        hem = actor.skirt.frames[take.start:,0]
        self.assertLess(np.ptp(hem[:,:,2], axis=0).max(), .001)
        for n, pose in enumerate(take.poses):
            up = np.asarray(pose.spine.to_matrix())[2]
            for arm in actor.arms:
                self.assertGreater((arm.cloth(n) @ up).min()+pose.chest()[2],.018)

    def check_discharge(self,actor):
        from blocking import FPS
        from craft import project
        from mathutils import Vector

        # We should see the chest and the right palm, with the lightning
        # still attached to the fingertip throughout the hold.
        self.assertGreater(actor.root.rotation_euler.to_matrix()[1][1],.45)
        self.assertIs(actor.mark,actor.arms[0].mark)
        for n in (40, 56, 73, 103, 121):
            actor.pose(n)
            x, y = project(actor.mark)
            self.assertAlmostEqual(192+x*128, 214.75, delta=.24)
            self.assertAlmostEqual(44+y*156, 91.7, delta=.24)
            u,v = project(actor.arms[1].wrist)
            self.assertTrue(.58<u<.97,(n,u,v))
            _,elbow,_,_,_ = actor.take.arm(1,n/FPS)
            _,height = project(actor.body.matrix_world@Vector(elbow))
            if actor.take.index in (4,5,9,13):
                self.assertLess(v,height-.081,(n,u,v,height))
            else:
                self.assertGreater(v,height+.055,(n,u,v,height))
        if actor.figure:
            hand = self.check_hand(actor.arms[0])
            distance = hand.find_nearest(actor.mark.matrix_world.translation)[-1]
            self.assertLess(distance,.01)
        if actor.take.index==9:
            # At the start of the lift the longest two quills used to
            # cross the thumb before the pointing finger cleared them.
            from freya import Wing
            for n in (15,16):
                actor.pose(n)
                hand = self.check_hand(actor.arms[0])
                for wing in actor.outfit.parts:
                    if isinstance(wing,Wing):
                        for root,_,_ in wing.sockets:
                            for part in root.children:
                                if part.type=='MESH':
                                    self.assertFalse(hand.overlap(self.surface_tree(part)[0]),(n,part.name))

    def test_arc(self):
        actor = self.stage('cast')
        self.check_guides(actor)
        self.check_discharge(actor)

    def check_mandible(self, actor):
        """Check the tongue against the full arch as the mouth opens."""
        import bpy
        import numpy as np
        from portrait.clearance import surface

        head = actor.player.head
        dragon = actor.player.creature
        self.assertEqual(len(dragon.teeth), 18)
        self.assertEqual(len(dragon.tusks), 4)
        self.assertEqual(dragon.jaw.parent, dragon.hinge)
        self.assertEqual(sum(ob.name.startswith('Scutes') for ob in head.children), 3)
        bpy.context.view_layer.update()
        graph = bpy.context.evaluated_depsgraph_get()
        upper = surface(dragon.snout, head, graph)[0]
        lower = surface(dragon.mandible, head, graph)[0]
        row = dragon.tusks+dragon.teeth
        for tooth in row:
            self.assertEqual(tooth.parent, dragon.jaw)
            self.assertTrue(surface(tooth, head, graph)[0].overlap(lower))
            self.assertGreater(tooth.data.vertices[-1].co.z, tooth.data.vertices[0].co.z)
        for n in (0, 84, 99, 104, 107, 114, 119, 147):
            dragon.pose(n)
            bpy.context.view_layer.update()
            tongue = surface(dragon.tongue, head, graph)[0]
            self.assertFalse(upper.overlap(tongue), n)
            for tooth in row:
                crown = surface(tooth, head, graph)[0]
                self.assertFalse(crown.overlap(upper), (n, tooth.name))
                self.assertFalse(crown.overlap(tongue), (n, tooth.name))
            xyz = np.array([v.co for v in dragon.tongue.data.vertices])
            if not n:
                rest = xyz
            elif n == 104:
                # Measure in jaw coordinates to distinguish flexion from
                # merely riding down as the mouth opens.
                self.assertGreater((xyz[:, 2]-rest[:, 2]).max(), .012)

    def test_seated_clasps(self):
        """Metal backs touch the cloth. The visible settings clear it."""
        import bpy
        import numpy as np
        from blocking import LOOK
        from court import CourtCoat

        for i in (2, 3, 4):
            actor = self.stage('vision', i)
            actor.pose(LOOK)
            bpy.context.view_layer.update()
            if i == 3:
                jacket, = (v for v in actor.outfit.moving if isinstance(v, CourtCoat))
                left, right = jacket.coat[:, 0, 0], jacket.coat[:, -1, 0]
                np.testing.assert_allclose(left, -right, atol=.0001)
                self.assertLess(np.ptp(left[:32]), .001)
                self.assertGreater(right.min()-left.max(), .035)
                continue
            if i == 2:
                pin = actor.outfit.pin
                panels = [o for o in actor.body.children if o.name.startswith('Tailored panel')]
            else:
                pin = actor.outfit.wrap.clasp
                panels = actor.outfit.wrap.veils
            cloth = [self.surface_tree(o)[0] for o in panels]
            self.assertTrue(-.89 < pin.rotation_euler.x < -.47)
            for ornament in pin.children:
                tree = self.surface_tree(ornament)[0]
                contacts = sum(bool(tree.overlap(panel)) for panel in cloth)
                if ornament.name.startswith('Mount'):
                    self.assertEqual(contacts, 1 if i == 2 else 3)
                else:
                    self.assertEqual(contacts, 0, (i, ornament.name))

    def test_purses(self):
        """Three separate bags, each held by two tabs, even in the bow."""
        for role, offsets in [('vortex', (0, 44, 104)), ('defend', (60, 95, 119)),
                              ('surrender', (0, 24, 90))]:
            actor = self.stage(role, 5)
            belt = actor.outfit.purses
            self.assertEqual(len(belt.bags), 3)
            for offset in offsets:
                actor.pose(actor.take.start + offset)
                gown = self.surface_tree(belt.gown.gown)[0]
                pockets = []
                for bag in belt.bags:
                    with self.subTest(role=role, frame=offset, purse=bag.centre):
                        shell, cord, _, left, right = [self.surface_tree(p)[0] for p in bag.pieces]
                        self.assertFalse(shell.overlap(gown))
                        self.assertTrue(shell.overlap(cord))
                        for tab in (left, right):
                            self.assertTrue(shell.overlap(tab))
                            self.assertFalse(tab.overlap(gown))
                        for other in pockets:
                            self.assertFalse(shell.overlap(other))
                        pockets.append(shell)

    def test_undertunic(self):
        """One close cut from the shoulders over the moving hips."""
        from mathutils.bvhtree import BVHTree
        import numpy as np
        from blocking import LOOK
        from render import COUNTS
        from ossuary import Undertunic

        for role in COUNTS:
            actor = self.stage(role, 6)
            f = actor.figure
            shirt, = actor.outfit.moving
            self.assertIsInstance(shirt, Undertunic)
            cloth = [tuple(face.vertices) for face in shirt.shirt.data.polygons]
            arms = f.weights[:, [1, 2, 6, 7]].sum(axis=1)
            z = f.neutral[:, 2]
            hips = (arms < .11) & (z > .42) & (z < 1.193)
            legs = [face for face in f.faces if hips[face[0]]]
            first = LOOK if actor.reply else f.take.start
            for n in range(first, f.take.count):
                pose = f.poses[n]
                points = shirt.points(n)
                width = np.ptp(((points-pose.origin)@pose.spin)[:, :, 0], axis=1)
                self.assertLess(width[-1], 1.12*width[len(shirt.chest)-1], (role, n))
                body = BVHTree.FromPolygons(f.frames[n], legs)
                net = BVHTree.FromPolygons(points.reshape(-1, 3), cloth)
                self.assertFalse(net.overlap(body), (role, n, 'hip'))
                self.assertFalse(net.overlap(net), (role, n, 'fold'))

    def test_linen_sleeves(self):
        """The sleeve is tucked beneath the gold. Scales start below the cuff."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from pinions import LinenSleeve
        from review import CLOSE_UPS

        for role in ('study', 'cast', 'vision', 'defend', 'vortex', 'surrender'):
            actor = self.stage(role, 7)
            f = actor.figure
            sleeves = [p for p in actor.outfit.parts if isinstance(p, LinenSleeve)]
            self.assertEqual({p.side for p in sleeves}, {-1, 1})
            scale = [face for face, poly in zip(f.faces, f.skin.data.polygons)
                     if not poly.material_index and f.neutral[face[0], 2] > .82]
            ns = {f.take.start, f.take.count-1, CLOSE_UPS[role]}
            for sleeve in sleeves:
                self.assertTrue(sleeve.parts[0].active_material.name.startswith('Ivory silk'))
                # Include the maximum lift of each elbow as well as the hero poses.
                ns.add(max(range(f.take.start, f.take.count),
                           key=lambda n: f.poses[n].arms[sleeve.side][1][2]))
            for n in ns:
                actor.pose(n)
                bpy.context.view_layer.update()
                for sleeve in sleeves:
                    shell = self.surface_tree(sleeve.parts[0])[0]
                    for ob in sleeve.plate.mount.children:
                        if ob.type != 'MESH':
                            continue
                        self.assertFalse(shell.overlap(self.surface_tree(ob)[0]),
                                         (role, n, sleeve.side, ob.name))
                    points = sleeve.forms(n)[0]
                    faces = [tuple(p.vertices) for p in sleeve.parts[0].data.polygons]
                    net = BVHTree.FromPolygons(points.reshape(-1, 3), faces)
                    skin = BVHTree.FromPolygons(f.frames[n], scale)
                    self.assertFalse(net.overlap(skin), (role, n, sleeve.side))
                    self.assertFalse(net.overlap(net), (role, n, 'sleeve fold'))

    def test_gorget(self):
        """Check the rigid collar at the low chin and open jaw in every take."""
        import bpy
        from blocking import LENGTH
        from portrait.clearance import surface

        for role in [*LENGTH, 'reply']:
            actor = self.stage(role, 7)
            lead = actor.player
            bpy.context.view_layer.update()
            graph = bpy.context.evaluated_depsgraph_get()
            collar = surface(actor.outfit.collar, actor.body, graph)[0]
            poses = actor.take.poses
            checks = {actor.take.start, len(poses)-1}
            for key in (lambda p: p.neck.x, lambda p: p.neck.z, lambda p: p.breath):
                for extremum in (min, max):
                    checks.add(extremum(range(len(poses)), key=lambda i: key(poses[i])))
            for n in sorted(checks):
                lead.pose(n)
                bpy.context.view_layer.update()
                for ob in (lead.throat.neck, lead.creature.mandible, lead.creature.snout):
                    self.assertFalse(collar.overlap(surface(ob, actor.body, graph)[0]),
                                     (role, n, ob.name))

    def test_shoulder_falls(self):
        """Both falls are secured under the moving plates, free at the hem."""
        import numpy as np
        from blocking import LOOK
        from pinions import ShoulderFall
        from render import COUNTS

        for role in COUNTS:
            actor = self.stage(role, 7)
            start = LOOK if actor.reply else actor.take.start
            panels = [p for p in actor.outfit.parts if isinstance(p, ShoulderFall)]
            self.assertEqual({p.side for p in panels}, {-1, 1})
            if role == 'vortex':
                horns = [ob for ob in actor.head.children if ob.type == 'MESH'
                         and ob.active_material.name.startswith('Aged horn')]
                self.assertEqual(len(horns), 2)
                for ob in horns:
                    pts = np.asarray([tuple(v.co) for v in ob.data.vertices])
                    tip = pts[pts[:, 2].argmax()]
                    self.assertGreater(tip[1]-pts[pts[:, 2].argmin(), 1], .047)
            for panel in panels:
                widths = []
                for n in range(start, actor.take.count):
                    net = panel.points(n)
                    where = (role, n, panel.side)
                    np.testing.assert_allclose(net[0], panel.seam(n), atol=1.e-6)
                    length = np.linalg.norm(np.diff(net, axis=0), axis=2).sum(axis=0)
                    self.assertTrue(np.all((length > .39) & (length < .42)), where)
                    self.assertGreater((net[0]-net[-1])[:, 2].mean(), .31, where)
                    pose = panel.f.poses[n]
                    widths.append(np.ptp((net[-1]@pose.spin)[:, 0]))
                    # The forearm can pass in front but the hanging
                    # panel should never be pulled through the elbow.
                    a, b, _ = pose.arms[panel.side]
                    arm = b-a
                    d = net[10:]-a
                    t = np.clip((d@arm)/(arm@arm), 0., 1.)
                    self.assertGreater(np.linalg.norm(d-t[:, :, None]*arm, axis=2).min(),
                                       .052, where)
                if role == 'study':
                    self.assertGreater(np.ptp(widths), .07)

    def test_silk(self):
        """The sagging side of Lo Pan's cap must clear the combed hair."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from blocking import LOOK

        actor = self.stage('vision', 3)
        actor.pose(LOOK)
        graph = bpy.context.evaluated_depsgraph_get()
        parts = actor.head.children
        hats = [o for o in parts if o.name.startswith(('Court silk', 'Binding'))]
        self.assertEqual(len(hats), 3)
        roots = next(o for o in parts if o.name.startswith('Roots'))
        hair = next(o.data for o in parts if o.name.startswith('Swept hair'))
        points = np.empty(3*len(hair.position_data), np.float32)
        hair.position_data.foreach_get('vector', points)
        p = points.reshape(-1, 3)
        d = np.diff(p, axis=0)
        d[[curve.first_point_index-1 for curve in hair.curves][1:]] = 0.
        length = np.linalg.norm(d, axis=1)
        for ob in hats:
            fabric = BVHTree.FromObject(ob, graph)
            for layer in (actor.player.face, roots):
                self.assertFalse(fabric.overlap(BVHTree.FromObject(layer, graph)), ob.name)
            for j in np.flatnonzero((length > 0.) & (p[:-1, 2] > -.02)):
                self.assertIsNone(fabric.ray_cast(p[j], d[j], length[j])[0], (ob.name, j))

    def test_helmet(self):
        """The turned edge follows Oberic's brow and clears the hair."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from blocking import LOOK

        actor = self.stage('vision', 5)
        actor.pose(LOOK)
        graph = bpy.context.evaluated_depsgraph_get()
        parts = actor.head.children
        shell = next(o for o in parts if o.name.startswith('Dragon helm'))
        roots = next(o for o in parts if o.name.startswith('Roots'))
        metal = BVHTree.FromObject(shell, graph)
        skin = BVHTree.FromObject(actor.player.face, graph)
        self.assertFalse(metal.overlap(skin))
        self.assertFalse(metal.overlap(BVHTree.FromObject(roots, graph)))
        # Distances to the centre line of the rolled 2.43 mm edging.
        row = np.array([v.co for v in shell.data.vertices]).reshape(51, -1, 3)[0]
        brow = row[row[:, 1] < 0.]
        self.assertGreater(len(brow), 38)
        for p in brow:
            gap = skin.find_nearest(p)[3]
            self.assertGreater(gap, .0025)
            self.assertLess(gap, .0057)
        for part in parts:
            if not part.name.startswith(('Swept hair', 'Waves', 'Temples')):
                continue
            hair = part.data
            points = np.empty(3*len(hair.position_data), np.float32)
            hair.position_data.foreach_get('vector', points)
            p = points.reshape(-1, 3)
            d = np.diff(p, axis=0)
            d[[c.first_point_index-1 for c in hair.curves][1:]] = 0.
            length = np.linalg.norm(d, axis=1)
            for i in np.flatnonzero((length > 0.) & (p[:-1, 2] > -.02)):
                self.assertIsNone(metal.ray_cast(p[i], d[i], length[i])[0], (part.name, i))
        robe = actor.outfit.robe
        np.testing.assert_allclose(robe.anchors, robe.fall[[0, -1]], atol=.0001)
        self.assertGreater(robe.anchors[0, 2]-robe.fall[:, 2].min(), .012)
        self.assertLess(robe.anchors[0, 2]-robe.fall[:, 2].min(), .023)

    def test_crown(self):
        """Check the finished cloth against every metal part, including the bevels."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from blocking import LENGTH, LOOK

        for role in [*LENGTH, 'reply']:
            actor = self.stage(role, 6)
            lich = actor.player.creature
            hood = lich.hood
            bpy.context.view_layer.update()
            graph = bpy.context.evaluated_depsgraph_get()
            metal = {}
            band = None
            # Convert the cords as well as the band and seven diamond
            # points to the same coordinates as the four hood surfaces.
            inv = actor.head.matrix_world.inverted()
            for ob in lich.regalia:
                if ob.type not in ('MESH', 'CURVE'):
                    continue
                evaluated = ob.evaluated_get(graph)
                m = evaluated.to_mesh()
                frame = inv @ evaluated.matrix_world
                points = [frame @ v.co for v in m.vertices]
                faces = [tuple(p.vertices) for p in m.polygons]
                if ob.name.startswith('V-shaped band'):
                    band = np.ptp(np.array(points), axis=0)*hood.scale
                metal[ob.name] = BVHTree.FromPolygons(points, faces, epsilon=.0001)
                evaluated.to_mesh_clear()
            self.assertEqual(len(metal), 10)
            self.assertIsNotNone(band)
            width, drop = [], []

            def points_of(piece):
                data = piece.evaluated_get(graph).data
                pts = np.empty(len(data.vertices)*3, dtype=np.float32)
                data.vertices.foreach_get('co', pts)
                return pts.reshape(-1, 3)

            # Check the fit on the actual face. A uniformly scaled head
            # would also shrink the eyes, jaw and nose. The band spans
            # the temples plus two layers of velvet and a rolled edge.
            temples = np.ptp(points_of(lich.face)[:, 0])*hood.scale
            self.assertTrue(.14 < temples < .155, temples)
            self.assertTrue(.012 < band[0]-temples < .036, band)
            self.assertTrue(.18 < band[1] < .21, band)
            start = LOOK if role == 'reply' else actor.take.start
            for n in range(start, actor.take.count):
                lich.pose(n)
                bpy.context.view_layer.update()
                face = BVHTree.FromObject(lich.face, graph)
                for name, hard in metal.items():
                    self.assertFalse(face.overlap(hard), (role, n, 'face', name))
                for cloth in (lich.cap, hood.cloth, hood.inside, hood.edge):
                    soft = BVHTree.FromObject(cloth, graph, epsilon=.0001)
                    self.assertFalse(face.overlap(soft), (role, n, cloth.name, 'face'))
                    for name, hard in metal.items():
                        self.assertFalse(hard.overlap(soft), (role, n, cloth.name, name))
                # In profile the velvet follows the skull, then turns
                # in at the nape before opening out onto the shoulders.
                shell = points_of(hood.cloth)
                ear = shell[np.abs(shell[:, 2]) < .008, 1]
                self.assertLess(np.ptp(ear)*hood.scale, .205, (role, n))
                if role == 'vision' and n == LOOK:
                    nape = shell[np.abs(shell[:, 2]+.083) < .008, 1]
                    self.assertLess(nape.max(), ear.max()-.005)
                    self.assertLess(np.ptp(nape)*hood.scale, .19)
                # Use the moving chin and finished binding in head space.
                # Measure from the brow at the centre of the crown, so
                # raising the head cannot make the opening grow too long.
                skin = points_of(lich.face)
                centre = (np.abs(skin[:, 0]) < .006) & (skin[:, 1] < -.027)
                chin = skin[centre, 2].min()
                edge = points_of(hood.edge)
                brow = edge[np.abs(edge[:, 0]) < .006, 2].max()
                depth = chin-edge[:, 2].min()
                self.assertLessEqual(depth, .5*(brow-chin), (role, n, depth))
                self.assertGreater(depth*hood.scale, .014, (role, n, depth))
                drop.append(depth*hood.scale)
                # The opening ends at the throat. Its fabric continues
                # over the collar to the fixed point at the sternum.
                p = actor.take.poses[n]
                net = hood.sections(n)[0]
                seam = net[-1]*hood.scale@np.asarray(p.neck.to_matrix()).T+p.eyes()
                np.testing.assert_allclose(seam[[0, -1]]-hood.pin, 0., atol=.00001)
                angles = np.linspace(0., 2.*np.pi, len(seam))
                np.testing.assert_allclose(seam, hood.collar(angles), atol=.00001)
                width.append(hood.scale*np.max(net[:, 0, 0]-net[:, -1, 0]))
            if role == 'vortex':
                # The change in this loop was too small to read at game size.
                self.assertGreater(width[0]-min(width), .024)
                self.assertAlmostEqual(width[-1], width[0], delta=.003)
            if role == 'study':
                self.assertGreater(width[0]-min(width), .06)
            if role == 'vision':
                self.assertGreater(width[0]-width[LOOK], .025)
                self.assertTrue(.048 < drop[LOOK] < .065, drop[LOOK])

    def test_nonhuman_reactions(self):
        import numpy as np
        from pinions import Wing, Tail

        for wizard in (6, 7):
            with self.subTest(wizard=wizard):
                actor=self.stage('defend', wizard)
                skull=actor.player.creature
                if wizard==6:
                    self.assertFalse(actor.figure.skin.hide_render)
                    self.assertIn(skull.face, actor.head.children[:])
                    self.assertEqual(len(skull.eyes),2)
                    self.assertTrue(np.isfinite(actor.outfit.lag).all())
                    opening=lambda: skull.eyes[0].scale.z
                    drape=actor.outfit.points
                else:
                    for arm in actor.arms:
                        self.assertEqual(len(arm.talons.attachments),5)
                    wings=[p for p in actor.outfit.parts if isinstance(p,Wing)]
                    self.assertCountEqual([p.side for p in wings],[-1,1])
                    tail,=(p for p in actor.outfit.parts if isinstance(p,Tail))
                    drape=tail.points
                    self.check_mandible(actor)
                    opening=lambda: skull.hinge.rotation_euler.x
                    for wing in wings:
                        panels=list(wing.forms(104))
                        self.assertEqual(len(panels),12)
                        for j,web in enumerate(panels[7:]):
                            for off,k in ((0,0),(1,-1)):
                                centre=panels[j+off].mean(axis=1)
                                np.testing.assert_allclose(web[:,k],centre,atol=1.e-6)
                for n in (0,80,87,104,106,171):
                    points=drape(n)
                    self.assertTrue(np.isfinite(points).all())
                    self.assertGreater(points[:,:,2].min(),.0)
                actor.pose(80)
                braced=opening()
                actor.pose(104)
                self.assertGreater(opening(),braced+.12)
                actor.pose(80)
                self.assertAlmostEqual(opening(),braced)

    def check_wrap(self,actor):
        """Neither knee may break through the skirt as the weight shifts."""
        from mathutils.bvhtree import BVHTree
        import numpy as np
        from freya import Skirt
        from skirts import Tunic
        from tlaloc import Kilt

        parts = actor.outfit.parts if actor.take.index in (9,12) else actor.outfit.moving
        wrap, = (piece for piece in parts if isinstance(piece,(Tunic,Skirt,Kilt)))
        form = actor.figure
        torso = form.weights[:,[1,2,6,7]].sum(axis=1)<.5
        skin = [face for face in form.faces if torso[face[0]] and .44<form.neutral[face[0],2]<1.225]
        if wrap.wrap is None:
            # Sharee's waist has only a front and a rear fall. Check
            # each against the support envelope and the body itself.
            self.assertEqual(actor.take.index, 2)
            self.assertEqual(len(wrap.panels), 2)
            rows, cols = wrap.points(0).shape[:2]
            panels = [(a, b, b+cols, a+cols)
                      for row in range(rows-1) for col in range(cols)
                      for a, b in [(row*cols+col, row*cols+(col+1)%cols)]]
        else:
            panels = [tuple(face.vertices) for face in wrap.wrap.data.polygons]
        if isinstance(wrap,Skirt):
            scales = [tuple(face.vertices) for face in wrap.girdle.data.polygons]
            self.assertEqual(len(wrap.scales),9)
        elif isinstance(wrap,Kilt):
            leather = [tuple(face.vertices) for face in wrap.belt.data.polygons]
            panel = [tuple(face.vertices) for face in wrap.apron.data.polygons]
        last = None
        for n in range(actor.take.start,actor.take.count):
            surface = wrap.points(n)
            v = surface.reshape(-1,3)
            self.assertTrue(np.isfinite(v).all())
            if last is not None:
                self.assertLess(np.linalg.norm(v-last,axis=1).max(),.072,n)
            last = v
            body = BVHTree.FromPolygons(form.frames[n],skin)
            net = BVHTree.FromPolygons(v,panels)
            self.assertFalse(net.overlap(body),f'Leg through hem at pose {n}')
            if isinstance(wrap,Tunic):
                self.assertFalse(net.overlap(net),f'Fold through tunic at pose {n}')
                for trouser in wrap.trousers:
                    cloth = BVHTree.FromPolygons(trouser.points(n).reshape(-1,3),
                              [tuple(f.vertices) for f in trouser.net.data.polygons])
                    self.assertFalse(net.overlap(cloth),f'Silk through tunic at pose {n}')
                for mesh,back,width,length in wrap.panels:
                    flap = wrap.panel(n,surface,back,width,length)
                    apron = BVHTree.FromPolygons(flap.reshape(-1,3),
                              [tuple(f.vertices) for f in mesh.data.polygons])
                    self.assertFalse(apron.overlap(apron),f'Twisted panel at pose {n}')
                    self.assertFalse(apron.overlap(net),f'Panel through tunic at pose {n}')
                    self.assertFalse(apron.overlap(body),f'Knee through panel at pose {n}')
            elif isinstance(wrap,Skirt):
                # The V in the belt must rise with the near thigh. A fixed
                # belt used to leave a gap here at the impact.
                band = wrap.band(n,surface)
                metal = BVHTree.FromPolygons(band.reshape(-1,3),scales)
                self.assertFalse(metal.overlap(body),f'Leg through girdle at pose {n}')
                up = form.poses[n].spin[:,2]
                self.assertGreater(((band[0]-band[-1])@up).min(),.017,n)
                self.assertLess(np.linalg.norm(band[-1]-surface[3],axis=1).max(),.016,n)
            elif isinstance(wrap,Kilt):
                # A band fitted to the kilt alone left a gap of up to
                # 95 mm at the top of the belt in the surrender bow.
                band,strip = wrap.pattern(n,surface)
                belt = BVHTree.FromPolygons(band.reshape(-1,3),leather)
                apron = BVHTree.FromPolygons(strip.reshape(-1,3),panel)
                self.assertFalse(belt.overlap(body),f'Body through belt at pose {n}')
                self.assertFalse(belt.overlap(net),f'Kilt through belt at pose {n}')
                self.assertFalse(apron.overlap(net),f'Kilt through panel at pose {n}')
                self.assertFalse(apron.overlap(body),f'Knee through panel at pose {n}')
                self.assertLess(max(body.find_nearest(v)[-1] for v in band[0]),.018,n)
                self.assertLess(np.linalg.norm(band[-1]-surface[4],axis=1).max(),.017,n)

    def check_sandals(self,actor):
        """Both edges of each sloping red tie clear the narrowing calf."""
        from mathutils.bvhtree import BVHTree
        import numpy as np
        from tlaloc import Sandal

        form = actor.figure
        shoes = [part for part in actor.outfit.parts if isinstance(part,Sandal)]
        self.assertEqual([shoe.side for shoe in shoes],[-1,1])
        for shoe in shoes:
            index = 4 if shoe.side<0 else 9
            calf = [face for face in form.faces if form.weights[face[0],index]>.02]
            self.assertEqual(len(shoe.fittings),4)
            faces = [tuple(face.vertices) for face in shoe.fittings[0].data.polygons]
            for n in range(actor.take.start,actor.take.count):
                bands = list(shoe.rings(n))
                rotation = np.array(shoe.shin.rotation_quaternion.to_matrix())
                local = (form.frames[n]-np.array(shoe.shin.location))@rotation
                leg = BVHTree.FromPolygons(local,calf)
                for band in bands:
                    tie = BVHTree.FromPolygons(band.reshape(-1,3),faces)
                    self.assertFalse(tie.overlap(leg),(shoe.side,n))

    def check_belt(self,actor):
        """Check the belt and both hanging panels on the posed hips."""
        from mathutils.bvhtree import BVHTree
        import numpy as np
        from regalia import Panel,Sash

        form = actor.figure
        sash, = (part for part in actor.outfit.parts if isinstance(part,Sash))
        panels = [part for part in actor.outfit.parts if isinstance(part,Panel)]
        self.assertEqual(len(panels),2)
        leather = [tuple(face.vertices) for face in sash.belt.data.polygons]
        weave = [tuple(face.vertices) for face in panels[0].net.data.polygons]
        torso = form.weights[:,[1,2,6,7]].sum(axis=1)<.5
        hips = [face for face in form.faces if torso[face[0]] and .4<form.neutral[face[0],2]<1.25]
        self.assertTrue(hips)
        for n in range(actor.take.start,actor.take.count):
            p = form.poses[n]
            body = BVHTree.FromPolygons(form.frames[n],hips)
            band = sash.points(n)@p.spin.T+p.origin
            belt = BVHTree.FromPolygons(band.reshape(-1,3),leather)
            self.assertFalse(belt.overlap(body),f'Body through belt at pose {n}')
            self.assertLess(max(body.find_nearest(v)[-1] for v in band[0]),.02,n)
            for panel in panels:
                cloth = panel.points(n)
                flap = BVHTree.FromPolygons(cloth.reshape(-1,3),weave)
                self.assertTrue(np.isfinite(cloth).all())
                self.assertFalse(flap.overlap(body),f'Leg through panel at pose {n}')
                self.assertLess(max(belt.find_nearest(v)[-1] for v in cloth[0]),.003,n)

    def check_pelt(self, actor):
        """Check the moving shell, the fur ends and both inner quills."""
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from raven import Necklet

        head = actor.player.drape.parts[0]
        beads = next(p for p in actor.outfit.parts if isinstance(p, Necklet))
        self.assertEqual(len(head.tails), 6)
        flight = []
        for quill, _, _, _ in head.quills:
            vane = next(o for o in quill.children if o.name.startswith('Vane'))
            points = np.array([v.co for v in vane.data.vertices])
            faces = [tuple(p.vertices) for p in vane.data.polygons]
            flight.append((quill, points, faces))
        self.assertEqual(len(flight), 4)
        for n in range(actor.take.start, actor.take.count):
            head.pose(n)
            R, eye, spin, origin = actor.take.poses[n].matrices()
            torso = (actor.figure.frames[n]-origin)@spin
            tree = BVHTree.FromPolygons(torso, head.faces)
            where = (actor.take.role, n)
            for quill, points, faces in flight:
                turn = np.asarray(quill.rotation_euler.to_matrix())
                p = (points@turn.T+quill.location)*head.scale@R.T+eye
                self.assertFalse(tree.overlap(BVHTree.FromPolygons(p, faces)), where)
            net, line, centre, axes = beads.poses[n]
            self.assertGreater(np.min(np.linalg.norm(net[0]-line, axis=1)), .009, where)
            self.assertLess(np.linalg.norm(centre+axes[:, 2]*.0215-line[0]), .004, where)
            gap = tree.find_nearest(centre)[3]
            self.assertTrue(.004 < gap < .01, where)
            for _, _, ob, _, _, _ in head.tails:
                data = np.empty(3*len(ob.data.vertices), np.float32)
                ob.data.vertices.foreach_get('co', data)
                point = data.reshape(-1, 20, 3)[-3].mean(axis=0)
                end = (point+head.anchor.location)*head.scale@R.T+eye
                at, normal, _, _ = tree.find_nearest(end)
                gap = np.dot(end-at, normal)
                self.assertTrue(.006 < gap < .021, (*where, gap))

    def check_arm_plumes(self,actor):
        """Check Raven's paired vanes against the forearm and one another."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree

        bpy.context.view_layer.update()
        attachments = []
        for drop,_,_,_ in actor.outfit.drops:
            pair = []
            for leaf in drop.children_recursive:
                if leaf.name.startswith('Vane'):
                    points = np.array([leaf.parent.matrix_local@v.co for v in leaf.data.vertices])
                    faces = [tuple(f.vertices) for f in leaf.data.polygons]
                    pair.append((points,faces))
            self.assertEqual(len(pair),2)
            attachments.append((drop,pair))
        self.assertEqual(len(attachments),2)
        for n in range(actor.take.start,actor.take.count):
            actor.outfit.swing(n)
            skin = BVHTree.FromPolygons(actor.figure.frames[n],actor.figure.faces)
            for drop,pair in attachments:
                spin = np.array(drop.rotation_euler.to_matrix())
                a,b = [BVHTree.FromPolygons(pts@spin.T+drop.location,faces) for pts,faces in pair]
                self.assertFalse(a.overlap(skin) or b.overlap(skin) or a.overlap(b),n)

    def check_forelocks(self, actor):
        """Short sections frame both cheeks and clear the moving drops."""
        import numpy as np
        from mathutils import Vector
        from scipy.spatial import cKDTree
        from blocking import LOOK
        from freya import Beadwork

        (short, waves), (long, _) = actor.hair.bundles
        self.assertLess(long.rest[:, -1, 2].min(), -.29)
        self.assertGreater(short.rest[:, -1, 2].min(), -.18)
        self.assertLess(short.rest[:, -1, 2].max(), -.073)
        np.testing.assert_allclose(waves[:, :, :4], np.broadcast_to(short.rest[:, :4],
                                   waves[:, :, :4].shape), atol=1.e-7)
        lengths = np.linalg.norm(np.diff(short.rest, axis=1), axis=2)
        jewels, = actor.player.drape.parts
        beads, = [p for p in actor.outfit.parts if isinstance(p, Beadwork)]
        scale = actor.head.scale.x
        start = LOOK if actor.reply else actor.take.start
        for n in range(start, actor.take.count):
            points = waves[n]
            np.testing.assert_allclose(np.linalg.norm(np.diff(points, axis=1), axis=2),
                                       lengths, atol=1.e-7)
            eye = points[(abs(points[:, :, 2]) < .016)&(points[:, :, 1] < .05)]
            self.assertGreater(abs(eye[:, 0]).min(), .055)
            rotation, pivot, _, _ = actor.take.poses[n].matrices()
            ends = points[:, -2:]*scale@rotation.T+pivot
            self.assertGreater(cKDTree(beads.frames[n]).query(ends)[0].min(), beads.radius+.005, n)
            jewels.pose(n)
            for drop in jewels.pendants:
                hook = drop.parent
                base = hook.location+hook.rotation_euler.to_matrix()@drop.location
                axis = hook.rotation_euler.to_matrix()@drop.rotation_euler.to_matrix()@Vector((0., 0., -1.))
                # Sweep the entire 79 mm pendant, including the wider
                # lapis setting. Test midpoints as well as guides.
                sample = points[:, 3:]
                mid = (sample[:, 1:]+sample[:, :-1])*.5
                d = np.concatenate((sample, mid), axis=1)-base
                diff = d-np.clip(d@axis, 0., .079)[:, :, None]*np.asarray(axis)
                self.assertGreater(np.linalg.norm(diff, axis=2).min(), .01, n)

    def check_beadwork(self, actor):
        from filigree import skin_at
        from freya import Beadwork
        import numpy as np
        from scipy.spatial import cKDTree

        collar, = [part for part in actor.outfit.parts if isinstance(part, Beadwork)]
        self.assertEqual(len(collar.stones), sum(collar.counts))
        # Test the visible seam against the whole shoulder, including
        # vertices that rise with the arm. A chest-only sample misses
        # the notch that appeared on either side in the raised pose.
        figure = actor.figure
        body = [face for face in figure.faces if 1.19 < figure.neutral[face[0], 2] < 1.552]
        # A corner carried up by the arm can pull a triangle of leather
        # out from under the 26 mm pile. Measure in the moving chest frame.
        lining = np.unique([v for poly in figure.skin.data.polygons
                            if poly.material_index == 1 and figure.neutral[list(poly.vertices), 2].mean() > 1.15
                            for v in poly.vertices])
        self.assertGreater(len(lining), 0)
        rest = figure.neutral[lining]
        for n in range(actor.take.start, actor.take.count):
            pose = figure.poses[n]
            sewn = (figure.frames[n, lining]-pose.origin)@pose.spin
            self.assertLess(np.linalg.norm(sewn-rest, axis=1).max(), .026, n)
            centres = collar.frames[n]
            skin = skin_at(figure, collar.faces, n)
            seam = actor.outfit.bodice.points(n)[0]
            self.assertLess(seam[43:86, 1].max(), -.05)
            surface = skin_at(figure, body, n)
            for point in seam[13:116]:
                seat, normal, _, _ = surface.find_nearest(point)
                gap = np.dot(point-seat, normal)
                self.assertGreater(gap, .0006, n)
                self.assertLess(gap, .009, n)
            pitch = cKDTree(centres).query(centres, k=2)[0][:, 1]
            self.assertGreater(pitch.min(), 2*collar.radius, n)
            clearance = []
            for centre in centres:
                contact, normal, _, _ = skin.find_nearest(centre)
                clearance.append(np.dot(centre-contact, normal)-collar.radius)
            self.assertGreaterEqual(min(clearance), 0., n)
            self.assertLess(max(clearance), .002, n)

    def check_wings(self,actor):
        from freya import Wing
        import numpy as np

        wings = [part for part in actor.outfit.parts if isinstance(part,Wing)]
        self.assertEqual(len(wings),2)
        for side,wing in zip((-1,1),wings):
            for i,(_,base,axes) in enumerate(wing.sockets):
                self.assertTrue(np.isfinite(base).all())
                np.testing.assert_allclose(np.linalg.det(axes),1.,atol=1.e-6)
                self.assertLess(np.linalg.norm(np.diff(base,axis=0),axis=-1).max(),.12)
                if actor.take.role=='vortex':
                    start = actor.take.start
                    overlap = start-1
                    np.testing.assert_allclose(base[overlap],base[-1],atol=1.e-6)
                    np.testing.assert_allclose(axes[overlap],axes[-1],atol=1.e-6)
                    tip = axes[start:,:,2]
                    self.assertLess(tip[:,2].max(),.06)
                    self.assertLess(np.linalg.norm(np.diff(tip,axis=0),axis=1).max(),.12)
                    if i==12:  # The outermost primary fans out to either side.
                        self.assertLess(tip[0,2],-.87)
                        self.assertGreater(side*tip[44,0],.96)
                        self.assertLess(abs(tip[44,2]),.09)
                else:
                    self.assertLess(axes[:,2,2].max(),-.5)

    def surface_tree(self,obj):
        import bpy
        from mathutils.bvhtree import BVHTree

        final = obj.evaluated_get(bpy.context.evaluated_depsgraph_get())
        points = [final.matrix_world@v.co for v in final.data.vertices]
        faces = [tuple(f.vertices) for f in final.data.polygons]
        return BVHTree.FromPolygons(points,faces),faces

    def check_hand(self,palm):
        hand,faces = self.surface_tree(palm.hand)
        for a,b in hand.overlap(hand):
            self.assertFalse(set(faces[a]).isdisjoint(faces[b]),(a,b))
        return hand

    def check_grip(self,palm):
        """The stone and the folded fingers move as one rigid unit."""
        from mathutils import Vector

        hand = self.check_hand(palm)
        self.assertEqual(palm.knife.parent,palm.wrist)
        for piece in palm.knife.children:
            self.assertFalse(hand.overlap(self.surface_tree(piece)[0]),piece.name)
        for offset in (-.032,-.012,.01,.032):
            centre = palm.knife.matrix_world@Vector((0.,0.,offset))
            distance = hand.find_nearest(centre)[-1]
            self.assertTrue(.013 < distance < .018,(offset,distance))

    def check_pectoral(self, actor):
        """Trace the feathers past the seated beads in the chest frame."""
        import numpy as np
        from mathutils import Euler
        from mathutils.bvhtree import BVHTree
        from scipy.spatial import cKDTree
        from filigree import skin_at

        # The white skull is paint. Check that its coordinates belong to
        # the moving skin, with no second image on the back or the hands.
        data = actor.figure.skin.data
        layer = data.uv_layers['Chest']
        uv = np.empty((len(data.loops), 2), np.float32)
        layer.data.foreach_get('uv', uv.ravel())
        active = np.all((uv > 0.) & (uv < 1.), axis=1)
        vertices = np.empty(len(data.loops), np.int32)
        data.loops.foreach_get('vertex_index', vertices)
        chest = actor.figure.neutral[vertices[active]]
        self.assertLess(chest[:, 1].max(), -.05)
        self.assertGreater(np.ptp(chest[:, 0]), .205)
        self.assertGreater(np.ptp(chest[:, 2]), .19)
        self.assertLess(abs(chest[:, 0]).max(), .14)
        # The shader uses fixed paint coordinates even at the extremes
        # of a breath. Check the link through to the diffuse colour.
        material = data.materials[0]
        layers = material.node_tree.nodes
        map_node, = (m for m in layers if m.type == 'UVMAP')
        self.assertEqual(map_node.uv_map, layer.name)
        self.assertTrue(map_node.outputs['UV'].is_linked)
        self.assertEqual(layers['Principled BSDF'].inputs['Base Color'].links[0].from_node.type, 'MIX_RGB')
        necklace = actor.outfit.pectoral
        self.assertEqual(len(necklace.cords), 2)
        self.assertTrue(all(t.data.splines[0].use_cyclic_u for t in necklace.cords))
        fan, = actor.player.drape.parts
        scale = actor.head.scale.x
        sheaves = []
        for root, directions in fan.drops:
            verts, faces = [], []
            for pivot in root.children:
                vane = next(c for c in pivot.children if c.type == 'MESH')
                offset = len(verts)
                faces.extend([i+offset for i in f.vertices] for f in vane.data.polygons)
                verts.extend(scale*(pivot.matrix_local@v.co) for v in vane.data.vertices)
            blades = BVHTree.FromPolygons(verts, faces)
            self.assertLess(np.max(np.abs(np.diff(directions, axis=0))), .175)
            sheaves.append((scale*np.asarray(root.location), directions, blades))
        self.assertEqual(len(sheaves), 2)
        for n in range(actor.take.start, actor.take.count):
            pose = actor.figure.poses[n]
            spin, eye, _, _ = actor.take.poses[n].matrices()
            skin = skin_at(actor.figure, necklace.faces, n)
            centres = necklace.frames[n]
            self.assertGreater(cKDTree(centres).query(centres, k=2)[0][:, 1].min(),
                               necklace.radius*2., n)
            for point in centres:
                hit, normal, _, distance = skin.find_nearest(point)
                self.assertGreater(np.dot(point-hit, normal), 0., n)
                self.assertGreater(distance, necklace.radius, n)
                self.assertLess(distance, necklace.radius+.002, n)
            # The frame of the feather group is fixed at the ear post.
            # Invert that transform for each pose to test all the vanes.
            body = (actor.figure.frames[n]-pose.origin)@pose.spin
            for origin, directions, blades in sheaves:
                pivot = spin@origin+eye
                axes = spin@np.asarray(Euler(directions[n]).to_matrix())
                shoulder = BVHTree.FromPolygons((body-pivot)@axes, necklace.faces)
                self.assertFalse(blades.overlap(shoulder), n)
                for point in (centres-pivot)@axes:
                    self.assertGreater(blades.find_nearest(point)[3], necklace.radius+.0007, n)

    def check_wrist(self, actor, palm):
        """Keep the knife hand aligned with the forearm through the lift."""
        from math import degrees
        from mathutils import Vector
        from blocking import FPS

        # Check the posed palm, including the grip adjustment in anatomy.py.
        # A straight grip and a cupped casting hand have different limits.
        import numpy as np
        from craft import project
        take = palm.take
        root = np.array(actor.root.matrix_world)
        for n in range(take.start, len(take.poses)):
            palm.pose(n)
            _, elbow, wrist, _, _ = take.arm(palm.side, n/FPS)
            fingers = palm.wrist.rotation_euler.to_matrix() @ Vector((0., 0., -1.))
            bend = degrees(fingers.angle(Vector(wrist - elbow)))
            self.assertLess(bend, 15. if palm.knife else 32., (take.role, palm.side, n))
            if palm.knife and take.role in ('study', 'summon'):
                # A mild bend can read as a fracture if the forearm is
                # foreshortened. Inspect the centre of the clenched hand
                # from the actual camera, through the full reveal.
                _, _, spin, chest = take.poses[n].matrices()
                grip = wrist+palm.wrist.rotation_euler.to_matrix()@Vector((0., .034, -.093))
                points = np.array([elbow, wrist, grip])@spin.T+chest
                a, b, c = (Vector(project(p)) for p in points@root[:3, :3].T+root[:3, 3])
                self.assertGreater((b-a).length, .085, n)
                self.assertLess(degrees((b-a).angle(c-b)), 16., (take.role, n))

    def check_raised_hands(self,actor):
        """The far hand starts up. The near wrist sweeps through a wider arc."""
        import bpy
        from craft import project

        # Measure the arc about the camera axis. The gate itself shifts
        # sideways so the hand clears the fire beside the staircase.
        shift = bpy.context.scene.camera.data.shift_x
        for n in (0,22,44,161,223,269):
            actor.pose(actor.take.start+n)
            (x,y),(u,v) = [project(arm.wrist) for arm in actor.arms]
            x,u = x+shift,u+shift
            where = (actor.take.index,n,x,y,u,v)
            self.assertTrue(.21<x<.36 and .58<u<.76,where)
            if n in (0,269):
                self.assertTrue(.34<y<.41 and .2<v<.27,where)
                self.assertGreater(y-v,.105,where)
            elif n==22:
                self.assertTrue(.25<y<.31 and v<.24,where)
            else:
                self.assertTrue(.14<y<.22 and .13<v<.2,where)
                self.assertLess(u-x,.38,where)

    def check_footing(self,actor):
        """Check the two levels in the Classic three-quarter view."""
        import bpy
        import numpy as np
        from craft import project
        from mathutils import Vector
        from performance3d import far_foot, sole_points

        shade = far_foot(actor)
        bpy.context.view_layer.update()
        self.assertFalse(shade.visible_shadow)
        near,far = [max(project(actor.root.matrix_world@Vector(v))[1]
                        for v in sole_points(actor,side)) for side in (-1,1)]
        self.assertTrue(.965<near<.99,near)
        self.assertTrue(.13<near-far<.18,(near,far))
        # The darkest shading sits immediately under the rear sole.
        colors = shade.data.color_attributes['Transmission'].data
        y = [project(shade.matrix_world@v.co)[1] for v,c in zip(shade.data.vertices,colors)
             if c.color[0]<.76]
        self.assertTrue(np.isfinite(y).all() and len(y)>50)
        self.assertTrue(min(y)<far<max(y)<far+.025,(min(y),far,max(y)))
        if actor.take.index == 5:
            # Two planted feet can still read as one if the pleated
            # hem covers the rear instep. Project into the shot, including
            # frame 93 of Spell Discovery (seven frames before the pose).
            from skirts import Gown
            gown, = (m for m in actor.outfit.moving if isinstance(m, Gown))

            def screen(points):
                return np.array([project(actor.root.matrix_world@Vector(v)) for v in points])

            # The feet stay planted. Sample the bottom of each sole at
            # fixed columns and follow the moving pleats above them.
            columns = {}
            for side in (-1, 1):
                foot = screen(sole_points(actor, side))
                columns[side] = []
                for u in np.linspace(foot[:, 0].min(), foot[:, 0].max(), 17):
                    sole = foot[np.abs(foot[:, 0]-u)<.008, 1]
                    if sole.size:
                        columns[side].append((u, sole.max()))
            for n in range(actor.take.start, actor.take.count):
                hem = screen(gown.points(n)[-1])
                x, y = hem.T
                dx, dy = (np.roll(hem, -1, axis=0)-hem).T
                for side, sole in columns.items():
                    # A vertical secant can cross several ridges.
                    exposures = []
                    for u, v in sole:
                        meets = (x<u) != (x+dx<u)
                        lowest = (y[meets]+dy[meets]*(u-x[meets])/dx[meets]).max(initial=0.)
                        exposures.append(v-lowest)
                    self.assertGreaterEqual(np.count_nonzero(np.array(exposures)>.014), 6,
                                            (actor.take.role, n, side, exposures))


    def check_goldwork(self,actor):
        """Follow the clavicles through the bow, recoil and chin lift."""
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from filigree import Gorget, Necklace

        kind = Gorget if actor.take.index==2 else Necklace
        piece, = [p for p in actor.outfit.moving if isinstance(p,kind)]
        if kind is Necklace:
            points = piece.centres
            # Kali's chain turns behind the neck inside the earrings.
            # Allow one link width at the edge of the painted silhouette.
            span = np.ptp(points[:, :, 0], axis=1)
            self.assertGreater(span.min(), .12)
            self.assertLess(span.max(), .146)
            pitch = np.linalg.norm(points-np.roll(points,1,axis=1),axis=2)
            self.assertGreater(pitch.min(),.0098)
            self.assertLess(pitch.max(),.011)
            clearance = (.0053,.0065)
            self.check_cape(actor, piece)
        else:
            bands = piece.rest
            heights = np.linalg.norm(np.diff(bands,axis=1),axis=3)
            self.assertGreater(heights.min(),.012)
            self.assertLess(heights.max(),.02)
            points = bands.reshape(len(bands),-1,3)
            clearance = (.0005,.0075)
        self.assertLess(np.linalg.norm(np.diff(points,axis=0),axis=2).max(),.002)
        # Measure signed clearance independently of the fitting rays.
        # Include the clasp and the back of the neck.
        form = actor.figure
        from filigree import skin_at
        if kind is Necklace:
            frames = enumerate(piece.support())
            faces = [tuple(p.vertices) for p in piece.chain.data.polygons]
        else:
            frames = ((n, skin_at(form, piece.faces, n)) for n in range(0, len(points), 3))
        for n, tree in frames:
            if kind is Necklace:
                wire = BVHTree.FromPolygons(piece.points(n), faces)
                self.assertFalse(tree.overlap(wire), (actor.take.role, n))
                if n % 13 == 0:
                    size = piece.steps*piece.bevel
                    for a, b in wire.overlap(wire):
                        self.assertEqual(a//size, b//size, n)
            for point in points[n]:
                at,normal,_,_ = tree.find_nearest(point)
                distance = np.dot(point-np.asarray(at),normal)
                self.assertGreater(distance,clearance[0],n)
                self.assertLess(distance,clearance[1],n)

    def test_kali_train(self):
        """Keep both edges of the cape in frame through the raid and its lead-in."""
        import bpy
        import numpy as np
        from kali import Cape

        previous = None
        for role in ('defend', 'surrender'):
            actor = self.stage(role, 13)
            cape, = (layer for layer in actor.outfit.moving if isinstance(layer, Cape))
            actor.pose(actor.take.start)
            scene = bpy.context.scene
            camera = scene.camera
            self.assertEqual(camera.data.type, 'ORTHO')
            view = np.asarray(camera.matrix_world.inverted() @ actor.root.matrix_world)
            frame = np.array(camera.data.view_frame(scene=scene))
            # The cut after frame 92 must leave the planted feet in place.
            if previous is not None:
                np.testing.assert_allclose(view, previous[0], atol=1.e-6)
                np.testing.assert_allclose(frame, previous[1], atol=1.e-6)
            previous = view, frame
            left, right = frame[:, 0].min(), frame[:, 0].max()
            margin = .01*(right-left)
            for n in range(actor.take.start, actor.take.count):
                panel = cape.points(n)
                for cloth in (panel, *cape.borders(panel)):
                    x = cloth @ view[0, :3] + view[0, 3]
                    self.assertGreater(x.min(), left+margin, (role, n))
                    self.assertLess(x.max(), right-margin, (role, n))

    def check_cape(self, actor, necklace):
        """Inspect the finished dress at the shoulder seam and waist."""
        import bpy
        from mathutils.bvhtree import BVHTree
        from kali import Cape, Girdle
        from skirts import Gown

        cast = actor.outfit
        take = actor.take
        cape, = (v for v in cast.moving if isinstance(v, Cape))
        gown, = (v for v in cast.moving if isinstance(v, Gown))
        belt, = (v for v in cast.moving if isinstance(v, Girdle))
        bodice, = (v for v in actor.root.children if v.name.startswith('Fitted bodice'))
        for arm in actor.arms:
            self.assertEqual(arm.hand.data.materials[0], actor.costume.glove)
        graph = bpy.context.evaluated_depsgraph_get()
        # The folds of the skirt move independently of the chest.
        # Compare finished meshes in the same frame, including the
        # thickness of the binding and the sloping gold belt.
        checks = [(necklace.chain, bodice), (necklace.chain, cast.high_collar),
                  (cast.high_collar, actor.figure.skin), (cape.train, actor.figure.skin),
                  (cape.train, gown.gown), (belt.band, gown.gown)]
        for n in range(take.start, take.count, 17):
            actor.pose(n)
            def shell(ob):
                final = ob.evaluated_get(graph)
                matrix = final.matrix_world
                return BVHTree.FromPolygons([matrix@v.co for v in final.data.vertices],
                                            [tuple(p.vertices) for p in final.data.polygons])
            surfaces = {obj: shell(obj) for obj in {o for pair in checks for o in pair}}
            for a, b in checks:
                self.assertFalse(surfaces[a].overlap(surfaces[b]), (take.role, n, a.name, b.name))

    def check_silver(self, actor, n):
        """Use the individual curled fibres after the cloth and jaw have moved."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree

        graph = bpy.context.evaluated_depsgraph_get()
        for groom, _ in actor.hair.bundles:
            if groom.ob.name.startswith('Beard'):
                # At the outer edge of the cheek a missed ray used to
                # put a whole lock on the ear, some 67 mm behind the eyes.
                self.assertLess(groom.rest[:, 0, 1].max(), .039)
            data = np.empty((groom.particles, groom.samples, 3), np.float32)
            groom.curves.position_data.foreach_get('vector', data.ravel())
            sample = data[::29]
            for panel in actor.yoke.panels:
                body = np.asarray(panel.matrix_world.inverted() @ groom.ob.matrix_world)
                p = sample@body[:3, :3].T+body[:3, 3]
                # Narrow triangles cover every segment along the sampled
                # strands, including the space between control points.
                lines = np.stack((p[:, :-1], p[:, 1:], p[:, :-1]+[.00001, .00002, 0.]), axis=2)
                v = lines.reshape(-1, 3)
                hair = BVHTree.FromPolygons(v, np.arange(len(v)).reshape(-1, 3), all_triangles=True)
                cloth = BVHTree.FromObject(panel, graph)
                self.assertFalse(cloth.overlap(hair), (n, groom.ob.name, panel.name))

    def check_cords(self, actor):
        """A fixed attachment and two independent, constant-length free ends."""
        import numpy as np
        from cincture import Ends, roots
        from contact import check_finish

        take, rope = actor.take, actor.skirt.rope
        a, b = Ends.count
        knots = np.stack([roots(frame) for frame in rope.waist])
        np.testing.assert_allclose(rope.ends[:, [0, a]], knots, atol=1.e-7)
        for cord in np.split(rope.ends, [a], axis=1):
            lengths = np.linalg.norm(np.diff(cord, axis=1), axis=2)
            np.testing.assert_allclose(lengths, Ends.length, atol=.0003)
        tips = rope.ends[take.start:, [a-1, a+b-1]]
        travel = tips-knots[take.start:]
        self.assertLess(travel[:, :, 2].max(), -.332)
        self.assertGreater(np.ptp(travel[:, :, 0], axis=0).min(), .018)
        self.assertGreater(np.ptp(travel[:, 0]-travel[:, 1], axis=0).max(), .013)
        if take.role == 'vortex':
            self.assertLess(np.linalg.norm(tips[-1]-tips[0], axis=1).max(), .002)
            self.assertLess(np.abs(tips[-1]+tips[1]-2.*tips[0]).max(), .001)
        # Include the extreme left and right swings in the final checks
        # against the lined, subdivided fabric, with bevelled end knots.
        frames = {take.start, take.count-1}
        for fn in (np.argmin, np.argmax):
            frames.update(take.start+fn(travel[:, :, 0], axis=0))
        check_finish(actor, sorted(frames))

    def test_merlin_neck(self):
        """The beard should be free to lift without revealing a gap."""
        from blocking import LENGTH
        for role in LENGTH:
            with self.subTest(role=role):
                actor = self.stage(role, 0)
                self.assertIsNone(actor.player.throat)
                self.assertTrue(actor.player.continuous)
                self.check_neck(actor)
                if actor.skirt:
                    self.check_cords(actor)

    def check_cowl(self, actor, n, posed, patch, rim):
        """Only the cloth covers the end of Merlin's neck."""
        import numpy as np
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree
        from surcoat import NECK

        p = actor.take.poses[n]
        if actor.skirt:
            surface = actor.skirt.coat.surface.data
            edge = np.array([v.co for v in surface.vertices[-len(NECK):]])
            border = (edge-np.asarray(p.chest()))@np.asarray(p.spine.to_matrix())
        else:
            cowl, = (o for o in actor.body.children if o.name.startswith('Cowl'))
            border = np.array([v.co for v in cowl.data.vertices[-80:]])+np.asarray(cowl.location)
        # Join in the chest frame. Every point on the turned-in edge of
        # the cloth should be inside the skin, above the end of the mesh.
        chest = (posed@np.asarray(p.neck.to_matrix()).T)*.001*actor.head.scale.x+np.asarray(p.eyes())
        self.assertGreater(border[:, 2].min()-chest[rim, 2].max(), .025, n)
        neck = BVHTree.FromPolygons(chest, patch)
        for point in border:
            near, normal, _, _ = neck.find_nearest(point)
            self.assertLess(normal.dot(Vector(point)-near), -.003, n)
        for a, b in neck.overlap(neck):
            if a < b:
                self.assertTrue(set(patch[a]).intersection(patch[b]), (n, a, b))

    def check_skin_return(self, actor, n):
        """Both cut edges must be hidden, even at the limit of flexion.

        Sample the actual contact key and the active expression together.
        The unused base of the bust is still present in the rest shape.
        Testing against those deleted faces would conceal an open seam.
        """
        import numpy as np
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree

        lead = actor.player
        s = lead.s
        face = lead.face.data
        cut = np.empty(len(face.polygons)*4, np.int32)
        face.polygons.foreach_get('vertices', cut)
        cut = cut.reshape(-1, 4)
        course = lead.contact.courses(s)
        # Extract the free rim at the bottom, excluding the eyelids,
        # ears and mouth. Adjacent quads use an edge twice.
        low = cut[(course[cut] > 115.).any(axis=1)]
        edges = np.column_stack((low.ravel(), np.roll(low,-1,axis=1).ravel()))
        edges, count = np.unique(np.sort(edges,axis=1), axis=0, return_counts=True)
        rim = np.unique(edges[(count==1) & (course[edges].min(axis=1)>132.)])
        self.assertGreater(len(rim), 60)
        posed = np.empty(s.p.shape, np.float32)
        lead.contact.join.data.foreach_get('co', posed.ravel())
        posed *= 1000.
        for name, control in lead.muscles.items():
            if control.value:
                posed += control.value*s.keys[name]
        if lead.contact.robe:
            self.check_cowl(actor, n, posed, cut[(course[cut] > 45.).any(axis=1)], rim)
            return

        body = actor.figure
        chest = body.poses[n]
        p = actor.take.poses[n]
        v = ((body.frames[n]-chest.origin)@chest.spin-np.array(p.eyes()))
        v = v@np.asarray(p.neck.to_matrix())*1000./lead.head.scale.x
        below = (s.orig[:, 2] < -30.) & (s.orig[:, 1] > -3.)
        head = BVHTree.FromPolygons(posed, cut[below[cut].all(axis=1)])
        shoulders = BVHTree.FromPolygons(v, body.faces)

        def depth(tree, point):
            q, normal, _, _ = tree.find_nearest(point)
            return normal.dot(Vector(point)-q)

        for tree, border in ((head, v[body.neck_ring]), (shoulders, posed[rim])):
            self.assertLess(max(depth(tree, point) for point in border), -1., n)
        # The folded-in return is inside the torso. No part outside it
        # may cross another course when the chin approaches the chest.
        patch = cut[(course[cut] > 45.).all(axis=1)]
        neck = BVHTree.FromPolygons(posed, patch)
        for a, b in neck.overlap(neck):
            if a < b and not set(patch[a]).intersection(patch[b]):
                for point in posed[patch[[a,b]]].reshape(-1,3):
                    self.assertLess(depth(shoulders, point), -1., (n, a, b))

    def check_hoops(self, actor, n, layers, folds):
        """Keep the triangular drops outside Sharee's cheeks as she bows."""
        import bpy
        from mathutils.bvhtree import BVHTree
        from portrait.circlets import Earrings

        graph = bpy.context.evaluated_depsgraph_get()
        earrings, = (item for item in actor.player.drape.parts if isinstance(item, Earrings))
        self.assertEqual(len(earrings.pairs), 2)
        for drop, _, side in earrings.pairs:
            hoop, = (o for o in drop.children if o.name.startswith('Triangular drop'))
            mesh = hoop.evaluated_get(graph)
            # Leave out the piercing. Test the free part in the same
            # world frame as the skin and the turned edges of the collar.
            v = mesh.data.vertices
            points = [mesh.matrix_world@p.co for p in v]
            faces = [tuple(p.vertices) for p in mesh.data.polygons
                     if all(v[j].co.z < -.012 for j in p.vertices)]
            self.assertGreater(len(faces), 100)
            metal = BVHTree.FromPolygons(points, faces)
            for name, skin in layers:
                self.assertFalse(metal.overlap(skin), (actor.take.role, n, side, name))
            self.assertFalse(any(metal.overlap(fold) for fold in folds), (actor.take.role, n, side))

    def check_neckwear(self, actor, n):
        """Keep the turned edges clear of the jaw and the clothed shoulder."""
        from clothwork import HangingSleeve
        from filigree import Gorget

        outfit = actor.outfit
        below = [actor.player.face, actor.figure.skin]
        if actor.take.index == 2:
            bands, = (item for item in outfit.moving if isinstance(item, Gorget))
            pieces = bands.rings
        else:
            pieces = outfit.wrap.veils
            sleeves = [s.parts[0] for s in outfit.moving if isinstance(s, HangingSleeve)]
            self.assertEqual(len(sleeves), 2)
            below.extend([outfit.coat, *sleeves])
        layers = [(ob.name, self.surface_tree(ob)[0]) for ob in below]
        folds = [self.surface_tree(ob)[0] for ob in pieces]
        for piece, fabric in zip(pieces, folds):
            for name, underneath in layers:
                where = (actor.take.role, n, piece.name, name)
                self.assertFalse(bool(underneath.overlap(fabric)), where)
        if actor.take.index == 2:
            self.check_hoops(actor, n, layers, folds)
        else:
            pin, = (p for p in outfit.wrap.clasp.children if p.name.startswith('Mount'))
            mount = self.surface_tree(pin)[0]
            self.assertTrue(any(mount.overlap(fold) for fold in folds),
                            (actor.take.role, n, 'loose brooch'))

    def check_neck(self,actor):
        """The last ring of the neck must be inside the animated head."""
        import numpy as np
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree

        lead = actor.player
        sculpt = lead.s
        # Test both faces of the impact and the low, turned head in
        # surrender. Convert body coordinates in metres to the millimetre
        # frame of the sculpt before testing the signed distance.
        take = actor.take
        frames = {take.start, (take.start+take.count)//2, take.count-1}
        if take.index in (0, 2, 4):
            active = range(take.start, take.count)
            def tilt(n):
                return take.poses[n].neck.x
            frames.update((min(active, key=tilt), max(active, key=tilt)))
        if take.role=='surrender':
            frames.add(take.start+25)
        if take.role=='defend':
            frames.update((87,106))
        for n in sorted(frames):
            if lead.continuous:
                actor.pose(n)
                self.check_skin_return(actor, n)
                if take.index == 0:
                    self.check_silver(actor, n)
                if take.index in (2, 4):
                    self.check_neckwear(actor, n)
                continue
            p = take.poses[n]
            if lead.throat is not None:
                attach = lead.throat.points(n)[-64:]-np.array(p.eyes())
            else:
                body = actor.figure
                chest = body.poses[n]
                ring = body.frames[n, body.neck_ring]
                self.assertGreater(len(ring), 12)
                attach = (ring-chest.origin)@chest.spin-np.array(p.eyes())
            attach = attach@np.asarray(p.neck.to_matrix())*1000./lead.head.scale.x
            points = sculpt.p
            if take.index in (3, 8):
                # Sample the rounded join after posing the real neck. The
                # exposed patch behind the ear must not fold over as the
                # head turns. Compare oriented areas in the head frame.
                lead.pose(n)
                contact = lead.contact
                posed = np.empty(sculpt.p.shape, dtype=np.float32)
                contact.join.data.foreach_get('co', posed.ravel())
                points = posed*1000.
                patch = np.asarray(sculpt.faces)
                patch = patch[contact.zone[patch].max(axis=1) > .05]

                def vectors(v):
                    a,b,c,d = np.moveaxis(v[patch],1,0)
                    return np.cross(c-a,d-b)

                base, live = vectors(sculpt.p), vectors(points)
                self.assertGreater(np.abs(points-sculpt.p).max(), 1.)
                self.assertTrue((np.sum(base*live,axis=1) > .05*np.sum(base*base,axis=1)).all(), n)
            jaw = points+sculpt.keys['open']*(.52*p.breath)
            mesh = BVHTree.FromPolygons(jaw,sculpt.faces)
            for point in attach:
                q,normal,_,_ = mesh.find_nearest(point)
                self.assertLess(normal.dot(Vector(point)-q),-1.,(n,point))

    def check_stock(self, actor):
        """Test the inner velvet, its piping and the jaw independently."""
        import bpy
        import numpy as np
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree
        from blocking import LOOK

        take = actor.take
        stock = actor.outfit.stock
        lead = actor.player
        start = LOOK if actor.reply else take.start
        frames = range(start, take.count)
        ids = {start, frames[-1]}
        for get in (lambda n: take.poses[n].neck.x, lambda n: take.poses[n].neck.z):
            ids.update((min(frames, key=get), max(frames, key=get)))
        if actor.reply:
            ids.update(LOOK+j for j in actor.reply.keys.argmax(axis=0))
        if take.role == 'vortex':
            ids.add(104)  # The side approaches the cut edge below the ear.
        graph = bpy.context.evaluated_depsgraph_get()
        faces = [tuple(p.vertices) for p in lead.throat.neck.data.polygons]
        for n in sorted(ids):
            actor.pose(n-LOOK if actor.reply else n)
            edge = stock.points(n)[0]
            wire = np.array([p.co[:3] for p in stock.cord.data.splines[0].points])
            np.testing.assert_allclose(wire[:-2], edge, atol=1.e-6)
            skin = BVHTree.FromPolygons(lead.throat.points(n), faces)
            head = BVHTree.FromObject(lead.face, graph)
            local = actor.head.matrix_world.inverted() @ actor.body.matrix_world
            for point in edge:
                at, normal, _, _ = skin.find_nearest(point)
                clearance = normal.dot(Vector(point)-at)
                self.assertGreater(clearance, .005, n)
                self.assertLess(clearance, .011, n)
                # At an open edge the normal gives the side of the
                # surface. Use the distance to the nearest point on
                # the finished jaw for the radius of the gold piping.
                p = local @ Vector(point)
                at, normal, _, distance = head.find_nearest(p)
                self.assertGreater(normal.dot(p-at), 0., n)
                self.assertGreater(distance*actor.head.scale.x, stock.cord.data.bevel_depth+.0002, n)

    def check_collar(self, actor):
        """The far edge of Tauron's cape must clear his nose in the camera."""
        import bpy
        from mathutils import Vector
        from review import CLOSE_UPS

        # In the orthographic defense shot the gold piping can appear
        # to extend the tip of his nose without touching the face in 3D.
        camera = bpy.context.scene.camera
        p = actor.player.s.p
        tip = Vector(.001*p[p[:,1].argmin()])
        for frame in (110, CLOSE_UPS['recoil'], 126):
            actor.pose(frame)
            view = camera.matrix_world.inverted()
            nose = view @ actor.head.matrix_world @ tip
            braid = actor.outfit.collar_edge.evaluated_get(bpy.context.evaluated_depsgraph_get())
            mesh = braid.to_mesh()
            try:
                m = view @ braid.matrix_world
                distance = min(((m @ v.co)-nose).to_2d().length for v in mesh.vertices)
                self.assertGreater(distance, .020, frame)
            finally:
                braid.to_mesh_clear()

    def check_curls(self, actor):
        """The hairstyle follows the head without sliding at the part."""
        import numpy as np
        from blocking import LOOK
        from regalia import path

        hair, take = actor.hair, actor.take
        start = LOOK if actor.reply else take.start
        skin = actor.player.look.bvh
        self.assertGreaterEqual(len(hair.curls), 3)
        if take.index == 11:
            self.assertLess(actor.player.s.width, 25.)  # half-width in mm
            for braid in hair.braids:
                for frame in braid[start:]:
                    # Test the full envelope of the upper binding at
                    # the ear, including the end of the gold rim.
                    centre = path(frame, 137)[37]*1000.
                    hit, normal, _, _ = skin.find_nearest(centre)
                    self.assertGreater(np.dot(centre-hit, normal), 14.)
        for curl in hair.curls:
            self.assertLess(abs(curl.rest[:, :, 0]).max(), .112)
            if take.role in ('vision', 'vortex'):
                np.testing.assert_allclose(curl.turn[-1], curl.turn[(LOOK if take.role == 'vision'
                                                                    else take.start)-1], atol=1.e-6)
            frames = {start, take.count-1}
            for extreme in (np.argmin, np.argmax):
                frames.update(start+j for j in extreme(curl.turn[start:], axis=0).flat)
            offsets = []
            initial = curl.points(start)[:, -1]
            for n in frames:
                points = curl.points(n)
                np.testing.assert_allclose(points[:, :4], curl.rest[:, :4], atol=1.e-8)
                length = np.linalg.norm(np.diff(points, axis=1), axis=2)
                np.testing.assert_allclose(length, curl.length[:, :, 0], atol=1.e-8)
                tips = points[:, -1]
                offsets.append(np.linalg.norm(tips-initial, axis=1).max())
                if take.index == 13:
                    for tip in tips[::9]*1000.:
                        if tip[1] < 42. and tip[2] < 12.:
                            hit, normal, _, _ = skin.find_nearest(tip)
                            self.assertGreater(np.dot(tip-hit, normal), .65, n)
            if actor.reply:
                self.assertGreater(max(offsets), .00007)
                self.assertLess(max(offsets), .0018)
                np.testing.assert_allclose(curl.points(take.count-1)[:, -1], initial, atol=1.e-6)

    def check_folds(self, actor):
        """Horus's hood and Ariel's crossed wrap below the moving jaw."""
        import bpy
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from filigree import shoulders, skin_at
        from regalia import path

        graph = bpy.context.evaluated_depsgraph_get()
        names = ('Folded hood', 'Mantle') if actor.take.index == 10 else ('Crossed fichu',)
        folds = [BVHTree.FromObject(ob, graph) for ob in actor.body.children
                 if ob.name.startswith(names)]
        self.assertEqual(len(folds), 2)
        braids = actor.take.index == 11
        scale = actor.head.scale.x
        if braids:
            self.assertFalse(folds[0].overlap(folds[1]))
            self.assertEqual(len(actor.hair.braids), 2)
            neck = shoulders(actor.figure)
            u = np.linspace(0., 1., 137)
            # The plait tapers after the last gold ring. Test the
            # swept diameter, including the strand on the outside.
            radius = .0155*scale*np.clip(1.-(u-.8)*3.86, .21, 1.)
        sculpt = actor.player.s
        for n in range(actor.take.start, actor.take.count):
            p = actor.take.poses[n]
            spin, eye, _, _ = p.matrices()
            jaw = sculpt.p+.52*p.breath*sculpt.keys['open']
            skin = BVHTree.FromPolygons((.001*scale*jaw)@spin.T+eye, sculpt.faces)
            for fold in folds:
                self.assertFalse(fold.overlap(skin), n)
            if braids:
                body = skin_at(actor.figure, neck, n)
                for strand_index, strand in enumerate(actor.hair.braids):
                    line = path(strand[n]@spin.T*scale+eye, len(u))
                    for point, r in zip(line, radius):
                        for layer in folds:
                            self.assertGreater(layer.find_nearest(point)[3], r, (n,strand_index,point))
                        hit, normal, _, dist = body.find_nearest(point)
                        self.assertGreater(dist, r, n)
                        if dist < .038:
                            self.assertGreater(np.dot(point-hit, normal), 0., n)

    def check_panels(self, actor):
        """The long ash panels hang outside the legs, clear of the train."""
        import numpy as np
        from mathutils.bvhtree import BVHTree
        from skirts import Greatcoat, Panoply

        panels = [part for part in actor.outfit.moving if isinstance(part, Panoply)]
        self.assertCountEqual([part.side for part in panels], [-1, 1])
        cloak, = [part for part in actor.outfit.moving if isinstance(part, Greatcoat)]
        figure = actor.figure
        for n in range(actor.take.start, actor.take.count, 7):
            body = BVHTree.FromPolygons(figure.frames[n], figure.faces)
            train = BVHTree.FromPolygons(cloak.points(n).reshape(-1, 3),
                                          [tuple(f.vertices) for f in cloak.train.data.polygons])
            for panel in panels:
                v = panel.points(n)
                self.assertGreater(v[:, :, 2].min(), .112)
                free = [tuple(f.vertices) for f in panel.shell.data.polygons
                        if min(f.vertices) >= v.shape[1]*5]
                silk = BVHTree.FromPolygons(v.reshape(-1, 3), free)
                self.assertFalse(silk.overlap(body) or silk.overlap(train), (n, panel.side))
                arm = panel.sleeve.forms(n)[0][15:55]
                gap = np.linalg.norm(arm-v[0, :, None], axis=-1)
                self.assertLess(gap.min(axis=1).max(), .009, (n, panel.side))

    def check_coat(self,actor):
        import numpy as np
        from clothwork import PaddedSleeve
        from skirts import Peplum, Swallowtail

        # Check the upper arm against the inside of the scarlet collar,
        # the two silk tips on the floor, and the short blue skirt over
        # the moving pleats. All three are most visible in the bow.
        take = actor.take
        for part in actor.outfit.moving:
            if isinstance(part,Swallowtail):
                floor = np.stack([part.points(n)[-1] for n in range(take.count)])
                self.assertGreaterEqual(floor[:,:,2].min(),0.)
                self.assertLess(floor[:,:,2].min(axis=1).max(),.012)
                self.assertLess(np.linalg.norm(np.diff(floor,axis=0),axis=2).max(),.006)
            if isinstance(part,PaddedSleeve):
                for n,p in enumerate(actor.figure.poses):
                    cap = part.forms(n)[0][part.arc<.195]
                    x,y,z = ((cap-p.origin)@p.spin).reshape(-1,3).T
                    inside = (z>=1.496)&(abs(y-.016)<.143)
                    if inside.any():
                        radius = np.hypot(x[inside],y[inside]-.016)
                        self.assertGreater(radius.min(),.184,(n,part.side))
            if isinstance(part,Peplum):
                for n in range(0,take.count,5):
                    part.gown.pose(n)
                    net,_ = part.forms()
                    skirt = part.gown.form[2:10]
                    axis = skirt[:,:,:2]-skirt[:,:,:2].mean(axis=1,keepdims=True)
                    axis /= np.linalg.norm(axis,axis=2,keepdims=True)
                    gap = np.sum((net-skirt)[:,:,:2]*axis,axis=2)
                    self.assertGreater(gap.min(),.006,n)
                    self.assertLess(gap.max(),.04,n)

    def test_standing(self):
        """Check the actual skinned body through the bow and both loops."""
        import numpy as np
        from blocking import LENGTH, LOOK
        from craft import project
        from wardrobe import STANDING

        for wizard in STANDING:
            guard = None
            for role in LENGTH:
                with self.subTest(wizard=wizard, role=role):
                    actor = self.stage(role,wizard)
                    form,take = actor.figure,actor.take
                    self.assertIsNone(actor.skirt)
                    self.assertIsNone(actor.cloak)
                    self.assertIsNotNone(actor.outfit)
                    self.assertIsNotNone(form)
                    near,far = actor.arms
                    holding = wizard==12 and role in ('study','summon','vortex')
                    self.assertEqual(near.knife is not None,holding)
                    self.assertIsNone(far.knife)
                    if wizard==1:
                        self.check_pelt(actor)
                    if wizard==1 and role!='vision':
                        self.check_belt(actor)
                        self.check_arm_plumes(actor)
                    if wizard==9:
                        self.check_wings(actor)
                        self.check_beadwork(actor)
                        self.check_forelocks(actor)
                    if wizard in (2,13):
                        self.check_goldwork(actor)
                    if wizard in (1,2,3,4,5,8,9,10,11,12,13):
                        self.check_neck(actor)
                    if wizard in (10,11):
                        self.check_folds(actor)
                    if wizard in (11, 13):
                        self.check_curls(actor)
                    if wizard==4:
                        self.check_sword(actor)
                    if wizard == 8:
                        self.check_stock(actor)
                        if role != 'vision':
                            self.check_panels(actor)
                    if wizard==8 and role=='defend':
                        self.check_collar(actor)
                    if wizard in (3,8,11) and role in ('defend','surrender'):
                        self.check_coat(actor)
                    if wizard in (2,3,4,10) and role in ('defend','surrender'):
                        self.check_wrap(actor)
                    if wizard in (9,12) and role!='vision':
                        self.check_wrap(actor)
                    if wizard==12:
                        actor.pose(take.start)
                        self.check_pectoral(actor)
                        if role!='vision':
                            self.check_sandals(actor)
                    np.testing.assert_allclose(form.weights.sum(axis=1),1.,atol=1.e-6)
                    self.assertTrue(np.isfinite(form.frames).all())
                    self.assertLess(np.max(np.linalg.norm(np.diff(form.frames,axis=0),axis=2)),.113)
                    # Both feet are planted independently, including during
                    # the forward lunge. Sample the skin inside each shoe.
                    for side in (-1,1):
                        sole = (form.source[:,0]*side>0.) & (form.source[:,2]<.025)
                        points = form.frames[:,sole]
                        self.assertGreater(points.shape[1],12)
                        self.assertLess(np.abs(points-points[:1]).max(),1.e-6)
                        self.assertGreaterEqual(points[:,:,2].min(),-.0001)
                        self.assertLess(points[:,:,2].min(),.014)
                    if take.ritual and wizard!=6:
                        self.check_footing(actor)
                    if role=='defend':
                        guard = form.frames[:93].copy()
                    if role=='surrender':
                        np.testing.assert_allclose(form.frames[:take.start],guard,atol=.00001)
                    if role in ('vision','vortex'):
                        seam = LOOK if role=='vision' else take.start
                        np.testing.assert_allclose(form.frames[seam-1],form.frames[-1],atol=1.e-6)
                    if role=='vortex':
                        self.check_raised_hands(actor)
                    marks = []
                    for n in (0,LENGTH[role]//2,LENGTH[role]-1):
                        actor.pose(take.start+n)
                        if holding:
                            self.assertEqual(near.curl.value,1.)
                        marks.append(project(actor.mark))
                    if holding:
                        self.check_grip(near)
                        self.check_wrist(actor,near)
                        self.check_wrist(actor,far)
                    self.assertTrue(np.isfinite(marks).all())
                    if role=='cast':
                        self.check_discharge(actor)
                    if role=='study':
                        self.assertGreater(marks[0][1]-marks[-1][1],.18)
                    if role=='summon':
                        actor.pose(64)
                        x,y = project(actor.mark)
                        self.assertTrue(.64<x<.95)
                        self.assertGreater(marks[0][1]-y,.16)
                        self.assertGreater(marks[-1][1]-y,.14)

    def test_plumes(self):
        import bpy
        import numpy as np
        actor = self.stage('study', 12)
        fan, = actor.player.drape.parts
        self.assertEqual(len(fan.drops),2)
        for _,directions in fan.drops:
            self.assertEqual(len(directions),actor.take.count)
            self.assertTrue(np.isfinite(directions).all())
            self.assertGreater(np.ptp(directions[:,0]),.05)
        self.assertEqual(len(fan.response), actor.take.count)
        self.assertTrue(np.isfinite(fan.response).all())
        self.assertGreater(np.ptp(fan.response), .01)
        actor.pose(193)
        tip = fan.tips[0][0]
        high = tip.rotation_euler.copy()
        actor.pose(5)
        self.assertNotEqual(tip.rotation_euler, high)
        actor.pose(193)
        np.testing.assert_array_equal(tuple(tip.rotation_euler), tuple(high))

        # The centre plume comes closest to the edge during the opening
        # nod. Check the curved vanes, not just the quill attachment points.
        scene = bpy.context.scene
        cam = scene.camera
        matrix = cam.calc_matrix_camera(bpy.context.evaluated_depsgraph_get(),
                                        x=scene.render.resolution_x, y=scene.render.resolution_y)
        to_camera = matrix @ cam.matrix_world.inverted()
        vanes = [obj for root, *_ in fan.tips for obj in root.children if obj.type == 'MESH']
        self.assertTrue(vanes)
        for n in (0, 2, 5, 193):
            actor.pose(n)
            clip = (to_camera @ obj.matrix_world @ vertex.co.to_4d()
                    for obj in vanes for vertex in obj.data.vertices)
            margin = min(.5*(1-pt.y/pt.w) for pt in clip)
            self.assertGreater(margin, .008, f'Feathers cropped at exposure {n}')

    def test_loop(self):
        import bpy
        import numpy as np
        from blocking import BREATH, FPS, LENGTH, LOOK, SETTLE, Take
        from craft import project

        # The whole pose, including the eyes and wind load, is periodic
        # during the overlap where the simulation returns to the breath.
        self.assertEqual(LENGTH['vision'],LOOK+BREATH)
        for wizard in range(14):
            with self.subTest(wizard=wizard):
                take = Take('vision',wizard)
                for n in range(LOOK-SETTLE, LOOK+1):
                    start = take.place(n/FPS)
                    end = take.place((n+BREATH)/FPS)
                    for name in vars(start):
                        a = np.asarray(getattr(start,name))
                        for candidate in (end, take.poses[n]):
                            b = np.asarray(getattr(candidate,name))
                            np.testing.assert_allclose(a,b,atol=1.e-6)
        for wizard in range(14):
            actor = self.stage('vision',wizard)
            take = actor.take
            if wizard in (0,3):
                self.check_guides(actor)
            if wizard==1:
                # Both horns must clear the *round* portal even while
                # Raven tips his head forward on the first blink.
                cam = bpy.context.scene.camera
                self.assertEqual(cam.data.type,'ORTHO')
                horns = [ob for ob in actor.head.children if ob.name.startswith('Bison horn')]
                self.assertEqual(len(horns),2)
                tips = [np.array([(*v.co,1.) for v in ob.data.vertices]) for ob in horns]
                for n in range(take.count):
                    actor.pose(n)
                    view = np.asarray(cam.matrix_world.inverted())[:2]
                    for ob,points in zip(horns,tips):
                        xy = points@(view@np.asarray(ob.matrix_world)).T
                        self.assertLess(np.linalg.norm(xy,axis=1).max(),.49*cam.data.ortho_scale,n)
            if wizard==9:
                # Freya starts nearly face-on. The front of her throat
                # used to reach the corners of the smile before the turn.
                # In head space, check the whole band behind the jaw.
                form = actor.figure
                bound = (form.neutral[:,2]>1.39) & (np.abs(form.neutral[:,0])<.14)
                for n,p in enumerate(take.poses):
                    pose = form.poses[n]
                    throat = (form.frames[n,bound]-pose.origin)@pose.spin
                    local = (throat-p.eyes())@np.asarray(p.neck.to_matrix())
                    local /= np.asarray(actor.head.scale)
                    jaw = local[(-.104<local[:,2]) & (local[:,2]<-.074)]
                    self.assertGreater(len(jaw),0)
                    self.assertGreater(jaw[:,1].min(),.02,n)
            motion = [actor.figure.frames] if actor.figure else [s.move for s in actor.arms]
            if actor.hair:
                motion.extend(m for ob,m in actor.hair.bundles)
            # Check distances in metres on the animated surfaces. The
            # spring controls themselves include dimensionless wind load.
            if wizard==6:
                motion.append([actor.outfit.points(n) for n in range(take.count)])
            elif wizard==7:
                from pinions import Wing, Tail
                for part in actor.outfit.parts:
                    if isinstance(part,Wing):
                        motion.append([np.concatenate([v.reshape(-1,3) for v in part.forms(n)])
                                       for n in range(take.count)])
                    if isinstance(part,Tail):
                        motion.append([part.points(n) for n in range(take.count)])
            elif wizard:
                if wizard in (1,9,12):
                    part, = actor.player.drape.parts
                    self.assertTrue(hasattr(part, 'swing' if wizard==9 else 'response'))
                for part in actor.player.drape.parts:
                    motion.extend(m for _,m,_ in getattr(part,'pairs',()))
                    for name in ('gravity','sway','response','swing'):
                        if hasattr(part,name):
                            motion.append(getattr(part,name))
            for track in motion:
                track = np.asarray(track)
                self.assertEqual(len(track),take.count)
                self.assertTrue(np.isfinite(track).all())
                np.testing.assert_allclose(track[-1],track[LOOK-1],atol=1.e-6)
                self.assertLess(np.max(abs(track[-1]-track[LOOK])),.017,(wizard,track.shape))
            actor.pose(LOOK)
            self.assertLess(np.linalg.norm(np.array(project(actor.head))-.5),.182)
            if wizard==6:
                before=actor.player.creature.eyes[0].scale.z
                actor.pose(10)
                self.assertLess(actor.player.creature.eyes[0].scale.z,before-.23)
            elif wizard==7:
                eye=actor.player.creature.eyes[0]
                def gap():
                    return abs(eye.lids[0].data.vertices[24].co.z-eye.lids[1].data.vertices[24].co.z)
                self.assertGreater(gap(),.01)
                actor.pose(10)
                self.assertLess(gap(),.0001)
            else:
                for n in (10,LOOK):
                    actor.pose(n)
                    blink=actor.player.muscles['blink'].value
                    self.assertTrue(blink>.88 if n==10 else blink<.1)
                    self.assertTrue(actor.player.fibres)
                    for key,muscle in actor.player.fibres:
                        self.assertAlmostEqual(key.value,actor.player.muscles[muscle].value)

    def test_invocation(self):
        import numpy as np
        from blocking import FPS, LENGTH, SETTLE

        actor = self.stage('vortex')
        t = actor.take
        self.assertEqual(LENGTH['vortex']*2,540)
        self.assertEqual(t.start,SETTLE)
        for n in range(t.start+1):
            a,b = [t.place(i/FPS) for i in (n,n+LENGTH['vortex'])]
            for name in vars(a):
                np.testing.assert_allclose(np.asarray(getattr(a,name)),np.asarray(getattr(b,name)),atol=1.e-6)
        # The draped train and loose cuffs should come to the same place
        # as the last frame of the warm-up before beginning another turn.
        for frames in [actor.skirt.frames, *(arm.move for arm in actor.arms),
                       *(guide for _,guide in actor.hair.bundles)]:
            np.testing.assert_allclose(frames[t.start-1],frames[-1],atol=1.e-6)
            self.assertLess(np.abs(frames[t.start]-frames[-1]).max(),.035)
        self.check_raised_hands(actor)

    def test_summon(self):
        import numpy as np
        from craft import project

        actor = self.stage('summon')
        self.check_guides(actor)
        self.check_instep(actor)
        # The hand starts low, reaches full height when the guest clears
        # the circle at tick 128, and settles for the short version too.
        marks = []
        for n in (0, 15, 40, 64, 100, 150, 175, 200):
            actor.pose(n)
            marks.append(project(actor.mark))
        x,y = np.asarray(marks).T
        self.assertTrue((.64 < x).all() and (x < .95).all(), x)
        self.assertLess(y[3], y[0]-.16, y)
        self.assertAlmostEqual(y[0],y[-1],delta=.127)
        # Evaluate both sleeve hems against the paving in world space.
        for n, pose in enumerate(actor.take.poses):
            up = np.asarray(pose.spine.to_matrix())[2]
            for arm in actor.arms:
                bottom = (arm.cloth(n) @ up).min()+pose.chest()[2]
                self.assertGreater(bottom, .018, (arm.side,n,bottom))

    def test_offering(self):
        import numpy as np
        from craft import project
        actor = self.stage('study')
        self.check_guides(actor)
        self.check_instep(actor)
        # The short cheek locks merge into the pointed beard well above
        # the rope. The longer jaw guides narrow towards the tip.
        beard = actor.hair.bundles[1][0].rest
        lengths = np.linalg.norm(np.diff(beard,axis=1),axis=2).sum(axis=1)
        self.assertGreater((lengths<.14).sum(),30)
        self.assertGreater((lengths>.16).sum(),30)
        self.assertLess(lengths.max(),.21)
        chin = beard[beard[:,-1,2]<-.19]
        self.assertGreater(len(chin),40)
        self.assertLess(abs(chin[:,-1,0]).max(),.027)
        self.assertIsNone(actor.skirt.coat.brooch)
        self.assertIsNotNone(actor.skirt.rope)
        self.assertIsNone(actor.player.drape)
        for n, pose in enumerate(actor.take.poses):
            up = np.asarray(pose.spine.to_matrix())[2]
            for arm in actor.arms:
                bottom = (arm.cloth(n) @ up).min()+pose.chest()[2]
                self.assertGreater(bottom, .018, (arm.side,n,bottom))
        actor.pose(7)
        early = project(actor.mark)
        actor.pose(193)
        high = project(actor.mark)
        self.assertGreater(early[1]-high[1], .18)
        self.assertTrue(.66 < high[0] < .89)
        self.assertTrue(.05 < high[1] < .18)


if __name__ == '__main__':
    unittest.main()
