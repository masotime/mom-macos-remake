"""Animate the foreground spellcaster in the reverse view of the laboratory."""
from math import cos, sin

import numpy as np

from balcony import Sleeve
from craft import lamp, link
from drape import unit
from dragon import wings
from edit import ramp
from wardrobe import CAST, Costume


def casting_arm(side, t):
    """Reach for the focus with a two-link arm, keeping the elbow below the hand."""
    shoulder = np.array([side*.184, .035, 1.454])
    extend = ramp(t, .29, 1.41)
    aim = ramp(t, .14, 1.16)
    drive = ramp(t, 1.17, 1.48)
    walk = (1.-ramp(t, .68, 1.38))*sin(7.*t-.36)
    if side > 0:
        wrist = np.array([.299-.088*extend, -.331-.177*extend-.009*drive, 1.187+.543*aim+.025*drive])
        turn = (-1.416-.61*aim, -.31+.15*aim, .11-.165*extend)
        pole = np.array([.42, .1, -1.])
        curl = .99-.35*extend-.19*drive
    else:
        wrist = np.array([-.316, -.251-.061*walk, 1.027+.027*walk])
        turn = (-.96-.19*walk, .32, -.17)
        pole = np.array([-.89, .55, -.28])
        curl = .92
    delta = wrist-shoulder
    d = np.linalg.norm(delta)
    upper, lower = .342, .306
    along = (d*d+upper*upper-lower*lower)/(2*d)
    axis = delta/d
    bend = unit(pole-axis*np.dot(pole, axis))
    elbow = shoulder+along*axis+np.sqrt(upper**2-along**2)*bend
    return shoulder, elbow, wrist, turn, curl


class Wizard:
    def __init__(self, index, base):
        self.body = link(CAST[index].name)
        clothes = Costume(CAST[index])
        clothes.mantle(self.body)
        self.head = clothes.face(base, self.body)
        self.wings = wings(self.body, clothes) if index == 7 else []
        self.base = index
        self.arms = [Sleeve(side, base, self.body, clothes.outer, clothes.inner,
                            clothes.gimp, clothes.skin) for side in (-1, 1)]
        self.active = self.arms[1]
        self.active.wrist.scale = (1.22,)*3
        for key in self.active.hand.data.shape_keys.key_blocks:
            for v in key.data:
                v.co.x *= 1+.31*ramp(-v.co.z,.06,.19)
        self.orb = lamp('Spark', (.002, .024, -.048), (.048, .217, 1.),
                        0, .122, parent=self.active.mark)
        self.mark = self.active.mark

    def pose(self, t, flash=0):
        step = 1-ramp(t,.81,1.46)
        turn = ramp(t,.41,1.37)
        # The shot is composed on the palm. Let heroes vary in build
        # and how far they lean, compensating at the shoulder.
        width = (1.,.92,.86,1.04,1.07,1.2,.85,.88,1.13,.86,1.03,.84,1.11,.89)[self.base]
        self.body.scale.x = width
        self.body.scale.y = .66+.34*width
        self.body.location = (.187+.3*(width-1.),0.,-.047+.016*step*cos(13.*t))
        self.body.rotation_euler = (.06+.029*step*cos(6.5*t),-.03*step*sin(6.5*t),
                                    -2.47+.225*turn+.064*step*cos(6.5*t))
        self.head.rotation_euler = (.148-.035*turn,.022*sin(5*t),.415-.328*turn+.08*cos(self.base*1.2))
        for s, wing in zip((-1.,1.), self.wings):
            wing.rotation_euler.x = -.056+.09*turn+.035*step*cos(6.*t)
            wing.rotation_euler.z = s*(.12-.26*turn)
        for arm in self.arms:
            arm.pose(t,True,casting_arm)
        self.active.wrist.rotation_euler.rotate_axis('Z', -.956)
        self.orb.data.energy = flash*11.
