"""Lower jaw profiles in the eye frame, in millimetres."""
import numpy as np

from .sitter import g, gate

# Distance below the eyes at the lip seam, setback at the point of the
# chin, rise at the underside and rise on the return towards the throat.
PROFILE = {
    1: (60., 5.8, 1.6, 5.2),
    5: (68., 3.7, 3.1, 5.4),
    9: (62., 2.68, 2.22, 5.6),
    10: (61., 4.4, 1.36, 5.1),
    11: (59., 3.1, 1.9, 3.3),
    13: (61., 3.8, 1.7, 4.8),
}


def fit(s):
    """Turn the chin in under the lower lip and up behind the jaw.

    Treat the prominence and the underside separately. The low point
    belongs just behind the chin pad. Carry the curve up to the throat
    without narrowing the teeth, shifting the seal or lowering the ear.
    """
    if s.index not in PROFILE and s.index != 8:
        return
    x, y, z = s.p.T.copy()
    a, depth = abs(x), -z
    if s.index == 8:
        # Keep a low, broad crown beneath the swept hair. Use the
        # same contour under the armour in the opening.
        s.p[:, 2] -= 11.6*gate(z, 43., 115.)
        s.p[:, 2] -= (8.8-6.*gate(a, 9., 64.))*gate(z, 54., 107.)
        s.p[:, 1] -= 5.4*gate(y, 112., 167.)*gate(z, -55., 7.)
        s.p[:, 0] -= np.sign(x)*5.8*gate(a, 40., 70.)*gate(z, 6., 47.)
        # Tauron's cheeks are almost upright in the painting. Keep
        # the strong angle inside the line of the cheekbones.
        cheek = gate(depth, 9., 52.)*gate(y, 83., 38.)
        corner = g(depth, 73., 23.)*gate(y, 69., 32.)
        temple = gate(y, 85., 41.)*gate(z, -76., -34.)*gate(z, 43., 11.)
        # Taper outside the outer corner of the eye. The recessed cap
        # of the sclera, the lids and their margins share this clearance.
        sides = gate(a, 24., 67.)*(9.4*cheek+5.1*corner)
        s.p[:, 0] -= np.sign(x)*(sides+4.82*gate(a, 50., 72.)*temple)
        s.p[:, 2] -= 3.9*gate(y, 62., -2.)*gate(depth, 61., 97.)
        s.p[:, 1] += 1.6*gate(depth, 74., 91.)*gate(y, 13., -16.)
        return

    seam, inset, height, rise = PROFILE[s.index]
    pad = gate(depth, seam+9., seam+25.)*gate(a, 49., 16.)*gate(y, 27., -10.)
    s.p[:, 1] += inset*pad
    # Start the rise before the lowest point. A curve confined to the
    # underside leaves the round projection visible in three-quarter view.
    base = gate(depth, seam+13., seam+35.)*gate(y, 75., 41.)
    roll = gate(y, -20., 28.)*gate(y, 64., 27.)
    s.p[:, 2] += base*(height+rise*roll)*gate(a, 46., 21.)
    if s.index == 9:
        s.p[:, 0] -= 2.6*np.sign(x)*g(a, 29., 16.)*gate(depth, 73., 94.)*gate(y, 38., 9.)
    if s.index in (1, 5):
        width = 4.1 if s.index == 1 else 5.2
        corner = gate(depth, seam-4., seam+26.)*g(a, 41., 21.)*gate(y, 62., 13.)
        s.p[:, 0] -= width*corner*np.sign(x)
        s.p[:, 2] += 2.23*corner*gate(depth, seam+16., seam+35.)
    if s.index == 1:
        # A wide angle behind a leaner chin, without the forward ledge
        # between the masseter and the central chin pad.
        s.p[:, 0] -= np.sign(x)*(2.7*g(depth, 85., 17.)*g(a, 41., 18.)*gate(y, 45., 9.))
        s.p[:, 1] += 2.4*g(a, 34., 14.)*g(depth, 87., 15.)*gate(y, 21., -3.)
