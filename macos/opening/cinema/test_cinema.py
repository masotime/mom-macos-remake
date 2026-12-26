"""Run from this directory or use unittest discovery. No private game files."""
import os
import unittest

from edit import FPS, SHOTS, TOTAL, flash, parse_range, staff


class Cut(unittest.TestCase):
    def test_schedule(self):
        self.assertEqual(TOTAL, 2155)
        self.assertEqual(FPS, 30)
        self.assertEqual([s.start for s in SHOTS.values()],
                         [0, 194, 357, 616, 719, 849, 1024, 1149, 1314, 1481, 1662, 1818, 1883])
        self.assertEqual(SHOTS[13].start + SHOTS[13].count, TOTAL)
        self.assertEqual([len(s.exposures) for s in SHOTS.values()],
                         [15, 12, 30, 18, 25, 32, 24, 32, 30, 37, 30, 13, 32])
        for s in SHOTS.values():
            for i, start in enumerate(s.exposures):
                self.assertEqual(s.exposure(start), i)
                self.assertEqual(s.exposure(start-1), i-1)
            self.assertEqual(s.exposure(s.count-1), len(s.exposures)-1)

    def test_score_marks(self):
        from edit import (TITLE_GLINT, STAFF_ARC, TURRET_HIT, WARD_HIT,
                          FIRST_PASS, SECOND_PASS, LAST_HIT)
        # The XMI clock has four ticks per picture. Compare against the
        # actual attack ticks so even a half-picture tie stays exact.
        for shot, f, tick in (
            (3, TITLE_GLINT, 1883), (4, 0, 2462), (5, 0, 2876), (6, 0, 3396),
            (7, 0, 4098), (8, 0, 4595), (8, STAFF_ARC, 5095), (9, 0, 5256),
            (9, 15, 5316), (9, TURRET_HIT, 5460), (10, 0, 5926), (11, 0, 6646),
            (11, WARD_HIT, 6756), (12, 0, 7273), (13, 0, 7532),
            (13, FIRST_PASS, 7753), (13, SECOND_PASS, 7975), (13, LAST_HIT, 8233),
        ):
            self.assertLessEqual(abs(4*(SHOTS[shot].start+f)-tick), 2, (shot, f))
        self.assertGreaterEqual(4*TOTAL-8319, 300)

        # Corresponding Classic images in the recovery player and the viewer.
        # Thunder starts on the first trace of the bolt above the turret.
        for shot, exposure, marker in (
            (8, 26, STAFF_ARC), (9, 3, 15), (9, 9, TURRET_HIT-4),
            (9, 10, TURRET_HIT), (11, 7, WARD_HIT),
            (13, 11, FIRST_PASS), (13, 19, SECOND_PASS), (13, 30, LAST_HIT),
        ):
            self.assertEqual(SHOTS[shot].exposures[exposure], marker)

    def test_performance(self):
        from performance import PHRASES, mouth

        for n, keys in PHRASES.items():
            self.assertTrue(all(b[0] > a[0] for a, b in zip(keys, keys[1:])))
        for n in (5, 6, 7, 8, 10, 12):
            for frame in SHOTS[n].frames():
                self.assertTrue(all(0. <= v <= 1. for v in mouth(n, frame)))

        # Mouth closures and accented vowels against the dialogue and
        # incantation. These are local frame numbers, not exposure indices.
        for n, closed, vowels in (
            (5, [15, 75, 91], [5, 22, 80, 96]),
            (6, [45, 91], [70, 85, 122]),
            (7, [0, 27, 59], [5, 17, 35, 62, 104]),
            (8, [6, 58, 92, 120], [22, 44, 70, 85, 96, 114]),
            (10, [1, 71, 101], [17, 36, 51, 86, 112]),
            (12, [0], [17, 59]),
        ):
            for frame in closed:
                self.assertLess(mouth(n, frame)[0], .105, (n, frame))
            for frame in vowels:
                self.assertGreater(mouth(n, frame)[0], .36, (n, frame))
        self.assertLess(mouth(12, 43)[0], .32)
        self.assertEqual(max(SHOTS[8].frames(), key=lambda f: mouth(8, f)[0]), 114)

    def test_brow_performance(self):
        from performance import challenge
        for shot in (5, 8):
            for axis in zip(*(challenge(shot, f) for f in SHOTS[shot].frames())):
                self.assertGreaterEqual(min(axis), 0.)
                self.assertLessEqual(max(axis), 1.)
                self.assertGreater(max(axis)-min(axis), .45)
                self.assertLess(max(abs(b-a) for a, b in zip(axis, axis[1:])), .115)
        self.assertGreater(challenge(8, 114)[0], .97)
        with self.assertRaises(ValueError):
            challenge(12, 0)

    def test_frame_spec(self):
        shot = SHOTS[8]
        self.assertEqual(parse_range('0,122:133:5,-1', shot), [0, 122, 127, 132, 164])
        with self.assertRaises(IndexError):
            parse_range('165', shot)
        with self.assertRaises(ValueError):
            parse_range('9:3', shot)

    def test_baked_fades(self):
        from edit import fade
        for n, shot in SHOTS.items():
            profile = [fade(shot, i) for i in shot.frames()]
            self.assertTrue(0 <= min(profile) <= max(profile) == 1.)
            if n <= 3:
                self.assertEqual((profile[0], profile[-1]), (0., 0.))
                self.assertEqual(profile.index(1.), (84, 81, 78)[n-1])
                self.assertEqual(profile[shot.exposures[-1]], 1.)
                self.assertEqual(sorted(profile[:80]), profile[:80])
                self.assertEqual(sorted(profile[-35:], reverse=True), profile[-35:])
            elif n == 13:
                self.assertEqual(min(profile[:200]), 1.)
                self.assertEqual(profile[234], .5)
                self.assertEqual(profile[-3:], [0., 0., 0.])
            else:
                self.assertEqual(min(profile), 1.)

    def test_outlines(self):
        from lettering import contours, GLYPHS, TECH, CAPTION
        for title, alphabet in (("MasterofMAGIC", GLYPHS), ("SIMTEX", TECH), ("SOFTWARE", CAPTION)):
            for letter in title:
                width, path = alphabet[letter]
                curves = contours(path)
                self.assertGreater(width, 0)
                self.assertEqual(len(curves), 2 if letter in 'AaoeOR' else 1)
                self.assertTrue(all(len(c) >= 3 for c in curves))
        with self.assertRaises(ValueError):
            contours("M2 5 L5 5 L5 15")

    def test_counterattack(self):
        from edit import THROWS, tracer, ward
        for path in THROWS:
            self.assertIsNone(tracer(path[0][0]-1, path))
            for f, *xyz in path:
                self.assertEqual(tracer(f, path), tuple(xyz))
            self.assertIsNone(tracer(path[-1][0]+1, path))
            for a, b in zip(path, path[1:]):
                for f in range(a[0], b[0]):
                    for u, v, x in zip(a[1:], b[1:], tracer(f, path)):
                        self.assertTrue(min(u, v) <= x <= max(u, v))
        self.assertGreater(tracer(55, THROWS[0])[0], .9)
        self.assertLess(tracer(111, THROWS[1])[0], .1)
        self.assertGreater(tracer(175, THROWS[2])[2], 1.)
        self.assertGreater(ward(27), .88)
        self.assertEqual(ward(149), 0.)

    def test_discharge(self):
        self.assertEqual(staff(0), 0.)
        self.assertLess(staff(96), .05)
        self.assertGreater(staff(131), 1.)
        self.assertLess(staff(159), staff(131))
        self.assertEqual(flash(-5), 0.)
        self.assertGreater(flash(0), flash(5))
        self.assertLess(flash(60), .005)


@unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs Blender')
class Collapse(unittest.TestCase):
    def test_release_and_landing(self):
        import bpy
        import numpy as np
        from edit import TURRET_HIT
        from keep import Fabric, battlement
        from valley import escarpment, terrain
        self.assertTrue(bpy.app.build_options.bullet)
        breach = battlement(9, Fabric())
        escarpment(90., 128.)
        breach.bake(9)
        self.assertEqual(list(breach.samples), list(range(TURRET_HIT+1, SHOTS[9].count)))
        paths = np.array([[tuple(p.translation) for p in positions]
                          for positions in breach.samples.values()])
        self.assertEqual(paths.shape[1], 208)
        self.assertTrue(np.isfinite(paths).all())
        # The removed upper gallery mustn't remain as an invisible collider.
        self.assertGreater(np.median((paths[1]-paths[0])[:, 2]*FPS), 2.)
        self.assertLess(paths[-1, :, 2].max(), 7.)
        x, y, z = paths[-1].T
        offset = breach.broken.matrix_world.translation
        ground = terrain(x+offset.x, y+offset.y)
        self.assertGreater(np.min(z-ground), -.2)
        self.assertGreater(np.count_nonzero(abs(z-ground) < .7), 120)
        # Some pieces settle early, others keep rolling into the cut.
        speed = np.linalg.norm(paths[-1]-paths[-2], axis=1)*FPS
        self.assertGreater(np.count_nonzero(speed < .04), 20)
        self.assertGreater(np.count_nonzero(speed > .4), 40)
        # Out-of-order frame requests don't depend on the last frame rendered.
        breach.move(SHOTS[9].count-1)
        breach.move(TURRET_HIT)
        self.assertTrue(all(ob.hide_render for ob, *_ in breach.fall))
        breach.move(TURRET_HIT+1)
        for (ob, *_), position in zip(breach.fall, paths[0]):
            self.assertFalse(ob.hide_render)
            np.testing.assert_allclose(ob.location, position, atol=1e-5)


