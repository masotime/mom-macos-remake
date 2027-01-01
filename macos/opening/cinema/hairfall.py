"""World-space guidance for the tower wizard's silver hair.

Only the roots are pinned to the head. Solve the sparse locks, then apply the
result to the high-density render curves, preserving their authored taper,
flyaways and colour variation. Distances are in metres after grooming.
"""
from math import cos, sin, exp

import numpy as np

from edit import FPS, SHOTS, ramp
from performance import tower_pose


def long_lock(sign, f, x, y, k):
    """Rest groom in mm, from the temple (f=0) around to the nape (f=1)."""
    angle = -1.15+f*2.67+.095*sin(k*.71)
    radius = 161+13*sin(.39*k+3*f)
    dx, dy = radius*cos(angle), radius*sin(angle)
    twist = sin(k*.82+f*17.)
    crown = (.5+.5*cos(f*33.*2.013+sign))*(1.-ramp(f, .26, .82))
    fall = 17*ramp(f, .43, 1.)
    return [(sign*(x-27-crown*13), y+6+crown*15-fall, 83+3*twist+17*crown-fall, .85),
            (sign*(x+3-crown*7), y-13+crown*9, 74+2*twist+24*crown-fall, 1),
            (sign*(x+10+3*twist), y-8+crown*3, 39+13*crown, 1.22),
            (sign*(x+18+4*twist), y+16-3*crown, -14+4*crown, 1.15),
            (sign*(x+37+8*twist), (y+14)*.72+(150+dy)*.28, -69, 1.19),
            (sign*((x+14)*.54+dx*.58), (y+14)*.34+(135+dy)*.66, -116, 1.08),
            (sign*(dx+14-6*twist), 125+dy+6*twist, -143+k*.35, .92),
            (sign*(dx*1.1+15+5*twist), 131+dy*1.14-6*twist, -197+k*.92, .61),
            (sign*(dx*1.15+12+10*twist), 117+dy*1.12+8*twist, -267+k*1.67, .012)]


def _outside(points, centre, radii, power):
    delta = points-centre
    radius = np.sum((delta/radii)**power, axis=-1, keepdims=True)**(1./power)
    points += delta*np.maximum(0., 1./np.maximum(radius, 1e-8)-1.)


ROOTS = 4


def solve(guides, shot, head_transform, gravity=9.81):
    """Verlet integration and inextensible links, including a two-second lead-in.

    Return local poses for the entire shot. A reshoot of an arbitrary frame has
    the same inertia and contacts as a render starting at the beginning.
    """
    from mathutils import Euler

    def matrices(t):
        head, neck = head_transform(shot, t)
        body, feet = tower_pose(shot, t)
        return (np.asarray(head.to_matrix()), np.asarray(neck),
                np.asarray(Euler(body).to_matrix()), np.asarray(feet))

    # Shorter locks sit against the raised collar throughout the reply.
    # Resolve contact and segment lengths together before each substep ends.
    def wind(t, exposure, phase):
        f=np.zeros((len(phase),len(exposure),3))
        f[:,:,0] = exposure*(.19*cos(2.*t)+.08*np.sin(2.7*t+phase))
        f[:,:,1] = exposure*(.41+.33*sin(2.1*t)+.08*np.sin(2.8*t+phase))
        return f
    return guide_motion(guides, SHOTS[shot].count, matrices, gravity, settle=2., passes=13,
                        stiffness=.49, drag_rate=16., breeze=wind)


