"""Dialogue timing for the head rigs, sampled independently of Blender."""
from edit import FPS, envelope, ramp

# Local seconds measured on the supplied dialogue. The four control values
# describe jaw opening, rounded lips, spread lips and upper-lip lift.
PHRASES = {
    # Three quick closures on "man", "spell" and "mastery", with
    # a pause after the first word pair.
    5: [(0, 0, 0, 0, 0), (.15, .51, 1, 0, 0), (.32, .29, .48, 0, .04),
        (.44, 0, .03, 0, 0), (.55, 0, 0, 0, 0), (.72, .57, 0, .46, .15),
        (.92, .27, 0, .24, .1), (1.07, .04, 0, .02, .02), (1.32, .02, .02, 0, 0),
        (1.49, .17, .81, 0, .09), (1.62, .32, .98, 0, .23),
        (1.81, .09, .03, .64, .17), (1.94, .27, 0, .86, .41),
        (2.07, .1, 0, .31, .3), (2.24, .23, .2, 0, .14),
        (2.36, .09, 0, .75, .41), (2.47, 0, 0, .08, .04),
        (2.53, .03, 0, .12, .08), (2.65, .62, 0, .41, .32),
        (2.81, .31, .23, .02, .1), (2.9, .16, .13, .03, .08),
        (2.98, 0, 0, 0, 0), (3.07, 0, 0, 0, 0), (3.21, .66, 0, .39, .32),
        (3.37, .09, 0, .73, .48), (3.49, .12, .08, .36, .22),
        (3.61, .36, .21, .48, .25), (3.76, .13, 0, .6, .16),
        (4., 0, 0, .14, .09)],
    # His line begins 50 pictures into the walk. Let /m/ shut at 90.
    6: [(0, 0, 0, 0, 0), (1.61, 0, 0, 0, 0), (1.76, .15, .31, .12, .04),
        (2.01, .31, .92, 0, .11), (2.11, .18, .37, .04, .05),
        (2.33, .53, 0, .42, .24), (2.5, .06, 0, 0, .06),
        (2.85, .49, .16, .08, .27), (3., 0, 0, 0, .02),
        (3.31, .02, .02, 0, .02), (3.56, .2, .86, 0, .08),
        (3.69, .34, .96, 0, .05), (3.9, .14, .18, .22, .08),
        (4.06, .54, 0, .72, .23), (4.21, .12, 0, .36, .21),
        (4.48, .01, 0, .09, .01)],
    # In the answer he pauses after "work", closes on "met", and
    # opens on the last syllable of "success" just before the cut.
    7: [(0, 0, 0, 0, 0), (.17, .44, 0, .11, .12), (.3, .18, 0, .51, .16),
        (.42, .12, .81, 0, .09), (.57, .46, .47, 0, .29), (.75, .15, .11, .26, .13),
        (.87, .05, 0, .04, .04), (1.05, .09, 0, .02, .08),
        (1.16, .4, 0, .47, .17), (1.25, .14, 0, .61, .24),
        (1.38, .43, .35, 0, .14), (1.51, .31, .13, .17, .1),
        (1.63, .47, 0, .54, .23), (1.78, .21, 0, .68, .1),
        (1.91, 0, 0, 0, 0), (2., 0, 0, 0, 0), (2.08, .52, 0, .54, .23),
        (2.21, .16, 0, .33, .13), (2.38, .08, 0, .2, .08),
        (2.61, .12, .68, 0, .07), (2.75, .28, .02, .36, .22),
        (2.89, .12, 0, .46, .29), (3.06, .11, 0, .65, .37),
        (3.16, .29, .11, .12, .27), (3.28, .11, 0, .56, .42),
        (3.48, .52, .02, .73, .35), (3.72, .11, 0, .71, .38),
        (3.93, .03, 0, .37, .1)],
    # Leave the intake of breath between "truth" and "then". The /m/
    # of "must" is closed. The last open vowel lands at frame 114,
    # followed by the release into the sound of the staff.
    8: [(0, .01, 0, 0, 0), (.3, .09, 0, .18, .13), (.4, .27, 0, .42, .31),
        (.51, .09, 0, .16, .21), (.72, .46, 0, .31, .33), (.9, .24, 0, .61, .22),
        (1., .11, 0, .46, .17), (1.12, .28, .02, .29, .18),
        (1.28, .12, .26, .04, .14), (1.48, .41, .91, 0, .27),
        (1.67, .17, .41, 0, .28), (1.82, .04, 0, .11, .2),
        (2.12, .04, 0, .14, .18), (2.33, .44, 0, .36, .37),
        (2.44, .14, .06, .25, .27), (2.54, .31, .72, 0, .14),
        (2.69, .15, .89, 0, .29), (2.83, .5, .26, 0, .43),
        (2.96, .13, 0, .14, .28), (3.04, 0, 0, 0, .05), (3.12, 0, 0, 0, .04),
        (3.2, .61, 0, .34, .52), (3.35, .14, 0, .61, .53),
        (3.51, .09, 0, .79, .62), (3.64, .12, 0, .5, .61),
        (3.8, .89, .27, .16, .75), (3.99, .02, 0, 0, .04), (4.08, .01, 0, .03, .05),
        (4.27, .08, 0, .26, .36), (4.62, .04, 0, .46, .38), (5.13, .02, 0, .14, .14)],
    # The first cry starts on frame 10. There is a breath at 28 and
    # another attack at 47, continuing over the cut to the valley.
    12: [(0, .06, 0, .15, .07), (.18, .03, 0, .46, .18),
         (.34, .15, 0, .58, .6), (.5, .62, .93, 0, .39),
         (.66, .68, .91, .04, .48), (.84, .52, 1., 0, .39),
         (1.03, .31, .65, .01, .27), (1.32, .39, .34, .18, .38),
         (1.47, .22, .18, .46, .62), (1.57, .44, .08, .61, .81),
         (1.78, .96, .25, .56, .89), (1.94, .92, .38, .45, .81),
         (2.16, 1., .53, .34, .94)]
}


