"""Silent speech for the crystal in an audience.

The speaker takes one breath over the length of the reply. Let the chamber,
hair and eyelids settle before the small gestures that punctuate the phrase.
Keep both ends in repose so successive answers can join without a cut.
"""
from math import cos, tau


import numpy as np
from scipy.interpolate import PchipInterpolator
from blocking import BREATH, FPS, LOOK
from edit import bell

# In order, opening of the jaw, rounding, spread and lift of the brows.
# Small consonants retain some of the vowel's opening. A dash is a seal.
SHAPES = {
    '-': (0., 0., 0., 0.),
    'a': (.513, .044, .127, .147),
    'e': (.315, .0, .492, .095),
    'i': (.163, .0, .572, .067),
    'o': (.363, .556, .012, .121),
    'u': (.173, .605, .0, .043),
    's': (.085, .01, .193, .033),
    'l': (.109, .107, .065, .051),
    'v': (.043, .107, .0, .019),
    'h': (.214, .16, .069, .048),
}

# Stressed openings, pauses and releases at 30 fps. This is a gesture
# for the text box. It runs for one short phrase irrespective of language.
LINES = (
    # Merlin, Raven, Sharee and Lo Pan.
    "5h 9e 13l 17i 20- 26a 30v 34o 39s 42e 47- 53h 58a 62s 66i 71u 74l 78e",
    "4h 8a 13v 17e 21l 25o 30- 35i 39s 45a 51v 56e 61l 65u 70o 74s 78i",
    "5i 10e 14l 20a 25- 30u 35o 39s 44i 50- 56a 61v 65i 70o 74s 78e",
    "4u 9o 13v 17i 21- 25e 29l 33a 39- 47i 51s 56e 60l 64o 69h 75a 79i",
    # Jafar and Oberic.
    "6a 11h 15e 20v 25o 30- 34l 38i 43a 49s 53i 58l 63o 67v 72e 78i",
    "5h 11o 16l 20i 27- 32a 38v 42u 46e 52s 57o 62- 69e 73l 78i",
    # Rjak's fire and Sss'ra's articulated muzzle.
    "6e 13a 21l 27o 34- 40e 46s 51a 59h 64l 73a 79s",
    "7s 12i 16e 20s 25h 30a 37- 42s 48o 55l 59i 65s 72a 77v 80i",
    # Tauron, Freya, Horus, Ariel, Tlaloc and Kali.
    "4l 9a 15s 19e 23v 28o 32s 37i 42- 48o 52l 57a 63v 68e 72s 77o",
    "5e 10i 14l 18o 23s 27i 31- 37a 41v 47e 52s 56u 62o 67l 72a 76i 79s",
    "5i 10a 14l 19e 24v 28u 33o 37- 42i 46s 51e 56o 62- 68h 73a 78e",
    "4e 9l 14o 20s 25i 31- 36a 40l 44e 49s 53u 57o 64- 70e 74l 78i",
    "6o 11l 17a 22v 28e 32s 36i 41- 47h 53o 58v 63e 68l 72a 77i",
    "4h 10e 15v 19o 24s 29i 33l 37a 44- 51o 57s 61e 65i 69l 74o 78u",
)
# How far the jaw, lips and brows travel in the scale of each portrait.
INFLECTION = (
    (.814, .93, .91), (.735, .89, .77), (.776, .783, .828), (.772, .823, .815),
    (.881, .855, .811), (.706, .816, .962), (1., 1., 1.), (1., 1., 1.),
    (.859, .898, .966), (.704, .757, .814), (.784, .873, 1.), (.717, .754, .92),
    (.724, .815, .682), (.688, .796, .89),
)


def controls(index):
    tokens = LINES[index].split()
    frames = [0, *(int(t[:-1]) for t in tokens), BREATH-1]
    values = [SHAPES['-'], *(SHAPES[t[-1]] for t in tokens), SHAPES['-']]
    keys = PchipInterpolator(frames, values)(np.arange(BREATH))
    jaw, lips, brows = INFLECTION[index]
    keys *= [jaw, lips, lips, brows]
    return np.maximum(keys, 0.)


def cheek(s):
    """Keep the inside of the cheek clear of the teeth on a rounded vowel."""
    from . import planes
    from .sitter import gate

    planes.support(s)
    x, y, _ = s.p.T
    cheek = gate(y+25.1-.017*x*x, -2., 3.)
    s.keys['round'][:, 0] *= 1.-.962*cheek
    s.keys['round'][:, 1] *= 1.-.82*cheek


