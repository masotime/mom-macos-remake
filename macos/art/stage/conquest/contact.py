"""Inspect solved meshes and find a clean, continuous breath for Mastery.

Work on the original triangle topology, including the closing strip at the
material seam. Use Blender's bounding volume hierarchy on the quantized
positions used for playback. Distances are in metres.
"""
from mathutils.bvhtree import BVHTree
import numpy as np

from tailoring import DRESS, SCALE


def mesh(points, faces):
    return BVHTree.FromPolygons(points.reshape(-1,3).tolist(),faces,all_triangles=True)


class Contact:
    def __init__(self,config):
        self.shell = config['faces'].tolist()
        self.body = config['body_faces'].tolist()
        self.hull = config['body'][DRESS:]

    def intersection(self,frame,index):
        surface = mesh(frame,self.shell)
        # Triangles that share the same edge or vertex meet by design.
        for a,b in surface.overlap(surface):
            if a<b and set(self.shell[a]).isdisjoint(self.shell[b]):
                return f'cloth faces {a}, {b}'
        body = mesh(self.hull[index],self.body)
        hits = surface.overlap(body)
        if hits:
            a,b = hits[0]
            return f'cloth {a} / body {b}'
        return None

    def check(self,frames,start=0):
        for i in range(start,len(frames)):
            issue = self.intersection(frames[i],i)
            if issue:
                raise ValueError(f'Intersection at exposure {i} ({issue})')


def check_hands(take,sleeves,library,joined=None):
    """Compare the fitted fabric with the Blender skin, independently of
    the solver's collision surfaces. Exclude the forearm under the bracelet.
    """
    from types import SimpleNamespace
    import bpy
    from mathutils import Matrix
    from craft import link
    from shoot import setup
    from tailoring import ROWS, RING, SIDES, tube
    from vestments import Bell, Silks

    setup(SimpleNamespace(device='CPU', samples=1, width=832, preview=True))
    costume = Silks(take.index,take.build,take.ritual)
    if take.ritual:
        costume.light_needlework(take.role)
    skirt = SimpleNamespace(sleeves=sleeves,joined=joined is not None)
    arms = [Bell(s,library,link('Thorax'),costume,take,skirt) for s in SIDES]
    if joined is not None:
        from surcoat import FACES
        cloth = FACES.tolist()
    else:
        cloth = np.vstack((tube(ROWS,RING),tube(ROWS,RING)+ROWS*RING)).tolist()

    def skin(arm,curl):
        arm.curl.value = curl
        if arm.digits:
            arm.digits.pose(curl)
        bpy.context.view_layer.update()
        # Rjak has a different, articulated mesh in place of skin.
        ob = getattr(arm.digits,'hand',arm.hand)
        data = ob.evaluated_get(bpy.context.evaluated_depsgraph_get()).data
        points = np.empty((len(data.vertices),3),np.float32)
        data.vertices.foreach_get('co',points.ravel())
        data.calc_loop_triangles()
        tri = np.empty((len(data.loop_triangles),3),np.int32)
        data.loop_triangles.foreach_get('vertices',tri.ravel())
        return points,tri

    def shape(arm):
        # Both the curl shape key and Catmull-Clark subdivision are linear
        # in the cage vertices. Evaluate the endpoints once per hand.
        rest,tri = skin(arm,0.)
        bent,other = skin(arm,1.)
        if not np.array_equal(tri,other):
            raise ValueError('Finger topology changed during the curl')
        return rest,bent-rest,tri[rest[tri,2].max(axis=1)<-.001].tolist()

    geometry = [shape(arm) for arm in arms]
    for i in range(take.start,take.count):
        p = take.poses[i]
        surface = mesh(joined[i] if joined is not None else sleeves[:,i],cloth)
        for arm,(rest,shift,faces) in zip(arms,geometry):
            arm.pose(i)
            joint = arm.wrist
            matrix = Matrix.LocRotScale(joint.location,joint.rotation_euler,joint.scale)
            local = rest+arm.curl.value*shift
            points = local@np.array(matrix.to_3x3()).T+np.array(matrix.translation)
            points = points@np.array(p.spine.to_matrix()).T+p.chest()
            if points[:,2].min()<0. or surface.overlap(mesh(points,faces)):
                raise ValueError(f'Hand {arm.side:+} crosses sleeve or floor at exposure {i}')


def yarn_surface(cord, graph):
    """Use the final bevel and caps, including the twist and end knots."""
    rendered = cord.evaluated_get(graph)
    data = rendered.to_mesh()
    try:
        vertices = np.empty(len(data.vertices)*3, dtype=np.float32)
        data.vertices.foreach_get('co', vertices)
        return BVHTree.FromPolygons(vertices.reshape(-1, 3),
                                    [tuple(face.vertices) for face in data.polygons])
    finally:
        rendered.to_mesh_clear()


