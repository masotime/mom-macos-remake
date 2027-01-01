"""A single piece of cloth from one wrist through the chest to the other.

The sleeve heads double as the side edges of two shaped panels. The panels
meet under the arms and over the shoulders. The only free boundaries of the
garment are the neck, waist and cuffs. All lengths are in metres.
"""
from math import pi
import numpy as np

from tailoring import DRESS, RING, ROWS, SIDES, tube, unit

SPAN = RING//2
WIDTH = 24
WAIST = 5
HEIGHT = WAIST+SPAN
SLEEVES = 2*ROWS*RING


def edge(side,front,k):
    # The two cuffs are wound in opposite directions in body space.
    j = (SPAN-k if (side>0)==front else SPAN+k)%RING
    return SIDES.index(side)*ROWS*RING+j


def cut():
    """Indices, triangles and UV coordinates. Never split a sewing line for UVs."""
    a = np.arange((HEIGHT+1)*(WIDTH+1)).reshape(HEIGHT+1,WIDTH+1)
    panels = np.stack([a,a+a.size])
    # Share vertices at the underarm, the shoulder and along both armholes.
    panels[1,:WAIST,[0,-1]] = panels[0,:WAIST,[0,-1]]
    for j in (range(6), range(WIDTH-5,WIDTH+1)):
        panels[1,-1,j] = panels[0,-1,j]
    for front,grid in enumerate(panels):
        for j,side in zip([0,-1],SIDES):
            grid[WAIST:,j] = -1-edge(side,front,np.arange(SPAN+1))
    internal = panels>=0
    panels[internal] = SLEEVES+np.unique(panels[internal],return_inverse=True)[1]
    panels[~internal] = -1-panels[~internal]

    def quads(grid):
        return np.stack([grid[:-1,:-1],grid[:-1,1:],grid[1:,1:],grid[1:,:-1]],axis=-1).reshape(-1,4)
    ids = a.ravel()
    q = quads(a)
    tris = np.vstack([q[:,[0,1,2]],q[:,[2,3,0]]])
    faces = [tube(ROWS,RING)+i*ROWS*RING for i in range(2)]
    maps = []
    for front,grid in enumerate(panels):
        refs = tris if front else tris[:,::-1]
        faces.append(grid.ravel()[refs])
        v,u = divmod(ids[refs],WIDTH+1)
        maps.append(np.stack([(u if front else WIDTH-u)/WIDTH,v/HEIGHT],axis=-1))
    return panels,np.vstack(faces).astype(np.int32),np.vstack(maps)


PANELS,FACES,TEX = cut()
COUNT = PANELS.max()+1


def panels(take):
    """Cut a fluted front and back with the grain running up the spine."""
    x = np.linspace(-1.,1.,WIDTH+1)[None,:]
    k = (np.arange(HEIGHT+1)[:,None]-WAIST)/SPAN
    arm = np.maximum(k,0.)
    curve = np.sin(pi*arm)
    upper = np.sin(pi*.5*arm)**2
    rise = np.where(k<0.,1.162+.065*(k*SPAN/WAIST+1.),1.227+.331*arm)
    z = rise-.016*np.abs(x)**4*upper
    z -= .009*upper*(1.-x*x)
    width = take.build*np.interp(rise,[1.152,1.227,1.37,1.54,1.558],[.174,.19,.213,.219,.213])
    rounded = np.cos(.5*pi*x)
    # A round waist transitions to an oval opening around the upper arm.
    # Finish with a wide neck opening and short shoulder seams.
    flat = np.minimum(1.,1.42*curve+upper)
    across = width*(flat*x+(1.-flat)*np.sin(.5*pi*x))
    collar = np.sqrt(np.maximum(0.,1.-(x*12./7.)**2))
    apex = arm**8
    depth = np.interp(rise,[1.152,1.227,1.37,1.47,1.558],[.151,.157,.183,.171,.125])
    rim = .144*curve
    volume = np.sqrt((depth*rounded)**2+(rim*x)**2)
    volume = volume*(1.-apex)+apex*.107*collar
    points = np.zeros((COUNT,3))
    for front,grid in enumerate(PANELS):
        side = -1 if front else 1
        chest = .026 if front else 0.
        pleat = np.cos(19.*x+4.*arm)+.61*np.sin(32.*x-1.3*arm)
        gather = np.sin(6*pi*arm-3.*x)+.51*np.cos(11*pi*arm+7.*x)
        extra = (.006*pleat+.005*gather+chest*curve)*volume/.17
        if front and take.index in (2,9,11,13):
            extra += .020*curve**3*np.exp(-((np.abs(x)-.42)/.37)**2)
        y = .018+side*(volume+extra)
        points[grid] = np.stack([across,y,z],axis=-1)
        # Cut the sash into the pinned waist courses. Its top edge cannot
        # poke through the hanging sleeve when the arms close in front.
        step = np.array([[1.062,.222,.202],[1.115,.21,.194],[1.164,.202,.186]])
        arc = pi*.5*x
        front_lift = (.018*rounded**4 if front else 0.)
        points[grid[:3]] = np.stack([step[:,1:2]*take.build*np.sin(arc),
                                      .015+side*step[:,2:3]*rounded,
                                      step[:,:1]+front_lift+0*x],axis=-1)
        for row in (3,4):
            v = (row-2)/3
            points[grid[row]] = (1.-v)*points[grid[2]]+v*points[grid[5]]
    return points


