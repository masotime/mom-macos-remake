"""Colour and roughness live on the head, in the undeformed anatomy.
Sculpted planes provide the light and shadow. No photographic transfers.
"""
from .sitter import g, gate, halfway, sat
from craft import (bsdf, mesh, mix, paint, relief, rgb_ramp, shader_node, subdiv, surface,
                   variation)
from mathutils.bvhtree import BVHTree
from faces import expression, vertices_to_scalars
import numpy as np


def tones(s):
    take = s.of
    x, y, z = s.p.T
    a = abs(x)
    F = s.attrs
    full = F['face']
    c = take((.535, .223, .121), (.398, .144, .058), (.843, .407, .224), (.418, .137, .052))
    count = len(x)
    tint = np.tile(c, (count, 1))
    def wash(rgb, fac):
        tint[:] += (rgb-tint)*sat(fac)[:, None]
    def patina(rgb, fac):
        tint[:] *= halfway(1., np.array(rgb), sat(fac)[:, None])
    # Warm ear and cheek, warmer nose. Working values are linear.
    patina((1., .72, .51), F['blush']*take(.89, .47, .66, .5))
    patina((1., .49, .39), g(y, 69, 29)*gate(a, 63, 76)*g(z, -10, 36))
    wash((.571, .102, .072), g(a, 0, 12)*g(z, -36, 7)*full*take(.26, .1, .1, .08))
    # Warmer around the lid margin. Cooler in the trough below.
    socket = g(a, 32, 21)*g(z, 2, 9)*full
    patina((.43, .32, .25), socket*take(.93, .91, .41, .91))
    patina((.38, .4, .52), g(a, 31, 17)*g(z, -10, 4.3)*full*take(.76, .49, .2, .51))
    patina((.48, .34, .28), g(a, 12, 9)*g(z, 2.85, 10)*full*take(.55, .63, .16, .74))
    patina((.39, .24, .13), F['folds']*take(.88, .78, .39, .87))
    # Golden undertone above Freya's copper shadow, plum under her lashes.
    if s.form == 9:
        wash((.2, .061, .039), g(a, 38, 19.6)*g(z, 5.4+.13*(a-29), 6.39)*full*.98)
        wash((.379, .119, .056), g(a, 41, 18)*g(z, 7+.053*(a-21), 5.1)*full*.61)
        wash((.815, .507, .226), g(a, 30, 14)*g(z, 10, 4.1)*full*.46)
        wash((.32, .084, .046), g(a, 37, 15)*g(z, -4.7+.14*(a-32), 2.7)*full*.41)
        wash((.475, .103, .06), g(a, 47, 18)*g(z, -32, 14)*full*.258)
        patina((1.08, 1.071, 1.036), g(a, 31, 19)*g(z, -16, 6)*full)
    elif s.form == 0:
        patina((.89, .75, .63), g(a, 34, 23)*g(z, -23., 8)*full*.55)
        wash((.471, .154, .07), g(a, 21, 17)*g(z, -40, 12)*full*.31)
    elif s.form == 1:
        patina((.925, .85, .82), g(a, 36, 21)*g(z, -66., 35)*full*.63)
    if s.form != 9:
        patina((.52, .49, .46), g(a, 32, 18)*g(z, 3+.063*(a-32), 3.46)*full*.77)
        patina((.62, .5, .36), g(a, 38, 29)*g(z, 14+.17*(a-31), 5.3)*full*.64)
    if s.form == 9:
        wash((.159, .036, .019), g(a, 41.3, 16)*g(z, 3.74+.032*(a-33.), 4.11)*full*.49)
        wash((.129, .025, .01), g(a, 47., 6.3)*g(z, 1.21+.18*(a-39), 2.31)*full*.58)
        wash((.411, .134, .086), g(a, 33., 16.)*g(z, -5.29+.059*(a-32), 3.11)*full*.48)
    # The medial and lateral canthi have soft shadows. Aim for the
    # portrait's more definite upper border and a warm wet lower lid.
    from .features import aperture
    u = np.clip((a-s.lo)/(s.hi-s.lo), 0, 1)
    corner = gate(a, s.lo-2, s.lo+3)*gate(a, s.hi+4, s.hi-2)*full
    high = aperture(s, u, 1, True)
    low = aperture(s, u, 1, False)
    patina((.451, .279, .254), g(z, high+1.63, 3.22)*corner)
    wash((.049, .012, .007), g(z, high+.56, 1.34)*corner*take(.82, .87, .97, .92))
    if s.form == 9:
        patina((.64, .49, .31), g(z, low-1., 1.6)*corner)
        wash((.076, .02, .009), g(z, high+.83, 1.32)*gate(a, 32, 41)*corner*.84)
        wash((.034, .007, .005), g(z, 1.24+.253*(a-46), 1.0)*g(a, 49.1, 5.41)*full*.981)
    else:
        patina((.49, .33, .26), g(z, low-.74, 1.31)*corner*.71)
    wash((.029, .006, .005), F['cavity']*.98)
    wash((.02, .004, .003), F['cavity']**3)
    patina((.33, .14, .11), F['crease']*.76)
    wash(take((.184, .073, .052), (.096, .03, .015), (.036, .011, .01), (.092, .033, .022)),
         F['lid']*take(.77, 1.02, 1.19, 1.06))
    wash((.553, .183, .129), F['rim']*.77)
    lip = gate(F['lips'], take(.14, .13, .047, .12), take(.79, .74, .725, .761))
    top = take((.276, .066, .027), (.223, .059, .034), (.302, .059, .071), (.274, .081, .035))
    lower = take((.383, .114, .062), (.359, .096, .049), (.406, .083, .087), (.406, .108, .048))
    wash(halfway(np.array(top), np.array(lower), sat(F['lip_lower']*1.17)[:, None]), lip)
    patina((.64, .51, .45), F['bloom']*.46)
    # Variation in the lower vermilion and fine brown-red ridges at
    # the commissures. Stronger lower lid reflecting a lit plane.
    patina((1.08, .93, .86), g(a, 8., 14.)*F['lip_lower']*.73)
    # Keep the area beyond Raven's lip the same tone as the cheek.
    corner = full if s.index != 1 else np.zeros_like(full)
    shade = g(a, s.width-.5, 3.81)*g(z, s.seam-1.74, 3.12)*corner
    patina((.57, .46, .37), shade*.79)
    patina((.56, .42, .32), g(a, s.width+1.1, 1.43)*g(z, s.seam-3.39, 3.22)*corner*take(.41, .66, .39, .81))
    patina((.63, .47, .38), g(a, 38, 14.)*g(z, high+.85, 2.24)*full*.83)
    wash((.588, .226, .166), g(a, 32, 14.)*g(z, low-1.28, .74)*full*take(.48, .31, .47, .43))
    if s.form == 9:
        wash((.382, .073, .062), g(a, 18., 4.)*g(z, -3.6, 1.49)*full*.97)
        wash((.057, .019, .014), g(a, 44.7, 10.21)*g(z, high+.93, 1.44)*full*.93)
        wash((.036, .011, .007), g(a, 49.2, 4.21)*g(z, .81+.29*(a-47), 1.13)*full*.91)
        patina((.78, .65, .62), g(a, 24.2, 7.4)*g(z, 3., 3.)*full*.63)
    wash((.021, .003, .002), F['inside']*1.06)
    fold = sat(g(a, s.width, 3.)*g(z, s.seam, 3.8)*corner)
    patina((.53, .39, .26), fold*.77)
    from .eyebrows import browpigment
    browpigment(s, tint)
    if s.form == 9:
        # Keep the head-side of the joint in harmony with the existing body.
        wash((.605, .272, .132), gate(-z, 86., 109.)*gate(y, -19., 14.))
        wash((.618, .269, .139), gate(y, 12., 53.)*gate(-z, 51., 97.))
        patina((1., .865, .802), g(a, 45., 16.)*g(z, -32., 19.)*full*.83)
        patina((.67, .54, .47), g(a, 20., 7.)*g(z, -3.6, 2.23)*full*.89)
    if s.form == 1:
        wash((.322, .128, .056), gate(-z, 91., 111.)*gate(y, -12., 19.))
    if s.form == 12:
        wash((.364, .122, .042), gate(-z, 92., 113.)*gate(y, -16., 18.))
    # The ridge turns into a recessed plane below the lower lid.
    dark = full*gate(a, 11., 21.)*gate(a, 55., 44.)
    patina((.53, .39, .31), g(z+10., .12*(a-26.), 4.71)*dark*take(.69, .61, .14, .51))
    patina((.45, .33, .27), g(z+13., .19*(a-26.), 1.68)*dark*take(.77, .31, .12, .31))
    patina((.44, .32, .26), g(a, 22., 8.8)*g(z, -5.1, 4.42)*full*take(.67, .4, .28, .4))
    patina((.48, .35, .29), g(a, 11.3, 6.42)*g(z, 5., 6.2)*full*take(.7, .74, .28, .6))
    patina((.61, .54, .47), g(a, 50., 16.)*g(z, -52., 20.)*gate(y, 41, -4)*take(.7, .24, .19, .43))
    patina((1.21, 1.15, 1.09), g(a, 41., 14.)*g(z, -24., 9.)*full*take(.81, .49, .58, .78))
    patina((.67, .51, .42), g(a, 19.+.296*(-z-42.), 3.21)*g(z, -50., 14.)*full*take(.64, .43, .23, .38))
    patina((.74, .6, .51), g(a, 28.6, 2.3)*g(z, s.seam-1.41, 4.6)*corner*take(.28, .82, .52, .86))
    if s.form == 9:
        wash((.641, .157, .086), g(a, 42., 16.)*g(z, -31., 14.)*full*.142)
        patina((1.12, 1.01, .91), g(a, 8., 21.)*g(z, -73., 19.)*full*.35)
        wash((.239, .053, .027), g(a, 15., 3.3)*g(z, -3.29, 1.41)*full*.94)
        patina((.53, .43, .41), g(a, 39., 14.)*g(z, low-1.43, .81)*full*.91)
        patina((.29, .22, .22), g(a, 47., 8.4)*g(z, 1.41+.24*(a-47), 1.11)*full*.99)
        patina((.43, .27, .21), g(a, 29.1, 2.4)*g(z, s.seam+2.01, 2.17)*full*.76)
    # Strengthen the fold where the lip rolls into the skin.
    if s.form == 9:
        wash((.267, .054, .054), lip*.27)
        wash((.258, .072, .068), g(a, 8., 5.6)*g(z, -68., 1.41)*full*.35)
        patina((1.06, .91, .84), g(a, 32., 20.)*g(z, -31., 19.)*full*.83)
    if s.form in (1, 12):
        wash((.318, .081, .034), lip*.2)
        patina((.69, .53, .47), g(a, 21.+.315*(-z-43.), 2.01)*g(z, -50., 11.)*full*.51)
        patina((.78, .61, .47), g(a, 26., 6.)*g(z, s.seam, 3.)*corner*.27)
    if s.form == 0:
        patina((.55, .43, .31), g(a, 26., 18.)*g(z, -5., 6.)*full*.58)
        patina((.54, .41, .29), g(a, 14., 4.8)*g(z, -26., 13.)*full*.49)
        patina((1.1, .91, .73), g(a, 14., 28.)*g(z, -31., 16.)*full*.71)
    # Pigment follows the two separate rolls, wet rim and lower crease.
    if s.form in (1, 12):
        upper = lip*gate(F['lip_lower'], .44, .06)
        lower = lip*gate(F['lip_lower'], .51, .87)
        wash((.149, .041, .021) if s.form == 1 else (.184, .043, .019), upper*.73)
        wash((.306, .093, .043), lower*.46)
        patina((.64, .53, .39), g(a, 6., 20.)*g(z, s.seam-9., 2.53)*full*.73)
        patina((.64, .53, .46), g(a, 17., 8.1)*g(z, s.seam-4., 2.)*full*.67)
        patina((.61, .52, .42), g(a, 1., 3.81)*g(z, s.seam+10.7, 2.9)*full*.68)
        patina((.6, .49, .38), g(a, 33., 19.)*g(z, -8., 2.7)*full*.41)
        patina((1.13, 1.12, 1.09), g(a, 41., 13.)*g(z, -21., 7.)*full*.64)
    if s.form == 9:
        pigment = gate(F['lips'], .24, .66)
        wash((.289, .043, .051), pigment*gate(F['lip_lower'], .43, .06)*.8)
        wash((.385, .071, .061), pigment*gate(F['lip_lower'], .53, .78)*.54)
        patina((.58, .38, .36), g(a, 3., 13.)*g(z, -72., 2.31)*full*.55)
        patina((.76, .61, .57), g(a, 31., 17.)*g(z, -6.65, 1.36)*full*.61)
        patina((.92, .79, .71), g(a, 21., 23.)*g(z, -37., 49.)*full*.73)
    if s.form == 0:
        patina((.47, .34, .29), g(a, 23., 14.)*g(z, -4., 5.21)*full*.68)
        patina((.49, .36, .31), g(a, 28., 12.)*g(z, -11., 1.44)*full*.63)
        patina((.51, .41, .34), g(a, 16., 6.)*g(z, -28., 15.)*full*.71)
        patina((.56, .46, .38), g(a, 31., 17.)*g(z, 5.5+.1*(a-31.), 4.3)*full*.49)
    # Tint the skin around the lower lash rim and the edge of each nostril.
    patina((.79, .57, .42), g(a, 13.6, 6.21)*g(z, -s.of(42., 37., 36., 41.), 3.1)*full*.53)
    patina((.67, .49, .39), g(a, 26., 15.7)*g(z, -5.52, 1.4)*full*s.of(.62, .68, .24, .63))
    patina((1.2, 1.16, 1.14), g(a, 33., 12.2)*g(z, -6.7, 1.3)*full*s.of(.86, .92, .51, .94))
    if s.form == 9:
        wash((.337, .063, .061), g(a, 8., 8.9)*g(z, -54., 3.21)*full*.4)
        patina((.41, .29, .21), g(a, 26., 6.)*g(z, s.seam+1., 2.61)*full*.52)
        patina((.89, .64, .53), g(a, 16., 7.)*g(z, -44., 6.4)*full*.33)
        patina((1.19, 1.16, 1.1), g(a, 4., 11.)*g(z, -26., 9.6)*full*.62)
    if s.form in (1, 12):
        # The nose wing and malar triangle carry separate lighting planes.
        patina((.73, .56, .46), g(a, 44.-.54*(-z-25.), 8.3)*g(z, -39., 17.)*full*.84)
        patina((1.22, 1.17, 1.1), g(a, 40., 15.)*g(z, -23., 7.1)*full*.91)
        wash((.176, .048, .023), g(a, 12., 15.)*g(z, s.seam+4.03, 2.11)*full*.72)
        wash((.334, .107, .047), g(a, 16., 13.)*g(z, s.seam-3.81, 2.14)*full*.43)
        wash((.292, .081, .036), g(a, 15., 1.8)*g(z, -s.of(42., 38., 36., 41.), 3.4)*full*.37)
        patina((.55, .43, .34), g(a, 19., 1.56)*g(z, -s.of(42., 38., 36., 41.), 6.7)*full*.71)
    if s.form == 9:
        wash((.31, .048, .047), g(a, 6.5, 7.3)*g(z, -54.2, 2.63)*full*.79)
        patina((.63, .41, .37), g(a, 3., 12.)*g(z, -73., 1.68)*full*.33)
        patina((.76, .62, .55), g(a, 36., 18.)*g(z, -7., 2.11)*full*.31)
        patina((1.1, 1.08, 1.04), g(a, 26., 25.)*g(z, -51., 32.)*full*.88)
        wash((.242, .038, .031), g(a, 25., 4.2)*g(z, -60., 3.61)*full*.66)
    if s.form == 0:
        patina((.64, .53, .45), g(a, 29., 24.)*g(z, 3., 7.)*full*.66)
        patina((.66, .52, .42), g(a, 34., 25.)*g(z, -16., 16.)*full*.65)
        patina((.68, .53, .39), g(a, 42., 14.)*g(z, -51., 16.)*full*.51)
    # No pitch-black triangles at the corners of a closed mouth.
    if s.form in (1, 12):
        wash((.188, .075, .037), g(a, 25.6, 3.4)*g(z, s.seam-1.26, 3.83)*corner*.36)
        patina((1.24, 1.15, 1.06), g(a, 31., 11.)*g(z, -9., 2.6)*full*.61)
        patina((.66, .52, .41), g(a, 32., 18.)*g(z, -12.9+.16*(a-29), 2.21)*full*.53)
        patina((1.08, 1.1, 1.07), g(a, 17., 19.)*g(z, -36., 14.)*full*.56)
        wash((.504, .199, .098), g(a, 18., 16.)*g(z, s.seam-5., 1.41)*full*.18)
    elif s.form == 9:
        patina((1.08, .97, .93), g(a, 15., 26.)*g(z, -32., 29.)*full*.74)
        patina((.81, .58, .47), g(a, 39., 16.)*g(z, -35., 16.)*full*.29)
        wash((.443, .097, .083), g(a, 9., 13.)*g(z, -66., 3.52)*full*.22)
    elif s.form == 0:
        patina((.6, .53, .49), g(a, 12., 7.)*g(z, -17., 15.)*full*.54)
        patina((.53, .43, .35), g(a, 32., 14.)*g(z, -7.6, 1.33)*full*.66)
        patina((.77, .62, .57), g(a, 26., 23.)*g(z, 19., 2.39)*full*.55)
    if s.form in (1, 12):
        edge = z-s.seam
        upper = g(edge, 4., 3.51)*gate(a, 27., 14.)*full
        lower = g(edge, -4.45, 3.66)*gate(a, 24., 11.)*full
        wash((.14, .032, .016), upper*.934)
        wash((.339, .09, .048), lower*.77)
        patina((.69, .48, .31), g(a, 24., 4.1)*g(edge-.23, 1., 3.2)*corner*.64)
        patina((.67, .5, .34), g(a, 6., 15.)*g(edge, -8., 2.86)*full*.38)
        patina((1.26, 1.23, 1.18), g(a, 6., 12.)*g(edge, -3.21, 1.29)*full*.93)
        wash((.319, .106, .058), g(a, 11., 5.74)*g(z, -s.of(41., 38., 36., 42.), 4.81)*full*.65)
        patina((.74, .63, .47), g(a, 17., 3.24)*g(z, -s.of(41., 37., 36., 42.), 5.41)*full*.92)
        patina((1.17, 1.12, 1.09), g(a, 19., 19.)*g(z, -40., 21.)*full*.64)
        if s.form == 1:
            patina((1.04, .983, .94), g(a, 20., 16.)*g(z, -47., 14.)*full*.87)
            patina((.67, .51, .38), g(a, 35., 15.)*g(z, -10., 3.1)*full*.64)
    if s.form == 9:
        wash((.328, .073, .063), g(a, 13., 13.)*g(z, -56., 3.49)*full*.52)
        patina((1.05, 1.12, 1.16), g(a, 28., 18.)*g(z, -6., 4.43)*full*.68)
        patina((1.13, 1.07, .99), g(a, 38., 10.)*g(z, -31., 10.43)*full*.64)
    if s.form == 0:
        patina((.5, .34, .26), g(a, 16., 10.)*g(z, -16., 19.)*full*.96)
        patina((.43, .34, .28), g(a, 40., 15.)*g(z, -43., 12.)*full*.92)
        patina((.56, .46, .33), g(a, 29., 11.)*g(z, -12., 1.7)*full*.91)
        patina((.75, .64, .5), g(a, 19., 17.)*g(z, 21., 6.)*full*.64)
    if s.form in (1, 12):
        wash((.153, .045, .021), g(a, 13., 13.)*g(edge, 4.+1.22*g(a, 6., 6.), 2.74)*full*.72)
        wash((.199, .063, .039), g(a, 12., 5.2)*g(z, -s.of(43, 39, 36, 43), 3.1)*full*.71)
        wash((.379, .123, .044), g(a, 37., 22.)*g(z, -37., 16.)*full*.28)
        patina((1.13, 1.02, .96), g(a, 6., 6.)*g(edge, 11.2, 3.21)*full*.92)
        patina((.57, .39, .22), g(a, 20., 2.8)*g(z, -39., 8.)*full*.71)
        patina((1.05, .97, .92), g(a, 2., 31.)*g(z, -9., 30.)*full*.62)
    if s.form == 9:
        patina((.94, .91, .86), g(a, 14., 12.)*g(z, -72., 1.64)*full*.84)
        patina((1.04, 1.13, 1.14), g(a, 12., 9.)*g(z, -38., 5.4)*full*.91)
        patina((.79, .47, .36), g(a, 50., 16.)*g(z, -34., 16.)*full*.68)
        wash((.396, .107, .108), g(a, 10., 17.)*g(z, -65., 3.62)*full*.55)
        wash((.248, .051, .055), g(a, 14., 9.)*g(z, -55.1, 3.62)*full*.51)
        wash((.462, .111, .071), g(a, 9., 14.)*g(z, -38., 6.61)*full*.28)
        wash((.446, .131, .086), g(a, 28., 19.)*g(z, -7., 1.31)*full*.26)
    # Ride the lip color up over the outer edge of the vermilion.
    if s.form in (1, 12):
        edge = z-s.seam
        curve = 5.75+1.14*g(a, 6., 3.9)-3.18*(a/23.)**2
        m = gate(a, 26., 17.)*gate(edge, curve+1.61, curve-.84)*gate(edge, .39, 2.11)*full
        wash((.158, .043, .017), m*.83)
        wash((.371, .104, .044), gate(a, 27., 16.)*gate(edge, -8.7, -7.1)*gate(edge, -.6, -2.4)*full*.23)
        wash((.428, .123, .061), g(a, 6., 11.)*g(edge, -3.4, 1.41)*full*.65)
        # Warm ambient color at the edges of the nares.
        wash((.328, .084, .031), g(a, 11., 7.)*g(z, -s.of(43., 38., 36., 42.), 4.2)*full*.64)
        patina((.78, .62, .48), g(a, 37., 8.)*g(z, -36., 13.)*full*.43)
        patina((.81, .73, .67), g(a, 54., 12.)*g(z, -57., 17.)*full*.69)
        wash((.322, .104, .047), g(a, 8., 15.)*g(z, -51., 4.)*full*.14)
        patina((.72, .64, .54), g(a, 35., 10.)*g(z, -12.6+.222*(a-27), 1.41)*full*.93)
        if s.form == 12:
            patina((.69, .46, .34), g(a, 28., 7.)*g(z, -51., 17.)*full*.82)
            patina((.55, .46, .31), g(a, 40., 9.)*g(z, -78., 7.)*full*.41)
            patina((.73, .61, .53), g(a, 17., 3.36)*g(z, -23., 17.)*full*.81)
        else:
            patina((.78, .65, .54), g(a, 24., 8.)*g(z, -53., 11.)*full*.62)
    if s.form == 9:
        edge = z-s.seam
        curve = 7.58+1.26*g(a, 8., 4.4)-2.4*(a/23.)**2
        m = gate(a, 26., 18.)*gate(edge, curve+1.41, curve-1.01)*gate(edge, 1., 3.6)*full
        wash((.259, .043, .046), m*.65)
        wash((.329, .057, .059), gate(a, 26., 17.)*gate(edge, 1., -2.41)*gate(edge, -11., -8.)*full*.34)
        wash((.549, .171, .097), g(a, 11., 12.)*g(z, -37., 5.2)*full*.45)
        patina((.61, .48, .37), g(a, 14., 4.)*g(z, -29., 7.)*full*.38)
        wash((.611, .181, .077), g(a, 34., 18.)*g(z, -37., 18.)*full*.21)
        patina((1.21, 1.09, 1.02), g(a, 18., 14.)*g(z, -58., 17.)*full*.48)
        patina((.91, .77, .67), g(a, 32., 17.)*g(z, -13., 6.8)*full*.36)
    if s.form == 0:
        patina((.67, .48, .37), g(a, 12., 6.)*g(z, -24., 21.)*full*.62)
        wash((.248, .058, .03), g(a, 11., 7.)*g(z, -41., 4.2)*full*.56)
        patina((.64, .51, .37), g(a, 36., 12.)*g(z, -43., 15.)*full*.6)
        patina((.63, .51, .34), g(a, 22., 25.)*g(z, 21., 2.4)*full*.72)
    if s.form in (1, 12):
        m = g(a, 28., 17.)*g(z, -12.+.19*(a-26.), 1.86)*full
        patina((.78, .56, .42), m*.49)
        edge = z-s.seam
        wash((.33, .079, .028), g(a, 11., 17.)*g(edge, -4.7, 3.1)*full*.62)
        wash((.287, .067, .028), g(a, 16., 14.)*g(edge, -7.21, 1.6)*full*.47)
        patina((.72, .58, .42), g(a, 18., 4.)*g(z, -38., 9.)*full*.61)
        patina((1.11, 1.06, 1.), g(a, 8., 9.)*g(z, -45., 2.36)*full*.64)
        patina((1.19, 1.04, .97), g(a, 18., 17.)*g(z, -62., 21.)*full*.83)
    if s.form == 9:
        wash((.298, .068, .063), g(a, 14., 6.)*g(z, -56., 3.2)*full*.39)
        wash((.307, .062, .051), g(a, 19., 8.)*g(z, -63., 1.7)*full*.44)
        patina((1.09, 1.19, 1.17), g(a, 39., 12.)*g(z, -34., 14.)*full*.38)
        wash((.489, .124, .077), g(a, 17., 12.)*g(z, -37., 4.1)*full*.23)
        patina((.83, .63, .55), g(a, 26., 15.)*g(z, -9., 4.)*full*.41)
    if s.form == 0:
        patina((.77, .56, .42), g(a, 34., 23.)*g(z, -7., 3.1)*full*.63)
        patina((1.16, 1.11, 1.06), g(a, 23., 8.)*g(z, -13., 3.)*full*.86)
        patina((.68, .44, .29), g(a, 7., 8.)*g(z, 10., 12.)*full*.72)
        patina((1.12, 1.11, 1.06), g(a, 3., 6.)*g(z, -30., 19.)*full*.59)
        patina((.72, .57, .48), g(a, 19., 6.)*g(z, -29., 18.)*full*.54)
    if s.form == 9:
        lipmask = gate(F['lips'], .34, .78)
        wash((.202, .041, .042), lipmask*gate(F['lip_lower'], .58, .18)*.69)
        wash((.316, .071, .071), lipmask*gate(F['lip_lower'], .43, .89)*.65)
        wash((.296, .049, .045), g(a, 4., 11.)*g(z, -56., 2.5)*full*.41)
        wash((.366, .069, .049), g(a, 4., 14.)*g(z, -65., 3.)*full*.41)
        patina((1.12, 1.24, 1.25), g(a, 38., 14.)*g(z, -26., 13.)*full*.74)
        patina((.81, .65, .54), g(a, 22., 21.)*g(z, -11., 4.72)*full*.31)
        patina((1.11, 1.18, 1.12), g(a, 18., 6.)*g(z, -33., 4.)*full*.58)
        patina((.74, .53, .45), g(a, 24., 7.41)*g(z, -60., 2.1)*full*.44)
    if s.form in (1, 12):
        wave = z-s.seam
        wash((.108, .028, .012), g(a, 12., 17.)*g(wave, 4.3, 2.77)*full*.68)
        wash((.133, .029, .014), g(a, 20., 6.)*g(wave, 2.89, 2.6)*full*.76)
        wash((.297, .081, .034), g(a, 8., 11.4)*g(wave, -5.41, 2.47)*full*.83)
        patina((1.21, 1.12, 1.05), g(a, 7., 12.)*g(wave, -3.49, 1.63)*full*.68)
        patina((.82, .67, .61), g(a, 13., 12.)*g(wave, -9.2, 2.4)*full*.38)
        patina((.71, .57, .49), g(a, 26., 1.47)*g(wave-.21, 1.31, 3.7)*full*.61)
        patina((.87, .68, .53), g(a, 32., 18.)*g(z, -12., 3.21)*full*.31)
    from .nasal import flush
    tint = flush(s, tint)
    if s.form == 9:
        from .smile import glaze
        return glaze(s, tint)
    return tint


