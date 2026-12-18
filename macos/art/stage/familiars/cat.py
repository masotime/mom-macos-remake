"""Black cat with a velvet ruff, blinking eyes and a curled articulated tail."""

from math import cos, pi, sin, tau

import numpy as np
from bones import fibers, gesture, jewelry, sculpt, sweep
from craft import (
    bsdf,
    cord,
    ellipsoid,
    grid,
    link,
    paint,
    shader_node,
    strands,
    surface,
)

TILT, CENTER = 10.0, 0.035


def coat(obj, mat, length, count, seed, face=False):
    """Plant guard hairs over the joined skin, combing around the face."""
    obj.data.calc_loop_triangles()
    tris = obj.data.loop_triangles
    points = np.array([v.co for v in obj.data.vertices])
    normals = np.array([v.normal for v in obj.data.vertices])
    rng = np.random.default_rng(seed)
    areas = np.array([f.area for f in tris], dtype=float)
    which = rng.choice(len(tris), count, p=areas / areas.sum())
    vertices = np.array([tuple(f.vertices) for f in tris])[which]
    w = rng.dirichlet([1.0, 1.0, 1.0], size=count)[:, :, None]
    p = (points[vertices] * w).sum(1)
    n = (normals[vertices] * w).sum(1)
    hair = length * rng.uniform(0.54, 1.18, (count, 1))
    if face:
        hair *= np.clip((p[:, 1:2] + 0.36) * 4.5, 0.16, 1.0)
        # Sweep the fur out from the muzzle and down behind the jaw.
        comb = np.column_stack((1.25 * p[:, 0], np.ones(count), p[:, 2] * 3.0 - 0.27))
    else:
        hair *= np.clip(p[:, 2:3] * 1.42, 0.18, 1.0)
        comb = np.column_stack((n[:, 0] * 0.1, np.full(count, 0.41), np.full(count, -1.0)))
    comb -= n * np.sum(comb * n, axis=1)[:, None]
    comb += 0.27 * n + rng.normal(0, 0.132, (count, 3))
    drift = hair * comb / np.linalg.norm(comb, axis=1)[:, None]
    u = np.linspace(0.0, 1.0, 5)[None, :, None]
    guides = p[:, None] + u * drift[:, None] + (hair[:, None] * u * (1.0 - u) * 0.89 - 0.002) * n[:, None]
    thickness = 0.0026 * rng.uniform(0.66, 1.16, (count, 1)) * (1.0 - 0.99 * u[:, :, 0] ** 2.1)
    fibers("Guard hairs", guides, thickness, mat, obj)


def ears(head, velvet, pink, j):
    pivots = []
    for s in (-1, 1):
        pivot = link("Pinna", pos=(s * 0.185, 0.007, 0.135), parent=head)
        pivots.append(pivot)

        def point(h, u, depth, s=s):
            w = 0.154 * (1 - h) ** 0.83
            return (
                s * (0.112 * h + w * u),
                0.015 + h * 0.087 - 0.125 * u * u * (1.0 - h) + depth,
                0.345 * h + 0.015 * u,
            )

        inside = [
            point(h, u, -0.029) for h in np.linspace(0.17, 0.87, 16) for u in np.linspace(-0.85, 0.85, 13)
        ]
        outside = [point(h, u, 0.035) for h in np.linspace(0, 1, 16) for u in np.linspace(-1, 1, 13)]
        grid("Concha", inside, 13, pink, pivot, reverse=s < 0)
        grid("Pinna", outside, 13, velvet, pivot, reverse=s < 0)
        for edge in (-1, 1):
            cord(
                "Rim",
                [(*point(h, edge, -0.014), 1.05 - h * 0.78) for h in np.linspace(0, 1, 25)],
                0.047,
                velvet,
                pivot,
            )
        paths = []
        for i in range(32):
            h = 0.12 + i * 0.019
            sign = (-1) ** i
            paths.append(
                [
                    (*point(h, sign * 0.94, -0.03), 1.0),
                    (*point(h + 0.052, sign * 0.67, -0.055), 0.65),
                    (*point(h + 0.09, sign * 0.19, -0.042), 0.01),
                ]
            )
        strands("Ear fluffs", paths, 0.004, velvet, pivot)
    return pivots


