"""The watcher. A quick look under the lectern, a wing settle and an answering tilt."""

from math import cos, sin, tau

import bpy
import numpy as np
from bones import gesture, jewelry, sculpt, sweep
from craft import bsdf, cord, ellipsoid, link, surface

TILT, CENTER = 10.0, 0.255


def feet(root, rose, claw):
    for s in (-1, 1):
        ankle = (s * 0.17, -0.02, 0.071)
        cord(
            "Shank",
            [(s * 0.133, 0.066, 0.54, 1.5), (s * 0.184, 0.088, 0.315, 1.1), (*ankle, 0.95)],
            0.038,
            rose,
            root,
        )
        ellipsoid("Ankle", ankle, (0.054, 0.055, 0.047), rose, root)
        for a, reach in [(-0.7, 0.24), (-0.11, 0.34), (0.62, 0.28), (3.0, 0.158)]:
            x = s * sin(a) * reach
            y = -cos(a) * reach
            toe = [
                (ankle[0] + x * t, ankle[1] + y * t, z, r)
                for t, z, r in [(0, 0.068, 1.0), (0.33, 0.04, 1.1), (0.73, 0.024, 0.78), (1, 0.026, 0.53)]
            ]
            cord("Toe", toe, 0.032, rose, root)
            end = np.array(toe[-1][:3])
            cord(
                "Nail",
                [
                    (*end, 0.87),
                    (*(end + [x * 0.12, y * 0.12, 0]), 0.59),
                    (*(end + [x * 0.22, y * 0.22, -0.023]), 0.03),
                ],
                0.018,
                claw,
                root,
            )


def feather(parent, pos, tip, width, mat, axis=(0, 0, 1)):
    p, q = np.asarray(pos), np.asarray(tip)
    t = np.linspace(0, 1, 24)
    arc = p[None, :] + (q - p) * t[:, None]
    out = np.cross(np.asarray(axis), q - p)
    arc += out[None, :] * 0.066 * np.sin(t[:, None] * tau / 2)
    profile = np.maximum(0.015, np.sin(t * tau / 2) ** 0.48) * (1.0 + t * 0.12)
    sweep("Vane", arc, np.array([profile * width, profile * 0.032]).T, mat, parent, n=12, start=axis)


def wing(body, s, colors):
    arm = link("Folded wing", pos=(s * 0.329, -0.33, 1.009), parent=body)
    ellipsoid(
        "Scapulars", (s * 0.033, 0.391, -0.11), (0.101, 0.531, 0.288), colors[0], arm, 42, (-0.411, 0, 0)
    )
    for k in range(7):
        t = k / 6
        feather(
            arm,
            (s * 0.084, 0.19, 0.003 - 0.183 * t),
            (-s * 0.19, 1.622 - 0.39 * t, -0.595 - 0.052 * t),
            0.126,
            colors[(k + 1) % 3],
        )
    for layer in reversed(range(3)):
        for k in range(5 - layer):
            t = k / (4 - layer)
            a = -0.067 + 0.251 * layer
            dy = 0.043 + 0.223 * layer
            x = 0.134 - 0.008 * layer
            z = 0.096 - 0.193 * t - 0.076 * layer
            feather(
                arm,
                (s * x, a + 0.081 * t, z),
                (
                    s * (x + 0.074 - 0.041 * layer - 0.163 * (t - 0.46) ** 2),
                    0.537 + dy - 0.169 * t,
                    z - dy * 0.49 - 0.104 * t,
                ),
                0.078 + 0.018 * layer,
                colors[(k + layer * 2) % len(colors)],
            )
    return arm


