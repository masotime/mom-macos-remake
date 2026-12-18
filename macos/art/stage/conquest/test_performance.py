"""Numerical checks for the common wizard rig. See README for the CC0 mesh."""
import argparse
import os
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[3]/"opening/cinema"))


@unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'requires Blender and CC0 mesh bundle')
class Performance(unittest.TestCase):
    def setUp(self):
        import bpy  # registers the mathutils extension used in the pose library
        self.library = Path(os.environ['MOM_CINEMA_BASE'])

    def test_reach(self):
        import numpy as np
        from blocking import BUILD, FPS, LENGTH, Take

        for role, count in LENGTH.items():
            for wizard in range(len(BUILD)):
                take = Take(role, wizard)
                for side in (-1, 1):
                    for n in range(take.start + count):
                        h, e, w, turn, curl = take.arm(side, n/FPS)
                        self.assertAlmostEqual(np.linalg.norm(h-e), .342, places=6)
                        self.assertAlmostEqual(np.linalg.norm(e-w), .306, places=6)
                        self.assertTrue(np.isfinite(turn).all())
                        self.assertTrue(0. <= curl <= 1.)

    def stage(self, role, wizard=0):
        from performance3d import Actor, view
        from shoot import setup

        scene = setup(argparse.Namespace(device='CPU', samples=1, width=832, preview=True))
        scene.render.resolution_y = {'cast': 1014, 'defend': 1123, 'surrender': 1123, 'study': 832, 'vortex': 832,
                                     'vision': 832, 'summon': 832}[role]
        actor = Actor(role, wizard, self.library)
        self.assertEqual(scene.frame_current, 1)
        view(role, wizard)
        return actor

    def check_guides(self, actor):
        import numpy as np
        self.assertEqual(len(actor.hair.bundles), 2)
        for ob, positions in actor.hair.bundles:
            np.testing.assert_array_equal(positions[:, :, :4]-ob.rest[None, :, :4], 0.)
            delta = np.linalg.norm(np.diff(positions, axis=2), axis=3)
            length = np.linalg.norm(np.diff(ob.rest, axis=1), axis=2)
            self.assertLess(np.abs(delta-length).max(), 1.e-6)
            self.assertGreater(np.abs(positions[:, :, -1]-positions[0, :, -1]).max(), .01)
            self.assertLess(np.abs(np.diff(positions, axis=0)).max(), .093)
        for bell in actor.arms:
            self.assertGreater(np.abs(bell.move[:, -1]).max(), .01)
            np.testing.assert_allclose(bell.move[:, 0], 0., atol=1.e-7)
            self.assertTrue(np.isfinite(bell.move).all())

    def check_instep(self, actor):
        import numpy as np

        x,y,z = actor.skirt.frames.transpose(3,0,1,2)
        r = np.hypot(x,y)
        arch = (np.abs(x)*.586-y*.81 > r*.964) & (z > .121) & (z < .18)
        self.assertTrue(arch.any())
        self.assertGreater((r[arch] + .018-.018*np.sign(x[arch])).min(), .335)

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

    def test_arc(self):
        from craft import project
        actor = self.stage('cast')
        self.check_guides(actor)
        for n in (40, 56, 73, 103, 121):
            actor.pose(n)
            x, y = project(actor.mark)
            self.assertAlmostEqual(192+x*128, 214.75, delta=.24)
            self.assertAlmostEqual(44+y*156, 91.7, delta=.24)

    def test_nonhuman_reactions(self):
        import numpy as np
        for wizard in (6, 7):
            with self.subTest(wizard=wizard):
                actor = self.stage('defend', wizard)
                p = actor.player
                self.assertIsNotNone(p.creature)
                self.assertTrue(all(b.digits for b in actor.arms))
                if wizard == 6:
                    self.assertTrue(np.isfinite(p.drape.moves).all())
                    self.assertGreater(np.max(abs(p.drape.moves[:, -1])), .003)
                    opening = lambda: p.creature.jaw.value
                else:
                    opening = lambda: p.creature.hinge.rotation_euler.x
                actor.pose(80)
                braced = opening()
                actor.pose(104)
                self.assertGreater(opening(), braced+.12)
                actor.pose(80)
                self.assertAlmostEqual(opening(), braced)

    def test_plumes(self):
        import numpy as np
        actor = self.stage('study', 12)
        fan, = actor.player.drape.hanging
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

    def test_loop(self):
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
        for wizard in (0,2,3,12,13):
            actor = self.stage('vision',wizard)
            take = actor.take
            if wizard in (0,3):
                self.check_guides(actor)
            motion = [s.move for s in actor.arms]
            motion.extend(m for ob,m in actor.hair.bundles)
            if wizard:
                hat = actor.player.drape
                motion.append(hat.swing)
                for layer in hat.hanging:
                    motion.append(layer.response if wizard==12 else layer.moves)
            for track in motion:
                track = np.asarray(track)
                self.assertEqual(len(track),take.count)
                self.assertTrue(np.isfinite(track).all())
                np.testing.assert_allclose(track[-1],track[LOOK-1],atol=1.e-6)
                self.assertLess(np.max(abs(track[-1]-track[LOOK])),.017)
            actor.pose(10)
            self.assertGreater(actor.player.muscles['blink'].value,.88)
            for lash, lid in actor.player.lids:
                self.assertAlmostEqual(lash.value, lid.value)
            actor.pose(LOOK)
            self.assertLess(actor.player.muscles['blink'].value,.1)
            self.assertLess(np.linalg.norm(np.array(project(actor.head))-.5),.182)
            for lash, lid in actor.player.lids:
                self.assertAlmostEqual(lash.value, lid.value)

    def test_invocation(self):
        import numpy as np
        from blocking import FPS, LENGTH, SETTLE
        from craft import project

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
        for n in (0, 44, 161, 223, 269):
            actor.pose(t.start+n)
            for arm in actor.arms:
                x,y = project(arm.wrist)
                self.assertTrue(.08<x<.92)
                self.assertTrue(.075<y<.213 if 44<=n<=223 else .273<y<.49, (n,x,y))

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
        from craft import project
        actor = self.stage('study')
        self.check_guides(actor)
        self.check_instep(actor)
        actor.pose(7)
        early = project(actor.mark)
        actor.pose(193)
        high = project(actor.mark)
        self.assertGreater(early[1]-high[1], .18)
        self.assertTrue(.66 < high[0] < .89)
        self.assertTrue(.05 < high[1] < .18)


if __name__ == '__main__':
    unittest.main()
