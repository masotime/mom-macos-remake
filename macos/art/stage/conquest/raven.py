"""Raven's winter hide, bison horns, ochre leggings and cheek paint."""
from math import pi,tau
from random import Random

import bpy
import numpy as np

from brocade import Loom
from craft import (bsdf, cord, ellipsoid, grid, link, mix, paint, rgb_ramp,
                   shader_node, subdiv, surface, variation)
from faces import vertices_to_scalars
from plumage import vane
from regalia import Bands, Fleece, Panel, Sash, path, spring, tube
from tresses import lustre


def paint_face(mask, skin):
    """Paint in neutral cheek coordinates. The pigment follows the skin,
    including the nose, in the jaw, blink and compression shape keys.
    """
    v = np.empty((len(mask.data.vertices),3),np.float32)
    mask.data.vertices.foreach_get('co',v.ravel())
    x,y,z = v.T
    plane = np.column_stack((abs(x)*10.,1.+z*10.,np.zeros_like(x)))
    plane[y>.032,0] = 2.
    attr = mask.data.attributes.new('cheeks','FLOAT_VECTOR','POINT')
    attr.data.foreach_set('vector',plane.astype(np.float32).ravel())
    loom = Loom(100,100,9)
    loom.stitch([(-3,85),(14,83),(32,76),(43,78),(61,87),(65,85),(47,72),
                 (35,68),(12,76),(-3,76)])
    loom.stitch([(63,87),(25,71),(42,57),(53,52),(38,69),(54,78)],silk=True)
    cloth = bpy.data.images.new('Earth and chalk',width=900,height=900,alpha=False,is_data=True)
    tex = np.ones((900,900,4),np.float32)
    tex[:,:,0] = loom.work/255.
    tex[:,:,1] = loom.dye/255.
    cloth.pixels.foreach_set(tex.ravel())
    cloth.update()
    uv = shader_node(skin,'Attribute',attribute_name='cheeks').outputs['Vector']
    stencil = shader_node(skin,'TexImage',image=cloth,extension='CLIP')
    # Break the painted edges slightly in the same rest coordinates.
    warp = shader_node(skin,'TexNoise')
    warp.inputs['Scale'].default_value = 29.
    paint(skin,warp.inputs[0],uv)
    paint(skin,stencil.inputs[0],mix(skin,uv,warp.outputs['Color'],.015,'ADD'))
    channels = shader_node(skin,'SeparateColor')
    paint(skin,channels.inputs[0],stencil.outputs['Color'])
    black,white = channels.outputs[:2]
    base = skin.node_tree.nodes['Principled BSDF'].inputs['Base Color'].links[0].from_socket
    earth = mix(skin,base,(.029,.012,.006),black)
    chalk = rgb_ramp(skin,variation(skin,67,4,uv),[(.22,(.48,.402,.335)),(.68,(1.,.94,.87))])
    bsdf(skin,'Base Color',mix(skin,earth,chalk,white))


def horn(parent,side):
    """Continuous ridged sheath, curving outwards and upwards to a worn tip."""
    root = surface('Horn',(.031,.012,.008),.412,grain=136,depth=.00029)
    p = path([(side*x,y,z) for x,y,z in ((.054,.036,.086),(.087,.025,.088),
             (.112,.021,.098),(.128,.023,.116),(.134,.03,.134),(.135,.041,.148))],55)
    t = np.linspace(0.,1.,len(p))
    r = .024*(1.12-t**1.41)*(1.+.008*np.cos(104.*t))
    r[-1] = .00016
    horn = subdiv(grid('Bison horn',tube(p,r,32).reshape(-1,3),32,root,parent,closed=True),1)
    vertices_to_scalars(horn,'polish',np.repeat(t,32))
    worn = shader_node(root,'Attribute',attribute_name='polish').outputs['Fac']
    bsdf(root,'Base Color',rgb_ramp(root,worn,[(0.,(.078,.032,.013)),(.58,(.014,.006,.004)),
                                                  (.89,(.067,.033,.015)),(1.,(.279,.155,.056))]))


