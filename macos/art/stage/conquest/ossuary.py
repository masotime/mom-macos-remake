"""Rjak. The crown turns with the skull. The hood fastens at the sternum."""
from math import pi, tau

import numpy as np

from anatomy import smooth
from brocade import fabric_mesh, fit
from clothwork import Doublet, HangingSleeve, closed, cloth, fitted
from craft import bevel, bsdf, emitter, link, mesh, paint, radiance, shader_node, subdiv, surface
from faces import BASE_HEAD, expression, template
from regalia import path, spring


# Elliptical seat of the crown in head coordinates. Hood.scale puts
# the finished metal band at 169 mm across and 197 mm front to back.
TEMPLE, RADIUS, CENTRE = .097, .115, .026
RIM = .0087


def crown(head,c):
    # Tilt the two halves of the band towards a diamond on the brow.
    a=np.arange(192)*tau/192.
    z=brow(a)
    r,h=path([(-.007,-.011),(.002,-.012),(.004,-.009),(.001,-.007),
              (.001,.007),(.003,.009),(.003,.012),(-.007,.011)],24).T
    x=(TEMPLE+RIM+.82*r[:,None])*np.sin(a)
    y=CENTRE-(RADIUS+RIM+.82*r[:,None])*np.cos(a)
    h *= .88
    fabric_mesh('V-shaped band',np.stack((x,y,z+h[:,None]),2),c.metal,head,thickness=.0013)
    for k in (3,20):
        closed(head,np.column_stack((x[k],y[k],z+h[k])),c.gimp,.00162)
    for i in range(7):
        angle=tau*i/7.
        co,si=np.cos(angle),np.sin(angle)
        pivot=((TEMPLE+RIM)*si,CENTRE-(RADIUS+RIM)*co,brow(angle))
        finial=link('Finial',pos=pivot,rot=(.121,0.,angle),parent=head)
        w,bottom,top=(.025,-.049,.085) if i==0 else (.013,-.014,.071 if i in (1,6) else .061)
        pts=[(-w,0.,0.),(0.,-.019,0.),(w,0.,0.),(0.,.004,0.),
             (0.,-.006,bottom),(0.,.006,top)]
        facets=[(k,(k+1)%4,5) for k in range(4)]+[((k+1)%4,k,4) for k in range(4)]
        bevel(mesh('Gold point',pts,facets,c.metal,finial,smooth=False),.00136,3)


def brow(a):
    return .071+.007*np.sin(a)**2-.033*np.maximum(0.,np.cos(a))**10


def seat(a):
    """Inner sweatband. Allow for the metal's rolled edge and bevels."""
    return np.stack([TEMPLE*np.sin(a), CENTRE-RADIUS*np.cos(a), brow(a)-.008], axis=-1)


def canopy(head, velvet, lining):
    """Taper each fold into the fitted inner band of the crown."""
    a = np.linspace(.0, tau, 160, endpoint=False)[None, :]
    v = np.linspace(0., 1., 57)[:, None]
    dome = np.sin(.5*pi*v)
    z = .131-(.131-brow(a)+.008)*(1.-np.cos(.5*pi*v))
    pleats = (.0042*np.sin(7.*a-12.*z)+.0053*np.cos(12.*a+35.*z)+
              .0022*np.sin(23.*a+73.*z))*smooth((dome-.088)/.46)
    pleats *= smooth((.86-v)/.52)
    arc = seat(a)
    net = np.stack((arc[:, :, 0]*dome+pleats*np.sin(a),
                    CENTRE+(arc[:, :, 1]-CENTRE)*dome-pleats*np.cos(a),
                    z+.57*pleats), axis=2)
    cap = fabric_mesh('Hood crown', net, velvet, head, inside=lining, thickness=.0009, reverse=True)
    join = cap.modifiers.new('Gather at the top', 'WELD')
    join.merge_threshold = .00002
    cap.modifiers.move(len(cap.modifiers)-1, 0)
    return cap