def eyes(head, j, velvet):
    iris = surface("Peridot", (0.11, 0.39, 0.012), 0.25, 0.22, glow=0.12)
    gold = surface("Olive", (0.092, 0.276, 0.008), 0.24, 0.2, glow=0.07)
    line = surface("Kohl", (0.002, 0.001, 0.002), 0.56)
    glint = surface("Catchlight", (0.91, 0.99, 0.89), 0.10, glow=0.64)
    eyes = []
    for s in (-1, 1):
        pivot = link(
            "Eye socket", pos=(s * 0.158, -0.286, 0.029), parent=head, rot=(0, -s * 0.18, s * 0.41)
        )
        pivot.scale = (0.81, 0.88, 0.75)
        ellipsoid("Orbit", (0, 0, 0), (0.111, 0.042, 0.076), line, pivot)
        globe = link("Inner lids", pos=(0, -0.026, 0), parent=pivot)
        ellipsoid("Iris", (0, 0, 0), (0.095, 0.039, 0.061), iris, globe)
        ellipsoid("Limbus", (0, -0.012, 0), (0.054, 0.033, 0.054), gold, globe)
        pupil = link("Gaze", pos=(0, -0.042, 0), parent=globe)
        ellipsoid("Pupil", (0, 0, 0), (0.044, 0.014, 0.062), line, pupil)
        ellipsoid("Glint", (-0.013, -0.013, 0.024), (0.012, 0.005, 0.012), glint, pupil, 16)
        ellipsoid("Glint", (0.02, -0.01, 0.009), (0.006, 0.004, 0.005), j.light, pupil, 12)
        for c in (-1, 1):
            cord(
                "Lid",
                [
                    (-0.112, 0, 0.006, 0.42),
                    (-0.063, -0.045, 0.071 * c, 1.0),
                    (0, -0.05, 0.079 * c, 1.0),
                    (0.061, -0.042, 0.073 * c, 0.91),
                    (0.119, 0.001, 0.012, 0.25),
                ],
                0.015,
                velvet,
                pivot,
            )
        eyes.append((pivot, globe, pupil))
    return eyes


def tail(root, velvet, hairmat):
    # Direction angles along the tail, integrated at constant segment
    # lengths. The pelvis and paws are independent of the active tip.
    u = np.linspace(0.0, 1.0, 61)
    yaw = np.interp(
        u, [0.0, 0.10, 0.21, 0.42, 0.59, 0.765, 0.89, 1.0], [0.58, 1.68, 2.94, 3.29, 3.27, 3.56, 5.28, 6.37]
    )
    radius = (0.101 + 0.015 * np.sin(pi * u)) * (1.0 - u**32) ** 0.5
    radius[-1] = 0.003

    def path(t):
        flick = gesture(t, 0.61, 1.18, 1.72, 2.64) + gesture(t, 3.52, 4.83, 5.16, 6.64)
        blend = np.clip((u - 0.54) / 0.46, 0, 1)
        a = yaw + blend * (0.32 * sin(2.13 * t) - flick * 0.64)
        z = (
            -0.57 * np.exp(-u * 9.8)
            + (0.74 + 0.22 * sin(2 * t) + flick * 0.37)
            * np.sin(np.clip((u - 0.716) * 3.52, 0, 1) * pi) ** 2
        )
        step = np.stack((np.sin(a) * np.cos(z), np.cos(a) * np.cos(z), np.sin(z)), axis=1) * 0.043
        return np.cumsum(step, axis=0) + (0.128, 0.715, 0.279)

    move = sweep("Tail", path(0), radius, velvet, root, n=28, start=(0, 0, 1))
    # Groom follows the moving centreline. Fan the ends of the fur out
    # around the bend without rotating the roots around the tail.
    rng = np.random.default_rng(19)
    x = rng.uniform(0, len(u) - 1.2, 11500)
    k = x.astype(int)
    f = (x - k)[:, None]
    a = rng.uniform(0, tau, len(k))[:, None]
    length = rng.uniform(0.027, 0.088, len(k))[:, None]
    size = radius[k, None] * (1.0 - f) + radius[k + 1, None] * f
    up = np.zeros((len(k), 3))
    up[:, 2] = 1
    r = np.linspace(0, 1, 4)[None, :, None]

    def groom(line):
        axis = (line[k + 1] - line[k]) / 0.043
        side = np.cross(axis, up)
        side /= np.linalg.norm(side, axis=1, keepdims=True)
        n = np.cos(a) * side + np.sin(a) * np.cross(side, axis)
        p = (1 - f) * line[k] + f * line[k + 1] + n * (size - 0.004)
        hair = p[:, None] + r * length[:, None] * (axis[:, None] + (0.6 - 0.26 * r) * n[:, None])
        hair[:, :, 2] = np.maximum(0.003, hair[:, :, 2])
        return hair

    weights = rng.uniform(0.0018, 0.0037, (len(k), 1)) * (1 - 0.99 * r[:, :, 0] ** 2)
    brush = fibers("Tail hairs", groom(path(0)), weights, hairmat, root)

    def pose(t):
        line = path(t)
        move(line)
        brush.data.position_data.foreach_set("vector", groom(line).astype("f").ravel())
        brush.data.update_tag()

    return pose


