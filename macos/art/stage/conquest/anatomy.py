"""Articulate the CC0 adult bodies in the existing shot and hand coordinates.

The arms of the A-pose scan touch the rib cage in projection. Follow edges
from each wrist to the axilla to split those surfaces before weighting them.
Use dual quaternion skinning to retain volume in the lifted shoulders. The
pelvis follows the bow, with two independent knees reaching planted feet.
"""
from dataclasses import dataclass, replace
from math import cos, sin

import numpy as np
from scipy.sparse import coo_matrix
from scipy.sparse.csgraph import connected_components
from scipy.spatial.transform import Rotation

from balcony import Hand
from blocking import FPS, cast_extension
from brocade import fit
from craft import ellipsoid, mesh, subdiv
from drape import unit
from faces import template


@dataclass(frozen=True)
class Build:
    female: bool
    # Chest, waist, limbs and feet in multiples of the source measurements.
    chest: float
    waist: float
    arms: float
    legs: float
    foot: float
    # Sideways distance, depth, turnout, with the near foot first.
    stance: tuple


PHYSIQUE = {
    1: Build(False, 1.22, 1.02, 1.25, 1.03, 1.12, ((.381, -.065, -.29), (.291, .128, .56))),
    2: Build(True, 1.106, .988, 1.156, 1.103, 1.096, ((.356, -.146, -.277), (.308, .175, .527))),
    3: Build(False, .979, .96, .889, .976, .957, ((.264, -.108, -.353), (.265, .168, .628))),
    4: Build(False, 1.175, 1.065, 1.143, 1.09, 1.067, ((.378, -.061, -.283), (.36, .166, .52))),
    5: Build(False, 1.068, .977, 1.016, 1.026, 1.022, ((.252, -.098, -.187), (.23, .161, .431))),
    6: Build(False, .853, .81, .828, .828, .907, ((.137, -.117, -.21), (.138, .093, .377))),
    7: Build(False, 1.15, .912, 1.214, 1.176, 1.115, ((.37, -.092, -.255), (.344, .162, .576))),
    8: Build(False, 1.082, 1.001, 1.058, 1.033, 1.042, ((.357, -.112, -.338), (.343, .091, .58))),
    10: Build(False, .975, .941, .911, .958, .964, ((.329, -.108, -.322), (.281, .094, .648))),
    11: Build(True, .964, .969, .932, .973, .984, ((.237, -.054, -.211), (.206, .074, .464))),
    13: Build(True, 1.021, .922, .982, 1.008, 1.013, ((.222, -.113, -.211), (.216, .082, .576))),
    9: Build(True, 1.04, .993, 1.057, 1.068, 1.04, ((.351, -.12, -.383), (.294, .186, .478))),
    12: Build(False, 1.31, 1.09, 1.34, 1.075, 1.139, ((.327, -.061, -.2), (.36, .045, .508))),
}
# The summoning circle, the book and the gate are viewed from above.
# Open the stance along the diagonal, with the near leg bearing the weight.
RITUAL_STANCE = {
    1: ((.392, -.166, -.422), (.355, .186, .716)),
    2: ((.353, -.159, -.37), (.304, .193, .617)),
    3: ((.314, -.169, -.403), (.306, .178, .667)),
    4: ((.381, -.167, -.425), (.367, .144, .682)),
    5: ((.335, -.155, -.745), (.363, .158, .774)),
    6: ((.141, -.126, -.272), (.142, .112, .452)),
    7: ((.38, -.151, -.379), (.34, .15, .629)),
    8: ((.357, -.17, -.276), (.368, .177, .693)),
    10: ((.348, -.169, -.352), (.334, .179, .618)),
    11: ((.248, -.162, -.277), (.264, .291, .528)),
    13: ((.233, -.124, -.414), (.279, .308, .661)),
    9: ((.352, -.167, -.387), (.298, .203, .601)),
    12: ((.346, -.166, -.25), (.362, .164, .777)),
}
SIDES = (-1, 1)


def smooth(t):
    t = np.clip(t, 0., 1.)
    return t*t*(3.-2.*t)


