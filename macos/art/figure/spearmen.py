"""Generate the high-men formation sprites with Blender 4.5 LTS.

Run in Blender's Python module with --preview first, then without options for
the complete atlas sequence. Each sprite is framed at 280x210, with its floor
at (140,168). Eight linked instances share one animated, editable mesh.
Pass --scene my-copy.blend to render an edited copy of that scene.
"""
from pathlib import Path
from math import sin, cos, radians, pi, tau, sqrt
import sys
from tempfile import TemporaryDirectory
from sheets import complete

import bpy
from mathutils import Vector

ROOT = Path(__file__).resolve().parents[3]
PREVIEW = "--preview" in sys.argv
WORK = ROOT / ".build" / "figure"
OUT = WORK if PREVIEW else ROOT / "game/magic/combat/hdart"
for directory in [WORK, OUT]:
    directory.mkdir(parents=True, exist_ok=True)


def setup_atlas(scene):
    """Keep the camera framing and alpha format stable for edited scenes."""
    scene.render.resolution_x, scene.render.resolution_y = 1120, 420
    scene.render.resolution_percentage = 100
    scene.render.image_settings.file_format = "PNG"
    scene.render.image_settings.color_mode = "RGBA"
    scene.render.film_transparent = True
    if PREVIEW:
        scene.cycles.samples = 20


def bake(scene, name="guard"):
    """Export poses in game order, independent of Blender's file numbering."""
    # A failed render must leave the old set usable. Stage outside the
    # embed glob so a compiler never opens a partly written PNG.
    with TemporaryDirectory(dir=WORK, prefix=name+"-") as tmp:
        staged = []
        for frame in ([0, 9] if PREVIEW else range(12)):
            scene.frame_set(frame + 1)
            target = Path(tmp) / f"{name}-{frame:02d}.png"
            scene.render.filepath = str(target)
            bpy.ops.render.render(write_still=True)
            if not complete(target):
                raise RuntimeError(f"Invalid sheet {target.name}")
            staged.append(target)
        for target in staged:
            target.replace(OUT / target.name)


if "--scene" in sys.argv:
    source = Path(sys.argv[sys.argv.index("--scene") + 1]).resolve(strict=True)
    bpy.ops.wm.open_mainfile(filepath=str(source), use_scripts=False)
    setup_atlas(bpy.context.scene)
    bake(bpy.context.scene)
    sys.exit(0)

bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene
scene.render.engine = "CYCLES"
scene.cycles.samples = 80
scene.cycles.max_bounces = 3
scene.cycles.use_denoising = False
scene.cycles.seed = 150
scene.render.threads_mode = "FIXED"
scene.render.threads = 10
setup_atlas(scene)
scene.render.use_persistent_data = True
scene.view_settings.view_transform = "Standard"
scene.world = bpy.data.worlds.new("Cool skylight")
scene.world.color = (.36,.42,.57)
scene.world.use_nodes = True
sky = scene.world.node_tree.nodes["Background"]
sky.inputs[0].default_value = (.58,.70,1,1)
sky.inputs[1].default_value = .62

# Strong directional modelling, warm key and cool backlight read at 90 pixels.
def sun(name, xyz, energy, tint):
    data = bpy.data.lights.new(name, "SUN")
    data.energy, data.color, data.angle = energy, tint, radians(8)
    light = bpy.data.objects.new(name, data)
    scene.collection.objects.link(light)
    light.location = xyz
    light.rotation_euler = (-Vector(xyz)).to_track_quat("-Z", "Y").to_euler()


sun("Morning", (-4,-5,7), 3.5, (1,.87,.69))
sun("Edge", (2,5,3), 3.0, (.68,.86,1))
sun("Bounce", (4,-5,1), .58, (1,.67,.54))

camera = bpy.data.cameras.new("Atlas projection")
camera.type, camera.ortho_scale = "ORTHO", 4*5.6
rig = bpy.data.objects.new("Camera",camera)
scene.collection.objects.link(rig)
pitch = radians(28)
rig.location = (0,-18*cos(pitch),18*sin(pitch))
rig.rotation_euler = (pi/2 - pitch, 0, 0)
scene.camera = rig

