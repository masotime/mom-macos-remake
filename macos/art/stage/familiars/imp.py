"""Chaos familiar. A crouching imp with a barbed tail and ribbed, folding wings."""

from math import cos, sin, tau

import bpy
import numpy as np
from bones import gesture, jewelry, sculpt, sweep
from craft import bsdf, cord, ellipsoid, grid, link, subdiv, surface, thicken
from mathutils import Vector

TILT, CENTER = 9.5, 0.286


def paws(root, skin, horn, jewelry):
    body = [
        ((0, 0.208, 0.615), (0.324, 0.356, 0.309), (0.51, 0, 0)),
        ((0, 0.088, 0.86), (0.254, 0.286, 0.443), (0.574, 0, 0)),
        ((0, -0.19, 1.207), (0.344, 0.278, 0.321), (0.53, 0, 0)),
        ((0, -0.375, 1.389), (0.162, 0.174, 0.267), (0.64, 0, 0)),
    ]
    for s in (-1, 1):
        body.extend(
            [
                ((s * 0.334, 0.112, 0.541), (0.175, 0.348, 0.222), (-0.68, 0, 0)),
                ((s * 0.44, -0.055, 0.655), (0.131, 0.143, 0.138)),
                ((s * 0.455, 0.028, 0.444), (0.105, 0.127, 0.222), (0.61, 0, 0)),
                ((s * 0.479, 0.132, 0.241), (0.093, 0.111, 0.137), (0.26, 0, 0)),
                ((s * 0.296, -0.22, 1.22), (0.149, 0.162, 0.177)),
                ((s * 0.278, -0.231, 1.001), (0.112, 0.123, 0.252), (0.051, 0, s * 0.14)),
                ((s * 0.233, -0.403, 0.545), (0.087, 0.099, 0.389), (-0.521, s * 0.077, 0)),
                ((s * 0.214, -0.576, 0.239), (0.06, 0.069, 0.163), (-0.395, 0, 0)),
            ]
        )
        for x, y in ((0.218, -0.66), (0.491, 0.016)):
            body.append(((s * x, y, 0.111), (0.131, 0.137, 0.064)))
            angles = (-0.94, -0.312, 0.268, 0.85)
            for i, a in enumerate(angles):
                reach = (0.202, 0.271, 0.274, 0.218)[i]
                ux, uy = s * sin(a), -cos(a)
                dx, dy = s * x + ux * reach, y + uy * reach
                knuckle = s * x + ux * reach * 0.68, y + uy * reach * 0.68
                cord(
                    "Finger",
                    [(s * x, y, 0.103, 1.41), (*knuckle, 0.148, 1.1), (dx, dy, 0.061, 0.59)],
                    0.034,
                    skin,
                    root,
                )
                ellipsoid("Knuckle", (*knuckle, 0.105), (0.038, 0.039, 0.044), skin, root, 18)
                cord(
                    "Talon",
                    [
                        (dx - ux * 0.02, dy - uy * 0.02, 0.078, 0.92),
                        (dx + 0.069 * ux, dy + 0.069 * uy, 0.055, 0.65),
                        (dx + 0.067 * ux, dy + 0.067 * uy, 0.003, 0.02),
                    ],
                    0.029,
                    horn,
                    root,
                )
        for z in (1.006, 1.072):
            ellipsoid("Gold cuff", (s * 0.279, -0.23, z), (0.127, 0.141, 0.032), jewelry.gold, root, 40)
        for a in np.linspace(0, tau, 10, endpoint=False):
            ellipsoid(
                "Gold stud",
                (s * 0.281 + 0.119 * sin(a), -0.23 + 0.129 * cos(a), 1.039),
                (0.02, 0.02, 0.022),
                jewelry.gold,
                root,
                14,
            )
    return sculpt("Crouch", body, skin, root, 0.010, 11)