def turn(yaw):
    c, s = cos(yaw), sin(yaw)
    return np.array([[c, -s, 0.], [s, c, 0.], [0., 0., 1.]])


def align(before, after):
    """Shortest swing between two directions. Neither limb can turn 180°."""
    a, b = unit(before), unit(after)
    x, y, z = np.cross(a, b)
    k = np.array([[0., -z, y], [z, 0., -x], [-y, x, 0.]])
    return np.eye(3)+k+(k@k)/(1.+a@b)


def chain(hip, ankle, pole):
    """Reach a fixed heel with a forward knee and a slight standing flex."""
    axis = ankle-hip
    reach = np.linalg.norm(axis)
    axis /= reach
    upper, lower = .437, .475
    along = (reach**2+upper**2-lower**2)/(2.*reach)
    # A few mm of extension at full reach prevent a straight-leg snap.
    bend = .045**2
    h = upper**2-along**2
    lift = np.sqrt(.5*(h+np.sqrt(h*h+4*bend*bend)))
    return hip+along*axis+unit(pole-axis*(pole@axis))*lift


def regions(v, edges):
    """Find the arm connected to each hand below the armpits."""
    x, y, z = v.T
    cut = z < 1.215
    graph = coo_matrix((np.ones(len(edges)), edges.T), shape=(len(v), len(v))).tocsr()
    _, group = connected_components(graph[cut][:, cut], directed=False)
    arms = np.zeros(len(v), bool)
    for side in SIDES:
        arms[cut] |= group == group[np.argmax(x[cut]*side)]
    return arms, graph+graph.T


def joint_weights(v, arms, graph, female):
    """Ease across the shoulder cap, eight limb bones and the two shoes."""
    x, _, z = v.T
    cap = .162 if female else .184
    # The collar stays on the torso as the deltoid lifts. Blend weights
    # along mesh edges to keep the underside separate from the ribs.
    lift = smooth((abs(x)-cap+.066)/.128)*smooth((1.413-z)/.069)
    lift = np.where(z > 1.213, lift, arms.astype(float))
    total = np.maximum(1., graph@np.ones(len(v)))
    for _ in range(4):
        lift = .39*lift+.61*(graph@lift)/total
    lift = np.where(z < 1.157, arms.astype(float), lift)
    elbow = smooth(((1.067 if female else 1.054)-z+.074)/.148)
    leg = smooth(((.892 if female else .918)-z)/.185)*(1.-lift)
    knee = smooth(((.45 if female else .465)-z+.093)/.186)
    ankle = smooth((.179-z)/.108)
    channels = [1.-leg-lift]
    for side in SIDES:
        half = np.where(x == 0., .5, (side*x > 0.).astype(float))
        channels.extend([half*lift*(1.-elbow), half*lift*elbow, half*leg*(1.-knee),
                         half*leg*knee*(1.-ankle), half*leg*ankle])
    return np.column_stack(channels)


def multiply(p, q):
    """Hamilton product, rotations in scipy's vector-first convention."""
    a, b = p[..., :3], q[..., :3]
    x, y = p[..., 3:], q[..., 3:]
    return np.concatenate((x*b+y*a+np.cross(a, b), x*y-(a*b).sum(axis=-1, keepdims=True)), axis=-1)


