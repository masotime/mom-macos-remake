"""Character-specific skull, lower face, cheek planes and cartilage.
Each is fitted from the neutral head. No generic male/female modifiers.
"""
import numpy as np
from .sitter import g, gate, interp


def block(s):
    pick = s.of
    x, y, z = s.orig.T
    a = np.abs(x)
    side = np.sign(x)
    skin = gate(y, 41, 5)
    eye = g(a, 32, 25)*g(z, 0, 13)*skin
    d = -z
    X, Y, Z = s.p.T
    # Vertical landmarks from the four paintings, in interocular units.
    # Preserve space for the upper gum, philtrum and lower jaw hinge.
    heights = [-124, -33, -14, 0, 12, 32, 47, 58, 72.5, 84, 96, 110, 118, 134, 209, 260]
    target = pick(
        [-124, -33, -14, 0, 12, 32.7, 45.8, 57, 70.5, 82, 94, 107, 115, 132, 209, 260],
        [-124, -33, -14, 0, 10, 27.5, 42, 50, 60.6, 69.6, 79, 94, 101.4, 121, 209, 260],
        [-124, -33, -14, 0, 11, 29., 42.8, 49.3, 61.8, 72.6, 82, 95, 101.4, 121, 209, 260],
        [-124, -33, -14, 0, 11, 31.4, 47.8, 54, 64.2, 73.7, 83.4, 96.7, 104, 121, 209, 260])
    Z[:] += (d-interp(d, heights, target))*gate(y, 143, 62)
    # Cheek width and the lower rear corner of the mandible are distinct
    # from the projection and width of the chin pad.
    band = [-65, -38, -14, 4, 25, 44, 60, 77, 88, 102, 116, 133, 158]
    breadth = pick(
        [1, 1.011, 1.012, 1.019, 1.024, 1.002, .984, .983, .98, .99, 1., 1., 1.],
        [1, 1.005, 1.012, 1.016, 1.029, 1.062, 1.126, 1.21, 1.265, 1.353, 1.302, 1., 1.],
        [1, .99, .963, .958, .953, .959, .951, .932, .913, .879, .883, .92, 1.],
        [1, .977, .947, .937, .929, .916, .904, .906, .911, .919, .96, .99, 1.])
    mask = gate(a, 22, 49)*gate(y, 95, 52)
    X[:] += x*(interp(d, band, breadth)-1.)*mask
    # Shape the face from the front of the chin through the angle of the
    # mandible. Leave a clean rise to the mandibular ramus behind it.
    q = g(d, 104, 24)*gate(y, 61, 4)
    X[:] += x*pick(.019, .212, -.064, -.025)*q*g(a, 12, 23)
    m = gate(d, 77, 115)*gate(y, 76, 11)
    Z[:] += m*(pick(.8, 2.15, 2.0, 3.25)*gate(a, 13, 48)+pick(.9, 2.4, 2.35, 1.46)*gate(y, 2, 43))
    Z[:] += gate(d, 68, 101)*g(a, 52, 17)*g(y, 30, 35)*pick(-1., -1.9, 1.6, 3.3)
    # Broad mass of the masseter and the anterior edge of the jaw.
    Y[:] -= g(a, 41, 21)*g(d, 71, 29)*skin*pick(-.15, 4.65, 2.35, 1.24)
    Y[:] -= g(a, 28, 13)*g(d, 94, 21)*skin*pick(.61, 5.15, 1.06, 1.47)
    Y[:] -= g(a, 6, 26)*g(d, 103, 16)*skin*pick(5.3, 8.6, 3.95, 6.65)
    Y[:] += g(a, 6, 18)*g(d, 88, 6)*skin*pick(1.27, .95, .64, 1.54)
    Y[:] += g(a, 0, 3.3)*g(d, 101, 8)*skin*pick(1.09, .83, .09, .43)
    # Zygoma: the long plane beneath the eye rolls through a softer
    # support on the cheek toward the corner of the mouth.
    cheek = g(a, 42, 23)*g(d, 29, 22)*skin
    Y[:] -= pick(7.45, 4.68, 4.31, 5.51)*cheek
    Y[:] -= g(a, 30, 16)*g(d, 29, 14)*skin*pick(-.1, 1.1, 1.65, 1.25)
    Y[:] -= g(a, 43, 18)*g(d, 48, 23)*skin*pick(-1.35, 1.59, 2.84, .31)
    Y[:] += g(a, 46, 16)*g(d, 56, 20)*skin*pick(3.69, .18, .13, .54)
    Y[:] += g(a, 51, 17)*g(z, 15, 21)*skin*pick(2., .25, .21, .13)
    # Superciliary arches and glabella.
    bridge = g(a, 10, 10)*g(z, 10, 11)*skin
    arch = g(a, 29, 25)*g(z, 14+.115*(a-30), 10)*skin
    Y[:] -= bridge*pick(2.87, 2.42, .07, 2.61)+arch*pick(3.9, 3.1, -.21, 3.11)
    Y[:] += eye*pick(.66, .48, .45, .32)
    Z[:] += g(a, 25, 18)*g(z, 17, 9)*skin*pick(.55, -.53, 1.85, -.37)
    # Eye-side asymmetry and a slant to Merlin's right brow.
    Z[:] += side*g(a, 36, 19)*g(z, 21, 14)*skin*pick(4.02, .2, .22, .31)
    Y[:] += g(a, 5.6+.20*(z-17), 2.8)*g(z, 16, 11)*skin*pick(2.5, 1.03, .0, 1.6)
    # The bridge runs up into the glabella. The large bony plane tapers
    # before the alar cartilages flare out to either side of the tip.
    base = g(a, 0, 15.4)*g(d, 25, 23)*gate(y, -9, -24)
    Y[:] -= base*pick(3.9, -1.6, -5.8, .68)
    tip = g(a, 0, 10.1)*g(d, 35, 9.6)*gate(y, -23, -34)
    Y[:] -= tip*pick(1.93, .66, .73, .53)
    Z[:] -= tip*pick(2.21, 1.1, -.62, 1.37)
    nose = g(a, 0, 24)*g(d, 34, 21)*gate(y, -12, -23)
    X[:] *= 1.+nose*pick(.013, .081, -.171, .046)
    X[:] += x*g(a, 7, 8)*g(d, 19, 14)*gate(y, -9, -23)*pick(-.12, .022, -.133, -.177)
    wing = g(a, 15., 5.91)*g(d, 39, 6.31)*gate(y, -16, -25)
    Y[:] -= wing*pick(2.86, 3.49, 1.08, 3.7)
    Z[:] += wing*pick(.44, -.56, .87, .51)
    # Upper lip and midface base. Give each the appropriate muzzle depth
    # before placing the lip edges and oral opening.
    Y[:] += g(a, 5, 28)*g(d, 67, 19)*gate(y, -6, -17)*pick(1.17, 2.27, 1.7, 2.11)
    Y[:] -= g(a, 23, 13)*g(d, 71, 16)*gate(y, 0, -12)*pick(1.4, 3.53, 1.62, 2.2)
    Y[:] += g(a, 20+(d-45)*.39, 4.2)*g(d, 56, 20)*gate(y, 3, -10)*pick(2.39, .93, .36, .86)
    # Set the corner of the jaw and the line running into the chin.
    # Separate the low, wide angle of Raven from the higher flare of Tlaloc.
    X[:] += side*g(a, 43, 16)*g(d, 88, 16)*gate(y, 56, 27)*pick(.0, 3.65, .14, -.72)
    X[:] -= side*g(a, 54, 16)*g(d, 58, 19)*gate(y, 54, 25)*pick(.27, -1.64, .13, 1.77)
    X[:] += side*g(a, 18, 12)*g(d, 111, 12)*gate(y, 38, 13)*pick(0., 2.23, .45, 1.12)
    Z[:] += g(d, 116, 13)*g(a, 5, 18)*gate(y, 39, 14)*pick(.5, .11, -.96, .16)
    Z[:] -= g(d, 95, 14)*g(a, 47, 13)*g(y, 25, 25)*pick(0., 4.83, 1.71, -1.2)
    Y[:] -= g(a, 40, 17)*g(d, 90, 13)*gate(y, 44, 6)*pick(.3, 3.75, -.25, .93)
    Y[:] -= g(a, 29, 14)*g(d, 102, 11)*gate(y, 34, 1)*pick(.16, 3.65, -.13, 1.36)
    Y[:] -= g(a, 8, 15)*g(d, 102, 13)*gate(y, 16, -4)*pick(0., .67, .76, .77)
    Y[:] += g(a, 8, 19)*g(d, 92, 9)*gate(y, 15, -6)*pick(.22, 1.03, -.13, .88)
    # Reduce the horizontal hollow at the front of the youthful cheek.
    Y[:] -= g(a, 40, 16)*g(d, 56, 18)*gate(y, 30, -7)*pick(.1, .72, 3.21, .98)
    # Lower neck is tucked inside the existing animated throat.
    taper = gate(d, 116, 158)
    X[:] *= 1.-.921*taper
    Y[:] += (62.-Y)*.942*taper
    Z[:] += np.maximum(0., -Z-131.)*.978


def sculpt(s):
    from .features import details
    details(s)
    from .edits import steps
    steps(s)
    from .bone import refine
    refine(s)
    from .nasal import fit
    fit(s)
    if s.index == 9:
        from .smile import form
        form(s)
    if s.fit:
        from .planes import model
        model(s)
    from .mandible import fit as jaw_profile
    jaw_profile(s)
    from .contours import fit as contour
    contour(s)
