"""Dress and light the same articulated wizard on either side of the chamber."""
import bpy
from math import cos
import numpy as np

from blocking import FIRST_TICK, INVOCATION, LOOK, Take
from craft import camera, grid, lamp, link, project, sky
from player import Lead
from portrait.actor import Bust
from tailoring import CLOTH
from wardrobe import STANDING
from vestments import Bell, Drape, Silks, Skirt, bodice


# Width, aim height, lateral offset and turn for the circular portal.
# Keep the eyes, chin and diadem in the aperture through the entire nod.
CLOSEUP = (
    (.427, 1.653,-.001, .146),    # Merlin
    (.493, 1.655, .001, .142),    # Raven, including both horn tips
    (.361, 1.639, .0, .146),    # Sharee
    (.383, 1.628,-.033,-.463),    # Lo Pan
    (.363, 1.627, .0, .153),    # Jafar
    (.398, 1.633, .0, .143),    # Oberic
    (.394, 1.646, .0, .147),    # Rjak
    (.534, 1.637,-.024,-.143),    # Sss'ra
    (.366, 1.602, .007, .211),    # Tauron
    (.443, 1.639,-.024,-.302),    # Freya
    (.361, 1.609, .001, .138),    # Horus
    (.357, 1.612, .004, .187),    # Ariel
    (.436, 1.722, .001, .158),    # Tlaloc
    (.396, 1.624, .002, .152),    # Kali
)


# Chamber turn and placement in metres. Register the extended fingertip
# with the flash at (214.75, 91.7) in the 320 by 200 game camera. Freya
# stands a little further left to give her second wing room to open.
ATTACK = {
    0: (-1., .1582292, -.0829530),
    1: (-.769, .18019618, -.15187751),
    2: (-.664, .15429385, -.07886214),
    3: (-.957, .16608159, -.12930582),
    4: (-.701, .17134026, -.11854113),
    5: (-.667, .16899270, -.12084482),
    6: (-.746, .15686291, -.06848950),
    7: (-.764, .14234831, -.06623798),
    8: (-.714, .18931248, -.11847041),
    10: (-.922, .13803377, -.14603524),
    11: (-.87, .11788302, -.15743563),
    13: (-.622, .11803711, -.12258188),
    9: (-.729, .16399564, -.04760379),
    12: (-.607, .21276917, -.12127816),
}


# Focal length in mm and vertical shift in gate heights. Register the
# front sole with the paving. Leave room above Tlaloc's centre plume.
BOOK_VIEW = {
    0:(79.3,-.006),1:(79.3,-.023),2:(79.3,-.014),3:(79.3,-.012),4:(79.3,-.016),
    5:(78.4,-.009),6:(79.3,.0),7:(77.6,-.028),8:(79.3,-.012),9:(79.3,-.010),10:(79.3,-.012),
    11:(79.3,-.008),12:(77.45,-.007),13:(79.3,.0),
}


