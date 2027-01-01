"""Paint the vermilion along the upper and lower rolls, including the
parts hidden in the painting when the mouth is closed.
"""
import numpy as np
from .sitter import g, gate, halfway, interp, sat

# Vertical offsets in the untrimmed portrait relative to the centre of
# the mouth. Follow the upper edge, the seal and the lower edge. The
# horizontal knots are fractions of each side, ending at the corners.
KNOTS = [-1., -.84, -.65, -.46, -.24, 0., .24, .46, .65, .84, 1.]
CONTOURS = {
    2: ([4., -6., -14., -26., -37., -30., -35., -31., -24., -13., 2.],
        [4., 2., -1., -3., -5., -4., -4., -5., -3., 1., 2.],
        [4., 8., 15., 23., 29., 32., 31., 25., 20., 12., 2.]),
    4: ([-2., -4., -10., -14., -20., -15., -20., -14., -10., -8., -5.],
        [-2., -1., -1., 0., 0., 2., 0., -1., -2., -4., -5.],
        [-2., 4., 10., 17., 23., 27., 25., 20., 15., 4., -5.]),
    10: ([-4., -7., -10., -14., -18., -13., -18., -15., -10., -6., -5.],
         [-4., -2., -1., -1., -1., 0., -1., -1., -1., -3., -5.],
         [-4., 1., 6., 12., 19., 22., 21., 16., 10., 4., -5.]),
    11: ([-3., -8., -14., -21., -27., -21., -28., -23., -18., -11., -6.],
         [-3., 0., 1., 0., -1., 0., -1., -1., -2., -4., -6.],
         [-3., 7., 16., 23., 30., 31., 29., 23., 17., 7., -6.]),
    13: ([-15., -17., -19., -22., -28., -20., -28., -23., -19., -17., -15.],
         [-15., -11., -9., -7., -5., -3., -5., -7., -8., -11., -15.],
         [-15., -2., 11., 20., 28., 31., 29., 22., 12., -2., -15.]),
}


def soften(s, color):
    # The same edge follows the skin through a smile and the full recoil.
    # Reflected colour keeps the corner from falling to black.
    x, y, z = s.p.T
    a = abs(x)
    data = s.attrs
    lower = gate(data['lip_lower'], .12, .88)
    lip = gate(data['lips'], .34, .92)
    outer = gate(a, s.width*.56, s.width+.7)
    ends = g(z, s.seam, 3.2)*outer*gate(a, s.width+7., s.width-1.)*gate(y, 2., -13.)
    color *= 1.+(ends*.56)[:, None]
    roll = data['lip_roll']
    seam = np.maximum(gate(roll, .51, .96)*lip, gate(data['inside'], .13, .63))
    data['lip_bounce'] = sat(seam+ends*.84)
    high = g(roll, .421, .156)*gate(a, s.width, s.width*.56)*lower*lip
    if s.index == 2:
        high *= .52
        # There is a bright arc on the lower roll and a thin brown
        # border where it turns into the chin. Soften the flat centre.
        color *= 1.-(.278*lip*lower)[:, None]
        color *= 1.+(lip*(1.-lower)*.481)[:, None]
        border = g(roll, .07, .12)*lower*lip
        color *= 1.-(.518*border)[:, None]
    if s.index in (4, 10):
        high *= .47
    color *= 1.+(high*.16)[:, None]
    data['wet'] = np.maximum(data['wet'], high*(.24+.12*np.sin(x*2.3+z*.482)+.089*np.cos(z*.7-x*1.7)))
    upper = g(roll, .291, .201)*gate(a, s.width-1., s.width*.61)*(1.-lower)*lip
    color *= 1.+(upper*.29)[:, None]
    color *= 1.-(.14*g(a, 16., 14.)*g(z, s.seam+8.14, 2.17)*gate(y, -4., -14.))[:, None]
    if s.index in (11, 13):
        dark = g(z, s.seam-5.82, 6.3)*gate(a, s.width, s.width*.51)*lower*lip
        color *= 1.-dark[:, None]*np.array([.121, .176, .138])
    if s.index == 11:
        color *= 1.-(.34*lip*lower)[:, None]
        color *= 1.+(.449*lip*(1.-lower))[:, None]
        color *= 1.-(.454*g(roll, .096, .131)*lower*lip)[:, None]
        color *= 1.-(.19*ends)[:, None]
    if s.index == 13:
        color *= 1.+(.716*(1.-lower)*lip)[:, None]
        color *= 1.+(.451*g(roll, .34, .14)*lip*(1.-lower))[:, None]
        color *= 1.+.66*ends[:, None]
        color *= 1.-(.389*g(roll, .029, .12)*lower*lip)[:, None]
    if s.index == 4:
        color *= 1.-(lip*.249)[:, None]
    if s.index == 10:
        color *= 1.+(lip*(.187-lower*.32))[:, None]
        color *= 1.-(.471*g(roll, .029, .12)*lower*lip)[:, None]
    return color


def register(s, uv, mask):
    x, y, z = s.p.T
    data = s.attrs
    a = abs(x)
    width = s.width
    canvas = s.fit.canvas
    left, centre, right = canvas.lips
    t = np.clip(x/width, -1., 1.)
    u = centre[0]+t*np.where(t < 0., centre[0]-left[0], right[0]-centre[0])
    top, seam, bottom = [interp(t, KNOTS, row) for row in CONTOURS[s.index]]
    # Aim the inner loops just short of the dark seam itself.
    roll = np.clip((data['lip_roll']-.024)*1.15, .041, .95)
    inset = 3.21*gate(abs(t), .97, .48)
    above = halfway(top, seam-inset, roll)
    below = halfway(bottom, seam+inset, roll)
    lower = gate(data['lip_lower'], .096, .68)
    v = centre[1]+halfway(above, below, lower)
    paint = np.column_stack((u/canvas.size[0], 1.-v/canvas.size[1], np.zeros(len(x))))
    lip = data['lips']
    # Keep the surrounding cheek, inner mouth and mouth corners independent.
    front = gate(y, -7., -18.)*gate(a, width+2., width-3.)
    retire = gate(abs(z-s.seam), 16., 7.)*front
    join = gate(lip, .07, .53)*front
    shape = gate(a, width-2.9, width-10.)*gate(data['inside'], .36, .014)*front
    strength = shape*gate(lip, .55, .96)*(.616+.262*lower)
    if s.index in (4, 10):
        strength *= .43 if s.index == 4 else .67
    return halfway(uv, paint, join[:, None]), sat(mask*(1.-.922*retire)*(1.-join)+strength)
