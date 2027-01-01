"""Study a portrait's pigment as a skin material on the posed head.
Mask out the backdrop, lips' gap, hair, equipment, eyes and all silhouettes.
The UVs are permanent surface coordinates. They do not follow the camera.
"""
from mathutils import Matrix
from math import radians
import numpy as np
import bpy
from scipy.interpolate import RBFInterpolator
from .sitter import GUIDES, PAINTINGS, POSE, g, gate, interp, sat
from craft import mix, paint, shader_node


def projected(s):
    i = s.form
    a, p, r = POSE[i]
    axes = Matrix.Rotation(radians(r), 3, 'Y')@Matrix.Rotation(-radians(p), 3, 'X')@Matrix.Rotation(radians(a), 3, 'Z')
    d = np.asarray(axes)
    initial = (s.p-np.array([0., 41., 0.]))@d.T
    origin = d@np.array([0., -41., 0.])
    # The first tests all used the same view width and eye line.
    baseline = 2.54*64.6*(.884 if i == 9 else 1.)
    U = (initial[:, 0]-.83*origin[0]+(.024*179 if i == 9 else 0.))*470/baseline+235
    V = (origin[2]-initial[:, 2])*470/baseline+138.79
    return U, V


def landmarks(s):
    # 470 square review panels. x/y of geometric landmarks in the model
    # and corresponding feature coordinates on the painted target.
    if s.form == 9:
        return [
            (143, 149, 146, 145), (321, 131, 331, 128),
            (94, 155, 94, 153), (186, 156, 173, 157), (141, 132, 143, 133), (140, 163, 139, 161),
            (274, 145, 263, 148), (368, 125, 374, 125), (317, 113, 326, 111), (319, 147, 323, 146),
            (88, 99, 90, 92), (135, 99, 129, 93), (173, 115, 167, 112),
            (242, 96, 225, 99), (294, 76, 281, 76), (341, 72, 337, 68), (388, 82, 381, 80),
            (213, 151, 205, 147), (195, 205, 182, 205), (176, 246, 175, 244), (158, 250, 147, 249),
            (164, 267, 158, 275), (216, 260, 208, 263), (221, 268, 213, 270), (256, 257, 251, 254),
            (189, 269, 184, 284), (199, 273, 194, 277), (236, 271, 236, 273),
            (146, 345, 144, 343), (309, 323, 312, 329), (207, 334, 205, 337), (210, 346, 210, 351),
            (175, 335, 165, 341), (279, 326, 272, 330), (197, 311, 198, 312),
            (174, 312, 180, 311), (221, 309, 221, 307), (203, 367, 205, 378), (267, 351, 263, 362),
            (165, 350, 153, 353), (137, 294, 131, 294), (100, 221, 91, 223), (171, 417, 177, 429),
            (308, 382, 305, 386), (423, 238, 420, 240), (259, 136, 246, 144),
            (219, 18, 216, 15), (361, 37, 355, 34), (126, 44, 131, 47), (376, 166, 369, 165),
            (274, 200, 273, 204), (156, 201, 147, 206), (380, 338, 384, 341), (316, 423, 321, 433)
        ]
    pairs = s.of(
     [(0, 137, 0, 137), (47, 143, 43, 144), (94, 141, 94, 141), (141, 141, 138, 140),
      (91, 132, 94, 132), (92, 152, 93, 152), (94, 165, 95, 169),
      (28, 121, 29, 125), (8, 90, 10, 89), (0, 174, 0, 170), (0, 222, 0, 217),
      (0, 245, 0, 242), (0, 271, 0, 267), (31, 258, 31, 254), (50, 250, 50, 247),
      (48, 193, 46, 190), (77, 192, 85, 193), (145, 181, 153, 181), (36, 286, 33, 272)],
     [(0, 139, 1, 138), (46, 145, 46, 146), (92, 139, 94, 138), (135, 136, 138, 137),
      (90, 130, 94, 130), (92, 149, 96, 145), (91, 163, 91, 162),
      (32, 117, 30, 117), (65, 111, 67, 112), (121, 104, 118, 105), (169, 115, 169, 110),
      (17, 171, 18, 170), (0, 188, 0, 189), (0, 208, 0, 206),
      (40, 203, 39, 202), (84, 218, 84, 217), (135, 202, 133, 198), (169, 181, 164, 182),
      (0, 236, 0, 238), (0, 259, 0, 261), (33, 251, 30, 252), (43, 246, 39, 247),
      (52, 239, 52, 239), (42, 260, 42, 261),
      (0, 301, 0, 299), (19, 298, 20, 295), (0, 314, 0, 313), (39, 314, 42, 313),
      (79, 317, 81, 319), (0, 335, 0, 336), (44, 332, 44, 331), (33, 354, 33, 354),
      (15, 381, 16, 382), (49, 412, 48, 418), (112, 383, 114, 386), (129, 328, 130, 332),
      (133, 290, 133, 287), (97, 268, 93, 266), (16, 281, 14, 280)],
     [],
     [(0, 139, 0, 139), (51, 146, 50, 149), (94, 139, 94, 140), (137, 138, 136, 140),
      (92, 128, 94, 129), (93, 150, 95, 152), (86, 164, 88, 166),
      (33, 121, 32, 121), (67, 108, 66, 111), (117, 99, 119, 101), (159, 101, 160, 101),
      (0, 173, 0, 171), (0, 202, 0, 206), (35, 201, 30, 199), (43, 230, 43, 229),
      (0, 257, 0, 258), (0, 278, 0, 282), (31, 266, 30, 265), (45, 260, 44, 258),
      (54, 254, 54, 250), (49, 270, 47, 269), (10, 290, 8, 286), (21, 310, 18, 307),
      (0, 311, 0, 311), (0, 323, 0, 324), (43, 322, 44, 322), (81, 324, 79, 325),
      (0, 347, 0, 347), (38, 344, 37, 343), (0, 361, 0, 362), (60, 360, 61, 359),
      (25, 397, 23, 395), (74, 391, 75, 392), (144, 358, 146, 362), (123, 276, 124, 275),
      (152, 199, 158, 200), (16, 105, 16, 109), (48, 160, 42, 160)])
    marks = []
    for side in [-1., 1.]:
        for x, y, u, v in pairs:
            if side < 0 and x == 0:
                continue
            marks.append((235+x*side, y, 235+side*u, v))
    if s.form == 0:
        marks.extend([(107, 92, 107, 95), (149, 104, 151, 102), (199, 127, 190, 124), (70, 113, 69, 109),
        (280, 120, 276, 123), (320, 91, 323, 93), (363, 64, 360, 68), (401, 88, 400, 92)])
    return marks