def penumbra(head, library, close):
    """Hollow cheeks and a long angular jaw in the shadow of the brim."""
    v, faces, _ = template(library, BASE_HEAD)
    x, y, z = (v*900+[0., 103.843, -279.034]).T
    side = np.abs(x)
    def patch(a, b, w, h):
        return np.exp(-((side-a)/w)**2-((z-b)/h)**2)*smooth((52.-y)/39.)
    # Leave just a little of the upper planes in the light. Cut the
    # masseters inward from the cheek ridges down to the pointed chin.
    X = x*(1.29-.205*patch(49., -66., 22., 21.)-.29*smooth((-z-78.)/42.))
    Y = .94*y-36.-7.*patch(49., -28., 20., 12.)+8.*patch(44., -56., 18., 17.)
    Y += 9.*patch(36., -2., 24., 10.)-4.*patch(13., -99., 25., 16.)
    Z = z*(1.16+.064*patch(0., -105., 25., 17.))
    keep = (z > -132.) & (z < 51.) & (Y < 72.) & (side < 74.)
    ids = keep.cumsum()-1
    triangles = [tuple(ids[list(f)]) for f in faces if keep[list(f)].all()]
    points = .001*np.column_stack([X, Y, Z])[keep]
    dye = (.0118, .0088, .0102) if close else (.0049, .0036, .0041)
    matte = surface('In shadow', dye, .88, glow=.26 if close else .52)
    bsdf(matte, 'Specular IOR Level', .002)
    face = subdiv(mesh('The face within', points, triangles, matte, head), 2)
    # Each flame swells with a syllable. The dark shape below it speaks
    # on the same beat, with most of the motion lost in the shadow.
    lower = smooth((-z-71.2)/4.2)
    hinge = smooth((42.-y)/48.)*smooth((-z-56.)/47.)
    lip = patch(3., -74., 22., 11.)
    weight = hinge+.62*lip*(lower-hinge)
    face.shape_key_add(name='Rest')
    jaw = expression(face, 'Whisper', points+weight[keep,None]*[0., .002, -.010])
    return face, jaw


