"""Sss'ra. Articulated muzzle, scaled limbs, swept horns, lids and throat."""
from math import pi, tau

import numpy as np
from scipy.interpolate import PchipInterpolator

from brocade import fabric_mesh, fit
from craft import (bsdf, cord, ellipsoid, link, mix, paint, relief, rgb_ramp, shader_node,
                   surface, variation)
from drape import unit
from craft import mesh
from anatomy import smooth
from regalia import path, tube


def hide(title,root,light,size):
    """Indented scale boundaries under a horn-like translucent top layer."""
    m = surface(title,root,.42)
    tex = shader_node(m,'TexVoronoi',feature='DISTANCE_TO_EDGE')
    tex.inputs['Scale'].default_value = size
    paint(m,tex.inputs[0],shader_node(m,'TexCoord').outputs['Object'])
    border = tex.outputs['Distance']
    ridge = rgb_ramp(m,border,[(.008,(.171,)*3),(.06,(.73,)*3),(.324,(1.,)*3)])
    marble = variation(m,37.,3,distortion=.47)
    body = rgb_ramp(m,marble,[(.21,root),(.67,light)])
    bsdf(m,'Base Color',mix(m,(.019,.022,.014),body,ridge))
    bsdf(m,'Coat Weight',.117)
    n = relief(m,ridge,.00187,.736)
    relief(m,variation(m,395.,3),.00087,.529,n)
    return m


def spike(parent,p,q,r,radius,m):
    """Taper a curved three-station horn with small ridges along its length."""
    u = np.linspace(0.,1.,28)[:,None]
    a = np.linspace(0.,tau,19)[None,:]
    curve = np.array([p,q,r])
    line = np.hstack(((1.-u)**2,2.*u*(1.-u),u*u))@curve
    tangent = unit(np.gradient(line,axis=0))
    direction = np.eye(3)[np.argmin(np.max(np.abs(tangent),axis=0))]
    b = unit(np.cross(tangent,direction))
    n = np.cross(b,tangent)
    w = radius*(1.-u**1.25)*(1.+.061*np.cos(58.*u))*(1.+.035*np.sin(7*a))
    path = line[:,None]+(b[:,None]*np.cos(a)[...,None]+n[:,None]*np.sin(a)[...,None])*w[...,None]
    return fabric_mesh('Horn',path[:,:-1],m,parent,thickness=0.)


# Sections perpendicular to the bridge, measured in millimetres from
# the eye line. Each carries the width, summit, bite and underside.
SECTIONS=np.array([
    [-267,1,-151,-153,-158], [-248,32,-117,-131,-151],
    [-227,52,-91,-122,-146], [-204,65,-73,-116,-143],
    [-172,68,-64,-109,-138], [-131,71,-43,-96,-129],
    [-92,76,-21,-77,-115], [-58,87,5,-64,-104],
    [-33,99,31,-57,-94], [-6,111,63,-52,-86],
    [25,117,81,-43,-82], [62,114,87,-41,-86],
    [105,102,78,-49,-89], [145,81,47,-62,-77],
    [163,59,22,-44,-61],[179,1,-14,-22,-24],
],float)*.001
PROFILE=PchipInterpolator(SECTIONS[:,0],SECTIONS[:,1:],axis=0)


