"""Fit arcs from the lower lip around the chin and into the throat."""
import numpy as np
from scipy.interpolate import RectBivariateSpline

from .sitter import g, gate
from .junction import Contact


# Oblique sections, from the midline out along the jaw. Set the lowest
# point just behind the chin, then return towards the throat on a rising arc.
STATIONS = [0., 13., 25., 37., 47.]
COURSES = [22., 31., 38., 45., 51., 57., 63., 69., 75., 82.]
SAGITTAL = (
    (-26.8, -23.8, -24.4, -24.5, -22.7, -18.6, -11.9, -3.8, 6.6, 19.5),
    (-25.3, -22.4, -22.1, -21.5, -19.3, -15., -9., -.9, 9.5, 22.9),
    (-20.5, -17.7, -15.8, -13., -9.5, -5., 1., 9.5, 21.4, 33.8),
    (-13.2, -9.5, -6., -1.7, 3.2, 9.2, 16.6, 26., 36.7, 48.),
    (-3., 1.3, 6.1, 11.6, 17.2, 23.9, 31.9, 41., 52., 62.),
)
DEPTH = (
    (70., 75., 80., 85.1, 89.9, 93.6, 95.1, 94.3, 91.3, 86.3),
    (68., 73., 78., 83., 87.4, 91.1, 93.2, 92.6, 89.7, 85.3),
    (64., 71., 75.7, 80.1, 83.8, 87.3, 89.2, 88.8, 86.1, 82.7),
    (60., 67., 72., 76.3, 79.6, 82.2, 83.8, 83., 80.9, 77.),
    (57., 63., 67., 71., 74., 76., 77., 76., 74., 70.),
)


def surface(table):
    knots = [-n for n in STATIONS[:0:-1]]+STATIONS
    return RectBivariateSpline(knots, COURSES, table[:0:-1]+table).ev


def blend_crease(points, edges, weight, passes):
    edges += edges.T
    selected = np.flatnonzero(weight)
    region = edges[selected]
    ring = region.multiply(1./np.maximum(1., region.sum(axis=1))).tocsr()
    for _ in range(passes):
        points[selected] += .62*weight[selected, None]*(ring@points-points[selected])