def make_tail(root, hide, tip):
    base = (0, 0.43, 0.634)
    points = np.array(
        [
            base,
            (0.047, 0.682, 0.417),
            (0.19, 0.79, 0.149),
            (0.4, 0.821, 0.051),
            (0.773, 0.866, 0.069),
            (0.932, 0.826, 0.192),
            (0.918, 0.689, 0.331),
            (0.791, 0.548, 0.427),
        ]
    )

    def trace(t):
        wave = sin(3.35 * t + 0.75)
        flick = gesture(t, 3.87, 4.21, 4.31, 4.69) + gesture(t, 1.03, 1.42, 1.49, 1.86)
        shape = points.copy()
        shape[5:] += (
            np.array([[-0.016, 0.024, 0.045], [-0.1, 0.086, 0.043], [-0.21, 0.119, -0.022]]) * flick
        )
        shape[5:, 1] += np.array([0.02, 0.046, 0.148]) * wave
        shape[5:, 2] += np.array([0.022, 0.042, 0.056]) * cos(3.35 * t)
        # Clamp each end of the spline to its attachment.
        for _ in range(3):
            mid = 0.75 * shape[:-1] + 0.25 * shape[1:]
            late = 0.25 * shape[:-1] + 0.75 * shape[1:]
            shape = np.vstack([shape[0], np.stack([mid, late], axis=1).reshape(-1, 3), shape[-1]])
        return shape

    line = trace(0)
    bend = sweep(
        "Lash",
        line,
        np.interp(np.linspace(0, 1, len(line)), [0, 0.31, 0.6, 1], [0.083, 0.048, 0.032, 0.019]),
        hide,
        root,
    )
    arrow = link("Barb", parent=root)
    for s in [-1, 1]:
        cord(
            "Hook",
            [
                (s * 0.078, 0, -0.032, 0.018),
                (s * 0.057, 0, 0.057, 0.722),
                (0, 0, 0.091, 0.6),
                (0, 0, 0.218, 0.025),
            ],
            0.058,
            tip,
            arrow,
        )

    def pose(t):
        line = trace(t)
        bend(line)
        arrow.location = line[-1]
        arrow.rotation_euler = Vector(line[-1] - line[-4]).to_track_quat("Z", "Y").to_euler()

    return pose


def wing(root, s, skin, film, horn):
    wing = link("Wing", pos=(s * 0.219, 0.045, 1.201), parent=root)
    wrist = np.array([s * 0.491, 0.309, 0.372])
    rays = np.array(
        [
            (s * 0.044, 0.303, -0.239),
            (s * 0.27, 0.63, -0.374),
            (s * 0.54, 0.937, -0.469),
            (s * 0.83, 1.114, -0.481),
        ]
    )
    cord("Wing arm", [(0, 0, 0, 1.28), (s * 0.225, 0.12, 0.128, 0.72), (*wrist, 0.81)], 0.057, skin, wing)
    ellipsoid("Hinge", wrist, (0.052, 0.061, 0.057), skin, wing)
    cord(
        "Thumb spur",
        [
            (*wrist, 0.95),
            (*(wrist + [s * 0.031, -0.013, 0.062]), 0.54),
            (*(wrist + [s * 0.06, -0.079, 0.092]), 0.013),
        ],
        0.038,
        horn,
        wing,
    )

    # The leading arm stays pinned. Each finger flexes from the wrist,
    # changing the span and billow of the membrane between adjacent digits.
    u = np.linspace(0, 1, 13)[None, :, None]
    v = np.linspace(0, 1, 21)[:, None, None]
    pocket = np.sin(u * tau / 2)
    length = v - 0.157 * pocket * v * v
    edge = [
        sweep("Digit", np.linspace(wrist, tip, 21), 0.028 * (1.08 - 0.91 * v.ravel()), skin, wing, n=10)
        for tip in rays
    ]

    def stretch(t):
        flap = gesture(t, 1.91, 2.24, 2.34, 2.99) + 0.706 * gesture(t, 3.841, 4.03, 4.173, 4.693)
        arc = 0.144 * flap - 0.048 * sin(4.1 * t)
        tilt = np.array([0.0, 0.48, 1.0, 1.35]) * arc
        y, z = (rays - wrist)[:, 1:].T
        tips = np.column_stack(
            (
                rays[:, 0],
                wrist[1] + np.cos(tilt) * y - np.sin(tilt) * z,
                wrist[2] + np.sin(tilt) * y + np.cos(tilt) * z,
            )
        )
        mid = 0.6 * wrist + 0.4 * tips + [s * 0.014, 0.084, 0.131]

        def trace(n, d):
            return (1 - d) ** 2 * wrist + 2 * d * (1 - d) * mid[n] + d * d * tips[n]

        for n in range(len(edge)):
            edge[n](trace(n, v[:, 0]))
        points = [
            (
                (1 - v) * (1 - u) * wrist
                + v * (1 - u) * np.array([s * 0.005, 0.014, 0.004])
                + u * trace(0, v)
            )
        ]
        for n in range(1, len(rays)):
            p = (1 - u) * trace(n - 1, length) + u * trace(n, length)
            p += np.array([-s * (0.047 + 0.05 * flap), 0.015, 0.017]) * pocket * np.sin(v * tau / 2)
            points.append(p)
        return [p.reshape(-1, 3) for p in points]

    cloth = [
        thicken(subdiv(grid("Membrane", p, 13, film, wing, reverse=s < 0), 1), 0.006) for p in stretch(0)
    ]

    def flex(t):
        for obj, p in zip(cloth, stretch(t)):
            obj.data.vertices.foreach_set("co", p.astype("f").ravel())
            obj.data.update()

    return wing, flex


