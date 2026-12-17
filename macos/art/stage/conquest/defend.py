"""The defender's performance, seen across the laboratory from the attacker.

Sample the incoming threat, a two-handed shield and the shock of impact.
The feet stay planted in the same place in every plate. Only the compositor
lifts the figure during the disappearance.
"""
from math import pi, sin, tau

import bpy
from mathutils import Euler, Vector
import numpy as np

from balcony import Sleeve
from craft import camera, cord, ellipsoid, grid, lamp, link, project, subdiv, surface, thicken
from dragon import wings
from drape import unit
from edit import FPS, ramp
from falling import Hair
from reaction import wince
from wardrobe import CAST, Costume
from weave import simulate


POSES = 48
HIP = Vector((0., .032, 1.02))
WIDTHS = (1., .94, .88, 1., 1.02, 1.09, .90, .96, 1.10, .92, .97, .90, 1.04, .90)


def response(frame):
    watch = ramp(frame, 1., 12.)
    impact = ramp(frame, 33., 42.)
    guard = (.56*watch+.44*ramp(frame, 9., 30.))*(1.-impact)
    recoil = impact*(1.-.075*ramp(frame, 42., 47.))
    return watch, guard, recoil


def shield(side, t):
    """Protect the eyes with the near forearm, palm out on the far side."""
    frame = t*FPS
    _, guard, recoil = response(frame)
    shoulder = np.array([side*.184, .035, 1.454])
    if side > 0:
        wait = (.286, -.325, 1.243)
        block = (.254, -.536, 1.66)
        shocked = (.476, -.458, 1.422)
        turn = (-2.16-1.145*guard, -.21+.49*guard, -.21+.28*guard)
        pole = np.array([.43, .1, -1.])
    else:
        wait = (-.115, -.256, 1.292)
        block = (-.184, -.329, 1.773)
        shocked = (-.523, -.273, 1.607)
        turn = (-2.05-1.17*guard-.24*recoil, -.39+.87*guard+.91*recoil,
                1.08-1.14*guard-1.08*recoil)
        pole = np.array([-.78, .17, -1.])
    f = guard+recoil
    wrist = np.array(wait)*(1.-f)+np.array(block)*guard+np.array(shocked)*recoil
    wrist[1] -= .087*sin(pi*f)
    wrist[2] += .021*sin(frame*.3)*sin(pi*f)
    # Use the same bone lengths as the casting rig. This keeps the elbow
    # below the wrist through the entire reach, including partial poses.
    delta = wrist-shoulder
    dist = np.linalg.norm(delta)
    axis = delta/dist
    upper, lower = .342, .306
    along = (dist**2+upper**2-lower**2)/(2.*dist)
    elbow = shoulder+along*axis+np.sqrt(upper**2-along**2)*unit(pole-axis*np.dot(pole, axis))
    return shoulder, elbow, wrist, turn, .72-.61*guard-.65*recoil


def posture(n):
    """Position the pelvis, then tip the shoulders around the belt."""
    watch, guard, recoil = response(n)
    flinch = sin(pi*recoil)
    bend = .059+.348*guard-.235*recoil
    bow = .046+.142*guard+.12*recoil
    yaw = -.28+.24*watch-.14*guard+.016*recoil
    body = Euler((bend, -.08*guard+.025*recoil, yaw))
    hip = Vector((-.093*guard, .023+.155*guard+.126*recoil, HIP.z-bow+.048*flinch))
    head = Euler((.013+.226*guard-.184*recoil, -.052-.143*guard, .224-.245*guard))
    return hip, body, head


