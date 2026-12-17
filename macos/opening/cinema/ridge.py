"""A rising line of guards. The crest reveals their helmets before their faces."""
from math import sin, cos, tau
import numpy as np
from mathutils import Vector

from challenger import alloy, focus_staff, hood, regalia, guard
from craft import (camera, lamp, sky, link, ellipsoid, lathe, surface, grid, variation,
                   relief, rgb_ramp, bsdf, mix, orient, cord, thicken, subdiv)
from edit import FPS, ramp
from faces import Face, head_transform
from valley import crags, rowan


def relief_height(x, y):
    return .218*y-.081*y*y-.01283*x*x


def ridge():
    w = 465
    x, y = np.meshgrid(np.linspace(-16., 16., w), np.linspace(-9.4, 9., 243))
    z = relief_height(x, y)
    z += crags(x*.78, y*.583, 53)*(.187+.039*np.abs(y)+.005*x*x)
    rock = surface('Bare schist', (.07, .061, .053), .737)
    vein = variation(rock, .629, detail=6, distortion=.72)
    crack = variation(rock, 2.77, detail=7, distortion=.324)
    base = rgb_ramp(rock, vein, [(.23, (.076, .066, .054)), (.411, (.039, .035, .033)),
                    (.519, (.087, .082, .083)), (.591, (.034, .031, .026)),
                    (.657, (.179, .18, .164)), (.84, (.127, .117, .097))])
    runnel = rgb_ramp(rock, crack, [(.27, (.084,)*3), (.4, (.329,)*3),
                      (.462, (.4,)*3), (.531, (.912,)*3), (.66, (1.,)*3)])
    bsdf(rock, 'Base Color', mix(rock, base, runnel, .869, 'MULTIPLY'))
    n = relief(rock, vein, .336, .81)
    relief(rock, crack, .087, .87, n)
    vertices = np.stack((x, y, z), axis=-1)
    grid('Crest', vertices.reshape((-1, 3)).tolist(), w, rock)
    trees = []
    for a, b, h, gold, seed in ((-4.884, -6.518, 3.11, False, 154),
                                 (5.132, -6.717, 4.249, False, 183),
                                 (5.673, -5.747, 3.115, True, 30)):
        trees.append(rowan((a, b, relief_height(a, b)), h, gold, seed))
    return trees


class Livery:
    """A gathered mantle and overlapping sleeves seen as the line crests the ridge."""
    def __init__(self, parent, cloth, leather, metal):
        self.loose = link('Sleeve', parent=parent, pos=(.306, .021, -.236))
        ellipsoid('Wool', (.019, -.08, -.315), (.103, .122, .329), cloth, self.loose,
                  n=18, rot=(-.31, 0., 0.))
        # Cuirass trim catches alternating fields of sunset and moonlight.
        for side in (-1, 1):
            cord('Braid', [(side*.298, .047, -.214), (side*.23, -.125, -.197),
                           (side*.166, -.198, -.242), (.031*side, -.214, -.309)],
                 .012, metal, parent)
            pad = link('Shoulder', parent=parent, pos=(side*.242, -.029, -.222),
                       rot=(.079, side*.497, 0.))
            for i in range(3):
                lathe('Lames', (0., 0., -.055*i), [(-.048, .137, .154),
                      (-.014, .135, .142), (.067, .094, .119)], leather, pad, n=20)
                lathe('Edging', (0., 0., -.055*i), [(-.05, .14, .156),
                      (-.036, .14, .156)], metal, pad, n=20)
        ellipsoid('Badge', (0, -.224, -.309), (.045, .015, .052), metal, parent, 16)
        self.elbow = Vector((-.33, -.021, -.566))
        self.arm = link('Cuff', pos=self.elbow, parent=parent)
        self.arm.rotation_mode = 'QUATERNION'
        lathe('Turnback', (0., 0., 0.), [(-.096, .082), (.043, .097), (.46, .083),
              (.71, .072), (.96, .051)], leather, self.arm, n=20)
        for z in (.06, .53, .79):
            lathe('Braid', (0., 0., z), [(.0, .104-.039*z), (.058, .103-.039*z)],
                  metal, self.arm, n=20)

        # The neckline stays on the shoulders while the lower folds billow.
        self.folds = grid('Mantle', self.hang(0., 0., 0.), 33, cloth, parent)
        thicken(subdiv(self.folds, 1), .007)

    @staticmethod
    def hang(t, phase, step):
        points = []
        for j in range(17):
            u = j/16
            wave = sin(t*4.19-7.6*u+.43*phase)
            for i in range(33):
                v = i/16-1.
                x = v*(.206+.398*u)+u*(.149+.09*wave+.036*step*sin(phase))
                y = .178+.074*step+.054*sin(18*v+6*u)-.051*v*v
                y += (.16+.51*step+.123*wave)*u
                z = -.18-u*(1.11-.059*wave-.11*v*v)+.023*sin(16*v)*u
                points.append((x, y, z))
        return points

    def move(self, pole, t, phase, step):
        hand = pole.location+pole.rotation_euler.to_matrix()@Vector((0., 0., -.365))
        delta = hand-self.elbow
        self.arm.scale.z = delta.length
        self.arm.rotation_quaternion = delta.to_track_quat('Z', 'Y')
        self.loose.rotation_euler.x = step*.44*cos(phase)
        self.folds.data.vertices.foreach_set('co', np.asarray(
            self.hang(t, phase, step), dtype=np.float32).ravel())
        self.folds.data.update()


