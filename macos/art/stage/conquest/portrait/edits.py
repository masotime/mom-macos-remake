"""Fold relief, expression bindings and face-local skin zones."""
from .sitter import (DN, DNIN, DNROLL, LDEEP, LEDGE, LFACE, LIN, NARES, UDEEP, UEDGE, UFACE,
                     UIN, UP, UPCLEFT, UPFOLD, UPIN, UPRIDGE, g, gate, halfway, sat)
import numpy as np


def edge_blend(s):
    # Anatomical masks per vertex ring. This keeps the lip edges distinct
    # as the corners part, and lets a tightly fitting liner follow the lids.
    n = len(s.p)
    def weights(name, rings):
        c = np.zeros(n)
        for ids, value in rings:
            c[s.both(ids)] = value
        s.attrs[name] = c
    weights('lips', [(UFACE, 1.36), (LFACE, 1.28), (UEDGE, .47), (LEDGE, .53),
                     (UIN, 1.08), (LIN, 1.), (UDEEP, .91), (LDEEP, .91)])
    weights('inside', [(UDEEP, .97), (LDEEP, .97), (UIN, .13), (LIN, .08), ([3084, 3100], 1.)])
    weights('bloom', [(UEDGE, .09), (UFACE, .41), (UIN, .74), (UDEEP, .93)])
    weights('cavity', [(NARES, .86), ([2364, 2365, 2413, 2363, 2410, 2412, 2411, 2367], 1.5),
                       ([1851, 1852, 1853, 1857], .91)])
    weights('lid', [(DN, .22), (DNIN, .86), (UPFOLD, .19), (UP, .97), (UPIN, 1.), (UPCLEFT, .28)])
    weights('rim', [(DNIN, .65), (DN, .34), (UPIN, .67)])
    weights('crease', [(UPCLEFT, .93), (UPRIDGE, .41)])
    weights('lip_lower', [(LEDGE, .8), (LFACE, 1.), (LIN, 1.), (LDEEP, 1.)])
    weights('eye', [(UP, 1.), (DN, 1.), (UPIN, 1.), (DNIN, 1.), (UPFOLD, 1.), (DNROLL, .77), (UPRIDGE, .48), (UPCLEFT, 1.)])
    weights('wet', [(UPIN, .94), (DNIN, 1.), (DN, .75), (UP, .13)])


def expression(s):
    x, y, z = s.orig.T
    X, Y, Z = s.p.T
    a = abs(x)
    front = gate(y, 43, 0)
    # Geodesic distances keep the two lips distinct in the sealed pose.
    top, bottom = s.distances([3101, 3083])
    low = gate(top-bottom, -5.5, 5.5)
    lo = gate(-z, 54, 73)*gate(y, 63, -4)*gate(z, -167, -108)
    low = halfway(low, 1., gate(-z, 76, 92))*lo
    hi = gate(bottom-top, -3, 7)*g(z, -71, 12)*g(a, 0, 22)*front
    mouth = g(z, -71, 15)*front*g(a, 0, 29)
    corners = g(a, 24, 13)*g(z, -71, 13)*front
    arc = g(a, 27, 23)*g(z, 15, 11)*front
    brow = g(a, 11, 13)*g(z, 13, 8)*front
    cheek = g(a, 40, 25)*g(z, -25, 19)*front
    def motion(label, dx=0., dy=0., dz=0.):
        s.keys[label] = np.column_stack(np.broadcast_arrays(dx, dy, dz, x)[:3])
    motion('open', -x*.051*mouth, 5.2*low-.91*hi, -15.2*low+1.89*hi)
    motion('wide', np.sign(x)*(1.81*mouth+2.48*corners), 1.45*corners, 1.57*hi+1.77*corners)
    motion('round', -x*(.26*mouth+.17*corners), -4.1*mouth, -.7*hi)
    motion('sneer', np.sign(x)*corners, -1.65*cheek, 2.9*hi+1.18*cheek+2.4*corners*sat(x/11))
    seal = g(z, -72.4, 6.8)*g(a, 0, 18)*gate(y, -12, -21)
    motion('seal', 0, -.39*seal, seal*s.of(.76, .49, 4.92, .45)*(low-.5))
    motion('raise', 0., .68*brow, 3.7*arc+3.4*brow)
    motion('anger', -np.sign(x)*.84*brow, -1.44*arc, -1.9*brow-.91*arc+.77*cheek)
    motion('alarm', 0., 0., 1.17*arc)
    # Keep complete closure even when the actor is speaking.
    for key in ('anger', 'raise', 'alarm'):
        s.keys[key] *= (1-sat(s.attrs['eye']))[:, None]


