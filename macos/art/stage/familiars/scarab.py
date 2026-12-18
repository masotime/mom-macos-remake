"""A six-footed lapis scarab. Hinged elytra shelter folding hindwings."""

from math import cos, pi, sin, tau

import numpy as np
from bones import gesture, jewelry
from craft import bsdf, cord, ellipsoid, grid, link, strands, surface, thicken

TILT, CENTER = 21.0, 0.0


def build():
    root = link("Scarab", rot=(0, 0, -0.73))
    j = jewelry()
    shell = surface("Lapis", (0.014, 0.062, 0.34), 0.26, 0.69, grain=11, depth=0.002, bruise=0.72)
    bsdf(shell, "Coat Weight", 0.45)
    joint = surface("Chitin", (0.008, 0.019, 0.059), 0.29, 0.47, grain=15, depth=0.0009)
    belly = surface("Carapace", (0.015, 0.078, 0.168), 0.32, 0.38, grain=17, depth=0.001)
    film = surface("Opal membrane", (0.24, 0.59, 0.88), 0.24, 0.39, sheen=0.32)
    bsdf(film, "Thin Film Thickness", 440.0)
    bsdf(film, "Alpha", 0.61)
    veins = surface("Hindwing veins", (0.27, 0.13, 0.22), 0.21, 0.52)
    iris = surface("Amber", (0.99, 0.34, 0.016), 0.22, 0.32, glow=0.25)
    # Tarsi are fixed on the same ground plane throughout.
    for s in [-1, 1]:
        for k, (hip, tip) in enumerate([(-0.33, -0.91), (-0.02, -0.01), (0.34, 0.82)]):
            out = [0.70, 0.92, 0.78][k]
            p0 = (s * 0.23, hip, 0.28)
            p1 = (s * 0.58, hip + 0.35 * (tip - hip), 0.33)
            p2 = (s * 0.72, hip + 0.68 * (tip - hip), 0.12)
            p3 = (s * out, tip, 0.012)
            cord("Femur", [(*p0, 0.84), (s * 0.46, p1[1], 0.42, 1.2), (*p1, 0.6)], 0.076, joint, root)
            ellipsoid("Knee", p1, (0.061, 0.054, 0.064), shell, root)
            cord("Tibia", [(*p1, 0.93), (s * 0.69, p2[1], 0.27, 1.1), (*p2, 0.51)], 0.049, shell, root)
            cord(
                "Edge",
                [(s * 0.59, p1[1], 0.369), (s * 0.69, p2[1], 0.30), (s * 0.735, p2[1], 0.122)],
                0.009,
                j.gold,
                root,
            )
            cord(
                "Tarsus",
                [
                    (*p2, 1),
                    (s * out, tip, 0.023, 0.65),
                    (*p3, 0.55),
                    (s * (out + 0.072), tip + 0.022 * (k - 1), 0.007, 0.02),
                ],
                0.035,
                joint,
                root,
            )
            ellipsoid("Ankle", p2, (0.035, 0.038, 0.046), j.gold, root)
    ellipsoid("Abdomen", (0, 0.24, 0.354), (0.452, 0.611, 0.231), belly, root, 48)
    for i in range(6):
        a = 0.04 + i * 0.12
        r = (1.0 - ((a - 0.24) / 0.62) ** 2) ** 0.5
        ellipsoid("Articulation", (0, a, 0.36), (0.46 * r, 0.091, 0.222 * r), joint, root)
    ellipsoid("Pronotum", (0, -0.30, 0.45), (0.437, 0.324, 0.29), shell, root, 64)
    head = link("Head", pos=(0, -0.49, 0.415), parent=root)
    ellipsoid("Head", (0, -0.13, 0), (0.329, 0.246, 0.212), shell, head, 44)
    cord(
        "Headband",
        [
            (0.322 * sin(a), -0.14 - 0.201 * cos(a), 0.05 + 0.09 * cos(a))
            for a in np.linspace(-1.57, 1.57, 20)
        ],
        0.019,
        j.gold,
        head,
    )
    ellipsoid("Labradorite", (0, -0.28, 0.173), (0.071, 0.089, 0.038), j.gem, head)
    antennae, covers, wings = [], [], []
    for s in (-1, 1):
        ellipsoid("Eye bezel", (s * 0.276, -0.226, 0.01), (0.066, 0.077, 0.065), j.gold, head)
        ellipsoid("Eye", (s * 0.296, -0.24, 0.024), (0.056, 0.069, 0.053), joint, head)
        ellipsoid("Glow", (s * 0.333, -0.273, 0.049), (0.016, 0.012, 0.018), iris, head, 16)
        cord(
            "Mandible",
            [
                (s * 0.122, -0.23, -0.037, 1),
                (s * 0.175, -0.41, -0.064, 0.84),
                (s * 0.137, -0.47, 0.056, 0.45),
                (s * 0.056, -0.49, 0.084, 0.04),
            ],
            0.076,
            joint,
            head,
        )
        stem = link("Feeler", pos=(s * 0.23, -0.274, 0.04), parent=head)
        antennae.append(stem)
        cord(
            "Feeler shaft",
            [(0, 0, 0), (s * 0.14, -0.107, 0.003), (s * 0.156, -0.165, 0.16)],
            0.016,
            joint,
            stem,
        )
        for i in (-1, 0, 1):
            ellipsoid(
                "Lamella",
                (s * (0.156 + i * 0.028), -0.171, 0.185),
                (0.018, 0.028, 0.055),
                j.gold if i == 0 else joint,
                stem,
                n=16,
                rot=(0.32, 0.34 * s * i, 0),
            )

        pivot = link("Elytron hinge", pos=(s * 0.235, -0.099, 0.485), parent=root)
        covers.append(pivot)

        def shell_point(t, a, raised=0.0, s=s):
            y = 0.915 * t
            r = max(0.0001, 1 - ((y - 0.294) / 0.623) ** 2) ** 0.5
            return (
                s * (0.009 + (0.482 * r + raised) * sin(a) - 0.235),
                y,
                0.036 + (0.30 * r + raised) * cos(a) - 0.09 * t,
            )

        dome = [shell_point(t, a) for t in np.linspace(0.0, 1.0, 42) for a in np.linspace(0, 1.91, 29)]
        plate = grid("Elytron", dome, 29, shell, pivot, reverse=s < 0)
        thicken(plate, 0.012)
        for a in (0.02, 1.45, 1.88):
            cord(
                "Inlay",
                [shell_point(t, a, 0.009) for t in np.linspace(0.0, 0.996, 37)],
                0.011,
                j.gold,
                pivot,
            )
        for a in np.linspace(0.18, 1.35, 9):
            cord(
                "Stria",
                [shell_point(t, a, 0.002) for t in np.linspace(0.03, 0.94, 29)],
                0.0033,
                belly,
                pivot,
            )
        cord(
            "Binding",
            [shell_point(0.0, a, 0.008) for a in np.linspace(0.0, 1.86, 25)],
            0.023,
            j.gold,
            pivot,
        )
        for a in (0.30, 0.95):
            path = [
                shell_point(0.30 + 0.24 * sin(t), a + 0.21 * cos(t) + 0.05 * sin(2 * t), 0.009)
                for t in np.linspace(0, tau, 37)
            ]
            cord("Filigree", path, 0.006, j.gold, pivot)
        for i in range(9):
            a = 0.3 + i * 0.108
            ellipsoid("Rivet", shell_point(0.064, a, 0.011), (0.015,) * 3, j.gold, pivot, n=12)
        for a in np.linspace(0.08, 1.72, 10):
            cord(
                "Sunburst",
                [
                    (*shell_point(0.566, a, 0.006), 1),
                    (*shell_point(0.71, a + 0.047, 0.008), 0.5),
                    (*shell_point(0.755, a + 0.161, 0.009), 0.03),
                ],
                0.009,
                j.gold,
                pivot,
            )

        arm = link("Hindwing hinge", pos=(s * 0.267, -0.064, 0.453), parent=root)
        wings.append(arm)

        def vane(t, v, s=s):
            return (
                (0.105 * t + 0.189 * max(0.0, sin(pi * t)) ** 0.58 * (v + 0.34)) * s,
                t * 1.005,
                0.05 * t + 0.043 * sin(pi * t) * (1.0 - v * v) + 0.018 * t * sin(10.0 * v),
            )

        grid(
            "Veined membrane",
            [vane(t, v) for t in np.linspace(0, 1, 32) for v in np.linspace(-1, 1, 27)],
            27,
            film,
            arm,
            reverse=s < 0,
        )
        rib = [
            [(*vane(t, a), 1.0 - 0.62 * t) for t in np.linspace(0.0, 1.0, 25)]
            for a in np.linspace(-1, 1, 7)
        ]
        strands("Radiating veins", rib, 0.008, veins, arm)
        cord("Gilded costa", [vane(t, 1.0) for t in np.linspace(0, 1, 32)], 0.01, j.gold, arm)

    for a in (-0.5, 0, 0.5):
        cord(
            "Pectoral",
            [
                (0.433 * sin(t), -0.30 + 0.05 * a + 0.23 * cos(t), 0.45 + 0.234 * cos(t))
                for t in np.linspace(-1.52, 1.52, 23)
            ],
            0.013,
            j.gold,
            root,
        )
    ellipsoid("Cabochon bezel", (0, -0.197, 0.724), (0.099, 0.096, 0.04), j.gold, root)
    ellipsoid("Cabochon", (0, -0.195, 0.742), (0.064, 0.065, 0.05), j.gem, root)

    def pose(t):
        # The two short flutters have different durations. Covers always
        # lift before the wings unfold and close after the last downstroke.
        opening = gesture(t, 0.96, 1.29, 1.94, 2.28) + gesture(t, 4.80, 5.14, 5.97, 6.34)
        extension = gesture(t, 1.16, 1.39, 1.85, 2.06) + gesture(t, 5.0, 5.2, 5.86, 6.12)
        beat = gesture(t, 1.31, 1.39, 1.8, 1.92) + gesture(t, 5.14, 5.25, 5.82, 5.96)
        head.rotation_euler.x = -0.07 - 0.12 * opening - 0.08 * sin(t * 3.0)
        head.rotation_euler.z = 0.082 * sin(t * 2.1)
        for i, s in enumerate((-1, 1)):
            antennae[i].rotation_euler.z = s * (0.23 * sin(t * 4.1 + i) + 0.12 * sin(t * 6.2))
            antennae[i].rotation_euler.x = 0.19 * cos(t * 7.3 + i)
            covers[i].rotation_euler = (0.74 * opening, -s * 0.29 * opening, -s * 0.37 * opening)
            wings[i].rotation_euler = (
                0.29 * extension + 0.41 * beat * sin(tau * 6.0 * t),
                0.10 * s * extension,
                -s * (1.56 * extension - 0.02),
            )
            wings[i].scale = (0.02 + 0.98 * extension, 0.22 + 0.78 * extension, 0.2 + 0.8 * extension)

    return pose
