"""Studio cards and the layered, gilded title, shot against transparency."""
from math import sin, cos, radians
from pathlib import Path

import bpy

from craft import (camera, link, sky, lamp, surface, emitter, bsdf, paint, rgb_ramp,
                   shader_node, variation, relief, ellipsoid, mesh, block, orient)
from edit import SHOTS, TITLE_IN, ramp
from lettering import contours, GLYPHS, TECH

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


def sans(parent, text, mat, row, size, font, depth=.009, lean=0.):
    data = bpy.data.curves.new(text, 'FONT')
    data.body, data.font = text, font
    data.space_character = .984
    data.shear = lean
    data.align_x, data.align_y = 'CENTER', 'CENTER'
    data.extrude, data.bevel_depth = .053, depth
    data.bevel_resolution, data.resolution_u = 4, 18
    data.materials.append(mat)
    ob = link(text, data, parent=parent)
    bpy.context.view_layer.update()
    l, b, _ = ob.bound_box[0]
    r, a, _ = ob.bound_box[6]
    sx, sy = size[0]/(r-l), size[1]/(a-b)
    ob.location = (row[0]-sx*.5*(l+r), row[1]-sy*.5*(a+b), .0)
    ob.scale = (sx, sy, sy)
    return ob


def studios(root):
    cobalt = surface('Deep glass', (.001, .002, .011), .669, .903)
    bsdf(cobalt, 'Specular IOR Level', .039)
    silver = surface('Polished platinum', (.491, .617, .861), .211, .821, glow=.496)
    layer = ((silver, .023, .078, 0.), (cobalt, .005, .031, .096))
    calligraphy(root, 'SIMTEX', (0., .168), 6.893, .963, layer, TECH, spacing=1.07)
    font = bpy.data.fonts.load(str(SANS))
    ink = emitter('Ink', (.002, .002, .006), .73)
    sans(root, 'SOFTWARE', ink, (0., -.644), (3.463, .294), font, depth=.009, lean=.127)
    solar = surface('Solar furnace', (.54, .135, .012), .96)
    geometry = shader_node(solar, 'NewGeometry')
    pos = shader_node(solar, 'SeparateXYZ')
    paint(solar, pos.inputs[0], geometry.outputs['Normal'])
    spot = rgb_ramp(solar, pos.outputs['Z'], [
        (.06, (.216, .003, .0)), (.53, (.723, .011, .001)), (.812, (1., .076, .0)),
        (.944, (1., .322, .006)), (.99, (1., .811, .201))])
    bsdf(solar, 'Emission Color', spot)
    bsdf(solar, 'Emission Strength', 2.541)
    bsdf(solar, 'Base Color', (.021, .002, 0., 1.))
    texture = variation(solar, 3.316, 7, rough=.65)
    relief(solar, texture, .114, .343)
    orb = ellipsoid('Sun', (0., .137, -2.746), (2.086,)*3, solar, root, n=192)
    beams = link('Rays', parent=root)
    gold = emitter('Corona', (1., .21, .009), 2.27)
    light = emitter('Spine', (1., .461, .021), 3.016)
    for x, y in ((-5.57, -2.), (-2.92, 2.796), (1.664, 2.589),
                 (5.423, 2.476), (3.148, -2.882), (-1.769, -2.49)):
        r = (x*x+y*y)**.5
        for k, (w, dye) in enumerate(((.206, gold), (.064, light))):
            z = -.53+.023*k
            mesh('Corona ray', [(-w*y/r, w*x/r, z), (w*y/r, -w*x/r, z),
                 (x*(1-.238*k), y*(1-.238*k), z)], [(0, 1, 2)], dye, beams, False)

    def pose(f):
        orb.rotation_euler.y = radians(.186*f)
        beams.rotation_euler.z = radians(.013*(f-96))
    return pose


def publisher(root):
    red = surface('Candy apple', (.573, .0016, .00083), .307, .847,
                  grain=18., depth=.0021, glow=.37)
    font = bpy.data.fonts.load(str(SANS))
    sans(root, 'and', red, (0., 1.713), (3.371, .747), font)
    sans(root, 'MICRO', red, (-3.739, .116), (6.178, 1.423), font, lean=.147)
    sans(root, 'PROSE', red, (3.292, .116), (6.988, 1.423), font)
    sans(root, 'present', red, (0., -1.546), (7.543, .889), font)
    black = emitter('Speed lines', (0., 0., 0.), 0.)
    for j in range(6):
        line = block('Inlay', (-3.763, -.463+.204*j, .173),
                     (6.622, .051, .039), black, root)
        line.visible_shadow = False

    def pose(f):
        root.rotation_euler.y = .083*sin((f/SHOTS[2].count-.5)*3.24)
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
    sky((.374, .294, .208))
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
    if args.shot == 2:
        key.data.energy = 497.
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