class Pelt:
    """The cap is fitted to the skull. The split ends lag after a head turn."""
    def __init__(self,head,take):
        self.tails = []
        self.quills = []
        rng = Random(478)
        self.response = spring(take,[[-p.neck.x-p.spine.x+.012*p.gust,
                                     -.34*p.neck.z-.011*p.gust] for p in take.poses])
        hide = surface('White hide',(.679,.619,.555),.91,sheen=.31,grain=124,depth=.0014)
        silver = lustre('Silver',(.972,.945,.892))
        k = np.linspace(.006,1.,31)[:,None]
        a = -np.arange(88)[None,:]*tau/88
        back = .5+.5*np.sin(a)
        theta = k*(1.91+.63*back)
        folds = 1.+.031*np.cos(11*a+4*k)+.027*np.cos(17*a+2*k)+.016*np.cos(23*a-3*k)
        x = .097*np.cos(a)*np.sin(theta)*folds
        y = .071+.115*np.sin(a)*np.sin(theta)*folds
        z = .066+.073*np.cos(theta)*folds-.032*back**2*k**2
        cap = np.stack([x,y,z],axis=2)
        subdiv(grid('Bison hide',cap.reshape(-1,3),88,hide,head,closed=True),1)
        Fleece(head,silver,cap,8750,.027,.00031,53)
        # A shaggy brow hanging over both temples.
        for side in (-1.,1.):
            horn(head,side)
            anchor = link('Pelt fall',pos=(side*.087,.022,.061),parent=head)
            for i,(offset,depth,end,h,r) in enumerate((
                    (-.001,-.002,.014,.26,.013),(.008,.011,.066,.288,.014),
                    (.007,.048,.119,.249,.017),(-.007,.098,.073,.222,.029),
                    (-.043,.129,.023,.229,.039),(-.077,.126,-.018,.232,.04))):
                u = np.linspace(0.,1.,29)
                x = side*(offset+end*u**1.66+.004*np.sin(7.*u+i*2.)-.003*np.cos(9.*u))
                y = depth+(.036 if i>2 else -.094)*u**1.37+.009*np.cos(6.*u+.4*i)
                p = np.column_stack([x,y,-h*u])
                radius = r*(1.11-.42*u+.083*np.cos(14.*u+i))*(1.-.95*u**12)*(1.-.85*(1.-u)**9)
                form = tube(p,radius,24,.86)
                subdiv(grid('Split hide',form.reshape(-1,3),24,hide,anchor,closed=True),1)
                Fleece(anchor,silver,form,1080,.016,.00032,407+i)
            self.tails.append((anchor,side))
            for j in range(2):
                quill = link('Eagle feather',pos=(side*.069,.146,-.021),parent=head)
                eagle(quill,rng,.246-.023*j,.022,False)
                self.quills.append((quill,side,j))

    def pose(self,n):
        pitch,yaw = self.response[n]
        for quill,side,j in self.quills:
            quill.rotation_euler = (3.39+.71*pitch,-side*(.601+.287*j),side*.159+yaw*.15)
        for anchor,side in self.tails:
            anchor.rotation_euler = (pitch*.83,.21*yaw,.19*yaw*side)


def leggings(figure):
    hide = surface('Ochre buckskin',(.562,.239,.024),.72,grain=161,depth=.00085)
    x,y,z = figure.source.T
    # A narrow green seam on the outside of each leg.
    seam = np.interp(z,[.09,.28,.46,.72,.941],[.045,.048,.006,-.024,-.031])
    edge = np.interp(z,[.09,.28,.46,.72,.941],[.18,.167,.13,.102,.11])
    d = np.where(abs(x)>edge,np.abs(y-seam),.2)
    vertices_to_scalars(figure.skin,'seam',d)
    line = shader_node(hide,'Attribute',attribute_name='seam').outputs['Fac']
    color = rgb_ramp(hide,line,[(.014,(.012,.169,.042)),(.018,(.008,.107,.031)),
                                 (.02,(.303,.083,.007)),(.022,(.624,.296,.033))])
    vertices_to_scalars(figure.skin,'height',z)
    height = shader_node(hide,'Attribute',attribute_name='height').outputs['Fac']
    hem = rgb_ramp(hide,height,[(.103,(.46,.26,.098)),(.109,(.39,.21,.062)),(.111,(1.,.88,.75)),
                                (.114,(.53,.332,.164)),(.116,(1.,)*3)])
    dye = mix(hide,color,variation(hide,66.,4),.58,'MULTIPLY')
    bsdf(hide,'Base Color',mix(hide,dye,hem,1.,'MULTIPLY'))
    f = [(.091<z[list(face)].mean()<.922 and abs(x[list(face)].mean())<.27)
         for face in figure.faces]
    figure.skin.data.materials.append(hide)
    figure.skin.data.polygons.foreach_set('material_index',np.asarray(f,np.int32))


def necklet(parent,gold):
    green = surface('Seed beads',(.036,.249,.043),.38)
    white = surface('Shell',(.84,.693,.423),.27,.193,grain=87,depth=.0003)
    for i in range(5):
        for a in np.linspace(0.,tau,89,endpoint=False):
            front = max(0.,-np.sin(a))
            p = ((.088-.001*i)*np.cos(a),.005+(.102-.002*i)*np.sin(a),
                 1.535+.0077*i-.017*front)
            ellipsoid('Bead',p,(.00435,)*3,gold if i in (0,4) else green,parent,n=8)
    for side in (-1,1):
        cord('Thong',[(side*.082,.005,1.556),(side*.084,-.073,1.53),
                      (side*.054,-.115,1.515),(0.,-.143,1.49)],.003,gold,parent)
    pendant = link('Pale disk',pos=(0.,-.143,1.456),rot=(.22,0.,0.),parent=parent)
    ellipsoid('Pale disk',(0.,0.,0.),(.047,.012,.052),white,pendant,n=42)
    cord('Lip',[(.043*np.cos(a),-.005,.048*np.sin(a)) for a in np.linspace(0,tau,61)],.0018,gold,pendant)


