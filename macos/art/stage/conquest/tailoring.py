"""Patterns and kinematic colliders for the long ceremonial sleeves.

Use the pose and the simulated skirt before applying camera rotation.
A garment is one annulus. Its inside and outside share all the folds.
Only the crown seam and the small gathers at each end are constrained.
"""
from pathlib import Path

import numpy as np

from blocking import FPS


ROWS, RING = 21, 56
DRESS = 84
ROOT = Path(__file__).resolve().parent
CLOTH = ROOT/'motion'
SCALE = 16384
SIDES = (-1,1)


def unit(v):
    return v/np.linalg.norm(v,axis=-1,keepdims=True)


def tube(rows, ring):
    """Triangles for a cylindrical mesh without a doubled UV seam."""
    ids = np.arange(rows*ring).reshape(rows,ring)
    ids = np.column_stack((ids,ids[:,0]))
    faces = np.stack((ids[:-1,:-1],ids[:-1,1:],ids[1:,1:],ids[1:,:-1]),axis=-1).reshape(-1,4)
    return np.vstack((faces[:,[0,1,2]],faces[:,[2,3,0]])).astype(np.int32)


def shoulder(centres,side):
    """The piece is dressed before the shot and settles over the hip."""
    u = np.linspace(0.,1.,ROWS)
    hanger = np.column_stack((side*(.49+.521*u),-.056-.301*u,1.551+.136*u))
    ease = np.linspace(0.,1.,DRESS-14+1)[:-1,None,None]
    ease = ease*ease*(3.-2.*ease)
    path = np.concatenate((hanger+ease*(centres[0]-hanger),np.repeat(centres[:1],14,axis=0),centres))
    along = unit((path[:,-1]-path[:,0])*[1.,1.,0.])
    return path,along,np.cross(along,[0.,0.,1.])


def cut(path,along,width,depth):
    """Extra material below the elbow and a bias-cut, fluted cuff."""
    v = np.linspace(0.,1.,ROWS)[:,None]
    a = np.arange(RING)[None,:]*(2*np.pi/RING)
    q = .5-.5*np.cos(a)
    half = .161-.047*v+.061*v*np.sin(q*np.pi)
    crown = .094-.028*v+.012*np.sin(np.pi*v)
    drop = depth[:,None]+.062*(1.-v)+.259*np.sin(np.pi*v)**1.21
    shell = path[:,:,None,:]+(half*np.sin(a))[...,None]*width[:,None,None,:]
    shell[:,:,:,2] += crown-q*(crown+drop)
    # Shape the rest pattern once. All motion of the open hem, including
    # the folded return, will come from contact, weight and inertia.
    cloth = shell[0].copy()
    pleats = np.sin(5.163*np.pi*v+.704*q+np.sin(a))
    cloth += (.012*(.35+v)*q**.62*pleats)[...,None]*width[0]
    bias = -.143*np.sin(a)+.026*np.sin(5*a+2.*v)
    cloth += (bias*q**.68*v**1.02-.019*q*v**1.33)[...,None]*along[0]
    fixed = (q<.001) | ((v==0)&(q<.052)) | ((v==1)&(q<.067))
    seam = shell[:,fixed]
    cloth[fixed] = seam[0]
    return cloth.reshape(-1,3),np.flatnonzero(fixed.ravel()),seam


