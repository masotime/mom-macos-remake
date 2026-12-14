"""Original watercraft, sky gondola and battlefield machinery."""
from atelier import *


def sails(b,origin,k,phase,hue,second,royal=False):
    def p(x,y,z):
        return origin+V((x,y,z))*k
    b.rod(origin,p(0,0,1.858),.057*k,.047*k,leather)
    b.rod(p(-.925,0,1.598),p(.925,0,1.598),.033*k,.041*k,bronze)
    b.pennon(p(0,0,1.834),V((0,0,1)),1.6+.46*cos(phase))
    def sample(j,n):
        s,t=j/5,n/8
        return p(.855*s*(1-.139*t),-.376*sin(pi*t)*(1-.42*s*s)-.055*(1+s)*sin(phase+t*6),
                 1.596-t*(1.22-.149*s*s)-.061*(1-s*s))
    for j in range(-5,5):
        for n in range(8):
            b.slab([sample(j,n),sample(j+1,n),sample(j+1,n+1),sample(j,n+1)],
                   brass if n==7 else hue if j%2 else second)
    if royal:
        # The sun is stitched onto both sides, following the billow of the canvas.
        for side in (-1,1):
            def emblem(j,r):
                angle=j*pi/8
                return sample(3.45*r*cos(angle),3.44+2.76*r*sin(angle))+V((0,.045*side,0))
            for i in range(16):
                a=emblem(i,.46 if i%2 else 1)
                c=emblem(i+1,1 if i%2 else .46)
                b.slab([emblem(0,0),a,c],gilt if i%2 else sun)
    for s in (-1,1):
        b.rod(sample(5*s,0),p(.39*s,.29,-.079),.014,.011,bone)
        b.rod(sample(5*s,8),p(.498*s,.24,-.172),.018,.016,umber)


def lateen(b,origin,phase):
    # The yard passes the mast on a diagonal. The leech curves with the wind.
    low=origin+V((-.408,-1.093,.618))
    high=origin+V((.329,.809,2.51))
    clew=origin+V((.575,1.29,.732))
    top=origin+V((0,0,2.16))
    b.rod(origin,top,.062,.041,leather)
    b.pennon(top,V((0,0,1)),1.247+.32*sin(phase))
    b.rod(low.lerp(high,-.068),low.lerp(high,1.076),.041,.022,bronze)
    def weave(j,n):
        t=n/12
        u=j/8
        bend=.576*sin(pi*u*.96)*sin(pi*(t+.28)*.73)*(1-t)+.073*u*(1-t)*sin(phase+5*t)
        return low.lerp(clew,u).lerp(high,t)+V((bend,-.69*bend,-.122*sin(u*pi)*(1-t)))
    for j in range(8):
        for n in range(12):
            color=brass if n==0 else dye if j==7 or n in (1,2,7,8) else pearl
            polygon=[weave(j,n),weave(j+1,n),weave(j+1,n+1)]
            if n<11:
                polygon.append(weave(j,n+1))
            b.slab(polygon,color)
    # The small fore staysail is sheeted to the other side of the mast.
    # One of the two sail faces stays legible on diagonal headings.
    bow=origin+V((0,-1.551,.734))
    reef=origin+V((-.818,-.578,.795))
    b.rod(bow,top,.017,.014,bone)
    b.rod(reef,origin+V((-.437,-.35,.248)),.017,.014,umber)
    for k in range(6):
        for j in range(6):
            def jib(j,k):
                u,t=j/6,k/6
                belly=.321*sin(pi*t)*sin(u*pi+.24)*(.942+.066*cos(phase))
                return bow.lerp(reef,u).lerp(top,t)+V((-belly,-belly,0))
            face=[jib(j,k),jib(j+1,k),jib(j+1,k+1)]
            if k<5:
                face.append(jib(j,k+1))
            b.slab(face,gilt if k==0 else pearl if k==3 else dye)
    for side in (-1,1):
        b.rod(clew,origin+V((side*.303,.99,.313)),.019,.013,bone)
        b.rod(top,origin+V((side*.335,-.826,.293)),.014,.013,umber)
        q=origin+V((side*.063,-1.74,.795))
        pipe(b,[q,q+V((side*.149,-.132,.12)),q+V((side*.177,-.061,.307))],
             [.077,.061,.008],gilt)
    b.orb(origin+V((0,-1.848,.728)),(.094,.116,.084),bronze)


