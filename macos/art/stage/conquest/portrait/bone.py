"""Fine adjustments in the refined cage, in frontal head millimetres."""
import numpy as np
from .sitter import g, gate, sat


def refine(s):
    t = s.of
    x, y, z = s.p.T.copy()
    a = abs(x)
    X, Y, Z = s.p.T
    sign = np.sign(x)
    skin = gate(y, 32, -2)
    d = -z
    # Under-surface of the jaw. Add length at the corner of the mental
    # plane, soften the labiomental fold, keep the bottom less round.
    X[:] += x*t(.016, .069, .027, .119)*g(d, 97., 17.)*gate(y, 45, 10)*g(a, 13, 23)
    Z[:] -= g(d, t(103, 99, 99, 102), 11.1)*g(a, 19, 10.)*g(y, -1, 23)*t(.42, 1.04, .56, 1.45)
    Y[:] -= g(d, t(104, 94, 94, 98), 7.6)*g(a, 11, 15.5)*skin*t(.42, 2.44, .56, 2.65)
    Y[:] -= g(d, s.of(83., 72.3, 75., 76.), 4.56)*g(a, 7, 17)*skin*t(.1, 3.22, 1.54, 2.11)
    Y[:] += g(d, s.of(87., 88, 87, 88), 7.9)*g(a, 1.4, 8.2)*skin*t(.08, .43, .22, .49)
    # The flat front surface of the chin is split by a subtle central cleft.
    pad = g(d, 90.1, 8.2)*skin
    Y[:] -= pad*g(a, 10., 7.1)*t(.14, .39, .041, .29)
    Y[:] += pad*g(a, 0, 3.4)*t(.1, .19, .00, .08)
    if s.form == 12:
        # A long oblique edge starts just beneath the high cheekbone. Keep
        # ample mass below, taper to the flattened central mandibular plate.
        # Carry the chin plate out to the lower start of the oblique line.
        q = gate(y, 58., 16.)
        Z[:] += q*(g(a, 0., 14.2)*g(d, 103., 8.5)*.97-g(a, 31., 15.6)*g(d, 92., 16.7)*2.41)
        X[:] += sign*g(a, 24.3, 12.2)*g(d, 96., 12.9)*q*2.72
        X[:] += sign*g(a, 36.1, 12.8)*g(d, 87., 12.8)*q*1.67
        Y[:] -= g(a, 18., 18.)*g(d, 93., 7.1)*skin*1.81
        Y[:] -= g(a, 26., 12.4)*g(d, 80., 8.5)*skin*.87
        Y[:] -= g(a, 43., 14.)*g(d, 81., 8.5)*gate(y, 56, 23.)*1.53
        X[:] += sign*g(a, 41., 15.)*g(d, 85., 12.)*gate(y, 51., 17.)*1.2
        Z[:] += g(a, 23., 11.)*g(d, 99., 8.)*gate(y, 51., 7.)*.77
        Z[:] -= g(a, 7., 19.)*g(d, 99., 8.)*gate(y, 51., 7.)*.37
        Y[:] -= g(a, 34., 13.)*g(d, 27., 16.)*skin*.74
        Y[:] += g(a, 8., 11.)*g(d, 89., 6.4)*skin*.71
        X[:] += sign*g(a, 46., 21.)*g(d, 72., 23.)*gate(y, 66, 36)*3.64
        X[:] += sign*g(a, 46, 15)*g(d, 83, 14)*gate(y, 51, 24)*1.87
        Y[:] -= g(a, 32., 17.)*g(d, 78., 24.)*skin*2.81
        Z[:] -= g(a, 47., 13.)*g(d, 79., 18.)*g(y, 24., 34.)*1.16
        X[:] += sign*g(a, 51., 14.)*g(d, 24., 16.)*gate(y, 45, 18)*1.69
        Y[:] -= g(a, 42., 19.)*g(d, 21., 12.)*skin*2.08
        Y[:] += g(a, 43., 18.)*g(d, 49., 21.)*skin*.94
        Y[:] -= g(a, 9., 13.)*g(d, 96., 7.4)*skin*.64
        Y[:] -= g(a, 33., 15.)*g(d, 50., 11.)*skin*.47
        Z[:] -= g(a, 44., 12.)*g(d, 76., 19.)*g(y, 28., 31.)*1.27
        Y[:] += g(a, 21., 5.)*g(d, 40., 6.)*skin*.53
    if s.form == 9:
        # Round the body of the cheek as it passes the corner of the lips.
        X[:] += sign*g(a, 37., 19.)*g(d, 64., 23.)*gate(y, 46., 14.)*1.08
        Y[:] -= g(a, 40., 19.)*g(d, 39., 24.)*skin*.95
        Y[:] -= g(a, 36., 16.)*g(d, 63., 20.)*skin*1.37
        Y[:] -= g(a, 49., 15.)*g(d, 48., 15.)*gate(y, 31, -6)*1.47
        X[:] += sign*g(a, 55., 11.)*g(d, 49., 14.)*gate(y, 53, 24)*.71
        Y[:] -= g(a, 20., 11.)*g(d, 75., 23.)*skin*1.15
        Z[:] -= g(a, 19., 16.)*g(d, 97., 12.)*gate(y, 45, 4)*1.18
        Y[:] += g(a, 8., 16.)*g(d, 30., 17.)*skin*.41
        Z[:] += g(a, 3., 18.)*g(d, 35., 12.)*skin*1.91
        Y[:] -= g(a, 6., 18.)*g(d, 33., 13.)*skin*1.24
        Y[:] += g(a, 12., 21.)*g(d, 59., 10.)*skin*.18
        Y[:] -= g(a, 14., 23.)*g(d, 76., 6.)*skin*1.97
        X[:] += sign*g(a, 44., 17.)*g(d, 66., 24.)*gate(y, 48, 11)*1.56
        X[:] += sign*g(a, 25., 12.)*g(d, 90., 18.)*gate(y, 42, 9)*.97
        Y[:] -= g(a, 40., 22.)*g(d, 56., 17.)*skin*.74
        Z[:] += g(a, 6., 15.)*g(d, 37., 9.)*skin*.91
        Y[:] -= g(a, 29., 17.)*g(d, 22., 14.)*skin*.62
        Y[:] -= g(a, 34., 11.)*g(d, 32., 13.)*skin*.94
        Y[:] -= g(a, 34., 18.)*g(d, 45., 16.)*skin*.42
        X[:] += sign*g(a, 48., 16.)*g(d, 48., 24.)*gate(y, 34, 7.)*1.14
        Z[:] += g(a, 4., 14.)*g(d, 99., 11.)*gate(y, 48, 12.)*1.62
        Z[:] += g(a, 12., 17.)*g(d, 90., 11.)*gate(y, 35., 6.)*.53
        Z[:] += g(a, 5., 17.)*g(d, 38., 8.)*skin*.86
        Y[:] -= g(a, 13., 9.)*g(d, 67., 4.3)*skin*.54
        Y[:] -= g(a, 10., 7.)*g(d, 56., 5.)*skin*.56
        Z[:] -= g(a, 25., 4.74)*g(d, 60., 5.12)*skin*.23
        Z[:] += g(a, 19., 9.)*g(d, 88., 12.)*skin*.68
        Z[:] -= g(a, 34., 10.)*g(d, 80., 9.)*skin*.91
        X[:] += sign*g(a, 35., 14.)*g(d, 80., 18.)*skin*.82
        Y[:] -= g(a, 30., 16.)*g(d, 77., 15.)*skin*.88
        Y[:] -= g(a, 8., 19.)*g(d, 75., 4.21)*skin*.48
        Z[:] += g(a, 7., 17.)*g(d, 59., 16.)*skin*1.24
        Z[:] -= g(a, 17., 9.)*g(d, 63., 7.)*skin*.39
        # The upper cutting edge on the far side of the mouth tucks back.
        Z[:] -= g(a, 8, 10)*g(d, 55, 5.5)*skin*.21
        X[:] *= 1.+.043*g(d, 60., 15.)*g(a, 7, 21.)*skin
    if s.form == 1:
        X[:] += sign*g(a, 42., 17.)*g(d, 88., 11.6)*gate(y, 48, 23)*1.39
        Z[:] -= g(a, 35., 15.)*g(d, 88., 16.7)*g(y, 3., 41.)*.97
        Z[:] += g(a, 53., 10.3)*g(d, 78., 12.)*g(y, 23., 25.)*1.88
        X[:] += sign*g(a, 29., 10.6)*g(d, 95., 11.5)*gate(y, 46, 6)*.59
        Y[:] -= g(a, 29., 16.)*g(d, 86., 14.)*skin*1.42
        Y[:] -= g(a, 43., 23.)*g(d, 64., 19.)*skin*1.41
        Y[:] += g(a, 40., 16.)*g(d, 46., 12.)*skin*.32
        Y[:] -= g(a, 35., 15.)*g(d, 19., 13.)*skin*1.07
        Z[:] -= g(a, 18., 16.)*g(d, 96., 8.)*g(y, 4., 22.)*.41
        Z[:] += g(a, 37., 13.)*g(d, 93., 12.)*g(y, 10., 28.)*1.13
        Y[:] -= g(a, 22., 18.)*g(d, 86., 12.)*skin*.91
        Y[:] -= g(a, 13., 18.)*g(d, 70., 4.)*skin*.29
        Z[:] += g(a, 0., 12.)*g(d, 99., 10.)*skin*.09
        Y[:] -= g(a, 6., 13.)*g(d, 75., 5.4)*skin*1.21
        Y[:] -= g(a, 23., 10.5)*g(d, 94., 7.6)*skin*.54
        Z[:] += g(a, 21., 8.)*g(d, 99., 10.)*g(y, 11., 22.)*.81
        Z[:] -= g(a, 0., 14.)*g(d, 99., 10.)*g(y, 4., 27.)*.28
        Y[:] -= g(a, 16., 18.)*g(d, 79., 4.)*skin*.48
        X[:] += sign*g(a, 16., 6.)*g(d, 38., 5.4)*skin*.56
        Y[:] += g(a, 8., 12.)*g(d, 90., 12.)*skin*.65
        X[:] += sign*g(a, 55., 11.)*g(d, 63., 21.)*gate(y, 56., 14.)*1.84
        Z[:] -= g(a, 43., 12.)*g(d, 86., 13.)*g(y, 9., 30.)*.23
        X[:] += sign*g(a, 42., 12.)*g(d, 83., 16.)*g(y, 9., 31.)*.71
        Z[:] += g(a, 19., 10.)*g(d, 62., 7.)*skin*.52
    if s.form == 0:
        # The nose meets the beard. Asymmetry is stronger in the eye socket.
        Z[:] -= g(a, 0, 9.4)*g(d, 40, 10.4)*skin*.81
        Y[:] += g(a, 9., 3.73)*g(d, 32, 9)*skin*.97
        Y[:] += g(a, 26., 11.)*g(d, 33, 8.)*skin*1.09
        Y[:] -= g(a, 46., 13.)*g(d, 22., 12.)*skin*1.38
        Z[:] += g(a, 4., 21.)*g(d, 40., 10.)*skin*1.06
        Y[:] += g(a, 6., 12.)*g(d, 36., 8.)*skin*1.43
        Y[:] -= g(a, 26., 14.)*g(d, 9., 3.21)*skin*.86
        Y[:] += g(a, 31., 13.)*g(d, 14.1-.11*(a-32), 1.5)*skin*.91
        Y[:] -= g(a, 29., 18.)*g(d, -9.21, 4.51)*skin*1.02
        Y[:] -= g(a, 0, 4.)*g(d, 42., 5.)*skin*1.11
        Y[:] -= g(a, 7., 9.2)*g(d, 12., 14.)*skin*.53
    # Model the ledge on the nasal wing. Small crease between the tip
    # cartilage and each nostril starts high and hooks into the wing.
    crest = t(10.3, 10.1, 9.64, 9.87)
    centre = t(37.7, 34.8, 33.2, 39.4)
    p = skin*g(a, 11., 11.)*g(d, centre, 7.25)
    Y[:] += p*g(a, crest-(d-centre)*.51, 2.52)*t(.63, .46, .23, .56)
    Y[:] -= p*g(a, 14., 3.4)*g(d, centre, 4.1)*t(.31, .29, .18, .36)
    Y[:] += g(a, t(19.04, 19.94, 17.28, 19.57), 1.41)*g(d, centre+1.64, 5.77)*skin*t(.52, .64, .34, .54)
    Y[:] -= g(a, 0, 5.45)*g(d, 24.3, 15.4)*skin*t(.36, .83, .34, .63)
    Y[:] += g(a, 11.1, 3.84)*g(d, 24.73, 12.13)*skin*t(.75, .48, .17, .94)
    # Lip commissure, raised vermilion, central tubercle and cupid's bow.
    q = gate(-y, 11, 24)*gate(a, 33, 24)
    verm = s.attrs['lips']
    lower = s.attrs['lip_lower']
    projected = gate(-y, 16, 25)
    Y[:] -= sat(verm*1.26)*g(d, -s.seam-4, 5)*g(a, 8., 16.)*projected*t(.27, .58, .23, .58)
    Y[:] -= sat(lower)*g(d, -s.seam+5, 5)*g(a, 8., 16.)*projected*t(.17, .34, .14, .43)
    Y[:] -= g(a, 0., 3.82)*g(d, -s.seam-.61, 1.62)*q*t(.25, .87, .52, .74)
    Y[:] -= g(a, 5.7, 2.19)*g(d, -s.seam-6, 1.89)*q*t(.25, .46, .59, .66)
    Y[:] += g(a, 0., 3.18)*g(d, -s.seam-8., 2.91)*q*t(.14, .46, .49, .59)
    Y[:] += g(a, 11, 10)*g(d, -s.seam+8.7, 1.06)*q*t(.18, .21, .025, .28)
    if s.index != 1:
        Y[:] += g(a, 28.3, 1.77)*g(d, -s.seam+1., 3.6)*skin*t(.32, .58, .51, .47)
    lipfold = gate(-y, 12., 22.)*sat(verm*1.34)
    lipfold *= g(a, 7, 13.)
    Y[:] += lipfold*(.097*np.cos(1.98*x+.51*z)+.108*np.cos(2.67*x+.62*np.cos(1.76*z)))
    # Turn the ends of the lip into the cheek. Break the studio-perfect
    # central symmetry, keeping the material and gap on the same vertices.
    cigar = g(a, s.width-1., 3.4)*g(d, -s.seam+1.21, 3.8)*skin
    if s.index == 1:
        cigar *= .13
    Y[:] += cigar*t(.56, .82, .51, 1.34)
    Z[:] += cigar*t(.01, .34, .56, .54)
    Z[:] += sign*g(a, 14, 8.)*g(d, -s.seam, 9.)*skin*t(.14, .31, .11, -.21)
    Y[:] -= g(a, 32., 14.)*g(d, 6.12, 1.39)*skin*t(.45, .52, .22, .55)
    # Jaw outline and malar detail in the subdivided skin.

    x, y, z = s.p.T.copy()
    a = abs(x)
    d = -z
    front = gate(y, 65., 24.)
    sign = np.sign(x)
    # A shorter, more diagonal chin plate with the corner of the jaw
    # pushed out laterally. The same falloff extends backwards to the ramus.
    if s.form == 12:
        Z[:] += g(a, 34.2, 13.3)*g(d, 97., 17.)*front*4.21
        Z[:] += g(a, 22., 8.)*g(d, 103., 8.)*front*1.17
        Z[:] -= g(a, 50., 10.)*g(d, 77., 15.)*front*.87
        X[:] += sign*g(a, 51., 12.)*g(d, 69., 19.)*front*3.93
        Y[:] -= g(a, 45., 12.)*g(d, 71., 15.)*gate(y, 53., 8.)*2.6
        X[:] += sign*g(a, 56., 11.)*g(d, 46., 19.)*front*1.27
        Y[:] -= g(a, 33., 18.)*g(d, 26., 9.)*gate(y, 26., -2.)*1.32
        Y[:] += g(a, 38., 11.)*g(d, 45., 11.)*gate(y, 18., -2.)*.81
        X[:] -= sign*g(a, 19., 8.)*g(d, 61., 11.)*gate(y, 0., -14.)*1.62
        Z[:] -= g(a, 0., 16.)*g(d, 43., 8.)*skin*.87
        Z[:] += g(a, 22., 4.5)*g(d, 63., 5.)*skin*.43
        Z[:] -= g(a, 8., 14.)*g(d, 61., 7.)*skin*.56
        Y[:] -= g(a, 6., 10.)*g(d, 66., 3.)*skin*.42
    if s.form == 1:
        Z[:] += g(a, 49., 17.)*g(d, 83., 18.)*front*3.04
        Z[:] += g(a, 15., 10.)*g(d, 98., 11.)*front*.57
        Y[:] -= g(a, 35., 12.)*g(d, 31., 12.)*skin*1.06
        Y[:] -= g(a, 11., 10.)*g(d, 86., 8.)*skin*1.18
        Y[:] += g(a, 4., 10.)*g(d, 71., 2.8)*skin*.36
        Z[:] += g(a, 11., 19.)*g(d, 56., 6.5)*skin*.79
        Y[:] -= g(a, 8., 15.)*g(d, 57., 6.)*skin*.81
        X[:] -= sign*g(a, 24., 10.)*g(d, 63., 11.)*skin*1.07
    if s.form == 9:
        # Slightly longer chin, a rounded transition at the lower cheek.
        Z[:] -= g(a, 11., 21.)*g(d, 98., 10.)*front*3.61
        X[:] += sign*g(a, 42., 13.)*g(d, 81., 17.)*front*1.37
        Y[:] -= g(a, 7., 14.)*g(d, 46., 7.)*skin*.43
        Z[:] -= g(a, 11., 12.)*g(d, 45., 9.)*skin*.94
        Z[:] += g(a, 6., 10.)*g(d, 39., 6.)*skin*.82
        Z[:] += g(a, 7., 11.)*g(d, 55., 2.9)*skin*.62
        Y[:] -= g(a, 7., 11.)*g(d, 55., 4.5)*skin*1.23
        Y[:] -= g(a, 11., 14.)*g(d, 63., 4.1)*skin*.88
        Z[:] -= g(a, 9., 14.)*g(d, 65., 3.9)*skin*.95
    if s.form == 0:
        Y[:] -= g(a, 9., 6.)*g(d, 36., 9.1)*skin*1.4
        X[:] += sign*g(a, 5., 9.)*g(d, 36., 8.)*skin*.87
        Z[:] += g(a, 6., 9.)*g(d, 39., 9.)*skin*.46
        Y[:] += g(a, 3., 3.)*g(d, 20., 13.)*skin*.56
        Y[:] -= g(a, 24., 14.)*g(d, 11., 3.3)*skin*.59

    # Fine asymmetry of the two tori above the mouth and the wedge of
    # nose cartilage.
    x, y, z = s.p.T.copy()
    a = abs(x)
    d = -z
    skin = gate(y, 19., -6.)
    tight = gate(y, -7., -17.)
    if s.form == 12:
        Z[:] += g(a, 50., 11.)*g(d, 72., 17.)*gate(y, 66., 31.)*1.43
        Y[:] += g(a, 35., 15.)*g(d, 41., 7.)*skin*.53
        Y[:] -= g(a, 39., 14.)*g(d, 29.-.54*(a-39.), 8.3)*skin*.84
        Y[:] -= g(a, 42., 15.)*g(d, 66., 21.)*skin*1.21
        Z[:] += g(a, 8., 13.)*g(d, 102., 8.)*gate(y, 52., 17.)*.73
        Y[:] += g(a, 3.1, 5.6)*g(d, 91., 7.)*skin*.64
    if s.form in (1, 12):
        seam = -s.seam
        # The lips have an upper ridge, two peaks and a warm lower lip.
        Z[:] += g(a, 6., 5.4)*g(d, seam-5.5, 2.8)*tight*.8
        Y[:] -= g(a, 7., 7.3)*g(d, seam-4.7, 3.4)*tight*.78
        Y[:] -= g(a, 17., 6.8)*g(d, seam-3.9, 3.1)*tight*.67
        Y[:] += g(a, 1., 2.2)*g(d, seam-6., 2.29)*tight*.34
        Y[:] -= g(a, 5., 8.4)*g(d, seam-.1, 2.5)*tight*.44
        Y[:] -= g(a, 2., 16.)*g(d, seam+4., 2.38)*tight*.56
        Z[:] += g(a, 12., 12.)*g(d, seam+7.2, 3.9)*tight*.61
        Z[:] -= g(a, 9., 11.)*g(d, seam-.7, 3.)*tight*.37
        Y[:] -= g(a, 5.4, 3.7)*g(d, seam-11., 4.5)*tight*.85
        Y[:] += g(a, 4., 3.7)*g(d, 38., 4.)*tight*.44
        Y[:] -= g(a, 13., 5.2)*g(d, 39. if s.form == 12 else 35., 6.)*tight*.63
        Z[:] -= g(a, 14.1, 5.2)*g(d, 43. if s.form == 12 else 38.2, 3.1)*tight*.47
        Z[:] -= g(a, 19., 4.3)*g(d, seam+2., 4.)*skin*.37
    if s.form == 9:
        Z[:] += g(a, 9., 5.1)*g(d, 52., 4.6)*tight*.71
        Y[:] -= g(a, 8., 5.)*g(d, 55., 4.6)*tight*.16
        Y[:] -= g(a, 2., 13.)*g(d, 66.8, 5.)*tight*.47
        Y[:] += g(a, 2., 5.3)*g(d, 40., 3.7)*tight*.54
        Z[:] -= g(a, 11.6, 5.3)*g(d, 38., 4.5)*tight*.41
        Y[:] -= g(a, 16., 9.1)*g(d, 64., 3.)*tight*.74
        Y[:] += g(a, 27., 6.5)*g(d, 54., 8.4)*skin*.31
        Y[:] -= g(a, 33., 15.)*g(d, 66., 14.)*skin*1.14
        X[:] += sign*g(a, 36., 18.)*g(d, 74., 11.)*gate(y, 49., 16.)*.63
    if s.form == 0:
        Y[:] += g(a, 31., 17.)*g(d, 11., 1.49)*skin*.81
        Y[:] -= g(a, 24., 12.)*g(d, 13., 6.21)*skin*.35
        Z[:] += g(a, 14., 12.)*g(d, 39., 8.)*skin*1.62
        Z[:] -= g(a, 1., 7.)*g(d, 41., 8.)*skin*.67
        Y[:] -= g(a, 1.91, 7.3)*g(d, 36., 6.)*skin*2.21
        Y[:] += g(a, 9., 3.2)*g(d, 33., 6.)*skin*.68

    # Form the base of each nostril, the rounded alar rim and a short
    # transition to the upper lip. The nostril remains an open recess.
    x, y, z = s.p.T.copy()
    a = abs(x)
    d = -z
    nose = s.of(42.7, 37.61, 36.1, 41.53)
    amount = s.of(.71, .79, .66, .83)
    nw = s.of(10.31, 11.03, 8.79, 10.71)
    dy = gate(y, -12, -23)
    Y[:] -= g(a, nw, 4.4)*g(d, nose+2.41, 2.61)*dy*1.71*amount
    Z[:] += g(a, nw, 5.1)*g(d, nose+2.08, 2.59)*dy*.69*amount
    Y[:] += g(a, nw, 4.7)*g(d, nose-2.71, 2.34)*dy*.76*amount
    Y[:] -= g(a, nw+4.88, 3.3)*g(d, nose-2., 5.14)*dy*.78
    if s.form == 9:
        Z[:] -= g(a, 3., 9.4)*g(d, 32., 6.5)*dy*.57
        Z[:] -= g(a, 21., 6.1)*g(d, 60., 9.)*skin*.42
        Z[:] -= g(a, 14., 20.)*g(d, 61., 12.)*skin*1.06
        Z[:] += g(a, 12., 10.)*g(d, 72., 3.)*skin*.51
        X[:] += sign*g(a, 13., 12.)*g(d, 63., 11.)*skin*1.04
        Y[:] -= g(a, 28., 14.)*g(d, 66., 10.)*skin*.61
    if s.form in (1, 12):
        X[:] -= sign*g(a, 24., 6.7)*g(d, 61., 17.)*skin*.51
        Z[:] += g(a, 2., 11.)*g(d, -s.seam+4., 3.61)*skin*.86
        Z[:] += g(a, 13., 9.32)*g(d, -s.seam+5., 4.12)*skin*.69
        Y[:] += g(a, 6., 16.)*g(d, -s.seam+6., 4.31)*skin*.41

    # Thicken the rounded lateral wing. Preserve the upper profile of the tip.
    inner = gate(y, -4., -19.)
    Y[:] -= g(a, nw+1.92, 5.7)*g(d, nose+3.09, 2.79)*inner*s.of(1.56, 1.79, 1.55, 1.73)
    Z[:] += g(a, nw+2.13, 5.76)*g(d, nose+2.43, 2.51)*inner*s.of(.63, .71, .73, .63)
    Z[:] -= g(a, 1., 7.)*g(d, nose+1., 4.56)*inner*s.of(.44, .47, .25, .47)
    if s.form in (1, 12):
        Y[:] += g(a, 7., 16.)*g(d, -s.seam+5., 3.58)*skin*.31
        Y[:] -= g(a, 18., 12.)*g(d, -s.seam+7.7, 3.65)*skin*1.27
        Z[:] -= g(a, 7., 10.)*g(d, -s.seam+7.1, 2.8)*skin*.38
        Y[:] += g(a, 3., 7.4)*g(d, -s.seam+5.6, 1.94)*skin*.36
        Y[:] += g(a, 26., 1.8)*g(d, -s.seam+2., 5.1)*skin*.42
    if s.form == 9:
        Y[:] -= g(a, 22., 6.)*g(d, 56., 8.)*skin*.74
        Y[:] -= g(a, 31., 10.)*g(d, 59., 13.)*skin*.73
        Y[:] -= g(a, 5., 11.)*g(d, 70., 4.)*skin*.97
        Y[:] += g(a, 6., 17.)*g(d, 79., 4.)*skin*.24
        Y[:] += g(a, 29., 2.1)*g(d, 58., 4.8)*skin*.43
        Y[:] -= g(a, 9., 7.)*g(d, 81., 10.)*skin*.94
    if s.form == 0:
        Y[:] -= g(a, 21., 15.)*g(d, -11., 4.15)*skin*.73
        Y[:] += g(a, 49., 13.)*g(d, 49., 22.)*skin*1.68
        Y[:] -= g(a, 48., 11.)*g(d, 28., 15.)*skin*1.28
        Y[:] -= g(a, 11., 8.)*g(d, 41., 5.)*dy*.91

    # A subtle break where the high cheek becomes the plane beside the mouth.
    if s.form == 12:
        Y[:] -= g(a, 47., 11.)*g(d, 31.-.53*(a-42.), 6.4)*skin*1.08
        Y[:] += g(a, 47., 11.)*g(d, 39.-.43*(a-42.), 6.4)*skin*.71
        Z[:] -= g(a, 13., 12.)*g(d, 99., 9.)*gate(y, 31., 1.)*.59
    if s.form == 1:
        Z[:] += g(a, 46., 16.)*g(d, 79., 17.)*gate(y, 53., 19.)*.59
        X[:] -= sign*g(a, 54., 12.)*g(d, 74., 16.)*gate(y, 49., 19.)*.94
        Y[:] -= g(a, 13., 9.)*g(d, 85., 7.)*skin*.49
        Z[:] += g(a, 3., 16.)*g(d, 100., 7.)*gate(y, 35., 8.)*.51
    if s.form == 9:
        Y[:] -= g(a, 14., 11.)*g(d, 66., 3.81)*skin*.37
        Y[:] -= g(a, 25., 4.74)*g(d, 57., 7.)*skin*.4
        Y[:] += g(a, 30., 4.4)*g(d, 58., 4.1)*skin*.37
        X[:] += sign*g(a, 38., 17.)*g(d, 76., 16.)*gate(y, 44., 6.)*.47
        Z[:] += g(a, 8., 7.)*g(d, 39., 6.)*dy*.24
    if s.form in (1, 12):
        Y[:] -= g(a, 5., 18.)*g(d, -s.seam+4.7, 2.64)*skin*.42
        Y[:] += g(a, 8., 10.)*g(d, -s.seam+8.41, 1.74)*skin*.22

    # Corner lift, separation between upper lip and philtrum, soft arc
    # under the nose. Adjust continuously through the adjacent cheek.
    x, y, z = s.p.T.copy()
    a = abs(x)
    h = z-s.seam
    tip = gate(y, 2., -14.)
    side = gate(y, 24., 1.)
    if s.form in (1, 12):
        # Structured changes in elevation, not an increase in mouth width.
        Z[:] += tip*g(h, -.6, 8.)*(
            g(a, 8.3, 6.5)*t(0, .1, 0, .041)-g(a, .3, 3.1)*t(0, .06, 0, .24)
            + g(a, 18., 5.8)*t(0, .53, 0, .35)-g(a, 27.6, 4.8)*t(0, .62, 0, .28))
        X[:] -= sign*g(a, 25., 5.8)*g(h, -1., 12.)*tip*t(0, .46, 0, .29)
        Z[:] += tip*g(a, 7., 6.)*g(h, 6., 5.)*t(0, .48, 0, .84)
        Z[:] -= tip*g(a, 0., 2.29)*g(h, 6., 4.)*t(0, .12, 0, .41)
        Y[:] -= tip*g(a, 8., 12.)*g(h, 5.1, 3.)*t(0, .73, 0, .81)
        Y[:] -= tip*g(a, 5., 11.)*g(h, -4.11, 2.71)*t(0, .46, 0, .32)
        Z[:] -= tip*g(a, 7., 13.)*g(h, -5.3, 4.)*t(0, .36, 0, .35)
        Y[:] += tip*g(a, 25., 3.)*g(h, -.58, 2.78)*t(0, .43, 0, .86)
        Z[:] += tip*g(a, 0., 21.)*g(h, .0, 11.6)*t(0, .84, 0, .23)
        Y[:] += tip*g(a, 6., 12.)*g(z, -nose-2., 3.1)*.51
        Z[:] -= tip*g(a, 12., 4.)*g(z, -nose+1., 4.)*.58
        X[:] -= sign*g(a, 13., 8.)*g(z, -nose+1., 8.)*tip*t(0, .13, 0, .76)
        Y[:] -= side*g(a, 36., 16.)*g(z, -15., 4.2)*t(0, .48, 0, .36)
    if s.form == 1:
        # Lower the glare just above the short, wide chin.
        Z[:] -= gate(y, 41., -7.)*g(a, 6., 21.)*g(z, -94., 10.)*.25
        Y[:] += tip*g(a, 14., 18.)*g(z, -83., 6.6)*.14
        Y[:] -= side*g(a, 38., 24.)*g(z, -67., 15.)*.53
    if s.form == 12:
        Y[:] += side*g(a, 35., 15.)*g(z, -28., 8.)*.56
        Y[:] -= side*g(a, 18., 6.)*g(z, -44.2, 6.)*.56
    if s.form == 9:
        Y[:] -= tip*g(a, 1., 16.)*g(h, -5.11, 3.9)*.36
        Z[:] += tip*g(a, 8., 9.)*g(h, -2., 7.)*.31
        Z[:] -= tip*g(a, 17., 9.)*g(h, -2., 7.)*.21
        Y[:] -= side*g(a, 24., 12.)*g(z, -32., 15.)*1.03
        Y[:] -= side*g(a, 23., 14.)*g(z, -81., 15.)*1.16
        Y[:] += side*g(a, 7., 13.)*g(z, -85., 9.)*.44
        Z[:] += gate(y, 44., 1.)*g(a, 6., 19.)*g(z, -93., 17.)*.54
        Z[:] -= tip*g(a, 7., 11.)*g(z, -34., 9.)*.71
    if s.form == 0:
        # Emphasise the two hollows on either side of Merlin's nose bridge.
        Y[:] += side*g(a, 17., 9.)*g(z, -22., 16.)*1.07
        Y[:] += side*g(a, 39., 9.)*g(z, -44., 9.)*1.19
        Y[:] -= side*g(a, 45., 10.)*g(z, -25., 8.)*1.33
        Y[:] -= side*g(a, 24., 6.2)*g(z, -8., 1.86)*.71
        Y[:] += side*g(a, 31., 8.)*g(z, -12., 1.7)*.51
    if s.form == 9:
        # Slightly fuller curve at the corner farthest from the camera.
        Y[:] -= g(a, 25., 10.6)*g(z, -59., 12.7)*side*.34
        Y[:] -= g(a, 16., 16.)*g(z, -54., 8.)*side*.61
        X[:] -= sign*g(a, 42., 14.)*g(z, -45., 31.)*side*1.66
        X[:] -= sign*g(a, 51., 17.)*g(z, -71., 20.)*gate(y, 37., 11.)*1.02
        Y[:] -= g(a, 10., 18.)*g(z, -94., 8.)*side*1.16
        Y[:] += g(a, 35., 15.)*g(z, -75., 12.)*side*1.03
        Z[:] += g(a, 25., 17.)*g(z, -93., 10.)*gate(y, 46., 11.)*2.36
        Z[:] += g(a, 47., 12.)*g(z, -83., 16.)*gate(y, 47., 5.)*2.25
        Z[:] += g(a, 15., 8.)*g(h, 3., 4.)*tip*.84
        Y[:] -= g(a, 11., 10.)*g(h, 3., 4.)*tip*.23
    if s.form == 0:
        Z[:] += g(a, 11., 5.1)*g(z, -40., 5.)*tip*.47
    if s.form in (1, 12):
        # Less pronounced dip below the lip.
        Y[:] -= g(a, 3., 11.)*g(h, -10., 4.6)*side*t(0, .91, 0, .93)
        Y[:] -= g(a, 12., 9.)*g(h, -7.7, 4.6)*side*t(0, .43, 0, .56)
        Y[:] += g(a, 27., 3.)*g(h, -2., 4.8)*side*t(0, .24, 0, .29)
        Y[:] += g(a, 17., 3.17)*g(z, -nose, 4.8)*side*t(0, .41, 0, .57)

    # Fine contour where the cheek turns under the jaw and a broader
    # roll at the leading edge of the lower lip.
    if s.form == 9:
        X[:] -= sign*g(a, 41., 17.)*g(z, -76., 16.)*gate(y, 38., 11.)*1.78
        X[:] -= sign*g(a, 48., 17.)*g(z, -48., 19.)*gate(y, 38., 11.)*.55
        Y[:] += g(a, 13., 17.)*g(z, -64., 19.)*side*1.04
        Y[:] += g(a, 7., 10.)*g(z, -35., 21.)*tip*.81
        Y[:] -= g(a, 19., 16.)*g(z, -78., 10.)*tip*.73
        Y[:] -= g(a, 17., 16.)*g(z, -93., 8.)*tip*1.79
        Z[:] -= g(a, 11., 17.)*g(z, -95., 14.)*gate(y, 36., -6.)*.71
        Z[:] += g(a, 15., 15.)*g(z, -57., 8.)*tip*.39
        X[:] += sign*g(a, 24., 8.)*g(h, 1., 12.)*tip*.89
        Z[:] -= g(a, 29., 8.)*g(h, .2, 8.)*tip*.53
        Y[:] -= g(a, 16., 13.)*g(h, -5.1, 2.61)*tip*.59
        Z[:] -= g(a, 11., 13.)*g(h, -6.3, 3.71)*tip*.63
        Z[:] += g(a, 5., 4.)*g(h, 6.4, 3.11)*tip*.35
        Z[:] += g(a, 16., 12.)*g(h, 4., 3.81)*tip*.16
    if s.form in (1, 12):
        # Continue the border of the lower lip into the corners. The
        # lip is narrowest at midline, with fuller lateral tubercles.
        Y[:] -= g(a, 10., 9.)*g(h, -3., 2.4)*tip*t(0, .28, 0, .39)
        Z[:] -= g(a, 8., 9.)*g(h, -5.6, 2.92)*tip*t(0, .57, 0, .76)
        Z[:] += g(a, 11., 8.)*g(h, 5.2, 3.)*tip*t(0, .72, 0, .77)
        Z[:] += g(a, 18., 8.)*g(h, 2.6, 4.5)*tip*t(0, .14, 0, .01)
        Z[:] += g(a, 25., 3.84)*g(h, -1., 9.)*side*t(0, .23, 0, .29)
        Y[:] += g(a, 26., 6.1)*g(h, -1., 9.)*side*t(0, .26, 0, .11)
        Y[:] -= g(a, 12., 7.)*g(z, -nose-3., 2.74)*tip*t(0, .69, 0, .74)
        Z[:] -= g(a, 11., 7.)*g(z, -nose+2., 3.87)*tip*t(0, .28, 0, .53)
        Y[:] -= g(a, 13., 3.)*g(z, -nose-1., 3.1)*tip*.56
        Y[:] += g(a, 1., 6.)*g(z, -nose, 5.)*tip*t(0, .68, 0, .66)
    if s.form == 0:
        Z[:] += g(a, 11., 7.)*g(z, -41., 5.)*tip*.52
        Z[:] += g(a, 41., 8.)*g(z, 15., 9.)*side*.42
        Y[:] += g(a, 42., 11.)*g(z, -45., 10.)*side*.89
        Y[:] += g(a, 28., 12.)*g(z, -9.9, 1.04)*side*.38
    if s.form == 12:
        X[:] += sign*g(a, 19., 8.)*g(z, -97., 14.)*gate(y, 46., 15.)*1.74
        X[:] += sign*g(a, 31., 11.)*g(z, -93., 12.)*gate(y, 46., 15.)*.62
        Y[:] += g(a, 17., 10.)*g(z, -86., 14.)*side*.44
        X[:] -= sign*g(a, 49., 11.)*g(z, -78., 13.)*gate(y, 47., 15.)*.68
        Y[:] += g(a, 47., 8.)*g(z, -51., 14.)*side*.49

    if s.form == 9:
        # Small upward pull at the corners. Avoid exposing too much of
        # the incisors at the far side of a three-quarter smile.
        Z[:] += tip*g(a, 23., 5.)*g(h, 1., 8.)*.37
        Z[:] -= tip*g(a, 9., 7.)*g(h, 1., 3.8)*.78
        Z[:] += tip*g(a, 11., 11.)*g(h, -4.5, 2.7)*.26
        Y[:] -= tip*g(a, 7., 8.)*g(h, 4.1, 4.1)*.64
        Y[:] += tip*g(a, 22., 5.)*g(h, -1., 4.)*.32
        Z[:] += side*g(a, 42., 11.)*g(z, -73., 18.)*.56
        Y[:] -= side*g(a, 32., 9.)*g(z, -31., 11.)*.46
        Y[:] -= side*g(a, 14., 12.)*g(z, -83., 17.)*.77
    if s.form in (1, 12):
        # Close the centre without displacing the paired outer lip rolls.
        Z[:] += tip*g(a, 10., 14.)*g(h, -2.1, 2.)*t(0, .31, 0, .41)
        Z[:] -= tip*g(a, 4., 6.)*g(h, 1.3, 2.61)*t(0, .13, 0, .21)
        Z[:] += tip*g(a, 14., 7.)*g(h, 4.7, 4.)*t(0, .34, 0, .23)
        Y[:] += tip*g(a, 7., 9.)*g(h, -4., 3.2)*t(0, .33, 0, .23)
        Y[:] -= tip*g(a, 9., 13.)*g(h, -10., 5.)*t(0, .23, 0, .31)
        X[:] -= sign*side*g(a, 26., 6.)*g(h, 0., 8.)*t(0, .73, 0, .49)
        X[:] += sign*side*g(a, 20., 7.)*g(z, -92., 9.)*t(0, .37, 0, .61)
        Y[:] += side*g(a, 23., 9.)*g(z, -46., 11.)*t(0, .39, 0, .51)
    if s.form == 0:
        # Deep set upper lids beneath a heavier fold.
        Z[:] += side*g(a, 11., 12.)*g(z, -42., 8.)*.54
        Y[:] -= side*g(a, 31., 11.)*g(z, 3.8, 2.4)*.51
        Y[:] += side*g(a, 49., 9.)*g(z, 0., 5.)*.8
        Y[:] += side*g(a, 27., 11.)*g(z, -12.2, 1.7)*.86
        Y[:] -= side*g(a, 22., 9.)*g(z, -9.6, 2.1)*.48
        Y[:] -= side*g(a, 39., 14.)*g(z, -28., 7.)*.81
    if s.form == 9:
        # The leading edge of the lip, as seen from the second angle.
        Z[:] += g(a, 2., 4.7)*g(h, .38, 3.74)*tip*.62
        Z[:] -= g(a, 14., 9.)*g(h, 1.1, 7.76)*tip*.41
        Y[:] += g(a, 14., 12.)*g(h, 1., 6.)*tip*1.04
        Y[:] += g(a, 7., 12.)*g(h, 4., 7.)*tip*.41
        Y[:] -= g(a, 7., 9.44)*g(h, -5., 3.76)*tip*.64
        X[:] -= sign*g(a, 19., 12.)*g(h, 1., 10.)*tip*.61
        Y[:] -= g(a, 34., 14.)*g(z, -41., 15.)*side*.46
        Y[:] += g(a, 1., 5.)*g(z, -32., 12.)*side*.64
        Z[:] -= g(a, 4., 11.)*g(z, -38., 7.2)*side*.61
        Y[:] -= g(a, 13., 18.)*g(z, -90., 11.)*side*.52
    if s.form == 0:
        Z[:] += g(a, 9., 15.)*g(z, -46., 7.)*tip*.73
        Y[:] += g(a, 6., 9.)*g(z, -32., 9.)*tip*.41
    if s.form in (1, 12):
        Y[:] -= g(a, 4., 17.)*g(h, -5., 3.06)*tip*t(0, .24, 0, .37)
        Z[:] += g(a, 5., 5.)*g(h, 4., 3.)*tip*t(0, .47, 0, .72)
        Z[:] += g(a, 27., 4.8)*g(h, -.6, 8.)*side*t(0, .56, 0, .32)
        X[:] -= sign*g(a, 18., 5.2)*g(z, -nose, 4.)*tip*t(0, .13, 0, .51)
    s.attrs['neutral'] = s.p.copy()*.001