def shape(y,a,lower=False):
    y,a=np.broadcast_arrays(y,a)
    width,top,bite,chin=PROFILE(y).reshape(-1,4).T.reshape((4,)+y.shape)
    u,v=np.sin(a),np.cos(a)
    # An angular transverse arch over the bridge broadens into two
    # cheek plates. Flatten just below each supraorbital ridge.
    aft=smooth((y+.102)/.112)
    flank=np.exp(-((y+.031)/.053)**2)
    if lower:
        z=bite-.0032+np.minimum(0.,v)*(bite-.0032-chin)
        z+=.0031*np.maximum(.0,v)
        x=.969*width*u
    else:
        mid=bite+.36*(top-bite)
        z=mid+np.where(v>.0,(top-mid)*v,(mid-bite)*v)
        x=width*u*(1.-.28*np.maximum(0.,v)**2*(1.-aft*.78))
        z-=(1.-aft)*.017*u**2*smooth((v-.091)*2.7)
        x-=.013*np.sin(a*2.)*flank*np.exp(-((z-.005)/.036)**2)
        z-=.017*flank*np.exp(-((np.abs(x)-.059)/.029)**2)*np.maximum(v,0.)
        # Large plates rising out of the crown, and the paired rails
        # from the horns down to the nostrils.
        ridge=np.exp(-((np.abs(x)-.008-.43*width*aft)/.017)**2)
        z+=.0072*ridge*np.maximum(.0,v)
        z-=.0031*np.exp(-(x/.007)**2)*np.maximum(.0,v)
        z+=.0072*flank*np.exp(-((v+.074)/.298)**2)
        # The outer lip closes over the lower teeth. Recess the palate
        # between its edges to receive the points as the mouth closes.
        z-=(.294-.063*aft)*(mid-bite)*np.maximum(0.,-np.sin(2.*a)*np.sign(u))**2
        row = smooth((y+.234)/.023)*smooth((-.028-y)/.026)
        socket = np.exp(-((np.abs(x)-.039)/.015)**4)
        z += .014*row*socket*smooth((-v-.416)/.255)
    return np.stack((x,y,z),axis=-1)


def hull(parent,mat,lower=False):
    y=np.linspace(-.267,.179,154)[:,None]
    a=np.arange(144)[None,:]*tau/144.
    v=shape(y,a,lower)
    return fabric_mesh('Mandible' if lower else 'Rostrum',v,mat,parent,thickness=0.)


