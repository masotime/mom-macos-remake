"""The cut, in 30 Hz frames. Shot numbers are one-based, local frames zero-based."""
from dataclasses import dataclass
from math import exp, sin

FPS = 30
WIDTH, HEIGHT = 2560, 1440
SCALE = 5  # five new frames per original exposure
LENGTHS = (15, 12, 30, 18, 25, 32, 24, 32, 30, 37, 30, 13, 32)
NAMES = ("Simtex", "MicroProse", "Master of Magic", "The ridge", "The challenge",
         "The balcony", "The answer", "The threat", "The broken turret",
         "The invocation", "The ward", "The scream", "Three fireballs")


@dataclass(frozen=True)
class Shot:
    number: int
    name: str
    start: int
    count: int

    def frames(self):
        return range(self.count)


SHOTS = {i+1: Shot(i+1, name, sum(LENGTHS[:i])*SCALE, LENGTHS[i]*SCALE)
         for i, name in enumerate(NAMES)}
TOTAL = sum(LENGTHS)*SCALE


def fade(shot, frame):
    """The in-game logo and end fades in display space, sampled at 30 Hz."""
    duration = 2*shot.count
    if shot.number <= 3:
        return min(1., (2*min(frame, shot.count-1-frame)+1)/min(26, duration//3+1))
    if shot.number == len(SHOTS):
        return min(1., (duration-2*frame-1)/min(duration, 17))
    return 1.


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
            envelope(frame, (122, 0), (129, .36), (131, 1.1), (134, .53),
                     (138, .91), (142, .45), (148, .79), (156, .28), (160, .4)))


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
    return envelope(frame, (0, .12), (21, .52), (35, .93), (49, 1.04),
                    (89, .87), (112, .67), (134, .26), (147, 0.))


# Shot 13. Each throw starts while the previous one is still in the shot.
# (local frame, horizontal, vertical, apparent radius in frame heights)
THROWS = (
    ((0, .51, .368, .005), (12, .502, .392, .011), (24, .532, .436, .014),
     (35, .589, .472, .021), (44, .642, .509, .03), (51, .751, .583, .052),
     (55, .943, .712, .099), (60, 1.491, 1.062, .228)),
    ((43, .51, .369, .005), (56, .517, .404, .011), (70, .502, .452, .018),
     (78, .475, .468, .025), (85, .422, .493, .034), (90, .365, .532, .043),
     (95, .057, .695, .104), (99, -.473, .995, .225)),
    ((74, .51, .369, .004), (90, .516, .406, .012), (104, .501, .421, .016),
     (124, .467, .475, .026), (133, .452, .493, .035), (140, .468, .486, .073),
     (145, .489, .493, .216), (148, .495, .496, .564), (151, .501, .505, 1.419)),
)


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
