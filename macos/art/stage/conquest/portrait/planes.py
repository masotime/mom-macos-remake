"""Last pass on the cheek, mouth, brow and nose in the subdivided mesh.

All measurements are in the head frame. Delta fields use the rest positions,
so the brow muscles, lid contact, chin and articulated jaw remain independent.
"""
import numpy as np
from .sitter import gate, g, interp, UIN, LIN


def model(s):
    x, y, z = s.p.T.copy()
    a, d, side = abs(x), -z, np.sign(x)
    front = gate(y, 36., -1.)
    head = gate(y, 85., 25.)
    jaw = g(d, 74., 20.)*gate(a, 22., 52.)*head
    edge = gate(a, 43., 64.)*head
    cheek = g(d, 27., 16.)*g(a, 44., 21.)*front
    malar = g(a, 48., 13.)*g(d, 35.-.38*(a-42.), 13.)*front
    zygoma = g(d, 23., 18.)*edge
    chin = g(a, 8., 21.)*g(d, 91., 12.)*front
    bridge = g(a, 0., 9.3)*g(d, 21., 15.)*front
    tip = g(a, 0., 12.3)*g(d, 36., 10.)*front
    wing = gate(d, 11., 32.)*gate(d, 52., 39.)*gate(a, 27., 13.)*gate(y, -11., -22.)
    mouth = g(d, -s.seam, 13.)*g(a, 5., 24.)*front
    mass = g(d, 56., 20.)*g(a, 46., 20.)*front
    brow = g(d, -12., 6.8)*g(a, 26., 19.)*front
    # Keep the eyelid seam and lash roots on their own fitted sphere.
    fixed = gate(d, 13., 5.)*gate(d, -16., -6.)*gate(a, 9., 17.)*gate(a, 54., 47.)
    X, Y, Z = s.p.T
    if s.index == 2:
        # A wide angle at the back of the jaw, projecting chin and raised
        # cheek, with a broad, short nasal tip and flared alae.
        X += side*(3.07*jaw+1.31*zygoma+1.71*mass+1.89*g(a, 29., 13.)*g(d, 91., 12.)*head)
        X += .232*x*wing
        Y += (1.04*bridge-.71*tip-1.81*cheek-1.65*malar+2.51*mass
              - 2.34*chin-1.46*mouth-1.39*brow)
        Z -= (1.38*wing+1.41*jaw-.72*cheek)
        X += side*1.27*g(a, 36., 19.)*g(d, 74., 16.)*head
        Z += gate(a, 24., 54.)*gate(d, 48., 84.)*head*4.81
        Y += g(a, 48., 13.)*g(d, 45., 16.)*front*2.71
        Y -= g(a, 51., 13.)*g(d, 26., 11.)*front*1.32
        Y -= g(a, 7., 11.)*g(d, 67., 3.64)*front*.73
        # The two lip rolls touch along a gently scalloped seam.
        Z -= (.79*g(a, 4., 8.)-.51*g(a, 19., 8.))*g(d, 62., 5.4)*front
        Y -= g(a, 31., 15.)*g(d, 51., 18.)*front*.98
        Y += g(a, 46., 13.)*g(d, 35., 15.)*front*.46
        Y -= g(a, 10., 12.)*g(d, 68., 4.47)*front*.87
        Z -= g(a, 10., 13.)*g(d, 70., 4.93)*front*.75
        Y -= g(a, 7., 6.)*g(d, 55., 3.3)*front*.53
        Y -= .56*g(a, 14., 17.)*g(d, 81., 6.13)*front
        Z -= .67*g(a, 13., 21.)*g(d, 99., 9.)*front
    elif s.index == 3:
        # The profile carries a hooked, high ridge. Long plane from the
        # cheek crest into a hollow before the descending moustache.
        X += side*(.37*jaw+.31*zygoma-1.45*mass-1.61*g(d, 93., 17.)*g(a, 26., 18.)*head)
        # Draw the helix nearer to the skull. Keep the recess and the
        # antihelix so that the shadow moves naturally inside the ear.
        ear = gate(a, 69., 86.)*gate(y, 39., 64.)*gate(y, 121., 97.)*gate(d, -25., -4.)
        X -= side*4.53*ear
        Y += (73.-y)*.145*ear
        Z += (-17.-z)*.11*ear
        X += x*.081*wing
        Y += (-3.51*bridge-3.89*tip-1.45*malar+1.32*mass
              - 1.93*chin-2.45*brow-1.31*mouth)
        Z -= head*gate(a, 68., 41.)*gate(d, 69., 104.)*6.11
        Z += (1.94+1.09*g(a, 0., 10.3))*wing
        Y += (3.11*g(a, 17., 6.)-2.87*g(a, 1., 8.81))*wing
        Y += .97*g(a, 55., 10.)*g(d, 31., 17.)*front
        Y -= g(a, 37., 22.)*g(d, 31.+.29*(a-24.), 7.)*front*.64
        Y += g(a, 11.-.23*(z-12.), 2.1)*g(z, 11., 9.)*front*1.41
        Y += g(a, 51., 8.)*g(z, -3.+.36*(a-46.), 1.6)*front*1.35
        Y += g(d, 49.+.85*(a-21.), 9.)*g(a, 27., 4.)*front*1.42
        # Lower fold under the eye and a second, finer crow's foot.
        Y += .93*g(a, 38., 13.)*g(d, 11.5-.15*(a-32.), 1.43)*front
        Y += .62*g(a, 52., 8.)*g(d, 2.3-.48*(a-46.), 1.27)*front
        Y += 1.64*g(a, 3.6+.27*(z-11.), 2.24)*g(z, 13., 7.23)*front
        Y -= 1.44*g(a, 10., 4.12)*g(z, 12., 6.)*front
    elif s.index == 4:
        # Broad temples, prominent hooked septum, low beard line. Creases
        # are compressed between the heavy brows but soften at the temples.
        X += side*(2.77*jaw+1.41*mass+1.6*zygoma)
        X += .067*x*wing
        Y += (-.81*bridge-2.43*tip-1.7*malar+.67*mass
              + .7*chin-.8*mouth-2.75*brow)
        Z -= g(a, 0., 8.4)*wing*2.37
        Z += g(a, 13., 7.)*wing*1.15
        Y -= g(a, 16., 8.)*g(z, 10., 6.)*front*1.46
        Z += gate(d, 68., 102.)*head*2.44
        X -= side*g(d, 55., 21.)*edge*1.66
        Y += 1.92*g(a, 6.03+.29*(z-9.), 1.81)*g(z, 14., 10.)*front
        Y += .94*g(a, 4.19+.52*(z-3.), 1.78)*g(z, 6., 6.)*front
        Y -= 1.17*g(a, 9.64, 4.54)*g(z, 10., 7.1)*front
        Y += .92*g(a, 57., 9.)*g(z, -5.+.43*(a-46.), 1.5)*front
    elif s.index == 5:
        # Long straight bridge and very little fullness below the cheek.
        # The tips of the ears sweep back above the brows.
        X += side*(-.91*jaw+.28*zygoma-.96*mass-2.24*g(a, 31., 14.)*g(d, 87., 17.)*head)
        X -= x*.117*wing
        Y += (-1.18*bridge-.39*tip-.53*malar-.6*mass+.09*chin+.69*brow)
        Z -= head*gate(d, 51., 91.)*4.12
        Z -= (1.47*wing+g(a, 4., 6.)*g(d, 44., 10.)*front*1.54)
        # A shallower plane between the high cheek and jaw. A short
        # furrow runs outwards from the bridge under the two white brows.
        Y -= g(d, 44., 22.)*g(a, 49., 17.)*front*1.91
        Y += g(a, 9.33+.43*(z-12.), 1.94)*g(z, 13.4, 6.2)*front*1.38
        ear = gate(a, 77., 88.)*gate(y, 54., 83.)*gate(z, -21., 11.)**1.6
        X += side*ear*5.72
        Y += ear*8.54
        Z += ear*20.25
        lobe = gate(a, 64., 82.)*gate(y, 22., 44.)*gate(y, 99., 78.)
        X -= side*lobe*(3.24+gate(d, 8., 33.)*2.41)
        Z += 2.63*lobe*gate(d, 10., 37.)
        # Carry the narrow ridge over the point, keeping the nostril
        # wings above it. Give the lower face a longer, tapered return.
        Z -= g(d, 43., 8.)*g(a, 0., 6.2)*front*1.49
        Z += g(d, 41., 7.)*g(a, 12., 4.3)*front*.51
        # Narrow and round both openings under the tip. The curved
        # outer rim is visible from below when he looks up in the study.
        rim = g(d, 42.2, 5.2)*gate(y, -19., -28.)
        X += side*(.85*g(a, 4.61, 3.2)-.78*g(a, 13., 3.51))*rim
        Y += .21*(gate(-y, 27., 34.)-.56)*g(a, 9., 6.)*rim
        Z -= .69*g(a, 10., 5.5)*g(y, -34., 3.2)*rim
        X -= side*g(d, 92., 14.)*g(a, 23., 12.)*head*1.23
        Z -= gate(d, 80., 102.)*g(a, 0., 16.)*front*1.87
        Z -= g(d, 84., 22.)*g(a, 45., 16.)*head*2.71
        Y += g(d, 48., 18.)*g(a, 45., 20.)*front*1.24
    elif s.index == 8:
        # A level, broad mandibular angle below the narrow temporal planes.
        # Sharply raised inner brows split the high, ridged forehead.
        X += side*(2.58*jaw-1.41*zygoma-.96*edge+1.14*chin*gate(a, 4., 13.))
        X -= x*.071*wing
        Y += (-2.17*bridge-1.92*tip-2.91*malar+2.19*mass-1.19*chin-2.21*brow)
        Z -= 3.64*wing+1.17*gate(d, 68., 102.)*head
        Y += g(a, 5.7+.216*(z-10.), 1.79)*g(z, 15., 10.)*front*1.74
        Y += g(a, 21., 18.)*g(z, 33.+.003*(a-20.)**2, 1.69)*front*.72
        X -= side*g(d, 62., 24.)*edge*2.17
        # Follow the long bridge down to a point below the alar rim.
        Z -= 4.66*tip*gate(y, -21., -35.)
        Z -= 1.21*g(a, 14., 5.8)*g(d, 35., 12.)*front
        Y -= .46*g(a, 0., 5.21)*g(d, 39., 6.51)*front
        X += x*.034*wing
        # The compressed ridge leads down into the fold beside the beard.
        crease = g(a, 19.7+.52*(d-43.), 3.42)*g(d, 53., 14.23)*front
        Y += crease*1.8+g(d, 53., 17.)*g(a, 48., 11.)*front*2.21
        Y -= .73*g(d, 20., 14.)*g(a, 49., 16.)*front
    elif s.index == 10:
        # Relax the temple and the maxilla, then turn the lower cheek
        # in toward a round, split chin. The nasal root sits much lower.
        X -= side*(.45*jaw+2.26*zygoma+.92*edge+2.2*g(a, 43., 15.)*g(d, 85., 13.)*head)
        X -= .166*x*wing
        Y += (3.69*bridge+1.88*tip-1.73*cheek-.88*mass+1.25*brow
              + 2.83*chin+.96*mouth)
        X -= side*(3.35*g(a, 44., 21.)*g(d, 79., 13.)*head+1.66*cheek+3.76*g(a, 28., 14.)*g(d, 96., 11.)*head)
        Y -= .95*g(a, 36., 19.)*g(d, 46., 14.)*front
        Y -= g(a, 7., 11.)*g(d, 67., 3.8)*front*1.44
        Z += .65*g(d, 61., 7.)*g(a, 12., 11.)*front
        Y += g(a, 0., 3.62)*g(d, 93., 5.81)*front*2.85
        Z -= gate(d, 61., 104.)*head*2.43
        Y += 1.89*chin-.48*cheek+1.22*g(a, 34., 22.)*g(d, 56., 15.)*front
        Z += g(d, 42., 13.)*wing*.78
        Z -= 1.77*g(a, 0., 6.52)*g(d, 39., 8.2)*front
        Y -= .839*g(a, 0., 5.1)*g(d, 34., 5.7)*front
        # Keep the angle of the jaw visible behind the smile in both
        # three-quarter views, with a hollow above it and a soft chin pad.
        X -= 2.87*side*g(a, 56., 17.)*g(d, 52., 13.)*head
        Z -= 2.74*gate(d, 43., 83.)*gate(a, 23., 57.)*head
        Y += 2.89*g(a, 46., 15.)*g(d, 49., 16.)*front
        Y -= .76*g(a, 41., 18.)*g(d, 26., 14.)*front
        Y -= 2.64*g(a, 10., 17.)*g(d, 89., 9.)*front
        Z += 1.49*g(a, 22., 11.)*g(d, 98., 11.)*front
        # Furrows at the inner brow and the lower lid stay outside the
        # moving margins. Carry the cheek into the corner of the mouth.
        Y -= .54*g(a, 10., 4.)*g(z, 11., 7.)*front
        Y += 1.11*g(a, 6.13+.19*(z-10.), 1.74)*g(z, 13., 7.)*front
        Y -= 1.04*g(a, 13.81, 6.41)*g(z, 11., 6.1)*front
        Y -= .71*g(a, 0., 6.)*g(d, 17., 14.)*front
        Y += .73*g(a, 38., 13.)*g(d, 10.-.11*(a-32.), 1.98)*front
        Y += .83*g(a, 17.13+.51*(d-42.), 3.48)*g(d, 52., 11.)*front
        Z += .61*g(a, 6.86, 4.85)*g(d, 54.61, 3.12)*front
    elif s.index == 11:
        # The portrait is tipped up slightly. Carry the gently rounded
        # cheek through the smile. Let the alar rim turn out at the base.
        X += side*(.319*jaw+1.22*zygoma+.86*mass+1.46*g(d, 86., 11.)*g(a, 26., 13.)*head)
        X += x*.074*wing
        Y += (-1.86*cheek-.56*mouth-1.02*mass+.43*brow
              - .32*bridge+.71*tip+.11*chin)
        Z += (4.47*gate(d, 69., 102.)*head+1.39*wing)
        Z -= g(a, 1., 6.7)*g(d, 33., 9.)*front*1.26
        Y += g(a, 24., 6.)*g(d, 67., 6.)*front*.58
        Y -= g(a, 13., 9.)*g(d, 67., 4.)*front*.91
        X -= side*g(a, 57., 19.)*g(d, 51., 28.)*head*6.69
        Y -= 1.43*g(a, 39., 19.)*g(d, 24., 12.)*front
        Y += .79*g(a, 41., 18.)*g(d, 49., 15.)*front
        Y += .89*g(a, 21.+.31*(d-42.), 3.7)*g(d, 53., 12.)*front
        Y -= .84*g(a, 17., 6.1)*g(d, 15., 8.6)*front
        Y += 1.33*g(a, 46., 18.)*g(d, 38., 15.)*front
        X -= 1.11*side*g(a, 59., 18.)*g(d, 58., 21.)*head
        Z += 1.34*g(a, 45., 12.)*g(d, 80., 20.)*head
        X += 3.14*side*g(a, 43., 18.)*g(d, 64., 14.)*head
        Z -= 1.18*g(a, 2., 11.)*g(d, 98., 9.)*head
        Z += 1.05*g(a, 24., 12.)*g(d, 96., 12.)*head
        Y -= .98*g(a, 41., 14.)*g(d, 24., 11.)*front
        Y += .91*g(d, 10.-.083*(a-34.), 2.41)*g(a, 33., 16.)*front
        Y -= .96*g(a, 1., 7.)*g(d, 29., 12.)*front
        Y += 1.14*g(a, 31., 13.)*g(z, 8.7, 2.21)*front
        Z -= 1.81*g(a, 4., 6.8)*g(d, 40., 8.4)*front
        Z -= .65*g(a, 13., 7.)*g(d, 40., 7.)*front
        # Turn the lobe forward between the two braids.
        ear = gate(a, 57., 80.)*gate(y, 44., 73.)*gate(y, 133., 98.)*gate(d, -34., -3.)
        X -= 5.57*side*ear
        Y -= (8.88+7.24*g(d, 29., 19.))*ear
        Z -= 6.11*gate(d, 4., 31.)*ear
        Y -= 1.2*g(a, 46., 16.)*g(d, 14., 17.)*front
        Y += .88*g(a, 18., 6.)*g(d, 42., 7.)*front
    elif s.index == 13:
        # Wide high cheekbones and a narrow chin under the plum mouth.
        # Lower the bridge at the nasal root to leave room for the diadem.
        X += side*(-2.78*jaw+1.63*zygoma-1.56*mass-3.46*g(a, 29., 19.)*g(d, 87., 15.)*head)
        X -= x*.094*wing
        Y += (1.04*bridge-1.41*tip-1.72*malar-1.33*cheek
              + 1.87*mass+2.28*chin-1.07*mouth-.62*brow)
        Z -= wing*2.17
        Z -= 1.41*tip+2.96*g(a, 0., 5.7)*g(d, 41., 8.92)*front
        Z -= 5.37*g(d, 64., 29.)*gate(a, 33., 49.)*head
        X -= 2.22*side*gate(a, 43., 58.)*g(d, 55., 12.)*head
        Y -= 1.12*g(a, 11., 19.)*g(d, 84., 10.)*front
        X += .61*side*g(a, 29., 14.)*g(d, 85., 17.)*head
        Z += gate(d, 69., 102.)*head*5.02
        Y -= .91*g(a, 12., 14.)*g(d, 67., 3.9)*front
        Y += .64*g(a, 5., 18.)*g(d, 92., 9.)*front
        Y -= .85*g(a, 18., 16.)*g(d, 82., 6.)*front
        # Tuck the lower masseter in under the cheek. The high plane
        # under the eyes turns into a hollow above the corner of the lips.
        X -= 5.46*side*g(d, 70., 22.)*g(a, 48., 19.)*head
        Y -= .83*g(a, 36., 20.)*g(d, 35., 11.)*front
        Y += 1.4*g(a, 45., 13.)*g(d, 48., 10.)*front
        Y -= 1.08*g(a, 34., 13.)*g(d, 22., 11.)*front
        Y -= 1.03*g(a, 6., 12.)*g(d, 85., 8.1)*front
        Z += .93*g(a, 11., 6.)*g(d, 40., 7.)*front
        Z -= 1.19*g(a, 2., 4.)*g(d, 41., 5.)*front
        Z += 2.11*g(a, 8., 13.)*g(d, 95., 13.)*front
        Y += 1.21*g(a, 18.1+.43*(d-40.), 4.)*g(d, 52., 11.)*front
    # Carry the nasal tip into the columella, with less exposure of
    # the floor of the nostril at portrait height.
    drop = {5: 1.6, 10: 2.42, 11: 2.19, 13: 1.24}.get(s.index, 0.)
    if drop:
        Z -= drop*g(d, 35.3, 12.)*g(a, 6., 14.)*gate(y, -12., -23.)
        Y -= drop*.272*g(d, 41., 5.)*g(a, 1., 7.)*front
    if s.index in (11, 13):
        # Turn the side walls towards the columella just under the tip.
        rim = g(d, 38., 6.9)*gate(y, -21., -29.)
        X += side*(.65*g(a, 4., 3.4)-.67*g(a, 11., 3.9))*rim
        Z -= .53*g(a, 8., 4.5)*g(y, -32., 3.4)*rim
    if s.index in (10, 11, 13):
        # Round the return from the lower cheek towards the chin.
        X -= side*g(a, 32., 16.)*g(d, 84., 15.)*head*{10: 1.24, 11: .32, 13: 1.27}[s.index]
        Z += .97*g(d, 91., 12.)*g(a, 21., 14.)*head
        Z -= 1.19*g(d, 96., 8.)*g(a, 1., 12.)*front
    s.p += (np.stack((x, y, z), axis=1)-s.p)*fixed[:, None]
    # Tuck the nape behind the moving throat at the occiput. Leave
    # the hinge, chin and the lobes of both ears outside that volume.
    nape = gate(d, 54., 102.)*gate(y, 27., 66.)
    if s.index in (3, 4):
        # The uncovered ear returns to the jaw above a long mastoid
        # slope. Carry the nape inward gradually under the ear lobe.
        nape = gate(d, 38., 92.)*gate(y, 35., 78.)*gate(a, 83., 64.)
    elif s.index == 5:
        nape = gate(d, 42., 101.)*gate(y, 28., 84.)*gate(a, 93., 57.)
    elif s.index in (2, 11, 13):
        # Behind the ears the hairline meets the nape above the neck
        # rings. Ease the occipital return into the shoulder mesh.
        nape = np.maximum(nape, gate(y, 64., 123.)*gate(d, 32., 79.))
    X *= 1.-.637*nape
    Y += (75.-Y)*.612*nape
    Z += nape*9.
    if s.index == 3:
        # The cap ends well above the collar. Follow the mastoid behind
        # the visible ear and taper the occiput into the nape.
        below = gate(d, 9., 65.)*gate(a, 75., 64.)
        Z -= 18.4*gate(y, 61., 146.)*below
        Z += 6.41*g(y, 64., 16.)*below
        X *= 1.-.041*gate(y, 53., 99.)*below
        Y += (109.-Y)*.139*gate(y, 84., 146.)*below
    if s.index in (2, 11, 13):
        # The back of the jaw turns up towards the lobe. The base scan
        # includes the very top of the throat which must sit within the
        # animated torso, out of sight below the chin.
        Z += gate(Y, 2., 45.)*gate(-Z, 74., 106.)*np.maximum(0., -Z-77.)*.879
        # As the chin comes up into the book light, the two cut ends
        # under the jaw must pass inside the neck together. Carry the
        # underside in a soft arc between the digastric muscles.
        underside = -81.9+.102*(np.minimum(78., Y)-42.)+.0048*X**2
        delta = underside-Z
        Z += .5*(delta+np.hypot(delta, 1.54))*gate(Y, 25., 46.)*gate(abs(X), 44., 32.)*gate(-Z, 63., 74.)
        # Curve the ramus up to the mastoid, just inside the earlobe.
        # A stronger return behind Ariel's braids keeps the contour
        # continuous right through a profile view.
        turn = gate(Y, 37., 89.)*gate(-Z, 32., 76.)*gate(abs(X), 70., 54.)
        X *= 1.-.16*turn
        Z += {2: 6.1, 11: 12.8, 13: 9.9}[s.index]*turn
    if s.index in (2, 10, 11, 13):
        # Smooth the point where the chin pad meets the body of the jaw.
        # Ease the silhouette back into the underside without displacing
        # the lower lip, the neck join or the hinge behind the ramus.
        radius, fullness, rise = {
            2: (31., 1.64, -.87),
            10: (34., 2.21, 1.15),
            11: (34., 2.91, .12),
            13: (33., 2.81, .1),
        }[s.index]
        pad = g(X, 0., 13.4)
        slope = g(abs(X), radius, 14.7)
        base = gate(Y, 54., 24.)*gate(-Z, 58., 82.)
        chin_arc = g(abs(X), 21., 11.8)*gate(abs(X), 0., 12.)
        taper = {2: 1.14, 10: 1.28, 11: 1.82, 13: 2.68}[s.index]
        Z += (rise*pad-fullness*slope+taper*chin_arc)*base
        if s.index == 10:
            Z += 1.16*g(abs(X), 56., 11.)*g(Y, 28., 23.)*gate(-Z, 49., 73.)
            # The cheek tapers from the malar point to the lobe.
            angle = gate(Y, -24., 6.)*gate(Y, 88., 55.)*gate(-Z, 8., 59.)
            # Keep the inner cheek clear of the upper dental arch.
            lateral = np.maximum(gate(abs(X), 26., 59.), gate(-Z, 70., 86.))
            X *= 1.-.15*angle*lateral
            # Lift the ramus and bring the broad chin pad forward.
            arch = gate(-Z, 42., 81.)*gate(Y, 64., 28.)
            Z += (5.4*gate(abs(X), 25., 51.)-1.63*g(abs(X), 19., 12.))*arch
            Y -= 1.24*g(abs(X), 12., 21.)*gate(Y, 7., -16.)*gate(-Z, 63., 89.)
            Y += 1.81*g(abs(X), 40., 14.)*g(-Z, 42., 16.)*gate(Y, 12., -6.)
            Z -= .94*g(abs(X), 13., 8.7)*gate(Y, 36., 6.)*gate(-Z, 68., 91.)
            Y += .71*g(abs(X), 4., 3.6)*g(-Z, 91., 6.)*gate(Y, 26., 1.)
            # Turn the underside towards the throat in one soft arc.
            # The head lifts clear of the hood in the book light.
            floor = -92.4+.226*(np.minimum(82., Y)-37.)+.0057*X**2
            delta = floor-Z
            arch = gate(Y, 7., 39.)*gate(abs(X), 55., 31.)*gate(-Z, 51., 74.)
            Z += .436*(delta+np.hypot(delta, 5.1))*arch
        if s.index == 13:
            # Continuous narrowing from the back of the jaw into the
            # rounded point of the chin in front and three-quarter views.
            angle = gate(Y, 6., 20.)*gate(Y, 64., 43.)*gate(-Z, 54., 77.)
            Z += 1.75*g(abs(X), 41., 8.73)*angle
            Z -= 1.49*g(abs(X), 31., 9.76)*gate(Y, 24., 11.)*gate(-Z, 64., 87.)
            X -= 3.73*np.sign(X)*g(abs(X), 59., 9.42)*g(Y, 38., 27.)*gate(-Z, 29., 54.)
    rest_lips(s)
    corners(s)
    if s.index in (2, 5, 10, 11, 13):
        # Check both profiles as well as the frontal smile. At the
        # corner the lower roll must turn back into the cheek before
        # the upper one. Ease the fold between the lower lip and chin.
        a = abs(X)
        face = gate(Y, -10., -25.)
        height = Z-s.seam
        middle = g(a, 6., 10.5)
        lateral = g(a, 15., 6.7)
        crest, lower, width = {
            2: (.55, .67, 1.27),
            5: (.66, .74, 1.46),
            10: (.76, 1.03, .91),
            11: (.86, 1.26, 1.93),
            13: (.77, 1.79, 1.98),
        }[s.index]
        Y -= face*g(height, 5.51, 4.4)*(middle+.71*lateral)*crest
        Y += face*g(height, -5.26, 4.76)*(middle*lower+lateral*width)
        if s.index in (2, 11, 13):
            # Reinforce the paired peaks, then run the upper edge out
            # into the cheek. Keep the seal free to move with the jaw.
            upper = gate(height, 1., 5.)*gate(height, 15., 8.)*face
            peak = g(a, 6.18, 3.5)
            notch = g(a, 0., 3.04)
            Z += (.78*peak-.49*notch-.91*g(a, 19., 6.9))*upper*(1. if s.index == 2 else .593)
            Y -= (.49*peak-.31*notch)*upper
            X -= np.sign(X)*g(a, 26., 11.)*g(height, 0., 9.84)*gate(Y, -3., -17.)*{2: 1.61, 11: .82, 13: .54}[s.index]
        if s.index == 2:
            Z += .87*g(a, 9., 5.81)*g(height, .7, 8.)*face
            Y += .68*g(a, 0., 10.)*g(height, -9., 4.27)*face
            Z += .98*g(a, 24., 5.73)*g(height, -2., 6.)*face
        if s.index == 10:
            # A soft curve at the seam and two shallow peaks. Set the
            # corners back into the cheek pad, just below the dimples.
            Z -= .64*g(a, 7., 4.9)*g(height, .51, 3.51)*face
            Z += .61*g(a, 1., 4.7)*g(height, .51, 3.51)*face
            Z -= .76*g(a, 18.94, 6.34)*g(height, 5., 3.29)*face
            Y += 1.13*g(a, 29.3, 3.22)*g(height, 1.78, 3.57)*gate(Y, 4., -13.)
            Y -= .84*g(a, 10., 9.67)*g(height, -4.95, 3.12)*face
        if s.index == 11:
            Z += .99*g(a, 3., 7.73)*g(height, -.1, 3.47)*face
            Z -= .12*g(a, 13., 5.8)*g(height, .1, 3.9)*face
            Y += 1.12*g(a, 27., 3.77)*g(height, 1.31, 3.1)*gate(Y, 3., -15.)
            Y -= .48*g(a, 17., 9.16)*g(height, .8, 3.24)*face
            Y -= .89*g(a, 11., 8.)*g(height, -4.51, 4.52)*face
            Z -= 1.02*g(a, 17., 6.64)*g(height, 5.8, 3.7)*face
            Z += 1.77*g(a, 19., 6.3)*g(height, -4.21, 4.)*face
            Z += .29*g(a, 1., 3.47)*g(height, 5.6, 3.47)*face
            Z -= .54*g(a, 5., 3.2)*g(height, 4.77, 3.02)*face
            Z += .54*g(a, 18., 7.)*g(height, 1., 3.27)*face
            Y += .94*g(a, 12., 7.)*g(height, -5., 2.8)*face
        if s.index == 13:
            Y -= 2.41*g(a, 3., 16.1)*g(height, -23.3, 9.2)*gate(Y, 0., -18.)
            # A full lower roll, thin tapered ends and a shallow bow.
            Z += .83*g(a, 6., 12.8)*g(height, -.05, 3.61)*face
            Y -= .53*g(a, 13., 8.)*g(height, 2.11, 3.6)*face
            Z += 1.38*g(a, 19., 6.5)*g(height, -3.3, 3.37)*face
            Z -= 1.91*g(a, 19., 6.4)*g(height, 6., 3.7)*face
            Z -= 1.18*g(a, 7., 4.65)*g(height, 6., 3.42)*face
            Y += .28*g(a, 21., 5.4)*g(height, 2.62, 5.4)*face
            Y -= .48*g(a, 16., 6.)*g(height, -3., 3.)*face
            Y -= .64*g(a, 11., 8.)*g(height, -4.51, 4.52)*face
    if s.index in (2, 10, 11, 13):
        chin_fold(s)
    s.attrs['neutral'] = s.p.copy()*.001