class Wardrobe(unittest.TestCase):
    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs Blender')
    def test_merlin_facings(self):
        import bpy  # Register mathutils when running this test in isolation.
        from balcony import robe
        from craft import link

        body = link('Balcony costume')
        cloth, lining, facing = robe(body)
        self.assertGreater(cloth.diffuse_color[2], cloth.diffuse_color[1])
        for fabric in (lining, facing):
            self.assertGreater(fabric.diffuse_color[1], fabric.diffuse_color[2])
        lapels = [o for o in body.children if o.name.startswith('Lapel')]
        self.assertEqual(len(lapels), 2)
        for roll in lapels:
            # A separate tube disappeared into the blue fold above the
            # chest. Follow the actual green faces all the way to the neck.
            data = roll.data
            green = [p for p in data.polygons if data.materials[p.material_index] == facing]
            self.assertGreater(max(p.center.z for p in green), 1.51)
            self.assertLess(min(p.center.z for p in green), .21)
            front = [p for p in green if 1.1 < p.center.z < 1.41]
            self.assertTrue(front)
            self.assertTrue(all(p.normal.y < 0 for p in front))

    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs the Blender base mesh')
    def test_follicles_follow_the_performance(self):
        from pathlib import Path
        import numpy as np
        from craft import link
        from faces import Face, head_transform
        from hairfall import ROOTS, solve
        elder = Face(Path(os.environ['MOM_CINEMA_BASE']), link('Speaker'), elder=True)
        self.assertTrue(elder.beard)
        rest = np.array(elder.fall.guides)*.001
        self.assertEqual(rest.shape, (68, 9, 3))
        self.assertEqual(sum(len(t[0]) for t in elder.fall.targets), len(rest)*30)
        splines, indices, original, _ = elder.fall.targets[0]
        for shot in (6, 7, 10):
            readings = []
            for i in SHOTS[shot].frames():
                elder.perform(shot, i)
                # Check a real render curve, including a later seek backwards.
                line = np.array([p.co[:3] for p in splines[0].points])
                np.testing.assert_allclose(line, original[0, :, :3]+elder.fall.moves[i, indices[0]],
                                           atol=1e-7)
                if i == 11:
                    snapshot = line
                for key, name in elder.beard:
                    if name != 'trail':
                        self.assertAlmostEqual(key.value, elder.muscle[name].value)
                    else:
                        tail = key.value
                readings.append((elder.muscle['open'].value, tail))
            moves = elder.fall.moves
            np.testing.assert_array_equal(moves[:, :, :ROOTS], 0.)
            strain = (np.linalg.norm(np.diff(rest+moves, axis=2), axis=-1)
                      / np.linalg.norm(np.diff(rest, axis=1), axis=-1))
            self.assertLess(np.max(abs(strain-1.)), .04)
            travel = np.linalg.norm(np.diff(moves, axis=0), axis=-1)
            self.assertLess(travel.max(), .052 if shot == 6 else .018)
            self.assertGreater(np.ptp(moves[:, :, -1], axis=0).mean(), .003)
            elder.perform(shot, 11)
            np.testing.assert_array_equal([p.co[:3] for p in splines[0].points], snapshot)
            if shot == 7:
                # Same performance with gravity disabled. The free tips should
                # hang visibly lower in the actual dialogue shot.
                zero = solve(rest, shot, head_transform, gravity=0.)
                self.assertGreater(np.median((zero-rest-moves)[:, :, -1, 2]), .04)
            if shot != 6:
                jaw, tail = np.array(readings).T
                self.assertGreater(jaw.max(), .4)
                self.assertLess(abs(np.diff(tail)).max(), abs(np.diff(jaw)).max())
                self.assertAlmostEqual(next(key.value for key, name in elder.beard
                                            if name == 'trail'), tail[11])

    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs the Blender base mesh')
    def test_challenger_expression(self):
        from pathlib import Path
        from craft import link
        from faces import Face
        from performance import challenge
        actor = Face(Path(os.environ['MOM_CINEMA_BASE']), link('Test'), hostile=True)
        self.assertTrue(actor.frown)
        for shot, frames in ((5, (22, 31, 45, 95)), (8, (36, 114, 125))):
            for frame in frames:
                actor.perform(shot, frame)
                press, lift = challenge(shot, frame)
                for a, b in actor.frown:
                    self.assertAlmostEqual(a.value, press, places=6)
                    self.assertAlmostEqual(b.value, lift, places=6)
                self.assertAlmostEqual(actor.muscle['gather'].value, press, places=6)

    def test_speaking_gestures(self):
        import math
        from performance import attitude
        for shot in (5, 7, 8, 10):
            poses = [attitude(shot, i/FPS) for i in SHOTS[shot].frames()]
            for angle in zip(*(angles for angles, _ in poses)):
                arc = sum(abs(y-x) for x, y in zip(angle, angle[1:]))
                self.assertLess(math.degrees(max(angle)-min(angle)), 1.6, shot)
                self.assertLess(math.degrees(arc), 2.5, shot)
            self.assertTrue(all(recoil == 0 for _, recoil in poses))
        self.assertGreater(attitude(12, 1.9)[1], .01)

    def test_gravity_and_reach(self):
        import numpy as np
        from drape import casting_arm, cloth, hanging_sleeve

        for side in (-1, 1):
            motion = cloth(side, 55)
            # Pinned support, settled preroll and a little inertial travel.
            np.testing.assert_array_equal(motion[:, 0], 0.)
            self.assertLess(np.max(abs(motion[0]-motion[1])), .0001)
            self.assertGreater(np.max(abs(motion[:, -1, -1, :2])), .001)
            self.assertLess(np.max(abs(np.diff(motion, axis=0))), .001)
            for i in SHOTS[10].frames():
                t = i/FPS
                shoulder, elbow, wrist, _, _ = casting_arm(side, t)
                self.assertAlmostEqual(np.linalg.norm(elbow-shoulder), .342)
                self.assertAlmostEqual(np.linalg.norm(wrist-elbow), .306)
                centers, rings = hanging_sleeve(side, t, 55, 72, 8)
                lip = centers[-1]+rings[-1]
                fall = lip[18]-lip[54]
                self.assertTrue(-.49 < fall[2] < -.43, (side, i))
                self.assertLess(np.linalg.norm(fall[:2]), .043, (side, i))

    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs Blender')
    def test_collar_and_stitching_stay_pinned(self):
        import numpy as np
        from challenger import hood
        from craft import link
        body = link('Shoulder test')
        move = hood(body, None, None, None)
        panels = body.children[0].children

        def points():
            vertices = []
            for panel in panels:
                pts = panel.data.vertices if panel.type == 'MESH' else panel.data.splines[0].points
                vertices.extend(tuple(p.co)[:3] for p in pts)
            return np.array(vertices)
        rest = points()
        self.assertGreater(len(rest[rest[:, 2] < -.14]), 20)
        for shot in (4, 5, 8, 12):
            move(shot, 0.)
            first = points()
            move(shot, (SHOTS[shot].count-1)/FPS)
            last = points()
            fixed = rest[:, 2] < -.14
            np.testing.assert_array_equal(last[fixed], rest[fixed])
            self.assertGreater(np.max(abs(last-first)), .0001)
            move(shot, 0.)
            np.testing.assert_array_equal(first, points())

    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs the Blender base mesh')
    def test_hood_fit(self):
        import bpy
        from pathlib import Path
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree
        from challenger import hood
        from craft import link
        from faces import Face, head_transform

        body = link('Hood test')
        move = hood(body, None, None, None)
        panels = body.children[0].children
        cloth = next(p for p in panels if p.type == 'MESH')
        threads = [p.data.splines[0] for p in panels if p.name.startswith('Twined laurel')]
        self.assertEqual(len(threads), 2)
        face = Face(Path(os.environ['MOM_CINEMA_BASE']), body, close=True)
        parts = [p for p in face.head.children if p.name.startswith(('Countenance', 'Hair cap', 'Nape'))]
        self.assertEqual(len(parts), 3)
        for shot in (4, 5, 8, 12):
            for frame in SHOTS[shot].frames():
                move(shot, frame/FPS)
                if shot == 4:
                    face.head.rotation_euler, face.head.location = head_transform(shot, frame/FPS)
                else:
                    face.perform(shot, frame)
                bpy.context.view_layer.update()
                deps = bpy.context.evaluated_depsgraph_get()
                silk = BVHTree.FromObject(cloth, deps)
                if silk.overlap(silk):
                    self.fail(f'Lining intersects itself in shot {shot} frame {frame}')
                # The centre of each thread should stay within its own radius of the cloth.
                gap = max(silk.find_nearest(Vector(p.co[:3]))[3] for s in threads for p in s.points)
                self.assertLess(gap, .00068, (shot, frame, gap))
                if frame not in (0, 20, SHOTS[shot].count-1):
                    continue
                for part in parts:
                    obj = part.evaluated_get(deps)
                    mesh = obj.to_mesh()
                    try:
                        mesh.transform(obj.matrix_world)
                        head = BVHTree.FromPolygons([v.co[:] for v in mesh.vertices],
                                                    [p.vertices[:] for p in mesh.polygons])
                        if silk.overlap(head):
                            self.fail(f'Hood crosses {part.name} in shot {shot} frame {frame}')
                        if part.name.startswith('Hair cap'):
                            distance = min(silk.find_nearest(v.co)[3] for v in mesh.vertices)
                            self.assertLess(distance, .006, (shot, frame, distance))
                    finally:
                        obj.to_mesh_clear()

    @unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs the Blender base mesh')
    def test_hands_clear_the_cloth(self):
        import bpy
        import numpy as np
        from mathutils import Vector
        from mathutils.bvhtree import BVHTree
        from balcony import Sleeve, robe
        from craft import link
        from folds import folded_pattern

        # Evaluate the animated, subdivided geometry, including cloth thickness.
        def tree(ob):
            evaluated = ob.evaluated_get(bpy.context.evaluated_depsgraph_get())
            verts = [evaluated.matrix_world @ v.co for v in evaluated.data.vertices]
            return BVHTree.FromPolygons(verts, [p.vertices[:] for p in evaluated.data.polygons])

        body = link("Costume test")
        fabrics = robe(body)
        arms = [Sleeve(side, os.environ["MOM_CINEMA_BASE"], body, *fabrics, None, studs=False)
                for side in (-1, 1)]
        for arm in arms:
            sleeve = arm.outer.data
            self.assertEqual(len(arm.bands), 2)
            self.assertEqual(sleeve.materials[sleeve.polygons[-1].material_index], fabrics[2])
            self.assertEqual(sleeve.materials[sleeve.polygons[0].material_index], fabrics[0])
        for shot in (6, 7, 10):
            for i in SHOTS[shot].frames():
                for arm in arms:
                    arm.pose(i/FPS, float(shot == 10))
                bpy.context.view_layer.update()
                parts = {f'{arm.side}/{name}': tree(getattr(arm, name)) for arm in arms
                         for name in ('hand', 'forearm', 'outer')}
                for arm in arms:
                    sleeve = parts[f'{arm.side}/outer']
                    if shot == 7 and i == 0:
                        # Measure the actual resting cloth, including the cuff.
                        # Keep ease under the elbow without a tube on the arm.
                        rings = folded_pattern(arm.side, arm.rows, arm.cols, arm.cap)[-1][arm.cap:]
                        radius = np.linalg.norm(rings, axis=-1)
                        self.assertLess(radius[-1].max(), .078)
                        self.assertLess(np.median(radius[arm.rows//2:]), .069)
                        self.assertGreater(np.ptp(radius[arm.rows//3]), .008)
                        # Wrists cross the centre line. Check that the hands
                        # are enclosed from both camera positions, including
                        # the low angle during the walk up the stone step.
                        self.assertLess(arm.wrist.location.x*arm.side, -.02)
                        other = parts[f'{-arm.side}/outer']
                        hand = arm.hand.evaluated_get(bpy.context.evaluated_depsgraph_get())
                        for camera in ((4.06, -2.28, 1.43), (10.26, -10.23, -1.85),
                                       (9.3, -12.6, -2.)):
                            eye = Vector(camera)
                            for v in hand.data.vertices:
                                p = hand.matrix_world @ v.co
                                if sleeve.ray_cast(p, eye-p)[0] is None:
                                    self.assertIsNotNone(other.ray_cast(p, eye-p)[0],
                                                         (arm.side, camera, p))
                    for _, braid in arm.bands:
                        points = braid.data.splines[0].points
                        gap = max(sleeve.find_nearest(Vector(p.co[:3]))[3] for p in points)
                        self.assertLess(gap, braid.data.bevel_depth, (shot, i, arm.side, gap))
                for n, (name, surface) in enumerate(parts.items()):
                    if name.endswith('/outer') and surface.overlap(surface):
                        self.fail(f'{name} crosses itself in shot {shot} frame {i}')
                    for other in list(parts)[n+1:]:
                        if surface.overlap(parts[other]):
                            self.fail(f'{name} intersects {other} in shot {shot} frame {i}')


class Light(unittest.TestCase):
    def test_split_and_fade(self):
        import numpy as np
        from effects import split_charge

        def render(frame, depth):
            rgb = np.zeros((360, 640, 3), np.float32)
            split_charge(rgb, frame, (.53, .251), .209, np.full(rgb.shape[:2], depth, np.float32))
            return rgb

        self.assertFalse(render(40, 0.).any())
        self.assertFalse(render(141, 0.).any())
        front = render(87, 1.)
        both = render(87, 0.)
        np.testing.assert_array_equal(both, render(87, 0.))
        self.assertGreater(front.max(), .5)
        self.assertGreater(both.sum(), front.sum())
        self.assertTrue(np.all(front <= both))
        self.assertLess(render(126, 0.).sum(), both.sum())
        self.assertFalse(both[192:].any())

    def test_occlusion(self):
        import numpy as np
        from effects import invocation

        class Red:
            def raster(self, *args):
                field = np.zeros((180, 320, 4), np.float32)
                field[:, :, 0] = field[:, :, 3] = 1.
                return field

        marks = {'hand': (.29, .31), 'distance': {'hand': 4.35, 'brow': 4.6}}
        z = np.full((180, 320), 7., np.float32)
        z[:, 150:192] = 4.5
        rgb = np.zeros((180, 320, 3), np.float32)
        invocation(rgb, 0, marks, Red(), z)
        self.assertEqual(rgb.max(), 0.)
        invocation(rgb, 80, marks, Red(), z)
        self.assertLess(rgb[78, 164, 0], .01)
        self.assertGreater(rgb[78, 212, 0], .98)

    def test_animation(self):
        import numpy as np
        from effects import discharge
        from process import grade, vignette
        original = np.full((180, 320, 3), .04, np.float32)
        still = original.copy()
        discharge(still, 30, (.16, .2))
        np.testing.assert_array_equal(still, original)
        discharge(still, 131, (.16, .2))
        self.assertGreater(still.max(), 1.)
        self.assertTrue(np.isfinite(still).all())
        self.assertGreater(still[36, 51, 0], 1.)
        graded = grade(still, vignette(320, 180), 131)
        self.assertEqual(graded.dtype, np.uint8)
        self.assertEqual(graded.shape, original.shape)
        deep = grade(still, vignette(320, 180), 131, cinema=True)
        self.assertEqual(deep.dtype, np.uint16)
        np.testing.assert_allclose(deep / 257, graded, atol=.51)
        same = original.copy()
        discharge(same, 131, (.16, .2))
        np.testing.assert_array_equal(still, same)
        discharge(original, 134, (.16, .2))
        self.assertFalse(np.array_equal(original, still))


if __name__ == '__main__':
    unittest.main()