materials = []
def mat(name, rgb, metal=0, rough=.62):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    m.diffuse_color = [*rgb,1]
    node = m.node_tree.nodes["Principled BSDF"]
    node.inputs["Base Color"].default_value = (*rgb,1)
    node.inputs["Metallic"].default_value = metal
    node.inputs["Roughness"].default_value = rough
    materials.append(m)
    return len(materials)-1


def shade(opacity):
    m = bpy.data.materials.new("Contact %g" % opacity)
    m.use_nodes = True
    tree = m.node_tree
    tree.nodes.clear()
    alpha = tree.nodes.new("ShaderNodeBsdfTransparent")
    ink = tree.nodes.new("ShaderNodeEmission")
    ink.inputs[0].default_value = (.005,.004,.012,1)
    mix = tree.nodes.new("ShaderNodeMixShader")
    mix.inputs[0].default_value = opacity
    tree.links.new(alpha.outputs[0],mix.inputs[1])
    tree.links.new(ink.outputs[0],mix.inputs[2])
    tree.links.new(mix.outputs[0],tree.nodes.new("ShaderNodeOutputMaterial").inputs[0])
    materials.append(m)
    return len(materials)-1


ink = mat("Undersuit",(.012,.012,.024))
leather = mat("Tanned leather",(.088,.030,.011))
amber = mat("Copper",(.29,.092,.021),.35)
brass = mat("Gilt",(.91,.48,.086),.6,.33)
gilt = mat("Polished edge",(1,.78,.33),.42,.30)
steel = mat("Blued steel",(.066,.111,.174),.64,.35)
silver = mat("Bright steel",(.43,.56,.72),.48,.30)
pearl = mat("Ivory",(.96,.88,.68),.19,.39)
midnight = mat("Enamel",(.007,.027,.072),.28)
# Saturated green is reserved for the runtime team dye. No other surface uses it.
dye = mat("Banner",(.003,.39,.025),.02,.77)
highlight = mat("Banner highlight",(.005,.67,.038))
shadow = [shade(a) for a in [.15,.33,.62]]
V = Vector