def face(head, skin, inner, horn, j):
    iris = surface("Sulphur", (1.0, 0.43, 0.011), 0.24, 0.26, glow=0.62)
    tooth = surface("Ivory", (0.86, 0.684, 0.51), 0.43)
    parts = [
        ((0, 0.011, 0.008), (0.333, 0.287, 0.291)),
        ((0, -0.158, -0.06), (0.253, 0.204, 0.193)),
        ((0, -0.221, -0.157), (0.194, 0.141, 0.112)),
        ((0, -0.292, 0.013), (0.051, 0.079, 0.131)),
        ((0, -0.345, -0.039), (0.078, 0.078, 0.053)),
    ]
    for s in (-1, 1):
        parts.extend(
            [
                ((s * 0.176, -0.173, -0.018), (0.141, 0.119, 0.093), (0.23, s * 0.32, 0)),
                ((s * 0.145, -0.232, 0.117), (0.165, 0.088, 0.061), (0.14, -s * 0.281, s * 0.235)),
                ((s * 0.043, -0.339, -0.035), (0.041, 0.067, 0.04)),
            ]
        )
    sculpt("Goblin", parts, skin, head, 0.007, 7)
    ears, eyes = [], []
    for s in (-1, 1):
        ear = link("Pinna", pos=(s * 0.247, -0.035, -0.037), parent=head)
        ears.append(ear)

        def point(t, u, s=s):
            f = 1.0 - t**1.65
            return (
                s * (0.407 * t + 0.027 * sin(t * 3.1)),
                0.084 * t + 0.067 * (1 - u * u) * f - 0.076 * t * t + 0.121 * t**4,
                0.047 + 0.085 * t + 0.172 * t * t + (0.121 + 0.061 * sin(6 * t)) * f * u,
            )

        tips = np.linspace(0, 0.998, 19)
        mat = grid(
            "Ear",
            [point(t, u) for t in tips for u in np.linspace(-1.0, 1.0, 13)],
            13,
            inner,
            ear,
            reverse=s > 0,
        )
        thicken(subdiv(mat, 1), 0.017)
        for side in (-1.0, 1.0):
            cord("Rim", [(*point(t, side), 1.1 - 1.04 * t) for t in tips], 0.034, skin, ear)
        for t in (0.205, 0.34):
            a = point(t, -1.0)
            cord(
                "Hoop",
                [
                    (a[0], a[1] + 0.036 * sin(v), a[2] + 0.039 * cos(v) - 0.029)
                    for v in np.linspace(0, tau, 19)
                ],
                0.009,
                j.gold,
                ear,
            )
        eye = link("Eye", pos=(s * 0.135, -0.272, 0.044), parent=head, rot=(0, -s * 0.235, s * 0.36))
        eyes.append(eye)
        ellipsoid("Orbit", (0, 0, 0), (0.105, 0.066, 0.071), j.obsidian, eye, 32)
        ellipsoid("Flame", (-s * 0.006, -0.008, 0), (0.088, 0.071, 0.056), iris, eye, 36)
        ellipsoid("Slit", (-s * 0.026, -0.077, 0), (0.016, 0.009, 0.05), j.obsidian, eye, 28)
        ellipsoid("Glint", (-0.042 * s, -0.071, 0.022), (0.012, 0.009, 0.013), j.light, eye, 14)
        ellipsoid(
            "Nostril",
            (s * 0.041, -0.403, -0.054),
            (0.021, 0.012, 0.013),
            j.obsidian,
            head,
            22,
            (0, -s * 0.26, 0),
        )
        u = np.linspace(0.0, 1.0, 37)
        path = np.stack(
            [
                s * (0.198 + 0.235 * u + 0.148 * np.sin(tau * u * 0.5)),
                0.047 + 0.338 * u - 0.232 * u**2,
                0.19 + 0.362 * u - 0.164 * np.sin(u * tau * 0.5),
            ],
            axis=1,
        )
        sweep(
            "Fluted horn",
            path,
            (0.124 - 0.123 * u) * (0.95 + 0.051 * np.cos(tau * u * 9)),
            horn,
            head,
            n=30,
        )
        ellipsoid("Horn root", (s * 0.21, 0.032, 0.179), (0.118, 0.125, 0.121), skin, head)

    # Thin crescent with two small fangs.
    def lip(t):
        return (0.232 * t, -0.37 + 0.095 * t * t, -0.124 + 0.077 * t * t)

    cord("Grin", [(*lip(t), 1.0 - 0.72 * t * t) for t in np.linspace(-1, 1, 18)], 0.023, j.obsidian, head)
    for t in [-0.569, -0.205, 0, 0.205, 0.569]:
        p = lip(t)
        end = 0.059 if abs(t) > 0.51 else 0.021
        cord(
            "Tooth",
            [
                (*p, 0.92),
                (p[0], p[1] - 0.009, p[2] - end * 0.45, 0.57),
                (p[0] * 0.91, p[1] - 0.016, p[2] - end, 0.01),
            ],
            0.013,
            tooth,
            head,
        )
    return eyes, ears


