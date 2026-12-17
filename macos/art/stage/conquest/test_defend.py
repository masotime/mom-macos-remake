"""Rig checks. Supply MOM_CINEMA_BASE and the same Python environment as render.py."""
import os
from pathlib import Path
import unittest


@unittest.skipUnless(os.environ.get('MOM_CINEMA_BASE'), 'needs Blender and the CC0 base mesh')
class Response(unittest.TestCase):
    def test_reach(self):
        import numpy as np
        import render
        from defend import FPS, POSES, shield

        self.assertEqual(len(render.DEFENDERS), 14)
        self.assertEqual(POSES, 3*16)
        for actor, count in [('def09', POSES), ('09', 32), ('spear', 16)]:
            self.assertEqual(render.pose_count(actor), count)
        for side in (-1, 1):
            for f in np.linspace(0., POSES-1, 4*(POSES-1)+1):
                h, e, w, turn, curl = shield(side, f/FPS)
                self.assertAlmostEqual(np.linalg.norm(h-e), .342, places=6)
                self.assertAlmostEqual(np.linalg.norm(e-w), .306, places=6)
                self.assertTrue(np.isfinite(turn).all())
                self.assertTrue(0. <= curl <= 1.)

    def test_planted_reaction(self):
        import argparse
        import numpy as np
        import render
        from defend import Defender, POSES

        args = argparse.Namespace(device='CPU', samples=1, width=None)
        scene = render.prepare(args, 'def00')
        actor = Defender(0, Path(os.environ['MOM_CINEMA_BASE']))
        self.assertEqual(scene.frame_current, 1)
        hem = actor.skirt.frames[:, 0]
        # The pleats move sideways as the knees bend. Check their height
        # separately so even a millimetre of unintended lift is caught.
        self.assertLess(np.abs(hem[:, :, 2]-hem[0, :, 2]).max(), .001)
        self.assertLess(np.abs(hem[:, :, :2]-hem[0, :, :2]).max(), .01)
        self.assertEqual(len(actor.hair.bundles), 2)
        for _, _, _, move, _ in actor.hair.bundles:
            np.testing.assert_array_equal(move[:, :, :2], 0.)
            self.assertGreater(np.abs(move[33, :, -1]-move[0, :, -1]).max(), .01)

        # Sample in non-chronological order, just as a one-frame render does.
        def pose(n):
            actor.pose(n)
            render.bpy.context.view_layer.update()
            self.assertTrue(np.isfinite(actor.skirt.frames[n]).all())
            return actor.head.matrix_world.translation.z

        before = pose(0)
        shock = pose(42)
        block = pose(33)
        self.assertLess(block, before-.15)
        self.assertGreater(shock, block+.08)
        self.assertAlmostEqual(pose(0), before)
        self.assertAlmostEqual(pose(33), block)
        self.assertTrue(all(np.isfinite(pose(i)) for i in range(POSES)))


if __name__ == '__main__':
    unittest.main()
