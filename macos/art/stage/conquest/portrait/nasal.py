"""Facial profiles in the local eye frame, with 1 unit per mm.

Fit through the bridge, tip, folded rim and philtrum of the original skin.
Three sections define the roundness of the nose and the depth of its sill.
Work in undisturbed local coordinates so that the interior of each nostril
follows the wings. No new topology, change of camera, or overlaid geometry.
"""
import numpy as np
from scipy.interpolate import CubicSpline as Spline
from scipy.sparse import csr_matrix, diags
from .sitter import g, gate


def region(s):
    x, y, z = s.orig.T
    a, h, d = abs(x), -y, -z
    top = gate(d, -9., 8.)
    # Interpolate onto untouched cheek, brow and lip. The edge coincides
    # with a wide annulus of original skin, never a hard mask at the sill.
    width = gate(d, 8, 34.)
    lateral = gate(a, 16.+12.5*width, 6.+12.7*width)
    back = gate(h, 7.6+6.1*width, 14.7+8.3*width)
    bottom = gate(d, 62., 50.)
    eyes = 1.-gate(a, 10, 16.5)*gate(d, 15., 6.)
    lip = 1.-gate(d, 54., 62.)*gate(a, 21, 8)
    return (top*back*bottom*eyes*lip*lateral)[:, None]


def fair(s, xyz, w, iterations=3):
    F = np.asarray(s.faces)
    # Smooth the displacement of the two transitions in tangent space,
    # respecting the subdivided edge flow along the inner nostril.
    E = np.column_stack([F.ravel(), np.roll(F, 1, axis=1).ravel()])
    X, H, D = (s.orig*[1., -1., -1.]).T
    A = abs(X)
    near = gate(H, 7., 17.)*gate(A, 32., 20.)*gate(D, -6., 4.)*gate(D, 65., 55.)
    B = csr_matrix((np.ones(len(E)), E.T), shape=(len(xyz),)*2)
    B = diags(1./np.maximum(.1, B.sum(axis=1).A.ravel()))@B
    d = xyz-s.orig
    outer = gate(H, 27., 14.)*gate(A, 12., 17.)
    body = gate(A, 14., 6.)*gate(D, 43., 52.)
    outer = np.maximum(outer, body)
    n = .82*near[:, None]
    for j in range(iterations):
        step = (B@d)-d
        d += step*n
    p = d+s.orig
    k = .52*(near*outer)[:, None]
    for j in range(iterations):
        step = B@p-p
        p += step*k
    return p


