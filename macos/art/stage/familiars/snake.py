"""Coiled emerald serpent, with scales attached to the bending spine."""

from math import cos, pi, sin, tau

import numpy as np
from bones import gesture, jewelry, sweep
from craft import cord, ellipsoid, grid, link, mesh, surface
from mathutils import Matrix

TILT, CENTER = 16.0, 0.02


def coils(root, j):
    # The last point of the fixed helix is the root of the neck. Walk up
    # the spine in constant lengths so the scales never slide or stretch.
    v = np.linspace(0, 1, 186)
    a = pi / 2 + (v - 1) * 2.10 * tau
    r = 1.024 - v * (0.50 + 0.074 * np.sin(a) + 0.28 * np.cos(a + 0.7))
    radius = 0.182 * (1 - (1 - v) ** 14)
    radius[0] = 0.002
    floor = np.stack((r * np.cos(a), (0.91 * r + 0.085) * np.sin(a), radius + 0.008), axis=-1)
    # Let each upper bend come to rest on the nearest earlier loop.
    for i in range(20, len(v)):
        dist = np.linalg.norm(floor[: i - 18, :2] - floor[i, :2], axis=1)
        rest = np.clip((radius[: i - 18] + radius[i]) ** 2 - dist**2, 0, None)
        floor[i, 2] = max(floor[i, 2], np.max(np.where(rest > 0, floor[: i - 18, 2] + np.sqrt(rest), 0)))
    for _ in range(6):
        floor[1:-1, 2] = 0.25 * floor[:-2, 2] + 0.5 * floor[1:-1, 2] + 0.25 * floor[2:, 2]
    floor[-8:, 2] += 0.095 * np.linspace(0, 1, 8) ** 2
    s = np.linspace(0, 1, 36)
    widths = np.r_[radius, 0.189 - 0.059 * s + 0.014 * np.sin(2 * pi * s)]
    at = len(floor)

    def spine(t):
        # A watchful turn towards the book, a glance at the wizard,
        # then the chin lifts with the final chord.
        listen = gesture(t, 0.66, 1.62, 2.51, 3.43)
        rise = gesture(t, 3.73, 5.04, 6.04, 6.71)
        look = 0.14 * sin(2.1 * t) + 0.49 * listen - 0.25 * rise
        delta = np.stack(
            (
                -0.88 * np.exp(-s * 14)
                + 0.56 * np.sin(1.9 * pi * s)
                + (0.17 * sin(2.52 * t) - 0.29 * listen + 0.11 * rise) * np.sin(pi * s),
                -0.24 + 0.61 * np.cos(3 * pi * s) - s**6 - 0.21 * listen * s + 0.24 * rise * s,
                0.24 + 0.76 * (1 - np.exp(-s * 20)) - 0.84 * s**5 + 0.066 * rise,
            ),
            axis=-1,
        )
        delta *= (0.051 / np.linalg.norm(delta, axis=1))[:, None]
        neck = floor[-1] + np.cumsum(delta, axis=0)
        return np.concatenate((floor, neck)), look, rise

    # Transport the orientation along the spine, easing the turn from the
    # last coil until the throat plates face forwards.
    def frame(line):
        tangents = np.gradient(line, axis=0)
        tangents /= np.linalg.norm(tangents, axis=1, keepdims=True)
        lateral = np.zeros_like(tangents)
        side = np.cross([0.0, 0.0, 1.0], tangents[at - 1])
        for i in range(at - 1, len(line)):
            d = tangents[i]
            side = side - d * np.dot(side, d)
            lateral[i] = side = side / np.linalg.norm(side)
        for i in range(at - 1):
            d = tangents[i]
            lateral[i] = np.cross([0.0, 0.0, 1.0], d)
        lateral /= np.linalg.norm(lateral, axis=1, keepdims=True)
        normal = np.cross(tangents, lateral)
        k = at + 7
        roll = np.arctan2(-normal[k, 0], -lateral[k, 0])
        angle = np.clip((np.arange(len(line)) - at + 1) / 8.0, 0.0, 1.0)[:, None] * roll
        lateral = lateral * np.cos(angle) + normal * np.sin(angle)
        normal = np.cross(tangents, lateral)
        return lateral, normal

    shade = surface("Emerald seams", (0.003, 0.048, 0.021), 0.38, 0.18)
    scale = surface("King scales", (0.006, 0.095, 0.037), 0.31, 0.39, grain=11, depth=0.0008, bruise=0.83)
    pale = surface("Throat", (0.51, 0.316, 0.059), 0.36, 0.24, grain=16, depth=0.0005)
    facets = []

    def tessellate(name, rings, count, stations, color, half=pi):
        # Each shield has a slightly raised keel, a rounded base and a
        # tapered tip pointing down the body. The ventral plates are wide.
        ix, ia = np.mgrid[: len(rings), :count]
        x = rings[ix].ravel()
        step = 2 * half / count
        angle = step * (ia.ravel() + 0.5 + 0.5 * (ix.ravel() % 2) * (half == pi)) - half
        base = np.arange(len(x)) * 8
        pt = np.asarray(stations)
        k = np.clip(x[:, None] + pt[:, 0], 0, len(widths) - 1)
        az = angle[:, None] + step * pt[:, 1]
        nx = np.cos(az)
        ny = np.sin(az)
        start = np.floor(k).astype(int)
        end = np.minimum(start + 1, len(widths) - 1)
        f = (k - start)[:, :, None]

        def sample(array):
            return (1 - f) * array[start] + f * array[end]

        rad = sample(widths[:, None]) * (1.0 + pt[None, :, 2, None])

        # Local azimuth zero points towards the forward (ventral) normal.
        def morph(line, side, normal):
            return (
                sample(line) + rad * (sample(side) * ny[:, :, None] + sample(normal) * nx[:, :, None])
            ).reshape(-1, 3)

        faces = np.array([[q + 7, q + (i + 1) % 7, q + i] for q in base for i in range(7)])
        line = spine(0)[0]
        obj = mesh(name, morph(line, *frame(line)).tolist(), faces.tolist(), color, root)
        if color == scale:
            obj.data.materials.append(surface("Moss", (0.133, 0.143, 0.014), 0.26, 0.49, grain=6))
            obj.data.polygons.foreach_set(
                "material_index", np.repeat(((ix.ravel() + ia.ravel()) % 9 == 3).astype("i"), 7)
            )
        facets.append((obj, morph))

    tessellate(
        "Overlapping scales",
        np.r_[np.arange(3, at, 1.38), np.arange(at + 1, len(widths), 1.15)],
        16,
        [
            (-0.94, 0, -0.02),
            (-0.41, 0.51, 0.035),
            (0.35, 0.55, 0.049),
            (0.77, 0.24, 0.02),
            (0.77, -0.26, 0.02),
            (0.35, -0.55, 0.049),
            (-0.41, -0.51, 0.035),
            (0.06, 0, 0.107),
        ],
        scale,
    )
    tessellate(
        "Scutes",
        np.arange(at + 4, len(widths), 1.30),
        3,
        [
            (-0.89, 0, 0.079),
            (-0.66, 0.58, 0.10),
            (0.43, 0.60, 0.12),
            (0.66, 0.25, 0.12),
            (0.66, -0.25, 0.12),
            (0.43, -0.6, 0.12),
            (-0.66, -0.58, 0.10),
            (-0.06, 0, 0.167),
        ],
        pale,
        0.88,
    )
    rings = np.linspace(0, tau, 32, endpoint=False)

    def skin(line, side, normal):
        return (
            line[:, None]
            + widths[:, None, None]
            * (
                side[:, None] * np.cos(rings)[None, :, None]
                + normal[:, None] * np.sin(rings)[None, :, None]
            )
        ).reshape(-1, 3)

    line = spine(0)[0]
    body = grid("Spine", skin(line, *frame(line)).tolist(), len(rings), shade, root, closed=True)
    facets.append((body, skin))
    collar = link("Cuff", parent=root)
    collar.rotation_mode = "QUATERNION"
    for z in (-0.062, 0.062):
        cord(
            "Necklet",
            [(0.201 * cos(a), 0.201 * sin(a), z) for a in np.linspace(0, tau, 45)],
            0.019,
            j.gold,
            collar,
        )
    for i in range(12):
        a = i * tau / 12
        ellipsoid("Stud", (0.199 * cos(a), 0.199 * sin(a), 0), (0.034,) * 3, j.gold, collar, 12)
    ellipsoid("Pendant", (-0.116, 0.166, 0), (0.068, 0.055, 0.1), j.gold, collar)
    ellipsoid(
        "Emerald",
        (-0.136, 0.196, 0),
        (0.045, 0.04, 0.067),
        surface("Emerald", (0.012, 0.391, 0.137), 0.19, 0.48, glow=0.16),
        collar,
    )

    def update(t):
        line, look, rise = spine(t)
        lateral, normal = frame(line)
        for ob, morph in facets:
            ob.data.vertices.foreach_set("co", morph(line, lateral, normal).astype("f").ravel())
            ob.data.update()
        k = at + 14
        collar.location = line[k]
        collar.rotation_quaternion = (
            Matrix((lateral[k], normal[k], np.cross(lateral[k], normal[k]))).transposed().to_quaternion()
        )
        return line[-1], look, rise

    return update


