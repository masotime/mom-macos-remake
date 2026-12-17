"""Letterforms for the introductory titles, in a 100-unit design space."""
from math import comb
import re

# A wide, uncial display hand for the raised title. Terminals flare away
# from the pen stroke and the M and G extend below the baseline.
GLYPHS = {
    "M": (176, """M18 104 C-26 55 4 -25 87 11 C169 -25 213 51 138 112
        L120 103 C184 58 144 -3 97 26 L97 85 L74 101 L76 26
        C24 -1 0 57 38 89 Z"""),
    "A": (127, """M3 100 Q32 63 45 10 L64 -1 Q91 60 133 88 L110 102
        Q91 89 81 72 Q30 73 6 102 Z M44 65 Q55 59 73 57 L57 29 Z"""),
    "G": (126, """M118 17 L99 34 C38 -13 -4 61 52 82 Q69 89 89 78
        L89 62 L111 48 L111 91 Q108 109 81 119 Q92 105 90 94
        C-18 133 -42 -37 118 17 Z"""),
    "I": (36, """M-2 19 L26 -1 L26 83 L1 102 L4 32 Z"""),
    "C": (120, """M118 14 L99 31 C38 -7 -1 60 53 80 Q77 92 116 65
        Q104 106 49 100 C-24 91 -16 -32 118 14 Z"""),
    "a": (83, """M77 49 L67 75 Q65 83 80 88 L66 100
        Q55 100 50 90 C19 117 -20 87 9 57 Q31 35 77 49 Z M52 59
        C19 53 11 94 35 84 Q49 78 52 59 Z"""),
    "s": (76, """M71 46 L60 60 C23 45 16 61 44 65 C97 73 45 116 -2 96
        L10 81 C42 95 66 81 25 77 C-26 66 31 30 71 46 Z"""),
    "t": (62, """M34 45 L41 23 L65 16 L54 44 L73 43 L67 57 L47 57
        L37 79 Q36 90 58 79 L57 91 Q11 115 18 80 L26 57 L8 59 L17 46 Z"""),
    "e": (77, """M73 61 L22 80 Q26 97 71 72 Q64 104 24 100 C-10 99 -2 60 24 48
        Q58 31 73 61 Z M22 67 L52 56 Q32 49 22 67 Z"""),
    "r": (73, """M2 51 Q15 37 30 49 Q47 37 76 50 L63 63 Q40 54 33 68
        L16 100 L-3 102 L13 66 Q17 58 2 51 Z"""),
    "o": (86, """M5 65 C16 37 77 35 78 65 C80 105 -11 116 5 65 Z
        M23 74 Q22 100 52 78 Q72 55 47 57 Q33 56 23 74 Z"""),
    "f": (84, """M7 54 L36 54 Q46 -2 76 1 Q101 -3 101 15 L86 23
        C84 7 59 15 56 54 L84 53 L72 66 L52 66 C41 101 37 128 6 141
        Q19 124 32 66 L-1 66 Z"""),
}

# A squared sans with clipped shoulders and a continuous cap height.
TECH = {
    "S": (86, """M82 0 L82 28 L31 28 L31 38 L82 38 L82 80 L62 100 L0 100
        L0 72 L53 72 L53 63 L0 63 L0 20 L20 0 Z"""),
    "I": (31, "M0 0 L27 0 L27 100 L0 100 Z"),
    "M": (113, """M0 0 L95 0 L109 14 L109 100 L80 100 L80 33 L69 33
        L69 100 L40 100 L40 33 L29 33 L29 100 L0 100 Z"""),
    "T": (91, "M0 0 L87 0 L87 29 L57 29 L57 100 L30 100 L30 29 L0 29 Z"),
    "E": (82, """M0 0 L78 0 L78 27 L28 27 L28 38 L74 38 L74 62
        L28 62 L28 73 L78 73 L78 100 L0 100 Z"""),
    "X": (98, """M0 0 L29 0 L29 21 L47 31 L65 21 L65 0 L94 0 L94 35
        L81 50 L94 65 L94 100 L65 100 L65 79 L47 69 L29 79 L29 100 L0 100
        L0 65 L13 50 L0 35 Z"""),
}

# Upright, low, square-cut lettering under the larger inset capitals.
CAPTION = {
    **TECH,
    "O": (91, """M11 0 L80 0 L91 13 L91 87 L80 100 L11 100 L0 87 L0 13 Z
        M19 24 L19 76 L72 76 L72 24 Z"""),
    "F": (84, "M0 0 L84 0 L84 23 L19 23 L19 40 L76 40 L76 62 L19 62 L19 100 L0 100 Z"),
    "W": (101, """M0 0 L18 0 L18 76 L41 76 L41 0 L60 0 L60 76 L83 76
        L83 0 L101 0 L101 100 L0 100 Z"""),
    "A": (95, """M0 100 L0 16 L12 0 L83 0 L95 16 L95 100 L76 100 L76 69
        L19 69 L19 100 Z M19 24 L19 47 L76 47 L76 24 Z"""),
    "R": (92, """M0 0 L80 0 L91 12 L91 55 L77 68 L92 100 L68 100 L53 68
        L20 68 L20 100 L0 100 Z M20 23 L20 46 L70 46 L70 23 Z"""),
}


def contours(path, steps=32):
    """Sample a small subset of absolute SVG path commands."""
    data = iter(re.findall(r'[MLQCZ]|-?[0-9.]+', path))
    curves, stroke = [], []
    for cmd in data:
        if cmd == 'Z':
            curves.append(stroke)
            stroke = []
            continue
        degree = dict(M=1, L=1, Q=2, C=3)[cmd]
        points = [(float(next(data)), float(next(data))) for _ in range(degree)]
        if degree < 2:
            stroke.extend(points)
            continue
        pts = [stroke[-1], *points]
        for j in range(1, steps+1):
            t = j/steps
            weights = [comb(degree, k)*(1-t)**(degree-k)*t**k for k in range(degree+1)]
            stroke.append(tuple(sum(p[d]*w for p, w in zip(pts, weights)) for d in (0, 1)))
    if stroke:
        raise ValueError('Open outline')
    return curves