def arched(s, section):
    t = s.of
    x, h, d = (s.orig*np.array([1., -1., -1.])).T
    a = abs(x)
    # Each column is a station along the medial line of the original
    # surface. Tip, lower tip, columella, then infratip break into the lip.
    orig = [-9., 0., 6., 11., 16., 21., 26., 31., 35.7, 39., 41.5, 44., 46., 48., 52.8, 58.5, 70.]
    front = [19., 20., 22.95, 26.75, 31., 35.1, 38.81, 41.5, 42.24, 41.48, 39.96, 36.83, 32.38, 29.33, 28.11, 29.33, 30.]
    Z = t([-9, 0, 5.8, 11.3, 16.4, 21.4, 26.7, 32.4, 37.4, 40.7, 43.2, 45.1, 46.6, 48.3, 52.5, 58.5, 70.],
        [-9, 0, 5.3, 9.6, 13.7, 18.5, 22.9, 27.9, 32.2, 35.3, 37.5, 39.7, 41.1, 42.8, 46.2, 49.7, 62.],
        [-9, 0, 5.4, 9.9, 14.8, 19.1, 23.4, 27.4, 31.4, 34.5, 36.65, 38.6, 39.7, 41., 44.2, 49.35, 62.],
        [-9, 0, 5.8, 10.8, 16., 20.8, 26., 31.6, 36.9, 40.1, 42.4, 45.2, 46.51, 48., 51., 55.8, 65.])
    H = t([20., 22.1, 25.3, 29.5, 34., 37.6, 40.4, 42.9, 44.61, 44.53, 42.9, 39.72, 35.28, 30.57, 28.43, 29.5, 30.],
        [21., 19.3, 21., 24.2, 27., 30.1, 33.2, 36.1, 38.52, 38.54, 37.1, 34.8, 32.1, 29.89, 28.4, 29.1, 31.],
        [16., 15.8, 17.4, 19.9, 23.4, 26.5, 29.47, 33.11, 36.51, 36.78, 35.6, 32.9, 30.1, 27.48, 26.31, 27.7, 29.],
        [21., 20.14, 22.9, 26.57, 30.33, 33.86, 36.5, 39.01, 41.6, 41.83, 40.89, 37.95, 34.3, 30.31, 28.53, 29.9, 31.])
    def path(p):
        return Spline(orig, p, bc_type='natural')(np.clip(d, -9., 70.))
    # Swept section of the frontal ridge. The side wall is anchored
    # independently to the front of the upper maxilla.
    shift = path(np.subtract(H, front))
    line = path(Z)
    w = gate(d, 10., 36.)
    width = t(.953, 1.035, .929, .899)*(1.-w)+t(1.018, 1.071, .884, 1.002)*w
    X = x*width
    ridge = g(a, 0, 13.)*gate(h, 12., 26.)
    atten = gate(h, 14, 28.)
    Y = h+shift*ridge
    mid = g(d, 32., 16.)
    Y += g(a, 13., 8.1)*mid*atten*t(.95, 1.93, -1.05, 1.24)
    Y += g(a, 14., 15.)*gate(h, 34., 18.)*g(d, 35., 24.)*t(.24, 1.91, 3.51, 1.54)
    # Where nasal cartilage diverges from the dorsum.
    side = g(a, 11.1, 3.31)*g(d, 32.9, 5.91)*gate(h, 18., 32.)
    Y -= side*t(2.57, 1.36, 1.38, 2.51)
    Y -= g(a, 10.44, 3.14)*g(d, 37.73, 2.94)*gate(h, 22., 34.)*t(1.56, 1.09, .83, 1.43)
    # Glabella is angular on Tlaloc, softer on Freya.
    Y -= g(a, 7.1, 4.74)*g(d, 18., 15.)*t(1.54, 1.15, 1.14, 2.67)*atten
    Y -= g(a, 17.9, 2.94)*g(d, 36.4, 5.41)*gate(h, 30., 18.)*t(.76, 1., .48, 1.17)
    # The nostril is an actual aperture below a fleshy rim, with the
    # tighter inner curve blending into the base of the septum.
    leaf = g(a, 14.8, 4.45)*g(d, 39., 5.2)*gate(h, 20., 28.)
    Y += leaf*t(.81, 1.37, 1.19, 1.14)
    Y += g(a, 10.8, 4.25)*g(d, 41.5, 2.7)*gate(h, 24., 31.)*t(.57, .71, .62, .72)
    # Fullness below the lateral wing, which bends around the corner.
    Y += g(d, 45.6, 3.4)*g(a, 10., 6.54)*gate(h, 17., 24.)*t(1.12, 1.62, 1.29, 1.45)
    Y += g(d, 49., 5.6)*g(a, 6.71, 4.71)*gate(h, 12., 22.)*t(.79, 1.44, 1.12, 1.)
    Z = line.copy()
    lateral = gate(a, 4., 12.)
    Z += lateral*g(d, 36., 11.8)*t(-2.34, -.20, .61, -1.16)
    # More space where the rounded tip turns either side of centre.
    Z -= g(a, 8., 4.2)*g(d, 41.81, 5.22)*t(.73, .83, .46, .89)*gate(h, 26., 34.)
    Z -= g(a, 10.8, 4.21)*g(d, 45., 3.53)*gate(h, 32., 24.)*t(.53, 1.27, .40, 1.01)
    Z += g(a, 15., 3.95)*g(d, 42.71, 5.4)*t(.88, 1.01, .73, .9)
    Z += g(a, 4., 2.84)*g(d, 43.61, 3.67)*gate(h, 30., 37.)*t(.36, .39, .24, .44)
    X += np.sign(x)*g(d, 42., 5.)*g(a, 10., 5.)*t(.11, .38, .11, .38)
    X += t(.36, -.14, -.22, .31)*g(a, 0, 10.)*g(d, 33., 10.41)
    Y += t(.52, .41, .29, .49)*g(a, 3.5, 2.7)*g(d, 36.7, 4.46)*gate(h, 29., 37.)
    Y += x*t(.024, -.017, -.009, -.019)*g(a, 0., 20.)*g(d, 38., 13.)
    # Broader, softer alar rolls below the tip. The medial ends of the
    # nostrils are tucked into the underside and partly lost in the front
    # view. The sill comes forward to meet the lower lip of the opening.
    roll = g(a, 9.42, 5.02)*g(d, 40.84, 3.13)*gate(h, 24, 33)
    Z += roll*t(.97, 1.67, 1.25, 1.12)
    Z -= g(a, 8., 6.3)*g(d, 44.67, 3.17)*gate(h, 34., 25.)*t(.53, .61, .63, .41)
    Y += g(a, 9.8, 7.)*g(d, 45.1, 3.9)*gate(h, 34., 25.)*t(.93, 1.18, .74, .99)
    Y += g(a, 11., 5.)*g(d, 40.27, 4.14)*gate(h, 26., 34.)*t(.43, .43, .32, .51)
    # Fuller pad, soft bulge on the outer curve of each nostril. Give
    # the bridge and tip a distinct junction in profile.
    Y += g(a, 2.78, 5.43)*g(d, 35.31, 6.43)*gate(h, 26, 36)*t(.91, 1.63, 1.11, 1.48)
    Y += g(a, 14., 4.19)*g(d, 36., 4.86)*gate(h, 22., 28.)*t(.81, .56, .77, .77)
    X += np.sign(x)*g(a, 14.4, 5.81)*g(d, 37.4, 6.31)*t(.57, .94, -.35, .91)
    Y -= g(a, 2.2, 6.)*g(d, 23., 11.)*t(.13, .71, 1.17, .27)
    Y += g(a, .1, 6.)*g(d, 15., 4.91)*t(.72, .36, .00, .33)
    Y -= g(a, 9.31, 3.95)*g(d, 36., 5.7)*gate(h, 28., 36.)*t(.96, .78, .42, .92)
    Z -= g(a, 1.2, 5.76)*g(d, 34.1, 7.)*t(.57, .87, .53, .61)
    Z -= g(a, 9.8, 6.6)*g(d, 39.5, 7.)*t(.33, .45, -.21, .21)
    # Soften and advance the neck of the columella. Maintain the philtrum
    # without driving its groove or columns through the surrounding skin.
    Y += g(a, 0., 10.5)*g(d, 49.1, 5.47)*gate(h, 22., 27.)*t(.72, .85, .22, .5)
    # Crown a soft slope above the nostril and roll it gently into
    # the cheek. Maintain an open underside when seen below eye level.
    Z -= roll*t(.49, .43, .83, .63)
    Y -= g(a, 8., 7.)*g(d, 45., 4.)*gate(h, 34., 25.)*t(.46, .34, .91, .93)
    Z += g(a, 11., 6.)*g(d, 44.97, 3.4)*gate(h, 32., 25.)*t(.25, .15, .42, .16)
    Z += g(a, 5., 9.)*g(d, 37.3, 7.1)*gate(h, 26., 33.)*t(.39, .82, .59, .84)
    Y -= g(a, 14.2, 6.)*g(d, 42., 5.52)*gate(h, 21., 31.)*t(.97, 1.38, .63, .68)
    Y += g(a, 12.14, 5.24)*g(d, 37.3, 4.4)*gate(h, 24., 31.)*t(.21, .39, .42, .59)
    X -= np.sign(x)*g(a, 17.2, 4.66)*g(d, 39.1, 4.21)*t(.56, 1.32, -.58, .89)
    Y += g(a, 0, 6.77)*g(d, 28.12, 6.42)*t(-.73, 1.21, 1.53, .46)
    Y += g(a, 7.1, 3.91)*g(d, 29.4, 6.79)*t(-.17, -.63, .46, -.96)
    Z -= g(a, 12.71, 6.)*g(d, 37.41, 7.9)*t(-.61, -.68, .21, .1)
    Z += g(a, 0, 5.84)*g(d, 42., 4.6)*t(1.14, .00, .65, .79)
    Y += g(a, 1., 9.91)*g(d, 37.71, 7.68)*t(.68, .29, 1.77, -.19)
    Y += g(a, 0., 7.97)*g(d, 17.71, 7.73)*t(.49, .76, 1.31, 1.26)
    Y -= g(a, 0., 10.8)*g(d, 5.31, 5.69)*t(.64, .87, .53, .21)
    if section >= 1:
        Y += g(a, 0., 12.)*g(d, 34.3, 6.88)*t(-.88, .91, -.79, -1.17)
        Y += g(a, 5., 9.)*g(d, 19., 6.2)*t(.69, .37, .39, .69)
        Y -= g(a, 0., 8.)*g(d, 30., 4.97)*t(.84, .83, 1.29, .64)
        Y += g(a, 9., 5.16)*g(d, 37.2, 5.3)*t(.83, .64, .63, .66)
        X += np.sign(x)*g(a, 9., 6.)*g(d, 35., 9.7)*t(.36, .81, -.18, -.51)
        Z += g(a, 0., 6.)*g(d, 35.8, 7.14)*t(.67, -.78, -.48, -.44)
        Y -= g(a, 10., 3.64)*g(d, 39., 5.)*gate(h, 26., 35.)*t(.73, .89, .74, .61)
        Z += g(a, 13.71, 6.)*g(d, 41.41, 5.9)*t(-.53, -.84, .61, .29)
        Z += g(a, 15.3, 3.61)*g(d, 43.11, 4.46)*t(.63, .91, .31, .82)
    if section == 2:
        Y += g(a, 4., 11.31)*g(d, 40.1, 9.)*t(.12, .87, -.54, .63)
        Y += g(a, 9., 5.1)*g(d, 45.6, 3.9)*gate(h, 34., 25.)*t(.61, 1.04, .86, .57)
        Z += g(a, 8., 4.1)*g(d, 41.07, 3.2)*gate(h, 27., 35.)*t(.37, .83, .42, .32)
        Z -= g(a, 5., 7.)*g(d, 46.1, 2.7)*gate(h, 36., 27.)*t(.21, .28, .09, .23)
        Y -= g(a, 1., 5.7)*g(d, 43., 3.17)*t(.7, .16, .55, .69)
    return np.column_stack([X, -Y, -Z])


