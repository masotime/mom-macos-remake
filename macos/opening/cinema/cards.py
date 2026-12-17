"""Studio cards and the layered, gilded title, shot against transparency."""
from math import sin, cos, radians
from pathlib import Path

import bpy

from craft import (camera, link, sky, lamp, surface, emitter, bsdf, paint, rgb_ramp,
                   shader_node, variation, relief, ellipsoid, mesh, block, orient)
from edit import SHOTS, TITLE_IN, ramp
from lettering import contours, GLYPHS, TECH, CAPTION

SANS = Path(__file__).resolve().parents[3]/'ebitenui/_examples/demo/assets/fonts/notosans-bold.ttf'


def cut(text, coords, mat, radius, thickness, z, parent):
    """A bevel around every contour, including the counters of letters."""
    curve = bpy.data.curves.new(text, 'CURVE')
    curve.dimensions = '2D'
    curve.fill_mode = 'BOTH'
    curve.bevel_depth, curve.bevel_resolution = radius, 4
    curve.extrude = thickness
    for line in coords:
        spline = curve.splines.new('POLY')
        spline.points.add(len(line)-1)
        for p, (x, y) in zip(spline.points, line):
            p.co = (x, y, 0., 1.)
        spline.use_cyclic_u = True
    curve.materials.append(mat)
    return link(text, curve, (0., 0., z), parent)


def calligraphy(parent, word, center, width, height, metals, font=GLYPHS, lean=0., spacing=4.):
    steps = [font[letter][0]+spacing for letter in word]
    dx, dy = width/(sum(steps)-spacing), height/100
    left = center[0]-width*.5
    for letter, advance in zip(word, steps):
        outlines = [[(left+dx*x+lean*dy*(50-y), center[1]+dy*(50-y)) for x, y in stroke]
                    for stroke in contours(font[letter][1])]
        for mat, radius, thickness, z in metals:
            cut(letter, outlines, mat, radius*height, thickness, z, parent)
        left += dx*advance


def normal_z(mat):
    xyz = shader_node(mat, 'SeparateXYZ')
    paint(mat, xyz.inputs[0], shader_node(mat, 'NewGeometry').outputs['Normal'])
    return xyz.outputs['Z']


def publisher_type(parent, text, mat, row, size, font, lean=0.):
    # The flanks of the cast type recede toward the centre of the card.
    # Give the front a small roundover without rounding off the counters.
    data = bpy.data.curves.new(text, 'FONT')
    data.body, data.font = text, font
    data.space_character = .976
    data.shear = lean
    data.align_x, data.align_y = 'CENTER', 'CENTER'
    data.extrude, data.bevel_depth = .146, .011
    data.bevel_resolution, data.resolution_u = 4, 18
    data.materials.append(mat)
    ob = link(text, data)
    bpy.context.view_layer.update()
    solid = bpy.data.meshes.new_from_object(ob.evaluated_get(bpy.context.evaluated_depsgraph_get()))
    l, b, z = ob.bound_box[0]
    r, a, front = ob.bound_box[6]
    sx, sy = size[0]/(r-l), size[1]/(a-b)
    for v in solid.vertices:
        x, y, d = v.co
        u = (front-d)/(front-z)
        x, y = row[0]+sx*(x-(l+r)*.5), row[1]+sy*(y-(a+b)*.5)
        v.co = (x*(1.-.058*u), y*(1.-.015*u)-.118*u, -.52*u)
    solid.update()
    bpy.data.objects.remove(ob, do_unlink=True)
    return link(text, solid, parent=parent)


def studios(root):
    # Three distinct profiles leave a blue steel shoulder and glints on
    # the rolled edge between the dark front and the sides of each letter.
    cobalt = surface('Obsidian', (.00035, .0008, .004), .58, .982)
    steel = surface('Blued steel', (.096, .122, .358), .245, .76, glow=.486)
    silver = surface('Rolled silver', (.44, .542, 1.), .235, .805)
    layer = ((steel, .057, .118, -.061), (silver, .044, .044, .054),
             (cobalt, .006, .019, .143))
    calligraphy(root, 'SIMTEX', (-.19, .194), 6.813, .937, layer, TECH, spacing=5.83)
    ink = surface('Ink', (.0005, .0005, .001), .57, .97)
    copper = surface('Copper edges', (.7, .116, .004), .452, .88, glow=.386)
    calligraphy(root, 'SOFTWARE', (-.205, -.594), 4.193, .229,
                ((copper, .017, .061, 0.), (ink, .005, .023, .066)), CAPTION, spacing=8.)
    solar = emitter('Solar furnace', (1., 0., 0.), 1.2)
    spot = rgb_ramp(solar, normal_z(solar), [
        (.0, (.015, 0., 0.)), (.355, (.414, .0002, .00002)), (.571, (1., .005, .0)),
        (.798, (1., .068, .0)), (.899, (1., .147, .0)), (.975, (1., .357, .002)),
        (1., (1., .582, .014))])
    paint(solar, solar.node_tree.nodes['Emission'].inputs[0], spot)
    orb = ellipsoid('Sun', (-.183, .274, -2.746), (2.175, 2.133, 2.152), solar, root, n=192)
    beams = link('Rays', pos=(-.17, .276, -.53), parent=root)
    corona = emitter('Corona', (1., 0., 0.), 1.514)
    tex = shader_node(corona, 'TexCoord', object=beams)
    dist = shader_node(corona, 'VectorMath', operation='LENGTH')
    paint(corona, dist.inputs[0], tex.outputs['Object'])
    scale = shader_node(corona, 'Math', operation='MULTIPLY')
    paint(corona, scale.inputs[0], dist.outputs['Value'])
    scale.inputs[1].default_value = .17
    streak = rgb_ramp(corona, scale.outputs[0], [
        (0., (1., .454, .015)), (.27, (1., .251, 0.)), (.51, (1., .063, 0.)),
        (.71, (.844, .004, 0.)), (1., (.148, 0., 0.))])
    paint(corona, corona.node_tree.nodes['Emission'].inputs[0], streak)
    for x, y in ((-5.43, -2.269), (-2.945, 2.662), (1.619, 2.471),
                 (5.33, 2.173), (3.016, -2.99), (-1.838, -2.477)):
        r = (x*x+y*y)**.5
        w = .151
        mesh('Corona ray', [(-w*y/r, w*x/r, 0.), (w*y/r, -w*x/r, 0.),
                            (x, y, 0.)], [(0, 1, 2)], corona, beams, False)

    def pose(f):
        orb.rotation_euler.y = radians(.186*f)
        beams.rotation_euler.z = radians(.013*(f-96))
    return pose