class Sculpt:
    """Cross sections for plate, fabric and articulated limbs share topology."""
    def __init__(self):
        self.verts, self.faces, self.colors = [], [], []

    def slab(self, points, color):
        idx = len(self.verts)
        self.verts.extend(points)
        self.faces.append(tuple(range(idx,idx+len(points))))
        self.colors.append(color)

    def forms(self, rings, color, caps=True):
        start = len(self.verts)
        n = len(rings[0])
        for ring in rings:
            self.verts.extend(ring)
        for k in range(len(rings)-1):
            i = start+k*n
            for j in range(n):
                a,b = i+j, i+(j+1)%n
                self.faces.append((a,b,b+n,a+n))
                self.colors.append(color[k] if isinstance(color,list) else color)
        if caps:
            self.faces.append(tuple(reversed(range(start,start+n))))
            end = len(self.verts)
            self.faces.append(tuple(range(end-n,end)))
            self.colors.extend((color[0],color[-1]) if isinstance(color,list) else (color,color))

    def stack(self, base, sections, color, n=16, wrinkle=0):
        rings = []
        for z,x,y,*delta in sections:
            pos = V(base) + V((0,delta[0] if delta else 0,z))
            ring = []
            for j in range(n):
                a = tau*j/n
                factor = 1 + wrinkle*cos(6*a)
                ring.append(pos+V((cos(a)*x*factor,sin(a)*y*factor,0)))
            rings.append(ring)
        self.forms(rings,color)

    def orb(self,pos,xyz,color):
        x,y,z=xyz
        self.stack(pos,[(z*sin(a),x*cos(a),y*cos(a)) for a in
                        (radians(p) for p in [-87,-60,-30,0,30,60,87])],color,12)

    def rod(self, a, b, r1, r2, color, n=10):
        a,b = V(a),V(b)
        axis = (b-a).normalized()
        side = axis.cross(V((1,0,0)) if abs(axis.x)<.85 else V((0,1,0))).normalized()
        other = axis.cross(side)
        ring = [cos(tau*j/n)*side + sin(tau*j/n)*other for j in range(n)]
        self.forms([[a+r1*v for v in ring],[b+r2*v for v in ring]],color)

    def band(self,a,b,start,end,r,col):
        self.rod(a.lerp(b,start),a.lerp(b,end),r,r,col)

    def pennon(self,p,up,wind):
        # Folded streamers
        for off,k in [(0,.29),(-.08,.19)]:
            pts=[p+V((0,t*wind*k,off-.09*t+.04*sin(6*t))) for t in [0,.4,.8,1]]
            for i in range(3):
                self.slab([pts[i],pts[i+1],pts[i+1]-up*.069,pts[i]-up*.066],highlight if i==1 else dye)

    def shield(self, center, angle):
        # Curved heraldic panel with embossed gilding.
        def at(x,y,z):
            return center+V((x*cos(angle)-y*sin(angle),x*sin(angle)+y*cos(angle),z))
        edge=[(0,.43),(-.29,.325),(-.296,.04),(-.226,-.22),(0,-.455),(.226,-.22),(.296,.04),(.29,.325)]
        def ring(s,d):
            return [at(x*s,d+.85*(s*x)**2,z*s) for x,z in edge]
        self.forms([ring(1,.04),ring(1,-.01),ring(.92,-.03),ring(.86,-.017),ring(.02,-.052)],
                   [leather,brass,ink,dye])
        for i in range(8):
            a=i*tau/8
            x,z=sin(a),cos(a)
            outer=(.29 if i%4==0 else .22) if i%2==0 else .157
            self.slab([at(.05*x-.046*z,-.065,.05*z+.038*x+.04),
                       at(outer*x,-.068,outer*z+.04),
                       at(.05*x+.046*z,-.065,.05*z-.038*x+.04)],pearl)
        self.orb(at(0,-.079,.04),(.10,.07,.10),brass)
        self.orb(at(0,-.132,.04),(.055,.035,.055),midnight)
        self.orb(at(-.01,-.16,.07),(.017,.017,.017),gilt)

    def helmet(self,p,sway):
        self.orb(p,(.199,.192,.214),ink)
        # Brass brow, steel pointed crown and flared neck guard.
        self.stack(p,[(.015,.214,.217),(.046,.241,.237),(.082,.228,.223),(.128,.206,.20),
                      (.202,.14,.14),(.245,.06,.062),(.26,.014,.02)],
                   [brass,gilt,steel,silver,silver,gilt])
        for s in [-1,1]:
            corner = p+V((s*.192,-.088,.041))
            self.slab([corner, p+V((s*.115,-.192,-.057)),p+V((s*.084,-.179,-.198)),
                       p+V((s*.198,-.079,-.141))],silver)
            self.rod(p+V((s*.115,-.192,-.057)),p+V((s*.084,-.179,-.198)),.014,.014,brass)
        self.stack(p,[(-.15,.218,.096,.116),(.025,.202,.122,.09)],steel)
        self.rod(p+V((0,-.219,.066)),p+V((0,-.211,-.122)),.03,.017,brass)
        self.rod(p+V((0,-.211,.076)),p+V((0,-.017,.267)),.024,.021,brass)
        self.orb(p+V((0,-.23,.058)),(.042,.028,.044),gilt)
        self.rod(p+V((0,0,.243)),p+V((0,0,.34)),.075,.043,brass)
        # Swept crest silhouette, visible against the cape.
        rings=[]
        for y,z,w,h in [(-.038,.324,.04,.025),(.008,.412,.10,.078),(.15,.43,.12,.105),
                         (.34,.375,.095,.09),(.49,.198+sway,.055,.081),(.55,.096+sway,.003,.003)]:
            rings.append([p+V((cos(j*tau/10)*w,y,z-sin(j*tau/10)*h)) for j in range(10)])
        self.forms(rings,[dye,highlight,dye,dye,dye])