def chin_fold(s):
    """Let the hollow below the central roll fade out into the cheek."""
    from scipy.sparse import csr_matrix

    x, y, z = s.p.T
    a = abs(x)
    # Leave the edge at the mouth intact. The plane beyond it runs
    # out towards the lower cheek and across the mental eminence.
    h = s.seam-z
    outer = gate(a, 3., 19.)
    influence = (gate(h, 8.4-6.9*outer, 15.4-5.*outer)*gate(h, 35., 24.)
               * gate(y, 3., -14.)*gate(a, 43., 32.))
    if s.index in (10, 11, 13):
        # Round the plane change just behind the corner of the mouth.
        # Leave the narrow rim under the chin intact in the side view.
        jaw = gate(a, 15., 28.)*gate(a, 68., 55.)*gate(-z, 55., 78.)
        jaw *= gate(y, -7., 12.)*gate(y, 62., 43.)
        influence = np.maximum(influence, jaw*.77)
    # Smooth only the marked regions with mean curvature flow.
    q = np.asarray(s.faces)
    i, j = q.ravel(), np.roll(q, 1, axis=1).ravel()
    n = len(x)
    graph = csr_matrix((np.ones(len(i)), (i, j)), shape=(n, n))
    graph += graph.T
    area = np.maximum(1., graph.sum(axis=1).A)
    use = np.flatnonzero(influence)
    weights = graph[use].multiply(1./area[use]).tocsr()
    for step in range(22):
        s.p[use] += (weights@s.p-s.p[use])*(.658*influence[use, None])
    x, y, z = s.p.T
    y -= g(abs(x), 14., 10.3)*g(s.seam-z, 15.62+.21*abs(x), 5.04)*gate(y, 4., -12.)*1.14


