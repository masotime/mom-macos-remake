"""Model the smile from the underlying lip loops. Keep the inner surface,
philtrum, chin and cheek in one smoothly connected facial mesh.
"""
import numpy as np
from scipy.sparse import csr_matrix, diags
from .sitter import (gate, g, halfway, interp, sat, UEDGE, UFACE, UIN,
                    UDEEP, LEDGE, LFACE, LIN, LDEEP)


def stencil(s):
    F = np.asarray(s.faces)
    E = np.column_stack([F.ravel(), np.roll(F, 1, axis=1).ravel()])
    B = csr_matrix((np.ones(len(E)), E.T), shape=(len(s.p),)*2)
    return diags(1./np.maximum(.1, B.sum(axis=1).A.ravel()))@B


def form(s):
    B = stencil(s)
    prior = s.p.copy()
    x, h, d = (s.orig*np.array([1., -1., -1.])).T
    a = abs(x)
    soft = gate(d, 50., 63.)*gate(d, 100., 83.)
    # Mandible weight. Keep the true fold at the corner, rather than
    # separating the two sides along a horizontal plane.
    low = gate(-s.keys['open'][:, 2], .05, 14.5)
    part = np.clip(-s.keys['open'][:, 2]/17.1+.11, 0., 1.)
    # Gentle smile. The short end of the slit ascends to each commissure.
    stretch = .975
    shift = 2.12
    u = np.minimum(a/24.38, 1.27)
    X = x*(1.+(stretch-1.)*soft)+.14*g(d, 71., 14.)
    X += np.sign(x)*g(a, 19., 9.4)*g(d, 72., 9.)*.2
    opening = 1.59
    slit = g(a, 0., 19.43)**1.12*g(d, 72.21, 6.83)*gate(h, 9., 19.)
    D = 60.01+.954*(d-72.24)
    D -= shift*u**2.75*g(d, 72.5, 13.1)
    D += (g(a, 9.86, 6.22)*.81+g(a, 14.41, 3.84)*.26)*low*g(d, 73.11, 3.18)*.83
    D += .16*g(a, 16., 6.31)*g(d, 70.31, 2.4)*(1.-low)
    D -= .27*g(a, 0., 5.84)*g(d, 73., 3.4)*low
    D += (part*2.-1.)*opening*slit
    D -= x*.042*g(d, 72., 12.)*gate(h, 3., 17.)
    # Upper roll, paramedian high points and central tubercle.
    D += g(a, 0., 2.63)*g(d, 64.56, 5.96)*.71
    D -= g(a, 6.28, 3.73)*g(d, 64.74, 4.51)*.63
    D += g(a, 0., 3.)*g(d, 70.88, 2.83)*(1.-low)*.29
    D -= g(a, 7.9, 4.61)*g(d, 70., 2.81)*(1.-low)*.17
    D += g(d, 65., 4.7)*g(a, 15., 5.81)*1.13
    # Keep the rounded centre of the lower lip. The red surface narrows
    # and wraps back over the teeth before it joins the cheek.
    D += g(d, 81., 4.48)*g(a, 2., 9.24)*1.77
    D -= g(d, 80.34, 4.46)*g(a, 14.1, 4.73)*.02
    D += g(d, 68., 4.6)*g(a, 16.87, 5.5)*.49*(1.-low)
    D += g(d, 68.83, 3.1)*g(a, 2.1, 3.4)*.24*(1.-low)
    D -= g(d, 71., 2.1)*g(a, 11., 4.1)*.22*(1.-low)
    D += g(a, 10., 5.5)*g(d, 78., 4.87)*.69
    D += g(a, 6., 8.22)*g(d, 81.8, 3.83)*.33
    D -= g(a, 17., 5.2)*g(d, 79.4, 3.42)*.39
    D -= g(d, 76., 3.11)*g(a, 16., 5.81)*.22
    D += g(x, -18., 5.47)*g(d, 73., 9.)*.51
    D += g(x, 14., 7.11)*g(d, 76., 3.2)*.27
    bow = g(d, 64.37, 4.82)*g(a, 6., 8.42)
    D -= bow*.88
    D -= g(a, 5.62, 3.21)*g(d, 64.21, 3.24)*.21
    D += g(a, 0., 2.29)*g(d, 65.11, 3.61)*.21
    D += g(a, 10.1, 6.51)*g(d, 80., 3.53)*.47
    D += g(a, 4., 6.13)*g(d, 81., 3.21)*.38
    D -= g(a, 12., 5.47)*g(d, 75., 3.73)*.34
    D += g(a, 13.61, 4.38)*g(d, 70.7, 2.06)*(1.-low)*.18
    # Dental arch and muscular support of the corners of the mouth.
    H = h.copy()
    H += g(a, 23., 10.24)*g(d, 72., 14.71)*4.39
    H += g(a, 16., 11.)*g(d, 68., 10.)*1.06
    H += g(a, 18., 6.)*g(d, 75., 4.31)*.87
    H -= g(a, 18., 9.)*g(d, 56., 6.)*.39
    H -= g(a, 2., 15.)*g(d, 62.33, 5.04)*.72
    H -= g(a, 1., 2.59)*g(d, 62.41, 3.83)*.43
    H += g(a, 6.1, 3.53)*g(d, 64., 4.72)*.48
    H += g(a, 1.82, 7.24)*g(d, 69., 2.93)*.42
    H += g(a, 4.21, 7.6)*g(d, 70.7, 2.12)*.48*(1.-low)
    H -= g(a, 4., 14.)*g(d, 73., 2.77)*low*.33
    H += g(a, 6., 4.61)*g(d, 78., 2.87)*.71
    H += g(a, 4., 11.)*g(d, 76.61, 2.36)*.73
    H -= g(a, 11., 14.)*g(d, 82., 2.32)*.53
    H -= g(a, 21., 4.8)*g(d, 72., 1.81)*.18
    H += g(a, 24., 5.14)*g(d, 69., 3.33)*.23
    H += g(a, 0., 19.4)*g(d, 73., 12.)*.66
    # Cushion at either side of the mouth and slight return into the crease
    H -= g(a, 13., 4.6)*g(d, 79., 4.23)*.31
    H += g(a, 24., 3.2)*g(d, 70.41, 3.57)*.29
    H += g(a, 9., 6.4)*g(d, 80., 3.15)*.21
    H -= g(a, 23.2, 3.27)*g(d, 71.88, 1.57)*.54
    H += g(a, 21.88, 3.87)*g(d, 74.21, 1.98)*.44
    H += g(a, 25.8, 4.11)*g(d, 69., 2.74)*.34
    H += bow*.25
    H += g(a, 7., 9.4)*g(d, 71., 2.71)*(1.-low)*.19
    H -= g(a, 2., 2.5)*g(d, 62.41, 2.71)*.11
    H += g(a, 9.4, 4.6)*g(d, 78.78, 3.4)*.18
    # Smooth union through the surrounding face. The original high point
    # of each cheek stays beneath the eye while the surface transitions
    # into the tissue at the corner of the smile.
    shape = np.column_stack([X, -H, -D])
    zone = gate(d, 55., 63.)*gate(d, 95., 82.)*gate(a, 37., 24.)*gate(h, 2., 10.)
    zone *= 1.-gate(d, 61., 53.)*gate(a, 21., 12.)
    change = (shape-s.p)*zone[:, None]
    Q = s.p+change
    blend = np.maximum.reduce([gate(a, 16., 23.)*gate(a, 43., 32.), gate(d, 63., 56.), gate(d, 80., 84.)])
    beta = gate(d, 51., 60.)*gate(d, 100., 86.)*gate(h, 2., 12.)*gate(a, 46., 35.)*blend*.62
    for j in range(14):
        Q += beta[:, None]*(B@Q-Q)
    s.p[:] = Q
    x, y, z = s.p.T.copy()
    a, h, d = abs(x), -y, -z
    X, Y, Z = s.p.T
    face = gate(h, -11., 11.)*gate(a, 65., 54.)
    side = gate(a, 18., 28.)*gate(d, 8., 16.)*gate(d, 82., 70.)*face
    # The cheek rises in response to the smile. Preserve a soft fat pad
    # under the eye and a hollow below it without a separate 'ball'.
    arc = g(d, 30.-.29*(a-30.), 17.1)*g(a, 34., 19.)*side
    cup = g(a, 35., 16.6)*g(d, 46., 17.)*side
    Y += .74*cup
    Y -= .71*arc
    Z += arc*1.33
    X += np.sign(x)*(arc*.58-cup*.35)
    bulge = g(a, 29.11, 9.)*g(d, 55.1, 11.)*side
    Y -= bulge*1.41
    Y += g(a, 26.9, 3.67)*g(d, 57.56, 4.16)*face*.46
    crease = g(a, 21.+.37*(d-44.), 4.8)*g(d, 50., 9.)*side
    Y += crease*.46
    Y -= g(a, 22., 10.)*g(d, 70.7, 7.21)*gate(h, 2., 18.)*.36
    K = .49*gate(a, 24., 33.)*gate(a, 58., 49.)*gate(d, 14., 25.)*gate(d, 82., 68.)*face
    K = np.maximum(K, .43*gate(a, 14., 22.)*gate(a, 43., 33.)*gate(d, 37., 44.)*gate(d, 55., 49.)*face)
    X -= np.sign(x)*g(a, 53., 16.)*g(d, 43., 28.)*gate(h, -31., -10.)*.84
    Y += g(a, 20., 8.6)*g(d, 41., 13.)*side*.51
    Y -= g(a, 35., 12.)*g(d, 61., 19.)*side*.76
    K = np.maximum(K, .45*gate(d, 67., 77.)*gate(d, 100., 93.)*gate(a, 8., 19.)*gate(a, 55., 46.)*gate(h, -22., 6.))
    K = np.maximum(K, .39*gate(d, 47., 56.)*gate(d, 98., 89.)*gate(a, 23., 32.)*gate(a, 57., 51.)*gate(h, -21., 1.))
    for j in range(41):
        s.p += K[:, None]*(B@s.p-s.p)

    base = s.p.copy()
    x, y, z = s.p.T.copy()
    a, h, d = abs(x), -y, -z
    X, Y, Z = s.p.T
    mask = gate(h, -27., 3.)*gate(a, 63., 53.)*gate(d, 9.8, 18.)*gate(d, 95., 84.)
    # Rounding beneath the lid. A smile carries the cheek along an oblique
    # path. Keep the far side of the face from ballooning at the silhouette.
    under = mask*gate(a, 16., 27.)*g(a, 34., 14.)*g(d, 23.8-.29*(a-32.), 14.)
    mid = mask*gate(a, 18., 27.)*g(a, 40., 18.2)*g(d, 43., 21.2)
    roundness = mask*g(a, 38., 17.)*g(d, 52., 17.2)*gate(a, 24., 32.)
    sine = mask*g(a, 42., 18.6)*g(d, 61., 21.3)
    jaw = gate(a, 10., 25.)*gate(a, 62., 54.)*gate(h, -36., 2.)*g(d, 77.-.42*(a-25.), 17.)
    X += np.sign(x)*(.57*under-.59*mid+.32*sine)
    X -= np.sign(x)*1.18*jaw
    Y -= under*1.18
    Y += mid*.42
    Y -= roundness*.29
    Y -= sine*.08
    Z += under*.91
    # Fold running around the corner, avoiding a stamped dimple.
    nest = g(a, 28.-.15*(d-53.), 6.7)*g(d, 53., 12.72)*mask*gate(a, 20., 24.)
    Y -= nest*.52
    Y += mask*g(a, 25., 2.8)*g(d, 57.3, 2.4)*.71
    Y += g(a, 41., 9.)*g(d, 66., 18.)*mask*.01
    X -= np.sign(x)*g(a, 28., 6.)*g(d, 72., 16.)*mask*.24
    # Blend the outer cheek into the jaw as a single plane.
    beta = .38*gate(a, 22., 31.)*gate(a, 65., 52.)*gate(h, -30., -5.)*gate(d, 12., 25.)*gate(d, 97., 72.)
    for j in range(36):
        s.p += beta[:, None]*(B@s.p-s.p)
    # Retain the established nose and the entire eye region.
    s.p[:] = base+(s.p-base)*.68
    px, py, pz = prior.T
    blend = gate(-pz, 10., 16.)*(1.-gate(abs(px), 24., 17.)*gate(-pz, 50., 44.))
    s.p[:] = prior+blend[:, None]*(s.p-prior)
    # Relax the smile with the jaw, moving skin towards its neutral position.
    opening_key = s.keys['open']
    opening_key[:, 1] += under*1.24+nest*.33-roundness*.29
    opening_key[:, 0] -= np.sign(x)*(.6*under+.23*nest)
    opening_key[:, 2] -= under*1.21+mid*.46+nest*.48

    s.attrs['neutral'] = s.p.copy()*.001
    s.keys['seal'] = close(s)


