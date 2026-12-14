"""Render a company formation, e.g. formation.py knight --preview.

Use a separate invocation per outfit. All facings share one articulated
mesh. The atlas contract and orthographic camera live in spearmen.py.
"""
from functools import partial
from math import sin, cos, tau, pi, sqrt
from sys import argv

from spearmen import (
    V, Sculpt, mat, ink, leather, amber, brass, gilt, steel, silver, pearl,
    midnight, dye, highlight, shadow, render, pose
)

bronze = mat("Old bronze", (.38,.18,.045), .42)
beard = mat("Wild beard", (.54,.12,.018))
skin = mat("Skin", (.67,.32,.165))
copper = mat("Bronze complexion", (.391,.136,.059))
moss = mat("Olive", (.32,.28,.058))
bone = mat("Aged ivory", (.73,.62,.38))
jade = mat("Blue scales", (.04,.25,.26), .25)
raven = mat("Crow", (.027,.018,.052))
violet = mat("Amethyst", (.18,.036,.39))
frost = mat("Ghost light", (.10,.75,1.45))
wine = mat("Wine", (.39,.012,.027))
tan = mat("Sunlit hair", (.87,.47,.083))


def horn(body, start, sign, scale=1):
    outer=start+V((sign*.195,0,.08))*scale
    top=outer+V((sign*.075,-.065,.256))*scale
    body.rod(start,outer,.089*scale,.057*scale,brass)
    body.rod(outer,top,.057*scale,.002,bone)


def skull(body, head, flesh, eye, jaw=True):
    body.orb(head,(.208,.202,.223),flesh)
    body.orb(head+V((0,-.102,-.127)),(.15,.165,.089),flesh)
    for s in (-1,1):
        body.orb(head+V((.082*s,-.16,.015)),(.083,.052,.057),ink)
        body.orb(head+V((.074*s,-.21,.008)),(.045,.019,.022),eye)
        if jaw:
            body.rod(head+V((.11*s,-.21,-.15)),head+V((.127*s,-.25,-.022)),.038,.003,pearl)


def blade(body, hand, hit, step, march, magic=False):
    angle=.20+hit*1.42+.12*cos(step)*march
    spine=V((-.25,-sin(angle),cos(angle))).normalized()
    edge=V((1,0,0)).cross(spine).normalized()
    side=(edge.cross(spine)+edge*.4).normalized()
    tip=hand+spine*1.19
    mid=hand+spine*.21
    body.rod(hand-spine*.24,mid,.047,.051,ink)
    body.orb(hand-spine*.23,(.064,)*3,brass)
    body.rod(mid-side*.219,mid+side*.219,.046,.047,gilt)
    for sign in (-1,1):
        for s in (-1,1):
            body.slab([mid,mid+side*.099*sign,tip-spine*.26+side*.077*sign,
                       tip,mid+spine*.22+edge*.045*s],
                      (frost if magic else pearl) if s==sign else silver)


