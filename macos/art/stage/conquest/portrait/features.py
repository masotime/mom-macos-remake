"""Sculpted lid rims, lip rolls, nose wing and surrounding muscle volumes."""
import numpy as np
from scipy.sparse import csr_matrix, diags
from scipy.sparse.linalg import spsolve
from .sitter import (DN, DNIN, DNROLL, LDEEP, LEDGE, LFACE, LIN, UDEEP, UEDGE, UFACE, UIN, UP,
                     UPCLEFT, UPFOLD, UPIN, UPRIDGE, g, gate, interp)


def bind(s, controls, region, bar=3.85):
    """Blend a set of loop edits back into the facial planes with an
    elastic falloff in mesh space. Distinct lips or lids stay independent.
    """
    e = s.edges
    n = len(s.p)
    lengths = np.linalg.norm(s.orig[e[:, 0]]-s.orig[e[:, 1]], axis=1)
    A = csr_matrix((np.maximum(lengths, 1.55)**-1.25, e.T), shape=(n, n))
    A = A+A.T
    boundary = np.where(~region)[0]
    val = np.zeros((n, 3))
    strength = np.full(n, .014)
    strength[boundary] = 4.
    for j, (weight, offset) in controls.items():
        val[j] = offset
        strength[j] = weight
    laplace = diags(A.sum(axis=0).A.ravel())-A
    M = diags(strength)+.74*laplace+bar*(laplace.T@laplace)
    return spsolve(M.tocsc(), val*strength[:, None])


def capsule(s, x, z):
    """The sclera is a round cap with a flatter roll at the canthi."""
    a = abs(x)-32.3
    return s.orbit-13.38+.02982*a*a+.03416*(z+.25)**2+.000028*a**4+.000043*(z+.25)**4


def aperture(s, t, sign, lid):
    # Inner corner, nasal edge, apex of upper lid and outer canthus.
    h = [0, .105, .215, .341, .484, .63, .8, .933, 1.]
    up, lo = s.of(
        ([-2.47, -1.15, .42, 1.59, 1.64, 1.72, 1.14, .31, -.13],
         [-2.47, -2.85, -3.24, -3.61, -3.71, -3.58, -2.36, -.95, -.13]),
        ([-2.04, -.47, .64, 1.12, 1.41, 1.38, .84, .08, -.3],
         [-2.04, -2.31, -2.46, -2.48, -2.56, -2.39, -1.58, -.75, -.3]),
        ([-2.94, -1.39, .85, 2.99, 4.07, 4.25, 3.27, 1.47, .48],
         [-2.94, -3.26, -3.31, -3.33, -4.03, -3.99, -2.98, -1.11, .48]),
        ([-2.78, -.91, .73, 1.59, 1.91, 1.89, 1.24, .41, -.06],
         [-2.78, -3.22, -3.49, -3.84, -3.91, -3.62, -2.51, -1.07, -.06]))
    if s.fit:
        up, lo = s.fit.eyes.upper, s.fit.eyes.lower
    return interp(t, h, up if lid else lo)+sign*s.of(.68, .07, .22, .09)*np.sin(np.pi*t)**2*(1 if lid else -.33)


