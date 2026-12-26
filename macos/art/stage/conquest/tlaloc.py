"""Tlaloc's lacquer crown, feather drops and carved skull pectoral."""
from math import cos, pi, sin, tau
from random import Random

from mathutils import Matrix
import numpy as np

from anatomy import smooth, turn
from brocade import Loom, fabric_mesh, fit
from craft import (bsdf, cord, ellipsoid, grid, lathe, link, mesh, mix, rgb_ramp,
                   shader_node, subdiv, surface, variation)
from drape import unit
from faces import template, vertices_to_scalars
from plumage import vane
from regalia import Bands, Wrap, contour, contour_edges, spring, waist


def knife(palm):
    """Tlaloc holds the point down in the three outstretched poses."""
    # X follows the grip from the little finger towards the thumb.
    # Wrap each finger in an arc about that common axis.
    rest = np.array([tuple(p.co) for p in palm.hand.data.shape_keys.key_blocks['Rest'].data])
    x,y,z = rest.T
    thumb = smooth((x-.036-.012*smooth((-z-.064)/.027))/.025)*smooth((z+.13)/.022)
    fold = np.maximum(0.,-z-.079)
    reach = smooth(fold/.101)
    curl = fold/.031
    # Bring the four splayed digits together, keeping their widths.
    flex = smooth((-z-.076)/.052)
    taper = np.clip((-z-.106)/.066,0.,1.)
    rays = np.array([-.034,-.012,.012,.036])+taper[:,None]*[-.02,-.001,.004,.017]
    digit = np.argmin(abs(x[:,None]-rays),axis=1)
    axis = rays[np.arange(len(x)),digit]
    centre = np.array([-.033,-.0125,.0095,.033])[digit]
    r = .033-y
    r += flex*(.024+1.19*(.012*reach**2-y)-r)
    r = np.maximum(.0125,r)
    hand = rest.copy()
    hand[:,0] += flex*(centre+1.088*(x-axis)-x)
    hand[:,1] = .033-r*np.cos(curl)
    hand[:,2] += fold-r*np.sin(curl)

    # Oppose the thumb across the first knuckle.
    a = x-.045
    b = z+.038
    u = .536*a-.844*b
    v = .844*a+.536*b
    w = y-.018-.077*u
    radius, start = .031,.622
    angle = start+u*.881/radius
    sn,cs = np.sin(angle),np.cos(angle)
    tip = np.column_stack((.045+radius*(sn-np.sin(start))+.473*v*cs-w*sn,
                           .025+radius*(np.cos(start)-cs)+.473*v*sn+w*cs,
                           -.038-.473*u+.881*v))
    hand += thumb[:,None]*(tip-hand)
    for pt,co in zip(palm.curl.data,hand):
        pt.co = co

    hilt = link('Ritual knife',pos=(0.,.033,-.079),rot=(0.,pi/2,0.),parent=palm.wrist)
    stone = surface('Knapped flint',(.167,.188,.202),.267,.359,grain=203,depth=.00046)
    binding = surface('Bound grip',(.11,.032,.012),.612,grain=215,depth=.00057)
    lathe('Grip',(0,0,0),[(-.056,.0122),(-.006,.0122),(.006,.0142),
          (.037,.0142),(.051,.0118),(.071,.0118)],binding,hilt,n=24)
    lathe('Carved cap',(0,0,0),[(.066,.011),(.074,.017),(.079,.019),(.091,.012),
          (.095,.004),(.095,.001)],stone,hilt,n=10)
    for z0 in (-.053,.071):
        lathe('Winding',(0,0,z0),[(-.005,.011),(-.004,.013),(.005,.013),(.006,.011)],
              stone,hilt,n=16)
    # Diamond section, wider at the heel. Chipped planes catch the rim light.
    blade = []
    for height,width in [(-.163,.00035),(-.14,.011),(-.089,.022),(-.063,.021),(-.051,.011)]:
        blade.extend([(width*u,width*w,height) for u,w in
                      [(0.,-.37),(.72,-.159),(1.,0.),(.81,.209),(0.,.37),
                       (-.694,.162),(-1.,0.),(-.83,-.18)]])
    grid('Stone point',blade,8,stone,hilt,closed=True,smooth=False)
    return hilt


