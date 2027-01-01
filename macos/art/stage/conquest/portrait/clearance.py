"""Inspect the moving mouth after the rig, drivers and subdivision have run."""
import bpy
import numpy as np
from mathutils.bvhtree import BVHTree


def surface(ob, head, graph, *, lips=False):
    evaluated = ob.evaluated_get(graph)
    mesh = evaluated.data
    values = np.empty(3*len(mesh.vertices), np.float32)
    mesh.vertices.foreach_get('co', values)
    frame = np.array(head.matrix_world.inverted() @ evaluated.matrix_world)
    points = 1000.*(values.reshape(-1, 3) @ frame[:3, :3].T + frame[:3, 3])
    if not np.isfinite(points).all():
        raise ValueError(f'Invalid vertex on {ob.name}')
    if lips:
        # The subdivided head consists of quads. Keep the inside of
        # the lips and the cheek return as well as the exterior skin.
        ids = np.empty(4*len(mesh.polygons), np.int32)
        mesh.polygons.foreach_get('vertices', ids)
        quads = ids.reshape(-1, 4)
        x, y, z = points.T
        local = (abs(x) < 39.) & (y < 20.) & (z < -39.) & (z > -97.)
        faces = quads[local[quads].all(1)]
    else:
        faces = [tuple(p.vertices) for p in mesh.polygons]
    if not len(faces):
        raise ValueError(f'No faces on {ob.name}')
    return BVHTree.FromPolygons(points, faces), faces


def mouth(head, face):
    """Return the names of intersecting surfaces in this expression."""
    bpy.context.view_layer.update()
    graph = bpy.context.evaluated_depsgraph_get()
    tree, faces = surface(face, head, graph, lips=True)
    contacts = []
    for a, b in tree.overlap(tree):
        if a < b and not set(faces[a]).intersection(faces[b]):
            contacts.append(('upper lip', 'lower lip'))
            break
    mouthparts = [(o.name, surface(o, head, graph)[0]) for o in head.children_recursive
                  if o.name.startswith(('Tongue', 'Oral cavity'))]
    arches = []
    for tooth in head.children_recursive:
        if not tooth.name.startswith(('Lower incisor', 'Upper incisor')):
            continue
        enamel, _ = surface(tooth, head, graph)
        if tree.overlap(enamel):
            contacts.append(('lip', tooth.name))
        for name, other in [*arches, *mouthparts]:
            if enamel.overlap(other):
                contacts.append((name, tooth.name))
        arches.append((tooth.name, enamel))
    if len(arches) != 14:
        raise ValueError(f'Expected 14 crowns under {head.name}, found {len(arches)}')
    return contacts