def eyes(s):
    take = s.of
    s.orbit = take(-.24, .18, -.14, .32)
    s.radius = 13.02
    x, y, z = s.orig.T
    region = (np.abs(np.abs(x)-32) < 34)&(y < 12)&(np.abs(z) < 25)
    s.lo = take(18.08, 17.36, 16.11, 17.41)
    s.hi = take(46.42, 47.26, 46.89, 47.55)
    if s.fit:
        s.lo, s.hi = s.fit.eyes.inner, s.fit.eyes.outer
    # distinct ring spacing allows a sharp waterline with a softer rim.
    tu = np.array([0, .034, .088, .169, .29, .454, .63, .778, .89, .956, .987, 1])
    td = np.array([0, .029, .079, .157, .243, .347, .46, .578, .696, .8, .881, .939, .98, 1])
    s.eye_curves = (tu, td)
    def state(blink):
        ctrl = {}
        for side in (-1, 1):
            def anchor(ids, t, up, dy, dz, dx=0., strength=83., factor=1.):
                t = np.array(t)
                ids = s.mirror[ids] if side < 0 else ids
                c = np.sin(np.pi*t)
                xx = side*(s.lo+(s.hi-s.lo)*t+dx)
                edge = aperture(s, t, side, up)
                shut = aperture(s, t, side, False)*.74+aperture(s, t, side, True)*.26
                shut += (-.72 if up else .72)*c**.49
                zz = edge+blink*(shut-edge)*factor+dz
                yy = capsule(s, xx, zz)+dy
                yy -= 3.3*(1-t)**6
                yy += .51*t**8
                for v, d in zip(ids, np.column_stack((xx, yy, zz))-s.p[ids]):
                    ctrl[v] = (strength, d)
            pu = np.sin(np.pi*tu)**.57
            pd = np.sin(np.pi*td)**.57
            # Inner rim meets sclera. Surface continues over and around
            # the eyeball in section. Blink slides over the corneal bulge.
            anchor(UPIN, tu, True, .34-.13*pu, -.18*pu, dx=(.5-tu)*1.46)
            anchor(DNIN, td, False, .34-.07*pd, .16*pd, dx=(.5-td)*1.46)
            anchor(UP, tu, True, -1.24-.73*pu, .73*pu)
            anchor(DN, td, False, -1.34-.49*pd, -.61*pd)
            t = tu[1:]
            sf = np.sin(t*np.pi)**.63
            anchor(UPFOLD, t, True, -1.76-1.*sf, 1.+1.52*sf,
                   dx=np.linspace(-1.99, 1.25, len(t)), strength=32, factor=.89)
            t = np.array([.009, .115, .187, .288, .455, .644, .793, .907, .962, .991, 1])
            sf = np.sin(t*np.pi)**.64
            anchor(UPCLEFT, t, True, -1.46-.82*sf, 1.82+1.86*sf,
                   dx=np.linspace(-1.35, 1.84, len(t)), strength=9, factor=.75)
            t = np.array([.147, .249, .455, .671, .828, .939, .978, .998, 1])
            sf = np.sin(t*np.pi)**.66
            anchor(UPRIDGE, t, True, -1.54-1.61*sf, 2.21+2.72*sf,
                   dx=np.linspace(-.6, 2.28, len(t)), strength=6, factor=.61)
            t = np.array([0, .088, .177, .261, .35, .456, .572, .704, .81, .9, .95, .984, 1])
            sf = np.sin(np.pi*t)**.68
            anchor(DNROLL, t, False, -2.01-take(1.97, 1.58, .84, 1.49)*sf, -1.71-1.23*sf,
                   dx=np.linspace(-1.48, 1.36, len(t)), strength=12, factor=.65)
            # Carry the new sockets back into the ocular pocket.
            for inside, outside, tt, is_up in [(UPIN, UP, tu, True), (DNIN, DN, td, False)]:
                for k, vid in enumerate(inside):
                    idx = s.mirror[vid] if side < 0 else vid
                    other = s.mirror[outside[k]] if side < 0 else outside[k]
                    linked = s.edges[(s.edges == idx).any(axis=1)].ravel()
                    for v in linked:
                        if v in ctrl or v in (idx, other):
                            continue
                        if y[v] < y[idx]+.25:
                            continue
                        ctrl[v] = (1.5, ctrl[idx][1]*.76)
        return bind(s, ctrl, region, bar=1.95)
    rest = state(0)
    shut = state(1)
    s.p += rest
    s.keys['blink'] = shut-rest