def challenge(shot, frame):
    """Inner brow compression and the counter-motion of the outer arches."""
    t = frame/FPS
    if shot == 5:
        # A long look during the first pause. Press the brow down twice,
        # on "spell" and "mastery", before holding his opponent's gaze.
        press = ((0, .8), (.22, .64), (.78, 1.), (1.13, .81), (1.49, .44),
                 (1.99, .78), (2.35, .58), (2.67, .97), (3.03, .67),
                 (3.29, 1.), (3.65, .91), (4., .72))
        arch = ((0, .22), (.29, .74), (.81, .26), (1.34, .17), (1.89, .87),
                (2.42, .56), (2.72, .14), (3.3, .62), (3.93, .28))
    elif shot == 8:
        press = ((0, .72), (.4, .93), (.74, .65), (1.19, .42), (1.63, .92),
                 (2.08, .81), (2.39, .56), (2.88, .77), (3.24, .93),
                 (3.47, .74), (3.81, 1.), (4.36, .95), (5.01, .78))
        arch = ((0, .28), (.44, .4), (1.13, .95), (1.8, .15), (2.61, .38),
                (3.12, .79), (3.86, .13), (4.24, .24), (5.19, .17))
    else:
        raise ValueError('This expression is only for the challenge and threat')
    return envelope(t, *press), envelope(t, *arch)


def mouth(shot, frame):
    """Return jaw, rounding, spread and lift for a shot-local picture."""
    t = frame/FPS
    if shot in PHRASES:
        cues = PHRASES[shot]
        o, r, w, s = [envelope(t, *((c[0], c[i]) for c in cues)) for i in range(1, 5)]
    elif shot == 10:
        # The vowels of the incantation rise out of the reverb.
        # Close briefly between pulses and sustain the last round vowel.
        o = envelope(t, (0, 0.), (.27, .04), (.55, .44), (.72, .26), (.9, .56),
                     (1.04, .21), (1.18, .71), (1.47, .27), (1.7, .49),
                     (1.94, .31), (2.14, .13), (2.37, .08), (2.56, .22),
                     (2.86, .59), (3.08, .29), (3.36, .06), (3.49, .1),
                     (3.72, .77), (3.98, .71), (4.31, .52), (4.73, .09), (5., .02))
        r = o * envelope(t, (0, .35), (.8, .51), (1.23, .08), (1.68, .85),
                         (2.1, .06), (3.22, .24), (3.68, .91), (4.58, .67))
        w, s = .21*o*(1-r), .42*o
    else:
        raise ValueError(f'No facial performance for shot {shot}')
    return o, r, w, s