def build():
    j = jewelry()
    root = link("Cat", rot=(0, 0, -1.126))
    velvet = surface("Midnight", (0.006, 0.004, 0.012), 0.65, grain=23, depth=0.0016, sheen=0.09)
    bsdf(velvet, "Specular IOR Level", 0.24)
    hair = surface("Violet guard hairs", (0.013, 0.009, 0.025))
    silk = shader_node(hair, "BsdfHairPrincipled")
    silk.inputs["Color"].default_value = (0.005, 0.003, 0.011, 1.0)
    silk.inputs["Roughness"].default_value = 0.46
    silk.inputs["Radial Roughness"].default_value = 0.49
    paint(hair, hair.node_tree.nodes["Material Output"].inputs["Surface"], silk.outputs[0])
    pink = surface("Ear lining", (0.135, 0.029, 0.062), 0.63, grain=13, depth=0.001)
    hide = [
        ((0, 0.264, 0.591), (0.406, 0.503, 0.53)),
        ((0, -0.084, 1.016), (0.311, 0.348, 0.61), (0.382, 0, 0)),
        ((0, -0.256, 1.364), (0.236, 0.248, 0.346), (0.365, 0, 0)),
    ]
    for s in (-1, 1):
        hide += [
            ((s * 0.234, 0.314, 0.49), (0.24, 0.396, 0.406), (-0.413, 0, 0.14 * s)),
            ((s * 0.28, 0.318, 0.173), (0.159, 0.381, 0.178)),
            ((s * 0.173, -0.232, 0.908), (0.146, 0.204, 0.384), (0.214, 0, 0)),
            ((s * 0.168, -0.316, 0.491), (0.091, 0.098, 0.45), (0.107, 0, 0)),
            ((s * 0.169, -0.395, 0.093), (0.113, 0.164, 0.097)),
        ]
        for k in (-1, 0, 1):
            hide.append(((s * 0.164 + k * 0.062, -0.512, 0.06), (0.052, 0.083, 0.06)))
    body = sculpt("Cat body", hide, velvet, root, voxel=0.013)
    coat(body, hair, 0.052, 31000, 686)
    collar = link("Violet collar", pos=(0, -0.272, 1.399), rot=(0.32, 0, 0), parent=root)
    strap = surface("Purple leather", (0.075, 0.008, 0.19), 0.43, 0.17, grain=13, depth=0.0005)

    def neck(a, r, h):
        return (r * sin(a), -r * 1.07 * cos(a), h)

    grid(
        "Band",
        [neck(a, 0.261, h) for h in (-0.052, 0.052) for a in np.arange(64) * tau / 64],
        64,
        strap,
        collar,
        closed=True,
    )
    for h in (-0.05, 0.05):
        cord("Gold piping", [neck(a, 0.263, h) for a in np.linspace(0, tau, 65)], 0.011, j.gold, collar)
    for a in np.arange(14) * tau / 14:
        ellipsoid("Rivet", neck(a, 0.264, 0), (0.015,) * 3, j.gold, collar, 12)
    # The bell hangs vertically, independent of the head joint.
    ring = link("Bell", pos=(0.086, -0.557, 1.313), parent=root)
    cord(
        "Loop", [(0.036 * cos(a), 0, 0.045 * sin(a)) for a in np.linspace(0, tau, 25)], 0.009, j.gold, ring
    )
    ellipsoid("Bell", (0, -0.014, -0.1), (0.068, 0.065, 0.069), j.gold, ring)
    cord(
        "Band",
        [(0.081 * cos(a), 0.078 * sin(a) - 0.014, -0.11) for a in np.linspace(0, tau, 27)],
        0.006,
        j.dark,
        ring,
    )
    ellipsoid("Opening", (0.048, -0.065, -0.138), (0.013, 0.012, 0.015), j.obsidian, ring)
    head = link("Atlas joint", pos=(0, -0.348, 1.715), parent=root)
    shape = [
        ((0, 0, 0), (0.347, 0.329, 0.306)),
        ((0, -0.227, -0.019), (0.236, 0.144, 0.183)),
        ((0, -0.197, -0.154), (0.169, 0.184, 0.109)),
        ((0, -0.292, -0.043), (0.088, 0.124, 0.125)),
    ]
    for s in (-1, 1):
        shape += [
            ((s * 0.198, -0.105, -0.044), (0.149, 0.188, 0.159)),
            ((s * 0.076, -0.323, -0.114), (0.095, 0.095, 0.078)),
            ((s * 0.144, -0.216, 0.091), (0.161, 0.10, 0.091), (0, -s * 0.174, 0)),
        ]
    face = sculpt("Skull", shape, velvet, head, 0.0085, 8)
    coat(face, hair, 0.037, 17200, 991, True)
    pivots = ears(head, velvet, pink, j)
    gaze = eyes(head, j, velvet)
    leather = surface("Nose", (0.098, 0.025, 0.033), 0.38)
    ellipsoid("Nose", (0, -0.417, -0.075), (0.061, 0.034, 0.034), leather, head)
    wire = surface("Silvery tips", (0.44, 0.37, 0.35), 0.61)
    for s in (-1, 1):
        ellipsoid("Nostril", (s * 0.034, -0.444, -0.071), (0.013, 0.008, 0.009), j.obsidian, head)
        cord(
            "Mouth",
            [
                (0, -0.411, -0.109),
                (0, -0.407, -0.172),
                (s * 0.061, -0.393, -0.193),
                (s * 0.107, -0.371, -0.174),
            ],
            0.006,
            j.obsidian,
            head,
        )
        for i in range(5):
            cord(
                "Whisker",
                [
                    (s * 0.094, -0.379, -0.11 - i * 0.005, 1),
                    (s * 0.26, -0.46, -0.066 - i * 0.019, 0.85),
                    (s * (0.56 - i * 0.016), -0.447 + i * 0.036, -0.083 - 0.039 * i, 0.04),
                ],
                0.0018,
                wire,
                head,
            )
    wag = tail(root, velvet, hair)

    def pose(t):
        watch = gesture(t, 0.84, 1.4, 2.61, 3.46)
        look = gesture(t, 3.38, 3.91, 4.35, 4.72)
        lift = gesture(t, 4.65, 5.58, 6.28, 6.82)
        alert = gesture(t, 1.72, 1.84, 1.945, 2.132) + gesture(t, 4.18, 4.29, 4.36, 4.55)
        head.rotation_euler = (
            -0.265 - 0.12 * watch + 0.14 * look - 0.214 * lift,
            0.063 * sin(t * 2) + 0.08 * watch,
            0.247 - 0.202 * watch + 0.308 * look - 0.098 * lift,
        )
        ring.rotation_euler = (0.079 * sin(7.0 * t) * look, 0.043 * sin(3.1 * t), 0.0)
        blink = 0.96 * sum(gesture(t, k, k + 0.065, k + 0.11, k + 0.197) for k in (0.54, 2.93, 4.65, 6.37))
        for i, (eye, globe, pupil) in enumerate(gaze):
            eye.scale.z = 0.75 * (1.0 - blink * 0.87)
            globe.scale.z = 1.0 - blink
            pupil.location.x = -0.011 + 0.013 * look
            pivots[i].rotation_euler.y = (2 * i - 1) * (0.058 + 0.25 * alert * (0.45 + 0.55 * i))
            pivots[i].rotation_euler.z = (2 * i - 1) * (0.21 + 0.18 * watch - 0.14 * look + 0.37 * alert)
        wag(t)

    return pose