def control(s, section):
    t = s.of
    out = arched(s, section)
    w = region(s)
    rerouted = s.p+(out-s.p)*w
    yy = -rerouted[:, 1]
    zz = -rerouted[:, 2]
    xx = abs(rerouted[:, 0])
    # Join to the lip plane with a smooth column along each side of
    # the philtrum. Tone down a steep transverse groove above the lip.
    base = t(53., 48., 47.4, 52.6)
    mask = g(zz, base, 4.9)*g(xx, 1.3, 10.6)*gate(yy, 17, 25)
    valley = t(28., 29.8, 26.4, 29.3)
    proposed = valley+.15*(zz-base)+.56*g(xx, 4.33, 2.1)-.048*(xx-3.7)**2
    yy += mask*(proposed-yy)*.87
    rerouted[:, 1] = -yy
    rerouted = fair(s, rerouted, w, iterations=5)
    xx, yy, zz = rerouted.T.copy()
    surface = gate(yy, 3., -17.)
    upper = g(xx, 0., 16.33)*g(zz, -49., 12.41)*surface
    xx = abs(xx)
    # Set the tip about the cheeks and upper lip. Preserve the eye and lip margins.
    rerouted[:, 1] -= upper*t(.51, .24, 1.81, .78)
    rerouted[:, 1] -= g(xx, 6., 14.)*g(zz, -54., 8.)*surface*t(.5, .14, .41, .54)
    rerouted[:, 1] += g(xx, 27., 15.)*g(zz, -39., 19.)*surface*t(.17, .33, 1.54, .47)
    return rerouted