def transform(take,points):
    spin = np.array([p.spine.to_matrix() for p in take.poses])
    chest = np.array([p.chest() for p in take.poses])
    return points@spin.transpose(0,2,1)+chest[:,None,:]


def shoulder(take,axis,side):
    """Start from a dressed T-pose. The performer's first pose follows."""
    v = np.linspace(0.,1.,ROWS)
    arm = np.column_stack([side*(.213*take.build+.62*v),.018-.043*v,1.448+.049*v])
    p = take.poses[0]
    rest = arm@np.asarray(p.spine.to_matrix()).T+np.asarray(p.chest())
    final = axis.copy()
    # Set the shoulder at the deltoid. Keep the hand markers at the wrist.
    shift = transform(take,arm[:1])-axis[:,:1]
    final += shift*np.maximum(0.,1.-v[None,:,None]/.48)**2
    ease = np.linspace(0.,1.,DRESS-14+1)[:-1,None,None]
    ease = ease*ease*(3.-2.*ease)
    path = np.concatenate([rest+ease*(final[0]-rest),np.repeat(final[:1],14,axis=0),final])
    along = unit((path[:,-1]-path[:,0])*[1.,1.,0.])
    return path,along,np.cross(along,[0.,0.,1.])


def lining(take,skirt,body):
    """Leave the upper shell free to fold between the clasp and girdle."""
    n = len(skirt)
    # Follow the skirt as far as the hips. The transition to the chest
    # must remain inside the shirt even in the deepest part of the bow.
    hem = body[DRESS:].reshape(n,-1,24,3)[:,:12]
    a = np.arange(24)*2*pi/24
    # The upper pleats turn with the pelvis. Fit ellipses in their own
    # tilted planes, above the horizontal courses used at the ankles.
    # Use their first Fourier mode for the axes, then contain every crest.
    pleats = skirt[:,[40,42,44]]
    center = pleats.mean(axis=2,keepdims=True)
    u = pi/2+np.arange(skirt.shape[2])*2*pi/skirt.shape[2]
    basis = np.stack((np.cos(u),np.sin(u)),axis=1)
    axes = (2./len(u))*basis.T@(pleats-center)
    projection = (pleats-center)@np.linalg.pinv(axes)
    factor = np.linalg.norm(projection,axis=-1).max(axis=2,keepdims=True)[...,None]
    outward = np.stack((np.cos(a),np.sin(a)),axis=1)@axes
    hips = center+outward*factor/np.cos(pi/24.)+.008*unit(outward)
    hips[:,:,18,1] -= .021
    r = np.array([[1.05,.172,.14],[1.139,.139,.106],[1.188,.144,.116],[1.257,.158,.13],
                  [1.372,.167,.141],[1.461,.162,.121],[1.502,.121,.088],[1.553,.064,.061]])
    line = np.stack([np.outer(r[:,1]*take.build,np.cos(a)),.018+np.outer(r[:,2],np.sin(a)),
                     r[:,0:1]+0*a],axis=-1)
    ribs = transform(take,line.reshape(-1,3)).reshape(n,-1,len(a),3)
    trunk = np.concatenate([hem,hips,ribs],axis=1)
    trunk = np.concatenate([np.repeat(trunk[:1],DRESS,axis=0),trunk])
    return trunk.reshape(n+DRESS,-1,3),tube(trunk.shape[1],len(a))