class Hood:
    """A bias-cut hood between temples, nape and breastbone.

    Each course starts on one cheek, runs behind the head and returns
    to the other cheek. As the distance to the fastening shortens, the
    spare length breaks outward just under the jaw.
    """
    scale = .774
    # Measured in the head at rest. The pin is in chest coordinates.
    chin = -.14
    pin = np.array([0., -.15, 1.451])

    def __init__(self, head, velvet, void, take):
        self.take = take
        # Height, half opening, outer radius, front and back, lift at nape.
        self.cut = path([
            (.03,  .0,   .097, -.089, .141, .039),
            (.023, .059, .098, -.067, .143, .024),
            (.003, .080, .102, -.066, .147, .015),
            (-.036,.085, .108, -.071, .148, .024),
            (-.075,.088, .106, -.075, .141, .019),
            (-.116,.080, .104, -.079, .121, .023),
            (-.152,.063, .105, -.078, .116, .039),
            (-.185,.031, .113, -.077, .132, .057),
            (-.217,.0,   .122, -.075, .144, .074)], 89)
        silk, binding, lining = self.sections(0)
        ash = surface('Ash seam', (.038, .024, .043), .63, sheen=.12, grain=117, depth=.00046)
        self.cloth = fabric_mesh('Gathered cowl', silk, velvet, head, closed=False,
                                 thickness=.00084, reverse=True, inside=void)
        # Stitch the front seam below the V before applying subdivision.
        weld = self.cloth.modifiers.new('Join the collar', 'WELD')
        weld.merge_threshold = .000021
        stitch = self.cloth.vertex_groups.new(name='Throat seam')
        weld.vertex_group = stitch.name
        stitch.add([i*silk.shape[1]+j for i in range(len(self.cut)-1, len(silk))
                    for j in (0, silk.shape[1]-1)], 1., 'REPLACE')
        self.cloth.modifiers.move(len(self.cloth.modifiers)-1, 0)
        self.edge = fabric_mesh('Folded binding', binding, ash, head, closed=True,
                                thickness=.00073)
        self.inside = fabric_mesh('Recessed lining', lining, void, head, closed=True,
                                  thickness=0.)

    @classmethod
    def collar(cls, angle):
        dip = np.maximum(0., np.cos(angle))**2.84
        bias = np.hypot(np.sin(angle), .08)-.08
        dip *= 1.-1.07*bias
        return np.stack([.126*np.sin(angle), -.027-.123*np.cos(angle),
                         cls.pin[2]+.074*(1.-dip)], axis=-1).reshape(-1, 3)

    def sections(self, n):
        rot, origin, _, _ = self.take.poses[n].matrices()
        tip = (self.pin-origin)@rot/self.scale
        z, gap, w, front, back, lift = self.cut.T[:, :, None]
        v = np.linspace(0., 1., len(z))[:, None]
        u = np.linspace(0., 1., 129)[None, :]
        # Tension runs from the brow to the fastening. Even a small
        # backward tilt pulls the sides in before the chin lifts clear.
        bow = smooth((.382-np.linalg.norm(tip-[0., -.085, .012]))/.132)
        # Leave the crown fixed above the temples. Two folds buckle into
        # each other where the cheekpiece meets the collar.
        squash = np.exp(-((v-.655)/.181)**2)*smooth((1.-v)/.27)*smooth((v-.29)/.147)
        bunch = (.006+.066*bow)*squash
        gap = gap+bunch
        w = w+.856*bunch+.0027*squash
        turn = np.arcsin(np.clip(gap/w, -.99, .99))
        a = turn+2.*u*(pi-turn)
        t = (.5-.5*np.cos(tau*u))**.529
        d = (np.cos(turn)-np.cos(a))/(1.+np.cos(turn))
        flutes = (.0038*np.sin(12.*a+7.*v)+.0024*np.cos(21.*a-8.*v)+.0026*np.sin(7.*a-16.*v))
        folds = np.cos(35.*v+6.*np.cos(a))+.53*np.cos(58.*v-5.*a)
        flutes += (.0031+.0041*bow)*squash*folds
        relief = smooth(t/.22)*smooth(v/.32)*flutes
        # Follow the two turned edges with a deep fold and a narrow return.
        seam = np.minimum(u, 1.-u)
        welt = .011*np.exp(-((seam-.016)/.013)**2)-.009*np.exp(-((seam-.041)/.012)**2)
        welt += .008*np.exp(-((seam-.067)/.018)**2)
        welt = welt*smooth((v-.134)/.21)
        x = (w+relief+welt)*np.sin(a)
        y = front+(back-front)*d-.26*bunch*(1.-t)-np.cos(a)*relief-welt
        z = z+lift*t
        shape = np.stack([x, y, z], axis=2)
        # Start exactly under the band. Open out below the temple spikes.
        fixed = seat(a)
        fixed[:, :, 2] -= .229*v
        shape = fixed+smooth((v-.099)/.244)[:, :, None]*(shape-fixed)
        # Ease the opening forward under each temple and over the cheek.
        arch = np.exp(-((v-.186)/.162)**2)*smooth((v-.055)/.114)
        shape[:, :, 1] -= .023*arch*(1.-t)**5
        # The two lips meet at the throat, just above the crossed folds.
        # As the chin rises they draw the front of the collar up with it.
        collar = self.collar(u*tau)
        base = (collar-origin)@rot/self.scale
        # Keep half the distance from chin to pin when bowed. As he
        # looks up, ease into a limit just under half his face height.
        room = (self.chin-tip[2])*.5
        drop = .5*(room+.077-np.hypot(room-.077, .006))
        throat = np.array([.34*tip[0], np.clip(.46*tip[1]-.034, -.102, -.068),
                           self.chin-drop])
        # Start the vertical compression above the bend at the nape.
        # This keeps the cloth from doubling back under a bowed jaw.
        neck = np.stack([.104*np.sin(u*tau), -.042-.103*np.cos(u*tau),
                         1.51+.060*t], axis=-1).reshape(-1, 3)
        neck = (neck-origin)@rot/self.scale
        neck += (1.-t[0])[:, None]**2*(throat-neck[0])
        weight = smooth((v-.428)/.572)**1.54
        delta = neck-shape[-1]
        shape[:, :, :2] += weight[:, :, None]*delta[None, :, :2]
        shape[:, :, 2] += smooth((v-.26)/.74)*delta[None, :, 2]
        roll, liner = self.binding(shape, throat)
        return self.folds(shape, neck, base, u, t, rot, bow), roll, liner

    @staticmethod
    def binding(shape, throat):
        """Turn one strip around the opening, then line the hood behind it."""
        rim = np.concatenate([shape[:, 0], shape[-2:0:-1, -1]])
        # A single strip turns the corner under the chin. Roll it
        # towards the centre to avoid pinching the two sides of the V.
        inward = [.34*throat[0], 0., -.076]-rim
        inward[:, 1] = 0.
        inward /= np.linalg.norm(inward, axis=1, keepdims=True)
        roll = np.stack([rim+offset*inward+[0., depth, 0.] for offset, depth in
                         [(-.004,.004), (-.003,-.002), (.002,-.005), (.006,-.002),
                          (.008,.004), (.009,.011)]])
        # Turn the rolled binding under the inner band at the brow.
        roll[:, :, 1] += .008*smooth((rim[:, 2]-.014)/.016)*smooth((.048-abs(rim[:,0]))/.026)
        # Return the binding to the shell. The reverse of each panel
        # carries the lining up over the crown and down to the collar.
        liner = np.stack([roll[-1], .5*(roll[-1]+roll[0])+[0., .0015, 0.], roll[0]])
        return roll, liner

    @staticmethod
    def folds(shape, neck, base, u, t, rot, bow):
        """Turn the lower rim back underneath the hood, over the yoke."""
        from scipy.ndimage import gaussian_filter

        c = np.linspace(0., 1., 41)[1:, None, None]
        scarf = neck+(base-neck)*c
        fall = c[:, :, 0]
        side = np.sin(u*tau)
        arc = np.cos(u*tau)
        tension = np.linalg.norm(neck[0]-base[0])
        gathered = smooth((.102-tension)/.057)
        tie = np.sin(pi*fall)
        diagonal = 9.2*fall+3.7*side+2.*arc-.6
        rolloff = .75+.19*np.sin(5.*tau*u+1.8*fall)
        crease = np.cos(diagonal)+.39*np.sin(18.*fall+4.1*side)+.27*np.sin(11.*fall+3.*arc)
        ruffle = tie*(.005+.0051*(1.-.48*gathered)*crease*rolloff)
        scarf[:, :, 1] -= ruffle*arc
        scarf[:, :, 0] += ruffle*side
        scarf[:, :, 2] += tie*.004*side
        # Roll the two lower edges onto the collar. A bias fold crosses
        # the throat and spreads outwards under the jaw as he looks down.
        # Only the turned-under allowance meets the seat of the mantle.
        border = .694+.118*side+.042*np.sin(5.*tau*u)
        lip = np.exp(-((fall-border)/.186)**2)*smooth((1.-fall)/.212)
        pleat = np.exp(-((fall-.314-.189*side)/.144)**2)*tie
        loose = (.009+.006*bow+.003*np.cos(5.*tau*u))*lip
        loose += (.009+.008*bow)*pleat
        slope = (.002+.007*bow)*lip-.004*pleat
        back = .48+.52*smooth(arc+.57)
        drape = np.stack([loose*side, -loose*arc, slope], axis=-1)*back[:, :, None]
        scarf += drape@rot
        # The bias creases approach the front on two diagonals, with
        # one side tucked under the other at the centre of the V.
        cross = (.9-arc+.085*side)**2
        falloff = np.exp(-cross/.54)
        ridge = np.cos(12.*fall+8.5*abs(side+.07)+.46*side)
        scarf[:, :, 1] -= .007*tie*falloff*ridge
        cloth = np.concatenate((shape, scarf))
        # Dampen corrugations where the lower hem turns onto the shoulders.
        height = np.linspace(0., 1., len(cloth))[:, None]
        smooth_panel = gaussian_filter(cloth, (2.45, 1.71, 0.), mode='nearest')
        relax = smooth((height-.37)/.172)*smooth((.829-height)/.074)*smooth(t/.16)
        cloth += relax[:, :, None]*(smooth_panel-cloth)
        return cloth

    def pose(self, n):
        for ob, points in zip((self.cloth, self.edge, self.inside), self.sections(n)):
            fit(ob, points)