def build():
    root = link("Emerald asp", rot=(0, 0, -0.93))
    root.scale = (0.96, 0.96, 0.92)
    j = jewelry()
    body = coils(root, j)
    jade = surface("Jade", (0.007, 0.10, 0.037), 0.29, 0.28, grain=13, depth=0.0017)
    belly = surface("Lemon", (0.52, 0.36, 0.092), 0.37, 0.18, grain=15, depth=0.001)
    amber = surface("Amber", (1.0, 0.52, 0.038), 0.16, 0.32, glow=0.26)
    tongue = surface("Fork", (0.47, 0.037, 0.063), 0.34)
    head = link("Crown", parent=root)
    ellipsoid("Jaw", (0, -0.127, -0.05), (0.208, 0.326, 0.088), belly, head, 44)
    crown = [
        [0, 0.148, 0.01],
        [0, 0.08, 0.026],
        [0, 0, 0.031],
        [0, -0.11, 0.042],
        [0, -0.23, 0.033],
        [0, -0.318, 0.022],
        [0, -0.4, 0.014],
        [0, -0.446, 0.002],
        [0, -0.457, -0.021],
    ]
    sweep(
        "Head",
        crown,
        [
            (0.032, 0.081),
            (0.188, 0.121),
            (0.241, 0.154),
            (0.249, 0.148),
            (0.205, 0.116),
            (0.151, 0.091),
            (0.119, 0.061),
            (0.088, 0.039),
            (0.014, 0.01),
        ],
        jade,
        head,
    )
    for s in (-1, 1):
        eye = link("Eye", pos=(s * 0.192, -0.222, 0.066), rot=(0.0, 0.0, s * 0.93), parent=head)
        eye.scale = (0.82, 0.89, 0.81)
        ellipsoid("Rim", (0, 0, 0), (0.077, 0.034, 0.073), j.obsidian, eye)
        ellipsoid("Amber eye", (0, -0.012, 0), (0.062, 0.036, 0.061), amber, eye)
        ellipsoid("Pupil", (0, -0.041, 0), (0.017, 0.013, 0.055), j.obsidian, eye)
        ellipsoid("Glint", (-0.024, -0.048, 0.025), (0.012,) * 3, j.light, eye, 16)
        ellipsoid("Nostril", (s * 0.082, -0.408, 0.054), (0.018, 0.02, 0.01), j.obsidian, head, 12)
        cord(
            "Lips",
            [
                (s * x, y, z)
                for x, y, z in [
                    (0.195, -0.013, -0.043),
                    (0.236, -0.12, -0.034),
                    (0.182, -0.218, -0.047),
                    (0.128, -0.37, -0.023),
                    (0.068, -0.442, -0.024),
                    (0, -0.45, -0.026),
                ]
            ],
            0.009,
            j.obsidian,
            head,
        )
        cord(
            "Orbital ridge",
            [
                (s * 0.227, -0.04, 0.10),
                (s * 0.22, -0.174, 0.145),
                (s * 0.145, -0.264, 0.123),
                (s * 0.107, -0.34, 0.086),
            ],
            0.025,
            jade,
            head,
        )
    tip = link("Tongue", pos=(0, -0.418, -0.064), parent=head)
    cord("Stem", [(0, 0, 0, 1), (0, -0.19, -0.025, 0.84), (0, -0.247, -0.076, 0.49)], 0.018, tongue, tip)
    for s in (-1, 1):
        cord(
            "Fork",
            [(0, -0.24, -0.07, 1), (s * 0.034, -0.297, -0.08, 0.74), (s * 0.079, -0.391, -0.118, 0.04)],
            0.012,
            tongue,
            tip,
        )

    def pose(t):
        head.location, look, rise = body(t)
        head.rotation_euler = (0.138 + 0.073 * sin(2.28 * t) - 0.35 * rise, 0.09 * sin(3.1 * t), look)
        dart = sum(gesture(t, s, s + 0.12, s + 0.30, s + 0.45) for s in (1.02, 2.61, 4.87, 5.57))
        length = 0.018 + dart * (0.78 + 0.22 * cos(35 * t))
        tip.scale = (length, length, length)
        tip.rotation_euler = (0.31 * sin(32 * t), 0.0, 0.12 * cos(35 * t))

    return pose