def lacquer(head,red,navy,gold):
    """Peaked front, chased gold edge and a narrow blue band above the eyes."""
    def depth(x,z):
        return -.059+.076*(np.abs(x)/.091)**1.58+.041*z

    def plate(name,layer,mat):
        ob = fabric_mesh(name,layer,mat,head,closed=False,thickness=.006,smooth=0)
        edge = ob.modifiers.new('Rolled edge','BEVEL')
        edge.width = .0013
        edge.segments = 3
        return ob

    # The ridged front plate has a slightly convex section. A swept cap
    # closes the crown behind it, from the brow to the back of the head.
    t = np.linspace(-1.,1.,79)[None,:]
    h = np.linspace(0.,1.,32)[:,None]
    x = t*.083
    base = .016+.006*t*t
    height = .15-1.31*np.maximum(0.,np.abs(x)-.024)
    z = base+(height-base)*h
    plate('Cinnabar',np.stack([x+0.*z,depth(x,z),z],axis=-1),red)
    z = base-.001+h*.014
    plate('Indigo band',np.stack([x+0.*z,depth(x,z)-.0035,z],axis=-1),navy)
    c = np.linspace(.001,1.,29)[:,None]*pi/2
    a = (pi/2-np.arange(88)*tau/88)[None,:]
    x = .091*np.sin(c)*np.cos(a)
    y = .07+.117*np.sin(c)*np.sin(a)
    z = .043+.101*np.cos(c)-.047*np.sin(c)**3*(.5+.5*np.sin(a))
    subdiv(grid('Casque',np.stack([x,y,z],axis=2).reshape(-1,3),88,red,head,closed=True),1)
    # Both borders turn at mitred corners. The long lower ends pass
    # behind the round ear ornaments, hiding the edges of the skull cap.
    for inset,width,offset,metal in ((0.,.005,.007,navy),(.004,.014,.009,gold)):
        rows = []
        for w in (inset,inset+width):
            p = np.array([[-.092+w,-.023],[-.092+w,.085-.33*w],[-.031+.48*w,.165-w],
                          [.031-.48*w,.165-w],[.092-w,.085-.33*w],[.092-w,-.023]])
            path = np.vstack([np.linspace(a,b,23,endpoint=False) for a,b in zip(p,p[1:])]+[p[-1]])
            x,z = path.T
            rows.append(np.stack([x,depth(x,z)-offset,z],axis=1))
        plate('Rim',np.stack(rows),metal)


