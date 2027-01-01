"""Seat the sculpt on the animated neck and bind the expression controls."""
import bpy
from math import atan2, degrees, hypot, radians
from craft import link
from edit import ramp
from faces import template, BASE_HEAD
from tresses import Tresses
from . import dental, planes, structure
from .sitter import Face, NAMES
from .coiffure import Style
from .headdress import Headdress
from .finish import skin
from .optics import Lens, ivory
from .eyebrows import trim
from .junction import JawJoin as Throat, Contact


def sculpt(i, library):
    v, f, e = template(library, BASE_HEAD)
    s = Face(i, v*900+[0., 103.843, -279.034], f, e)
    structure.block(s)
    structure.sculpt(s)
    return s


class Bust:
    def __init__(self, body, take, c, library, reply=None):
        i = self.index = c.index
        self.take, self.costume = take, c
        self.head = head = link(NAMES[i]+' gaze', parent=body)
        self.s = s = sculpt(i, library)
        defending = take.role in ('defend', 'surrender')
        if defending:
            planes.distress(s)
        self.reply = reply
        if reply:
            from .reply import cheek
            cheek(s)
        self.continuous = Contact.continuous(s)
        self.face, self.skin, self.muscles, self.look = skin(s, head, throat=self.continuous)
        self.eyes = [Lens(s, head, side) for side in [-1, 1]]
        if (defending or reply) and i != 9:
            self.bite = dental.Bite(s, head, speaking=bool(reply))
        else:
            self.bite = ivory(s, head)
        self.fibres = trim(s, head, self.look, self.muscles)
        self.throat = None if self.continuous else Throat(body, c, take, c.skin)
        # Match the original head transform for each performance.
        if take.role == 'vision':
            head.scale = (1.168 if i == 0 else 1.098 if i == 9 else 1.075,)*3
        else:
            head.scale = ((1.216 if take.ritual else 1.168) if i == 0 else 1.162 if take.ritual else 1.075,)*3
        self.contact = Contact(self) if self.throat and s.fit else None
        if s.fit:
            self.hair = Style(head, i, self.look, self.muscles, take=take, costume=c)
        else:
            self.hair = Tresses(head, take, c, self.look, self.muscles, speaking=bool(reply))
        self.drape = Headdress(head, take, c, self.look, library) if i else None

    def pose(self, n):
        p = self.take.poses[n]
        self.head.location = p.eyes()
        self.head.rotation_euler = p.neck
        if self.throat:
            self.throat.pose(n)
        if self.drape:
            self.drape.pose(n)
        # Counter the head turn for a steady gaze through the portal.
        if self.take.role == 'vision':
            bpy.context.view_layer.update()
            m = self.head.matrix_world.to_euler()
            a, b = -m.z*56.1, m.x*54.3
            if self.index == 2 and self.reply:
                # During an audience Sharee addresses the person in
                # front of her. Keep the eyes on the visitor through the phrase.
                camera = bpy.context.scene.camera.matrix_world.to_3x3()
                front = self.head.matrix_world.to_quaternion().inverted()@camera.col[2]
                a = degrees(atan2(front.x, -front.y))
                b = degrees(atan2(front.z, hypot(front.x, front.y)))
            elif self.s.fit:
                # Keep the glance from the painting in the apparition.
                a = self.s.fit.gaze-.81*(degrees(m.z)-self.s.fit.yaw)
                a = max(-28., min(28., a))
                # Finish the upward glance after the first blink, as
                # the chin comes up into the light.
                b += self.s.fit.elevation*ramp(n, 10, 25)
        else:
            turn = .158 if self.take.role == 'study' else .17 if self.take.ritual else .183
            a = degrees(turn if self.index == 0 else .109)
            b = degrees(-p.glance+(.016 if self.index == 0 and self.take.role == 'study' else .0))
        self.expression(blink=p.blink, inhale=p.breath, frown=p.frown, sight=a, lift=b)
        if self.reply:
            self.reply.speak(self, n)
        if self.contact:
            self.contact.match(n)
        self.hair.pose(n, self.muscles)

    def expression(self, blink=0., inhale=0., frown=0., sight=0., lift=0.):
        for k, v in {'blink': blink, 'open': inhale*.52, 'anger': frown*.34, 'raise': inhale*.45}.items():
            self.muscles[k].value = v
        if 'corners' in self.muscles:
            self.muscles['corners'].value = self.muscles['open'].value
        if 'distress' in self.muscles:
            self.muscles['distress'].value = min(1., .281+.864*frown+.19*inhale)
        if self.bite:
            self.bite.pose(self.muscles['open'].value)
        for key, name in self.fibres:
            key.value = self.muscles[name].value
        for eye in self.eyes:
            converge = .032 if self.s.fit else self.s.of(.021, .018, .079, .022)
            pitch = .048 if self.s.fit else self.s.of(.084, .082, .058, .074)
            if self.index == 2 and self.reply:
                converge, pitch = .012, .033
            eye.aim(radians(sight)*(.93 if self.index == 9 else .97)-eye.side*converge, radians(lift)+pitch)