def sew(take,config):
    local = panels(take)
    p = take.poses[0]
    fabric = local@np.asarray(p.spine.to_matrix()).T+np.asarray(p.chest())
    cut = config['cloth'].reshape(2,ROWS,RING,3)
    # Blend the pressed shoulder into the extra length below the elbow.
    # This affects only the rest pattern. The solver then owns every fold.
    for i,side in enumerate(SIDES):
        top = fabric[i*ROWS*RING:i*ROWS*RING+RING]
        off = top-cut[i,0]
        v = np.linspace(0.,1.,ROWS)[:,None,None]
        alpha = np.maximum(0.,1.-v/.45)**2
        cut[i] += off*alpha
        if take.ritual:
            # Press the deepest part of the bell outward so the skirt
            # starts inside the coat, even on the narrowest shoulders.
            drop = (.5-.5*np.cos(np.arange(RING)*2*pi/RING))**1.48
            # Keep the book arm over the elbow as it opens. A deep
            # outward press would send the whole fold under the wrist.
            ease = .031 if take.index == 0 and side > 0 and take.role in ('study', 'summon') else .157
            cut[i,:,:,0] += side*ease*np.sin(pi*v[:,:,0])**1.27*drop
    # Pin the neckline, belt and a few darts. Let the seam itself carry
    # load so lifting an arm draws the silk across the shoulder and chest.
    keep = (config['pins']%(ROWS*RING))//RING>=4
    pins = config['pins'][keep]
    seam = config['seam'][:,keep]
    fabric[:SLEEVES] = cut.reshape(-1,3)
    ease = np.clip(1.-np.arange(DRESS)/(DRESS-14),0.,1.)
    seam[:DRESS] += (ease**2*(3.-2.*ease))[:,None,None]*(fabric[pins]-seam[0])
    anchor = np.unique(np.r_[PANELS[:,:3].ravel(),PANELS[:,-1].ravel(),
                             PANELS[:,WAIST,[0,-1]].ravel()])
    fixed = transform(take,local[anchor])
    fixed = np.concatenate([np.repeat(fixed[:1],DRESS,axis=0),fixed])
    config.update(cloth=fabric,faces=FACES,pins=np.r_[pins,anchor],
                  seam=np.concatenate([seam,fixed],axis=1))

# The turned neck binding is sewn over the pinned part of the yoke.
# Connect directly to that edge, keeping the upper chest a single surface.
NECK = np.r_[PANELS[1,-1,5:19],PANELS[0,-1,19:5:-1]]
BAND = 9
TRIM = tube(BAND,len(NECK))
TRIM_FACES = np.vstack([FACES,np.r_[NECK,np.arange(COUNT,COUNT+(BAND-1)*len(NECK))][TRIM]])


def gather(frames):
    """Cinch the pinned waist beneath Merlin's braided cord.

    The solved shell marks the outside of the dressed waist, including
    the belt. Tuck the wool *inside* that envelope before adding the
    yarns. A belt laid over the shell snags the sleeve during the bow.
    """
    points = frames.copy()
    rings = np.concatenate((PANELS[1, :3, :-1], PANELS[0, :3, :0:-1]), axis=1)
    waist = points[..., rings, :]
    centre = .5*(waist[..., :1, :]+waist[..., 24:25, :])
    radial = unit(waist-centre)
    pressure = np.array([.009, .031, .011])[:, None, None]
    waist -= pressure*radial
    points[..., rings, :] = waist
    return points