def publisher(root):
    red = surface('Vermilion enamel', (.606, .00014, .0001), .398, .857)
    normal = normal_z(red)
    enamel = rgb_ramp(red, normal, [
        (0., (.109, .00002, .00008)), (.38, (.47, .0001, .0001)),
        (.92, (1., .009, .002)), (1., (.733, .0001, .00009))])
    bsdf(red, 'Base Color', enamel)
    bsdf(red, 'Emission Color', enamel)
    bsdf(red, 'Emission Strength', .353)
    font = bpy.data.fonts.load(str(SANS))
    publisher_type(root, 'and', red, (0., 1.689), (3.47, .734), font)
    publisher_type(root, 'MICRO', red, (-3.716, .065), (6.794, 1.412), font, lean=.18)
    publisher_type(root, 'PROSE', red, (3.601, .065), (6.804, 1.412), font)
    publisher_type(root, 'present', red, (0., -1.553), (7.516, .83), font)
    black = emitter('Inlay', (0., 0., 0.), 0.)
    for j in range(5):
        line = block('Speed line', (-3.691, -.511+.253*j, .071),
                     (7.081, .038, .014), black, root)
        line.visible_shadow = False

    def pose(f):
        root.rotation_euler.y = .061*sin((f/SHOTS[2].count-.5)*3.24)
    return pose


def title(root):
    bronze = surface('Antiqued rim', (.386, .103, .019), .288, .94, grain=84., depth=.0013)
    gold = surface('Gold leaf', (.926, .547, .117), .331, .827, grain=41., depth=.0022, glow=.226)
    red = surface('Garnet enamel', (.178, .022, .002), .405, .843)
    bsdf(red, 'Specular IOR Level', .174)
    texture = variation(red, 2.272, detail=8)
    bsdf(red, 'Base Color', rgb_ramp(red, texture, [
        (.267, (.012, .0031, .0004)), (.392, (.0413, .0061, .0006)),
        (.579, (.131, .026, .0013)), (.679, (.273, .092, .006)), (.863, (.696, .353, .041))]))
    relief(red, texture, .028, .462)
    mats = ((bronze, .039, .087, -.08), (gold, .027, .034, .061), (red, .006, .021, .112))
    calligraphy(root, 'MAGIC', (0., -1.023), 13.365, 1.796, mats, spacing=7.)
    calligraphy(root, 'Master', (.0, 3.157), 6.481, 1.091, mats, lean=.157, spacing=9.)
    calligraphy(root, 'of', (-.142, 1.521), 1.934, 1.159, mats, lean=.271, spacing=-3.)

    def pose(f):
        size = .967+.033*ramp(f, TITLE_IN-10, SHOTS[3].count-12)
        root.scale = (size,)*3
    return pose


def build(args):
    sky((.374, .294, .208) if args.shot == 3 else (.024, .028, .045))
    cam = camera((0., 0., 18.), (0., 0., 0.), 50.)
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = 16.
    root = link('Titles')
    motion = {1: studios, 2: publisher, 3: title}[args.shot](root)
    lamp('Rim', (-7., 6., 4.2), (1., .777, .441), 998., 4.9, (0., 0., 0.))
    lamp('Foot', (1.037, -6.123, 3.11), (1., .483, .183), 733., 3.66, (0., 0., 0.))
    lamp('Top', (2., 6., 2.51), (.617, .781, 1.), 527., 6.611, (0., 0., 0.))
    key = lamp('Softbox', (0., 0., 6.136), (1., .812, .621), 1368., 3.9, (0., 0., 0.))
    key.data.shape = 'RECTANGLE'
    key.data.size_y = 12.7
    if args.shot <= 2:
        for name, power in [('Rim', 791.), ('Top', 294.), ('Foot', 62.)]:
            bpy.data.lights[name].energy = power
        key.data.energy = 394. if args.shot == 1 else 216.
        key.data.size, key.data.size_y = 2.2, 8.37
    if args.shot == 3:
        key.data.energy = 629.
        key.data.size = 2.16
    def pose(frame):
        motion(frame)
        u = frame/SHOTS[args.shot].count
        if args.shot == 3:
            # Cross the face of the lettering as the choir enters.
            u = ramp(frame, TITLE_IN-14, SHOTS[3].count-12)
        key.location.x = -9.+u*18.19
        key.location.y = 1.642*cos(2.4*u)
        orient(key, (0., 0., 0.))
        key.rotation_euler.z += .274
        return {}
    return pose