class Skirt:
    """An articulated underskirt drives a loose outer layer with a fixed hem."""
    rings, cols = 41, 144

    def __init__(self, root, c):
        self.cloth = thicken(subdiv(grid('Lower robe', [(0.,)*3]*(self.rings*self.cols),
                                         self.cols, c.outer, root, closed=True), 1), .004)
        self.cloth.data.materials.append(c.inner)
        self.cloth.data.materials.append(c.gimp)
        for face in self.cloth.data.polygons:
            line = face.index//self.cols
            if line in (1, 4):
                face.material_index = 2
            elif 1 < line < 4:
                face.material_index = 1
        suede = surface('Slipper', (.063, .024, .011), .47)
        for side in (-1, 1):
            shoe = link('Foot', pos=(side*.146, -.022-.092*side, .065),
                        rot=(0, 0, side*.27), parent=root)
            ellipsoid('Toe', (0, -.134, -.019), (.091, .19, .047), suede, shoe, 26)
            ellipsoid('Vamp', (0, -.067, .017), (.083, .131, .086), c.inner, shoe)
            ellipsoid('Toe cap', (0, -.274, -.021), (.061, .057, .033), c.metal, shoe, 24)
        self.frames = simulate(np.stack([self.form(t) for t in range(POSES)]))

    def form(self, n):
        hip, body, _ = posture(n)
        _, guard, _ = response(n)
        a = np.arange(self.cols)[None, :]*tau/self.cols
        f = np.linspace(0., 1., self.rings)[:, None]
        knee = np.exp(-((f-.44)*5.1)**2)
        forward = np.maximum(0., -np.sin(a))
        crease = np.sin(18*a+2.7*f)+.66*np.cos(11*a-3*f)+.23*np.cos(26*a+3.8*f)
        crease += guard*(.17+.45*knee)*np.sin(29*f+4*np.cos(a*3+f))
        wave = 1.+(.088-.047*f)*crease
        z = .002+f*hip.z+(.01+.039*forward**5*(.6+.4*np.cos(6*a)))*(1.-f)**4
        z += .017*guard*np.sin(3*a+4*f)*knee
        x = (.397-.215*f-.022*guard*knee)*wave*np.cos(a)
        y = (.379-.209*f-.004*guard*knee)*wave*np.sin(a)
        offset = np.stack((x, y, np.zeros_like(x)), axis=2)
        # The waist rotates with the torso. The knees shift back as the
        # wizard straightens. Keep the bottom on the flagstones throughout.
        roll = np.clip((f-.58)/.42, 0., 1.)
        roll = roll*roll*(3-2*roll)
        shift = np.clip((f-.3)/.7, 0., 1.)
        shift = shift*shift*(3-2*shift)
        matrix = np.asarray(body.to_matrix())
        cross = offset+(offset@matrix.T-offset)*roll[..., None]
        x = np.broadcast_to(hip.x*shift, z.shape)
        y = .024+(hip.y-.024)*shift-.022*guard*knee-.079*np.cos(a)*(1.-f)
        return (cross+np.stack((x, y, z), axis=2)).astype(np.float32)

    def pose(self, n):
        self.cloth.data.vertices.foreach_set('co', self.frames[n].ravel())
        self.cloth.data.update()


class Defender:
    def __init__(self, index, base):
        c = self.costume = Costume(CAST[index])
        root = link('Defender')
        self.body = link('Chest', parent=root)
        root.rotation_euler.z = .88
        root.scale.x = WIDTHS[index]
        c.mantle(self.body, separate=True)
        self.skirt = Skirt(root, c)
        self.head = c.face(base, self.body, front=True)
        self.wings = wings(self.body, c) if c.pattern.crown == 'dragon' else []
        for wing in self.wings:
            wing.scale.z = .955
        self.arms = [Sleeve(s, base, self.body, c.outer, c.inner, c.gimp, c.skin)
                     for s in (-1, 1)]
        for arm in self.arms:
            arm.wrist.scale = (1.095,)*3
        for s in (-1., 1.):
            path = [(s*.111, -.058, 1.57), (s*.137, -.107, 1.49),
                    (s*.099, -.158, 1.36), (s*.031, -.176, 1.229), (s*.018, -.151, 1.067)]
            cord('Facing', path, .034, c.inner, self.body)
            for side in (-1, 1):
                cord('Thread', [(x+.017*side, y-.031, z) for x, y, z in path],
                     .003, c.gimp, self.body)
        for size, y, mat in ((.049, -.199, c.metal), (.028, -.217, c.gem)):
            ellipsoid('Medallion', (0., y, 1.221), (size, .016, 1.3*size), mat, self.body, 32)
        self.hair = Hair(self.head, self.transforms, POSES)

    def transforms(self, n):
        hip, body, head = posture(n)
        a = np.asarray(body.to_matrix())
        b = np.asarray(hip)-a@np.asarray(HIP)
        return (a, b, a@np.asarray(head.to_matrix()), b+a@np.asarray(self.head.location))

    def pose(self, n):
        _, guard, recoil = response(n)
        hip, body, head = posture(n)
        self.body.rotation_euler = body
        self.body.location = hip-body.to_matrix()@HIP
        self.head.rotation_euler = head
        self.skirt.pose(n)
        self.hair.pose(n)
        wince(self.costume, guard, recoil)
        for s, wing in zip((-1., 1.), self.wings):
            wing.rotation_euler.x = -.23-.5*guard+.32*recoil
            wing.rotation_euler.z = s*(.14-.28*guard)
        for arm in self.arms:
            arm.pose(n/FPS, True, shield)


def defender(scene, index, base):
    # The inclined camera sees the shoe and the hem on the floor together.
    scene.render.resolution_y = round(scene.render.resolution_x*108/80)
    cam = camera((0., -6., 1.926), (0., 0., 1.078), 62.)
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = 2.48
    actor = Defender(index, base)
    lamp('Moon', (-.31, .54, 2.8), (.32, .49, 1.), 128, .75, (0, 0, 1.35))
    lamp('Torch', (-1.01, -.84, 1.56), (1., .55, .32), 38, .81, (0, 0, 1.21))
    lamp('Skylight', (1.4, -1.46, 2.57), (.66, .77, 1.), 83, .84, (0, 0, 1.3))

    def pose(n):
        actor.pose(n)
        bpy.context.view_layer.update()
        if not all(np.isfinite(project(arm.wrist)).all() for arm in actor.arms):
            raise ValueError('Unreachable wrist')
    return pose