def check_finish(actor,exposures):
    """Test the actual Blender surfaces after subdivision and lining.

    The robe, skirt and both embroidered strips share a root transform.
    Checking in root space avoids rounding where two triangles meet. The
    solver knows nothing about modifiers or the rolled neck binding.
    """
    import bpy
    from surcoat import TRIM_FACES, bind, gather

    skirt = actor.skirt
    ob = skirt.coat.surface
    facings = getattr(skirt, 'lapels', None)
    lower = (skirt.cloth, *skirt.front, *(facings.parts if facings else ()))
    if actor.cloak or any(arm.outer for arm in actor.arms):
        raise ValueError('Extra shoulder or sleeve over the joined robe')
    if len(ob.modifiers) or len(ob.data.polygons)!=len(TRIM_FACES):
        raise ValueError('Finished coat no longer uses the solved triangles')
    rows = np.empty(TRIM_FACES.shape,dtype=np.int32)
    ob.data.loops.foreach_get('vertex_index',rows.ravel())
    if not np.array_equal(rows,TRIM_FACES):
        raise ValueError('Finished coat diagonals differ from the solver')
    faces = rows.tolist()
    points = np.empty((len(ob.data.vertices),3),dtype=np.float32)
    for n in exposures:
        actor.pose(n)
        graph = bpy.context.evaluated_depsgraph_get()
        ob.evaluated_get(graph).data.vertices.foreach_get('co',points.ravel())
        solved = skirt.coat.frames[n]
        target = bind(gather(solved) if facings else solved)
        if not np.allclose(points,target,atol=1.e-6,rtol=0.):
            raise ValueError(f'Finished coat differs from bake at exposure {n}')
        cloth = mesh(points,faces)
        for a,b in cloth.overlap(cloth):
            if a<b and set(faces[a]).isdisjoint(faces[b]):
                raise ValueError(f'Crossed robe faces {a}, {b} at exposure {n}')
        surfaces = [(ob, cloth)]
        for panel in lower:
            if panel.matrix_world!=ob.matrix_world:
                raise ValueError(f'Different coordinate space for {panel.name}')
            surface = BVHTree.FromObject(panel,graph)
            surfaces.append((panel, surface))
            if panel == skirt.cloth:
                train = surface
            elif facings:
                if train.overlap(surface):
                    raise ValueError(f'Underdress crosses {panel.name} at exposure {n}')
            hits = cloth.overlap(surface)
            if hits:
                raise ValueError(f'Robe crosses {panel.name} at exposure {n} ({hits[0]})')
        if skirt.rope:
            for cord in skirt.rope.cords:
                if cord.matrix_world != ob.matrix_world:
                    raise ValueError(f'Different coordinate space for {cord.name}')
                braid = yarn_surface(cord, graph)
                for layer, surface in surfaces:
                    if surface.overlap(braid):
                        raise ValueError(f'{cord.name} crosses {layer.name} at exposure {n}')


def repeat(take,config,cycles):
    """Give the sleeve several complete gestures to find its resting folds."""
    result = config.copy()
    for name in ('body','seam'):
        first = config[name]
        period = first[DRESS+take.start:]
        result[name] = np.concatenate([first]+[period]*(cycles-1))
    return result


def matches(take,frames):
    """Rank overlaps between successive repetitions of the same gesture.

    The arm and the seam follow identical paths. Prefer folds which already
    match, with very little relative movement of the free hem at the join.
    """
    span = take.count-take.start
    for base in range(0,len(frames)-take.count,span):
        early = frames[base:base+take.count]
        late = frames[base+span:base+span+take.count]
        separation = np.linalg.norm(early-late,axis=-1)
        distances = separation.reshape(len(early),-1)
        worst = distances.max(axis=1)
        mean = distances.mean(axis=1)
        for width in (26,17,11):
            w = np.linspace(0.,1.,width)
            speed = np.diff(w*w*(3.-2.*w))
            for i in range(take.start,take.count-width+1,2):
                peak = worst[i:i+width]
                velocity = (peak[:-1]*speed).max()
                yield (mean[i:i+width].mean()+.25*peak.max()+2.3*velocity,
                       base,i,width)


def cycle(take,frames,config):
    """Keep the end and start of the actual loop consecutive in solver time.

    Align two cycles inside the take, where the humerus and wrist have
    matching positions. Reject any candidate that pushes one layer through
    another. Hair has separate pinned guides and does not drive this seam.
    """
    span = take.count-take.start
    inspect = Contact(config)
    for _,base,i,width in sorted(matches(take,frames)):
        early = frames[base:base+take.count]
        late = frames[base+span:base+span+take.count]
        window = slice(i,i+width)
        t = np.linspace(0.,1.,width).reshape((width,)+(1,)*(frames.ndim-1))
        blend = late[window]+(early[window]-late[window])*(t*t*(3.-2.*t))
        quantized = np.rint(blend*SCALE)/SCALE
        # Most failures occur halfway through a fold.
        order = np.argsort(np.abs(t.ravel()-.5))
        if any(inspect.intersection(quantized[j],i+j) for j in order):
            continue
        return np.concatenate((late[:i],blend,early[i+width:]))
    raise ValueError('No contact-free join across the recorded cycles')