def shape(s):
    t = s.of
    start = control(s, 0)
    # Keep the wider tip of Raven. There is a subtle ridge at the nasal
    # bone for him, unlike the narrower, more vertical face on Tlaloc.
    bias = t(.58, .43, .26, .45)
    m = t(.19, .13, .45, .27)
    xyz = (1.-bias-m)*start+bias*control(s, 1)+m*control(s, 2)
    x, h, d = (s.orig*np.array([1., -1., -1.])).T
    a = abs(x)
    front = gate(h, 9., 23.)
    X, Y, Z = xyz.T
    # Define each silhouette as one continuous line across the different
    # planes over the nasal bone / upper cartilages / supratip / tip.
    def keel(u, v, w, taper=0):
        Y[:] -= g(a, 0, v)*g(d, u, w)*front*taper
    keel(16., 8., 9.2, t(.64, -.22, -.42, -.44))
    keel(27., 7.4, 7.4, t(.42, .13, -.64, -.31))
    keel(36., 7.3, 6.11, t(-.65, -.53, -.16, -.93))
    # Plane of transition between the side of the nose and the cheek,
    # plus a rounder outer rim.
    wing = g(d, 37.41, 6.72)*g(a, 15., 4.7)*gate(h, 18., 27.)
    Y -= wing*t(.41, .46, .44, .52)
    X += np.sign(x)*wing*t(.55, .37, .49, .86)
    # Keep the inner wing from receding too high at its medial attachment.
    flap = g(a, 9.5, 5.36)*g(d, 41.72, 3.5)*gate(h, 25., 34.)
    Z -= flap*t(.64, .19, .18, .82)
    Y -= flap*t(.56, .17, .17, .23)
    # Broader underside of the tip on Raven, smaller and rounder on Freya.
    roundness = g(d, 37., 6.5)*g(a, 5.4, 3.8)*gate(h, 27., 37.)
    Y -= roundness*t(.07, .42, -.09, -.05)
    X += np.sign(x)*roundness*t(.13, .69, -.39, -.13)
    Z -= g(d, 39., 6.4)*g(a, 1., 6.52)*gate(h, 28., 38.)*t(.48, -.24, -.24, .37)
    full = xyz.copy()
    # Slope between the wings, and keep the tip behind the silhouette
    # implied by the lips.
    keel(34.7, 10.1, 9., t(.76, -1.24, -.38, -.93))
    keel(24.7, 6.7, 5.71, t(.54, -.38, -.92, -.46))
    Z -= g(a, 1., 8.1)*g(d, 36., 7.8)*gate(h, 27., 36.)*t(.69, .55, -.51, .36)
    Z -= flap*t(.5, .37, -.29, .34)
    Z += g(a, 13., 5.)*g(d, 44., 3.7)*gate(h, 31., 25.)*t(.51, .27, -.31, .14)
    Y += g(a, 11.43, 6.4)*g(d, 41.7, 6.3)*gate(h, 18., 26.)*t(.78, .64, .46, .44)
    X += np.sign(x)*g(d, 34., 8.)*g(a, 8., 4.41)*gate(h, 26., 36.)*t(.12, .48, .14, -.44)
    sloping = xyz.copy()
    # Reattach along the nasolabial crease and roll the alae underneath.
    Y += g(a, 17.3, 2.71)*g(d, 39., 6.33)*gate(h, 12., 21.)*t(.93, 1.36, .63, 1.42)
    Y += g(a, 12.7, 2.38)*g(d, 32., 4.51)*gate(h, 15., 28.)*t(.63, .76, .59, .78)
    X += np.sign(x)*wing*t(.34, .36, .01, .49)
    Z -= g(d, 35., 6.1)*g(a, 10.66, 4.71)*gate(h, 22., 32.)*t(.82, .93, .63, .59)
    Y -= g(d, 42., 4.1)*g(a, 14.1, 4.71)*gate(h, 22., 31.)*t(.96, .69, .34, .94)
    Z += g(d, 42., 5.37)*g(a, 1., 6.11)*gate(h, 27., 38.)*t(.48, .53, .44, .42)
    return full*t(.39, .59, .31, .26)+sloping*t(.41, .2, .5, .31)+xyz*t(.20, .21, .19, .43)