def eagle(parent,rng,length,width,tipped):
    """Two-tone feather with a narrow pale shaft, hanging from a leather tie."""
    feather = surface('Eagle',(.76,.607,.439),.59,sheen=.12,grain=146,depth=.0003)
    ivory = surface('Quill',(.843,.722,.558),.612)
    vane(parent,feather,ivory,rng,length,width,False)
    uv = shader_node(feather,'TexCoord').outputs['UV']
    split = shader_node(feather,'SeparateXYZ')
    paint(feather,split.inputs[0],uv)
    if tipped:
        shade = rgb_ramp(feather,split.outputs[1],[(.53,(.899,.863,.775)),(.61,(.593,.011,.003))])
    else:
        shade = rgb_ramp(feather,split.outputs[0],[(.07,(.717,.565,.389)),(.32,(.261,.126,.048)),
                                                     (.61,(.087,.034,.014)),(.848,(.871,.792,.624))])
    bsdf(feather,'Base Color',mix(feather,shade,variation(feather,37.,4,uv),.51,'MULTIPLY'))


class Raven:
    """A checked white apron, beadwork and two pairs of arm plumes."""
    def __init__(self,root,body,c,figure):
        gold = surface('Brass',(.862,.43,.062),.341,.657,grain=176,depth=.00051)
        blue = surface('Cobalt belt',(.018,.031,.274),.514,grain=168,depth=.0005)
        pale = surface('Braid',(.726,.672,.554),.71)
        leggings(figure)
        necklet(body,gold)
        sash = Sash(body,figure,blue,gold)
        loom = Loom(192,384,3)
        for j in range(3):
            for i in range(8):
                if (j+i)%2==0:
                    loom.band(i*24,384-28-j*19,24*(i+1),384-9-j*19,silk=True)
        for y in (3,69,74):
            loom.band(0,381-y,192,384-y,silk=True)
        cloth = loom.shader('Checked cotton',(.732,.663,.506),(.015,.027,.181),(.466,.241,.052))
        self.parts = [
            sash,
            Panel(root,figure,sash,cloth,pale,width=.113,drop=.457,y=.124,level=1.064),
            Panel(root,figure,sash,blue,blue,width=.112,drop=.336,y=.131,level=1.052,back=True),
        ]
        self.drops = []
        self.tilt = spring(figure.take,[p.gust for p in figure.take.poses])
        rng = Random(478)
        for side in (-1.,1.):
            band = Bands(root,figure,side,True,[(.231,.286,.055,gold),(.234,.242,.057,c.gimp),
                                               (.274,.283,.057,c.gimp)])
            wrist = Bands(root,figure,side,False,[(.259,.301,.036,blue),(.266,.28,.039,gold)])
            self.parts.extend([band,wrist])
            a,b = band.endpoints.transpose(1,0,2)
            direction = (b-a)/.342
            down = -np.array([0.,0.,1.])+direction[:,2:]*direction
            down /= np.linalg.norm(down,axis=1,keepdims=True)
            # Tie both vanes to one knot on the underside of the armlet.
            # The short stand-off leaves room for the bent forearm when
            # he shields his face. Both sockets swing together in the bow.
            cord('Knot',[(.053,0.,.25),(.083,0.,.25)],.004,blue,band.body)
            line = a+.25*direction+.083*down
            drop = link('Tie',parent=root)
            self.drops.append((drop,line,spring(figure.take,line)-line,side))
            for j in range(2):
                socket = ((2*j-1)*side*.012,(1-2*j)*.009,-.013)
                cord('Thong',[(0.,0.,0.),socket],.0024,blue,drop)
                feather = link('Eagle tip',pos=socket,rot=(pi,side*(-.224 if j else .206),-.32),parent=drop)
                eagle(feather,rng,.12+.014*j,.027,True)

    def pose(self,n):
        for piece in self.parts:
            piece.pose(n)
        self.swing(n)

    def swing(self,n):
        for ob,point,lag,side in self.drops:
            dx,dy = .49*np.tanh(lag[n,:2]*8.)
            ob.location = point[n]
            ob.rotation_euler = (.14+.072*self.tilt[n]+dy,side*.077+.056*self.tilt[n]-dx,0.)