def skin_uv(s):
    x, y, z = s.p.T
    u, v = projected(s)
    canvas = np.column_stack([u, v])
    marks = landmarks(s)
    for a in (-80, 58, 147, 235, 331, 431, 526):
        for b in [-76, 17, 465, 552]:
            marks.append((a, b, a, b))
    anchors = np.array(marks)
    predict = RBFInterpolator(anchors[:, :2], anchors[:, 2:]-anchors[:, :2], kernel='thin_plate_spline', smoothing=68.)
    uv = canvas+predict(canvas)
    u, v = uv.T
    X, Y, ipd = GUIDES[s.form]
    w = ipd*2.54
    st = np.column_stack(((X+(u/470-.5)*w)/1254, 1.-(Y+(v/470-.75/2.54)*w)/1254, np.zeros(len(x))))
    # Fitted forehead and chin gates. On the turned face, take the
    # reflected colour over to the unseen temple with a broad feather.
    region = s.attrs['face']*gate(x, -65, -50)*gate(x, 65, 50)*gate(y, 18, 3)
    if s.form == 9:
        contour = interp(v, [0, 50, 120, 165, 200, 252, 345, 399, 460], [102, 99, 85, 81, 77, 73, 121, 149, 179])
        right = interp(v, [0, 36, 67, 90, 142, 192, 270, 343, 395, 454], [299, 339, 367, 394, 431, 448, 448, 422, 381, 269])
        region *= gate(u, contour+4, contour+27)*gate(u, right-3, right-37)
        region *= gate(x, -41, -25)*gate(v, 471, 433)*gate(v, -6, 23)
        region *= gate(u, 496, 463)
    else:
        top = s.of(23, 59, None, 93)
        if s.form == 0:
            top = 23+44*g(u, 225, 24)-18*g(u, 152, 38)-22*g(u, 289, 39)
        region *= gate(v, top+3, top+29)*gate(v, s.of(272, 424, 0, 432), s.of(255, 393, 0, 410))
        region *= gate(abs(u-235), s.of(159, 183, 0, 179), s.of(126, 153, 0, 151))
    # Eye opening and deep cavities have their own materials.
    region *= 1.-.92*sat(s.attrs['eye']*1.15)
    region *= 1.-.94*sat(s.attrs['inside']*2.45)
    region *= 1.-.61*sat(s.attrs['cavity'])
    if s.form == 1:
        # Both war-paint colours are applied independently over the skin.
        d = -z
        region *= 1.-gate(d, 7, 14)*gate(d, 36, 27)
        region *= 1.-gate(abs(x), 24, 30)*gate(d, 17, 30)*gate(d, 61, 51)
    if s.form == 1:
        # Forehead stops below the hide and cheek ochre.
        region *= gate(v, 70., 102.)
    if s.form == 9:
        # Do not reuse the far-side pigment across the nose profile.
        region *= 1.-gate(-x, -4., 21.)*gate(-z, 11., 31.)*gate(-z, 54, 40.)
        region *= 1.-gate(-x, 1., 19.)*gate(-z, 42., 53.)*gate(-z, 83, 71.)
        region *= 1.-gate(-x, -17., 4.)*gate(z, 19., 32.)
        region *= 1.-.62*gate(abs(z+s.seam*-1), 17, 7)
    # Neutralize the harshest streaks at the transition between surfaces.
    region *= 1.-.57*sat(s.attrs['lips'])
    from .nasal import pigment_region
    region = pigment_region(s, region)
    if s.form == 9:
        from .smile import pigment as lips
        return lips(s, st, region)
    return st, region