def cheek(s, xyz, strength=1.):
    t = s.of
    x, y, z = xyz.T.copy()
    a = abs(x)
    h = -y
    d = -z
    sign = np.sign(x)
    front = gate(h, -13., 9.)*gate(a, 67., 56.)*gate(d, 9., 18.)
    lip = 1.-gate(a, 33., 23.)*gate(d, 41., 53.)*gate(d, 81., 72.)
    side = front*gate(a, 19., 28.)*lip
    # Smooth diagonal turn from temple, under malar body to the mouth.
    # Keep the high zygoma visible, fill the separate round dimple.
    bulge = g(a, 43., 16.33)*g(d, 27.-.26*(a-36.), 13.11)
    hollow = g(a, 41., 13.41)*g(d, 44.-.58*(a-40.), 13.14)
    # The cheek is one plane to either side of the alar muscle, which turns
    # into the smile. Keep the surface continuous outside the lips.
    mid = g(a, 32., 18.)*g(d, 41.71, 19.)
    Y = xyz[:, 1]
    X = xyz[:, 0]
    Z = xyz[:, 2]
    Y += strength*side*(bulge*t(1.94, .37, .37, 1.83)-hollow*t(1.09, .14, -.29, 1.71)+mid*t(.14, .18, 2.12, .12))
    X += strength*side*sign*(mid*t(.11, 0., .25, .19)-hollow*t(.03, .18, .35, .04))
    # Let the front of the muzzle turn gradually over the incisors.
    Y -= strength*front*gate(h, 5., 18.)*g(a, 20., 6.76)*g(d, 46., 11.4)*t(.44, .71, 1.13, 1.06)
    # Jawline, soften a cleft shading vertically across the whole chin.
    chin = g(d, 89., 12.)*gate(h, 2., 17.)
    Y -= strength*front*chin*g(a, 0., 5.3)*t(.4, 1.08, .72, .67)
    Y += strength*front*chin*g(a, 14., 10.)*t(.13, .33, -.29, .15)
    # Round the jaw from the oral commissure to the tip of the chin.
    X += strength*sign*g(a, 36., 18.)*g(d, 82., 14.5)*gate(h, -31., 0.)*t(.03, .57, 2.15, .51)
    Z -= strength*gate(h, -24., -1.)*g(a, 33., 19.)*g(d, 88., 16.)*t(.27, .71, 1.16, .46)
    Y -= strength*gate(h, -17., 5.)*g(a, 35., 15.41)*g(d, 78., 12.7)*t(.43, .46, 1.36, .74)
    # Keep the weight of the upper lip below the middle of the nose.
    Y -= strength*g(a, 9., 12.)*g(d, t(55., 48., 48., 54.), 4.3)*gate(h, 20., 26.)*t(.15, .74, .07, .66)
    # Relax the skin between the sculpted landmarks, preserving the profile
    # and all eyelid and lip details. No remeshing.
    F = np.asarray(s.faces)
    E = np.column_stack([F.ravel(), np.roll(F, 1, axis=1).ravel()])
    B = csr_matrix((np.ones(len(E)), E.T), shape=(len(xyz),)*2)
    B = diags(1./np.maximum(.1, B.sum(axis=1).A.ravel()))@B
    weight = np.maximum.reduce([
        side*gate(d, 83., 71.)*.77,
        gate(h, -11., 10.)*gate(d, 72., 82.)*gate(d, 106., 97.)*gate(a, 57., 40.)*.66,
        gate(a, 34., 16.)*gate(d, 40., 48.)*gate(d, 56., 49.)*gate(h, 14., 23.)*.32])
    for j in range(round(14*strength)):
        xyz += weight[:, None]*(B@xyz-xyz)
    return xyz