def bind(points):
    rim = points[NECK]
    center = rim.mean(axis=0)
    x = unit(rim[len(NECK)//2]-rim[0])
    y = rim[3*len(NECK)//4]-rim[len(NECK)//4]
    up = unit(np.cross(x,y))
    # Follow the actual deformed neck ring. The final turn tucks down
    # against the throat. Only the bound neckline has this rolled finish.
    f = np.arange(1,BAND)[:,None]/(BAND-1)
    roll = np.sin(pi*f)
    r = 1.-.65*f**1.68+.041*np.sin(3*pi*f)
    gather = .003*np.cos(np.arange(len(NECK))*6*pi/len(NECK)+4.1*f)
    z = .027*roll+gather*roll-.019*f*f
    rows = center+r[...,None]*(rim-center)+z[...,None]*up
    return np.vstack([points,rows.reshape(-1,3)])


def texture_coordinates(points):
    """Cut the pattern on the grain of each panel and around each flared bell."""
    tex = []
    for cloth in points[:SLEEVES].reshape(2,ROWS,RING,3):
        closed = np.concatenate([cloth,cloth[:,:1]],axis=1)
        length = np.linalg.norm(np.diff(closed,axis=1),axis=-1).mean(axis=0)
        u = np.r_[0.,np.cumsum(length)/length.sum()]
        row,col = divmod(tube(ROWS,RING),RING)
        wrap = (col==RING-1).any(axis=1,keepdims=True)
        tex.append(np.stack([u[np.where(wrap&(col==0),RING,col)],row/(ROWS-1)],axis=-1))
    body = TEX.copy()
    u,row = body[:,:,0],body[:,:,1]*HEIGHT
    sash = row.max(axis=1)<=2.
    v = (row-2.)/(HEIGHT-2.)
    body[:,:,1] = v+.139*np.sin(pi*v)*np.sin(pi*u)**2
    body[sash,:,1] = row[sash]/2.
    tex.append(body)
    row,col = divmod(TRIM,len(NECK))
    wrap = (col==len(NECK)-1).any(axis=1,keepdims=True)
    tex.append(np.stack([np.where(wrap&(col==0),1.,col/len(NECK)),row/(BAND-1)],axis=-1))
    ids = np.r_[np.zeros(len(FACES)-len(body)),np.where(sash,3,1),np.full(len(TRIM),2)]
    return np.vstack(tex),ids


class Coat:
    """Render the solver's triangles, including both armholes, as one mesh."""
    def __init__(self,root,costume,frames):
        from craft import mesh
        from vestments import heraldry
        self.frames = frames
        self.cloth = gather(frames) if costume.index == 0 else frames
        uv, material = texture_coordinates(frames[0])
        ob = self.surface = mesh('Joined robe',bind(self.cloth[0]),TRIM_FACES.tolist(),costume.fabric('sleeve',lined=True),root)
        ob.data.uv_layers.new(name='Cut').data.foreach_set('uv',uv.astype(np.float32).ravel())
        for part in ('surcoat','yoke','belt'):
            ob.data.materials.append(costume.fabric(part))
        self.brooch = None
        if costume.index==0:
            # The opening between the two emerald turnbacks reveals
            # the same blue underdress that falls to the floor.
            ob.data.materials.append(costume.fabric('skirt'))
            start = len(FACES)-len(TEX)//2
            strip = abs(TEX[len(TEX)//2:, :, 0].mean(axis=1)-.5) < 2./WIDTH
            material[start:len(FACES)][strip] = 4
            # Continue the turned edge over the last course of each
            # bell. Its two faces share the moving seam at the wrist.
            ob.data.materials.append(costume.fabric('binding'))
            material[(material == 0) & (uv[:, :, 1].min(axis=1) >= 1.-1./(ROWS-1))] = 5
        ob.data.polygons.foreach_set('material_index',material.astype(np.int32))
        if costume.index==0:
            return
        self.brooch = heraldry(root,(0.,0.,0.),.043,costume,point=1.14)
        self.brooch.rotation_mode = 'QUATERNION'
        self.pose(0)

    def pose(self,n):
        from brocade import fit
        from mathutils import Matrix
        points = self.cloth[n]
        fit(self.surface,bind(points))
        if self.brooch is None:
            return
        # The clasp is sewn to the left breast. The tangents let the
        # setting ride with the folds during the bow and counter-turn.
        panel = points[PANELS[1]]
        i,j = 23,7
        right = unit(panel[i,j+2]-panel[i,j-2])
        inside = unit(np.cross(panel[i+3,j]-panel[i-3,j],right))
        up = np.cross(right,inside)
        self.brooch.location = panel[i,j]-.007*inside
        self.brooch.rotation_quaternion = Matrix(np.column_stack((right,inside,up))).to_quaternion()