def view(role, index):
    if index in INVOCATION and role in ('study','summon','vortex'):
        if role=='study':
            lens,shift = BOOK_VIEW[index]
        elif role=='vortex':
            lens,shift = 75.1,{0:.021,1:.012,5:.014,7:-.011,11:.022,13:.026}.get(index,.008)
        else:
            lens,shift = 75.1,{0:.019,5:.013,6:.034,7:-.014,11:.019,13:.027}.get(index,.005)
        cam = camera((0.,-4.98,2.442),(0.,0.,1.011),lens)
        cam.data.shift_y = shift
        if role=='vortex':
            # Keep the raised hand to the right of the near brazier.
            cam.data.shift_x = -.121 if index==0 else -.135
        return cam
    if role == 'study':
        cam = camera((0.,-7.,1.66),(0.,0.,1.014),62.)
        size = 2.186
    elif role == 'summon':
        cam = camera((0.,-7.,2.085),(0.,0.,1.027),62.)
        size = 2.293
    elif role == 'vortex':
        size = 2.32
        cam = camera((0.,-7.,1.54),(0.,0.,1.102),62.)
    elif role == 'vision':
        size,level,offset,_ = CLOSEUP[index]
        drop = .038 if index==0 or index in STANDING else .793
        cam = camera((offset,-5.,level-drop),(offset,0.,level),62.)
    elif role == 'cast':
        cam = camera((-.075,-6.,2.41),(-.075,0.,1.43),62.)
        # Give the extended second arm room without moving the point
        # at which the lightning leaves the casting hand.
        framing = {4:.962,5:.948,6:.974,7:.923,8:.954,13:.968}.get(index,1.)
        size = 156/(81*framing)
        cam.data.shift_x = ((64.-22.75)/156.)*(1.-framing)
        cam.data.shift_y = ((47.7-78.)/156.)*(1.-framing)
    else:
        # Keep the same framing through the cut. The train swings out
        # in the recoil, and Kali’s hem travels farther still in the bow.
        offset = -.135 if index==7 else -.051 if index in (5,8,10,12,13) else 0.
        cam = camera((offset,-6.,1.887),(offset,0.,1.039),62.)
        size = 2.48
        if index in (5,6,11,13):
            cam.data.shift_y=.006
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = size
    return cam


def iris(camera):
    """Mask the unused corners of the close-up at the film gate.

    The compositor samples the inner disc exactly. Leave a margin of six
    output pixels for filtering. The matte must never cast onto the face.
    """
    a = np.linspace(0.,np.pi*2,256,endpoint=False)
    size = camera.data.ortho_scale
    pts = [(np.cos(t)*size*r,np.sin(t)*size*r,-.48) for r in (.512,.76) for t in a]
    gate = grid('Aperture',pts,len(a),None,camera,closed=True,smooth=False)
    gate.is_holdout = True
    gate.visible_shadow = False
    gate.visible_diffuse = gate.visible_glossy = gate.visible_transmission = False


def study_light(scene, index, *, book=False):
    scene.view_settings.exposure = -1.09 if book and index in (4,9,11) else -.922
    sky((.06,.08,.117))
    lamp('Blue edge',(-1.,.77,2.45),(.561,.68,1.),(49 if index==0 else 71) if book else 137,.67,(0.,0.,1.3))
    gold = (1.,.691,.46) if index==0 else (1.,.681,.446)
    lamp('Gold',(.414,-1.035,2.737),gold,59 if index==0 else 76 if book else 96,.811,(0.,0.,1.26))
    lamp('Bounce',(-1.37,-1.44,1.62),(1.,.733,.547),21 if index==0 else 28,1.13,(0.,0.,1.23))
    lamp('Book',(.49,-.75,1.606),(1.,.673,.466),6.4,.29,(0.,-.051,1.68))
    lamp('Reflected',(.95,.29,1.28),(1.,.74,.383),27 if book else 48,.582,(0.,0.,1.29))
    lamp('Rim on silver',(.58,.018,2.401),(1.,.762,.478),15 if book else 28,.35,(0.,-.07,1.65))
    if index==0:
        lamp('Warm silver',(.361,-.32,1.752),(1.,.57,.41),1.285,.191,(0,0,1.67))
        key = (.328,-.159,1.615) if book else (.272,-.167,1.629)
        lamp('Curl light',key,(1.,.546,.242),5.78 if book else 3.67,.072,(.2,0,1.48))
        if book:
            scene.cycles.adaptive_threshold = .017
            lamp('Sleeve',(-.51,-1.21,1.51),(1.,.617,.399),4.8,.153,(-.46,-.51,1.29),angle=1.65)
            lamp('Edge',(-.623,.54,1.772),(.644,.698,1.),5.91,.129,(-.249,0.,1.594),angle=1.21)
        lamp('Floor bounce',(-.774,-.7,.641),(.77,.57,.446),12.,.55,(0,0,.71))
        lamp('Palm edge',(1.41,.31,2.28),(.638,.738,1.),12.,.29,(.7,0,1.95))
    if book and index:
        lamp('Paper bounce',(.428,-.478,1.864),(1.,.69,.46),1.23 if index in (2,3,4,8,10,12,13) else .493,.262,(.087,-.09,1.652),angle=1.13)
        lamp('Robe rim',(-.9,.274,1.771),(.673,.719,1.),6.26,.341,(-.291,-.15,1.462),angle=1.17)
    if index:
        lamp('Filigree',(-.755,-1.09,.669),(.886,.764,1.),6.1,.41,(0.,-.29,.51),angle=.94)
        lamp('Silver rim',(-.793,.04,1.817),(.642,.743,1.),2.1,.18,(-.195,0.,1.56),angle=1.39)
    lamp('Book spill',(.811,-.39,.82),(1.,.62,.279),6.,.371,(0.,0.,1.1))