class Outfit:
    def __init__(self, style):
        self.style=style

    def head(self,b,p,sway):
        role=self.style
        if role=="paladin":
            b.stack(p,[(-.20,.155,.179),(-.09,.235,.218),(.011,.234,.231),(.04,.235,.231),
                       (.07,.239,.232),(.207,.186,.196),(.291,.051,.051)],
                    [silver,pearl,ink,gilt,silver,pearl],16)
            b.rod(p+V((0,-.242,-.175)),p+V((0,-.243,.113)),.018,.03,gilt)
            for sign in (-1,1):
                for j in range(5):
                    q=p+V((.209*sign,.044*j-.066,-.08+.041*j))
                    b.rod(q,q+V((sign*(.225-j*.021),.115,.086+.073*j)),.056,.004,gilt)
                b.orb(p+V((sign*.235,-.021,.052)),(.052,.079,.082),brass)
        elif role in ("shuri","amazon"):
            hair=raven if role=="shuri" else beard
            b.orb(p+V((0,.053,.028)),(.235,.222,.257),hair)
            b.orb(p+V((0,-.072,-.046)),(.159,.15,.195),skin)
            for side in (-1,1):
                b.orb(p+V((.059*side,-.205,-.022)),(.027,.017,.017),ink)
                b.orb(p+V((.159*side,-.105,-.071)),(.036,.035,.046),gilt)
                for n in range(4):
                    q=p+V((side*(.173+.018*n),.023+n*.043,.081-.038*n))
                    end=q+V((side*.063,.281+sway+.069*n,-.543+.108*n))
                    mid=.5*(q+end)+V((side*.052,0,.122))
                    b.rod(q,mid,.093,.086,hair)
                    b.rod(mid,end,.086,.004,hair)
            b.stack(p,[(.045,.209,.222),(.076,.232,.232),(.106,.22,.214)],[gilt,brass])
            b.orb(p+V((0,-.222,.082)),(.045,.029,.061),frost if role=="shuri" else wine)
            if role=="shuri":
                for n in range(3):
                    b.rod(p+V((.189,0,.075)),p+V((.186,.292+.092*n,.42-.112*n+sway)),.067,.007,pearl)
            else:
                for n in range(3):
                    b.rod(p+V((0,-.013,.156)),p+V((.055*n-.062,.17,.36-.074*abs(n-1))),.088,.006,gilt)
        elif role=="brax":
            b.orb(p,(.249,.253,.226),skin)
            b.stack(p,[(.039,.263,.256),(.085,.273,.258),(.161,.233,.228),(.244,.149,.148),(.27,.028,.027)],
                    [brass,steel,silver,steel],16)
            b.orb(p+V((0,-.249,.078)),(.067,.03,.067),jade)
            b.orb(p+V((0,-.249,-.05)),(.074,.064,.064),skin)
            b.orb(p+V((0,0,-.206)),(.305,.259,.142),wine)
            for k in range(-3,4):
                q=p+V((k*.057,-.175+abs(k)*.021,-.093))
                b.rod(q,q+V((k*.023,-.18+.031*abs(k),-.544+.080*abs(k))),.10,.014,pearl)
            for sign in (-1,1):
                b.rod(p+V((0,-.266,-.116)),p+V((sign*.308,-.239,-.049)),.092,.02,pearl)
                b.orb(p+V((sign*.089,-.227,.007)),(.03,.015,.021),ink)
        elif role in ("halberd","courser","elven"):
            b.stack(p,[(-.197,.158,.156),(-.085,.21,.215),(.012,.206,.218),(.054,.23,.229),(.104,.218,.198),(.272,.123,.095,.057),(.405,.023,.015,.13)],
                    [steel,ink,brass,silver,silver,gilt],16)
            for sign in (-1,1):
                for j in range(4):
                    q=p+V((sign*.187,.055*j-.069,-.085+.02*j))
                    b.rod(q,q+V((sign*(.17-j*.026),.136,.145+.096*j)),.06,.002,gilt)
                b.rod(p+V((sign*.15,.06,-.025)),p+V((sign*.235,.268,-.36+sway)),.098,.03,tan)
            b.rod(p+V((0,-.223,-.087)),p+V((0,-.197,.133)),.03,.019,silver)
        elif role in ("blade","hammer","rider"):
            b.helmet(p,sway)
            if role=="blade":
                b.stack(p,[(-.18,.163,.193,-.025),(-.105,.202,.228,-.052),(-.056,.20,.229,-.055)], [steel,silver],12)
            if role=="hammer":
                for sign in (-1,1):
                    horn(b,p+V((.18*sign,0,.12)),sign)
                    b.rod(p+V((.075*sign,-.153,-.103)),p+V((.051*sign,-.307,-.47)),.127,.034,beard)
                    b.orb(p+V((.062*sign,-.274,-.354)),(.068,.058,.044),gilt)
        elif role in ("raider","lizard","crest"):
            skull(b,p,moss if role=="raider" else jade,gilt)
            for sign in (-1,1):
                b.rod(p+V((.19*sign,0,0)),p+V((.385*sign,.085,.15)),.084,.001,moss if role=="raider" else amber)
            if role in ("lizard","crest"):
                b.orb(p+V((0,-.23,-.065)),(.175,.24,.086),jade)
                for j in range(5):
                    q=p+V((0,.11*j-.055,.182-.023*j*j))
                    b.rod(q,q+V((0,.16,.31)),.088,.003,gilt if role=="crest" else beard)
            else:
                b.stack(p,[(.07,.225,.209),(.119,.234,.214),(.19,.188,.171),(.248,.092,.083)],[brass,steel,bronze])
                b.rod(p+V((0,0,.19)),p+V((0,.29,.494+sway)),.094,.008,raven)
        elif role in ("ranger","mage","priest"):
            b.orb(p+V((0,.08,0)),(.225,.205,.251),tan if role=="ranger" else pearl)
            b.orb(p+V((0,-.075,-.025)),(.158,.146,.192),skin)
            b.stack(p,[(.06,.218,.21),(.109,.233,.225),(.21,.197,.199,.046),
                       (.32,.116,.145,.119),(.51 if role=="mage" else .35,.015,.038,.29)],
                    [brass,dye,dye,highlight])
            for s in (-1,1):
                b.rod(p+V((.17*s,.07,.043)),p+V((s*.112,.243,-.314+sway)),.085,.03,tan if role=="ranger" else pearl)
            if role=="ranger":
                b.rod(p+V((.13,.08,.14)),p+V((.20,.33,.46+sway)),.042,.009,pearl)
            else:
                b.rod(p+V((0,-.127,-.065)),p+V((0,-.286,-.49)),.14,.013,pearl)
        elif role=="knight":
            b.stack(p,[(-.21,.174,.163),(-.085,.229,.227),(.021,.244,.24),(.073,.224,.221),(.233,.176,.16),(.346,.015,.015)],
                    [steel,raven,ink,steel,raven],12)
            for sign in (-1,1):
                horn(b,p+V((sign*.165,0,.133)),sign,1.19)
                b.rod(p+V((0,-.244,-.032)),p+V((sign*.137,-.191,.019)),.022,.012,frost)
            b.rod(p+V((0,-.237,-.176)),p+V((0,-.243,.064)),.027,.023,silver)

    def grip(self,chest,s,original,hit):
        if self.style not in ("shuri","ranger"):
            return original
        # Bow hand extends while the draw hand comes up beside the jaw.
        reach=V((.255,-.692,.114)) if s>0 else V((-.137,-.246,.171))
        return original.lerp(chest+reach,min(1,hit*1.41))

    def hand(self,b,s,h,hit,guard,step,march):
        role="halberd" if self.style=="crest" else self.style
        if role=="amazon" and s<0:
            up=V((-.133,-sin(.22+1.195*hit),cos(.22+1.195*hit))).normalized()
            tip=h+1.19*up
            b.rod(h-.71*up,tip,.037,.031,leather)
            b.rod(tip-.19*up,tip,.057,.045,gilt)
            b.rod(tip,tip+.289*up,.081,.004,pearl)
            b.pennon(tip-.188*up,up,1)
            return
        if role in ("shuri","ranger"):
            if s<0:
                self.draw_hand=h
                return
            draw=1-abs(.66-hit)/.66
            end=h+V((-.091,.194,.037))
            # The string snaps back into line for the release frame.
            nock=end.lerp(self.draw_hand,max(0,min(draw*1.23,(1-hit)*3)))
            points=[h+V((.24*sin(j*.43),(.23+.083*draw)*(j/5)**2,.175*j)) for j in range(-5,6)]
            for a,c in zip(points,points[1:]):
                b.rod(a,c,.037,.032,amber)
            for tip in (points[0],points[-1]):
                b.rod(tip,nock,.011,.011,pearl)
            if hit < 1:
                # Topology must match the release key even with no visible shaft.
                scale=min(1,hit*2.1)
            else:
                scale=0
            delta=(h+V((0,0,.035))-nock).normalized()
            b.rod(nock,nock+delta*max(.01,scale),.018*scale,.015*scale,bone)
            return
        if s==1:
            if role not in ("hammer","mage","priest","brax","halberd"):
                b.shield(h+V((.033,-.118,-.037)),.41-.195*guard)
            return
        if role=="halberd":
            up=V((-.107,-sin(.214+1.31*hit),cos(.214+1.31*hit))).normalized()
            q=h+up*1.246
            b.rod(h-up*1.085,q,.045,.037,leather)
            b.rod(q-up*.154,q+up*.391,.079,.002,silver)
            normal=up.cross(V((.76,.093,.091))).normalized()
            for side in (-1,1):
                mid=q+normal*.216*side
                b.slab([q-up*.129,mid-up*.218,mid+normal*.062*side,mid+up*.144,q+up*.097],silver)
                b.rod(mid-up*.218,mid+normal*.062*side,.008,.023,pearl)
            b.pennon(q-up*.137,up,1)
            b.orb(q,(.09,)*3,gilt)
            return
        if role=="brax":
            role="hammer"
        if role in ("hammer","lizard","mage","priest"):
            up=V((-.162,-sin(1.36*hit+.10),cos(1.36*hit+.10))).normalized()
            q=h+up*(.765 if role=="hammer" else 1.29)
            b.rod(h-up*.76,q,.049,.042,leather)
            if role=="hammer":
                across=up.cross(V((1,0,0))).normalized()
                b.rod(q-across*.26,q+across*.26,.178,.178,silver,6)
                b.rod(q-across*.131,q+across*.131,.184,.184,brass,6)
                b.orb(q,(.21,.164,.164),bronze)
            elif role=="lizard":
                for j in (-1,0,1):
                    a=q+V((j*.128,0,0))
                    b.rod(q-up*.12,a,.033,.025,brass)
                    b.rod(a,a+up*(.36-.071*abs(j)),.052,.003,silver)
            else:
                b.orb(q,(.137,.13,.16),frost if role=="mage" else gilt)
                for j in (-1,1):
                    b.rod(q-up*.23,q+V((j*.19,0,.19)),.051,.007,brass)
        else:
            blade(b,h,hit,step,march,role=="knight")

    def finish(self,b,chest,step,hit,march):
        if self.style in ("lizard","crest"):
            root=chest+V((0,.1,-.48))
            for j in range(1,7):
                end=chest+V((.25*sin(step+j*.62),.1+.197*j,-.48-.729*sin(j*.28)))
                b.rod(root,end,.206-j*.029,.179-j*.029,jade)
                root=end
        if self.style in ("ranger","shuri"):
            b.rod(chest+V((-.19,.25,-.53)),chest+V((.29,.27,.24)),.104,.116,leather)
            for j in range(4):
                b.rod(chest+V((.23,.27,.17)),chest+V((.29+.063*j,.27,.47+.044*sin(j))),.016,.014,pearl)
        if self.style=="brax":
            b.verts=[V((x*1.28,y*1.19,z*.862)) for x,y,z in b.verts]
        if self.style=="hammer":
            b.verts=[V((x*1.23,y*1.18,z*.79)) for x,y,z in b.verts]
        if self.style in ("mage","priest"):
            b.stack(chest,[(-1.29,.406,.362),(-1.21,.404,.37),(-.455,.262,.212)],
                    [brass,pearl if self.style=="priest" else violet],24,.06)
        mapping={
            "ranger":{steel:leather,silver:bronze},
            "shuri":{steel:leather,silver:amber,brass:bone,skin:copper},
            "amazon":{steel:bronze,silver:brass,brass:gilt},
            "paladin":{steel:silver,brass:gilt},
            "raider":{silver:bronze,pearl:bone},
            "crest":{steel:bronze,skin:jade},
            "hammer":{silver:amber,steel:bronze},
            "knight":{brass:steel,gilt:silver,silver:raven,steel:midnight,leather:ink},
        }.get(self.style,{})
        b.colors=[mapping.get(c,c) for c in b.colors]


