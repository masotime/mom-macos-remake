"""Bake the tabletop battlefield and prop sheet for one landscape.

meadow.py [meadow|desert|upland|tundra|sea] [--preview]
"""
import math
from math import cos, sin, pi, tau
from pathlib import Path
import random
import sys

import bpy
from mathutils import Vector

ROOT = Path(__file__).resolve().parents[3]
PREVIEW = "--preview" in sys.argv
OUT = ROOT / (".build/figure" if PREVIEW else "game/magic/combat/hdart")
OUT.mkdir(parents=True, exist_ok=True)
BIOME = next((a for a in sys.argv[1:] if a in ("desert","upland","tundra","sea")), "meadow")
rng = random.Random(9417)
uniform = rng.uniform

bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene
scene.render.engine = 'CYCLES'
scene.cycles.samples = 3 if PREVIEW else 12
scene.cycles.max_bounces = 1
scene.cycles.use_denoising = False
scene.render.threads_mode = 'FIXED'
scene.render.threads = 10
scene.render.resolution_x, scene.render.resolution_y = 3936,2112
scene.render.resolution_percentage = 100
scene.view_settings.view_transform = 'Standard'
scene.world = bpy.data.worlds.new('Sky')
scene.world.color = (.45,.55,.65)
sun=bpy.data.lights.new('Afternoon','SUN')
sun.energy,sun.color,sun.angle = 2.3, (1,.88,.67), math.radians(12)
light=bpy.data.objects.new('Sun',sun)
scene.collection.objects.link(light)
light.rotation_euler = Vector((.78,.45,-.85)).to_track_quat('-Z','Y').to_euler()
cam=bpy.data.cameras.new('Board projection')
cam.type='ORTHO'
camera=bpy.data.objects.new('Camera',cam)
scene.collection.objects.link(camera)
pitch=math.asin(11/20.5)
camera.location = (0,-160*cos(pitch),160*sin(pitch))
camera.rotation_euler = (pi/2-pitch,0,0)
scene.camera=camera

# A diffuse, multiscale turf material. World-space noise continues smoothly
# across the tactical diamonds, including along the camera's axes.
def turf():
    m=bpy.data.materials.new("Turf")
    m.use_nodes=True
    tree=m.node_tree
    tree.nodes.clear()
    add=tree.nodes.new
    wire=tree.links.new
    fn=add("ShaderNodeTexCoord")
    def noise(size,depth):
        n=add("ShaderNodeTexNoise")
        n.inputs["Scale"].default_value=size
        n.inputs["Detail"].default_value=depth
        n.inputs["Roughness"].default_value=.64
        wire(fn.outputs["Object"], n.inputs["Vector"])
        return n.outputs[0]
    def mix(a,b,k):
        n=add("ShaderNodeMixRGB")
        n.inputs[0].default_value=k
        wire(a,n.inputs[1])
        wire(b,n.inputs[2])
        return n.outputs[0]
    medium=mix(noise(.097,4.0),noise(.68,4.0),.31)
    field=mix(medium,noise(6,2.5),.36)
    ramp=add("ShaderNodeValToRGB")
    colors=[
        (.24,(.032,.086,.048)),
        (.39,(.062,.144,.057)),
        (.446,(.100,.181,.068)),
        (.49,(.145,.217,.074)),
        (.527,(.195,.247,.083)),
        (.56,(.227,.258,.091)),
        (.603,(.277,.240,.104)),
        (.665,(.321,.232,.108)),
        (.775,(.365,.292,.147)),
    ]
    # Rippled dune crests and wind-driven waves use a distorted band, while
    # the rougher mountain ground follows high-frequency ridged noise.
    if BIOME in ("desert","sea"):
        band=add("ShaderNodeTexWave")
        band.bands_direction="DIAGONAL"
        for k,v in {"Scale":.174 if BIOME=="desert" else .43, "Distortion":13.1,
                    "Detail":5, "Detail Scale":1.8, "Detail Roughness":.68}.items():
            band.inputs[k].default_value=v
        wire(fn.outputs["Object"],band.inputs["Vector"])
        field=mix(mix(field,medium,.45),band.outputs["Fac"],.057 if BIOME=="desert" else .18)
    if BIOME=="upland":
        fault=add("ShaderNodeTexVoronoi")
        fault.feature="DISTANCE_TO_EDGE"
        fault.inputs["Scale"].default_value=.63
        wire(fn.outputs["Object"],fault.inputs["Vector"])
        field=mix(field,fault.outputs["Distance"],.124)
    ramps={
        "desert":[(.15,.061,.031),(.245,.112,.061),(.39,.195,.095),(.472,.264,.141),
                  (.53,.33,.177),(.615,.405,.224),(.69,.485,.273),(.78,.581,.324),(.92,.712,.452)],
        "upland":[(.038,.048,.069),(.101,.115,.125),(.158,.169,.176),(.192,.195,.193),
                  (.252,.231,.197),(.292,.27,.231),(.34,.299,.252),(.39,.357,.271),(.52,.48,.415)],
        "tundra":[(.066,.096,.134),(.18,.24,.329),(.255,.343,.49),(.364,.443,.57),
                  (.51,.605,.716),(.643,.709,.753),(.73,.81,.913),(.81,.91,.99),(.99,1,1)],
        "sea":[(.006,.024,.067),(.005,.057,.12),(.009,.095,.162),(.012,.126,.205),
               (.022,.161,.242),(.027,.209,.271),(.04,.266,.325),(.124,.462,.506),(.91,1.01,1.21)]
    }
    if BIOME in ramps:
        colors=[(pos,col) for (pos,_),col in zip(colors,ramps[BIOME])]
    cr=ramp.color_ramp
    cr.elements.remove(cr.elements[1])
    for i,(v,c) in enumerate(colors):
        element=cr.elements.new(v) if i else cr.elements[0]
        element.position=v
        element.color=(*c,1)
    wire(field,ramp.inputs[0])
    surface=add("ShaderNodeBsdfDiffuse")
    wire(ramp.outputs[0],surface.inputs[0])
    wire(surface.outputs[0],add("ShaderNodeOutputMaterial").inputs[0])
    return m