def build():
    # Keep the white highlights below the shoulder of the tone curve.
    bpy.context.scene.view_settings.exposure -= 1.01
    j = jewelry()
    down = surface("Down", (0.76, 0.722, 0.712), 0.76, grain=26, depth=0.00046, sheen=0.24)
    pearl = surface("Pearl", (0.454, 0.487, 0.56), 0.63, grain=30, depth=0.0004, sheen=0.6)
    cream = surface("Cream", (0.59, 0.554, 0.563), 0.66, grain=26, depth=0.00046, sheen=0.24)
    nape = surface("Dove white", (0.71, 0.687, 0.71), 0.67, 0.09, grain=32, depth=0.00065, sheen=0.24)
    bsdf(nape, "Thin Film Thickness", 390.0)
    rose = surface("Coral", (0.749, 0.184, 0.163), 0.42, grain=19, depth=0.002)
    beak = surface("Bill", (0.92, 0.39, 0.29), 0.39)
    root = link("Dove", rot=(0, 0, -1.08))
    feet(root, rose, beak)
    body = link("Breastbone", parent=root)
    sculpt(
        "Mantle",
        [
            ((0, 0.13, 0.907), (0.417, 0.783, 0.462), (-0.49, 0, 0)),
            ((0, -0.295, 1.044), (0.397, 0.414, 0.479), (-0.43, 0, 0)),
            ((0, -0.36, 1.258), (0.298, 0.312, 0.395), (-0.2, 0, 0)),
            *[((s * 0.141, 0.033, 0.536), (0.112, 0.158, 0.181), (0.28, 0, 0)) for s in (-1, 1)],
        ],
        down,
        body,
    )
    colors = [down, pearl, cream]
    tail = link("Fan", pos=(0, 0.393, 0.797), parent=body)
    for k in range(-5, 6):
        f = k / 5.0
        feather(
            tail,
            (f * 0.116, 0, 0.045),
            (f * 0.32, 1.301 - 0.223 * f * f, -0.61 + 0.098 * f * f),
            0.116,
            colors[abs(k) % 3],
            axis=(1, 0, 0),
        )
    wings = [wing(body, s, colors) for s in (-1, 1)]
    head = link("Poll", parent=body)
    neck = np.linspace(0.0, 1.0, 21)

    def line(tip):
        return np.stack(
            [neck * 0, -0.33 + (tip[1] + 0.33) * neck**1.74, 1.137 + (tip[2] - 1.137) * neck], axis=1
        )

    up = (0, -0.553, 1.79)
    adjust = sweep(
        "Throat",
        line(up),
        np.interp(neck, [0, 0.34, 0.62, 0.85, 1], [0.344, 0.286, 0.213, 0.183, 0.143]),
        nape,
        body,
    )
    cord(
        "Chain",
        [
            (0.288 * sin(a), -0.383 - 0.319 * cos(a), 1.34 - 0.132 * cos(a))
            for a in np.linspace(-3.14, 3.14, 45)
        ],
        0.015,
        j.gold,
        body,
    )
    ellipsoid("Pendant", (0, -0.711, 1.206), (0.072, 0.027, 0.087), j.gold, body)
    ellipsoid("Jewel", (0, -0.731, 1.212), (0.049, 0.032, 0.061), j.gem, body)
    ellipsoid("Crown", (0, -0.041, 0.062), (0.224, 0.267, 0.214), down, head, 54)
    ellipsoid("Jaw", (0, -0.179, 0.023), (0.153, 0.16, 0.118), down, head, 40)
    for side in [-1, 1]:
        cord(
            "Bill",
            [
                (side * 0.03, -0.206, 0.035, 1.0),
                (side * 0.016, -0.359, 0.056, 0.81),
                (0, -0.492, 0.043, 0.27),
                (0, -0.548, 0.009, 0.02),
            ],
            0.073,
            beak,
            head,
        )
        ellipsoid("Cere", (side * 0.039, -0.309, 0.105), (0.029, 0.084, 0.019), cream, head)
        ellipsoid("Nostril", (side * 0.066, -0.344, 0.109), (0.01, 0.024, 0.011), rose, head)
    cord(
        "Mandible",
        [(0, -0.211, 0.025, 1.0), (0, -0.357, -0.006, 0.62), (0, -0.529, 0.007, 0.014)],
        0.061,
        rose,
        head,
    )
    eyes = []
    for s in (-1, 1):
        eye = link("Eye", pos=(s * 0.187, -0.161, 0.091), parent=head, rot=(0, 0, -s * 0.53))
        eyes.append(eye)
        ellipsoid("Orbital rim", (0, 0, 0), (0.023, 0.052, 0.048), rose, eye, 28)
        ellipsoid("Pupil", (s * 0.011, -0.002, 0), (0.022, 0.045, 0.041), j.obsidian, eye, 36)
        ellipsoid("Reflection", (s * 0.029, -0.019, 0.014), (0.008, 0.011, 0.011), j.light, eye, 14)

    def pose(t):
        # Fast, separated fixations. The body follows the gaze more slowly.
        study = gesture(t, 0.56, 0.73, 1.35, 1.54)
        nod = gesture(t, 1.75, 2.05, 2.21, 2.5)
        lean = gesture(t, 3.85, 4.11, 4.57, 4.81)
        turn = gesture(t, 5.48, 5.65, 6.12, 6.34)
        shrug = gesture(t, 2.72, 2.89, 2.932, 3.22) + 0.48 * gesture(t, 3.15, 3.29, 3.31, 3.56)
        breath = sin(5.9 * t)
        tip = (
            0,
            -0.553 - 0.049 * study - 0.118 * nod - 0.16 * lean + 0.023 * turn,
            1.824 + 0.015 * breath - 0.107 * nod - 0.153 * lean - 0.025 * shrug + 0.065 * turn,
        )
        adjust(line(tip))
        head.location = tip
        head.rotation_euler = (
            -0.26 + 0.32 * study + 0.23 * nod + 0.48 * lean - 0.13 * turn + 0.018 * breath,
            -0.18 * study + 0.15 * turn,
            0.37 * study - 0.24 * nod + 0.53 * lean - 0.29 * turn,
        )
        body.rotation_euler.x = 0.006 * breath + 0.041 * lean + 0.026 * nod
        tail.rotation_euler.x = 0.019 * breath + 0.062 * shrug + 0.043 * lean
        tail.rotation_euler.z = 0.047 * nod - 0.083 * lean
        for s, arm in zip((-1, 1), wings):
            arm.rotation_euler = (0.199 * shrug, 0.007 * breath - s * 0.48 * shrug, -s * 0.225 * shrug)
        blink = max(gesture(t, x, x + 0.049, x + 0.072, x + 0.13) for x in [1.132, 2.931, 5.122, 6.58])
        for eye in eyes:
            eye.scale.z = 1 - 0.97 * blink

    return pose
