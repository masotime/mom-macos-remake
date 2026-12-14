"""Siege masonry in the board's dimetric projection.

The four 512px cells hold a straight curtain, gate, collapsed wall and tower.
One tile measures 256 atlas pixels in plan. Ground origin (256, 352).
"""
from random import Random
from math import pi, tau, cos, sin
import bpy
from spearmen import (V, Sculpt, mat, ink, leather, amber, brass, gilt, steel,
                       silver, pearl, shadow, scene, materials, rig, WORK, OUT, PREVIEW)

rng=Random(7219)
slabs=[mat("Ashlar %d"%i,(.342*f,.295*f,.254*f)) for i,f in enumerate((1.02,.79,.864,.962,1.147,1.11))]
mortar=mat("Mortar",(.084,.061,.051))
slate=mat("Slate",(.057,.094,.16),.29)
cobalt=mat("Cobalt roof",(.019,.063,.169),.28,.44)
gold=mat("Lit interior",(2.407,.648,.065))
ochre=mat("Tapestry",(.433,.019,.023))


def brick(b,p,s,c,bevel=.011,turn=0):
    x,y,z=[n/2 for n in s]
    k=min(x*.3,y*.3,z*.36,bevel)
    def row(dz,t):
        u,v=x-t,y-t
        shape=[(-u+k,-v),(u-k,-v),(u,-v+k),(u,v-k),(u-k,v),(-u+k,v),(-u,v-k),(-u,-v+k)]
        return [V(p)+V((a*cos(turn)-d*sin(turn),a*sin(turn)+d*cos(turn),dz)) for a,d in shape]
    b.forms([row(-z,k),row(-z+k,0),row(z-k,0),row(z,k)],c)


def contact(b,x,y):
    for i,m in enumerate(shadow[:2]):
        b.slab([V((x*u,y*(1.21-i*.29)*v,.004+i*.003)) for u,v in
                [(-1,-.65),(-.87,-1),(.86,-1),(1,-.65),(1,.66),(.91,1),(-.79,1),(-1,.72)]],m)


def curtain(b,gate=False):
    if not gate:
        contact(b,1,.29)
    for j in range(6):
        gap=([.368,.368,.368,.354,.24,0][j] if gate else 0)
        for side in (-1,1):
            length=1-gap
            brick(b,(side*(gap+length*.5),0,.063+j*.127),(length,.347,.126),mortar)
            n=2 if gap else 3
            for i in range(n):
                pos=(i+.5)*length/n+gap
                brick(b,(side*pos,0,.064+j*.127),
                      (length/n-.003,.41+.016*rng.random()+.069*(j==0),.123),rng.choice(slabs))
        if j in (0,4):
            for s in (-1,1):
                brick(b,(s*(.5+.5*gap),0,.124+j*.127),(1-gap,.46,.039),slabs[2])
    if gate:
        # Door kept open, the combat model allows passage here.
        for s in (-1,1):
            for j in range(5):
                brick(b,(s*.414,-.218,.062+.124*j),(.145,.154,.12),slabs[5])
            brick(b,(s*.423,-.244,.581),(.215,.139,.05),slabs[0])
            brick(b,(s*.417,-.315,.449),(.065,.083,.19),steel)
            b.orb(V((s*.417,-.341,.541)),(.041,.038,.081),gold)
            for j in range(5):
                a=j*.314+.151
                q=V((s*.344*cos(a),-.242,.43+.321*sin(a)))
                brick(b,q,(.132,.119,.142),slabs[(j+1)%5])
            turret(b,V((.719*s,0,0)),.708)
    for i in range(10):
        x=-.901+i*.20
        brick(b,(x,0,.778),(.202,.5,.088),slabs[0])
        if gate and abs(x)>.42:
            continue
        if i%2==0:
            brick(b,(x,-.163,.891),(.211,.182,.181),slabs[5])
            brick(b,(x,-.162,.986),(.227,.203,.036),slabs[3])
    if not gate:
        for x in (-.614,.616):
            brick(b,(x,-.222,.349),(.161,.168,.685),slabs[2])
            brick(b,(x,-.296,.442),(.083,.032,.223),mortar)
            brick(b,(x,-.319,.46),(.027,.026,.147),ink)
        brick(b,(0,-.231,.49),(.252,.027,.419),ochre)
        b.slab([V((-.121,-.248,.291)),V((.121,-.248,.291)),V((0,-.248,.163))],ochre)
        b.orb(V((0,-.263,.482)),(.074,.022,.084),brass)
        b.rod(V((0,-.282,.344)),V((0,-.282,.613)),.018,.018,gilt)


