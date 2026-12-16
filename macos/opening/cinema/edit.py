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