def build():
    bpy.context.scene.view_settings.exposure -= 0.69
    j = jewelry()
    skin = surface("Garnet", (0.218, 0.007, 0.021), 0.607, grain=14, depth=0.00145, bruise=0.63)
    bsdf(skin, "Subsurface Weight", 0.07)
    horn = surface("Black horn", (0.029, 0.013, 0.024), 0.33, 0.28, grain=26, depth=0.00045)
    inner = surface("Warm skin", (0.42, 0.038, 0.039), 0.67, grain=15, depth=0.00076)
    film = surface("Gossamer", (0.196, 0.004, 0.024), 0.553, grain=8, depth=0.00124, sheen=0.21)
    bsdf(film, "Subsurface Weight", 0.062)
    root = link("Imp", rot=(0, 0, -0.803))
    paws(root, skin, horn, j)
    flick = make_tail(root, skin, inner)
    head = link("Head", pos=(0, -0.55, 1.686), parent=root)
    eyes, ears = face(head, skin, inner, horn, j)
    wings = [wing(root, s, skin, film, horn) for s in (-1, 1)]
    cord(
        "Chain",
        [
            (0.284 * sin(a), -0.265 - 0.275 * cos(a), 1.358 - 0.199 * max(0, cos(a)) ** 3)
            for a in np.linspace(-3.14, 3.14, 55)
        ],
        0.013,
        j.gold,
        root,
    )
    ellipsoid("Rosette", (0, -0.533, 1.137), (0.061, 0.023, 0.087), j.gold, root)
    ellipsoid("Ruby", (0, -0.561, 1.136), (0.041, 0.014, 0.048), inner, root)

    def pose(t):
        flick(t)
        glance = gesture(t, 0.63, 0.91, 1.33, 1.57)
        glare = gesture(t, 2.32, 2.66, 2.86, 3.15)
        listen = gesture(t, 4.29, 4.56, 4.987, 5.32)
        look = gesture(t, 5.39, 5.91, 6.34, 6.824)
        breath = sin(4.1 * t + 0.15)
        head.rotation_euler = (
            -0.224 + 0.165 * glance + 0.249 * glare + 0.122 * listen - 0.158 * look + 0.021 * breath,
            -0.138 * glance + 0.193 * listen,
            0.07 + 0.404 * glance + 0.228 * glare - 0.328 * listen - 0.19 * look,
        )
        head.location = (0, -0.55 - 0.049 * glare - 0.018 * glance, 1.686 - 0.053 * glare + 0.012 * breath)
        blink = max(
            gesture(t, start, start + 0.04, start + 0.068, start + 0.124)
            for start in (0.74, 2.884, 4.516, 4.833, 6.58)
        )
        for s, (wing, flex), eye, ear in zip([-1, 1], wings, eyes, ears):
            beat = gesture(t, 1.84, 2.14, 2.19, 2.85) + 0.74 * gesture(t, 3.749, 3.94, 4.08, 4.48)
            open_wing = 0.061 * breath + 0.637 * beat
            # The fingertips trail the wrist, then the membranes settle.
            flex(t)
            wing.rotation_euler = (
                -0.018 + 0.261 * beat,
                -s * 0.685 * open_wing,
                s * (0.327 - 0.58 * open_wing),
            )
            eye.scale.z = (1.0 - 0.969 * blink) * (1.0 - 0.38 * glare)
            twitch = gesture(t, 3.77 + 0.061 * s, 3.9 + 0.061 * s, 3.94 + 0.061 * s, 4.19 + 0.061 * s)
            ear.rotation_euler = (
                0,
                s * (0.132 * glance + 0.45 * twitch - 0.158 * listen),
                -0.244 * s * glare,
            )

    return pose