def headdress(fan):
    """Separate the high blue shafts, trailing red plumes and hanging green feathers."""
    head = fan.head
    red = surface('Lacquer',(.438,.002,.001),.216,.491,grain=166,depth=.00017,glow=.048)
    gold = surface('Gilt',(1.,.372,.004),.31,.524,grain=158,depth=.00021,glow=.119)
    navy = surface('Indigo',(.004,.012,.076),.282,.26)
    blue = surface('Lapis',(.002,.013,.258),.288,.349,grain=127,depth=.00018,glow=.096)
    lacquer(head,red,navy,gold)
    colors = [surface('Vane',color,.387,.215,sheen=.266,grain=136,depth=.00033,glow=.047)
              for color in ((.004,.016,.252),(.006,.054,.518),(.572,.016,.007),
                            (.262,.004,.001),(.004,.087,.007),(.009,.214,.011),(.061,.352,.006))]
    close = fan.take.role=='vision'
    # Set the temple pieces into the curved sides of the cap. A dark
    # lining continues down over the ear behind the blue stones.
    a = np.linspace(-.46,pi+.46,67)[None,:]
    f = np.linspace(0.,1.,16)[:,None]
    depth = .078+.011*np.sin(pi*f)
    x = depth*np.cos(a)
    y = .072+depth*1.196*np.sin(a)
    z = .076-.147*f-.047*np.maximum(0.,np.sin(a))
    fabric_mesh('Lining',np.stack([x,y,z],axis=2),navy,head,closed=False,thickness=.009)
    drops = []
    for side in (-1.,1.):
        # The blue and red flights are laid back along the head. Their
        # tips part in elevation when seen from the other side of the room.
        # In the portal, fan the red row behind the blue so both show
        # above the green lining even as the round mask clips the tips.
        for j in range(6):
            origin = (side*(.028+.006*j),.125-.007*j,.098-.007*j)
            direction = (-.857-.056*j,side*(.616+.116*j),-side*.141) if close else (
                -.635-.049*j,side*(.223+.103*j),-side*(.217+.027*j))
            fan.plume(head,origin,direction,colors[j%2],colors[0],
                      (.206-.01*j if close else .279-.019*j),.023,.108)
        for j in range(5):
            direction = (-.731-.023*j,side*(.936-.101*j),-side*.088) if close else (
                -.983-.053*j,side*(.211+.107*j),-side*(.139+.049*j))
            root = (side*.037,.193,.111+.003*j) if close else (side*.036,.153,.102-.012*j)
            fan.plume(head,root,direction,
                      colors[2+j%2],colors[3],(.221-.014*j if close else .368-.013*j),
                      .023,.141 if close else .396)
        for j in range(12):
            angle = .083+j*.151
            origin = (side*.068*sin(angle),.039,.054+.069*cos(angle))
            fan.plume(head,origin,(-.437,side*angle,0.),colors[4+j%3],colors[5],
                      .072+.015*sin(j*1.84),.017,.182)
        cap = link('Ear post',pos=(side*.086,-.016,-.019),rot=(0.,0.,side*.523),parent=head)
        ellipsoid('Bezel',(0.,0.,0.),(.021,.014,.024),red,cap)
        ellipsoid('Lapis',(0.,-.007,0.),(.017,.01,.021),blue,cap)
        fall = link('Quetzal fringe',pos=(side*.083,.002,-.014),parent=head)
        # Four overlapping tiers swing as one at the post. Blades have
        # distinct lengths and tips so the green contour opens in profile.
        for row in range(4):
            for j in range(6):
                angle = (j-2.5)*.15
                pos = (side*(.003+.002*row),.003+.010*row,-.039*row)
                h = .072+.012*row+.008*cos(j*2.1)
                pivot = link('Fringe',pos=pos,rot=(pi+.15,-side*(angle+.185),-.24*side),parent=fall)
                vane(pivot,colors[4+(j+row)%3],colors[4],fan.rng,h,.0175,False,arch=-.179)
        for j in range(7):
            origin = (side*.079,.011+.019*j,.019+.002*j)
            pivot = link('Side',pos=origin,rot=(3.331,-side*.179,.218*side),parent=head)
            vane(pivot,colors[4+j%3],colors[4],fan.rng,.127,.022,False,arch=-.213)
        turns = spring(fan.take,[[-p.neck.x-p.spine.x+.032*p.gust,
                -side*.071+.011*p.gust-.41*p.neck.y,-.16*p.neck.z] for p in fan.take.poses])
        drops.append((fall,turns))
    # Stagger the coverts across the nape. They sit under the long red
    # shafts in the reverse shot and close the gap behind the side drops.
    for tier in range(2):
        for j in range(17):
            angle = (j-8+.53*tier)*.158
            pos = (.094*sin(angle),.071+.108*cos(angle),.067-.047*tier)
            pivot = link('Nape',pos=pos,rot=(3.412,-.277*sin(angle),-angle),parent=head)
            vane(pivot,colors[4+(j+2*tier)%3],colors[4],fan.rng,
                 .111+.012*tier+.007*sin(1.7*j),.019,False,arch=-.017)
    return drops


def skull(library,parent):
    """Flatten the CC0 skull into carved bone, with dark inlaid sockets."""
    v,faces,_ = template(library,'Skull - Realistic')
    x,y,z = v.T*1000
    socket = np.square((np.abs(x)-33.)/19.4)+np.square((z-8.)/17.4)
    dark = smooth((y+62.)/18.)*smooth((1.74-socket)/.78)
    nose = smooth((y+75.)/17.)*smooth((16.-np.abs(x))/6.)*smooth((-z-1.)/13.)*smooth((z+39.)/7.)
    pigment = np.maximum(dark,nose)
    bone = surface('Ivory',(.858,.758,.531),.483,grain=155,depth=.00044)
    points = v*[1.47,.392,.955]+[0.,0.,-.017]
    badge = subdiv(mesh('Skull',points,faces,bone,parent),2)
    vertices_to_scalars(badge,'inlay',pigment)
    channel = shader_node(bone,'Attribute',attribute_name='inlay').outputs['Fac']
    aged = rgb_ramp(bone,variation(bone,69.,5),[(.18,(.42,.321,.23)),(.54,(.832,.744,.612)),(.87,(1.,.927,.811))])
    bsdf(bone,'Base Color',mix(bone,aged,(.019,.008,.003),channel))