def ghoul(step=0,hit=0,march=False,guard=0):
    b=Sculpt()
    for i,m in enumerate(shadow):
        r=.48-i*.11
        b.slab([(r*cos(j*tau/24),r*.76*sin(j*tau/24),.002+i*.003) for j in range(24)],m)
    hip=V((0,.08,.82-.105*guard-.07*abs(cos(step))*march))
    chest=hip+V((0,-.257-.182*hit,.52-.183*hit))
    b.rod(hip,chest,.159,.308,moss)
    b.orb(chest,(.377,.242,.237),moss)
    b.stack(hip,[(-.326,.281,.25),(-.052,.269,.18),(.071,.234,.18)],[leather,dye],12,.19)
    b.orb(chest+V((0,-.031,.078)),(.394,.256,.181),leather)
    head=chest+V((0,-.27,.045))
    skull(b,head,bone,frost,False)
    b.orb(head+V((0,.098,.083)),(.229,.18,.174),raven)
    for j in range(7):
        q=head+V(((j-3)*.06,.025,.159))
        b.rod(q,q+V((.1*sin(j),.38,-.226+.061*cos(j+step))),.058,.007,raven)
    for s in (-1,1):
        foot=V((.191*s,-s*(.31*cos(step) if march else .164),.081+max(0,-s*sin(step))*.15*march))
        knee=(hip+foot)*.5+V((s*.167,-.251,0))
        b.rod(hip+V((.124*s,0,0)),knee,.129,.095,moss)
        b.rod(foot,knee,.073,.103,bone)
        b.orb(foot+V((0,-.075,0)),(.098,.194,.066),moss)
        shoulder=chest+V((s*.336,0,.031))
        elbow=shoulder+V((s*.124,.075-.32*hit,-.388+.124*hit))
        hand=elbow+V((s*.067,-.398-.17*hit+.15*s*cos(step)*march,-.242+.377*hit+.154*guard))
        b.rod(shoulder,elbow,.136,.076,moss)
        b.rod(elbow,hand,.095,.063,bone)
        b.band(elbow,hand,.53,.82,.097,dye)
        b.orb(hand,(.113,.095,.095),moss)
        for j in (-1,0,1):
            b.rod(hand+V((j*.052,-.05,0)),hand+V((j*.104,-.213,-.109)),.031,.008,pearl)
    return b