def corners(s):
    """The corners rise with the cheek pad, outside the lip loops."""
    x, y, z = s.p.T
    a = abs(x)
    roll = {2: .11, 3: -.22, 4: .58, 5: -.29, 8: -.64, 10: 1.22, 11: 2.96, 13: 2.71}[s.index]
    smile = gate(a, 5., s.width+1.)*gate(a, 48., 29.)*gate(y, 3., -14.)
    height = z-s.seam
    pad = g(height, 3., 13.)*smile
    z += roll*pad
    y += abs(roll)*.545*pad*g(a, s.width, 4.)
    y -= roll*.411*g(height, 14., 10.)*g(a, 34., 16.)*gate(y, 5., -13.)
    # The light rolls across the lower lip into the cheek. Keep the
    # upper and lower arcs joined through the last few millimetres.
    y -= g(a, 19., 7.)*g(height, -4., 3.5)*gate(y, -4., -15.)*.615


def support(s):
    """Keep the outer lip margins together as the jaw drops."""
    # The centre of the lower lip follows the jaw. Move both rolls
    # together into the cheek at the corners. The portrait's resting
    # smile and the head's regular breathing use the original shape.
    x, y, z = s.p.T
    u = abs(x)/s.width
    opening = s.keys['open']
    region = gate(y, 0., -12.)*gate(abs(z-s.seam), 20., 7.)*gate(u, 1.58, 1.02)
    corner = region*gate(u, .21, 1.03)*.91
    s.keys['corners'] = np.column_stack((
        -np.sign(x)*corner*1.58,
        corner*(1.4-opening[:, 1])*.71,
        corner*(-5.27-opening[:, 2]),
    ))