def pendant(body,figure,red,green):
    # Red and green strings descend from each shoulder to the temples
    # of the bone carving. The neck remains clear above them.
    for side in (-1,1):
        for j in range(3):
            line = [(side*.092,.051,1.537-.011*j),(side*.095,-.07-.009*j,1.511-.016*j),
                    (side*.078,-.15-.012*j,1.479-.021*j),(side*.032,-.192,1.441)]
            cord('Braid',line,.0053,red if j!=1 else green,body)
            for i in range(10):
                t = i/10.
                x = side*(.092+.019*sin(pi*t)-.018*t)
                y = .039-.236*t-.007*j
                z = 1.542-.091*t*t-.018*j
                ellipsoid('Bead',(x,y,z),(.012,)*3,red if j==1 else green,body,n=12)
    badge = link('Gorget',pos=(0.,-.18,1.359),rot=(.13,0.,0.),parent=body)
    skull(figure.library,badge)
    for a in np.linspace(-1.2,1.2,9):
        ellipsoid('Stone',(.103*sin(a),-.015,.097*cos(a)),(.011,.012,.014),red,badge,n=16)


def cloth():
    """A pair of red borders enclosing alternating stepped gold checks."""
    loom = Loom(150,652,3)
    for x in (14,127):
        loom.band(x,6,x+9,646)
    for j in range(17):
        for i in range(3):
            if (i+j)%2==0:
                x,y = 28+i*31,3+j*38
                loom.band(x,y,x+31,y+38)
            elif i==1:
                loom.band(65,13+j*38,84,31+j*38,silk=True)
    for y in (7,635):
        loom.band(0,y,150,y+10)
    return loom.shader('Stepped cotton',(.192,.003,.006),(.021,.004,.001),(.96,.521,.067))


def scales():
    pattern = Loom(1520,432,2)
    rng = Random(196)
    for j in range(14):
        for i in range(-1,41):
            x,y = (i+.5*(j%2))*38,j*33
            shape = [(x+dx,y+dy) for dx,dy in ((0,0),(18,-9),(36,0),(36,29),(18,21),(0,29))]
            pattern.stitch(shape,strength=rng.uniform(.26,.95),silk=True)
    return pattern.shader('Scales',(.083,.089,.106),(.211,.215,.238),(.113,.119,.124))


