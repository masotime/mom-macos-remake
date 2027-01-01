"""Tlaloc's painted chest. Both pigments use the skin's rest coordinates."""
import bpy
import cv2
import numpy as np
from scipy.interpolate import CubicSpline

from brocade import Loom
from craft import bsdf, mix, paint, shader_node


def skull():
    """Cut the silhouette in chalk, then work the hollows in charcoal."""
    mark = Loom(248, 248, 4)

    def stroke(points, weight=None, shade=1., *, chalk=False):
        outline = np.array(points, float)
        if weight is None:
            outline = np.vstack((outline, outline[0]))
        # Vary the sampling interval with arc length, especially around
        # the short turns at the temples and between the teeth.
        t = np.r_[0., np.cumsum(np.linalg.norm(np.diff(outline, axis=0), axis=1)**.5)]
        line = CubicSpline(t, outline, bc_type='natural' if weight else 'periodic')
        curve = line(np.linspace(0., t[-1], len(t)*8))
        for side in (-1., 1.):
            mark.stitch(124.+curve*(side, 1.), weight, shade, silk=not chalk)

    # Vault, zygomatic arches and mandible. Leave bare skin visible
    # between each cheekbone and the lower jaw.
    stroke([(-3, 104), (35, 100), (73, 85), (99, 57), (109, 23),
            (98, -3), (104, -21), (91, -31), (79, -30), (72, -57),
            (71, -71), (47, -90), (29, -100), (12, -102), (-3, -101),
            (-4, -82), (-4, -37), (-4, 23), (-4, 78)], chalk=True)
    stroke([(67, -31), (51, -38), (43, -51), (45, -67), (59, -64),
            (63, -56)], shade=0., chalk=True)
    stroke([(14, 18), (29, 25), (67, 30), (85, 18), (82, -5), (66, -14),
            (39, -15), (23, -10), (16, -2)], shade=.86)
    stroke([(18, 17), (34, 25), (62, 27), (80, 18), (74, 1),
            (55, -11), (34, -12), (19, -5)])
    stroke([(0, -6), (6, -9), (17, -32), (13, -38), (5, -36),
            (0, -31), (-1, -15)])
    stroke([(8, 18), (19, 32), (44, 35), (63, 32), (27, 27)], shade=.57)
    stroke([(95, 25), (84, -8), (96, -17), (91, -2)], shade=.76)
    stroke([(30, -21), (48, -24), (76, -17), (57, -25), (43, -28)], shade=.51)
    stroke([(0, -62), (17, -64), (32, -61), (44, -58), (35, -71),
            (10, -74), (0, -73)], shade=.87)
    for x, width, length in ((6., 6., 14.), (18., 5., 11.), (29., 4.7, 10.), (39., 3., 12.)):
        y = -64.+.0023*x*x
        stroke([(x-width, y+length), (x-width*.78, y), (x, y-1), (x+width*.87, y+1),
                (x+width, y+length-3), (x, y+length+3)], shade=.07)
        stroke([(x-width, y-11), (x-width*.82, y-5), (x+width*.8, y-5),
                (x+width, y-14)], shade=.16)
    stroke([(4, -81), (24, -80), (39, -77), (29, -83)], shade=.53)
    # The teeth meet at a broken, dark seam.
    for x, top, base in ((0, -50, -73), (12, -52, -76), (23, -55, -74), (34, -52, -69)):
        stroke([(x*.91, top), (x, -63), (x+.5, base)], 2.66, .89)
    stroke([(0, -66), (17, -66), (27, -65), (39, -61)], 2.76, .92)
    mark.stitch([(64, 209), (62, 200), (70, 195), (67, 188), (78, 177)], 2.09, .72, silk=True)
    mark.stitch([(69, 196), (81, 198), (90, 193)], 1.4, .61, silk=True)

    # Irregular loading and the drag of a dry brush. Build both pigment
    # masks in the same coordinates as the chest, once, before posing.
    h, w = mark.work.shape
    rng = np.random.default_rng(379)

    def grain(n, m):
        samples = rng.standard_normal((n, m)).astype(np.float32)
        return cv2.resize(samples, (w, h), interpolation=cv2.INTER_CUBIC)

    y, x = np.mgrid[:h, :w].astype(np.float32)
    for axis in (x, y):
        axis += 6.*grain(11, 11)+2.4*grain(53, 51)+1.6*grain(369, 216)+1.1*grain(h, w)
    brush = .84+.073*grain(14, 14)+.056*grain(11, 371)+.091*grain(224, 214)+.12*grain(h, w)
    white = cv2.remap(mark.work, x, y, cv2.INTER_LINEAR).astype(np.float32)/255.
    black = cv2.remap(mark.dye, x, y, cv2.INTER_LINEAR).astype(np.float32)/255.
    values = np.ones((h, w, 4), np.float32)
    values[:, :, 0] = white*np.clip(brush+.154*black, .14, 1.)
    values[:, :, 1] = black*np.clip(.99+.03*grain(26, 37)+.076*grain(h, w), .27, 1.)
    tex = bpy.data.images.new('Chalk and charcoal', width=w, height=h, alpha=False, is_data=True)
    tex.pixels.foreach_set(values.ravel())
    tex.update()
    return tex


def chest(figure):
    """Bind the two shades directly into the torso's diffuse colour."""
    data = figure.skin.data
    v = figure.neutral
    uv = .5+(v[:, (0, 2)]-(0., 1.328))/(.257, .231)
    # Discard whole polygons at the back. Interpolating to a dummy UV
    # per vertex would pull a second copy of the design over the flanks.
    corners = np.concatenate([uv[list(f)] if v[f[0], 1] < -.038
                              else np.zeros((len(f), 2)) for f in figure.faces])
    data.uv_layers.new(name='Chest').data.foreach_set('uv', corners.astype(np.float32).ravel())
    m = data.materials[0].copy()
    m.name = 'Painted copper'
    data.materials[0] = m
    pigment = shader_node(m, 'TexImage', image=skull(), extension='CLIP')
    paint(m, pigment.inputs[0], shader_node(m, 'UVMap', uv_map='Chest').outputs['UV'])
    layers = shader_node(m, 'SeparateColor')
    paint(m, layers.inputs[0], pigment.outputs['Color'])
    ivory, ash = layers.outputs[:2]
    skin = m.node_tree.nodes['Principled BSDF'].inputs['Base Color'].links[0].from_socket
    pattern = mix(m, (.907, .866, .764), (.012, .007, .006), ash)
    bsdf(m, 'Base Color', mix(m, skin, pattern, ivory))
