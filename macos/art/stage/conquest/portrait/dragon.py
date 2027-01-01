"""Oberic wears an embossed green dragon with scalloped wings."""
from math import pi
import numpy as np
from scipy.interpolate import PchipInterpolator

from brocade import fabric_mesh
from craft import bsdf, ellipsoid, rgb_ramp, surface, variation
from regalia import path, tube
from .circlets import rim


def brow(helmet, look, phase):
    """Seat the rolled edge against the skull under its own decoration.

    Fit along the underside of the V and the two descending temple tips.
    At eye level cast from outside to miss the eye socket. Across the
    back leave room for the white locks that emerge under the rim.
    """
    from anatomy import smooth
    from drape import unit
    for i, line in enumerate(helmet):
        z = line[:, 2]
        bend = smooth((92.-z)/45.)
        if not bend.any():
            break
        origin = np.column_stack((z*0., 76.+z*0., z))
        aim = unit(line-origin)
        for j in np.flatnonzero(bend):
            end = origin[j]+aim[j]*150.
            p = np.array(look.bvh.ray_cast(end, -aim[j])[0])
            turn = smooth((abs(phase[j])-.78)/1.12)
            gap = 4.45+5.1*turn
            # The metal flares out onto the dome above the binding.
            weight = (1.-smooth(i/19.))*bend[j]
            line[j] += weight*(p+gap*aim[j]-line[j])