def cast(s):
    t = s.of
    xyz = shape(s)
    a, h, d = (s.orig*np.array([1., -1., -1.])).T
    a = abs(a)
    # Preserve a little light inside the alar rim near the tip.
    Y = xyz[:, 1]
    Z = xyz[:, 2]
    rim = g(a, 10.4, 4.93)*g(d, 41.81, 3.26)*gate(h, 26., 34.)
    Z += rim*t(.36, .97, .22, .62)
    Y += g(a, 10., 6.)*g(d, 45.9, 3.83)*gate(h, 34., 24.)*t(.45, .79, .27, .71)
    Z -= g(a, 4., 5.6)*g(d, 43.1, 3.92)*gate(h, 28., 37.)*t(.34, .47, .43, .47)
    Y += g(a, 2., 6.8)*g(d, 39., 7.7)*gate(h, 29., 39.)*t(.13, .41, .29, .16)
    return cheek(s, xyz, t(1.11, .91, 1.19, 1.21))


def touch(s, xyz):
    t = s.of
    x, y, z = xyz.T.copy()
    a, h, d = abs(x), -y, -z
    front = gate(h, 2., 16.)
    # Soften the labiomental fold and the vertical cleft.
    Y = xyz[:, 1]
    Z = xyz[:, 2]
    X = xyz[:, 0]
    Y -= g(a, 1., 7.1)*g(d, 88., 10.9)*front*t(.14, .29, .53, .31)
    Y += g(a, 10., 21.)*g(d, 93., 12.)*front*t(.05, .19, .16, -.27)
    # Give Tlaloc a flatter ridge and gently undulating tip, Raven a more
    # open nostril and Freya a small supratip dip.
    X += np.sign(x)*g(a, 10., 5.7)*g(d, t(40., 37., 35., 40.), 5.37)*gate(h, 20., 30.)*t(.03, .4, .09, .58)
    Y -= g(a, 4.72, 5.)*g(d, t(40., 37., 35., 40.), 4.3)*gate(h, 23., 33.)*t(.05, .27, .18, .58)
    Z += g(a, 9., 5.)*g(d, t(42., 37., 35., 41.), 3.51)*gate(h, 24., 30.)*t(.11, .49, .16, .23)
    Z -= g(a, 2., 6.3)*g(d, t(42., 37., 35., 41.), 4.71)*gate(h, 26., 33.)*t(.27, .41, .16, .03)
    Y -= g(a, 0., 7.33)*g(d, 27., 9.73)*gate(h, 18., 30.)*t(-.11, .22, -.47, .44)
    # Soften the high whisker line and widen the lip at corner transitions.
    z0 = t(61., 56., 60., 61.)
    Y -= g(a, 11., 9.)*g(d, z0, 6.)*gate(h, 18., 26.)*t(.19, .27, .39, .31)
    Y -= g(a, 24., 4.83)*g(d, z0-3., 3.)*gate(h, 4., 17.)*t(0., .18, .27, .31)
    return xyz