def party(library):
    gold, brass, black = alloy()
    silk = surface('Storm silk', (.003, .039, .064), .63, .075, sheen=.114)
    leader = link('Sorcerer')
    face = Face(library, leader)
    cowl = hood(leader, gold, brass, silk)
    regalia(leader, gold, brass, black, silk)
    staff, tip, _, _ = focus_staff(leader, gold, brass, black)
    staff.location = (-.438, -.196, .063)
    staff.scale = (1.81, 1.6, 1.147)
    leader.scale = (1.14, 1.14, 1.)
    lathe('Travel cloak', (0., .064, 0.), [(-1.79, .447, .322, .114), (-1.322, .26, .218),
          (-.683, .199, .166), (-.62, .209, .157)], silk, leader, flutes=14)
    ellipsoid('Forearm', (-.303, -.086, -.372), (.089, .123, .212), silk, leader,
              rot=(.296, .99, .56))
    lathe('Belt', (0., .057, -.651), [(-.07, .238, .185), (.012, .234, .184)], brass, leader)
    pole = surface('Yew', (.147, .031, .011), .632)
    crimson = surface('Dyed wool', (.247, .006, .002), .764, sheen=.101)
    figures = [(leader, staff, 0., 0., None)]
    for x, dz in ((-5.08, .126), (-3.31, .012), (-1.781, .148),
                                 (1.517, .013), (2.718, .091), (4.077, .017), (5.664, .221)):
        soldier = guard((0., 0., 0.), None, scale=.959)
        lathe('Livery', (0, .006, 0), [(-1.284, .361, .281, .131),
              (-.714, .247, .211, .031), (-.681, .23, .188)], crimson, soldier,
              flutes=11, twist=.31*x)
        lathe('Baldric', (0., 0., -.602), [(-.102, .238, .199), (0, .241, .194)], black, soldier)
        ellipsoid('Clasp', (0., -.191, -.651), (.071, .024, .052), brass, soldier, 12)
        ellipsoid('Sleeve', (-.322, -.082, -.355), (.102, .137, .172), crimson, soldier,
                  n=14, rot=(.56, .192, -.346))
        haft = link('Standard', pos=(-.353, -.219, 0), parent=soldier)
        lathe('Pole', (0, 0, 0), [(-1.563, .022), (.312, .021)], pole, haft, n=12)
        for top in (.249, .302):
            lathe('Band', (0, 0, top), [(0, .033), (.031, .033)], brass, haft, n=12)
        lathe('Pinnacle', (0, 0, .32), [(0, .031), (.067, .058), (.196, .002)],
              gold, haft, n=8)
        ellipsoid('Glove', (0, 0, -.365), (.074, .057, .061), black, haft, n=12)
        figures.append((soldier, haft, x, dz, Livery(soldier, crimson, black, brass)))
    return figures, face, tip, cowl


def build(args):
    sky((.029, .034, .061))
    trees = ridge()
    figures, face, tip, cowl = party(args.base)
    lamp('Back light', (-6.1, 7., 8.), (.417, .569, 1.), 1652., 5., (0., 1., 1.))
    lamp('Dying sun', (7.55, 4.09, 5.41), (.984, .481, .21), 813., 4., (0., 2., 1.))
    lamp('Valley', (-4., -4., 2.273), (.86, .654, .524), 339., 6.143, (0., 3., .9))
    lamp('Banner', (2.1, -1.976, 2.33), (.55, .665, 1.), 169., 4., (0., 3., 1.))
    lamp('Cliff', (-8.09, -3.63, -.03), (.431, .544, .885), 149., 4.5, (0., -3.37, -2.))
    home, aim = Vector((0., -22., -5.9)), (0., 0., -1.16)
    cam = camera(home, aim, 48., 3.876, (0., 2.93, 1.343))

    def pose(frame):
        t = frame/FPS
        # Each footfall passes through the same terrain profile at a
        # different offset in the formation. The last few steps slow to rest.
        for i, (body, pole, x, delay, livery) in enumerate(figures):
            phase = t*tau*.922+.369*i
            walk = 1.-ramp(t-delay, 2.16, 2.91)
            step = min(2.91, t-.65*delay)
            travel = step-max(0., step-2.16)**2/1.50
            y = 5.179-.891*(travel+.018*walk*sin(2*phase))
            z = relief_height(x, y)+(1.682 if i else 1.749)-.047*walk*cos(2*phase)
            body.location = (x+.034*walk*sin(phase), y, z)
            turn = .081*sin(i*1.79)+.015*sin(2*t+i) if i else 0.
            body.rotation_euler = (.062*walk+.012*cos(phase), .046*walk*sin(phase),
                                   .042*walk*cos(phase)-x*.022+turn)
            pole.rotation_euler = (.181*walk*cos(phase), .061*sin(phase)*walk-.032
                                   +.048*sin(i*2.58), 0.)
            pole.location.z = (.039 if i else .182)+.079*walk*sin(phase)
            if livery:
                livery.move(pole, t, phase, walk)
        face.head.rotation_euler, face.head.location = head_transform(4, t)
        cowl(4, t)
        for i, tree in enumerate(trees):
            tree.rotation_euler.y = .019*sin(2.61*t+i)+.007*sin(4.11*t+i)
        cam.location = home.lerp(Vector(aim), .046*ramp(t, 0., 3.12))
        orient(cam, aim)
        return {'staff': tip, 'eye': face.head}
    return pose