def portrait_light(scene,index):
    """Light the fitted heads from the same side as their paintings.

    A broad key picks up the shape of the cheek. Keep the small reflection
    above the pupil independent of the fill under a headdress.
    """
    at=(0.,-.1,1.66)
    if index in (5,10,11,13):
        scene.view_settings.exposure=-1.399 if index!=5 else -1.215
        sky((.078,.085,.101))
        lamp('Left',(-.469,-.746,2.298),(.98,.833,.726),28.,.467,at)
        lamp('Cool return',(.55,-.84,1.836),(.696,.823,1.),8.13,.411,at)
        # A broader rim keeps the edge of the braids and gold visible
        # without a white streak across the smile as the head turns.
        energy, size = (17.8, .713) if index in (11, 13) else (23.52, .471)
        lamp('Rim',(.404,.45,1.982),(.764,.847,1.),energy,size,at)
        lamp('Gilt',(-.576,.28,2.15),(1.,.711,.421),15.1,.333,at)
        lamp('Book',(-.031,-.52,1.497),(1.,.793,.57),1.19,.542,at)
        lamp('Glint',(-.157,-.666,1.878),(1.,.943,.734),1.21,.065,at)
        if index in (10,11):
            lamp('Meadow',(.076,-.514,1.502),(1.,.773,.586),1.63,.473,at)
        if index==10:
            lamp('Summer sun',(.37,.032,2.368),(1.,.675,.281),21.26,.33,at)
        if index==13:
            lamp('Purple rim',(-.142,.132,2.034),(.711,.422,1.),7.47,.277,at)
        if index==5:
            lamp('Pearl',(.36,-.239,2.079),(.769,.913,1.),5.7,.242,at)
    else:
        scene.view_settings.exposure={2:-1.264,3:-1.269,4:-1.162,8:-1.217}[index]
        sky((.068,.083,.114))
        lamp('Sky',(-.616,-.733,2.14),(1.,.852,.737),22.37,.36,at)
        lamp('Cool return',(.649,-.868,1.864),(.782,.866,1.),7.4,.79,at)
        lamp('Rim',(.424,.3,2.183),(.847,.896,1.),21.37,.493,at)
        lamp('Kicker',(-.412,.172,1.752),(1.,.714,.515),5.64,.2,at)
        lamp('Soft fill',(-.133,-.488,1.631),(.942,.81,.743),1.18,.388,at)
        lamp('Velvet',(-.203,-.263,2.18),(1.,.84,.733),2.89,.332,at)
        lamp('Eye light',(-.167,-.783,1.904),(1.,.949,.849),1.248,.078,at)
        if index in (4,8):
            lamp('Ruby bounce',(.173,-.512,1.44),(1.,.711,.468),1.17,.44,at)
        if index in (2,4):
            lamp('Lid return',(-.054,-.486,1.65),(.98,.794,.581),.93,.31,at)


