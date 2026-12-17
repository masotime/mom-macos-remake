"""Secondary motion for the defender's long locks and beard."""
from math import exp
import numpy as np


class Hair:
    """The roots travel with the head. Solve a sparse chain for each tuft."""

    def __init__(self, head, transforms, poses):
        self.bundles = []
        for name, count, stations in [('Whiskers', 9, [0, 1, 2, 4, 6, 8]),
                                      ('Locks', 24, [8, 10, 13, 16, 19, 23])]:
            splines = [s for child in head.children if child.name.startswith(name)
                       for s in child.data.splines if len(s.points) == count]
            if not splines:
                continue
            points = np.array([[p.co[:] for p in s.points] for s in splines], dtype=np.float32)
            guides = points[:, stations, :3].astype(float)
            # Preserve the curvature between the six handles of each guide.
            weights = np.stack([np.interp(np.arange(count), stations, row) for row in np.eye(6)])
            motion = solve(guides, transforms, name == 'Whiskers', poses)
            self.bundles.append((splines, points, points.copy(), motion-guides, weights.T))

    def pose(self, frame):
        for splines, rest, dest, move, weights in self.bundles:
            dest[:, :, :3] = rest[:, :, :3]+weights@move[frame]
            for spline, points in zip(splines, dest):
                spline.points.foreach_set('co', points.ravel())


def solve(guides, transforms, front, poses):
    height = 1.09   # Costume head scale
    g = guides*height
    lengths = np.linalg.norm(np.diff(g, axis=1), axis=-1, keepdims=True)
    stiffness = np.array([0., 0., 492., 177., 88., 46.])[None, :, None]
    rate = 4
    # The defensive reach is sampled at about eighteen poses a second.
    dt = 1./(18*rate)
    current, last, out = None, None, []
    for step in range(-rate*16, rate*(poses-1)+1):
        frame = max(0., step/rate)
        a, b, h, d = transforms(frame)
        target = g@h.T+d
        if current is None:
            last = current = target
        acceleration = stiffness*(target-current)
        acceleration[:, :, 2] -= 9.81
        current, last = current+exp(-dt*14.)*(current-last)+dt**2*acceleration, current
        current[:, :2] = target[:, :2]
        for _ in range(5):
            for j in range(1, 5):
                delta = current[:, j+1]-current[:, j]
                distance = np.maximum(np.linalg.norm(delta, axis=1, keepdims=True), 1e-8)
                correction = delta*(1.-lengths[:, j]/distance)
                if j == 1:
                    current[:, j+1] -= correction
                else:
                    current[:, j+1] -= .5*correction
                    current[:, j] += .5*correction
            # Keep the free tips outside the velvet on the chest and back.
            tips = (current[:, 2:]-b)@a
            x, y, z = tips.transpose(2, 0, 1)
            if front:
                shoulder = -.183-.019*np.clip((1.53-z)*5., 0., 1.)
                y[:] = np.minimum(y, shoulder+.073*np.clip((z-1.51)*11., 0., 1.))
            else:
                delta = tips-[0., .064, 1.36]
                radius = np.linalg.norm(delta/[.249, .245, .25], axis=-1, keepdims=True)
                tips += delta*np.maximum(0., 1./np.maximum(radius, .001)-1.)
            current[:, 2:] = tips@a.T+b
        if step >= 0 and step%rate == 0:
            local = ((current-d)@h)/height
            local[:, :2] = guides[:, :2]
            out.append(local)
    return np.stack(out)