def hull(b,origin,phase,flagship,air,hit):
    size=.71 if air else 1.10 if flagship else 1
    def p(x,y,z):
        return origin+size*V((x,y,z))
    def rim(w,length,z):
        return [p(w*sin(tau*j/32),length*cos(tau*j/32),
                  z+.258*abs(cos(tau*j/32))**6) for j in range(32)]
    b.forms([rim(.22,1.12,-.22),rim(.452,1.42,-.015),rim(.498,1.54,.205),
             rim(.497,1.532,.257),rim(.431,1.473,.29),rim(.422,1.461,.221)],
            [darkfur,umber,brass,gilt,leather])
    b.slab(rim(.42,1.45,.222),amber)
    for s in (-1,1):
        for j in range(8):
            y=(j-3.5)*.235
            x=s*.483*(1-.26*y*y)
            q=p(x,y,.171)
            b.orb(q,(.046,.104,.103),brass)
            b.orb(q+V((s*.034,0,0)),(.047,.086,.087),dye if not j%2 else midnight)
            if not flagship and not air:
                u=sin(phase+.12*j)
                end=q+V((s*.661,.347*u+.189,.21*cos(phase+.12*j)-.392))
                b.rod(q,end,.024,.023,bronze)
                b.band(q,end,.756,1,.054,tan)
        b.rod(p(s*.095,-1.44,.264),p(s*.039,-1.76,.759),.081,.056,brass)
    b.orb(p(0,-1.751,.771),(.117,.164,.119),gilt)
    for j in range(4):
        y=1.12-j*.06
        b.rod(p(-.331,y,.323),p(.331,y,.323),.044,.042,bone)
    if flagship:
        b.stack(p(0,1.027,.209),[(0,.322,.289),(.463,.377,.325),(.507,.399,.357),(.589,.399,.357)],
                [leather,brass,bronze],8)
        for s in (-1,1):
            for j in range(4):
                q=p(s*.347,.759+.096*j,.48)
                b.orb(q,(.036,.039,.054),sun)
            b.rod(p(s*.232,.922,.754),p(s*.232,.922,1.36),.029,.019,brass)
            b.pennon(p(s*.232,.922,1.322),V((0,0,1)),1.22)
    if not air:
        for s in (-1,1):
            q=p(s*.179,-1.32,.544)
            b.orb(q,(.076,.088,.069),ink)


def craft(name,step,hit,march,guard):
    b=Sculpt()
    air=name=="draconian-airship"
    flagship=name=="warship"
    # Start midway up the swell. Pitch trails roll by a quarter cycle.
    phase=step+pi/6 if march else hit*2.51+.27*guard
    contact(b,.581,1.21)
    origin=V((0,-.079*hit,(.73 if air else .238)+.077*sin(phase)-.074*guard))
    hull(b,origin,phase,flagship,air,hit)
    if air:
        center=origin+V((0,0,1.382))
        for j in range(16):
            def panel(j,n):
                a,z=tau*j/16,pi*(n/10-.5)
                return center+V((.798*cos(a)*cos(z),1.077*sin(a)*cos(z),.846*sin(z)))
            for i in range(10):
                paint=dye if j%4==0 else garnet if j%2 else wine
                b.slab([panel(j,i),panel(j+1,i),panel(j+1,i+1),panel(j,i+1)],
                       brass if i in (1,2,7) else paint)
                if j%2==0:
                    b.rod(panel(j,i),panel(j,i+1),.013,.015,brass)
            if j%2==0:
                b.rod(panel(j,4),origin+V((.312*cos(j*tau/16),.661*sin(j*tau/16),.224)),.016,.014,bone)
        for s in (-1,1):
            q=origin+V((.367*s,0,.193))
            b.rod(q,q+V((s*.746,.134,.187*sin(phase))),.044,.022,brass)
            b.slab([q,q+V((s*.746,.134,.187*sin(phase))),q+V((s*.127,.59,0))],dye)
        b.pennon(center+V((0,0,.823)),V((0,0,1)),1.21)
    else:
        if flagship:
            sails(b,origin+V((0,-.35,.213)),1.106,phase,dye,dye,True)
            sails(b,origin+V((0,.795,.458)),.907,phase+.51,midnight,pearl)
        elif name=="galley":
            lateen(b,origin,phase)
        else:
            sails(b,origin+V((0,.05,.187)),1.13,phase,dye,pearl)
        for s in (-1,1):
            for j in range(12):
                t=j/11
                q=origin+V((s*(.335+.423*t+.043*sin(6*t+phase)),2.49*t-1.311,-origin.z+.074))
                b.orb(q,(.047,.153,.046+.023*sin(phase+j)),pearl if j%4==0 else aqua)
    # Bank in the swell, including the rigging but excluding the contact patch.
    a=(.053*sin(phase) if march else 0)+.091*guard
    pitch=.076*cos(phase)*march-.137*hit
    for j in range(72,len(b.verts)):
        x,y,z=b.verts[j]
        b.verts[j]=V((x*cos(a)-z*sin(a),y*cos(pitch)-z*sin(pitch),z*cos(a)*cos(pitch)+x*sin(a)+y*sin(pitch)))
    return b


