"""Model and light the standing scriptorium. Run with Blender 4.5's bpy."""
from math import cos, sin, pi, tau
from pathlib import Path

import bpy
from mathutils import Vector

OUT = Path(__file__).resolve().parents[3] / "game/magic/skin/lectern.png"
bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene
scene.render.engine = 'CYCLES'
scene.cycles.samples = 24
scene.cycles.use_denoising = True
scene.render.film_transparent = True
scene.render.resolution_x, scene.render.resolution_y = 472, 592
scene.render.resolution_percentage = 100
scene.render.image_settings.color_mode = 'RGBA'
scene.view_settings.view_transform = 'AgX'
scene.view_settings.look = 'AgX - Medium High Contrast'
scene.render.filepath = str(OUT)
scene.world = bpy.data.worlds.new('Vault')
scene.world.color = (.16, .2, .32)


def material(name, color, metal=0, gloss=.4, veining=0):
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    tree = mat.node_tree
    p = tree.nodes.get("Principled BSDF")
    p.inputs['Base Color'].default_value = (*color, 1)
    p.inputs['Metallic'].default_value = metal
    p.inputs['Roughness'].default_value = gloss
    if veining:
        noise = tree.nodes.new('ShaderNodeTexNoise')
        noise.inputs['Scale'].default_value = veining
        noise.inputs['Detail'].default_value = 6
        noise.inputs['Distortion'].default_value = 2.7
        ramp = tree.nodes.new('ShaderNodeValToRGB')
        for node, level, k in zip(ramp.color_ramp.elements, (.34, .60), (.14, 1.48)):
            node.position = level
            node.color = tuple(v*k for v in color) + (1,)
        tree.links.new(noise.outputs['Fac'], ramp.inputs[0])
        tree.links.new(ramp.outputs[0], p.inputs['Base Color'])
        bump = tree.nodes.new("ShaderNodeBump")
        bump.inputs["Strength"].default_value = .24
        bump.inputs["Distance"].default_value = .025
        tree.links.new(noise.outputs['Fac'], bump.inputs['Height'])
        tree.links.new(bump.outputs[0], p.inputs["Normal"])
    return mat


stone = material('Sodalite', (.21, .24, .31), .14, .4, 5.5)
basalt = material('Basalt', (.025, .03, .064), .19, .35, 8.)
gold = material('Burnished gold', (.85, .43, .09), .81, .27)
brass = material('Antique brass', (.48, .18, .045), .75, .33)
lapis = material('Lapis', (.012, .11, .45), .54, .21)
hide = material('Russet binding', (.18, .028, .014), 0, .51, 6)
gilt = material('Gilt page edges', (.67, .33, .08), .29)
vellum = material('Illuminated vellum', (.94, .70, .38))
ink = material('Iron gall', (.12, .022, .006))


def coat(obj, mat, bevel=0):
    obj.data.materials.append(mat)
    if bevel:
        beveler = obj.modifiers.new('Chamfer', 'BEVEL')
        beveler.width, beveler.segments = bevel, 3
        obj.modifiers.new('Normals', 'WEIGHTED_NORMAL')
    return obj


def block(pos, size, mat, bevel=.018):
    bpy.ops.mesh.primitive_cube_add(size=1, location=pos)
    obj = bpy.context.object
    for vert in obj.data.vertices:
        vert.co = (vert.co.x*size[0], vert.co.y*size[1], vert.co.z*size[2])
    return coat(obj, mat, bevel)


def drum(x, y, z, radius, height, mat, vertices=8, upper=None):
    bpy.ops.mesh.primitive_cone_add(vertices=vertices, radius1=radius,
        radius2=radius if upper is None else upper, depth=height,
        location=(x, y, z), rotation=(0, 0, pi/vertices))
    return coat(bpy.context.object, mat, min(height/5, .025))


def wire(points, r, mat):
    path = bpy.data.curves.new("Chasing", 'CURVE')
    path.dimensions = '3D'
    path.bevel_depth, path.bevel_resolution = r, 3
    spline = path.splines.new('POLY')
    spline.points.add(len(points) - 1)
    for p, pos in zip(spline.points, points):
        p.co = (*pos, 1)
    obj = bpy.data.objects.new("Inlay", path)
    scene.collection.objects.link(obj)
    return coat(obj, mat)


# Octagonal stepped plinth and gold-ringed, fluted supports.
for z, r, h, mat, end in [
    (.09, 1.03, .18, basalt, 1.03), (.185, 1, .035, gold, 1),
    (.26, .98, .14, stone, .87), (.36, .87, .067, basalt, .84),
    (.42, .83, .07, brass, .79), (.51, .78, .11, stone, .68),
    (.62, .68, .11, gold, .68), (1.37, .605, 1.46, basalt, .57),
    (2.1, .67, .1, gold, .67), (2.21, .63, .16, stone, .84),
    (2.32, .85, .1, brass, .85)
]:
    drum(0, 0, z, r, h, mat, upper=end)