# The crystal is a very tight camera. Play one thought at a time, with
# separate moments of stillness, emphasis and release. Values are the
# exposure in the phrase and local pitch, roll and yaw in degrees.
ACCENTS = (
    ((27,-.37, .11,-.41), (47,-.26, .08,-.45), (62, .19,-.09, .12)),  # Merlin
    ((14, .07, .05,-.08), (35,-.23,-.16,-.39), (59,-.17,-.12,-.13)),  # Raven
    ((19, .16,-.08, .36), (42, .04,-.03, .22), (57,-.29, .13, .42)),  # Sharee
    ((18,-.14, .08, .17), (39,-.19, .14, .27), (61, .08,-.02, .10)),  # Lo Pan
    ((24, .21,-.06,-.32), (45,-.09,-.19,-.15), (68,-.14,-.04, .22)),  # Jafar
    ((17,-.18,-.08,-.31), (36,-.28,-.13,-.54), (56, .09,-.12,-.26)),  # Oberic
    ((20, .01, .00, .05), (44, .23,-.03,-.03), (64, .11,-.03,-.15)),  # Rjak
    ((17,-.06,-.09, .08), (33, .14,-.14, .26), (62, .19, .04, .14)),  # Sss’ra
    ((12, .10,-.09, .12), (29, .36,-.11, .33), (57,-.13, .03, .19)),  # Tauron
    ((21,-.24, .15, .42), (35,-.15, .21, .46), (60, .16,-.06,-.07)),  # Freya
    ((25, .15, .17,-.42), (46, .09, .14,-.16), (65,-.31,-.08, .05)),  # Horus
    ((16,-.14, .13, .13), (36, .18, .21, .48), (65,-.12, .06, .24)),  # Ariel
    ((19, .12, .04,-.09), (51,-.24,-.09,-.28), (67,-.11,-.11,-.15)),  # Tlaloc
    ((15,-.15,-.16,-.07), (37,-.19,-.28,-.54), (59, .18,-.06,-.29)),  # Kali
)


def address(take):
    """Keep the shoulders at rest and allow the eyes to lead a small turn.

    The entrance belongs to the apparition. Give attachments time to
    settle before speech, and let the last accent die away before the
    picture is held or another line starts. Continuous and sampled poses
    must agree for the hair guide solver.
    """
    place = take.place
    first = place(LOOK/FPS)
    keys = np.array([(0,0,0,0), (4,0,0,0), *ACCENTS[take.index],
                     (BREATH-5,0,0,0), (BREATH-1,0,0,0)])
    arc = PchipInterpolator(keys[:, 0], np.radians(keys[:, 1:]), axis=0)
    # Keep the original lid travel and duration, but place the blink at
    # a break in that speaker’s line rather than on a shared downbeat.
    pause = (47, 30, 49, 39, 31, 62, 34, 37, 42, 31, 62, 64, 41, 44)[take.index]

    def speak(t):
        n = max(0., min(BREATH-1., t*FPS-LOOK))
        p = place((n+LOOK)/FPS)
        air = .5-.5*cos(tau*n/(BREATH-1))
        p.blink = .944*bell(n, pause, FPS*.061)
        p.hip = first.hip.copy()
        p.hip.z += .00046*air
        p.spine = first.spine.copy()
        p.spine.x -= .0015*air
        p.spine.z -= .0017*air
        p.neck = first.neck.copy()
        for axis, angle in enumerate(arc(n)):
            p.neck[axis] += angle
        p.gust = first.gust+.14*(p.gust-first.gust)
        return p

    take.place = speak
    take.poses = [speak(i/FPS) for i in range(take.count)]


class Reply:
    def __init__(self, take):
        address(take)
        self.keys = controls(take.index)
        for n, (drop, rounded, spread, brow) in enumerate(self.keys):
            p = take.poses[LOOK+n]
            p.frown += .47*brow+.074*rounded
            if take.index == 6:
                # Light swells in the two slits inside the hood.
                p.breath += .832*drop+.131*spread
            if take.index == 7:
                p.breath += 1.16*drop+.135*rounded

    def speak(self, player, exposure):
        drop, rounded, spread, brow = self.keys[exposure-LOOK]
        m = player.muscles
        m['open'].value += drop
        m['corners'].value = drop
        m['round'].value = rounded
        m['wide'].value = spread
        m['raise'].value += brow
        if player.bite:
            player.bite.pose(m['open'].value, rounded, spread)
        for key, name in player.fibres:
            key.value = m[name].value