def turret(b,p,s):
    def at(x,y,z):return p+s*V((x,y,z))
    for i in range(6):
        levels=[(z*s,r*s,r*s) for z,r in ((.18*i,.362),(.184*i+.023,.379),(.18*(i+1),.364))]
        b.stack(p,levels,[slabs[i],slabs[4-i%4]],12)
        for j in range(10):
            a=(j+.5*(i%2))*tau/10
            brick(b,at(.332*sin(a),-.332*cos(a),.087+i*.18),
                  (.231*s,.108*s,.173*s),rng.choice(slabs),.012*s,a)
    for j in range(6):
        a=tau*j/6
        brick(b,at(.394*sin(a),-.394*cos(a),.802),(.103*s,.075*s,.314*s),mortar,.007,a)
        brick(b,at(.431*sin(a),-.431*cos(a),.787),(.048*s,.026*s,.211*s),gold,.005,a)
        brick(b,at(.367*sin(a),-.367*cos(a),1.133),(.184*s,.173*s,.203*s),slabs[1],.011,a)
    for n,r,h in ((.156,.439,.035),(1.028,.446,.048),(1.21,.452,.045)):
        b.rod(at(0,0,n),at(0,0,n+h),r*s,r*s,slabs[5],14)
    for j in range(5):
        start=1.247+j*.118
        b.rod(at(0,0,start),at(0,0,start+.141),(.51-.096*j)*s,(.389-.096*j)*s,
              cobalt if j%2==0 else slate,16)
    for j in range(8):
        a=tau*j/8
        b.rod(at(.48*sin(a),.48*cos(a),1.259),at(0,0,1.829),.019*s,.011*s,brass,7)
    b.rod(at(0,0,1.805),at(0,0,2.156),.018*s,.011*s,brass)
    b.orb(at(0,0,2.149),(.044*s,)*3,gilt)
    b.slab([at(0,0,2.125),at(.581,0,2.051),at(0,0,1.949)],ochre)
    b.rod(at(0,0,2.125),at(.582,0,2.055),.012*s,.006*s,gilt)


def rubble(b):
    contact(b,1,.327)
    for i in range(85):
        x,y=rng.uniform(-.918,.918),rng.uniform(-.319,.319)
        z=.03+.154*(1-abs(y)*3)*rng.random()
        brick(b,(x,y,z),(rng.uniform(.132,.289),.134,rng.uniform(.071,.173)),rng.choice(slabs),.014,rng.uniform(-1,1))
    for s in (-1,1):
        for j in range(3):
            brick(b,(s*.889,0,.094+.109*j),(.234,.325,.11),slabs[j])


def bastion(b):
    contact(b,.48,.465)
    turret(b,V((0,0,0)),1)


angle=pi/6
rig.data.ortho_scale=8
rig.location=(0,-19*cos(angle),19*sin(angle))
rig.rotation_euler=(pi/2-angle,0,0)
scene.render.resolution_x=scene.render.resolution_y=1024
scene.cycles.samples=20 if PREVIEW else 96
for i,constructor in enumerate((curtain,lambda b:curtain(b,True),rubble,bastion)):
    b=Sculpt()
    constructor(b)
    mesh=bpy.data.meshes.new("Rampart")
    mesh.from_pydata(b.verts,[],b.faces)
    for item in materials:mesh.materials.append(item)
    for face,paint in zip(mesh.polygons,b.colors):face.material_index=paint
    mesh.update()
    obj=bpy.data.objects.new("Section",mesh)
    scene.collection.objects.link(obj)
    obj.location=((i%2-.5)*4,((.5-i//2)*4-.75)/sin(angle),0)
    obj.rotation_euler.z=pi/4
scene.render.filepath=str(OUT/"ramparts.png")
if not PREVIEW:bpy.ops.wm.save_as_mainfile(filepath=str(WORK/"ramparts.blend"))
bpy.ops.render.render(write_still=True)