class Lich:
    def __init__(self,head,c,take,library):
        self.take=take
        self.velvet=cloth('Iridescent black',0x140c1c,.081,.648)
        bsdf(self.velvet,'Specular IOR Level',.146)
        # Catch broken highlights along the cowl, like crushed velvet.
        from craft import relief, variation
        relief(self.velvet,variation(self.velvet,57.,5,distortion=.344),.0018,.82)
        void = emitter('Light trap', (.00042, .00028, .00061), 1.)
        self.cap = canopy(head,self.velvet,void)
        self.face, self.jaw = penumbra(head, library, take.role == 'vision')
        self.hood = Hood(head, self.velvet, void, take)
        if take.role == 'vision':
            from craft import lamp
            lamp('Under the hood', (-.085,-.18,.024), (.69,.733,1.), .191, .112,
                 (0.,-.035,-.073), parent=head)
        existing = set(head.children_recursive)
        crown(head,c)
        self.regalia = [ob for ob in head.children_recursive if ob not in existing]
        self.fire=emitter('Glare',(1.,.012,.0),5.)
        glow=shader_node(self.fire,'VertexColor',layer_name='Flame')
        paint(self.fire,self.fire.node_tree.nodes['Emission'].inputs[0],glow.outputs[0])
        self.eyes=[]
        for side in (-1,1):
            joint=link('Glimmer',pos=(side*.046,-.062,.002),parent=head,
                       rot=(.0,-side*.343,side*.089))
            # Taper both ends into crackling vermilion. This surface sits
            # behind the lip so the far eye is occluded during a turn.
            u=np.linspace(-1.,1.,56)[None,:]
            v=np.linspace(-1.,1.,31)[:,None]
            edge=(1.-u*u)**.73
            lens=np.stack(np.broadcast_arrays(.027*u,-.004*(1.-v*v)*edge,
                      .008*v*edge+.00042*np.sin(2.*pi*u)*edge),axis=2)
            ob=fabric_mesh('Red slit',lens,self.fire,joint,closed=False,smooth=0,thickness=0.)
            color=ob.data.color_attributes.new(name='Flame',type='FLOAT_COLOR',domain='POINT')
            a=np.exp(-10.*v**2)*edge
            rgb=np.stack((a,.003*a**4,.001*a**5,np.ones_like(a)),axis=2)
            color.data.foreach_set('color',rgb.astype(np.float32).ravel())
            self.eyes.append(joint)
        head.scale=(self.hood.scale,)*3

    def pose(self,n):
        p=self.take.poses[n]
        self.hood.pose(n)
        self.jaw.value = p.breath
        # The slits contract rather than closing with human eyelids.
        flare=.997+1.34*p.breath+.565*p.frown-.618*p.blink
        for side,joint in zip((-1,1),self.eyes):
            joint.rotation_euler.y=-side*(.298+.16*p.frown)
            joint.scale.z=(.834+1.17*p.breath-.436*p.blink)*(1. if self.take.role=='vision' else 2.06)
        radiance(self.fire,(3.731 if self.take.role=='vision' else 8.4)*flare)