# Head blocking in degrees. Each row is a time in the take, pitch, roll,
# yaw and optional recoil in mm. Sustained vowels are driven by the face.
# The eyes find the next target just before the neck turns.
ATTITUDE = {
    4: [(0, 4.6, .2, -1.2), (2., 4.6, .2, -1.2), (2.86, 3.45, .1, .15)],
    # A beat after the address, then a slight inclination on "mastery".
    5: [(0, 3.8, -.22, .6), (.96, 3.6, -.18, .52), (1.52, 4., .2, .12),
        (2.27, 4., .2, .12), (2.76, 3.13, .14, -.2), (3.49, 3.71, .05, -.13)],
    6: [(0, 8., .2, 3.4), (1.71, 9.8, .13, 4.5), (2.57, 11.65, 0, 4.91)],
    # Consider the question, then hold his opponent's gaze.
    7: [(0, 11.65, 0, 4.91), (1.3, 11.69, .13, 4.8), (2.12, 12.2, .25, 4.22),
        (2.91, 12.2, .25, 4.22), (3.47, 10.99, -.15, 4.63), (3.98, 11.38, -.1, 4.6)],
    # Lift the chin once as the staff rises.
    8: [(0, 3.71, .05, -.13), (1.48, 3.82, .09, -.31), (2.41, 4.22, -.18, -.61),
        (2.93, 4.22, -.18, -.61), (3.87, 2.68, -.46, -1.04), (4.9, 2.95, -.41, -.92)],
    10: [(0, -1.38, .14, .77), (.93, -1.94, .08, .64), (2.59, -2., .1, .62),
         (4.09, -2.61, -.1, .22), (5.09, -1.89, -.02, .31)],
    # The flare is the one shot with a physical startle. No repeated shake.
    12: [(0, 2.95, -.41, -.92, 0), (.28, 2.91, -.43, -.98, 0),
         (.61, .42, -.18, -.4, 7), (1.13, 1., -.11, -.47, 6),
         (1.45, 1., -.11, -.47, 6), (1.91, -1.48, .26, -1.13, 13)]
}


def attitude(shot, t):
    """A repeatable pose at any time, including the preroll of the drapery."""
    from math import radians
    keys = ATTITUDE[shot]
    angles = tuple(radians(envelope(t, *((k[0], k[i]) for k in keys))) for i in range(1, 4))
    retreat = envelope(t, *((k[0], k[4]) for k in keys))*.001 if shot == 12 else 0.
    return angles, retreat


def tower_pose(number, t):
    """Upper body frame shared by the actor, the hair roots and the contacts."""
    from math import cos, sin
    wide = number == 6
    active = number == 10
    # One measured pace per heel strike. Reach the threshold before speaking.
    stroll = (.81*ramp(t, -.12, 3.16)+.19*ramp(t, .07, 1.21)) if wide else 1.
    walk = 1-ramp(t, 1.96, 3.16) if wide else 0.
    cast = 1. if active else 0.
    # A shallow stone step just inside the parapet in the low-angle view.
    step = .123*ramp(t, 1.65, 1.93) if wide else 0.
    pos = (.016*sin(6.9*t)*walk+.091*stroll, 1.733*(1-stroll)-.026*stroll,
           walk*.012*(1+sin(t*13.8))+step)
    # He walks with arms folded. Sway the torso slightly with each pace.
    x = walk*(.041+.018*cos(6.9*t))
    y = walk*.028*sin(6.9*t)
    z = .184+.068*walk*sin(6.9*t)+.116*cast
    return (x, y, z), pos