for i in range(8):
    a = (i+.5)*tau/8
    x, y = .55*sin(a), .55*cos(a)
    for z, r, h, m in [(.74,.108,.14,brass), (1.38,.092,1.2,stone),
                       (2,.11,.1,gold), (.82,.115,.048,gold), (1.93,.117,.06,brass)]:
        drum(x, y, z, r, h, m, 16)
    for j in range(4):
        aa = a + j*pi/2
        wire([(x+.091*sin(aa), y+.091*cos(aa), z) for z in (.82, 1.94)], .012, gold)

# Sun and star medallion, with two fine scrolls on the front panel.
for r, width in [(.264,.026), (.195,.012), (.143,.018)]:
    wire([(r*sin(a*pi/48), -.647, 1.38+r*cos(a*pi/48)) for a in range(97)], width, gold)
for sign in (-1, 1):
    wire([(.142*sin(i*.17), -.573, 1.38+sign*(.21+i*.011)) for i in range(36)], .016, brass)
    block((0, -.62, 1.38+sign*.42), (.118,.052,.118), gold).rotation_euler.y = pi/4
for i in range(12):
    a = tau*i/12
    wire([(r*sin(a),-.684,1.38+r*cos(a)) for r in (.12, .23 if i%2 else .33)], .019, gold)
bpy.ops.mesh.primitive_ico_sphere_add(subdivisions=2, radius=.119, location=(0,-.704,1.38))
coat(bpy.context.object, lapis)
for z, w, d, h, m in [(2.395,1.92,1.34,.106,basalt), (2.47,2.08,1.46,.075,gold),
                      (2.55,2.18,1.50,.116,stone), (2.63,2.22,1.52,.058,brass)]:
    block((0,0,z), (w,d,h),m)
for x in (-1, 1):
    for i in range(6):
        block((x*(i+.5)*.16,-.709,2.403),(.086,.061,.086),gold).rotation_euler.y = pi/4
    block((x*.576,0,2.694),(1.146,1.5,.063),hide)
    for y in (-.705,.705):
        block((x*1.08,y,2.694),(.173,.132,.078),gold)


def paper(x, y, layer=1):
    u = abs(x)
    return (x, y, 2.732 + layer*(.142+.122*sin(pi*u/1.22)+.036*u) + .1*y + .029*u*y)


for side in (-1, 1):
    for k in range(9):
        layer = (k+1)/9
        vertices = [paper(side*max(.001,i/32)*(1.10-.022*layer), j*.69, layer)
                    for i in range(33) for j in (-1, 1)]
        faces = [(i,i+1,i+3,i+2) for i in range(0,64,2)]
        mesh = bpy.data.meshes.new("Leaves")
        mesh.from_pydata(vertices, [], faces if side < 0 else [f[::-1] for f in faces])
        leaf = bpy.data.objects.new("Leaf", mesh)
        scene.collection.objects.link(leaf)
        coat(leaf, vellum if k==8 else gilt if k%2 else brass)
        leaf.modifiers.new('Thickness','SOLIDIFY').thickness = .027
    for j in range(15):
        end = 1.0 if j in (0,14) else (.71 if j%5==0 else .934)
        y = -.598 + .085*j
        wire([paper(side*(.092+(end-.092)*i/32),y,1.025) for i in range(33)],
             .012 if j in (0,14) else .006, gold if j in (0,14) else ink)
    for x in (.096, 1.0):
        wire([paper(side*x, y, 1.025) for y in (-.598,.598)], .009, gold)
    # Two silk markers hanging below the binding.
    wire([(side*.16,-.67,2.921), (side*.17,-.813,2.87), (side*.24,-.85,2.49),
          (side*.245,-.845,2.30)], .031, hide)
    block((side*.245,-.845,2.30),(.068,.033,.07),gold).rotation_euler.y = pi/4


def point_at(obj, target):
    obj.rotation_euler = (Vector(target)-obj.location).to_track_quat('-Z','Y').to_euler()


for loc, power, size, color in [((-3,-4,5),370,2,(1,.73,.42)),
         ((3,-2,3),218,2,(.4,.57,1)), ((0,1,4.8),325,1.55,(.9,.83,.76))]:
    bpy.ops.object.light_add(type='AREA',location=loc)
    light = bpy.context.object
    light.data.energy, light.data.size, light.data.color = power, size, color
    point_at(light, (0,0,1.7))
bpy.ops.object.camera_add(location=(.48,-10,5.3))
scene.camera = bpy.context.object
scene.camera.data.type = 'ORTHO'
scene.camera.data.ortho_scale = 3.66
point_at(scene.camera, (0,0,1.52))
bpy.ops.render.render(write_still=True)