class Kilt(Wrap):
    """The belt and red front panel are sewn to the moving surface.
    Only the free end of the panel hangs below the grey hem.
    """
    def __init__(self,root,figure,gray,red,gold):
        super().__init__(root,figure,gray,1.052,.359)
        self.waist = waist(figure,1.095,.011)
        belt,strip = self.pattern(0,self.points(0))
        self.belt = fabric_mesh('Belt',belt,red,root,thickness=.009)
        self.apron = fabric_mesh('Stepped panel',strip,cloth(),root,inside=red,
                                 closed=False,reverse=True,thickness=.006)
        self.bindings = [fabric_mesh('Gold edge',b,gold,root,thickness=.003)
                         for b in self.edges(belt)]

    @staticmethod
    def edges(belt):
        outward = unit(np.cross(np.roll(belt,-1,axis=1)-np.roll(belt,1,axis=1),np.gradient(belt,axis=0)))
        raised = belt+.0023*outward
        return raised[:2],raised[-2:]

    def points(self,n):
        net = super().points(n)
        # Bridge the inner hip arc on the front of the garment. The
        # supporting rings for the outside of the turn can double back
        # inside it. Preserve the folds and the sweep of the actual hem.
        u = np.arange(net.shape[1])*tau/net.shape[1]
        weight = smooth((.25-np.cos(u))/.62)
        start,end = net[0],net[-1]
        f = np.linspace(0.,1.,len(net))[:,None,None]
        span = end-start
        around = np.roll(end+start,-6,axis=0)-np.roll(end+start,6,axis=0)
        normal = unit(np.cross(around,span))
        panel = start+f*span+.032*np.sin(pi*f)*normal
        return net+(panel-net)*weight[None,:,None]

    def pattern(self,n,net):
        p = self.figure.poses[n]
        a = pi/2-np.arange(net.shape[1])*tau/net.shape[1]
        # Direction of each meridian in the moving waist, including the
        # return under the near hip when a knee comes up in the recoil.
        out = np.stack([np.cos(a),np.sin(a),np.zeros_like(a)],axis=1)@p.spin.T
        h = np.linspace(0.,1.,12)[:,None,None]
        # The belt stays against the torso even when the rising thigh
        # pushes the kilt forward. Pass over the first row of pleats
        # and turn the lower edge over the next four.
        top = self.waist@p.spin.T+p.origin
        tangent = np.roll(net,-4,axis=1)-np.roll(net,4,axis=1)
        normal = unit(np.cross(tangent,np.gradient(net,axis=0)))
        middle = net[0]+.004*out+.011*normal[0]
        bottom = net[4]+.003*out+.011*normal[4]
        belt = top+(bottom-top)*h
        belt += (1.-abs(2.*h-1.))*(middle-.5*(top+bottom))
        belt[[0,1,-2,-1]] += .002*out
        # A constant textile width requires a narrower angle at the hem.
        rows = np.arange(len(net))[:,None]
        width = np.linspace(7.7,5.46,len(net))[:,None]
        column = 64.-width*np.linspace(-1.,1.,25)[None,:]
        i = column.astype(int)
        f = (column-i)[:,:,None]
        points = net[rows,i]*(1.-f)+net[rows,i+1]*f
        v = np.linspace(-1.,1.,points.shape[1])[None,:]
        fold = .004*np.cos(6.7*v+rows*.033)
        # Measure the direction across the whole panel. An individual
        # pleat can turn inwards and drag the checks inside the kilt.
        tangent = points[:,0]-points[:,-1]
        normal = unit(np.cross(tangent[:,None,:],np.gradient(points,axis=0)))
        apron = points+normal*(.016+fold)[:,:,None]
        apron[:5] += out[i[:5]]*.005
        t = np.linspace(0.,1.,29)[1:,None,None]
        lag = self.drift[n]-np.array([*self.figure.take.poses[n].hip[:2],self.figure.take.poses[n].gust])
        pull = np.array([.46*lag[0],.54*lag[1]-.006*lag[2],0.])
        free = apron[-1]+t*(0.,0.,-.279)+t**1.6*pull
        free += .054*np.sin(1.44*t)*normal[-1]
        free += .006*np.sin(7.*v+3.21*t[:,:,0])[:,:,None]*p.spin[:,1]*t
        return belt,np.concatenate([apron,free],axis=0)

    def pose(self,n):
        net = self.points(n)
        fit(self.wrap,net)
        belt,strip = self.pattern(n,net)
        fit(self.belt,belt)
        fit(self.apron,strip)
        for band,edge in zip(self.bindings,self.edges(belt)):
            fit(band,edge)