def vision_light(scene, index):
    """Reflections from the portal, with a small light in the eyes."""
    if index in (2,3,4,5,8,10,11,13):
        return portrait_light(scene,index)
    scene.view_settings.exposure = -1.135 if index==12 else -1.342
    sky((.043,.066,.108))
    at = (0.,-.114,1.655)
    # On Tlaloc the red outer feathers turn face-on to the rim lights.
    # Reduce both rims to preserve the colour of the barbs.
    lamp('Sunset',(-.763,.58,2.261),(1.,.502,.224),43. if index==12 else 66. if index in (6,7) else 229.,.347,at)
    lamp('Candle',(.817,-.577,2.241),(1.,.815,.691),18. if index==0 else 27. if index==9 else 38.,.476,at)
    lamp('Velvet bounce',(-.784,-.91,1.651),(.461,.694,1.),7.,1.14,at)
    lamp('Ice rim',(.99,.771,2.008),(.353,.611,1.),22. if index==12 else 52.,.592,at)
    lamp('Window',(.04,-.614,1.748),(.719,.847,1.),1.41,.086,at)
    # The hand-held light reflected in the eyes reaches under veils.
    if index not in (0,6,7):
        lamp('Skylight',(-.18,-.36,2.21),(.686,.844,1.),3.77,.203,at)
        lamp('Gold flecks',(.286,-.619,2.2),(1.,.733,.454),3.91,.197,at)
    if index==6:
        lamp('Amethyst',(.42,.057,1.89),(.538,.051,1.),28.,.249,at)
        lamp('Taffeta',(.45,-.383,1.64),(.714,.057,1.),6.4,.159,at)
        lamp('Lower folds',(-.357,-.611,1.366),(.667,.733,1.),11.5,.323,at)
        lamp('Lapis',(-.578,.061,1.84),(.153,.431,1.),13.,.416,at)
    if index==7:
        lamp('Muzzle',(-.149,-.669,1.967),(1.,.927,.688),5.38,.291,at)
    if index==12:
        lamp('Lacquer',(-.092,-.56,2.312),(1.,.597,.343),4.1,.134,(0.,-.113,1.81))
        lamp('Red earth',(-.433,-.679,1.648),(1.,.622,.418),6.53,.256,at)
        lamp('Bronze',(-.183,-.381,1.731),(1.,.819,.657),1.51,.119,(0.,-.114,1.682))
    if index==9:
        lamp('Snow',(-.29,-.61,1.666),(.785,.842,1.),4.04,.243,at)
        lamp('Hair light',(.39,-.235,2.152),(1.,.598,.218),29.,.437,at)
    fill = 4.61 if index==0 else 6.9 if index==1 else 1.6
    lamp('Scroll',(-.37,-.719,1.673),(1.,.72,.47),fill,.482,at)
    if index==0:
        lamp('Silver fill',(-.446,-.488,2.112),(1.,.792,.632),19.4,.196,(0.,-.094,1.678))
        lamp('Cheek',(-.41,-.51,1.782),(1.,.745,.617),4.38,.115,(0.,-.094,1.673))
        lamp('Beard',(.38,-.631,1.527),(.838,.843,1.),3.64,.4,(.099,-.094,1.52))
        lamp('Whiskers',(-.27,-.46,1.382),(.793,.845,1.),5.32,.371,(0.,-.16,1.53))
    lamp('Flag',(-1.27,.038,1.78),(1.,.631,.437),13.,.51,at)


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

    # The arc shines back onto the face and chest as the hand opens.
    if actor.take.cast_side<0:
        bounce = lamp('Mantle light',(-1.334,-1.13,1.92),(.073,.201,1.),22.,.74,(0,0,1.36))

    def illuminate(strength):
        key.data.energy = 108.+strength*201
        if actor.take.cast_side<0:
            bounce.data.energy = 22.+strength*89
            fire.data.energy = 27.-strength*16
            fill.data.energy = 20.-strength*11
        else:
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
    def __init__(self,role,index,library,motion=CLOTH):
        # The audience starts at the steady portion of the portal take.
        # Let the hair, headdress and pendants settle through the entrance
        # even though the first visible exposure starts after it.
        talking = role == 'reply'
        if talking:
            role = 'vision'
        take = self.take = Take(role,index)
        self.reply = None
        if talking:
            from portrait.reply import Reply
            self.reply = Reply(take)
        c = self.costume = Silks(index,take.build,take.ritual)
        if take.ritual:
            c.light_needlework(role)
        root = self.root = link(c.pattern.name)
        self.body = link('Thorax',parent=root)
        if role=='study':
            root.location.x,root.rotation_euler.z = (-.018 if index==0 else .034),.458 if index==9 else .583
        elif role=='summon':
            root.location.x,root.rotation_euler.z = (.013,.624)
        elif role=='vortex':
            root.rotation_euler.z = .53
        elif role=='vision':
            root.rotation_euler.z = CLOSEUP[index][3]
        elif role in ('defend', 'surrender'):
            root.rotation_euler.z = .88
        elif take.cast_side<0:
            root.rotation_euler.z,root.location.x,root.location.z = ATTACK[index]
        else:
            root.rotation_euler.z = -2.245
            root.location.x = .107
            root.location.z = .0082
        self.figure = self.outfit = None
        if index in STANDING:
            from anatomy import Figure, Palm
            from raven import Raven
            from freya import Freya
            from tlaloc import Tlaloc
            self.skirt = self.cloak = None
            self.figure = Figure(root,library,c,take)
            self.arms = [Palm(side,library,self.body,c,take) for side in (-1,1)]
            tailor = {1:Raven,9:Freya,12:Tlaloc}.get(index)
            if index==6:
                from ossuary import Shroud
                tailor = Shroud
            if index==7:
                from pinions import Raiment
                tailor = Raiment
            if tailor is None:
                from court import Court
                tailor = Court
            self.outfit = tailor(root,self.body,c,self.figure)
        else:
            self.skirt = Skirt(root,c,take,motion) if role!='vision' else None
            joined = self.skirt is not None and self.skirt.joined
            panels = bodice(self.body, c, role=='vision', joined)
            self.arms = [Bell(side,library,self.body,c,take,self.skirt) for side in (-1,1)]
            self.cloak = None if joined or index==0 else Drape(root,self.body,take,c,self.arms)
        self.mark = self.arms[int(take.cast_side>0)].mark
        if index in (6, 7):
            self.player = Lead(self.body, take, c, library)
        else:
            self.player = Bust(self.body, take, c, library, self.reply)
        if index == 1:
            self.player.drape.parts[0].shoulders(self.figure)
        if index == 8:
            self.outfit.stock.bind(self.player)
        if index == 12:
            self.player.drape.parts[0].shoulders(self.figure, self.outfit.pectoral)
        if isinstance(self.player, Bust) and self.player.continuous:
            from portrait.junction import Contact
            self.player.contact = Contact(self.player, self.figure)
        self.head = self.player.head
        self.hair = self.player.hair
        self.yoke = None
        if index == 0:
            from silver import Yoke
            if self.skirt:
                panels = [self.skirt.coat.surface, *self.skirt.lapels.parts[:2]]
            self.yoke = Yoke(panels)
            if self.skirt:
                # The shoulder is continuous with both bells. Omit the
                # elbows and wrists when they come up in front of the chin.
                from surcoat import SLEEVES, ROWS, RING
                surface = self.skirt.coat.surface
                ids = np.arange(len(surface.data.vertices))
                self.yoke.region[surface] = (ids>=SLEEVES) | ((ids//RING)%ROWS<5)
                if role in ('defend', 'surrender'):
                    arms = ids[:SLEEVES].reshape(2, ROWS, RING)
                    self.yoke.guard[surface] = list(zip((-1, 1), arms[:, 4:].reshape(2, -1)))
            (waves, _), (beard, _) = self.hair.bundles
            waves.shoulder = beard.shoulder = self.yoke
            waves.allowance, beard.allowance = .017, .010
            waves.front = waves.rest[:, 3, 1] < .071
            beard.front = np.ones(len(beard.rest), bool)

    def pose(self,n):
        if self.reply:
            n += LOOK
        p = self.take.poses[n]
        self.body.location = p.chest()
        self.body.rotation_euler = p.spine
        if self.skirt:
            self.skirt.pose(n)
        if self.figure:
            self.figure.pose(n)
            self.outfit.pose(n)
        if self.yoke:
            neck, eye, spin, centre = p.matrices()
            self.yoke.project(neck, eye, self.head.scale.x, fixed=not self.skirt,
                              body=(spin, centre) if self.skirt else None)
        self.player.pose(n)
        if self.cloak:
            self.cloak.pose(n)
        for arm in self.arms:
            arm.pose(n)
        bpy.context.view_layer.update()


def sole_points(actor,side):
    """Contact patch in actor space, including the Draconian's long toes."""
    if actor.take.index==7:
        bpy.context.view_layer.update()
        patch=[]
        foot=actor.outfit.feet[side]
        for part in foot.children_recursive:
            if part.type=='MESH':
                transform=np.asarray(actor.root.matrix_world.inverted()@part.matrix_world)
                verts=np.array([v.co for v in part.data.vertices])
                patch.append(verts@transform[:3,:3].T+transform[:3,3])
        points=np.concatenate(patch)
        return points[points[:,2]<.039]
    fig=actor.figure
    v=fig.frames[0]
    return v[(fig.source[:,0]*side>0.) & (v[:,2]<.039)]


def far_foot(actor):
    """The back foot now lands above the game's foreground shadow pass.

    Project the planted toes and heel onto the floor in actor space.
    A tight contact and softer penumbra follow the actual foot outline.
    """
    return floor_shadow(actor,sole_points(actor,1)[:,:2])


def floor_shadow(actor,sole):
    from scipy.spatial import cKDTree

    lo,hi = sole.min(axis=0)-.189,sole.max(axis=0)+.189
    columns,rows = 53,65
    x,y = np.meshgrid(np.linspace(lo[0],hi[0],columns),np.linspace(lo[1],hi[1],rows))
    floor = np.column_stack((x.ravel(),y.ravel(),np.zeros(x.size)))
    dist,_ = cKDTree(sole).query(floor[:,:2])
    alpha = .507*np.exp(-(dist/.039)**2)+.148*np.exp(-(dist/.099)**2)
    color = np.ones((len(floor),4),dtype=np.float32)
    color[:,:3] -= alpha[:,None]

    mat = bpy.data.materials.new('Contact shadow')
    mat.use_nodes = True
    tree = mat.node_tree
    attr = tree.nodes.new('ShaderNodeVertexColor')
    attr.layer_name = 'Transmission'
    glass = tree.nodes.new('ShaderNodeBsdfTransparent')
    tree.links.new(attr.outputs['Color'],glass.inputs['Color'])
    tree.links.new(glass.outputs[0],tree.nodes['Material Output'].inputs['Surface'])
    shade = grid('Footprint',floor.tolist(),columns,mat,actor.root,smooth=False)
    shade.visible_shadow = shade.visible_diffuse = shade.visible_glossy = shade.visible_transmission = False
    colors = shade.data.color_attributes.new(name=attr.layer_name,type='FLOAT_COLOR',domain='POINT')
    colors.data.foreach_set('color',color.ravel())
    return shade


def build(scene, role, index, library, motion=CLOTH):
    return stage_actor(scene, Actor(role,index,library,motion))


def stage_actor(scene, actor, *, aperture=True):
    role,index = actor.take.role,actor.take.index
    cam = view(role,index)
    if actor.figure and actor.take.ritual:
        far_foot(actor)
        if index==3:
            # The tips of the long coat rest behind the shoes in the
            # perspective shots, above the compositor's foreground band.
            from skirts import Swallowtail
            for panel in actor.outfit.moving:
                if isinstance(panel,Swallowtail):
                    train=panel.points(0).reshape(-1,3)
                    floor_shadow(actor,train[train[:,2]<.029,:2])
    if role=='study':
        study_light(scene, index, book=True)
        if index:
            scene.view_settings.exposure -= .204
            lamp('Face',(.652,-.422,1.802),(1.,.769,.604),1.79,.161,(.079,-.081,1.663),angle=.88)
        # Compensate for the reflected book light on the upturned skin.
        scene.view_settings.exposure -= {2:.13,3:.443,4:.385,5:.934,
                   8:.347,9:.717,10:.586,11:.69,12:.32,13:.719}.get(index,0.)
        if index==0:
            # The centre of the beard catches the leading edge of the column.
            lamp('Narrow book light',(.425,-.504,1.599),(1.,.668,.417),1.55,.147,(.21,-.156,1.49),angle=.83)
            lamp('Beard rim',(.122,.231,1.816),(1.,.772,.613),2.78,.119,(.144,-.023,1.577),angle=.94)
            lamp('Blue catch',(-.421,.179,1.83),(.507,.687,1.),5.77,.091,(-.151,.09,1.558),angle=.92)
            lamp('Hairline',(.302,.073,1.876),(1.,.76,.56),1.48,.07,(.05,-.1,1.78),angle=.74)
            lamp('Cuff',(-.86,-.273,1.695),(1.,.687,.394),6.6,.092,(-.47,-.416,1.438),angle=.88)
    elif role=='summon':
        study_light(scene, index, book=True)
        scene.view_settings.exposure -= .804
        aim = (.019,-.086,1.417)
        lamp('Torch',(-.91,.117,1.85),(1.,.359,.067),111.,.35,aim)
        lamp('Lunette',(.267,.359,2.81),(.144,.488,1.),93.,.88,aim)
        lamp('Circle',(1.279,-.601,.677),(.111,.596,1.),81.,1.32,aim)
        spark = lamp('Palm',(.006,.023,-.056),(.174,.597,1.),0.,.115,parent=actor.mark)
    elif role=='vortex':
        study_light(scene, index)
        # The light should pick up the underside of the chin and cuffs
        # without blowing out the far palm as it rises towards the disc.
        scene.view_settings.exposure -= .259
        lamp('Glacial edge',(1.226,-.421,1.87),(.191,.557,1.),42.,.83,(0,0,1.45))
        lamp('Spiral',(1.092,-1.,.79),(.15,.527,1.),33.,1.12,(.19,0,1.53))
    elif role=='vision':
        if aperture:
            iris(cam)
        vision_light(scene, index)
    elif role in ('defend', 'surrender'):
        defend_light(scene)
    else:
        light = cast_light(scene, actor)

    def pose(n):
        actor.pose(n+actor.take.start)
        if role=='summon':
            from blocking import emergence, FPS
            _, charge, tail = emergence(n/FPS)
            spark.data.energy = (.87+charge*4.6+.9*tail)*(.989+.203*cos(n*.36))
        if role=='cast':
            light(discharge(n))
            x,y = project(actor.mark)
            if 40 <= n <= 121 and (abs(192+x*128-214.75) > .24 or abs(44+y*156-91.7) > .24):
                raise ValueError(f'Casting hand missed discharge (wizard {index}, pose {n})')
        if not all(np.isfinite(project(a.wrist)).all() for a in actor.arms):
            raise ValueError(f'Unreachable wrist on {role} {index} {n}')
        return tuple(map(float, project(actor.head if role == 'vision' else actor.mark)))
    return pose