def glaze(s, tint):
    x, y, z = s.p.T
    a, h, d = abs(x), -y, -z
    F = s.attrs
    front = gate(h, 1., 14.)*gate(a, 34., 25.)*gate(d, 42.6, 50.)*gate(d, 81.7, 73.2)
    upper = 1.-gate(F['lip_lower'], .11, .63)
    mid = 60.-1.85*(a/24.)**2.6-.03*x
    if 'vermilion' not in F:
        F['vermilion'] = F['lips'].copy()
    lip = gate(F['vermilion'], .481, .66)
    lip *= 1.-.47*gate(a, 17., 21.)*gate(abs(d-mid), 1.41, 3.1)
    lip = gate(lip, .03, .97)
    tissue = gate(F['inside'], .25, .96)
    # Vermilion blush, a lighter transition at the border and warmth on the roll.
    lips = np.array([.384, .084, .082])*upper[:, None]+np.array([.414, .102, .098])*(1.-upper[:, None])
    lips *= 1.-(.14*g(a, 22., 5.21))[:, None]
    lips += np.array([.036, .016, .016])*g(a, 9., 9.)[:, None]
    blended = np.array([.664, .315, .189])[None, :]*(.956+.07*g(a, 11., 8.1))[:, None]
    skin = .22*tint+.78*blended
    skin *= 1.-np.array([.124, .22, .21])[None, :]*(g(a, 9., 14.22)*g(d, 50.39, 5.29))[:, None]
    skin *= 1.-(.31*g(a, 24., 2.53)*g(d, mid, 1.93))[:, None]
    skin *= 1.-(.13*g(a, 6., 9.1)*g(d, 72., 2.6))[:, None]
    skin *= 1.-(.29*g(a, 22., 2.43)*g(d, mid, 1.36))[:, None]
    skin *= 1.-(.096*g(a, 24., 3.37)*g(d, mid-1.3, 3.9))[:, None]
    tint = halfway(tint, halfway(skin, lips, lip[:, None]), front[:, None])
    tint = halfway(tint, np.array([.064, .009, .008]), (front*tissue)[:, None])
    lip_roll = g(a, 7., 11.)*g(d, 66.38, 3.9)*lip
    F['lips'] = np.minimum(1., F['vermilion'])*(.57+.42*lip_roll)
    lower = g(a, 6., 11.4)*g(d, 66., 2.31)*lip
    # Striations break up the highlight across the roll.
    F['wet'] = np.maximum(F['wet'], lower*(.26+.15*np.sin(x*3.13+d*.69)+.096*np.cos(x*1.74-.97*d)))
    F['wet'] = sat(F['wet'])
    tint *= 1.+(g(a, 37., 17.)*g(d, 49., 15.)*gate(h, 0., 17.)*.046)[:, None]
    return tint