def guide_motion(guides, count, matrices, gravity=9.81, *, contacts=None,
                 breeze=None, stiffness=1., drag_rate=9.5, settle=1., passes=5):
    """Shared world-space hair solver for movie and in-game performances.

    Each cut supplies the moving head and body transforms, plus optional
    collision volumes and air acceleration expressed in metres per second².
    """
    substeps = 4
    dt = 1./(FPS*substeps)
    drag = exp(-drag_rate*dt)
    lengths = np.linalg.norm(np.diff(guides, axis=1), axis=2, keepdims=True)
    # Inverse masses keep the first four handles attached to the scalp.
    weight = np.array([0., 0., 0., 0., .8, 1., 1., 1., 1.])[None, :, None]
    pair = np.maximum(weight[:, :-1]+weight[:, 1:], .01)
    left, right = weight[:, :-1]/pair, weight[:, 1:]/pair
    # Odd and even edges are each independent within a pass.
    edges = [(slice(i, -1, 2), slice(i+1, None, 2)) for i in range(2)]
    bend = np.array([0., 0., 0., 0., 480., 125., 59., 26., 14.])[None, :, None]
    exposure = np.array([0., 0., 0., 0., .31, .53, .84, 1.08, 1.29])
    phase = (np.arange(len(guides))*.92)[:, None]
    # A rounded wool collar and the two shoulder caps, in robe coordinates.
    shoulder = np.tile([.187, .032, 1.447], (len(guides), 1, 1))
    shoulder[:, 0, 0] *= np.sign(guides[:, 0, 0])
    head, neck, body, feet = matrices(0.)
    pos = (guides@head.T+neck)@body.T+feet
    previous = pos.copy()
    frames = []
    for step in range(-round(settle*substeps*FPS), (count-1)*substeps+1):
        t = step*dt
        head, neck, body, feet = matrices(max(0., t))
        rest = (guides@head.T+neck)@body.T+feet
        # Weak restoring force towards the combed shape, plus a light breeze.
        force = (bend*stiffness)*(rest-pos)
        force[..., 2] -= gravity
        if breeze:
            force += breeze(t, exposure, phase)
        else:
            force[..., 1] += exposure*(1.2+1.6*sin(3.2*t)+1.08*np.sin(5.6*t+phase))
            force[..., 0] += exposure*(1.04*cos(2*t)+.82*np.sin(4.7*t+phase))
        pos, previous = pos+drag*(pos-previous)+dt**2*force, pos
        pos[:, :ROOTS] = rest[:, :ROOTS]
        for _ in range(passes):
            for parity, (i, j) in enumerate(edges):
                delta = pos[:, j]-pos[:, i]
                delta *= 1.-lengths[:, parity::2]/np.linalg.norm(delta, axis=2, keepdims=True)
                pos[:, i] += delta*left[:, parity::2]
                pos[:, j] -= delta*right[:, parity::2]
            free = (pos[:, ROOTS:]-feet)@body
            if contacts:
                contacts(free, shoulder)
            else:
                _outside(free, (0., .094, 1.466), (.215, .193, .098), 4)
                _outside(free, shoulder, (.105, .123, .109), 2)
            pos[:, ROOTS:] = free@body.T+feet
        if step >= 0 and step % substeps == 0:
            local = ((pos-feet)@body-neck)@head
            local[:, :ROOTS] = guides[:, :ROOTS]
            frames.append(local)
    return np.stack(frames)


class Hair:
    def __init__(self):
        self.guides = []
        self.targets = []
        self.shot = None
        self.yoke = None

    def add(self, points):
        self.guides.append([p[:3] for p in points])
        return len(self.guides)-1

    def bind(self, obj, lines, indices):
        coords = np.asarray(lines, np.float32)
        # Curve point co[3] is its homogeneous weight, not the strand radius.
        coords[:, :, 3] = 1.
        self.targets.append((list(obj.data.splines), np.array(indices), coords, coords.copy()))

    def pose(self, shot, frame, head_transform):
        if self.shot != shot:
            rest = np.array(self.guides)*.001
            # The far arm reaches straight forward in the casting shot.
            # Its locks pass behind that shoulder, clear of the raised bell.
            self.front = rest[:, -1, 1] < .072
            if shot == 10:
                self.front &= rest[:, 0, 0] > 0.
            self.moves = (solve(rest, shot, head_transform)-rest).astype(np.float32)
            self.shot = shot
        if self.yoke:
            head, pivot = head_transform(shot, frame/FPS)
            self.yoke.project(np.asarray(head.to_matrix()), np.asarray(pivot))
        for splines, indices, rest, coords in self.targets:
            points = rest[:, :, :3]+self.moves[frame, indices]
            if self.yoke:
                points = self.yoke.drape(points, self.front[indices], .018)
            coords[:, :, :3] = points
            for spline, line in zip(splines, coords):
                spline.points.foreach_set('co', line.ravel())
