"""Sss'ra. Articulated muzzle, scaled limbs, ribbed frill, lids and throat."""
from math import cos, sin, pi, tau

import numpy as np
from scipy.interpolate import PchipInterpolator

from brocade import fabric_mesh, fit
from craft import (bsdf, cord, ellipsoid, grid, link, mix, paint, relief,
                   rgb_ramp, shader_node, strands, subdiv, surface, variation)
from drape import unit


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
    fabric_mesh('Horn',path[:,:-1],m,parent,thickness=0.)


def muzzle(parent,skin,jaw,flank,bronze,ivory,shadow):
    # Equal angle sections through nose, bridge, sockets, temples and nape.
    # The upper lip and hinged mandible meet on the same sinuous seam.
    table = np.array([
        (-.181,.001,-.038,.001,.001),(-.176,.039,-.041,.017,.014),
        (-.163,.063,-.044,.043,.026),(-.137,.072,-.044,.05,.037),
        (-.108,.073,-.046,.056,.039),(-.071,.081,-.043,.065,.046),
        (-.054,.083,-.045,.083,.053),(-.014,.091,-.053,.117,.063),
        (.022,.117,-.046,.14,.073),(.071,.124,-.034,.151,.091),
        (.116,.112,-.036,.127,.082),(.164,.081,-.022,.106,.069),
        (.181,.011,.007,.016,.017)])
    y = np.linspace(-.181,.181,89)[:,None]
    a = tau*np.arange(88)[None,:]/88
    w,h,up,down = PchipInterpolator(table[:,0],table[:,1:])(y[:,0]).T[:,:,None]
    def curve(v,ex):
        return np.sign(v)*np.abs(v)**ex
    def bump(x,mu,s):
        return np.exp(-((x-mu)/s)**2)
    for lower,holder,dye in ((False,parent,skin),(True,jaw,flank)):
        depth = down if lower else up
        length = np.where(np.sin(a)>=0.,depth,.0032)
        x = w*curve(np.cos(a),.863)
        z = h+(-1. if lower else 1.)*(.002+length*curve(np.sin(a),.644))
        if not lower:
            x *= 1.-.158*bump(y,-.026,.024)*bump(z,.007,.027)
            z += .009*bump(x,0.,.023)*bump(y,.03,.108)*(z>h)
        points = np.stack((x,y+0*x,z),axis=2)
        fabric_mesh('Mandible' if lower else 'Cranium',points,dye,holder,
                    reverse=not lower,thickness=0.)
    seal = np.stack([w*.985*np.cos(a),y+0*a,h+.016*np.sin(a)],axis=2)
    fabric_mesh('Throat',seal,shadow,parent,thickness=0.,reverse=True)
    for s in (-1.,1.):
        pos = (.039*s,-.156,-.009)
        nostril = link('Naris',parent=parent,pos=pos,rot=(.71,-s*.13,s*.425))
        ellipsoid('Nostril',(0.,-.007,0.),(.015,.012,.009),shadow,nostril,n=22)
        cord('Lip',[(.017*cos(t),-.014,.011*sin(t)) for t in np.linspace(0,tau,30)],.004,flank,nostril)
        for k in range(10):
            index = k*3+1
            x = float(w[index,0])*.963
            z = float(h[index,0])
            t = float(y[index,0])
            ellipsoid('Labial scale',(s*x,t,z+.008),(.008,.008,.009+.002*cos(k)),flank,
                      parent,n=14,rot=(0.,.17*s,.2*s))
            ellipsoid('Chin scale',(s*x,t,z-.011),(.007,.008,.01),flank,jaw,n=14)
        for i in range(3):
            y0 = .014+i*.032
            spike(jaw,(s*.092,y0,-.081),(s*.156,y0+.011,-.089),
                  (s*(.153+.009*i),y0+.035,-.144-.019*i),.013,ivory)
        cord('Bridge',[(s*.034,-.153,.004,.33),(s*.04,-.073,.024,.641),
                       (s*.078,-.059,.036,1.),(s*.084,-.031,.056,1.1),
                       (s*.119,.019,.049,1.32),(s*.13,.081,.056,.117)],
             .018,skin,parent,res=6)
        cord('Ridge',[(s*.04,-.131,.008,.31),(s*.062,-.074,.03,.61),
                      (s*.078,-.032,.061,1.2),(s*.123,.048,.062,.064)],
             .005,bronze,parent)
        for i in range(5):
            radius = .0038+.002*abs(sin(i*1.75))
            ellipsoid('Scale',(s*(.04+.01*i),-.109+.017*i,.027+i*.009),
                      (radius,radius*1.6,radius),bronze,parent,n=14)
    # Central spines travel over the nape, decreasing into a row of knobs.
    for k in range(7):
        y0 = -.061+k*.033
        z = .025+.089*sin((.084+y0)*12.)
        spike(parent,(0.,y0,z-.007),(0.,y0+.004,z+.042),
              (0.,y0+.067,z+.061+.019*sin(.62*k)),.017,bronze)


