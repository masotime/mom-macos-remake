"""Merlin's upper lip. Taper the wings into the pale beard, and part
the moustache over the arch of the lower lip."""
from math import sin, cos, exp
from random import Random


def templates(look, close=False, silver=False):
    rng = Random(1902)
    # The lower lip and first beard locks are just visible between the
    # wings of the moustache. Resolve the dark V with short chin hairs.
    for i in range(231):
        a = rng.uniform(-1., 1.)
        k = rng.uniform(0., 1.)
        offset = rng.uniform(-2., 2.)
        top = -63.4-6.51*k-7.3*abs(a)
        x = a*26.4
        root = look(x, top)
        guide = [(x, root+1., top)]
        for j, (width, h, depth) in enumerate([
            (27., 67., 42.), (29., 70., 49.), (31., 74., 55.), (35., 81., 59.),
            (36., 90., 63.), (41., 103., 65.), (39., 117., 69.), (35., 137., 71.)
        ]):
            q = (j+1.)/8
            X = width*a+q*offset+sin(a*32.+6.*q)*2.7*q
            y = depth+offset+4.1*k-(9.+2.*q)*a*a+sin(a*13.5+6.2*q)
            Z = -h-6.51*k-9.4*abs(a)
            guide.append((X, -y, Z))
        yield guide
    for side in (-1., 1.):
        for i in range(319):
            u = (i+rng.random())/319.
            v = rng.uniform(0., 1.)
            a = 1.-u
            z = -45.81-7.64*v-5.2*u
            base = side*(.49+16.74*u+.64*cos(u*19.))
            guide = [(base, look(base, z)+.73, z)]
            depth = rng.uniform(-2.08, 2.08)+4.62*sin(u*21.+side*.84)+1.79*cos(u*61.1)
            spring = rng.uniform(-2.07, 2.07)+1.41*cos(34.*v)
            lift = rng.uniform(-2.12, 2.12)+2.28*sin(28*u)-.93*sin(41.*v)
            for j, (m, M, h, r, Y) in enumerate([
                (1., 20., 46.77, 7.1, 39.), (3.7, 24., 47.04, 8.3, 46.),
                (9.5, 30., 48.72, 11., 51.), (17., 39., 52., 12.52, 55.),
                (24., 49.3, 56.75, 14.31, 58.), (31., 54., 64.73, 17.3, 61.),
                (36.7, 55., 76., 19.12, 62.), (44., 56., 95., 22., 61.5)]):
                q = (j+1.)/8
                x = m+(M-m)*u+.21+q*spring+(2.31*sin(8.*q+u*5.2)+1.93*sin(u*17.-q*11.+side))*q
                y = Y+depth-3.31*v-(22.+3.*v)*u**2.11*min(1., q*1.61)+.91*cos(q*7.+u*33)
                Z = (-h-r*v+q*lift-5.81*u+1.18*(1.-v)*(1.-.68*q)
                     +1.31*sin(7.81*q+u*22.)+1.84*(1.-q)*u+(2.81+.85*side)*sin(8.4*u+q)*q)
                guide.append((side*x, -y, Z))
            yield guide
        # Finer hairs out of the philtrum soften the central part.
        for i in range(72):
            t = rng.uniform(0., 1.)
            loft = rng.uniform(-1.66, 2.87)
            x0 = side*rng.uniform(0., 2.34)
            z0 = -46.71-8.33*t
            guide = [(x0, look(x0, z0)+1., z0)]
            for k, (x, z, y) in enumerate([
                (1., 48., 39.), (2.18, 50., 45.), (3.81, 51.3, 49.), (8.2, 53., 53.),
                (14.21, 55., 55.4), (21.7, 59., 57.), (31.2, 65., 58.), (40.4, 75., 58.)
            ]):
                guide.append((side*(x+loft+1.17*sin(k*.54+t*8)), -y-loft, -z-t*(8.84+1.18*k)+.21*loft))
            yield guide


def moustache(look, close=False, silver=False):
    """Set individual roots into the upper lip below the new columella.
    The first 231 guides are the beard and do not move. Ease into the
    unchanged outer locks across the two sides of the lip.
    """
    for j, guide in enumerate(templates(look, close, silver)):
        if j >= 231:
            for n, (x, y, z) in enumerate(guide):
                z -= 4.1*exp(-(x/21.)**2-((z+47.5)/10.2)**2)
                if n == 0:
                    y = look(x, z)+.83
                guide[n] = (x, y, z)
        yield guide


def speaking(look):
    """Lower the chin tuft and sweep each half of the moustache off the lips."""
    import numpy as np
    guides = np.asarray(list(moustache(look)), float)
    # Grow the central chin tuft below the vermilion for dialogue.
    for guide in guides[:231]:
        x, y, z = guide[0]
        z -= 15.3-4.*abs(x/26.4)
        guide[0] = (x, look(x, z)+.9, z)
        for j, pt in enumerate(guide[1:]):
            a = (j+1)/8.
            pt[1] += (12.4+4.1*abs(x/26.4))*(1.-a)
            pt[2] -= 16.*(1.-a**1.5)
    flare = np.zeros_like(guides)
    for i, guide in enumerate(guides[231:], 231):
        sign = -1 if i < 231+319+72 else 1
        for j, pt in enumerate(guide[1:]):
            a = (j+1)/8.
            # Sweep along the lip, then turn down into the beard.
            v = .815+.085*abs(guide[0, 0])/18.
            pt[0] *= 1.-(1.-v)*np.sin(a*1.57)
            pt[2] -= 15.84*a**2.8+3.94*np.sin(3.14*a)
            pt[1] += 7.1*np.sin(np.pi*a)+6.37*a
            pt[1] += a*(13.7+2.6*np.sin(np.pi*a))
            pt[2] += a*(1.-a)*10
            flare[i, j+1, 0] = sign*(5.06+7.16*np.sin(3.*a))*min(1., a*2.14)
            flare[i, j+1, 1] = 6.63*a
            flare[i, j+1, 2] = 12.01*np.sin(3.34*a)-2.41*a
    return guides, flare
