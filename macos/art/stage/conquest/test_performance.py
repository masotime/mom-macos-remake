"""Numerical checks for the common wizard rig. See README for the CC0 mesh."""
import argparse
import os
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[3]/"opening/cinema"))


class Delivery(unittest.TestCase):
    """Check the same garment classification as the cast viewers, without Blender."""

    def test_full_body_costumes(self):
        from review import CAST, REELS, ROLES, STANDING, read_reel

        # All six moving-arm shots, including both branches of the siege,
        # must follow the same costume. The close-up ends above the elbows.
        full_body = {'study', 'summon', 'cast', 'defend', 'surrender', 'vortex'}
        self.assertEqual({role for role, _, _ in ROLES}, full_body | {'vision'})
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
            import bpy  # registers mathutils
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
        import bpy  # registers the mathutils extension used in the pose library
        self.library = Path(os.environ['MOM_CINEMA_BASE'])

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
        if actor.skirt:
            import tailoring
            skirt = actor.skirt
            config = tailoring.pattern(actor.take,skirt.frames,tailoring.SIDES,joined=skirt.joined)
            frames = skirt.coat.frames if skirt.joined else skirt.sleeves.swapaxes(0,1)
            tailoring.check(frames,config)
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
        from contact import check_finish
        from tailoring import CLOTH
        if not (CLOTH/'defend-03.npz').exists():
            self.skipTest('requires Lo Pan’s defense bake')
        actor = self.stage('defend',3)
        self.assertTrue(actor.skirt.joined)
        self.check_guides(actor)
        # During this bow the back pleats once poked through the sash.
        check_finish(actor,[0,26,59,78,81,106,130,171,78,0])

    def test_curling_thumb(self):
        """Jafar's near thumb used to touch the silk as he dropped his guard."""
        from bake_cloth import handover
        from contact import check_finish,check_hands
        from tailoring import CLOTH
        if not (CLOTH/'surrender-04.npz').exists():
            self.skipTest('requires Jafar’s bow')
        handover(4,CLOTH)
        actor = self.stage('surrender',4)
        self.assertTrue(actor.skirt.joined)
        check_finish(actor,[actor.take.start,145,155,158,180,223])
        check_hands(actor.take,actor.skirt.sleeves,self.library,actor.skirt.coat.frames)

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
            if actor.take.index==9:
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

    def check_wrap(self,actor):
        """Neither knee may break through the skirt as the weight shifts."""
        from mathutils.bvhtree import BVHTree
        import numpy as np
        from freya import Skirt
        from regalia import Wrap
        from tlaloc import Kilt

        wrap, = (piece for piece in actor.outfit.parts if isinstance(piece,Wrap))
        form = actor.figure
        torso = form.weights[:,[1,2,6,7]].sum(axis=1)<.5
        skin = [face for face in form.faces if torso[face[0]] and .44<form.neutral[face[0],2]<1.225]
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
            if isinstance(wrap,Skirt):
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
        from performance3d import far_foot

        shade = far_foot(actor)
        bpy.context.view_layer.update()
        self.assertFalse(shade.visible_shadow)
        form = actor.figure
        near,far = [max(project(actor.root.matrix_world@Vector(v))[1] for v in
                        form.frames[0,(form.source[:,0]*side>0.) & (form.source[:,2]<.025)])
                    for side in (-1,1)]
        self.assertTrue(.965<near<.99,near)
        self.assertTrue(.13<near-far<.18,(near,far))
        # The darkest shading sits immediately under the rear sole.
        colors = shade.data.color_attributes['Transmission'].data
        y = [project(shade.matrix_world@v.co)[1] for v,c in zip(shade.data.vertices,colors)
             if c.color[0]<.76]
        self.assertTrue(np.isfinite(y).all() and len(y)>50)
        self.assertTrue(min(y)<far<max(y)<far+.025,(min(y),far,max(y)))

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
                    if wizard==1 and role!='vision':
                        self.check_belt(actor)
                        self.check_arm_plumes(actor)
                    if wizard==9:
                        self.check_wings(actor)
                    if wizard in (9,12) and role!='vision':
                        self.check_wrap(actor)
                    if wizard==12 and role!='vision':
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
                    if take.ritual:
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
        fan, = actor.player.drape.hanging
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
        for wizard in (0,1,2,3,9,12,13):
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
                for n,p in enumerate(take.poses):
                    throat = actor.player.throat.points(n)
                    local = (throat-p.eyes())@np.asarray(p.neck.to_matrix())
                    local /= np.asarray(actor.head.scale)
                    jaw = local[(-.104<local[:,2]) & (local[:,2]<-.074)]
                    self.assertGreater(len(jaw),0)
                    self.assertGreater(jaw[:,1].min(),.02,n)
            motion = [actor.figure.frames] if actor.figure else [s.move for s in actor.arms]
            motion.extend(m for ob,m in actor.hair.bundles)
            if wizard:
                hat = actor.player.drape
                motion.append(hat.swing)
                for layer in hat.hanging:
                    motion.append(layer.response if wizard in (1,12) else layer.moves)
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
