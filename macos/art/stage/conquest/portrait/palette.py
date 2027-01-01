"""Skin material and registration of the eight additional human portraits."""
from math import radians

import numpy as np
from mathutils import Matrix
from scipy.interpolate import RBFInterpolator

from .eyebrows import browpigment
from .features import aperture
from .sitter import g, gate, halfway, sat
from . import vermilion


def color_at_rest(s):
    x, y, z = s.p.T
    a, d = abs(x), -z
    k = s.fit
    data = s.attrs
    front = data['face']
    color = np.tile(k.complexion, (len(x), 1))

    def wash(rgb, mask):
        color[:] += sat(mask)[:, None]*(rgb-color)

    def stain(tint, weight):
        color[:] *= halfway(1., np.asarray(tint), sat(weight)[:, None])

    # Soft cheek, ear and nasal flush. Let actual occlusion shade the bridge.
    stain((1.04, .738, .656), .64*data['blush']+.84*g(y, 72., 32.)*gate(a, 60., 76.)*g(d, 8., 48.))
    stain((.677, .469, .412), data['folds']*.72)
    stain((1., .743, .72), g(a, 0., 16.)*g(d, 37., 9.)*front*.716)
    stain((1.12, 1.13, 1.16), g(a, 39., 19.)*g(d, 25., 12.)*front*.746)
    stain((.551, .419, .418), g(a, 44., 13.)*g(d, 52., 16.)*front*(.41 if s.index in (2, 3, 8) else .14))
    shadow = g(a, 32., 22.)*g(d, .92, 9.32)*front
    stain((.437, .367, .32), shadow*(.58 if s.index in (5, 10, 11) else .87))
    stain((.59, .458, .469), g(d, 10.-.114*(a-36.), 3.)*g(a, 33., 17.)*front*.76)
    stain((.413, .28, .27), g(a, 19.+.32*(d-41.), 4.7)*g(d, 49., 13.5)*front*(.25 if s.index in (3, 4, 8) else .084))
    # Follow the lid loops. A painted pupil or lash line would trail the blink.
    u = sat((a-s.lo)/(s.hi-s.lo))
    on = gate(a, s.lo-2., s.lo+3.)*gate(a, s.hi+3., s.hi-1.3)*front
    upper = aperture(s, u, 1, True)
    lower = aperture(s, u, 1, False)
    if s.index == 4:
        # Bleed the roots into a lighter stubble from cheek to jaw.
        beard = gate(a, 24., 55.)*gate(y, 76., 54.)*gate(d, 61.-.91*(a-23.), 78.-.98*(a-23.))
        chin = gate(d, 62.+.34*g(a, 13., 11.), 77.)*gate(y, 35., 5.)
        stain((.139, .123, .139), np.maximum(chin, beard)*.93)
        stain((.211, .171, .19), g(d, 72.1, 5.93)*g(a, 19., 13.)*front*.94)
        stain((.372, .31, .23), g(d, 52., 5.32)*g(a, 11., 17.)*front*.67)
    if s.index == 13:
        wash((.153, .041, .168), g(a, 39., 21.)*g(z, 7.+.213*(a-34.), 7.)*front)
        wash((.448, .248, .608), g(a, 40., 16.)*g(z, 9.+.17*(a-34.), 2.47)*front*.91)
        wash((.018, .003, .009), g(z, upper+1.22, 1.54)*on)
        wash((.022, .002, .011), g(z, lower-.95, 1.31)*on)
        wash((.013, .001, .004), g(z, 3.79+.54*(a-47.), 1.39)*g(a, 48., 8.)*front)
        stain((1.46, 1.29, 1.22), g(z, -22.+.21*(a-39.), 12.)*g(a, 38., 16.)*front)
        stain((.627, .457, .383), g(d, 7.-.26*(a-36.), 1.73)*g(a, 35., 17.)*front*.54)
        stain((1.27, 1.21, 1.17), g(d, 0., 4.5)*g(a, 32., 19.)*front)
        stain((1.45, 1.41, 1.29), g(d, 87., 12.)*g(a, 2., 23.)*front)
    else:
        stain((.43, .276, .214), g(z, upper+1.61, 2.85)*on)
        stain((.69, .493, .479), g(z, lower-1.33, 1.64)*on)
    stain((.379, .299, .21), data['crease']*.78)
    dark = (.219, .061, .047) if s.index == 5 else (.062, .013, .008)
    wash(dark, data['lid']*.94)
    wash((.448, .14, .095), data['rim']*.64)
    wash(dark, g(z, upper+.47, 1.12)*on*(.56 if s.index == 5 else .87))
    floor = (.023, .002, .001) if s.index in (2, 3, 8, 13) else (.067, .019, .012)
    wash(floor, data['cavity']*.988)
    # Separate the lower roll from the lip shadow. Keep the corners soft.
    lip = gate(data['lips'], .077, .736)
    pigment = halfway(np.array(k.mouth.dark), np.array(k.mouth.light), sat(data['lip_lower']*1.15)[:, None])
    wash(pigment, lip)
    stain((.46, .375, .329), g(z, s.seam-1.23+.33*g(a, 6., 3.), .84)*lip)
    stain((1.309, 1.194, 1.138), g(z, s.seam-4.9, 2.)*g(a, 10., 14.)*lip)
    crease = (.743, .519, .412) if s.index in (2, 5, 10, 11, 13) else (.479, .341, .319)
    stain(crease, g(z, s.seam, 3.5)*g(a, s.width, 2.72)*front)
    wash((.069, .008, .006) if s.index in (2, 10, 11) else (.024, .002, .002), data['inside']*1.13)
    if s.index in (2, 3, 4, 5, 10, 11, 13):
        # Let a little reflected colour into the outer corners. Preserve
        # the darker pigment of the centre line.
        corners = gate(a, s.width*.62, s.width+.9)*gate(a, s.width+7., s.width)*g(z, s.seam, 2.77)*front
        wash(k.mouth.dark, corners*.52)
    if s.index in (5, 10, 11, 13):
        # Carry pigment partway over the turn into the mouth, so the
        # casting light catches the edge of the lower lip.
        inner = gate(a, s.width+1., s.width-4.)*g(z, s.seam-.5, 2.62)*gate(y, -13., -24.)
        wash(k.mouth.dark, inner*.271)
    if s.index == 3:
        wash((.624, .187, .096), data['lip_lower']*lip*.51)
        stain((1.254, 1.3, 1.294), g(a, 7., 7.8)*g(z, s.seam-2.92, 1.42)*lip)
        stain((.461, .32, .24), g(a, 9.92-.197*(z-12.), 2.41)*g(z, 13.3, 9.)*front*.71)
        stain((.613, .457, .38), g(a, 24., 3.7)*g(z, -49., 9.)*front)
    if s.index == 8:
        # The lower lip catches a warm highlight even in the shadow
        # cast by the longer bristles above it.
        wash((.716, .255, .137), data['lip_lower']*lip*.57)
        stain((.759, .493, .475), g(a, 0., 29.)*g(z, s.seam-9.37, 1.76)*front)
        stain((1.46, 1.49, 1.43), g(a, 8., 7.43)*g(z, s.seam-3.38, 1.21)*lip)
        stain((.397, .298, .248), g(a, 47., 9.)*g(d, 48., 19.5)*front*.54)
        stain((.592, .287, .194), g(a, 18.7+.52*(d-43.), 2.28)*g(d, 53., 13.2)*front*.68)
    if s.index == 5:
        # Reflected hair light softens the shadow at the angle of the jaw.
        stain((1.32, 1.23, 1.19), g(a, 47., 18.)*g(d, 48., 20.)*front)
        stain((.993, .996, 1.009), front)
        wash((.607, .242, .286), lip*.327)
        stain((1.444, 1.358, 1.294), g(a, s.width-1., 3.4)*g(z, s.seam, 3.)*front)
        wash((.269, .091, .075), data['inside']*.85*g(z, s.seam, 6.))
        stain((.832, .736, .763), gate(y, 23., 52.)*gate(a, 61., 78.))
        stain((.63, .494, .389), g(a, 8.+.43*(z-12.), 2.3)*g(z, 13., 6.)*front*.76)
    if s.index == 11:
        arc = g(z, upper+5.59, 1.37)*g(a, 33., 14.)*on
        stain((.49, .35, .28), .91*arc)
        wash((.403, .142, .078), g(z, lower-1.11, 1.1)*on*.83)
        stain((1.92, 1.58, 1.54), g(z, lower+.14, .79)*on)
        stain((1.23, 1.19, 1.08), g(a, 20., 12.)*g(d, 6., 12.)*front)
        wash((.098, .024, .017), g(a, 47., 5.41)*g(z, -.31+.114*(a-47.), 1.01)*front)
        stain((1.38, 1.38, 1.32), g(z, upper+3.23, 1.44)*on*.92)
        stain((.52, .43, .36), g(z, upper+5.65, .98)*on*.56)
        wash((.33, .073, .058), g(a, 27.48, 1.95)*g(z, s.seam+1., 1.91)*front*.64)
        stain((1.29, 1.21, 1.21), g(a, 19., 5.)*g(z, -2.21, 4.17)*front)
        stain((1.63, 1.51, 1.49), g(a, 32., 21.)*g(z, -4., 7.)*front)
        stain((1.19, 1.08, 1.02), g(a, 49., 18.)*g(d, 28., 16.)*front)
        stain((1.29, 1.24, 1.22), g(a, 7., 19.)*g(d, 85., 8.)*front)
        stain((.691, .452, .366), g(a, 14., 4.13)*g(z, -1.8, 5.)*front*.51)
    if s.index == 10:
        # Warm reflected light in the curls and over the cheek and brow.
        stain((1.12, 1.014, .965), front)
        stain((.712, .533, .43), g(a, 42., 14.)*g(d, 52., 16.)*front*.43)
        stain((.73, .544, .39), g(a, 7.+.19*(z-10.), 2.)*g(z, 13., 7.)*front*.88)
        stain((1.36, 1.34, 1.22), g(a, 35., 21.)*g(z, -7., 2.)*front)
        stain((1.16, 1.28, 1.29), g(a, s.width, 6.8)*g(z, s.seam+1., 3.)*front)
    browpigment(s, color)
    if s.index in vermilion.CONTOURS:
        return vermilion.soften(s, color)
    return color