def pose(step=0, hit=0, march=False, guard=0, costume=None):
    body=Sculpt()
    bob = -.05*abs(cos(step)) if march else -.12*hit-.07*guard
    sway = .06*sin(step) if march else .1*hit
    waist = V((0,-.105*hit,1.03+bob))
    chest = waist+V((0,-.18*hit-.055*guard,.363))
    head = chest+V((0,-.05-.083*hit,.325))
    for rad,material in zip([.51,.39,.24],shadow):
        body.slab([(rad*cos(tau*j/32),rad*.78*sin(tau*j/32),.003+.004*(1-rad)) for j in range(32)],material)
    for side in (() if getattr(costume, "serpent", False) else (-1,1)):
        # Two-link knees, feet lock to the ground for the planted half of a stride.
        lift = max(0,-sin(step)*side)*.19 if march else 0
        stride = .31*cos(step) if march else .105+.21*hit
        ankle = V((.162*side,-stride*side,.116+lift))
        hip = waist+V((side*.136,0,-.1))
        mid = (ankle+hip)*.5
        knee = mid+V((side*.017,-sqrt(max(.002,.45**2-(mid-hip).length**2)),.012))
        body.rod(ankle,knee,.076,.117,ink)
        body.rod(knee,hip,.109,.143,steel)
        body.band(ankle,knee,.085,.87,.103,leather)
        body.band(ankle,knee,.69,.81,.117,brass)
        body.orb(knee+V((0,-.04,0)),(.119,.118,.115),steel)
        body.stack(ankle,[(-.11,.116,.172,-.065),(-.069,.122,.193,-.073),(.006,.107,.16,-.041),(.078,.096,.088)],[ink,leather,leather],10)
        body.orb(ankle+V((0,-.17,-.044)),(.116,.107,.069),steel)
    # Tunic, plate, belt.
    body.stack(waist,[(-.33,.33,.26),(-.288,.331,.26),(-.061,.229,.18),(.21,.24,.2)],[brass,dye,dye],24,.062)
    body.stack(waist,[(-.082,.268,.211),(-.01,.269,.214),(.023,.245,.196)],[leather,brass])
    body.orb(waist+V((0,-.207,-.04)),(.078,.031,.053),brass)
    body.stack(chest,[(-.343,.221,.18,.18*hit),(-.278,.266,.212,.12*hit),(-.233,.251,.201,.12*hit),
                      (-.098,.338,.245),(.014,.321,.196),(.069,.18,.16)],
               [steel,brass,steel,silver,steel])
    body.orb(chest+V((0,-.233,-.084)),(.086,.039,.075),brass)
    body.stack(chest,[(.03,.241,.207),(.099,.255,.225),(.159,.199,.192)],[dye,highlight],20,.04)
    # A rippling cape down the back. The scallop pattern stays in phase under motion.
    rings=[]
    for k in range(9):
        f=k/8
        row=[]
        for j in range(15):
            s=j/7-1
            row.append(chest+V((s*(.233+.16*f),.233+.255*f+.044*cos(s*pi*3)+(.24*hit+sway)*f-.08*s*s,
                                .105-.886*f+.080*s*s+.03*f*sin(8*s+step))))
        rings.append(row)
    for i in range(len(rings)-1):
        for j in range(14):
            body.slab([rings[i][j],rings[i+1][j],rings[i+1][j+1],rings[i][j+1]],
                      brass if i==7 or j in (0,13) else dye)
    if costume:
        costume.head(body, head, sway)
    else:
        body.helmet(head,sway)
    # The two arms use a common articulated profile and follow the selected pose.
    for side in [-1,1]:
        shoulder=chest+V((side*.305,0,-.035))
        if side==1:
            hand=chest+V((.32,-.359-.175*guard,-.206+.13*guard+.036*sin(step)))
        else:
            hand=chest+V((-.426,-.314-.355*hit-.075*cos(step)*march,-.191+.056*hit+.07*guard+.04*sin(step)))
        if costume:
            hand=costume.grip(chest,side,hand,hit)
        elbow=(shoulder+hand)*.5+V((side*.07,.135*(1-hit),-.165*(1-hit)))
        body.rod(shoulder,elbow,.14,.088,ink)
        body.orb(elbow,(.11,.105,.101),steel)
        body.rod(elbow,hand,.117,.073,silver)
        body.band(elbow,hand,.68,.84,.093,brass)
        body.orb(hand,(.103,.092,.098),leather)
        body.stack(shoulder,[(-.126,.165,.169),(-.072,.193,.189),(-.038,.192,.187),
                             (.053,.162,.153),(.10,.097,.123),(.117,.041,.059)],
                   [ink,brass,steel,silver,silver],12)
        body.orb(shoulder+V((0,-.185,-.045)),(.039,.028,.038),gilt)
        if costume:
            costume.hand(body, side, hand, hit, guard, step, march)
        elif side==1:
            body.shield(hand+V((.033,-.118,-.037)),.41-.195*guard)
        else:
            pitch=.104+hit*1.29+.075*sin(step)*march
            up=V((-.055,-sin(pitch),cos(pitch))).normalized()
            foot,tip = hand-up*1.03,hand+up*1.38
            body.rod(foot,tip,.037,.031,leather)
            body.band(foot,tip,.89,.94,.05,brass)
            body.band(foot,tip,.0,.047,.048,brass)
            body.rod(tip-up*.17,tip,.055,.035,brass)
            blade=tip+up*.26
            edge=tip+up*.019
            sv=V((.76,-.54*cos(pitch),-.54*sin(pitch))).normalized()*.095
            normal=up.cross(sv).normalized()*.049
            for direction in [-1,1]:
                for s in [-1,1]:
                    body.slab([tip-up*.093,edge+sv*s,blade,edge+normal*direction],pearl if s==direction else silver)
            body.pennon(tip-up*.161,up,1)
    if costume:
        costume.finish(body, chest, step, hit, march)
    return body