materials=[]
def paint(name,c):
    m=bpy.data.materials.new(name)
    m.use_nodes=True
    nodes=m.node_tree.nodes
    shader=nodes.new('ShaderNodeBsdfDiffuse')
    shader.inputs[0].default_value=(*c,1)
    m.node_tree.links.new(shader.outputs[0],nodes["Material Output"].inputs[0])
    materials.append(m)
    return len(materials)-1


grass=[paint("Stalk",c) for c in [(.073,.19,.042),(.22,.31,.078),(.32,.41,.084),(.405,.39,.107),(.158,.251,.068)]]
stone=[paint("Shale",c) for c in [(.19,.171,.132),(.28,.264,.231),(.34,.318,.257),(.128,.149,.122)]]
flowers=[paint("Wildflower",c) for c in [(.83,.70,.37),(.97,.89,.62),(.43,.42,.93),(.87,.32,.08)]]
leaf=[paint("Foliage",c) for c in [(.065,.135,.038),(.127,.223,.047),(.154,.286,.061),(.177,.299,.043),(.249,.342,.057),(.35,.392,.08)]]
lime=[paint("Copper beech",c) for c in [(.127,.128,.028),(.195,.196,.040),(.242,.253,.047),(.278,.285,.029),(.354,.323,.047),(.401,.346,.05)]]
teal=[paint("Laurel",c) for c in [(.031,.079,.040),(.037,.121,.048),(.047,.154,.062),(.091,.207,.067),(.152,.267,.093),(.235,.294,.120)]]
wood=paint("Trunk",(.099,.047,.019))
near=paint("Bark",(.211,.102,.025))

if BIOME in ("desert","upland","tundra"):
    grass=[paint("Reed",c) for c in [(.32,.219,.104),(.51,.331,.116),(.442,.365,.113),(.295,.31,.133)]]
    if BIOME=="desert":
        stone=[paint("Sandstone",c) for c in [(.39,.18,.087),(.21,.085,.036),(.55,.258,.11),(.45,.22,.099)]]
    if BIOME=="tundra":
        stone+= [paint("Ice",c) for c in [(.55,.792,.99),(.891,.954,.99)]]

def shade(a):
    m=bpy.data.materials.new("Canopy shadow")
    m.use_nodes=True
    nodes=m.node_tree.nodes
    nodes.clear()
    holes=nodes.new("ShaderNodeBsdfTransparent")
    shadow=nodes.new("ShaderNodeEmission")
    shadow.inputs[0].default_value=(.007,.012,.017,1)
    mix=nodes.new("ShaderNodeMixShader")
    mix.inputs[0].default_value=a
    wire=m.node_tree.links.new
    wire(holes.outputs[0],mix.inputs[1])
    wire(shadow.outputs[0],mix.inputs[2])
    wire(mix.outputs[0],nodes.new("ShaderNodeOutputMaterial").inputs[0])
    materials.append(m)
    return len(materials)-1