def shape_details(s):
    x, y, z = s.orig.T
    a = abs(x)
    X, Y, Z = s.p.T
    A = abs(X)
    sgn = np.sign(X)
    skin = gate(y, 23, -4)*gate(a, 71, 55)
    full = gate(y, 19, -4)*gate(a, 70, 54)*gate(z, 82, 59)*gate(-z, 125, 100)
    take = s.of
    # Splay of the eyebrows, concentric lower lid folds and lateral canthus.
    eye = gate(A, 11, 21)*gate(A, 53, 41)*skin
    lower = -8.52+.013*(A-31)**2-.014*(A-34)
    malar = -13.2+.016*(A-34)**2-.141*(A-34)
    glabella = 4.42+.205*(Z-16)+.55*np.sin(.47*Z)
    frown = g(A, glabella, 1.39)*g(Z, 17., 9.7)*skin
    cheek_crease = 18.46+.498*(-Z-40)-.0027*(Z+38.)**2.
    nose_fold = g(A, cheek_crease, 1.79)*g(Z, -51, 14)*skin
    corner = g(A, s.width, 3.21)*g(Z, s.seam+s.of(-1.43, -2.01, 2.52, -1.06), 4.41)*skin
    if s.index == 1:
        # Raven's painted lip ends without a second indentation.
        corner *= 0.
        nose_fold *= gate(Z, -61., -47.)
    under = g(Z, lower, 1.26)*eye
    trough = g(Z, malar, 1.77)*eye
    bag = g(Z, .59*lower+.41*malar, 2.1)*eye
    Y[:] += frown*take(1.97, 1.51, .065, 1.71)
    Y[:] += nose_fold*take(1.49, .88, .50, .78)
    Y[:] += corner*take(.71, .78, .66, 1.02)
    Y[:] += under*take(.91, .36, .17, .51)+trough*take(1.43, .57, .19, .65)
    Y[:] -= bag*take(.96, .32, .1, .47)
    Y[:] -= g(A, 39, 16)*g(Z, -23, 9)*skin*take(1.62, 1.41, .46, 1.19)
    Y[:] -= g(A, 4.45, 1.68)*g(Z, (s.seam-43)/2, 6.6)*skin*take(.63, .68, .54, .73)
    Y[:] += g(A, 0, 1.86)*g(Z, (s.seam-43)/2, 5)*skin*take(.25, .67, .26, .72)
    # Tailor the ridge over the eye, and the retromalar passage.
    Y[:] -= g(A, 16.42, 7.66)*g(Z, 9., 6.8)*skin*take(3.61, 2.63, .64, 2.61)
    Y[:] -= g(A, 25, 8)*g(Z, -22., 7)*skin*take(.66, .34, .19, .46)
    Y[:] -= g(A, 7., 9.)*g(Z, s.seam-24., 9.)*skin*take(.86, 1.67, .48, .72)
    # Furrows modelled in relief, most visible in the right-hand arch
    # and crows' feet in the portrait of Merlin.
    wrinkles = np.zeros_like(X)
    for j in range(4):
        v = (27.6+5.99*j+.046*(A-11)+.59*np.sin(.226*A+j*.73)+.42*np.cos(.551*X+.693*j)
             +sgn*gate(A, 0, 31)*take(5.61, .4, .3, .9))
        width = gate(A, 46-4*j, 21-2*j)*g(X, 0, 40)*skin
        wrinkles += g(Z, v, .83)*width*take(.68, .16, .013, .21)
        Y[:] -= g(Z, v-1.45, 1.22)*width*take(.23, .06, .02, .08)
    for j in range(4):
        v = s.of(.41, .1, 2., .31)-j*.78+(.2-.184*j)*(A-46)+.38*np.sin(.62*A-.73*j)
        width = g(A, 52, 7.81)*gate(A, 44, 49)*full
        wrinkles += g(Z, v, .81)*width*take(.82, .29, .12, .29)
    for j in range(3):
        v = -11.4-j*2.79+(.025-.003*j)*(A-32)**2+.34*np.sin(A*.74+j*.32)-.078*(A-36)
        width = g(A, 30., 17.-j*2)*eye
        wrinkles += g(Z, v, .75)*width*take(.62, .14, .06, .16)
    Y[:] += wrinkles
    # A broken plane from each side of the nose into the cheek and rim.
    ala = g(A, 18.7+.15*(Z+39), 1.8)*g(Z, -39.7, 5.1)*full
    Y[:] += ala*take(.77, .81, .29, .91)
    Y[:] += g(A, 10.25, 2.35)*g(Z, -34., 4.21)*full*take(.39, .46, .15, .42)
    Y[:] -= g(A, 0., 4.11)*g(Z, -25., 17.13)*full*take(1.76, .45, .72, 1.85)
    Y[:] -= g(A, 15., 4.4)*g(Z, -39., 3.8)*full*take(.57, .64, .23, .69)
    Y[:] -= g(A, 2.94+.184*(Z-13), 2.3)*g(Z, 13., 7.5)*skin*take(.98, .72, .01, 1.17)
    Y[:] += g(A, 0., 1.47)*g(Z, 14, 6.9)*skin*take(.76, 1.12, .01, 1.13)
    Y[:] += g(A, 0., 1.63)*g(Z, -86.1, 6.4)*skin*take(.39, .55, .01, .25)
    # Retain a planar roll below the lower lip and at the corners of the chin.
    Y[:] -= g(A, 15.4, 10.1)*g(Z, -87., 8.5)*skin*take(.0, 1.24, -.08, .66)
    Y[:] += g(A, 24, 6.1)*g(Z, -71, 8)*skin*take(.3, .79, .17, .76)
    Y[:] += g(A, 8, 15)*g(Z, -74, 2.1)*skin*take(0., .42, .05, .49)
    Y[:] -= g(Z, s.seam-5.8, 2.62)*g(A, 7., 12.)*skin*take(.26, .57, .23, .44)
    Y[:] += g(Z, s.seam+6.1, 1.23)*g(A, 6., 13.)*skin*take(.17, .28, .14, .40)
    s.attrs['folds'] = sat(frown*.57+nose_fold*.44+ala*.72+corner*.46+under*.54+trough*.38+wrinkles)
    s.attrs['blush'] = sat(full*(.64*g(A, 41, 23)*g(Z, -29, 18)+.41*g(A, 0, 17)*g(Z, -32, 10)))
    s.attrs['face'] = full
    s.attrs['neutral'] = s.p.copy()*.001


def steps(s, n=2):
    from .vermilion import CONTOURS
    edge_blend(s)
    if s.index == 9 or s.index in CONTOURS:
        from .smile import roll
        roll(s)
    expression(s)
    s.cage = s.p.copy()
    s.blend = s.keys['blink'].copy()
    for j in range(n):
        s.subdivide()
    shape_details(s)