def roll(s):
    n = len(s.p)
    t = np.zeros(n)
    for ids, value in [(UEDGE, .0), (UFACE, .38), (UIN, .86), (UDEEP, 1.),
                       (LEDGE, .0), (LFACE, .32), (LIN, .83), (LDEEP, .99)]:
        t[s.both(ids)] = value
    s.attrs['lip_roll'] = t


def pigment(s, st, mask):
    # Match the outer rims and the roll of each lip to the existing
    # portrait pigment. Never sample the open space between them.
    x, y, z = s.p.T
    F = s.attrs
    # Retire the original mouth projection around the new outline.
    mask = mask*(1.-.916*gate(-z, 43., 51.)*gate(-z, 78., 70.)*gate(abs(x), 35., 25.))
    a = abs(x)
    lip = F['vermilion']
    low = gate(F['lip_lower'], .12, .65)
    depth = F['inside']
    weight = gate(lip, .42, .86)*gate(depth, .46, .014)*gate(-y, 17., 21.)*gate(a, 24., 18.)
    L = [-24., -18., -12., -6., 0., 6., 12., 18., 24.]
    col = interp(x, L, [436., 442., 450., 463., 475., 495., 519., 543., 567.])
    # Intrinsic position across each lip, including the part of the roll
    # that the camera does not see in the portrait angle.
    q = np.array([436., 444., 455., 463., 475., 482., 495., 508., 528., 544., 561., 567.])
    top = interp(col, q, [569., 559., 549., 546., 549., 546., 543., 544., 548., 553., 556., 559.])
    up = interp(col, q, [570., 572., 570., 566., 565., 566., 564., 563., 564., 564., 561., 559.])
    down = interp(col, q, [570., 575., 575., 576., 577., 577., 576., 574., 571., 568., 563., 559.])
    foot = interp(col, q, [570., 578., 597., 599., 598., 598., 598., 595., 589., 579., 568., 559.])
    t = np.clip((F['lip_roll']-.054)*1.16, .045, .91)
    col = col+-1.56*low*(t-.39)
    tex = np.column_stack([col/1254., 1.-halfway(halfway(top, up, t), halfway(foot, down, t), low)/1254., np.zeros(len(x))])
    strength = .849
    weight *= 1.-.09*g(a, 6., 7.72)*low
    reg = gate(lip, .075, .31)*gate(a, 26., 22.)*gate(-y, 14., 19.)
    return halfway(st, tex, reg[:, None]), mask*(1.-reg)+strength*weight