class Undertunic:
    """One length of damask from under the yoke over the two hips."""

    def __init__(self, root, figure, cloth):
        self.figure = figure
        cut = Doublet(figure)
        self.chest = cut.cut(None, None, 1.055, 1.483, .009, .0031)[::-1]
        self.out = cut.out
        self.a = cut.axis[None, :]
        self.t = np.linspace(0., 1., 23)[:, None]
        z = figure.neutral[:, 2]
        arms = figure.weights[:, [1, 2, 6, 7]].sum(axis=1)
        self.hips = (arms < .1) & (z > .515) & (z < 1.269)
        self.shirt = fabric_mesh('Long doublet', self.points(0), cloth, root, thickness=.004)

    def points(self, n):
        from scipy.ndimage import gaussian_filter1d
        from anatomy import align
        from drape import unit
        p = self.figure.poses[n]
        origin = np.array([0., .017, .937])
        # Bisect the flexion at the hip. Shorten the sides on the
        # outside of the thighs and let the centre fall a little lower.
        up = np.array([0., 0., 1.])
        down = unit(np.mean([k-h for h, k, _ in p.legs.values()], axis=0)@p.spin)
        frame = align(up, up-.74*down)
        a, t = self.a, self.t
        start = (self.chest[-1]-origin)@frame
        front = .5-.5*np.cos(a)
        hem = .012-.121*front**6-.073*(1.-front)**4+.002*np.sin(3.*a-.7)
        hem += .062*front*smooth((-down[1]-.41)/.51)
        z = start[:, 2]+t*(hem-start[:, 2])
        skin = ((self.figure.frames[n, self.hips]-p.origin)@p.spin-origin)@frame
        planes = self.out[::4, :2].T
        support = skin[:, :2]@planes
        levels = np.linspace(z.min()-.001, z.max()+.001, 41)
        contour = []
        for h in levels:
            dz = skin[:, 2]-h
            active = np.abs(dz) < .126
            contour.append((support[active]-10.*dz[active, None]**2).max(axis=0))
        line = (z-levels[0])/(levels[1]-levels[0])
        j = line.astype(int)
        bound = np.array(contour)
        extent = bound[j]+(bound[j+1]-bound[j])*(line-j)[:, :, None]
        fold = .0019*np.sin(17.*a-1.3*t)+.0012*np.sin(23.*a+.75*t)
        allowance = .009+.83*fold+.0011*np.sin(5.*a-2.*t)
        allowance += (.005+.008*front)*smooth((-down[1]-.28)/.53)
        centre = start[:, :2].mean(axis=0)*(1.-t)
        ray = unit(start[:, :2]-start[:, :2].mean(axis=0))
        support = extent-(centre@planes)[:, None]+allowance[:, :, None]
        radius = (support/np.maximum(.001, ray@planes)).min(axis=2)
        radius = gaussian_filter1d(radius, 1.35, axis=1, mode='wrap')
        local = np.dstack((centre[:, None]+ray*radius[:, :, None], z))@frame.T+origin
        # Damp changes in the stretched bias at the waist. Continue
        # the folds from the chest down to the weight of the hem.
        net = np.concatenate((self.chest, local[1:]))
        ease = np.sin(np.linspace(0., pi, 46))[:, None, None]
        band = net[-46:]
        band += ease*(gaussian_filter1d(band, 4.3, axis=0)-band)
        edge = self.chest[-1, :, :2]
        fall = edge-gaussian_filter1d(edge, 2., axis=0, mode='wrap')
        net[-22:, :, :2] += fall*(.91-.36*t[1:, :, None])
        # Ease the side seam around the leg with a small bias from the shoulder.
        net[-44:, :, 0] += .009*np.sin(np.linspace(0., pi, 44))[:, None]*np.sin(a)**3
        return net@p.spin.T+p.origin

    def pose(self, n):
        fit(self.shirt, self.points(n))