class Frill:
    """Radial spines tension a scalloped membrane behind each eye."""
    def __init__(self,head,s,skin,ivory,bronze):
        self.ear = link('Fin',pos=(s*.083,.006,.019),parent=head)
        self.side = s
        membrane = surface('Membrane',(.646,.27,.041),.382,.178,
                           sheen=.14,grain=204,depth=.00087,glow=.079)
        bsdf(membrane,'Subsurface Weight',.21)
        bsdf(membrane,'Subsurface Scale',.0016)
        ribs = np.array([(.033,.127,.138),(.105,.166,.126),(.156,.182,.073),
                         (.164,.196,-.012),(.151,.172,-.101),
                         (.123,.122,-.191),(.086,.056,-.228)])
        ribs[:,0] *= s
        for j,d in enumerate(ribs):
            a = np.array([0.,0.,.021-.013*j])
            b = .661*d+(.014*s,-.052,.041)
            spike(self.ear,a,b,d,.015,skin)
            spike(self.ear,.41*d+.47*b,.72*d+.24*b,d*1.072,.007,ivory)
            cord('Gold rib', [tuple(a),tuple(b+(0.,-.01,0.)),tuple(d)],.0028,bronze,self.ear)
            if j==0:
                continue
            prev = ribs[j-1]
            t = np.linspace(0.,1.,23)[:,None,None]
            u = np.linspace(0.,1.,21)[None,:,None]
            top = prev*(1.-u)+d*u
            foot = a+(0.,0.,.013)*(1.-u)
            h = t*(1.-.17*np.sin(pi*u)*t**4)
            b = .661*top+(.014*s,-.052,.041)
            points = foot*(1.-h)**2+2.*b*h*(1.-h)+top*h*h
            points[:,:,1] += .019*np.sin(pi*u[:,:,0])*t[:,:,0]**.62+.004*np.sin(18*u[:,:,0])*t[:,:,0]
            fabric_mesh('Web',points,membrane,self.ear,closed=False,thickness=.00138)
            strands('Veins',[points[:,k]+(0.,-.001,0.) for k in (4,10,17)],.00084,bronze,self.ear,sides=1)
            cord('Edge',points[-1],.00281,bronze,self.ear)

    def pose(self,p):
        self.ear.rotation_euler = (.038*p.gust,0.,self.side*(-.189*p.breath+.069*p.gust))


class Crest:
    def __init__(self,head,c,take,neck):
        skin = hide('Verdigris',(.024,.064,.017),(.178,.26,.088),108.)
        flank = hide('Lower scales',(.065,.114,.034),(.41,.407,.182),72.)
        amber = surface('Amber',(.86,.376,.02),.169,.158,grain=334,glow=.611)
        ivory = surface('Ivory',(.599,.487,.259),.243,.196,grain=184,depth=.001)
        bronze = surface('Moss',(.332,.243,.039),.286,.59,grain=93,depth=.001)
        shadow = surface('Deep cleft',(.008,.003,.002),.473)
        self.hinge = link('Hinge',pos=(0.,.113,-.053),parent=head)
        jaw = link('Jaw',pos=(0.,-.113,.053),parent=self.hinge)
        muzzle(head,skin,jaw,flank,bronze,ivory,shadow)
        self.eyes = []
        self.ears = []
        # The brow shields a pale reflective slit pupil.
        for sign in (-1,1):
            eye = link('Socket',pos=(sign*.082,-.035,.013),parent=head,
                       rot=(.124,-sign*.182,sign*.892))
            ellipsoid('Socket',(0.,0.,0.),(.036,.017,.017),shadow,eye)
            pupil = link('Globe',pos=(0.,-.015,0.),parent=eye)
            ellipsoid('Amber',(0.,0.,0.),(.021,.009,.011),amber,pupil)
            ellipsoid('Slit',(0.,-.009,.0),(.0026,.001,.014),shadow,pupil)
            ellipsoid('Catchlight',(-.004,-.011,.004),(.0027,.002,.002),ivory,pupil,n=12)
            for k in (-1.,1.):
                line = [(x*.031,-.017,k*.0116*(1.-x*x),1.1-.324*x*x) for x in np.linspace(-1.,1.,21)]
                cord('Lid',line,.005,skin,eye)
                cord('Scale',[(x,y-.003,z*1.31) for x,y,z,r in line],.00237,bronze,eye)
            self.eyes.append(pupil)
            self.ears.append(Frill(head,sign,skin,ivory,bronze))
        head.scale = (1.139,)*3
        self.throat = neck(head.parent,c,take,skin)
        ellipsoid('Hind skull',(0.,.074,-.057),(.099,.101,.083),skin,head)

    def pose(self,p):
        self.hinge.rotation_euler.x = p.breath*.461
        for eye,ear in zip(self.eyes,self.ears):
            eye.rotation_euler.x = p.glance
            eye.scale.z = max(.034,1.-p.blink)
            ear.pose(p)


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