def rider(style,step=0,hit=0,march=False,guard=0,*,costume=None,centaur=False):
    b=Sculpt()
    dark=style=="knight"
    # Only the spectral cavalry levitates. Other riders borrow this horse's
    # coat and mane through a custom costume.
    spectral=dark and costume is None
    coat={"knight":raven,"courser":pearl,"brax":bronze,"paladin":pearl,"shuri":tan,"amazon":rust}.get(style,leather)
    mane={"knight":violet,"courser":silver,"brax":ink,"paladin":silver,"shuri":raven,"amazon":beard}.get(style,tan)
    for i,m in enumerate(shadow):
        r=.567-i*.119
        b.slab([(r*cos(j*tau/24),r*2.05*sin(j*tau/24),.003+i*.003) for j in range(24)],m)
    base=V((0,.08,1.175-.06*abs(cos(step))*march+.082*hit))
    b.orb(base,(.386,.874,.414),coat)
    b.orb(base+V((0,.56,-.016)),(.378,.375,.405),coat)
    b.orb(base+V((0,-.54,.04)),(.373,.396,.443),coat)
    b.stack(base,[(-.319,.419,.40),(-.265,.425,.405),(.198,.418,.377),(.291,.34,.315)],[brass,dye,leather])
    for s in (-1,1):
        for j in (-1,1):
            top=base+V((s*.19,.57*j,-.112))
            f=s*j
            ankle=V((s*.203,.58*j+f*(.42*cos(step) if march else .095)+.035,.138+max(0,-sin(step)*f)*.277*march))
            if spectral:
                ankle.y+=.126+.077*sin(step+s)
                ankle.z+=.127+.099*cos(step+s) if j<0 else .114
            joint=(top+ankle)*.5+V((s*.037,j*.196,.025))
            b.rod(top,joint,.161,.083,coat)
            b.rod(ankle,joint,.062,.089,coat)
            b.band(ankle,joint,.18,.31,.081,silver)
            b.orb(ankle+V((0,-.035,-.047)),(.097,.133,.091),ink)
            if spectral:
                q=ankle+V((0,-.022,-.107))
                b.orb(q,(.104,.134,.046),frost)
                for i in range(3):
                    trail=V((.038*(i-1),.294+i*.093,.063+.078*sin(i+step+f)))
                    b.rod(q,q+trail,.072,.004,frost if i==1 else violet)
    neck_start=len(b.faces)
    neck=base+V((0,-.998+.105*hit,.63+.083*hit))
    b.rod(base+V((0,-.491,.114)),neck,.343,.184,coat)
    nose=neck+V((0,-.414,-.338))
    b.rod(neck,nose,.212,.128,coat)
    b.band(neck,nose,.601,.712,.175,silver)
    b.band(neck,nose,.12,.235,.217,dye)
    for s in (-1,1):
        b.rod(neck+V((s*.131,0,.078)),neck+V((s*.162,.032,.344)),.073,.004,coat)
        b.orb(neck+V((s*.186,-.104,-.05)),(.044,.049,.041),frost if dark else pearl)
        b.rod(neck+V((s*.182,-.187,-.167)),base+V((s*.277,-.227,.579)),.016,.013,bronze)
    for j in range(9):
        pos=neck+V((0,.05*j,-.046*j))
        b.rod(pos,pos+V((.038*cos(j+step),.244,.145+.041*sin(j+step))),.105,.002,mane)
        q=base+V(((j-4)*.031,.802,.115))
        b.rod(q,q+V((.093*sin(j*.5+step),.54+.125*hit,-.782+.166*sin(j+step))),.083,.016,mane)
    if style=="paladin":
        # Raised sunbursts on the barding.
        for s in (-1,1):
            for y in (-.47,.49):
                center=base+V((s*.359,y,.021))
                b.orb(center,(.041,.131,.131),brass)
                for i in range(8):
                    a=tau*i/8
                    b.rod(center,center+V((0,.185*cos(a),.212*sin(a))),.062,.008,gilt)
                b.orb(center+V((s*.028,0,0)),(.036,.078,.078),dye)
    if centaur:
        del b.faces[neck_start:]
        del b.colors[neck_start:]
        for j in range(7):
            q=base+V(((j-3)*.036,.813,.073))
            b.rod(q,q+V((.13*sin(step+j*.3),.49,-.75+.18*cos(step+j*.3))),.077,.01,mane)
    man=pose(step,hit,march,guard,costume or Outfit(style))
    start=len(b.verts)
    rest=pose(costume=costume) if centaur else None
    for x,y,z in man.verts:
        # Bend the rider's knees outside the horse and sink into the saddle.
        if centaur:
            b.verts.append((x,y-.51,z+base.z-.628))
            continue
        leg=max(0,min(1,(1.02-z)*2))
        x+=leg*(.302 if x>0 else -.302)
        b.verts.append((x*.90,y*.86-.112*leg,z*.895+base.z-.647+leg*.164))
    for face,c in zip(man.faces,man.colors):
        if centaur and max(rest.verts[i][2] for i in face)<.94:
            continue
        if c not in shadow:
            b.faces.append(tuple(i+start for i in face))
            b.colors.append(c)
    if spectral:
        floor={i for face,c in zip(b.faces,b.colors) if c in shadow for i in face}
        lift=.276+.082*sin(step)-.096*guard
        b.verts=[(x,y,z if i in floor else z+lift) for i,(x,y,z) in enumerate(b.verts)]
    if style=="brax":
        b.verts=[(x*1.021,y*.836,z*.937) for x,y,z in b.verts]
    return b


