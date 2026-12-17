"""Dress and light the same articulated wizard on either side of the chamber."""
import bpy
from math import cos
import numpy as np

from blocking import Take, FIRST_TICK
from craft import camera, lamp, link, project, sky
from player import Lead
from vestments import Bell, Drape, Silks, Skirt, bodice


def view(role, index):
    if role == 'study':
        cam = camera((0.,-7.,1.66),(0.,0.,1.014),62.)
        size = 2.186
    elif role == 'cast':
        cam = camera((-.075,-6.,2.41),(-.075,0.,1.43),62.)
        size = 156/81
    else:
        cam = camera((0.,-6.,1.887),(0.,0.,1.039),62.)
        size = 2.48
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = size
    return cam


def study_light(scene, index):
    scene.view_settings.exposure = -.922
    sky((.06,.08,.117))
    lamp('Blue edge',(-1.,.77,2.45),(.561,.68,1.),137,.77,(0.,0.,1.3))
    gold = (1.,.691,.46) if index==0 else (1.,.681,.446)
    lamp('Gold',(.414,-1.035,2.737),gold,59 if index==0 else 96,.811,(0.,0.,1.26))
    lamp('Bounce',(-1.37,-1.44,1.62),(1.,.733,.547),37,1.15,(0.,0.,1.23))
    lamp('Book',(.49,-.75,1.606),(1.,.673,.466),6.4,.29,(0.,-.051,1.68))
    lamp('Reflected',(.95,.29,1.28),(1.,.74,.383),48,.582,(0.,0.,1.29))
    lamp('Rim on silver',(.58,.018,2.401),(1.,.762,.478),28,.35,(0.,-.07,1.65))
    if index==0:
        lamp('Warm silver',(.361,-.32,1.752),(1.,.57,.41),1.085,.18,(0,0,1.67))
        lamp('Curl light',(.39,-.212,1.634),(1.,.531,.164),5.446,.181,(.2,0,1.48))
        lamp('Floor bounce',(-.774,-.7,.641),(.77,.57,.446),12.,.55,(0,0,.71))
    lamp('Book spill',(.811,-.39,.82),(1.,.62,.279),6.,.371,(0.,0.,1.1))


def defend_light(scene):
    sky((.034,.047,.095))
    lamp('Moon',(-.31,.54,2.8),(.32,.49,1.),123,.75,(0,0,1.35))
    lamp('Torch',(-1.01,-.84,1.56),(1.,.55,.32),35,.81,(0,0,1.21))
    lamp('Skylight',(1.4,-1.46,2.57),(.66,.77,1.),78,.84,(0,0,1.3))


def cast_light(scene, actor):
    sky((.022,.032,.063))
    key = lamp('Cold shafts',(-1.5,.88,2.84),(.18,.27,1.),108,.76,(0,0,1.41))
    fire = lamp('Torch',(.82,.32,2.15),(1.,.46,.16),29,.54,(0,0,1.48))
    fill = lamp('Return',(-.87,-1.52,2.5),(.57,.68,1.),13,.98,(0,0,1.49))
    rim = lamp('Arc',(-.92,.63,1.54),(.073,.27,1.),0.,.29,(0,0,1.38))
    orb = lamp('Fingertip',(.002,.024,-.048),(.048,.217,1.),0,.122,parent=actor.mark)

    def illuminate(strength):
        key.data.energy = 108.+strength*201
        fire.data.energy = 29.+strength*7
        fill.data.energy = 13.-strength*6
        rim.data.energy = 76.*strength
        orb.data.energy = strength*10.
    return illuminate


def discharge(n):
    from edit import ramp
    tick = n*2+FIRST_TICK['cast']
    arc = ramp(tick,132.,178.)*(1.-ramp(tick,284.,297.))
    strike = ramp(tick,183.,192.)*(1.-ramp(tick,286.,296.))
    return min(1.,(.51*arc+.56*strike)*(.91+.13*cos(.51*tick)+.079*cos(.89*tick)))


class Actor:
    def __init__(self,role,index,library):
        take = self.take = Take(role,index)
        c = self.costume = Silks(index,take.build)
        root = self.root = link(c.pattern.name)
        self.body = link('Thorax',parent=root)
        if role=='study':
            root.location.x,root.rotation_euler.z = .034,.583
        elif role=='defend':
            root.rotation_euler.z = .88
        else:
            root.rotation_euler.z = -2.245
            root.location.x = .107
            root.location.z = .0082
        bodice(self.body,c)
        self.skirt = Skirt(root,c,take)
        self.arms = [Bell(side,library,self.body,c,take) for side in (-1,1)]
        self.mark = self.arms[1].mark
        self.cloak = Drape(root,self.body,take,c,self.arms)
        self.player = Lead(self.body,take,c,library)
        self.head = self.player.head
        self.hair = self.player.hair

    def pose(self,n):
        p = self.take.poses[n]
        self.body.location = p.chest()
        self.body.rotation_euler = p.spine
        if self.skirt:
            self.skirt.pose(n)
        self.player.pose(n)
        self.cloak.pose(n)
        for arm in self.arms:
            arm.pose(n)
        bpy.context.view_layer.update()


def build(scene, role, index, library):
    actor = Actor(role,index,library)
    view(role,index)
    if role=='study':
        study_light(scene, index)
    elif role=='defend':
        defend_light(scene)
    else:
        light = cast_light(scene, actor)

    def pose(n):
        actor.pose(n)
        if role=='cast':
            light(discharge(n))
            x,y = project(actor.mark)
            if 40 <= n <= 121 and (abs(192+x*128-214.75) > .24 or abs(44+y*156-91.7) > .24):
                raise ValueError(f'Casting hand missed discharge (wizard {index}, pose {n})')
        if not all(np.isfinite(project(a.wrist)).all() for a in actor.arms):
            raise ValueError(f'Unreachable wrist on {role} {index} {n}')
        return tuple(map(float, project(actor.mark)))
    return pose