def fit(s):
    s.p[:] = touch(s, cast(s))
    s.attrs['neutral'] = s.p.copy()*.001


def flush(s, tint):
    a, y, z = s.p.T
    a, h, d = abs(a), -y, -z
    front = gate(h, -11., 9.)
    if s.form in (0, 12):
        tone = np.array([.346, .145, .083] if s.form == 0 else [.359, .122, .052])
        tint += (tone-tint)*(g(a, 37., 15.)*g(d, 41.-.21*(a-38.), 12.7)*front*(.43 if s.form == 0 else .26))[:, None]
    # Shape the reflected warmth around the rim at the skin, where the
    # diffuse colour turns away from the side plane.
    hue = np.array(s.of([.42, .174, .092], [.31, .102, .037], [.657, .227, .138], [.362, .123, .043]))
    mask = g(a, 14., 5.1)*g(d, s.of(41.6, 37., 35.3, 41.), 6.1)*gate(h, 14., 24.)
    tint += (hue-tint)*mask[:, None]*.47
    return tint


def pigment_region(s, region):
    x, y, z = s.p.T
    a, h, d = abs(x), -y, -z
    f = s.of
    lip = f(41.76, 36.65, 35.21, 40.56)
    # Replace brushed-in horizontal stripes across the rims with the
    # skin's own fine surface texture. The reflected light defines them.
    ellipse = np.hypot((a-11.)/13.1, (d-lip)/9.46)
    shadow = gate(ellipse, 1.5, .52)*gate(h, 9., 18.)
    # Preserve pigment around the bridge and tip. Allow the side
    # plane to roll into the socket in the incident light.
    shadow *= .22+.78*gate(a, 3., 11.)
    return region*(1.-shadow*f(.967, .89, .72, .98))