fur=mat("Chestnut",(.172,.057,.021))
rust=mat("Grizzly",(.291,.113,.048))
darkfur=mat("Winter coat",(.079,.029,.012))


def bear(step=0,hit=0,march=False,guard=0):
    b=Sculpt()
    for i,m in enumerate(shadow):
        r=.619-i*.119
        b.slab([(r*cos(j*tau/24),r*1.96*sin(j*tau/24),.003+i*.003) for j in range(24)],m)
    hip=V((.062*sin(step)*march,.55,.786-.075*guard+.049*cos(step*2)*march))
    withers=V((-.043*sin(step)*march,-.384-.071*hit,1.02+.129*hit-.174*guard+.064*sin(step*2)*march))
    b.rod(hip,withers,.452,.542,fur,16)
    b.orb(hip,(.49,.522,.423),fur)
    b.orb(withers,(.564,.535,.631),rust)
    b.orb(hip+V((0,.437,.068)),(.146,.157,.116),fur)
    b.band(hip,withers,.713,.93,.562,dye)
    b.band(hip,withers,.705,.744,.571,brass)
    b.band(hip,withers,.913,.943,.571,brass)
    for side in (-1,1):
        for front,joint in ((1,withers),(-1,hip)):
            phase=step+pi*(side==1)+.37*(front==1)
            swipe=hit if side==-1 and front==1 else 0
            sh=joint+V((side*.31,0,-.031))
            paw=V((side*(.371+.192*swipe),-.535*front+.29*cos(phase)*march-.859*swipe+.105*side,
                   .131+.17*max(0,sin(phase))*march+.594*swipe))
            elbow=(sh+paw)*.5+V((.092*side,.168*front-.094*swipe,-.027))
            b.orb(sh,(.317,.299,.374),rust if front==1 else fur)
            b.rod(sh,elbow,.294,.176,fur)
            b.rod(elbow,paw,.19,.129,darkfur)
            b.orb(paw+V((0,-.066,0)),(.198,.241,.129),darkfur)
            if front==1:
                b.band(elbow,paw,.48,.64,.19,brass)
                b.orb(sh+V((.245*side,.01,.138)),(.092,.205,.176),brass)
                b.orb(sh+V((.302*side,.01,.137)),(.055,.13,.118),dye)
            for j in range(-2,3):
                q=paw+V((.065*j,-.234,.017))
                b.rod(q,q+V((j*.005,-.109,-.052)),.027,.002,bone)
    head=withers+V((.032*sin(step)*march,-.532-.123*hit,.09+.137*hit+.034*cos(step)*march))
    b.orb(head,(.391,.359,.36),fur)
    b.orb(head+V((0,-.236,-.065)),(.222,.293,.149),rust)
    b.orb(head+V((0,-.493,-.032)),(.124,.08,.076),ink)
    b.orb(head+V((0,-.295,-.181-.048*hit)),(.177,.182,.064+.064*hit),ink)
    b.orb(head+V((0,-.27,-.22-.109*hit)),(.169,.196,.078),rust)
    for sign in (-1,1):
        b.orb(head+V((.265*sign,.009,.273)),(.105,.095,.121),darkfur)
        b.orb(head+V((.265*sign,-.063,.274)),(.067,.036,.071),rust)
        b.orb(head+V((.17*sign,-.292,.07)),(.063,.041,.039),ink)
        b.orb(head+V((.164*sign,-.324,.073)),(.026,.021,.018),gilt)
        q=head+V((.129*sign,-.385,-.117))
        b.rod(q,q+V((0,-.045,-.113)),.034,.002,pearl)
        for j in range(7):
            q=head+V((sign*(.264+.049*cos(j*.86)),.102*j-.145,.066+.156*sin(j)))
            b.rod(q,q+V((.101*sign,.196,-.209)),.105,.015,rust if j%2 else fur)
    return b


if __name__ == "__main__":
    role=argv[1]
    if role in ("knight","rider","courser","brax","paladin","shuri","amazon"):
        build=partial(rider,role)
    elif role=="bear":
        build=bear
    elif role=="ghoul":
        build=ghoul
    else:
        assert role in ("crest","halberd","elven","blade","hammer","ranger","raider","lizard","mage","priest")
        build=partial(pose,costume=Outfit(role))
    render(role,build,fit=role=="knight")