shades=[shade(v) for v in (.12,.21,.29,.47)]

class Cover:
    def __init__(self):
        self.v=[]
        self.f=[]
        self.m=[]

    def mesh(self,name):
        m=bpy.data.meshes.new(name)
        m.from_pydata(self.v,[],self.f)
        for mat in materials:
            m.materials.append(mat)
        m.polygons.foreach_set("material_index",self.m)
        m.update()
        obj=bpy.data.objects.new(name,m)
        scene.collection.objects.link(obj)
        return obj

    def tuft(self,x,y,h):
        a=uniform(-.6,.6)
        for _ in range(rng.randint(3,6)):
            r=h*uniform(.42,1.1)
            p=x+uniform(-.055,.055)
            q=y+uniform(-.055,.055)
            off=uniform(-1,1)+a
            i=len(self.v)
            self.v.extend([(p-.014,q,.003),(p+.018,q,.003),(p+r*off,q+.02,r)])
            self.f.append((i,i+1,i+2))
            self.m.append(rng.choice(grass))

    def boulder(self,x,y,z,r,mat,h=.83):
        a=uniform(0,tau)
        n=7
        start=len(self.v)
        for u,v in [(-.72,.69),(-.09,1),(.45,.78),(.8,.36)]:
            for j in range(n):
                theta=a+(j+u*.42)*tau/n
                factor=r*v*uniform(.81,1.18)
                self.v.append((x+factor*cos(theta),y+factor*sin(theta),z+h*r*(u+uniform(-.163,.163))))
        for u in range(3):
            for j in range(n):
                i0=start+n*u+j
                i1=start+n*u+(j+1)%n
                self.f.append((i0,i1,i1+n,i0+n))
                self.m.append(mat)
        self.f.append(tuple(range(start+3*n,start+4*n)))
        self.m.append(mat)

    def branch(self,x,y,z,x2,y2,z2,w):
        start=len(self.v)
        for a,b,c,d in [(x,y,z,w),(x2,y2,z2,w*.6)]:
            for j in range(6):
                self.v.append((a+d*cos(j*pi/3),b+d*sin(j*pi/3),c))
        for j in range(6):
            a=start+j
            b=start+(j+1)%6
            self.f.append((a,b,b+6,a+6))
            self.m.append(near if j==4 else wood)


def bake(name,alpha):
    scene.render.film_transparent=alpha
    scene.render.image_settings.file_format="PNG" if alpha else "JPEG"
    scene.render.image_settings.quality=94
    scene.render.image_settings.color_mode="RGBA" if alpha else "RGB"
    scene.render.filepath=str(OUT/name)
    bpy.ops.render.render(write_still=True)


# Leave a clean central plain for ranks of miniatures. The board texture is
# baked once, so generating grass has no cost in the live game.
width=121.75
cam.ortho_scale=width
bpy.ops.mesh.primitive_plane_add(size=width+2)
ground=bpy.context.object
ground.data.materials.append(turf())
cover=Cover()
for i in range(dict(meadow=7700,sea=0,desert=798,tundra=854,upland=2789)[BIOME]):
    x,y=uniform(-61,61),uniform(-61,61)
    for _ in range(rng.randint(2,8)):
        cover.tuft(x+uniform(-.52,.52),y+uniform(-.41,.41),uniform(.08,.277))
for i in range(0 if BIOME=="sea" else 1350):
    x,y=uniform(-61,61),uniform(-61,61)
    if i%2==1 or BIOME!="meadow":
        for _ in range(rng.randint(2,5)):
            cover.boulder(x+uniform(-.28,.28),y+uniform(-.27,.27),.008,uniform(.048,.154),rng.choice(stone),.64)
    else:
        c=rng.choice(flowers)
        for _ in range(rng.randint(2,8)):
            cover.boulder(x+uniform(-.31,.31),y+uniform(-.21,.21),.093,uniform(.028,.072),c)
vegetation=cover.mesh("Ground cover") if cover.v else None
bake(BIOME+".jpg",False)
if BIOME=="sea":
    sys.exit(0)