def dragon(head, look):
    bronze = surface('Bronze', (.11, .151, .023), .297, .755, grain=276, depth=.000226)
    aged = rgb_ramp(bronze, variation(bronze, 122., 6), [
        (.21, (.006, .023, .011)), (.514, (.042, .104, .029)), (.66, (.152, .156, .027)),
        (.831, (.412, .214, .038))])
    bsdf(bronze, 'Base Color', aged)
    gold = surface('Old gold', (.479, .296, .063), .264, .84, grain=174, depth=.000124)
    deep = surface('Enamel', (.013, .038, .012), .397, .317, grain=131, depth=.000189)
    pale = surface('Peridot', (.69, .642, .068), .183, .5, glow=.473)
    def plate(name, points, mat=bronze, closed=False, thick=.0014):
        return fabric_mesh(name, points*.001, mat, head, closed=closed, thickness=thick)
    def barb(controls, r, accent=bronze, oval=.82):
        line = path(controls, 25)
        radius = np.interp(np.linspace(0., 1., len(line)), np.linspace(0., 1., len(r)), r)
        plate('Spur', tube(line, radius, 16, oval), accent, True, .00018)
        if accent == bronze:
            rim(head, 'Ridge', line-[0., 1., 0.]*radius[:, None]*oval, .66, gold)

    # Wings of the dragon and the small spurs over the temples are echoed
    # in the lower border of the shell. Follow the hair over the crown.
    a = np.linspace(-pi, pi, 272, endpoint=False)[None, :]
    t = np.linspace(0., 1., 51)[:, None]
    sn, cs = np.sin(a), np.cos(a)
    z0 = PchipInterpolator((0., .41, .657, .857, 1.004, 1.15, 1.452, 1.89, pi),
                         (32., 50., 46., 31., -6., 23., 31., 38., 34.))(abs(a))
    z = z0*(1.-t)+t*144.
    w = np.sqrt(np.maximum(.0, 1.-((z-47.)/97.)**2))
    flute = 1.92*np.cos(a*18.)*np.sin(t*pi)
    x = (91.+flute)*sn*w
    y = 73.-(108.+flute)*cs*w
    helmet = np.stack((x, y, z), axis=2)
    brow(helmet, look, a[0])
    plate('Dragon helm', helmet, bronze, True, .0032)
    for line, r in ((helmet[0], 2.43), (helmet[2], .86)):
        rim(head, 'Turned edge', np.concatenate((line, line[:2])), r, gold)
    for s in (-1., 1.):
        def hand(points):
            return np.array(points)*[s, 1., 1.]
        for k in range(3):
            x, y, z = 68.+7.*k, 20.+16.*k, 20.+16.*k
            barb(hand([(x-6., y+1., z-17.), (x+6., y-2., z+3.), (x+18., y, z+10.),
                       (x+24., y+11., z+16.)]), [.53, 6., 6.4, .05])
        barb(hand([(9., -47., 112.), (28., -42., 91.), (59., -16., 76.), (72., 18., 57.), (65., 19., 15.)]),
             [4., 12., 9., 6., .43])
        barb(hand([(7., -51., 96.), (24., -46., 87.), (46., -29., 76.), (59., -4., 59.), (49., 1., 41.)]),
             [7., 6.6, 3.6, 4.8, .38])
        # Stiff spar, four branching knuckles and a thin, concave web.
        span = [(17., -35., 99.), (69., -33., 112.), (105., -19., 133.),
              (149., -7., 157.), (187., 16., 172.)]
        lead = hand(span)
        top = path(lead, 101)
        def fillet(u):
            station = np.minimum((u*4.).astype(int), 3)
            f = u*4.-station
            notch = 12.8*np.sin(pi*f)**.688
            tip = np.array([22., 46., 54., 43., 3.])
            scallop = tip[station]+(tip[station+1]-tip[station])*f-notch
            return np.column_stack((s*(22.*(1.-u)+8.*np.sin(pi*u)), 16.*np.sin(pi*u), -scallop))
        u = np.linspace(0., 1., 101)
        d = fillet(u)
        v = np.linspace(0., 1., 17)[:, None, None]
        web = top[None, :, :]+d[None, :, :]*v
        web[:, :, 1] += np.sin(v[:, :, 0]*pi)*(4.8+4.24*np.sin(u*pi*4.))
        plate('Beaten wing', web, deep)
        for k in range(6, 100, 6):
            # Narrow ribs splay out toward the scalloped edge.
            line = web[:, k].copy()
            line[:, 1] -= 1.061
            rim(head, 'Webbing', line, .438, bronze)
        barb(lead, [9., 11.1, 9.6, 6.7, .36])
        rim(head, 'Underside', web[-1], 1.28, gold)
        for k in (25, 50, 75):
            barb((web[0, k-12], web[7, k-6], web[12, k-3], web[-1, k]), [4.7, 3.6, 1.8, .03])
        for j in range(8, 92, 5):
            line = top[j:j+9].copy()
            line[:, 1] -= 9.72-(j/100.)**2*4.8
            line[:, 2] += np.linspace(4., -2., len(line))
            rim(head, 'Vein', line, .67, gold)
    # Imbricated scales on the brow taper into a single point.
    for j in range(7):
        for k in range(-j, j+1, 2):
            x = 5.37*k
            z = 38.+10.34*j
            y = -24.+.008*x*x-13.*min(1., (z-38.)/51.)
            barb([(x, y, z+8.), (x, y-2.3, z+2.), (x, y-4.6, z-4.)], [2.8, 6.28, .16])
    # Head, protruding snout, flame-shaped crest and spikes flanking
    # the eyes. Neither wing obstructs the sitter's eye sockets.
    ellipsoid('Drake', (0., -.052, .112), (.018, .017, .022), bronze, head)
    barb([(0., -53., 121.), (0., -68., 109.), (0., -74., 96.), (0., -74., 84.)],
         [6.1, 12., 8.1, .7])
    barb([(0., -71., 97.), (0., -68., 125.), (0., -44., 151.), (0., -26., 166.)],
         [1.7, 8.4, 5., .34])
    for s in (-1., 1.):
        for j in range(3):
            barb([(6.*s, -64.+j*2., 113.-j*4.), ((13.+4.*j)*s, -54., 124.-j*4.),
                  ((19.+5.*j)*s, -42., 145.-j*9.)], [3., 5.1, .09])
        barb([(s*1.2, -71., 106.), (s*10., -69., 116.), (s*21., -60., 134.)], [.4, 3.2, .09], gold)
        ellipsoid('Dragon eye', (s*.009, -.069, .109), (.0032, .00231, .00141),
                  pale, head, n=16, rot=(0., s*-.651, 0.))
        ellipsoid('Nostril', (s*.0041, -.0777, .095), (.00158, .00133, .0028), deep, head, n=12)