def render(name, pose, *, fit=False):
    # Idle, six equally spaced walk poses, four attack poses and a guard pose.
    poses=[pose()]+[pose(tau*i/6,march=True) for i in range(6)]
    poses += [pose(hit=f) for f in (.24,.66,1,.57)]+[pose(guard=1)]
    if fit:
        # Compute one scale for the complete movement cycle. The eight
        # headings share an orthographic camera and a ground-plane anchor.
        # Use the circular envelope of every vertex, including tips in flight.
        from math import hypot
        ratio = 1.0
        for p in poses:
            for x,y,z in p.verts:
                r = hypot(x,y)
                ratio = max(ratio,r/2.70,(r*sin(pitch)+z*cos(pitch))/3.27,
                            (r*sin(pitch)-z*cos(pitch))/.76)
        print(f"Atlas fit {name} {1/ratio:.3f}",flush=True)
        for p in poses:
            p.verts = [(x/ratio,y/ratio,z/ratio) for x,y,z in p.verts]
        if "--check" in sys.argv:
            assert all(p.faces==poses[0].faces and len(p.verts)==len(poses[0].verts)
                       for p in poses)
            return
    mesh=bpy.data.meshes.new(name)
    mesh.from_pydata(poses[0].verts,[],poses[0].faces)
    for m in materials:
        mesh.materials.append(m)
    for face,idx in zip(mesh.polygons,poses[0].colors):
        face.material_index=idx
    mesh.update()
    for index,angle_name in enumerate(["North","NE","East","SE","South","SW","West","NW"]):
        guard=bpy.data.objects.new(angle_name,mesh)
        scene.collection.objects.link(guard)
        guard.location=((index%4-1.5)*5.6, ((.5-index//4)*4.2-1.26)/sin(pitch),0)
        guard.rotation_euler.z=(4-index)*pi/4

    guard.shape_key_add(name="Rest")
    for i,p in enumerate(poses[1:],start=1):
        assert p.faces==poses[0].faces and len(p.verts)==len(mesh.vertices)
        key=guard.shape_key_add(name=f"Pose {i}", from_mix=False)
        for pt,v in zip(key.data,p.verts):
            pt.co=v
        for delta in [-1,0,1]:
            key.value=1 if delta==0 else 0
            key.keyframe_insert(data_path="value",frame=i+1+delta)

    scene.frame_start,scene.frame_end=1,len(poses)
    scene.render.fps=12
    scene.frame_set(1)
    if not PREVIEW:
        bpy.ops.wm.save_as_mainfile(filepath=str(WORK/("sun-guard.blend" if name == "guard" else name+".blend")))
    bake(scene, name)

if __name__ == "__main__":
    render("guard", pose)