for obj in [vegetation,ground]:
    bpy.data.objects.remove(obj,do_unlink=True)

# Five leafy tree silhouettes and five glacial rock clusters correspond to
# the two original categories of scenery on top of the ground layer.
props=Cover()
cam.ortho_scale=18
scene.render.resolution_x,scene.render.resolution_y=900,360
scene.cycles.samples=12 if PREVIEW else 48
for i in range(10):
    x=(i%5-2)*3.6
    y=((.5-i//5)*3.6-.96)/sin(pitch)
    size = 1 if i<5 else .67
    for k,mat in enumerate(shades):
        start=len(props.v)
        radius=(1.128-.238*k)*size
        for j in range(28):
            a=j*tau/28
            props.v.append((x+radius*(cos(a)+.45),y+radius*(sin(a)+.2),k*.006))
        props.f.append(tuple(range(start,start+28)))
        props.m.append(mat)
    if BIOME=="desert" and i<5:
        cactus=[paint("Yucca",v) for v in [(.026,.131,.071),(.045,.207,.073),(.183,.26,.044),(.264,.37,.097)]]
        height=1.21+i*.231
        if i in (0,2,4):
            # Segmented saguaro with the arms at different heights.
            for j in (-1,0,1):
                h=height*(1 if not j else .73+.095*j)
                off=j*(.385+.044*i)
                w=.168 if j else .232
                for k in range(9):
                    if j and k<5:
                        tx=x+off*sin(k*pi/8)
                        tz=h*(.376+.194*(1-cos(k*pi/8)))
                    else:
                        tx,tz=x+off,h*k/8
                    props.boulder(tx,y,tz,w,cactus[1 if k<8 else 2],1.48)
                props.boulder(x+off,y-.038,h+w,.08,flowers[3],1.62)
        for k in range(6+i):
            a=uniform(0,tau)
            px,py=x+.448*cos(a),y+.282*sin(a)
            props.boulder(px,py,.143,.192,rng.choice(cactus),1.62)
            props.boulder(px,py,.348,.076,rng.choice(flowers))
    elif BIOME in ("tundra","upland") and i<5:
        size=.66+.067*i
        props.branch(x,y,0,x,y,2.27*size,.18)
        snow=stone[-1]
        for row in range(6):
            for j in range(14):
                a=tau*(j+.4*row)/14
                r=(.761-.112*row)*size
                z=(.729+.323*row)*size+uniform(-.036,.036)
                for k in range(3):
                    d=r*(1-k*.272)
                    props.boulder(x+d*cos(a),y+d*sin(a),z+.164*k,.261*size,teal[1+min(k,2)])
                if BIOME=="tundra":
                    props.boulder(x+.88*r*cos(a),y+.88*r*sin(a),z+.24,.188*size,snow,.64)
    elif i<5:
        foliage=[leaf,teal,leaf,lime,teal][i]
        s=[.89,.96,1.015,.86,1.03][i]
        props.branch(x,y,0,x+.09,y,1.59*s,.15)
        for k in range(8):
            a=tau*k/8
            tx,ty=x+.49*s*cos(a),y+.49*s*sin(a)
            props.branch(x,y,uniform(.36,.81),tx,ty,1.43*s,.074)
            props.boulder(tx,ty,1.48*s+uniform(-.123,.124),s*uniform(.369,.563),rng.choice(foliage[:3]),1.21)
        props.boulder(x,y,1.91*s,.691*s,foliage[3],1.17)
        for k in range(74):
            a=uniform(0,tau)
            b=uniform(-.85,1.39)
            tx=x+.836*s*cos(a)*cos(b)
            ty=y+.836*s*sin(a)*cos(b)
            tz=1.81*s+.714*s*sin(b)
            c=foliage[min(5,max(0,int(2+b*1.72+uniform(-.86,1.9))))]
            props.boulder(tx,ty,tz,s*uniform(.139,.303),c)
    else:
        for j in range(7):
            a=tau*j/7
            size=uniform(.278,.53) if j<3 else uniform(.14,.29)
            props.boulder(x+.478*cos(a),y+.3*sin(a),.054,size,rng.choice(stone),1.6 if i>7 else 1.04)
    for _ in range(12):
        props.tuft(x+uniform(-.592,.531),y+uniform(-.31,.31),uniform(.18,.34))
props.mesh("Forest edge")
bake(BIOME+"-props.png",True)