def wheel(b,p,phase,outer):
    axis=V((1,0,0))
    b.rod(p-axis*.11,p+axis*.11,.394,.394,leather,18)
    for s in (-1,1):
        q=p+axis*.119*s
        b.rod(p+axis*.106*s,q,.407,.407,outer,20)
        b.rod(q,q+axis*.018*s,.349,.349,dye,20)
        b.rod(q,q+axis*.096*s,.115,.095,brass)
        for i in range(8):
            a=tau*i/8+phase
            end=q+V((.034*s,.342*cos(a),.342*sin(a)))
            b.rod(q+V((.048*s,0,0)),end,.054,.039,bronze)
            b.orb(end,(.043,)*3,gilt)


def engine(name,step,hit,march,guard):
    b=Sculpt()
    contact(b,.84,1.16)
    phase=step if march else -.07*guard+.23*hit
    p=V((0,.164*hit,.523-.071*guard+.037*cos(step*2)*march))
    for s in (-1,1):
        for j in (-1,1):
            wheel(b,V((s*.582,.67*j+.157*hit,.413)),phase,brass if name=="dwarf-steamcannon" else steel)
        q=p+V((s*.367,0,0))
        b.rod(q+V((0,-1.14,0)),q+V((0,1.14,0)),.14,.14,umber,6)
        for t in (-1,1):
            a=q+V((0,.63*t,0))
            b.rod(a,a+V((-.25*s,0,0)),.156,.156,brass,6)
        for k in (-1,1):
            post=q+V((0,k*1.14,0))
            b.rod(post,post+V((0,k*.061,0)),.168,.142,dye,8)
    b.stack(p,[(-.142,.423,.882),(.203,.435,.892),(.26,.419,.842)],[bronze,brass],10)
    if name=="dwarf-steamcannon":
        q=p+V((0,.245,.644))
        b.orb(q,(.467,.456,.394),bronze)
        end=q+V((0,-1.391+.363*hit,.384-.139*hit))
        b.rod(q,end,.39,.247,amber,16)
        for a in (.24,.66,.939):
            b.band(q,end,a,a+.066,.471-.157*a,brass)
        b.rod(end,end+V((0,-.038,.008)),.202,.201,midnight)
        for s in (-1,1):
            h=p+V((s*.266,.711,.081))
            top=h+V((0,0,1.177))
            b.rod(h,top,.145,.121,steel)
            b.band(h,top,.883,1,.167,brass)
            for j in range(4):
                pt=top+V((.12*sin(phase*2+j),.116*j,.188*j+.084*sin(phase+j)))
                b.orb(pt,(.127+.026*j,.194,.141),ash if j%2 else silver)
    else:
        axle=p+V((0,-.141,.883))
        for s in (-1,1):
            q=axle+V((s*.352,0,0))
            for j in (-1,1):
                a=p+V((s*.353,.772*j,0))
                b.rod(a,q,.111,.096,tan,6)
                b.band(a,q,.79,.918,.113,brass)
        b.rod(axle+V((-.53,0,0)),axle+V((.53,0,0)),.128,.128,steel)
        # The load bobs behind the axle, out of phase with the chassis.
        # Symmetric spokes alone would alias every half revolution.
        a=hit*1.66+.41+.134*guard+.052*cos(step-.35)*march
        tip=axle+V((0,1.211*cos(a),1.211*sin(a)))
        b.rod(axle,tip,.105,.111,umber,6)
        b.orb(tip,(.281,.261,.22),bronze)
        b.orb(tip+V((0,0,.134)),(.163,.171,.178),slate)
        b.rod(axle,axle-(tip-axle)*.496,.113,.125,tan,6)
    for s in (-1,1):
        q=p+V((s*.366,.937,.168))
        b.rod(q,q+V((0,0,.759)),.029,.022,brass)
        b.pennon(q+V((0,0,.747)),V((0,0,1)),1.223+sin(phase)*.3)
    return b


def build(name,step=0,hit=0,march=False,guard=0):
    if name in ("catapult","dwarf-steamcannon"):
        return engine(name,step,hit,march,guard)
    return craft(name,step,hit,march,guard)


if __name__=="__main__":
    export(build)