def distress(s):
    """Release the portrait smile as the shield fails or the guards advance."""
    support(s)
    pull = {2: 2.32, 5: 1.64, 10: 4.73, 11: 5.58, 13: 5.41}.get(s.index)
    if pull is None:
        return
    x, y, z = s.p.T
    a = abs(x)
    level = z-s.seam
    front = gate(y, 4., -15.)
    # Carry both rolls down together and fill the dimple where the
    # zygomatic muscle eases. Leave the speaking jaw and seal independent.
    side = gate(a, 4., s.width+1.)*gate(a, 49., s.width-2.)*front
    corner = side*g(level, .64, 14.)
    pad = side*g(level, 14., 14.)*g(a, 34., 17.)
    s.keys['distress'] = np.column_stack((
        -.211*pull*np.sign(x)*corner,
        pull*(.27*pad-.394*corner*g(a, s.width, 5.)),
        -pull*(corner+.18*pad)))


def rest_lips(s):
    """Ease both rolls onto a common curved line, retaining a shallow groove.

    The topology of the two inner loops differs. Sample each independently at
    the *same x*, preserving the dimples and asymmetry at the mouth corners.
    """
    x, y, z = s.p.T
    a = abs(x)
    def rim(loop):
        row = s.p[s.both(loop)]
        rows = row[np.argsort(row[:, 0])]
        return interp(x, rows[:, 0], rows[:, 1:])

    upper, lower = rim(UIN), rim(LIN)
    depth, middle = ((upper+lower)*.5).T
    aperture = upper[:, 1]-lower[:, 1]
    distance = z-middle
    edge = gate(a, s.width+1., s.width-6.)*gate(y, depth+9., depth+3.)
    u = np.minimum(1., a/s.width)
    m = s.fit.mouth
    arch = m.level+.42*g(a, 7., 4.)-.384*g(a, 0., 3.)+m.lift*u**2.46+.009*x
    near = gate(abs(distance), 15., 3.)*edge
    z += (arch-middle)*near
    # The lower roll is independent of the philtrum through the seal.
    lower = gate(-s.keys['open'][:, 2], 1.2, 12.8)
    if s.form == 9:
        z += (lower-.5)*np.maximum(0., aperture-.81)*near*g(distance, 0., 4.7)
        y += (.82*lower-.28)*near
        # The upper tubercle meets the lower roll just forward of the
        # inner seam. Relieve the overlap without changing the cupid’s bow.
        space = {2: 1.91, 11: 1.16, 13: 1.18}[s.index]
        relief = g(z, s.seam, 4.61)*gate(a, s.width+2., s.width-5.)*gate(y, -4., -15.)
        # The central tubercle needs more clearance than the corners.
        # Ease the two margins back together outside the philtrum.
        space *= 1.-.756*gate(a, 12.2, 22.) if s.index == 2 else 1.-.75*gate(a, 9., 20.)
        if s.index == 2:
            space += .34*g(a, 6.44, 3.88)
        z += space*(.34-lower)*relief
    else:
        y -= .78*g(distance, 0., 3.31)*near
    # Round the leading edge beneath the lower lip.
    y -= (.51 if s.form == 9 else .84)*g(distance, -4.82, 3.36)*g(a, 9., 13.)*edge
