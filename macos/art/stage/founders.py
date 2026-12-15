"""Render the traveler who disembarks at the end of the outpost journey.

Use the caravan crew's racial models, gait, light rig and banner materials.
Sixteen columns per race. Adjacent columns share the same ground anchor.
"""
from pathlib import Path
from math import cos, pi, sin, tau
import sys

import bpy

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "macos/art/figure"))
from companies import Company, CLOTH
from spearmen import V, camera, materials, pitch, pose, rig, scene, shadow


class Founder(Company):
    def __init__(self, race, column):
        super().__init__(race, "settlers")
        self.frame = column

    def hand(self, body, side, hand, hit, guard, step, march):
        # The carried standard and silk are independent, continuously animated.
        pass

    def grip(self, chest, side, hand, hit):
        # Lock the near palm to the standard for the walk. The far hand
        # swings freely, then takes a second grip to drive the pole down.
        k = self.frame
        near = side < 0
        grasp = 1 if near else max(0, min(1,(k-7)/2))
        if k >= 12:
            grasp *= max(0, 1-(k-12)/3)
        loose = chest + V((side*.335, .16*cos(k*pi/4) if k < 8 else -.051, -.496))
        lift = [0]*8 + [.079,.19,.25,.094,-.21,-.17,-.08,0]
        grip = V((side*.169, -.59/(.57+.43*self.w),
                  (1.08 if near else 1.44) + lift[k]/self.h))
        return loose.lerp(grip, grasp)


# Ground position (88,144) in a 176 square. Deliberately match the east
# projection of the angled tactical models, including the wide tail poses.
side = 176
columns = 16
rows = len(CLOTH)
span = 3.84
# Keep even the nearest projected row in front of the orthographic lens.
rig.location *= 4
camera.clip_end = 160
camera.ortho_scale = columns*span
scene.render.resolution_x = columns*side
scene.render.resolution_y = rows*side
scene.cycles.samples = 24
scene.cycles.max_bounces = 2
scene.render.use_persistent_data = False
scene.render.filepath = str(ROOT / 'game/magic/unitview/founders.png')
for row,race in enumerate(CLOTH):
    for col in range(columns):
        step = tau*(col%8)/8 if col < 8 else 0
        reach = [0]*8 + [.045,.093,.15,.41,.77,.52,.22,0]
        actor = pose(step,reach[col],col<8,0,Founder(race,col))
        mesh = bpy.data.meshes.new(f"{race} {col}")
        faces, colors = zip(*[(f,m) for f,m in zip(actor.faces, actor.colors) if m not in shadow])
        mesh.from_pydata(actor.verts,[],faces)
        for mat in materials:
            mesh.materials.append(mat)
        mesh.polygons.foreach_set("material_index", colors)
        mesh.update()
        obj = bpy.data.objects.new(mesh.name,mesh)
        scene.collection.objects.link(obj)
        obj.location = ((col-(columns-1)/2)*span, (((rows-1)/2-row)*span-56*span/side)/sin(pitch),0)
        obj.rotation_euler.z = pi/2
    print(race, flush=True)
bpy.ops.render.render(write_still=True)