def native(s, ob):
    if s.fit:
        from .palette import color_at_rest
        color = color_at_rest(s)
    else:
        color = tones(s)
    a = ob.data.color_attributes.new(name='Complexion', type='FLOAT_COLOR', domain='POINT')
    a.data.foreach_set('color', np.asarray(np.column_stack((color, np.ones(len(color)))), np.float32).ravel())
    a = ob.data.attributes.new('Rest position', 'FLOAT_VECTOR', 'POINT')
    a.data.foreach_set('vector', np.asarray(s.attrs['neutral'], np.float32).ravel())
    for name in ('wet', 'face', 'folds', 'lips', 'eye', 'cavity', 'blush'):
        vertices_to_scalars(ob, name, s.attrs[name])
    m = surface('Skin • '+s.name, tuple(color.mean(axis=0)), .518)
    def field(k, kind='Fac'):
        return shader_node(m, 'Attribute', attribute_name=k).outputs[kind]
    dye = field('Complexion', 'Color')
    wet = field('wet')
    lips = field('lips')
    coord = field('Rest position', 'Vector')
    marbling = variation(m, 131, 4, coord, distortion=.69)
    cells = variation(m, 387, 3, coord, distortion=.19)
    pores = variation(m, 1470, 3, coord, distortion=.25)
    flecks = rgb_ramp(m, cells, [
        (.15, (.48, .29, .17)), (.255, (.74, .57, .45)),
        (.42, (1.01, 1., .994)), (.785, (1.1, 1.112, 1.12))])
    diffuse = mix(m, dye, flecks, s.of(.712, .651, .412, .649), 'MULTIPLY')
    diffuse = mix(m, diffuse, rgb_ramp(m, marbling, [
            (.19, (.69, .57, .51)), (.49, (1., 1., 1.)), (.86, (1.222, 1.24, 1.27))]),
                  s.of(.922, .769, .543, .763), 'MULTIPLY')
    strength = s.fit.strength if s.fit else {0: .76, 9: .71, 1: .74, 12: .674}[s.index]
    if strength > 0.:
        from .pigment import pigment
        diffuse = pigment(s, ob, m, diffuse, strength)
    if s.index == 1:
        from .warpaint import stripe
        diffuse = stripe(m, diffuse, coord, pores)
    bsdf(m, 'Base Color', diffuse)
    # Bounce within the naris is occluded at this scale. The weak warm
    # transmission keeps the far rim from disappearing into black.
    transmission = (.284, .075, .044) if s.index in (11, 13) else (.153, .033, .017)
    glow = mix(m, (0., 0., 0.), transmission, field('cavity'))
    if 'lip_bounce' in s.attrs:
        vertices_to_scalars(ob, 'Lip bounce', s.attrs['lip_bounce'])
        bounce = {2: (.086, .021, .015), 4: (.029, .006, .004), 10: (.109, .031, .014),
                  11: (.204, .062, .049), 13: (.122, .016, .038)}[s.index]
        glow = mix(m, glow, bounce, field('Lip bounce'))
    if s.index == 11:
        x, y, z = s.p.T
        lobe = gate(abs(x), 54., 72.)*gate(y, 28., 53.)*gate(y, 108., 82.)
        lobe *= g(z, -32., 21.)
        vertices_to_scalars(ob, 'Ear light', lobe)
        glow = mix(m, glow, (.53, .213, .083), field('Ear light'))
    bsdf(m, 'Emission Color', glow)
    bsdf(m, 'Emission Strength', .94 if s.index == 5 else s.of(.39, .47, .91, .55))
    gloss = rgb_ramp(m, marbling, [(.13, (.398,)*3), (.87, (.62,)*3)])
    if s.index == 2:
        shine = rgb_ramp(m, cells, [(.17, (.293,)*3), (.76, (.412,)*3)])
    else:
        shine = rgb_ramp(m, cells, [(.17, (.207,)*3), (.76, (.324,)*3)])
    rough = mix(m, gloss, shine, lips)
    rough = mix(m, rough, (.205,)*3, wet)
    level = s.of(.201, .166, .201, .162)
    if s.index in (11, 13):
        # Fade the glossy centre of the lip into dry skin at the corners.
        # The transition follows the smile through all its expressions.
        x, y, z = s.p.T
        cheek = gate(abs(x), 6., 19.)*gate(abs(x), 42., 29.)
        cheek *= gate(abs(z-s.seam-2.), 17., 8.)*gate(y, 2., -13.)
        vertices_to_scalars(ob, 'Cheek', cheek)
        boundary = field('Cheek')
        rough = mix(m, rough, (.641,)*3, boundary)
        level = mix(m, (level,)*3, (.11,)*3, boundary)
    bsdf(m, 'Roughness', rough)
    bsdf(m, 'Specular IOR Level', level)
    bsdf(m, 'Subsurface Weight', s.of(.088, .092, .129, .088))
    bsdf(m, 'Subsurface Scale', .00254)
    bump = {8: .648, 4: .862, 2: .833, 10: .677, 3: .891, 5: .784}.get(s.index, 1.)
    base = relief(m, marbling, s.of(.00113, .00083, .00054, .00089), .54*bump)
    dermis = relief(m, cells, s.of(.000712, .000552, .000287, .000511), .53*bump, base)
    grain = relief(m, pores, s.of(.000243, .000201, .000137, .000197), .69*bump, dermis)
    lip_coord = shader_node(m, 'VectorMath', operation='MULTIPLY')
    paint(m, lip_coord.inputs[0], coord)
    paint(m, lip_coord.inputs[1], (2.87, .91, 1.31))
    lines = variation(m, 608, 3, lip_coord.outputs[0], distortion=.62)
    relief(m, mix(m, (.5,)*3, lines, lips), .000221, .61, grain)
    ob.data.materials.append(m)
    return m


class Scan:
    def __init__(self, s):
        self.s = s
        self.bvh = BVHTree.FromPolygons(s.p, s.faces)
        self.points = s.p

    def __call__(self, x, z):
        at = self.bvh.ray_cast((x, -160, z), (0, 1, 0))[0]
        return float(at.y) if at else 0.


def skin(s, head, throat=False):
    faces = s.faces
    if throat:
        from .junction import Contact
        cut = Contact.courses(s) < 147.
        faces = np.asarray(faces)
        faces = faces[np.any(cut[faces], axis=1)].tolist()
    body = mesh(s.name+' • face', s.p*.001, faces, None, head)
    mat = native(s, body)
    body.shape_key_add(name='Rest')
    controls = {}
    for k, d in s.keys.items():
        controls[k] = expression(body, k, (s.p+d)*.001)
    subdiv(body, 1)
    return body, mat, controls, Scan(s)