class Shroud:
    """A narrow tunic and close hose ahead of a separate torn train."""
    def __init__(self, root, body, c, f):
        self.f = f
        # Rjak leans forward under the crown. Follow that line from
        # between the shoulder blades to the neck inside the hood.
        neck = smooth((f.neutral[:, 2]-1.436)/.126)*smooth((.196-abs(f.neutral[:, 0]))/.092)
        nape = neck > 0.
        for frame, pose in zip(f.frames, f.poses):
            pts = (frame[nape]-pose.origin)@pose.spin
            pts[:, 0] *= 1.-.18*neck[nape]
            pts[:, 1] -= (.049+.21*pts[:, 1])*neck[nape]
            pts[:, 2] -= .035*neck[nape]
            frame[nape] = pts@pose.spin.T+pose.origin
        silk = cloth('Midnight velvet', 0x20102c, .065, .728)
        damask = cloth('Amethyst silk', 0x371144, .055, .74)
        lining = cloth('Smoked lining', 0x0d0814, .042, .64)
        for fabric in (silk, damask, lining):
            bsdf(fabric, 'Specular IOR Level', .106)
        self.lag = spring(f.take, [[p.hip.x,p.hip.y,p.spine.z,p.gust] for p in f.take.poses],
                          force=38., drag=9.2)
        self.cloak = fabric_mesh('Torn mantle', self.points(0), silk, root, inside=lining,
                                 closed=False, thickness=.0047)
        arms = f.weights[:, [1,2,6,7]].sum(axis=1)
        high = f.neutral[:,2] > .115
        fitted(f, silk, (high & (arms < .28)) | ((arms >= .28) & (f.neutral[:,2] > .981)))
        # The collar continues inside the cowl. Keep the light from
        # catching the neck behind the chin when he leans over the book.
        within = (f.neutral[:, 2] > 1.47) & (abs(f.neutral[:, 0]) < .111)
        fitted(f, emitter('Inside the collar', (.0005, .00034, .00062), 1.), within)
        self.moving = [Undertunic(root, f, damask)]
        # Smoked sleeves turn up to reveal the damask at the wrist.
        self.sleeves = [HangingSleeve(root, f, s, lining, damask, silk,
                         [(-.039,.061),(.024,.079),(.142,.071),(.285,.058),(.394,.062),
                          (.528,.063),(.586,.058),(.612,.056)], drop=.269, fold=.0028)
                        for s in (-1,1)]
        self.yoke(body, silk, damask, lining)

    @staticmethod
    def yoke(body, silk, damask, lining):
        """Support the loose hood above a separate shoulder mantle."""
        a = np.linspace(0., tau, 128, endpoint=False)[None, :]
        base = Hood.collar(a)
        side, front = np.sin(a), np.cos(a)
        v = np.linspace(0., 1., 48)[:, None]
        pleats = .004*np.sin(10.*a+2.1*v)+.0025*np.cos(15.*a-5.*v)
        bias = (.44+.56*v)*pleats
        dip = np.maximum(0., front)**2.71
        x = side*(.219+bias-.017*side**6)
        y = .013-front*(.172+bias)
        z = 1.479-.123*dip+.84*bias+.049*side**8+.032*(np.hypot(side,.1)-.1)*dip
        high = np.stack((x, y, z), axis=-1)
        lift = np.sin(pi*v)
        wave = .59*np.cos(12.*v+5.*side-1.)+.36*np.sin(15.*v+4.*front)
        rise = lift*(.007+.0025*wave+.31*pleats)
        roll = lift*(.0038+.0023*wave+.0016*np.cos(8.*a+1.3*v))
        mid = base+(high-base)*v[:, :, None]
        mid[:, :, 0] += roll*side
        mid[:, :, 1] -= roll*front
        mid[:, :, 2] += rise
        fabric_mesh('Mantle', mid, silk, body, inside=lining, reverse=True, thickness=.0023)
        closed(body, mid[-1], damask, .0031)
        # A second fall under the shoulder seam. The upper hem and
        # both rows of piping follow the same arc over the arms.
        low = mid[-1:]*[.896,.922,1.]+[0.,0.,.004]
        flap = low+(mid[-1:]*[.971,.967,1.]-low)*v[:, :, None]
        flap[:, :, 2] -= v*(.037-.012*side**6+.003*np.sin(6.*a))
        fabric_mesh('Underfold', flap, silk, body, inside=lining, reverse=True, thickness=.0026)
        closed(body, flap[-1], lining, .0027)

    def points(self, n):
        k = self.f.poses[n]
        x, y, twist, gust = self.lag[n]
        u = np.linspace(0., 1., 72)[:, None]
        a = np.linspace(-1., 1., 129)[None, :]
        phase = a+.033*np.sin(3.6*u+.071*gust)
        fold = .014*np.sin(15.*phase+1.3*u)+.009*np.sin(26.*phase-.287*u)
        fold += .0034*np.sin(43.*phase-1.65*u)
        w = .173+.036*u+.021*np.sin(6.*u+a)
        top = np.stack((a*w, .133-.109*a*a+fold+.21*u,
                        1.481-.019*a*a-1.355*u+.42*fold), 2)@k.spin.T+k.origin
        rags = .04+.155*np.sin(6.5*a+.32)**2+.063*np.sin(15.*a-.47)**2
        rags += .037*np.sin(34.*a)**2
        # Let the weight draw the back straight, with just a little
        # delayed motion at the trailing points. Both feet stay exposed.
        hem = np.stack((x+w*a-.017*gust*u+.037*np.sin(5.*u+twist),
                        y+.264+.074*u-.101*a*a+1.91*fold+.009*gust,
                        1.504*(1.-u)+(.051+rags)*u**4), axis=2)
        return top+smooth((u-.043)/.63)[:, :, None]*(hem-top)

    def pose(self, n):
        fit(self.cloak, self.points(n))
        for part in self.moving+self.sleeves:
            part.pose(n)