def fit(s):
    if s.index not in (1, 5, 9, 10, 11, 13):
        return

    x, y, z = s.p.T.copy()
    a, d, side = abs(x), -z, np.sign(x)
    X, Y, Z = s.p.T
    cheek, angle, jowl = {
        1: (5.9, 6.1, 5.9),
        5: (4.4, 2., 2.3),
        9: (.6, .12, .23),
        10: (5., 3.65, 3.6),
        11: (5., 1.43, 2.6),
        13: (2.9, 1.78, 1.9),
    }[s.index]

    # Hollow the cheek under the malar arch without moving the eyelids
    # or the lip margin. Fade away before reaching the dental arch.
    skin = gate(y, 19., 1.)
    reach = gate(a, 24., 38.)
    Y += cheek*g(a, 39., 19.)*g(d, 42., 23.)*skin*reach
    Y += jowl*g(a, 33., 16.)*g(d, 71., 17.)*skin*reach
    sidewall = gate(y, 73., 32.)*gate(d, 6., 54.)*gate(d, 96., 71.)
    X -= side*angle*gate(a, 26., 59.)*sidewall
    if s.index == 1:
        # Straight descent beneath the paint, without the round roll
        # at the sides of the mouth.
        Y += 2.54*g(a, 24., 12.)*g(d, 70., 6.25)*skin*gate(a, 10., 21.)
        Y += 2.73*g(a, 39., 18.)*g(d, 65., 18.)*gate(a, 26., 38.)*gate(y, 31., 6.)
        Y -= 1.39*g(a, 25., 6.9)*g(d, 60., 4.31)*gate(y, -7., -16.)
        X -= side*3.3*gate(a, 23., 49.)*gate(y, 65., 33.)*g(d, 84., 14.)
        width = gate(a, 31., 64.)*gate(y, 83., 50.)
        X -= side*width*(6.17*g(d, 69., 29.)+2.22*g(d, 37., 21.))
    if s.index in (5, 10):
        zygoma = 30.-.51*(a-44.)
        plane = gate(a, 21., 36.)*gate(y, 44., 2.)
        cut = 2.41 if s.index == 5 else 2.54
        Y -= 1.9*plane*g(d, zygoma, 9.)
        Y += cut*plane*g(d, zygoma+17., 14.)
        X -= side*gate(a, 32., 58.)*gate(y, 71., 31.)*g(d, 38., 13.)*cut
    if s.index == 10:
        # Hold the line of the temple above the strong angle of the jaw.
        X -= side*3.84*gate(a, 46., 66.)*gate(y, 92., 37.)*gate(d, -32., 6.)*gate(d, 56., 28.)
        # Maintain the broad chin pad on Horus.
        X += side*2.9*gate(a, 8., 31.)*gate(d, 67., 91.)*gate(y, 32., 8.)

    c = Contact.courses(s)
    u, back, _ = s.orig.T
    weight = gate(c, 22., 40.)*gate(c, 88., 69.)*gate(abs(u), 47., 29.)*gate(back, 60., 38.)
    k, edges = Contact.exterior(s, c, 18.)
    k = k[weight[k] > 0.]
    arc, r = c[k], abs(u[k])
    front = surface(SAGITTAL)(r, arc)
    depth = surface(DEPTH)(r, arc)
    if s.index == 1:
        front -= .94+3.1*gate(r, 0., 27.)*gate(arc, 79., 49.)
        front += 1.9*gate(r, 10., 31.)*g(arc, 39., 22.)
        depth += (2.9+1.1*g(r, 21., 13.))*gate(arc, 36., 59.)
    elif s.index == 5:
        front += 1.12-3.22*gate(r, 0., 26.)*gate(arc, 79., 50.)
        depth += 10.3-1.42*gate(arc, 33., 65.)
        front += .74*g(arc, 54., 11.)
        X -= 2.76*side*gate(a, 18., 42.)*gate(d, 54., 82.)*gate(y, 47., -9.)
    elif s.index == 9:
        front += 1.74*g(r, 0., 17.)*g(arc, 48., 24.)
        depth -= 1.7*gate(arc, 52., 78.)*g(r, 0., 28.)
        depth += 1.98-.81*gate(r, 9., 23.)
    elif s.index == 10:
        front -= .7+3.35*gate(r, 0., 26.)*gate(arc, 79., 50.)
        front += 1.4*g(arc, 57., 14.)
        front += 1.2*g(r, 0., 4.)*g(arc, 51., 9.)
        depth += (5.46+.94*g(r, 22., 13.))*gate(arc, 31., 59.)
    elif s.index == 13:
        depth -= .42+1.47*g(r, 21., 14.)
        front += .73*g(r, 24., 14.)*g(arc, 51., 18.)
        front -= g(arc, 32., 13.)
    if s.index in (11, 13):
        # The lip remains full in front of the cheek. Turn the cheek
        # around the chin pad without interrupting the arc of the jaw.
        Y += 2.47*g(a, 30., 15.)*g(d, 32., 14.)*gate(a, 18., 29.)*skin
        X[k] += weight[k]*(.94*u[k]-X[k])*(.79 if s.index == 13 else .21)
        front += .81*g(arc, 48., 13.)*g(r, 0., 17.)
    Y[k] += weight[k]*(front-Y[k])
    Z[k] += weight[k]*(-depth-Z[k])
    if s.index == 1:
        # Fair the junction with the lip, keeping the seam protected.
        crease = gate(a, 15., 23.)*gate(a, 58., 41.)*gate(y, 19., -6.)
        crease *= gate(d, 39., 53.)*gate(d, 85., 69.)
        blend_crease(s.p, edges, crease, 61)
    elif s.index in (11, 13):
        # Turn the cheek back into the smile gradually. A narrow ridge
        # here caught the rim light and extended the lip into the cheek.
        crease = gate(abs(X), 11., 22.)*gate(abs(X), 44., 32.)*gate(Y, 1., -12.)
        crease *= gate(abs(Z-s.seam), 17., 8.)
        crease *= gate(s.attrs['lips'], 1.18, .48)*gate(s.attrs['inside'], .08, .005)
        blend_crease(s.p, edges, crease, 44 if s.index == 11 else 24)
    s.attrs['neutral'] = s.p.copy()*.001
