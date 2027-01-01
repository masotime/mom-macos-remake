"""The same portrait meshes for the tower, ridge and siege cameras.

This module is imported after the scene builders. The portrait workshop
uses the camera, rigging primitives and mesh reader in this directory.
"""
from pathlib import Path
import sys

import numpy as np

stage = str(Path(__file__).resolve().parents[2]/'art/stage/conquest')
if stage not in sys.path:
    sys.path.insert(0, stage)

from craft import lathe, surface
from portrait import dental, whiskers
from portrait.actor import sculpt
from portrait.coiffure import Style
from portrait.eyebrows import trim
from portrait.finish import skin
from portrait.optics import Lens
from portrait.sitter import g, gate
import tresses


def crowns(upper, lower, enamel):
    """Seat the arches on each side of the challenger's lip seam."""
    dental.arches(upper, lower, [enamel]*4, 1.043, 3.46, -2.45, .0089)


class Speaker:
    def __init__(self, root, library, index):
        s = sculpt(index, library)
        if index == 0:
            from portrait.reply import cheek
            cheek(s)
            # Merlin rounds the lips more strongly during the invocation.
            # Keep that reach at the centre while easing the corners to
            # avoid doubling back through the inside of the cheek.
            corners = gate(abs(s.p[:, 0]), 8., 21.)
            s.keys['round'] *= 1.-.49*corners[:, None]
        if index == 8:
            # The threatening dialogue calls for a deliberate compression
            # between the eyebrows, independent of the spoken syllables.
            x, y, z = s.p.T
            # On a rounded vowel the outer lip comes forward. The inside
            # of the cheek must stay outside the canines and premolars.
            behind = gate(y+23.6-.019*x*x, 0., 9.)
            s.keys['round'][:, 0] *= 1.-.92*behind
            s.keys['round'][:, 1] *= 1.-.22*behind
            s.keys['seal'] *= .16
            front = gate(y, 17., -4.)
            inner = g(abs(x), 15., 11.2)*g(z, 14., 8.1)*front
            outer = g(abs(x), 39., 17.8)*g(z, 21., 8.4)*front
            s.keys['gather'] = np.column_stack((-1.7*np.sign(x)*inner, -1.8*inner, -2.34*inner))
            s.keys['arch'] = np.column_stack((np.sign(x)*outer, -.14*outer, 2.66*outer))
            s.keys['narrow'] = s.keys['blink']*.72
            # Lift the upper lids in surprise. The inner and outer corners
            # stay attached. Pull down through the entire chin on the shout.
            s.keys['alarm'] -= s.keys['blink']*.453
            move = s.keys['open']
            down = gate(-move[:, 2], 0., 15.2)
            # The corners descend about half as far as the chin. Gradually
            # blend the lower roll into this arc to keep the aperture oval.
            rim = g(z, s.seam-3., 12.)*gate(y, 10., -12.)
            corner = gate(abs(x), 4., 29.)*rim
            move[:, 2] -= (8.85-12.4*corner)*down
            move[:, 2] -= 4.1*corner*(1.-down)
            move[:, 0] -= 2.14*np.sign(x)*corner
            move[:, 1] += 1.4*down
        self.face, self.skin, self.muscle, self.look = skin(s, root)
        self.eyes = [Lens(s, root, side) for side in (-1, 1)]
        self.fibres = trim(s, root, self.look, self.muscle)
        self.elder = index == 0
        if self.elder:
            self.silver(root)
            self.bite = dental.Bite(s, root, speaking=True)
            throat = surface('Warm ochre', (.371, .154, .08), .558, grain=177, depth=.00023)
            lathe('Throat', (0., .067, 0.), [(-.189, .074, .081), (-.157, .063, .068),
                  (-.119, .061, .062), (-.081, .062, .058), (-.036, .053, .046)], throat, root)
        else:
            self.hair = Style(root, index, self.look, self.muscle)
            skin_mat = surface('Throat', (.234, .089, .038), .617, grain=173, depth=.00037)
            lathe('Throat', (0., .047, 0.), [(-.189, .066, .072), (-.124, .059, .061),
                  (-.092, .052, .057), (-.064, .046, .037), (-.031, .041, .038)], skin_mat, root)

    def silver(self, root):
        """Part Merlin's upper beard at the line of the speaking lips."""
        look = self.look
        m = tresses.lustre('Upper lip • pearl', (.946, .832, .743))
        guides, self.flare = whiskers.speaking(look)
        self.upper = tresses.Groom('Moustache', root, m, guides, 87, 23, 1.64, 3.71, .116, 16.1)
        self.weights = tresses.root_weights(self.upper, self.muscle)

    def pose(self, rx, rz):
        for key, name in self.fibres:
            key.value = self.muscle[name].value
        for eye in self.eyes:
            roll = .021 if self.elder else .032
            pitch = .084 if self.elder else .048
            eye.aim(.97*rz-eye.side*roll, pitch-rx)
        if self.elder:
            offset = sum(self.muscle[k].value*w for k, w in self.weights.items())
            lift = min(.286, .036+self.muscle['open'].value*.556+self.muscle['sneer'].value*.137)
            self.upper.set_guide(self.upper.rest+offset+.001*self.flare*lift)
        else:
            self.hair.pose(0, self.muscle)