def bell(path, along, width, height, padding_up, side, *, idle=False, ritual=False, loop=0):
    """Bias cut a single bell with a supported rim around the wrist.

    The cloth at the armpit remains close to the body. Most of the
    spare length is on the underside toward the hand. A few stays
    keep the mouth from turning inside out when the arm reaches up.
    """
    v = np.linspace(0., 1., ROWS)[:, None]
    a = np.arange(RING)[None, :]*(2.*np.pi/RING)
    q = .5-.5*np.cos(a)
    drop = .184+(height-.184)*v**1.231+.065*np.sin(np.pi*v)**1.327
    # The upturned book hand straightens while the elbow is still
    # bent. Remove fullness at the elbow, leaving the mouth intact.
    open_arm = ritual and not loop and side > 0
    if open_arm:
        drop -= .055*np.sin(np.pi*v)**1.12
    crown = .095-.035*v
    # Give the hem one low point underneath the hand. The opening
    # tapers towards that point. The underside has no crossed pleat.
    half = .117-.021*v+.026*np.sin(np.pi*v)
    broad = half*(1.-.591*v*q**1.4)*np.sin(a)
    down = crown-q*(crown+drop)
    cloth = path[0, :, None, :]+broad[..., None]*width[0]
    cloth[:, :, 2] += down
    # A little ease across the arm lets the elbow flex unhindered.
    f = np.sin(24.*v+q*5.+np.sin(a))*np.sin(v*np.pi)
    cloth += (.012*f*np.sin(a))[..., None]*width[0]
    cloth[:, :, 2] += .011*f*(1.-q)
    cloth += (.023*q*v**1.25)[..., None]*along[0]
    # Turn the cross-grain towards the rim in the flat pattern too.
    # Otherwise the last pleat folds over the one before it as soon
    # as the arm tilts down into the first gesture.
    bias = .036*side
    if ritual:
        bias = (-.011 if side < 0 else .036) if loop else (.028 if side < 0 else .021)
    if ritual:
        cloth += (bias*v**2.76*np.sin(a)*q**.68)[..., None]*along[0]
    # Top seam and the stiffened part of the hem. At the top they
    # follow the axis of the wrist. The underside hangs vertically,
    # lagging the hand as it comes up into the light.
    y = width[:, None, :]
    x = along[:, None, :]
    upper = padding_up[:, -1:, :]
    rim = path[:, -1:, :]+y*broad[-1, :, None]
    balance = np.clip((q-.024)/.317, 0., 1.)
    balance = (balance*balance*(3.-2.*balance))[:, :, None]
    plumb = np.array([.0, .0, 1.])
    rim += (upper+(plumb-upper)*balance)*down[-1, :, None]
    # Set the lower sweep on the bias. A little slack in each
    # return trails the wrist on the rise, then settles under it.
    from scipy.ndimage import gaussian_filter1d
    anchor = path[:, -1:]
    drift = gaussian_filter1d(anchor, 2.6, axis=0, mode='nearest')-anchor
    velocity = np.gradient(anchor, axis=0)
    lag = np.clip(2.6*drift-2.48*velocity, -.067, .067)
    if loop:
        # On a repeated invocation the first and last velocities
        # are neighbours, including the warm-up before the first pose.
        period = anchor[DRESS+loop:]
        drift = gaussian_filter1d(period, 2.6, axis=0, mode='wrap')-period
        speed = (np.roll(period, -1, axis=0)-np.roll(period, 1, axis=0))*.5
        sweep = np.clip(2.6*drift-2.48*speed, -.067, .067)
        lag[DRESS:] = np.concatenate([sweep[-loop:], sweep])
    lag[:DRESS] *= np.linspace(0., 1., DRESS)[:, None, None]
    lag[:, :, 2] *= .23
    # The bias opens the rim around the underside of the wrist.
    rim += (.023*x+lag)*q[:, :, None]
    rim += (bias*x)*(np.sin(a)*q**.68)[:, :, None]
    top = path+padding_up*crown
    tacks = np.arange(0, ROWS-1, 3)
    stops = (np.array([0, 1, 2, 3, 4, 7, 20, 24, 28, 33, 39, 44, 49, 52, 53, 54, 55])
             if idle else np.arange(RING))
    pins = np.r_[tacks*RING, (ROWS-1)*RING+stops]
    seam = np.concatenate([top[:, tacks], rim[:, stops]], axis=1)
    low = np.array([6, 10, 14, 17, 19] if open_arm else [13, 17, 19])
    plait = path[:, low]+x*.019+lag*v[low, 0][None, :, None]
    plait[:, :, 2] -= drop[low, 0]
    if ritual and not loop:
        raised = np.clip((path[:, -1, 2]-path[:, 0, 2]-.116)/.393, 0., 1.)
        lift = np.array([.061, .068, .061, .043, .016] if open_arm else [.087, .052, .018])
        plait[:, :, 2] += raised[:, None]*lift
        if open_arm:
            # As the wrist rises, draw the bias back towards the
            # elbow along the lower seam. The lining and the outer
            # velvet hang together on either side of this fold.
            fan = np.clip((path[:, -1, 2]-path[:, 0, 2]+.235)/.265, 0., 1.)
            fan *= fan*(3.-2.*fan)
            fan[:DRESS] *= np.linspace(0., 1., DRESS)
            plait -= x*(fan[:, None]*np.array([.047, .050, .036, .019, .006]))[:, :, None]
            plait[:, :, 2] += fan[:, None]*np.array([-.003, .0, -.005, -.002, .0])
    pins = np.r_[pins, low*RING+RING//2]
    if idle:
        ease = np.clip(np.arange(len(path))/(DRESS-14.), 0., 1.)
        open_out = np.array([.078, -.052, .014])*(ease*ease*(3.-2.*ease))[:, None]
        seam[:, len(tacks):] += open_out[:, None]*(np.clip((q[:, stops]-.436)/.538, 0., 1.)**1.49)[:, :, None]
        plait += open_out[:, None]*v[low, 0][None, :, None]
    seam = np.concatenate([seam, plait], axis=1)
    cloth = cloth.reshape(-1, 3)
    cloth[pins] = seam[0]
    return cloth, pins, seam


def gather(cloth,pins,seam,side,low_hand):
    """Cut extra length into the formal sleeves before they are dressed."""
    crown = cloth.reshape(ROWS,RING,3)
    v = np.linspace(0.,1.,ROWS)[:,None]
    a = np.arange(RING)[None,:]*(2*np.pi/RING)
    q = .5-.5*np.cos(a)
    along = crown[-1,0]-crown[0,0]
    along[2] = 0.
    along = unit(along)
    width = np.cross(along,[0.,0.,1.])

    # Press diagonal pleats at the shoulder to take up the extra length
    # when the shorter supporting seam is sewn down over the padded arm.
    phase = 32.*v+7.*q-.98*np.sin(9.*v+q)+1.4*np.cos(a)
    fold = (np.sin(phase)+.187*np.sin(1.91*phase))*np.sin(np.pi*v)**.62
    rib = fold*(1.-q)**1.94
    offset = ((.022 if side<0 else .016)*rib*np.sin(a))[...,None]*width
    offset[:,:,2] += .014*rib
    offset += (.069*(v-.5)+.012*np.sin(2*np.pi*v))[...,None]*along
    if side>0:
        # A short outer point leaves the book hand free.
        offset[:,:,2] += (.287*v**2.5-.077*np.sin(np.pi*v)**2)*q**1.23
        offset -= (.157*v**1.4*q**1.05)[...,None]*along
        offset += (.031*v**1.65*q*np.sin(a))[...,None]*width
    else:
        # Flute the return so it hangs clear of the hip when reading or
        # greeting an arrival. The pinned band above the wrist is unchanged.
        # In Mastery the hand stays high, with the lining facing the camera.
        if low_hand:
            free = np.clip((q-.09)/.91,0.,1.)
            rib = np.sin(5.6*a-3.8*v+.33)+.51*np.sin(8.4*a-6.1*v)
            drape = free**.65*v**1.7
            crown[:,:,2] += free*(.12*np.sin(np.pi*v)+v**1.21*(.04-.083*np.sin(a)))
            crown += (v*free**.79*np.sin(a)*.254+.46*.043*drape*rib)[...,None]*along
            crown += (.184*free*v**1.66+.043*rib*drape*np.sin(a))[...,None]*width
        # The near cuff hangs further and opens at the thumb.
        offset[:,:,2] -= (.213*v**2.17-.031*np.sin(np.pi*v))*q**1.27
        offset += (.107*q*v**2.31)[...,None]*along
        offset += (.047*v**1.69*q**.48*np.sin(a))[...,None]*width
        offset -= (.046*q**.63*(.65+v*.35)*np.sin(a))[...,None]*along

    # Release the gathers before the shot. Leave only the sewn bands
    # and a few tacks down the top edge to support the hanging weight.
    cloth += offset.reshape(-1,3)
    w = np.linspace(1.,0.,DRESS-14+1)[:-1]
    env = (3.-2.*w)*w**2
    seam[:len(w)] += env[:,None,None]*offset.reshape(-1,3)[pins]
    keep = (pins<RING)|(pins>=RING*(ROWS-1))|((pins//RING)%4==0)
    return pins[keep],seam[:,keep]


def torso(take,skirt):
    """A convex cross section around each course of the pleated skirt.

    The upper rings follow the bending spine. Measure the skirt's crests
    at their real heights so the lower edge doesn't escape the collider
    when the hip moves, a knee comes forward or the hem lifts over a shoe.
    """
    n,rows,cols = skirt.shape[:3]
    levels = 15
    cross = 24
    i = np.rint(np.linspace(0,rows-1,levels)).astype(int)
    knots = skirt[:,i].mean(axis=2)
    height = knots[:,-1,2]
    knots[:,:,2] = height[:,None]*np.linspace(0.,1.,levels)
    silhouette = np.linalg.norm(skirt[:,i,:,:2]-knots[:,:,None,:2],axis=-1).max(axis=-1)
    k = np.arange(n)[:,None,None]
    pos = np.clip(skirt[:,:,:,2]*(levels-1)/height[:,None,None],0.,levels-1.)
    lo = np.minimum(pos.astype(np.int32),levels-2)
    s = pos-lo
    def sample(a):
        return (1.-s)*a[k,lo]+s*a[k,lo+1]
    radius = np.hypot(skirt[:,:,:,0]-sample(knots[:,:,0]),
                      skirt[:,:,:,1]-sample(knots[:,:,1]))
    missing = radius-sample(silhouette)
    extra = np.zeros_like(silhouette)
    for j in (0,1):
        np.maximum.at(extra,(k,lo+j),missing)
    # The contact envelope is polygonal. Fit its inradius, including
    # the cloth thickness and three millimetres for the lining.
    silhouette = (silhouette+extra+.005)/np.cos(np.pi/cross)
    spine = np.array([[0.,0.,1.21],[0.,0.,1.405],[0.,0.,1.54]])
    chest = [spine@np.asarray(p.spine.to_matrix()).T+np.asarray(p.chest()) for p in take.poses]
    knots = np.concatenate((knots,chest),axis=1)
    r = np.column_stack((silhouette,np.tile([.133,.101,.058],(n,1))))
    a = np.arange(cross)*2*np.pi/cross
    plane = np.column_stack((np.cos(a),np.sin(a),0.*a))
    torso = knots[:,:,None,:]+plane*r[:,:,None,None]
    torso = np.concatenate((np.repeat(torso[:1],DRESS,axis=0),torso))
    return torso.reshape(len(torso),-1,3),tube(knots.shape[1],cross)


def padding(path,width):
    """Follow the bending upper arm and taper toward the bracelet."""
    a = np.arange(10)*2*np.pi/10
    radius = (.034-.014*np.linspace(0.,1.,ROWS))[:,None]
    up = unit(np.cross(width[:,None,:],unit(np.gradient(path,axis=1))))
    arm = path[:,:,None,:]+width[:,None,None,:]*(np.cos(a)*radius)[...,None]
    arm += up[:,:,None,:]*(np.sin(a)*radius)[...,None]
    # The first two rings are inside the yoke.
    return arm[:,2:].reshape(len(path),-1,3),tube(ROWS-2,len(a))[:,::-1],up


def palm(take,path,along,side,ring,seam,*,joined=False):
    """Protect the sleeve where a lowering hand can press into a fold.

    Wrist and forearm turn independently. Sew the cuff on the forearm side
    of the bracelet during recoil and carry its padding on the hand side.
    """
    from mathutils import Vector
    turns,grip,wrist,axis = [],[],[],[]
    for i,p in enumerate(take.poses):
        _,e,w,angles,flex = take.arm(side,i/FPS)
        rotation = p.spine.to_matrix()
        wrist.append(np.asarray(rotation)@w+p.chest())
        axis.append(np.asarray(rotation)@(w-e)/np.linalg.norm(w-e))
        turns.append(rotation@take.wrist(side,angles).to_matrix())
        grip.append(flex)

    # Start with the hand outside the hanging garment. Settle into the
    # first pose over the same interval as the arm and shoulder.
    ease = np.linspace(0.,1.,DRESS-14+1)[:-1]
    ease = np.r_[ease*ease*(3.-2.*ease),np.ones(14)]
    if take.role!='cast':
        back = np.array(wrist)-.048*unit(np.array(axis))-path[DRESS:,-1]
        shift = np.concatenate((ease[:,None]*back[0],back))
        weight = np.clip((ring-(ROWS-5))/4.,0.,1.)
        seam += shift[:,None,:]*weight[None,:,None]

    q = turns[0].to_quaternion()
    start = (-turns[0].col[2]).rotation_difference(Vector(along[0])) @ q
    basis = np.array([start.slerp(q,w).to_matrix() for w in ease]+turns)
    grip = np.r_[np.full(DRESS,grip[0]),grip][:,None,None]
    # Knuckle sections through the thumb, then from the web to the tips.
    # Depth, centre and radii in millimetres, mirrored for the other hand.
    rings = np.array([[  1,  0,  0,29,19],
                      [ 16, -5,  3,39,26],
                      [ 41,-15,  5,58,29],
                      [ 73,-22,  6,70,29],
                      [108,-24,  6,79,31],
                      [127,-20,  6,82,30],
                      [149,  0,  6,67,25],
                      [181,  0,  9,70,24],
                      [204,-12, 13,54,20],
                      [219,  0, 14,18, 6]],float)
    folded = np.array([[0,0,0,0,0]]*4+[[0,4,0,-6,0],[0,5,5,-10,6],
                        [-5,0,16,-12,10],[-19,0,29,-16,10],
                        [-27,0,37,-19,5],[-32,-9,35,-8,-3]],float)
    a = 2.*np.pi*np.arange(12)/12.
    u,v = np.cos(a),np.sin(a)
    if take.role=='cast':
        # The resting hand is curled, with the thumb across the fist.
        # Give it a flatter back and keep cloth clear of the thumb pad.
        rings[1:6,2:] += [[1,2,2],[2,1,3],[4,1,6],[4,2,5],[4,2,5]]
        u,v = (np.sign(f)*np.abs(f)**.55 for f in (u,v))
    d,x,y,rx,ry = np.moveaxis(rings+grip*folded,-1,0)[:,:,:,None]
    shell = np.stack((side*(x+rx*u),y+ry*v+3.5,0.*a-d-42.),axis=-1)
    if joined and take.role=='surrender' and side<0:
        # As the near arm drops the broad side of the thumb meets the silk.
        # Its pad sits up to 13 mm outside an ellipse fitted to the palm.
        # Keep the common shield pose and ease into the wider section as
        # the hand curls. Coordinates are still in the hand's local axes.
        s = np.clip((np.arange(len(path))-DRESS-take.start)/FPS,0.,1.)
        w = (s*s*(3.-2.*s))[:,None,None]
        width = np.array([0.,.18,.32,.59,1.,.82,0.,0.,0.,0.])[None,:,None]
        shell[:,:,4:7,0] += w*width*[1.5,5.5,3.]
        shell[:,:,4:7,1] += w*width*[6.,18.,5.]
    points = path[:,-1:,:]+.001*shell.reshape(len(path),-1,3)@basis.transpose(0,2,1)
    points[:DRESS] += (.175*(1.-ease))[:,None,None]*along[:DRESS,None,:]
    return points,tube(len(rings),len(a))


def pattern(take,skirt,sides,*,joined=False):
    """The raised arms stay apart for a ritual. In the guard pose both
    sleeves must be in one simulation as the arms approach each other.
    """
    from vestments import fall
    body,faces = torso(take,skirt)
    if joined:
        import surcoat
        if tuple(sides)!=SIDES:
            raise ValueError('A fitted coat needs both arms')
        body,faces = surcoat.lining(take,skirt,body)
    config = dict(body=body,body_faces=faces,fps=FPS)
    pieces,anchors,rims = [],[],[]
    hands = []
    for side in sides:
        lines = [fall(take,i/FPS,side,57) for i in range(take.count)]
        centre = np.array([p for p,_ in lines])
        q = np.linspace(0.,56.,ROWS)
        u = np.arange(57)
        axis = np.array([[np.interp(q,u,d) for d in p.T] for p in centre]).transpose(0,2,1)
        depth = np.interp(q,u,lines[0][1][:,0])
        path,along,width = surcoat.shoulder(take,axis,side) if joined else shoulder(axis,side)
        if not take.ritual:
            depth -= .157*np.sin(np.pi*q/56.)**1.197+.014*q/56.
        cloth,pins,seam = cut(path,along,width,depth)
        arm,arm_faces,up = padding(path,width)
        # Turn the sewn edges with the elbow and wrist. This matters most
        # when the forearm is nearly vertical in the shield and bow poses.
        ring = pins//RING
        centreline = path[:,ring]
        rest = seam-centreline
        seam = centreline+width[:,None,:]*np.sum(rest*width[:,None,:],axis=-1,keepdims=True)
        seam += rest[...,2:]*up[:,ring]
        cloth[pins] = seam[0]
        if joined and take.index == 0 and (take.ritual or take.role == 'cast'):
            height = (.657 if side < 0 else .631) if take.ritual else (.586 if side < 0 else .451)
            if take.role == 'vortex' and side > 0:
                height += .024
            cloth, pins, seam = bell(path, along, width, height, up, side,
                                     idle=take.role == 'cast' and side != take.cast_side,
                                     ritual=take.ritual, loop=take.start if take.role == 'vortex' else 0)
            if take.role == 'cast' and side != take.cast_side:
                hands.append(palm(take, path, along, side, pins//RING, seam, joined=True))
        elif take.ritual:
            pins,seam = gather(cloth,pins,seam,side,take.role in ('study','summon'))
        # During the rituals the palms extend upward, away from the cuff.
        # The caster's free hand and both defensive hands brush the silk.
        elif take.role in ('defend','surrender') or (take.role=='cast' and side!=take.cast_side):
            hands.append(palm(take,path,along,side,ring,seam,joined=joined))
        anchors.append(pins+len(pieces)*len(cloth))
        pieces.append(cloth)
        rims.append(seam)
        offset = config['body'].shape[1]
        config['body'] = np.concatenate((config['body'],arm),axis=1)
        config['body_faces'] = np.vstack((config['body_faces'],arm_faces+offset))
    for hand,tri in hands:
        offset = config['body'].shape[1]
        config['body'] = np.concatenate((config['body'],hand),axis=1)
        config['body_faces'] = np.vstack((config['body_faces'],tri+offset))
    config.update(cloth=np.vstack(pieces),seam=np.concatenate(rims,axis=1),pins=np.concatenate(anchors),
                  faces=np.vstack([tube(ROWS,RING)+i*ROWS*RING for i in range(len(sides))]))
    if joined:
        surcoat.sew(take,config)
    return config


def reorder(points,config):
    """Recover mesh order from frame zero. The solver sorts vertices."""
    from scipy.spatial import cKDTree
    rest = config['cloth']
    count = len(config['seam'])
    if points.ndim!=3 or points.shape[0]!=count or points.shape[2]!=3 or not np.isfinite(points).all():
        raise ValueError('Incomplete solver output')
    err,ids = cKDTree(points[0]).query(rest)
    if err.max()>1.e-5 or len(np.unique(ids))!=len(rest):
        raise ValueError('Dressing mesh does not match the simulation')
    solved = points[:,ids,:]
    check(solved,config)
    if len(rest)>len(SIDES)*ROWS*RING:
        return solved[DRESS:]
    result = solved[DRESS:].reshape(count-DRESS,-1,ROWS,RING,3)
    return result[:,0] if result.shape[1]==1 else result


def check(frames,config):
    """Check in metres, including the seam where the sleeve joins the arm."""
    pose = config['seam'][-len(frames):]
    residual = np.abs(frames.reshape(len(frames),-1,3)[:,config['pins']]-pose).max()
    if residual>.005:
        raise ValueError(f'Vertices missed the moving seam by {residual*1000:.1f} mm')
    if np.min(frames[...,2]) < -.0002:
        raise ValueError('Silk below the floor')


def path_for(take, folder=CLOTH):
    return folder/f'{take.role}-{take.index:02}.npz'


def write(path,frames):
    """One joined coat or two sleeves, fixed units and topology. Temporal differences compress
    well. Quantize positions before differencing so errors cannot drift.
    """
    xyz = np.rint((np.stack(frames).astype(float)-[0.,0.,1.])*SCALE)
    steps = np.diff(xyz,n=2,axis=1,prepend=np.zeros_like(xyz[:,:2]))
    if not np.isfinite(steps).all() or np.abs(steps).max()>32767:
        raise ValueError('Motion beyond the working volume')
    path.parent.mkdir(parents=True,exist_ok=True)
    temp = path.with_suffix('.part')
    with temp.open('wb') as f:
        np.savez_compressed(f,d2=steps.astype('<i2'))
    temp.replace(path)


def read(take,folder=CLOTH,*,full=False):
    path = path_for(take,folder)
    if not path.exists():
        raise FileNotFoundError(f'{path} needs baking. See bake_cloth.py.')
    with np.load(path,allow_pickle=False) as data:
        d2 = data['d2']
    from surcoat import COUNT
    joined = d2.shape==(1,take.count,COUNT,3)
    if (not joined and d2.shape!=(2,take.count,ROWS,RING,3)) or d2.dtype!=np.dtype('<i2'):
        raise ValueError(f'Incompatible cloth bake at {path}')
    xyz = d2.cumsum(1,dtype=np.int32).cumsum(1,dtype=np.int32)/SCALE+[0.,0.,1.]
    if joined:
        return xyz[0] if full else sleeves(xyz[0])
    return xyz.swapaxes(0,1) if full else xyz


def sleeves(poses):
    """Expose the cuff rings for the lining, hand and branch checks."""
    return poses.reshape(len(poses),-1,3)[:,:2*ROWS*RING].reshape(-1,2,ROWS,RING,3).swapaxes(0,1)
