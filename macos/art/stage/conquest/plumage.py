"""Layered feather vanes for Raven's mantle and Tlaloc's dancing headdress."""
from math import cos, sin, pi, tau
from random import Random

import numpy as np

from blocking import FPS
from brocade import fabric_mesh
from craft import block, bsdf, cord, ellipsoid, link, mix, shader_node, strands, surface
from faces import vertices_to_scalars
from vestments import heraldry
from wardrobe import rgb


def dye(mask,skin):
    # Bind pigment to the skinned face before subdivision. This keeps the
    # chin stripe on the jaw through the inhalation and the alarm take.
    vertices = np.empty((len(mask.data.vertices),3),np.float32)
    mask.data.vertices.foreach_get('co',vertices.ravel())
    x,y,z = vertices.T*1000
    d = np.abs(x)
    def ink(x,w):
        return np.clip((w+4.-np.abs(x))*.196,0.,1.)
    traces = np.maximum(ink(z+23.+.16*(d-42.),4.2),
                        ink(d-(23.+.57*(-z-24.)),4.24)*(z < -24.))
    cheeks = traces*(d>=22.)*(z>-74.)*(y<21.)
    chin = ink(x,4.8)*(z<-86.)*(z>-118.)*(y<2.)
    forehead = ink(x,9.)*(z>10.)*(y<3.)
    vertices_to_scalars(mask,'malachite',np.maximum.reduce([cheeks,chin,forehead]))
    pigment = shader_node(skin,'Attribute',attribute_name='malachite').outputs['Fac']
    base = skin.node_tree.nodes['Principled BSDF'].inputs['Base Color'].links[0].from_socket
    bsdf(skin,'Base Color',mix(skin,base,(.003,.152,.135),pigment))


def vane(root, fabric, rib, rng, length, width, draped):
    t = np.linspace(0.,1.,46)[:,None]
    v = np.linspace(-1.,1.,9)[None,:]
    run = length*t
    curve = length*((-.522 if draped else .351)*t**2+.074*np.sin(t*2.3))
    sway = width*t*t*rng.uniform(-.954,.81)
    w = (np.sin(t*pi)**.54+.006)*(1.27-.68*t)
    x = v*width*w+sway
    y = curve+width*.26*v*v*np.sin(5*t)+.073*x
    cut = np.zeros_like(x)
    for k in range(6):
        notch = rng.randint(9,40)
        i = rng.choice((-1.,1.))
        cut[notch] += .64*(np.maximum(v*i,0.)**1.9)[0]
    x -= (x-sway)*cut
    z = run+width*.63*(v*v)*w*(1.-cut)
    pts = np.stack((x,y,z),axis=2)
    fabric_mesh('Vane',pts,fabric,root,closed=False,thickness=.00056)
    cord('Shaft',[(x,y-.0009,z,1.-.84*i/45.) for i,(x,y,z) in enumerate(pts[:,4])],
         width*.049,rib,root,sides=1,res=1)
    # Fine diagonal barbs catch a different specular than the vane.
    barbs = []
    for j in range(6,44):
        for s in (-1,1):
            barb = pts[j,4+s*np.arange(5)]-(0.,.0009,0.)
            barbs.append([(*p,1.-.14*k) for k,p in enumerate(barb)])
    strands('Barbs',barbs,.00032,rib,root,res=1,sides=0)