def press(s):
    x, y, z = s.p.T
    a, h, d = abs(x), -y, -z
    low = gate(-s.keys['open'][:, 2], 1., 13.)
    front = gate(h, 3., 16.)*gate(a, 25., 20.)*gate(d, 48., 54.)*gate(d, 78., 71.)
    contact = 60.31-.033*x-.34*g(a, 8., 4.5)-2.43*(np.minimum(a, 24.)/24.)**2.8
    gap = interp(a, [0, 3, 6, 9, 12, 15, 18, 21, 24], [3.61, 3.92, 4.33, 4.12, 3.21, 2.05, 1.1, .33, .0])
    hz = 23.92-.0153*a*a
    # The lower roll comes forward as the upper lip folds down.
    amount = gate(a, 23., 12.)*g(d, contact+1.63, 5.4)*g(h, hz, 6.13)*front
    v = halfway(np.full(len(x), -.18), np.full(len(x), 1.99), low)*amount
    dh = (h+v)-hz
    band = gate(dh, -3., .82)*gate(dh, 8., 5.)
    across = gap*front*g(d, contact, 6.46)
    down = (.548-low)*across*halfway(.89, 1.21, band)
    out = np.zeros_like(s.p)
    out[:, 1] = -v
    out[:, 2] = -down
    return out


def close(s):
    # Fit a smooth contact surface under the bow. Keep a minute separation
    # for subdivision. The roll slides over the incisal edge during closure.
    x, y, z = s.p.T
    a, h, d = abs(x), -y, -z
    p = press(s)
    low = gate(-s.keys['open'][:, 2], 1., 13.)
    full = gate(a, 22.2, 17.)
    q = interp(a, [0, 3, 6, 9, 12, 15, 18, 21, 24], [60.35, 60.17, 59.96, 59.92, 59.91, 59.85, 59.53, 59.27, 58.0])-.041*x
    h0 = 23.92-.0153*a*a
    front = gate(h, h0-6., h0-1.)*gate(d, 48., 54.)*gate(d, 78., 71.)
    weight = gate(a, 21.4, 18.2)*front
    p[:, 1] *= full
    p[:, 2] *= halfway(1.27, .23, 1.-full)
    signed = low*2.-1.
    rounding = .24
    r = (d-p[:, 2]-q)*signed
    lo = .021
    final = lo+rounding*np.logaddexp(0., (r-lo)/rounding)
    touched = q+signed*final
    p[:, 2] = halfway(p[:, 2], d-touched, gate(abs(signed), .16, .91)*weight)
    return p