def plates(head,materials):
    """Set alternating rows of small, keeled scales on the curved muzzle.

    Map the scales into the same sections as the skull so that neither a
    turn nor an opening jaw can detach them. One mesh per finish.
    """
    rng=np.random.default_rng(2718)
    cells=[]
    for row,y in enumerate(np.arange(-.236,.148,.0113)):
        w=PROFILE(y)[0]
        spacing=.0132/w
        for k in range(-17,18):
            a=(k+.5*(row%2))*spacing
            if abs(a)>1.83 or (abs(a)>.657 and -.072<y<.034):
                continue
            if y<-.198 and .13<abs(a)<1.31:
                continue
            cells.append((y+rng.uniform(-.0007,.0007),a,spacing))
    centers,angles,width=np.array(cells).T[:,:,None,None]
    ring=np.linspace(0.,tau,12,endpoint=False)[None,None]
    t=np.array([1.,.76,.4,.06])[None,:,None]
    y=centers+.0076*np.cos(ring)*t-.0035*(1.-t)
    a=angles+width*.555*t*np.sin(ring)*(1.+.175*np.cos(ring))
    base=shape(y,a)
    dy=shape(y+.0004,a)-base
    da=shape(y,a+.004)-base
    norm=unit(np.cross(da,dy))
    h=.0022*(1.-t)**.46-.00049+.0019*np.cos(ring)**2*(1.-t)*t
    h=h*rng.uniform(.69,1.18,len(cells))[:,None,None]
    tiles=base+h[:,:,:,None]*norm
    assignment=rng.choice(len(materials),size=len(tiles),p=(.62,.24,.14))
    for j,m in enumerate(materials):
        vertex=tiles[assignment==j]
        rows,cols=vertex.shape[1:3]
        faces=[]
        for offset in range(0,vertex.size//3,rows*cols):
            for i in range(rows-1):
                for k in range(cols):
                    x=offset+cols*i+k
                    y=offset+cols*i+(k+1)%cols
                    faces.append((x,x+cols,y+cols,y))
            faces.append(list(range(offset+cols*(rows-1),offset+cols*rows)))
        mesh('Scutes',vertex.reshape(-1,3),faces,m,head)


def nares(head,side,skin,inner):
    """The inlaid dark opening sits between two raised nasal ridges."""
    t=np.linspace(.0,1.,7)[:,None]
    a=np.arange(68)[None,:]*tau/68
    u=np.cos(a)
    v=np.sin(a)
    y=-.229+t*(.0206*u+.00183*v)
    angle=side*(.738+t*(.297*u-.079*v))
    bed=shape(y,angle)
    n=unit(np.cross(shape(y,angle+.001)-bed,shape(y+.0001,angle)-bed))
    rim=bed+n*(.00084+.00142*t**2)[:,:,None]
    fabric_mesh('Nostril',rim,inner,head,thickness=.0)
    edge=rim[-1]
    cord('Nose ridge',np.vstack((edge,edge[:3])),.0019,skin,head)
    line=shape(np.linspace(-.251,-.193,25),side*np.linspace(.386,.837,25))
    cord('Alar fold',line,.0036,skin,head)


def dorsal(lift):
    """Raised tongue inside the tooth rows, hinged with the lower jaw."""
    t = np.linspace(0., 1., 84)[:, None]
    a = np.linspace(0., tau, 44, endpoint=False)[None, :]
    # Remain within the tooth rows even at full extension. The dorsum
    # arches clear of the mouth floor as the jaw opens, with a small
    # medial furrow and a notch just behind the tip of the snout.
    width = (.0317-.0177*t*t)*np.sin(pi*t)**.284
    x = width*np.sin(a)
    notch = .016*np.exp(-(x/.005)**2)*smooth((t-.85)/.14)
    y = -.025-.188*t+notch-lift*.012*t
    fork = np.exp(-(x/.004)**2)
    bite = PROFILE(y)[:, :, 2]
    radius = (.0126-.0054*t)*np.sin(pi*t)**.337
    z = bite-.0096+radius*np.cos(a)*(1.-.241*fork)
    z += lift*(.002+.024*np.sin(2.61*t)**1.2*smooth(t/.72))
    z -= lift*(.008-.005*t)*(1.-np.cos(a))
    return np.stack((x, y, z), axis=2)


def amber_eye(parent, side):
    """A slit in the curved iris, carried by the moving socket."""
    from craft import grid
    from portrait.optics import color_data, setcolor

    mat = surface('Sunburst', (.63, .25, .008), .228)
    colour = setcolor(mat, 'Amber')
    bsdf(mat, 'Emission Color', colour)
    bsdf(mat, 'Emission Strength', .382)
    bsdf(mat, 'Specular IOR Level', .054)
    bsdf(mat, 'Coat Weight', .087)
    bsdf(mat, 'Coat Roughness', .141)
    # Stretch the radial striations towards the edges of the pupil.
    # The brighter lower edge of the iris sits opposite the high window.
    cols = 376
    t, r = np.meshgrid(np.arange(cols)*tau/cols, np.linspace(.0001, 1., 156))
    x = .0284*r*np.cos(t)
    y = -.0036-.0177*np.sqrt(1.-.958*r*r)-.0006*(1.-r*r)
    z = .0217*r*np.sin(t)
    theta = np.arctan2(z*.65, x)
    slit = np.hypot(x/.00209, z/.0133)
    v = theta+.014*np.sin(15.*theta+11.*r)+.034*np.sin(t*9.)
    ray = .31*np.cos(41.*v-3.4*r)+.21*np.sin(113.*v-5.*r)
    ray += .194*np.cos(67.*v-1.7*r)+.14*np.sin(31.*r+8.4*v)
    rng = np.random.default_rng(3780+int(side))
    bands = np.exp(-((r-.339)/.286)**2)
    value = (1.+ray+rng.uniform(-.26, .26, r.shape))*(.33+.91*bands)
    value *= (.27+.73*smooth((.0048-z)/.009))*(1.-.959*smooth((r-.65)/.34))
    value *= .24+.76*smooth((slit-.98)/.31)
    iris = np.stack((value*.984, value*(.296+.184*bands), value*.019), axis=2)
    iris[slit < 1.] = (.0039, .0018, .001)
    eye = grid('Golden iris', np.stack((x, y, z), axis=2).reshape(-1, 3),
               cols, mat, parent, closed=True, reverse=True)
    color_data(eye, 'Amber', iris.reshape(-1, 3))
    sparkle = surface('Wet highlight', (1., .94, .746), .112, glow=3.5)
    ellipsoid('Catchlight', (-.0053, -.0221, .0019), (.00173, .0009, .00127),
              sparkle, parent, n=18)
    ellipsoid('Glimmer', (.004, -.0219, -.0024), (.00072, .00054, .00064),
              sparkle, parent, n=14)


class Eye:
    def __init__(self,head,side,skin,shadow):
        self.side=side
        self.bone=link('Eye socket',pos=(.068*side,-.046,-.004),parent=head,
                       rot=(0.,-.314*side,.615*side))
        self.iris=link('Golden eye',parent=self.bone)
        ellipsoid('Socket', (0., 0., 0.), (.044, .016, .024), shadow, self.bone)
        amber_eye(self.iris, side)
        self.lids=[fabric_mesh('Scale lid',self.lid(k,.0),skin,self.bone,closed=False,
                               reverse=k<0,thickness=.0036) for k in (-1,1)]

    @staticmethod
    def lid(side,blink):
        t=np.linspace(0.,1.,13)[:,None]
        a=np.linspace(-1.,1.,49)[None,:]
        f=(1.-a*a)**.678
        x=(.037+.008*t)*a
        top=.0047 if side==1 else .0083
        z=side*top*(1.-blink)*f+.0012*f+.0036*a*a
        z=z*(1.-t)+side*t*(.027+.004*f)
        y=-.0243+.017*a*a+.022*t*t-.0027*np.sin(4.1*pi*t)
        return np.stack((x,y,z),axis=2)

    def pose(self,p):
        close=min(1.,p.blink*1.43+.174*p.frown)
        self.iris.location.x=.0071*p.glance+.0019*self.side
        self.iris.location.y=.0062*close**2
        for k, lid in zip((-1, 1), self.lids):
            fit(lid, self.lid(k, close))


class Crest:
    def __init__(self,head,c,take):
        self.take=take
        fern=hide('Lichen',(.014,.031,.007),(.156,.231,.078),148.)
        light=surface('Olive',(.116,.149,.066),.534,.13,grain=87,depth=.00057)
        bronze=surface('Ivy',(.064,.103,.044),.514,.117,grain=76,depth=.00072)
        ivory=surface('Aged horn',(.768,.547,.321),.441,.11,grain=108,depth=.00081)
        enamel=surface('Enamel',(.898,.797,.635),.34,.059,grain=123,depth=.00034)
        shadow=surface('Obsidian',(.004,.0031,.002),.457)
        bsdf(shadow,'Specular IOR Level',.112)
        palate=surface('Throat',(.036,.0047,.003),.427)
        self.snout = hull(head, c.skin)
        self.teeth, self.tusks = [], []
        plates(head, [bronze, fern, light])
        self.hinge=link('Hinge',pos=(0.,.082,-.062),parent=head)
        self.jaw=jaw=link('Jaw',pos=(0.,-.082,.062),parent=self.hinge)
        self.mandible=hull(jaw,fern,True)
        self.eyes=[]
        for s in (-1.,1.):
            nares(head,s,fern,shadow)
            # Two long recurved horns growing from scaled roots.
            spike(head,(s*.068,.06,.056),(s*.128,.079,.139),(s*.056,.134,.151),.025,ivory)
            self.eyes.append(Eye(head,s,fern,shadow))
            # Brow sweeps back past the hinge in a series of articulated
            # plates and three diminishing spines behind the eye.
            line=path([(s*.022,-.076,-.014),(s*.042,-.081,.006),
                       (s*.071,-.065,.021),(s*.096,-.026,.035),
                       (s*.121,.031,.05),(s*.165,.084,.073)],48)
            t=np.linspace(0.,1.,48)
            w=.0004+.0068*(1.-t)**2+.0176*np.sin(pi*t)**.61+.0023*np.sin(6.*pi*t)**2
            fabric_mesh('Brow shield',tube(line,w,32,.86,axis=(0.,0.,1.)),
                        fern,head,thickness=0.)
            for k in range(3):
                z=.041-.027*k
                spike(head,(s*.096,.019,z-.021),(s*.136,.031,z+.006),
                      (s*(.164-.009*k),.087,z+.016),.014,fern)
            # Two recurved lower canines emerge outside the upper lip.
            # Start each root in the mandible and clear the edge of the
            # scaled cheek on the way up, even with the teeth clenched.
            for y, size, length in ((-.102, .008, .05), (-.165, .0062, .037)):
                width, _, bite, _ = PROFILE(y)
                tooth = spike(jaw, (s*width*.907, y, bite-.017),
                              (s*(width+.024), y-.009, bite+.002),
                              (s*(width+.004), y-.029, bite+length-.017), size, enamel)
                self.tusks.append(tooth)
            for y in np.linspace(-.205,-.059,9):
                bite = PROFILE(y)[2]
                tooth = spike(jaw, (s*.039, y, bite-.011), (s*.04, y, bite+.001),
                              (s*.039, y+.003, bite+.010), .0043, enamel)
                self.teeth.append(tooth)
        # A dark backing runs all the way to the tip of the snout and
        # opens with the palate. Only exposed by a breath or a recoil.
        ellipsoid('Oral cavity',(0.,-.082,-.084),(.055,.163,.018),palate,jaw,
                  rot=(.29,0.,0.))
        flesh = surface('Deep carmine', (.127, .020, .023), .498, grain=230, depth=.00043)
        self.tongue = fabric_mesh('Tongue', dorsal(0.), flesh, jaw, reverse=True, thickness=0.)
        if take.ritual:
            head.scale=(1.067,)*3

    def pose(self,n):
        p=self.take.poses[n]
        self.hinge.rotation_euler.x=.006+.283*p.breath
        fit(self.tongue, dorsal(smooth((p.breath-.24)/.74)))
        for eye in self.eyes:
            eye.pose(p)



class Talons:
    """Bind each nail to the patch of skin over the distal phalanx."""
    def __init__(self,arm):
        m = surface('Horn',(.556,.382,.145),.252,.12,grain=214,depth=.0006)
        def geometry(key):
            v = np.empty((len(key.data),3),np.float32)
            key.data.foreach_get('co',v.ravel())
            return v
        base = geometry(arm.curl.relative_key)
        grip = geometry(arm.curl)
        # Find the distal nail bed in the template using the same five
        # reference tips as the bony hand. Fit to the actual mesh vertices.
        tips = np.array([(-51,21,-172),(-13,19,-194),(18,13,-204),(54,13,-193),(86,24,-116)])
        self.attachments = []
        for pt in tips.astype(float):
            pt[0] *= -arm.side
            pick = np.argsort(np.linalg.norm(base-.001*pt,axis=1))[:15]
            centre = base[pick].mean(axis=0)
            joint = link('Nail bed',pos=centre,parent=arm.wrist)
            joint.rotation_mode = 'QUATERNION'
            d = unit(np.array([pt[0]*.006,.351,-1.]))
            spike(joint,-d*.007,d*.018,d*.034+[0.,.016,.0],.0097,m)
            self.attachments.append((joint,base[pick]-centre,base[pick],grip[pick]-base[pick]))

    def pose(self,curl):
        from mathutils import Matrix
        for joint,a,start,delta in self.attachments:
            b = start+delta*curl
            at = b.mean(axis=0)
            u,_,vt = np.linalg.svd((b-at).T@a)
            joint.rotation_quaternion = Matrix(u@vt).to_quaternion()
            joint.location = at


def feet(foot,c):
    horn = surface('Horn',(.453,.299,.104),.38,.12,grain=234,depth=.00067)
    ellipsoid('Pad',(0.,-.117,.057),(.107,.201,.055),c.skin,foot)
    ellipsoid('Hock',(0.,0.,.147),(.077,.11,.167),c.skin,foot)
    for k in (-1.,0.,1.):
        toe = link('Toe',pos=(.052*k,-.183+.029*abs(k),.0),parent=foot,rot=(0.,0.,.257*k))
        ellipsoid('Knuckle',(0.,-.061,.044),(.031,.105,.043),c.skin,toe,n=22,rot=(.122,0.,0.))
        spike(toe,(0.,-.122,.041),(0.,-.188,.058),(0.,-.224,.002),.023,horn)