class Pose:
    """Rigid parts of bone transforms plus stretch along each bone."""

    def __init__(self, body, n):
        self.rotations, self.offsets, self.stretch = [], [], []
        self.arms, self.legs = {}, {}
        take = body.take
        p = take.poses[n]
        self.spin = spin = np.asarray(p.spine.to_matrix())
        self.origin = origin = np.asarray(p.chest())
        self.add(spin, np.zeros(3), origin)
        for side in SIDES:
            upper, lower, hand, hip, knee, heel = body.bind[side]
            shoulder, elbow, wrist, _, _ = take.arm(side, n/FPS)
            a, b, c = np.stack([shoulder, elbow, wrist])@spin.T+origin
            self.arms[side] = a, b, c
            self.limb(upper, lower, hand, a, b, c, spin)
            foot = turn(body.shape.stance[(side+1)//2][2])
            h = spin@hip+origin
            j = body.ankles[side]
            k = chain(h, j, foot@np.array([side*.16, -1., 0.]))
            self.legs[side] = h, k, j
            self.limb(hip, knee, heel, h, k, j, spin)
            self.add(foot, heel, j)

    def add(self, basis, rest, target, stretch=None):
        self.rotations.append(basis)
        self.offsets.append(target-basis@rest)
        self.stretch.append(stretch)

    def limb(self, start, joint, end, a, b, c, parent):
        upper = parent
        for x, y, u, v in ((start, joint, a, b), (joint, end, b, c)):
            direction = unit(y-x)
            basis = align(upper@direction, v-u)@upper
            amount = np.linalg.norm(v-u)/np.linalg.norm(y-x)-1.
            self.add(basis, x, u, (x, direction, amount))
            upper = basis

    def transform(self, v, weights):
        """Blend on the same quaternion hemisphere as the parent bone."""
        q = Rotation.from_matrix(np.stack(self.rotations)).as_quat()
        for i in (1, 6):
            for a, b in ((i, 0), (i+1, i), (i+2, 0), (i+3, i+2), (i+4, i+3)):
                if q[a]@q[b] < 0.:
                    q[a] *= -1.
        d = .5*multiply(np.column_stack([self.offsets, np.zeros(len(q))]), q)
        real, dual = weights@q, weights@d
        norm = np.linalg.norm(real, axis=1, keepdims=True)
        real /= norm
        shift = 2.*multiply(dual/norm, real*[-1., -1., -1., 1.])[:, :3]
        vertices = v.copy()
        for i, stretch in enumerate(self.stretch):
            if stretch is not None:
                point, axis, f = stretch
                vertices += (((v-point)@axis)*weights[:, i]*f)[:, None]*axis
        return Rotation.from_quat(real).apply(vertices)+shift


def finger_guides(palm):
    """Follow each digit of the splayed right hand from knuckle to tip."""
    rest = np.array([tuple(p.co) for p in palm.hand.data.shape_keys.key_blocks['Rest'].data])
    x, _, z = rest.T
    thumb = smooth((x-.036-.012*smooth((-z-.064)/.027))/.025)*smooth((z+.13)/.022)
    flex = smooth((-z-.076)/.052)
    taper = np.clip((-z-.106)/.066, 0., 1.)
    rays = np.array([-.034, -.012, .012, .036])+taper[:, None]*[-.02, -.001, .004, .017]
    digit = np.argmin(abs(x[:, None]-rays), axis=1)
    axis = rays[np.arange(len(x)), digit]
    centre = np.array([-.033, -.0125, .0095, .033])[digit]
    return rest, thumb, flex, taper, axis, centre


def casting_hand(palm, index):
    """Make the gesture and the source of the lightning agree."""
    rest, thumb, flex, taper, axis, centre = finger_guides(palm)
    x, y, z = rest.T
    hand = rest.copy()
    if index == 12:
        centre *= 1.-.168*taper
    hand[:, 0] += flex*(centre+1.024*(x-axis)-x)
    if index == 9:
        # Freya points with the index finger and leaves the thumb open.
        fold = np.maximum(0., -z-.083)
        r = .036
        curl = fold/r
        bent = smooth((.032-x+.012*taper)/.011)
        hand[:, 1] += bent*(r-y)*(1.-np.cos(curl))
        hand[:, 2] += bent*(fold-(r-y)*np.sin(curl))
        hand += thumb[:, None]*(rest-hand)
        hand[:, 0] += .006*thumb
        palm.mark.location = (.033, .011, -.192)
    else:
        # Tlaloc holds the fingers together, thumb against the palm.
        hand += thumb[:, None]*(rest-hand)
        hand[:, 0] -= .041*thumb*smooth((-z-.057)/.052)
        hand[:, 2] -= .018*thumb*smooth((-z-.041)/.072)
        palm.mark.location = (.009, .008, -.199)
    palm.tuck.name = 'Banishment'
    for pt, co in zip(palm.tuck.data, hand):
        pt.co = co


class Palm(Hand):
    """Same fingertip mark and finger articulation as the robed cast."""

    def __init__(self, side, library, parent, c, take):
        super().__init__(side, library, parent, c.glove)
        self.take = take
        self.knife = None
        self.point = take.role == 'cast' and take.index in (3, 5, 9, 12) and side == take.cast_side
        if self.point:
            casting_hand(self, take.index)
        elif take.index == 12 and side < 0 and take.ritual:
            from tlaloc import knife
            self.knife = knife(self)
        elif take.role in ('study', 'summon'):
            from vestments import spread_fingers
            spread_fingers(self, side)
        if take.role == 'cast' and side == take.cast_side:
            # The knuckles start at different levels of flexion. Seat the
            # charge in the remaining space between the two longest fingers.
            if take.index in (2, 6, 7):
                self.mark.location = (.009, .019, -.173)
            if take.index in (4, 8, 10, 11, 13):
                self.mark.location = (-.0065, .019, -.177)
        self.talons = None
        if take.index == 7:
            from drake import Talons
            self.talons = Talons(self)
        ellipsoid('Carpus', (0., -.003, .009), (.031, .022, .027), c.glove, self.wrist)
        self.wrist.scale = (1.151 if take.ritual else 1.066,)*3

    def pose(self, n):
        _, joint, wrist, turn, curl = self.take.arm(self.side, n/FPS)
        self.wrist.location = wrist
        grip = self.take.wrist(self.side, turn)
        if self.take.index == 12 and self.take.ritual:
            # Keep the grip's twist, swinging the heel of the hand into
            # line with the moving forearm. Leave the open palm cupped.
            from mathutils import Quaternion, Vector
            direction = Vector(wrist-joint).normalized()
            # The knife is seated on the inside of the curled hand.
            # Carry the load through the middle of the fist, between
            # the heel of the palm and the centre of the grip.
            carrying = self.knife and self.take.role in ('study', 'summon')
            inside = .187 if carrying else .0
            palm = grip.to_matrix() @ Vector((0., inside, -1.)).normalized()
            swing = palm.rotation_difference(direction)
            correction = .841 if carrying else .71 if self.knife else .436
            bend = Quaternion().slerp(swing, correction)
            grip = (bend @ grip.to_quaternion()).to_euler()
        if (self.take.index in (2, 3, 4, 5, 6, 7, 8, 10, 11, 13)
                and not (self.take.role == 'cast' and self.side == self.take.cast_side)):
            # Roll the palm about the forearm without letting the hand
            # hinge too far back when the arm crosses the shoulder line.
            from mathutils import Quaternion, Vector
            arm = Vector(wrist-joint).normalized()
            palm = grip.to_matrix() @ Vector((0., 0., -1.))
            swing = palm.rotation_difference(arm)
            bend = .398 if self.take.ritual else .421 if self.take.role in ('defend', 'surrender') else .233
            grip = (Quaternion().slerp(swing, bend) @ grip.to_quaternion()).to_euler()
        self.wrist.rotation_euler = grip
        self.curl.value = 1. if self.knife else curl
        if self.talons:
            self.talons.pose(curl)
        if self.point:
            self.tuck.value = cast_extension(n/FPS)


class Figure:
    """The complete moving mesh, in the wizard's local floor coordinates."""

    def __init__(self, root, library, c, take):
        self.take = take
        self.library = library
        shape = PHYSIQUE[c.index]
        if take.ritual:
            shape = replace(shape, stance=RITUAL_STANCE[c.index])
        self.shape = shape
        female = shape.female
        name = 'GEO-body_female_realistic' if female else 'GEO-body_male_realistic'
        v, faces, edges = template(library, name)
        arms, graph = regions(v, edges)
        weights = joint_weights(v, arms, graph, female)
        x, y, z = v.T
        self.bind, self.ankles = {}, {}
        shoulder, elbow, wrist, hip, knee, ankle = (
            ((.163, .015, 1.303), (.241, .029, 1.067), (.346, -.034, .861),
             (.086, .018, .784), (.106, .01, .45), (.122, .039, .084)) if female else
            ((.184, .021, 1.318), (.303, .001, 1.054), (.375, -.064, .867),
             (.097, .015, .814), (.136, .009, .465), (.18, .052, .085)))
        # Cut across the forearm itself. A horizontal plane can leave part
        # of the thumb on the body when the A-pose wrist is at an angle.
        end = (np.column_stack([abs(x), y, z])-wrist)@unit(np.subtract(wrist, elbow))
        keep = (z < (1.391 if female else 1.439)) & (~arms | (end < .006))
        ids = keep.cumsum()-1
        self.faces = [tuple(ids[list(f)]) for f in faces if keep[list(f)].all()]
        self.source = v[keep]
        self.weights = weights[keep]
        # Model each torso in neutral pose, preserving the original navel,
        # shoulder blades and rib cage. Sculpt distinct builds in this space.
        full = smooth((z-.99)/.26)
        rib = shape.waist+(shape.chest-shape.waist)*full
        sx = rib-(shape.chest-1.036)*smooth((z-1.318)/.116)
        anchor = np.array([0., 0., .937])
        sz = (1.459-anchor[2])/(shoulder[2]-hip[2])
        neutral = np.column_stack((x*sx, y*(1.+(rib-1.)*.67)+.025,
                                   anchor[2]+(z-hip[2])*sz))
        if not female:
            # Upper chest and the long tendon inside each shoulder.
            chest = np.exp(-((z-1.221)/.068)**2-((abs(x)-.08)/.076)**2)
            neutral[:, 1] -= .013*chest*smooth(-y/.07)
        # Tuck the cut edge of the scan under the turning neck.
        neck = smooth((z-(1.365 if female else 1.39))/.049)*smooth((.128-abs(x))/.06)
        neutral[:, 0] *= 1.-.33*neck
        neutral[:, 1] += (.001-neutral[:, 1])*.42*neck
        bound = neutral*weights[:, :1]
        for i, side in enumerate(SIDES):
            ref = np.asarray([shoulder, elbow, wrist, hip, knee, ankle])*[side, 1., 1.]
            upper = np.array([side*.188*take.build, .025, 1.459])
            # Rjak has a slight pelvis beneath his narrow shoulders.
            span = .079 if take.index == 6 else .099 if female else .111
            pelvis = anchor+np.array([side*span, .017, 0.])
            reach, drop, _ = shape.stance[i]
            self.ankles[side] = np.array([side*reach, drop, (ankle[2]-v[:, 2].min())*shape.foot+.001])
            joints = []
            for j, first in ((0, upper), (3, pelvis)):
                a, b, d = ref[j:j+3]
                lengths = (.342, .306) if not j else (.437, .475)
                second = first+unit(b-a)*lengths[0]
                third = second+unit(d-b)*lengths[1]
                joints.extend([first, second, third])
                for k, (u, w, new) in enumerate(((a, b, first), (b, d, second))):
                    gain = shape.arms if not j else shape.legs
                    # Let the wrist taper to the heel of the palm.
                    if not j and k:
                        gain = 1.12+(gain-1.12)*smooth((z-d[2])/.108)
                    along = ((v-u)@unit(w-u))[:, None]*unit(w-u)
                    fitted = new+(v-u-along)*np.asarray(gain).reshape(-1, 1)
                    fitted += along*lengths[k]/np.linalg.norm(w-u)
                    if not j and k:
                        # A rounded overlap inside the cuff under all wrist bends.
                        offset = fitted-third
                        r = np.linalg.norm(offset, axis=1)
                        taper = smooth((end+.025)/.027)
                        fitted -= offset*(taper*np.maximum(0., 1.-.029/np.maximum(.001, r)))[:, None]
                    bound += fitted*weights[:, 1+i*5+(2 if j else 0)+k, None]
            bound += (third+(v-ref[-1])*shape.foot)*weights[:, 5+i*5, None]
            self.bind[side] = joints
        self.neutral = bound[keep]
        self.poses = [Pose(self, n) for n in range(take.count)]
        self.frames = np.stack([p.transform(self.neutral, self.weights) for p in self.poses]).astype(np.float32)
        self.skin = subdiv(mesh('Figure', self.frames[0], self.faces, c.skin, root), 2)

    def pose(self, n):
        fit(self.skin, self.frames[n])