def canvas_uv(s):
    """Anchor pigment to tissue in the undeformed mesh at modelling time.

    Match the projected sockets, alae, tip, lip corners and chin to features
    on the canvas. Texture coordinates then travel with the skin through all
    expressions and all eight shots, including the reverse angle.
    """
    from .finish import Scan
    k = s.fit
    painting = k.canvas
    yaw, pitch = radians(k.yaw), radians(k.pitch)
    axes = np.asarray(Matrix.Rotation(yaw, 3, 'Z')@Matrix.Rotation(-pitch, 3, 'X'))
    look = Scan(s)

    def screen(points):
        projected = np.asarray(points)@axes.T
        return projected[:, [0, 2]]*[1., -1.]

    def spot(x, z):
        return x, look(x, z), z

    def lip(side):
        return spot(side*s.width, s.seam+k.mouth.lift)

    x, y, z = s.p.T
    tip = s.p[np.argmin(y)]
    wing = {2: 18.7, 3: 16.4, 4: 17.1, 5: 14., 8: 18., 10: 16.3, 11: 15.3, 13: 14.2}[s.index]
    chin = z[(y < 13.)&(abs(x) < 24.)].min()+1.
    samples = screen([(-32.3, -13.4, 0.), (32.3, -13.4, 0.),
                    spot(-wing, tip[2]-3.3), tip, spot(wing, tip[2]-3.3),
                    lip(-1.), spot(0., s.seam), lip(1.), spot(0., chin)])
    marks = np.asarray([*painting.eyes, *painting.nose, *painting.lips, painting.chin])
    # Extend registration towards the temples with a weak isotropic prior.
    scale = (marks[1, 0]-marks[0, 0])/(samples[1, 0]-samples[0, 0])
    guide = np.array([[-57, -40], [57, -40], [-58, 41], [58, 41], [-42, 83], [42, 83]])
    base = marks[:2].mean(0)-scale*samples[:2].mean(0)
    source = np.vstack([samples, guide])
    target = np.vstack([marks, guide*scale+base])
    warp = RBFInterpolator(source, target, kernel='thin_plate_spline', smoothing=7.)
    geometry = s.p
    if s.index == 3:
        # His portrait only shows one side of the nose. Use the visible
        # side's pigment on the far side too, behind the central ridge.
        geometry = np.column_stack((abs(x), y, z))
    u, v = warp(screen(geometry)).T
    width, height = painting.size
    uv = np.column_stack((u/width, 1.-v/height, np.zeros(len(x))))
    a = abs(x)
    mask = s.attrs['face']*gate(a, 63., 48.)*gate(y, 21., 2.)
    mask *= gate(v, painting.forehead+8., painting.forehead+86.)*gate(z, chin+2., chin+11.)
    mask *= 1.-sat(s.attrs['eye']*1.75)
    mask *= 1.-sat(s.attrs['inside']*1.61)
    mask *= 1.-.74*sat(s.attrs['cavity'])
    mask *= 1.-.52*sat(s.attrs['lips'])
    # Keep the hairline, beard, and lateral corner of the eye in 3D.
    mask *= 1.-.87*g(a, 32., 18.)*g(z, 10., 8.6)
    if s.index == 2:
        mask *= gate(z, 35., 19.)
    if s.index == 3:
        # Let the skin and the scene lights carry the turn of the bridge.
        mask *= gate(-z, 58., 42.)*(.56+.44*gate(x, -17., 1.))
        mask *= 1.-g(x, 0., 4.7)*(.61+.29*gate(z, 4., 14.))
        mask *= 1.-.55*g(a, 41., 16.)*g(z, -21., 6.)
    if s.index == 5:
        mask *= 1.-.632*g(a, 48., 22.)*g(z, -44., 24.)
    if s.index in (4, 8):
        mask *= gate(-z, 61., 43.)*gate(a, 54., 38.)
    if s.index in (11, 13):
        mask *= gate(z, 20., 8.)
    if s.index == 13:
        mask *= 1.-gate(a, 27., 44.)*gate(z, -49., -25.)
    if s.index == 10:
        mask *= gate(z, 12., 4.)
    if s.index in vermilion.CONTOURS:
        return vermilion.register(s, uv, mask)
    return uv, sat(mask)
