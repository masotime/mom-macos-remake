"""The cut, in 30 Hz frames. Shot numbers are one-based, local frames zero-based."""
from bisect import bisect_right
from dataclasses import dataclass
import json
from math import exp, sin
from pathlib import Path

# The native player, mixer, picture renderer and local Classic comparison
# have to change shots on exactly the same frame. Each exposure is a local
# offset. A long logo fade or an accented throw can span many new pictures.
CUT = json.loads((Path(__file__).resolve().parents[3]/'game/magic/intro/cut.json').read_text())
FPS, TOTAL = CUT['fps'], CUT['frames']
WIDTH, HEIGHT = 2560, 1440


@dataclass(frozen=True)
class Shot:
    number: int
    name: str
    start: int
    count: int
    exposures: tuple
    fade: tuple

    def frames(self):
        return range(self.count)

    def exposure(self, frame):
        return bisect_right(self.exposures, frame)-1


def shots():
    starts = [row['start'] for row in CUT['shots']]+[TOTAL]
    for n, row in enumerate(CUT['shots'], 1):
        start, end = starts[n-1:n+1]
        at = tuple(row['exposures'])
        if at[0] != 0 or any(b <= a for a, b in zip(at, at[1:]+(end-start,))):
            raise ValueError(f'Bad exposure schedule for shot {n}')
        yield n, Shot(n, row['name'], start, end-start, at, tuple(row.get('fade', ())))


SHOTS = dict(shots())
# Let the letters build to a glint at the first choir entrance, become
# legible at the second, and reach full brightness by the third.
TITLE_GLINT = 114
TITLE_IN, TITLE_FULL = TITLE_GLINT-11, TITLE_GLINT+45
# Frames *within* each shot. Place the staff, roof collapse and shield
# contact on the attacks at 42.458, 45.500 and 56.300 s. All layers follow
# the same markers, from the light in Cycles to debris and the sky in post.
STAFF_ARC = 125
TURRET_HIT = 51
WARD_HIT = 27


def fade(shot, frame):
    """Display-space opacity, including the extra holds between cards."""
    if not shot.fade:
        return 1.
    start, lit, dim, end = shot.fade
    if frame < lit:
        return clamp((frame-start)/(lit-start))
    return clamp((end-frame)/(end-dim))


def clamp(v, low=0., high=1.):
    return max(low, min(high, v))


def ramp(v, lo, hi):
    u = clamp((v-lo)/(hi-lo))
    return u*u*(3-2*u)


def bell(v, mid, radius):
    return exp(-((v-mid)/radius)**2)


def envelope(v, *pairs):
    if v <= pairs[0][0]:
        return pairs[0][1]
    for (a, x), (b, y) in zip(pairs, pairs[1:]):
        if v < b:
            return x+(y-x)*ramp(v, a, b)
    return pairs[-1][1]


def flicker(t):
    return .88 + .062*sin(13*t) + .06*sin(31*t+.5) + .039*sin(59*t)


def staff(frame):
    return (ramp(frame, 97, 127)*.38 +
            envelope(frame-STAFF_ARC, (-5, 0), (0, .86), (2, .22), (4, .36),
                     (6, 1.1), (9, .53), (13, .91), (17, .45), (23, .79),
                     (31, .28), (35, .4)))


def conjure(frame):
    return ramp(frame, 0, 23)*flicker(frame/FPS) * (1+.6*ramp(frame, 31, 51))


def rumble(frame):
    """A cold roll in the clouds to accompany the first, distant thunder."""
    return .092*bell(frame, 15, 2.8)+.163*bell(frame, 32, 3.1)+.066*bell(frame, 38, 5.4)


def flash(frame):
    """Short return strokes, then a slower decay from scatter and afterglow."""
    if frame < -4:
        return 0.
    return (bell(frame, 0, 1.55)+.58*bell(frame, 4, 1.5)+.41*bell(frame, 8.5, 1.3)
            + .27*exp(-max(0, frame)/14)*ramp(frame, -4, 0))


def parse_range(expr, shot):
    if expr == "all":
        return shot.frames()
    selected = []
    for part in expr.split(','):
        if ':' in part:
            args = [int(x) if x else None for x in part.split(':')]
            selected.extend(shot.frames()[slice(*args)])
        else:
            selected.append(shot.frames()[int(part)])
    if not selected:
        raise ValueError("Empty selection")
    return selected


def ward(frame):
    return envelope(frame, (0, .12), (14, .52), (WARD_HIT-1, .93), (WARD_HIT+13, 1.04),
                    (89, .87), (112, .67), (134, .26), (147, 0.))


# Shot 13. Each throw starts while the previous one is still in the shot.
# (local frame, horizontal, vertical, apparent radius in frame heights)
THROWS = (
    ((0, .51, .368, .005), (12, .502, .392, .011), (24, .532, .436, .014),
     (35, .589, .472, .021), (44, .642, .509, .03), (51, .751, .583, .052),
     (55, .943, .712, .099), (60, 1.491, 1.062, .228)),
    ((42, .51, .369, .005), (59, .517, .404, .011), (79, .502, .452, .018),
     (90, .475, .468, .025), (99, .422, .493, .034), (105, .365, .532, .043),
     (111, .057, .695, .104), (115, -.473, .995, .225)),
    ((98, .51, .369, .004), (114, .516, .406, .012), (128, .501, .421, .016),
     (148, .467, .475, .026), (157, .452, .493, .035), (164, .468, .486, .073),
     (169, .489, .493, .216), (172, .495, .496, .564), (175, .501, .505, 1.419)),
)
FIRST_PASS, SECOND_PASS = THROWS[0][-2][0], THROWS[1][-2][0]
LAST_HIT = THROWS[-1][-1][0]


def tracer(frame, track):
    """Nonuniform cubic Hermite interpolation with a monotonicity limiter."""
    def tangent(i, k):
        def slope(n):
            return (track[n+1][k]-track[n][k])/(track[n+1][0]-track[n][0])
        if i == 0:
            return slope(i)
        if i == len(track)-1:
            return slope(i-1)
        a, b = slope(i-1), slope(i)
        return 0. if a*b <= 0. else 2*a*b/(a+b)

    for i, (a, b) in enumerate(zip(track, track[1:])):
        if a[0] <= frame <= b[0]:
            span = b[0]-a[0]
            t = (frame-a[0])/span
            q = t*t*(3.-2.*t)
            return tuple(a[k]*(1-q)+b[k]*q + t*(1-t)*span*(
                (1-t)*tangent(i, k)-t*tangent(i+1, k)) for k in range(1, len(a)))
    return None