def uv_map(ob, name, coords):
    a = ob.data.attributes.new(name, 'FLOAT_VECTOR', 'POINT')
    a.data.foreach_set('vector', np.asarray(coords, np.float32).ravel())


def pigment(s, ob, m, dye, strength):
    # Material only. The painting stays intact and is not converted, baked
    # or composited over any frame. Shading and true occlusion stay in 3D.
    from faces import vertices_to_scalars
    if s.fit:
        from .palette import canvas_uv
        st, mask = canvas_uv(s)
    else:
        st, mask = skin_uv(s)
    uv_map(ob, 'Likeness UV', st)
    vertices_to_scalars(ob, 'Studio glaze', mask*strength)
    field = shader_node(m, 'Attribute', attribute_name='Studio glaze').outputs['Fac']
    vector = shader_node(m, 'Attribute', attribute_name='Likeness UV').outputs['Vector']
    painting = bpy.data.images.load(
        str(PAINTINGS/('wizard-'+s.name.lower().replace(' ', '-').replace("'", "")+'.png')),
        check_existing=True)
    tex = shader_node(m, 'TexImage', image=painting, extension='EXTEND', interpolation='Cubic')
    paint(m, tex.inputs[0], vector)
    light = tex.outputs['Color']
    chroma = shader_node(m, 'HueSaturation')
    chroma.inputs['Saturation'].default_value = 1.01
    chroma.inputs['Value'].default_value = s.of(1.01, 1.05, .976, .939)
    paint(m, chroma.inputs['Color'], light)
    # Compress low-frequency lighting in texture space. Use the actual
    # local pigment and let the mesh reflect the moving study lights.
    def vec(kind, a, b):
        n = shader_node(m, 'VectorMath', operation=kind)
        paint(m, n.inputs[0], a)
        paint(m, n.inputs[1], b)
        return n.outputs[0]
    avg = None
    for k in range(8):
        q = 2*np.pi*k/8
        reach = .0053 if k%2 else .0124
        pos = vec('ADD', vector, (reach*np.cos(q), reach*np.sin(q), 0.))
        node = shader_node(m, 'TexImage', image=painting, extension='EXTEND', interpolation='Linear')
        paint(m, node.inputs[0], pos)
        sample = node.outputs['Color']
        avg = vec('ADD', sample, avg) if avg is not None else sample
    soft = vec('MULTIPLY', avg, (.125,)*3)
    smoothed = vec('MAXIMUM', soft, (.086, .041, .028))
    contrast = vec('DIVIDE', vec('ADD', light, (.167, .092, .061)), vec('ADD', smoothed, (.167, .092, .061)))
    muted = mix(m, dye, chroma.outputs[0], s.of(.68, .71, .58, .71))
    detail = vec('MULTIPLY', muted, contrast)
    adjusted = mix(m, muted, detail, .711)
    diffuse = mix(m, dye, adjusted, field)
    return diffuse