class Plumes:
    """Feather shafts pivot in their sockets against elastic resistance."""
    def __init__(self,head,body,take,c):
        self.tips = []
        self.rng = Random(653+c.index)
        self.response = []
        self.c = c
        self.head = head
        self.take = take
        if c.index==12:
            self.fan()
        else:
            self.mantle(body)
        # Three characteristic shaft lengths (longest is most compliant).
        # The crown bears the full change of head angle. The mantle only
        # follows the spine. Velocity at the root drives the relative bend.
        spring = np.array([329.,249.,187.])
        turn = np.zeros(3)
        v = np.zeros_like(turn)
        for j in range(-30,4*take.count):
            time = max(0.,j/(4*FPS))
            p = take.place(time)
            tilt = p.spine.x+(p.neck.x if c.index==12 else 0.)
            if j==-30:
                last = tilt
            motion = (tilt-last)*4*FPS
            pressure = -.0061*p.gust-.0074*motion-.007*sin(time*5.)
            v += ((pressure-turn)*spring-14.2*v-8.4*motion)/(4*FPS)
            turn += v/(4*FPS)
            if j>=0 and j%4==0:
                self.response.append(turn.copy())
            last = tilt
        take.settle(self.response)

    def plume(self,parent,origin,direction,tone,rib,length,width):
        ob = link('Quill',pos=origin,rot=direction,parent=parent)
        vane(ob,tone,rib,self.rng,length,width,self.c.index==1 and parent is not self.head)
        self.tips.append((ob,direction,self.rng.randrange(3),length))

    def fan(self):
        c = self.c
        # The fitted band runs above the eyebrows. Keep its underside
        # clear of the moving eyelids even when the brow furrows.
        ellipsoid('Head piece',(0.,.073,.093),(.114,.121,.076),c.inner,self.head,n=58)
        # A jade mask with a lowered brow between two chased side plates.
        head = self.head
        jade = surface('Greenstone',(.017,.201,.137),.32,.124,grain=140,depth=.0024)
        trim = surface('Patina',(.001,.029,.019),.533)
        mask = link('Storm',parent=head,pos=(0.,-.064,.109),rot=(.193,0.,0.))
        block('Idol',(0.,0.,0.),(.092,.051,.086),jade,mask,.016)
        for i in (-1.,1.):
            ellipsoid('Socket',(i*.023,-.029,.009),(.019,.004,.016),trim,mask,n=14)
            ellipsoid('Inlay',(i*.023,-.032,.009),(.012,.006,.011),c.metal,mask,n=14)
            block('Brow',(i*.024,-.036,.021),(.046,.016,.01),jade,mask,.003,rot=(0.,-i*.29,0.))
            block('Fang',(i*.017,-.031,-.039),(.009,.009,.02),c.gimp,mask,.002)
        block('Jaw',(0.,-.028,-.027),(.059,.015,.016),trim,mask,.004)
        block('Bridge',(0.,-.034,0.),(.016,.023,.03),jade,mask,.003)
        for i in range(-8,9):
            a = pi/8*i
            block('Tablet',(.111*sin(a),.07-.129*cos(a),.079),(.047,.026,.054),
                  c.metal,head,.005,rot=(0.,0.,a))
            block('Tile',(.118*sin(a),.07-.145*cos(a),.079),(.03,.007,.029),
                  jade if i%2 else c.inner,head,.003,rot=(0.,0.,a))
        for s in (-1.,1.):
            heraldry(head,(s*.12,.062,.048),.045,c,s*1.57,rays=9)
        colors = [surface('Iridescence',rgb(k),.33,.28,sheen=.43,grain=186,depth=.00056)
                  for k in (0x016681,0x092c5c,0xaa2317,0xe49020,0x007d61)]
        for layer,count in enumerate((29,22,17)):
            for j in range(count):
                k = j-count//2
                a = 2.6*(k+.3*layer)/count*2.
                color = colors[[0,1,2,1,0,0,3,2,4][(j*3+layer*2+(k%5))%9]]
                self.plume(head,(.098*sin(a),.132-.029*layer,.083+.088*cos(a)),
                           (-.85+.375*layer,a, .39*sin(a)),
                           color,colors[3] if j%5==2 else color,
                           (.244-.048*layer)*(.784+.197*cos(a))*(1.+.16*sin(7*a)),
                           .031+.009*cos(a))

    def mantle(self,body):
        head = self.head
        c = self.c
        # Steel mask above the hairline, beak pointing down between the brows.
        bronze = surface('Black bronze',(.129,.074,.046),.217,.85,grain=100,depth=.00098)
        shade = surface('Violet-black',(.014,.009,.021),.247,.469,grain=106,depth=.00041)
        colors = [surface('Iridescence',rgb(n),.379,.376,sheen=.33,grain=135,depth=.00069)
                  for n in (0x222342,0x2f1d47,0x1b2943,0x3d3a56)]
        line = [(0.,-.061,.122),(0.,-.068,.087),(0.,-.076,.052,.6),(0.,-.05,.023,.05)]
        cord('Bill',line,.017,bronze,head)
        for s in (-1.,1.):
            ellipsoid('Brow',(s*.023,-.05,.094),(.028,.013,.024),shade,head,n=20)
            ellipsoid('Eye',(s*.021,-.062,.086),(.006,.005,.004),c.gimp,head,n=12)
            for i in range(6):
                self.plume(head,(s*.022,-.058+.007*i,.089-.006*i),(-.49,s*(.845+i*.13),.18*s),
                           colors[(i+1)%4],bronze,.134+.018*sin(2.*i),.019)
        for s in (-1.,1.):
            for tier in range(3):
                for i in range(13):
                    a = (.21+i*.218+.043*tier)*s
                    q = abs(sin(a))
                    height = 1.479+.043*tier
                    if self.take.role=='vision':
                        height -= .037*cos(a)**4
                    if self.take.ritual:
                        height -= .03*cos(a)**6
                    origin = (.124*sin(a),.015-.143*cos(a),height)
                    aim = link('Mantle',parent=body,pos=origin,rot=(0.,0.,a))
                    self.plume(aim,(0.,0.,0.),(2.19-.15*q-.174*tier,s*.383,-.15*s),
                               self.rng.choice(colors),colors[3],
                               (.063-.009*tier+.224*q+(.039+.031*q if self.take.ritual else 0.))*self.rng.uniform(.9,1.12),.043+.013*q)

    def pose(self,n):
        bends = self.response[n]
        for ob,(pitch,tilt,yaw),i,length in self.tips:
            delta = bends[i]*length*3.47
            ob.rotation_euler = (pitch+cos(tilt)*delta,tilt,yaw+sin(tilt)*delta)