def lips(s):
    take = s.of
    x, y, z = s.orig.T
    a = abs(x)
    region = (a < 46)&(y < 7)&(z < -45)&(z > -101)
    width = take(25.7, 27.28, 26.1, 26.19)
    seam = take(-70.27, -60.49, -60.27, -63.83)
    if s.fit:
        width, seam = s.fit.mouth.half, s.fit.mouth.level
    # Curve at the opening. The upper cut of the cupid's bow, lower edge,
    # lip aperture and oral depth are independently controlled.
    def edge(u, sign):
        if s.fit:
            return (seam+s.fit.mouth.lift*u**2.45+.41*g(u, .37, .22)
                    - .34*g(u, 0, .14)+sign*u*.29)
        return (seam+take(-1.75*u**2,
                          -1.81*u**3.35-.16*g(u, .82, .23)-.43*g(u, .34, .24),
                          3.06*u**2.21+.08*g(u, .26, .2)+.24*g(u, .83, .26),
                          -1.29*u**3+1.2*g(u, .875, .141)+.43*g(u, .28, .21))
                +.41*g(u, .37, .22)-.28*g(u, 0, .14)+sign*u*take(.28, -.08, .67, .23))

    def profile(u, sign):
        line = edge(u, sign)
        if s.fit:
            m = s.fit.mouth
            peak = m.upper*(1.-u*u)+m.bow*g(u, .232, .207)-.69*g(u, 0., .121)
            lo = m.lower*(1.-u**2.24)
            gap = -.72*np.maximum(0., 1.-(u/.88)**2)**1.38
            # A shallow return keeps the commissures soft in the
            # smile, especially as the lower lip pulls away in recoil.
            turn = {2: 11.36, 5: 11.24, 10: 10.42, 11: 9.98, 13: 10.81}.get(s.index, 12.6)
            return line, peak, lo, gap, m.depth+turn*u**2.19
        peak = (take(4.84, 6.39, 8.62, 6.13)*(1.-u**2)+g(u, .243, .204)*take(1.24, 2.39, 2.93, 2.41)
                -g(u, 0., .111)*take(.47, .64, .86, .69))
        lo = take(6., 7.91, 11.96, 8.14)*(1.-u**take(2.15, 2.04, 2.27, 2.05))
        gap = take(.05, -.71, 3.17, -.65)*np.maximum(0., 1.-(u/take(.88, .88, .711, .88))**2)**take(1.38, 1.38, 1.04, 1.38)
        depth = take(-29.9, -28.9, -26.61, -28.82)+take(14.81, 12.67, 9.91, 12.83)*u**2.19
        return line, peak, lo, gap, depth
    def loops():
        for ids, top, inner, Fz, relief in [
            (UEDGE, True, 0, 1., -.681), (LEDGE, False, 0, 1., -.263),
            (UFACE, True, 1, .57, -1.316), (LFACE, False, 1, .59, -1.73),
            (UIN, True, 2, .055, .4), (LIN, False, 2, .113, -.04),
            (UDEEP, True, 3, 0., 3.37), (LDEEP, False, 3, 0., 3.85)]:
            yield ids, top, inner, Fz, relief
    ctrl = {}
    for side in [-1, 1]:
        for ids, top, inner, Fz, relief in loops():
            ids = s.mirror[ids] if side == -1 else ids
            u = a[ids]/[25.74, 23.84, 22.69, 21.32][inner]
            u = np.minimum(1, u)
            line, peak, lo, gap, depth = profile(u, side)
            r = u*[1., .952, .903, .799][inner]
            xx = width*r
            zz = line+(1 if top else -1)*((peak if top else lo)*Fz+.5*gap*(1.-Fz))
            zz += take(.39, .18, .29, .13)*g(u, 0, .365)*(1 if top else -1)*(inner == 3)
            yy = depth+relief*(1-u*u)+[0., 1.42, 3.23, 5.49][inner]*u**2
            if top:
                yy += .87*g(u, .0, .158)*(inner == 0)-.73*g(u, .21, .17)*(inner == 0)
                yy -= .67*g(u, 0., .21)*(inner == 2)
            for idx, delta in zip(ids, np.column_stack([side*xx, yy, zz])-s.p[ids]):
                if a[idx] < .25:
                    delta[0] = 0.
                ctrl[idx] = (38., delta)
    s.p += bind(s, ctrl, region, bar=2.25)
    s.width, s.seam = width, seam


def cartilage(s):
    X, Y, Z = s.p.T
    x, y, z = s.orig.T
    a = abs(x)
    t = s.of
    # Narrow the bridge at its root, bring the columella between the
    # nostrils, separate each wing from the upper cheek.
    Y[:] -= g(a, 0., 7.3)*g(z, -5, 14)*gate(y, -7, -17)*t(1.82, .38, -2.47, 1.5)
    Z[:] -= g(a, 0., 5.8)*g(z, -43.1, 4.13)*gate(y, -24, -34)*t(1.3, 1.15, .14, 1.21)
    Y[:] -= g(a, 5.6, 2.83)*g(z, -53, 8.3)*gate(y, -19, -24)*t(.71, .78, .69, .87)
    for j, dY, dZ in [
        ([1858, 1859, 1853], -.99, .83), ([1851, 1852, 1857], -.77, .61),
        ([2364, 2413, 2365, 2410, 2363], 1.02, 1.36),
        ([2004, 2259, 2262], -1.88, .64), ([2313, 1864, 2005], -1.31, .04),
        ([2148, 1862, 1863, 1860, 2362], -.22, -.28),
        ([2036, 2035, 1902, 1939], 1.34, .56)]:
        c = s.both(j)
        Y[c] += dY*t(.92, 1.14, .83, 1.15)
        Z[c] += dZ*t(.74, .89, .67, .91)
    # The underside of the tip is a ledge above two slit-shaped nares.
    for ids, dy, dz in [
        ([1859, 1858, 1857, 1851, 1852, 1853], -.57, -1.27),
        ([2313, 1864, 1863, 1856], -.26, -.48),
        ([2362, 1862, 1860, 2314, 1861], -.36, .96),
        ([2259, 2004, 2262], -.69, -.23),
        ([2006, 2148, 1872], -.55, .35),
        ([1855, 2010], -.27, -1.08)]:
        J = s.both(ids)
        Y[J] += dy
        Z[J] += dz
    Z[:] -= g(a, 0, 10.3)*g(z, -40, 7)*gate(y, -23, -35)*t(.87, 1.37, 1.46, .95)
    Y[:] += g(a, 9.3, 2.1)*g(z, -36, 6)*gate(y, -19, -33)*t(1.23, .69, .94, 1.18)
    Y[:] += g(a, 0, 18.2)*g(z, -28, 15)*gate(y, -20, -32)*t(.47, 1.07, .75, 1.31)


def details(s):
    eyes(s)
    lips(s)
    cartilage(s)
