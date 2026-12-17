"""Eyes, mouth and falling hair for the shot from the doorway."""
from math import pi, sin
from random import Random

import numpy as np

from craft import cord, ellipsoid, link, mesh, strands, subdiv, surface
from edit import ramp


def whiskers(c, head):
    # Allow the chin, moustache and temples to have different lengths.
    rng = Random(243+c.pattern.skin)
    length = c.pattern.beard
    locks = [[] for _ in c.coats]
    for i in range(350):
        u = (i+rng.random())/175-1.
        a = abs(u)
        x = .078*u
        y = -.108+.079*a*a
        z = -.095+.074*a*a
        radius = rng.uniform(.65, 1.21)
        height = max(.104, length*rng.uniform(.78, 1.08)*(.99-.38*a*a))
        w = rng.uniform(-.009, .015)
        phase = rng.random()*6.
        line = []
        for j in range(9):
            f = j/8
            width = 1.+.29*sin(pi*f)-.42*f**2
            wave = sin(phase+f*11)*f
            line.append((x*width+.012*wave, y-.048*sin(f*pi*.98)-.04*f-w-.007*wave,
                         z-height*f, (.85+.28*sin(phase+f*5))*radius*(1.-f**4)+.019))
        locks[rng.randrange(4)].append(line)
    for side in (-1, 1):
        for i in range(75):
            f = rng.uniform(-.009, .009)
            path = [(0, -.109, -.056+f, .15), (.024*side, -.121, -.067+f, .93),
                    (.043*side, -.095, -.072+f, 1.), (.057*side, -.106, -.115+f, .75),
                    (.055*side, -.133, -.151+f, .04)]
            locks[rng.randrange(4)].append(path)
    for coat, paths in zip(c.coats, locks):
        strands('Whiskers', paths, .0051, coat, head, sides=1)


def features(c, head, v, faces):
    name = c.pattern.name
    soft = name in ('Sharee', 'Ariel', 'Freya', 'Kali')
    x, y, z = v.T
    chin = np.clip((-z-.035)/.069, 0., 1.)
    nose = np.exp(-(x/.016)**2-((z+.034)/.021)**2)*(y < -.079)
    v[:, 0] *= 1.-chin*(.16 if soft else .056)
    v[:, 1] += nose*(.007 if soft else -.002)
    # Stop the neck inside the collar when the face turns aside.
    root = np.clip((-z-.105)/.074, 0., 1.)
    v[:, 0] *= 1.-.66*root
    v[:, 1] *= 1.-.54*root
    v[:, 2] += np.maximum(0., -v[:, 2]-.164)*.88
    subdiv(mesh('Face', v, faces, c.skin, head), 1)
    sclera = surface('Sclera', (.64, .56, .49), .36)
    glint = surface('Catchlight', (.95, .94, 1.), glow=.43)
    lip = surface('Lip', (.34, .07, .047) if soft else (.23, .054, .036), .58)
    brow = surface('Eyebrows', (.094, .056, .031) if soft else (.043, .019, .012))
    c.lids, c.brows = [], []
    for sign in (-1., 1.):
        ellipsoid('Socket', (.034*sign, -.071, -.001), (.021, .013, .012), c.skin, head, 22)
        eye = link('Eyelids', pos=(.034*sign, -.084, -.001), rot=(0, 0, sign*.19), parent=head)
        ellipsoid('White', (0, 0, 0), (.016, .0048, .006), sclera, eye, 24)
        ellipsoid('Pupil', (.004, -.004, 0), (.0059, .002, .006), c.dark, eye, 16)
        ellipsoid('Reflection', (.006, -.006, .002), (.0016,)*3, glint, eye, 12)
        c.lids.append(eye)
        arc = link('Brow', pos=(sign*.035, -.094, .016), parent=head)
        line = [(-.022, -.003, .003, .42), (-.017, -.004, .004, 1.05),
                (.004, 0, .002, .92), (.018, .007, -.002, .84), (.027, .016, -.006, .1)]
        cord('Brow line', [(sign*x, y, z, r) for x, y, z, r in line], .0045, brow, arc)
        c.brows.append((arc, sign))
        lashes = [(.018, -.087, .001, .42), (.024, -.09, .006, 1),
                  (.042, -.087, .004, 1), (.055, -.078, 0, .2)]
        cord('Lashes', [(sign*x, y, z, r) for x, y, z, r in lashes], .0016, brow, head)
    c.lips = link('Breath', pos=(0, -.106, -.071), parent=head)
    ellipsoid('Mouth', (0, 0, 0), (.023, .0048, .007), c.dark, c.lips, 24)
    for s in (-1, 1):
        cord('Lip', [(x, .008*(x/.023)**2-.002, z*s, r)
            for x, z, r in [(-.024, -.003, .1), (-.019, .005, .6), (-.008, .008, .94),
              (0, .005, 1.), (.008, .008, .94), (.019, .005, .6), (.024, -.003, .1)]],
             .0031, lip, c.lips)
    if c.pattern.beard:
        whiskers(c, head)


def wince(c, guard, recoil):
    if c.pattern.crown == 'dragon':
        return
    blink = ramp(guard, .51, .92)
    for eye in c.lids:
        eye.scale.z = (1.-.93*blink)*(1.+.12*recoil)
    for arc, sign in c.brows:
        arc.location.z = .017+.005*recoil-.005*guard
        arc.rotation_euler.y = sign*(.09+.19*guard+.13*recoil)
    c.lips.scale.z = .45+.33*guard+1.4*recoil