class Sandal:
    """Red bands below each knee and two tied arches over each instep."""
    def __init__(self,root,figure,side,red):
        self.figure,self.side = figure,side
        angle = figure.shape.stance[(side+1)//2][2]
        heel = figure.ankles[side]
        self.ahead = turn(angle)[:,1]
        shoe = link('Sandal',pos=heel,rot=(0.,0.,angle),parent=root)
        # Each arch ends at the sole instead of continuing below the paving.
        u = np.linspace(0.,pi,41)[None,:]
        f = np.linspace(-1.,1.,7)[:,None]
        for x,r,y,h in ((.052,.054,-.134,.05),(.031,.048,-.069,.086)):
            path = x+r*np.cos(u)
            z = -.098+(h+.009*f)*np.sin(u)**.869
            pts = np.stack([side*path+f*0.,y+.011*f-.005*np.cos(u),z],axis=2)
            fabric_mesh('Instep',pts,red,shoe,closed=False,thickness=.006,reverse=side<0)
        self.shin = link('Shin',parent=root)
        self.shin.rotation_mode = 'QUATERNION'
        index = 4 if side<0 else 9
        self.edges = contour_edges(figure,figure.weights[:,index]>.04)
        self.fittings = [fabric_mesh('Tie',net,red,self.shin,thickness=.005)
                         for net in self.rings(0)]

    def rings(self,n):
        _,k,a = self.figure.poses[n].legs[self.side]
        z = unit(k-a)
        x = unit(np.cross(self.ahead,z))
        frame = np.column_stack([x,np.cross(z,x),z])
        self.shin.location = a
        self.shin.rotation_quaternion = Matrix(frame).to_quaternion()
        # Fit the four straps to sections of the actual calf. The elliptical
        # cross section and its offset change when the knee bends.
        v = (self.figure.frames[n,self.edges]-a)@frame
        angle = np.arange(64)*tau/64.
        rays = np.stack([np.cos(angle),np.sin(angle)],axis=1)
        offset = np.array([self.side*.013,.019])
        v[:,:,:2] -= offset
        slope = np.arctan2(v[:,:,1],v[:,:,0])
        for h,width in ((.061,.026),(.121,.017),(.289,.025),(.353,.031)):
            # Cut each course at its own height on the tapered calf and
            # account for the angle of the tie at both edges.
            edges = v.copy()
            edges[:,:,2] -= .005*np.cos(slope+2.*h)
            rows = []
            for t in np.linspace(-1.,1.,7):
                z = h+.5*width*t
                xy = contour(edges,rays,z,.0047-.0005*t*t)
                rows.append(np.column_stack([xy+offset,z+.005*np.cos(angle+2.*h)]))
            yield np.array(rows)

    def pose(self,n):
        for band,points in zip(self.fittings,self.rings(n)):
            fit(band,points)


def extend_neck(figure):
    # The upper edge of the CC0 torso is an open ring. Extend it under the
    # moving jaw, fading into the clavicles, to give the long exposed neck
    # the same continuous surface and lighting as the shoulders.
    x,y,z = figure.neutral.T
    weight = smooth((z-1.486)/.081)*smooth((.123-np.hypot(x,y))/.053)
    use = weight>0.
    rim = figure.neutral[use].copy()
    rim[:,0] *= .78
    rim[:,1] = .075+.96*rim[:,1]
    rim[:,2] = -.056
    for n,p in enumerate(figure.poses):
        pose = figure.take.poses[n]
        target = rim@np.array(pose.neck.to_matrix()).T+np.asarray(pose.eyes())
        blend = target@p.spin.T+p.origin-figure.frames[n,use]
        figure.frames[n,use] += weight[use,None]*blend


class Tlaloc:
    def __init__(self,root,body,c,figure):
        red = surface('Red hide',(.381,.009,.004),.454,grain=194,depth=.00044)
        green = surface('Emerald',(.007,.222,.041),.321,.179,grain=129,depth=.00031)
        gold = surface('Hammered gold',(.944,.449,.051),.273,.736,grain=138,depth=.00034)
        gray = scales()
        extend_neck(figure)
        pendant(body,figure,red,green)
        lining(figure,gray)
        self.parts = [Kilt(root,figure,gray,red,gold)]
        for side in (-1,1):
            self.parts.append(Sandal(root,figure,side,red))
            self.parts.append(Bands(root,figure,side,True,[
                (.119,.163,.076,green),(.126,.139,.079,green)]))
            self.parts.append(Bands(root,figure,side,False,[
                (.218,.298,.043,red),(.219,.227,.045,red),(.282,.29,.045,red)]))

    def pose(self,n):
        for piece in self.parts:
            piece.pose(n)


def lining(figure,mat):
    # The lining follows the hips even when a thigh presses against the hem.
    arm = figure.weights[:,[1,2,6,7]].sum(axis=1)
    seams = [(.808<figure.neutral[list(f),2].mean()<1.031 and arm[list(f)].mean()<.25)
             for f in figure.faces]
    figure.skin.data.materials.append(mat)
    figure.skin.data.polygons.foreach_set('material_index',np.asarray(seams,np.int32))
