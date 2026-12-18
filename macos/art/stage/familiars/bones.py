"""Shared utilities for small, fully posed animals."""

from math import tau
from types import SimpleNamespace

import bpy
import numpy as np
from craft import ellipsoid, grid, link, surface


def ease(start, end, t):
    u = min(1.0, max(0.0, (t - start) / (end - start)))
    return u * u * (3 - 2 * u)


def gesture(t, lift, peak, hold, rest):
    return ease(lift, peak, t) * (1 - ease(hold, rest, t))


def jewelry():
    return SimpleNamespace(
        gold=surface("Hammered gold", (0.94, 0.455, 0.068), 0.24, 0.82, grain=14.0, depth=0.0007),
        dark=surface("Incised bronze", (0.16, 0.047, 0.008), 0.34, 0.64),
        gem=surface("Sapphire", (0.012, 0.16, 0.86), 0.14, 0.6, glow=0.21),
        obsidian=surface("Onyx", (0.007, 0.004, 0.012), 0.26, 0.38),
        light=surface("Glint", (0.83, 0.94, 1.0), 0.11, 0.16, glow=0.6),
    )


def sculpt(name, shapes, mat, parent, voxel=0.016, relax=7):
    """Fuse the muscle masses into one smooth skin in joint coordinates."""
    bpy.ops.object.select_all(action="DESELECT")
    parts = [
        ellipsoid(name, xyz, radii, mat, rot=rot[0] if rot else (0, 0, 0)) for xyz, radii, *rot in shapes
    ]
    for obj in parts:
        obj.select_set(True)
    bpy.context.view_layer.objects.active = obj = parts[0]
    bpy.ops.object.join()
    bpy.ops.object.transform_apply(location=True, rotation=True, scale=True)
    obj.data.remesh_voxel_size = voxel
    bpy.ops.object.voxel_remesh()
    soften = obj.modifiers.new("Muscle transition", "SMOOTH")
    soften.factor = 0.79
    soften.iterations = relax
    bpy.ops.object.modifier_apply(modifier=soften.name)
    bpy.ops.object.shade_smooth()
    obj.parent = parent
    return obj


def fibers(name, guides, radii, mat, parent):
    """Upload groomed, tapered hairs to Cycles without per-strand objects."""
    count, steps = guides.shape[:2]
    hair = bpy.data.hair_curves.new(name)
    hair.add_curves([steps] * count)
    hair.materials.append(mat)
    hair.attributes.new("radius", "FLOAT", "POINT").data.foreach_set("value", radii.astype("f").ravel())
    hair.position_data.foreach_set("vector", guides.astype("f").ravel())
    hair.update_tag()
    return link(name, hair, parent=parent)


def sweep(name, centers, radii, mat, parent, *, n=24, start=(1, 0, 0)):
    """A connected flexible tube with rotation-minimising cross sections.
    The returned function updates the same vertices for any requested pose.
    Radii may be scalars or pairs defining elliptical sections.
    """
    angles = np.arange(n) * (tau / n)
    profile = np.asarray(radii)
    if profile.ndim == 1:
        profile = np.stack((profile, profile), axis=1)

    def vertices(line):
        c = np.asarray(line, dtype=float)
        tangent = np.gradient(c, axis=0)
        tangent /= np.linalg.norm(tangent, axis=1, keepdims=True)
        lateral = np.zeros_like(tangent)
        a = np.asarray(start, dtype=float)
        for i, d in enumerate(tangent):
            a = a - d * np.dot(a, d)
            lateral[i] = a = a / np.linalg.norm(a)
        normal = np.cross(tangent, lateral)
        return (
            c[:, None]
            + lateral[:, None] * profile[:, 0, None, None] * np.cos(angles)[None, :, None]
            + normal[:, None] * profile[:, 1, None, None] * np.sin(angles)[None, :, None]
        ).reshape(-1, 3)

    obj = grid(name, vertices(centers).tolist(), n, mat, parent, closed=True)

    def adjust(line):
        obj.data.vertices.foreach_set("co", vertices(line).astype("f").ravel())
        obj.data.update()

    return adjust
