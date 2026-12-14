"""Undead formations. Eight views per pose on the shared battle camera."""
from math import sin, cos, tau, pi
from sys import argv

from formation import skull, blade, bone, wine, raven, violet, frost, bronze
from spearmen import V, Sculpt, mat, ink, leather, brass, gilt, steel, silver, pearl, dye, highlight, render
from spirits import contact

ivory = mat("Ivory", (.87,.74,.49))
mantle = mat("Penumbra", (.097,.017,.17))
shade = mat("Plum", (.196,.023,.254))
glow = mat("Witch light", (1.92,.54,2.68))
amethyst = mat("Lilac", (.75,.091,1.07))


def skeleton(step=0, hit=0, march=False, guard=0):
    b=Sculpt()
    contact(b,.472,.354)
    hips=V((0,-.136*hit,.922-.14*hit-.058*march*abs(sin(step))))
    chest=hips+V((.024*sin(step),-.103-.183*hit,.486-.044*guard))
    b.orb(hips,(.207,.151,.144),bone)
    b.stack(hips,[(-.156,.26,.191),(-.12,.25,.19),(-.013,.224,.165),(.054,.201,.183)],
            [bronze,dye,leather],18,.047)
    b.orb(hips+V((0,-.171,.024)),(.079,.044,.059),brass)
    for j in range(10):
        b.orb(hips.lerp(chest,j*.121),(.068,.066,.046),bone)
    # Ribs pin to the breastbone and follow the flex of the spine.
    for i in range(5):
        center=chest+V((0,.069,-i*.071))
        previous=None
        for j in range(15):
            angle=tau*j/14
            p=center+V(((.213+.012*sin(i)-.011*i)*cos(angle),.159*sin(angle),
                        .036*sin(angle)+.010*cos(2*angle)))
            if previous is not None:
                b.rod(previous,p,.024,.024,bone if i%2 else ivory,6)
            previous=p
    b.rod(chest+V((0,-.09,-.277)),chest+V((0,-.09,.01)),.029,.038,bone)
    head=chest+V((0,-.031,.336-.052*guard))
    skull(b,head,ivory,wine,False)
    b.orb(head+V((0,-.133,-.185)),(.122,.122,.049),bone)
    b.orb(head+V((0,-.242,-.068)),(.039,.022,.047),ink)
    b.rod(head+V((-.092,-.248,-.144)),head+V((.092,-.248,-.144)),.027,.027,ink)
    for j in range(5):
        q=head+V(((j-2)*.038,-.25+.007*abs(j-2),-.105))
        b.rod(q,q+V((0,0,-.067)),.013,.012,ivory,5)
    for s in (-1,1):
        hip=hips+V((s*.123,0,-.034))
        ankle=V((s*.182,s*(.315*cos(step) if march else .134+hit*.165),.105+.154*march*max(0,s*sin(step))))
        knee=(hip+ankle)/2+V((.031*s,-.129-.15*hit,.033))
        shoulder=chest+V((s*.254,0,.046-.041*s*hit))
        b.rod(chest,shoulder,.045,.044,bone)
        b.orb(shoulder,(.094,.086,.082),bone)
        hand=chest+V((s*.355,-.349-(hit if s<0 else guard)*.472,-.254+.205*guard+.178*hit+.034*sin(step)))
        elbow=(shoulder+hand)/2+V((.098*s,.101,-.156))
        for a,c in ((hip,knee),(knee,ankle),(shoulder,elbow),(elbow,hand)):
            b.orb(c,(.073,.062,.061),ivory)
            b.rod(a,c,.042,.034,bone,8)
            b.band(a,c,.77,.886,.048,ivory)
        b.rod(knee+V((s*.051,0,0)),ankle+V((s*.047,0,0)),.023,.02,bone)
        b.band(elbow,hand,.44,.916,.066,leather)
        b.orb(ankle+V((0,-.056,-.058)),(.083,.144,.051),bone)
        if s<0:
            blade(b,hand,hit,step,march)
        else:
            b.shield(hand+V((.057,-.074,.012)),.61-.39*guard)
    return b


def shadow(step=0, hit=0, march=False, guard=0):
    b=Sculpt()
    contact(b,.552,.394)
    drift=sin(step)
    chest=V((.044*cos(step),-.176*hit,1.507+.079*drift-.164*guard-.115*hit))
    # Twisting interleaved sheets. Each hem ends at a different height
    # while the upper sections stay attached to the moving collar.
    for j in range(10):
        base=tau*j/10
        prev=None
        for i in range(10):
            u=i/9
            t=base+u*1.85+.274*sin(step+2*u)
            width=.374*(1-.992*u*u)
            r=.32-.192*sin(pi*u)+.11*u+.059*sin(2*step+2*base+6*u)
            center=chest+V((u*.161*cos(step+4*u),u*(.446+.179*march),
                            -u*(1.209+.214*sin(3*base+step+1.72*u))+.043))
            points=[center+V((r*cos(t+d*width),r*sin(t+d*width),.02*abs(d))) for d in (-1,0,1)]
            if prev is not None:
                for k in range(2):
                    b.slab([prev[k],prev[k+1],points[k+1],points[k]],
                           (raven,mantle,shade)[(j+k)%3])
                if j%2==0:
                    b.rod(prev[0],points[0],.024-.019*u,.023-.021*u,violet)
            prev=points
    head=chest+V((0,-.075-.083*hit,.219))
    b.orb(chest,(.297,.242,.253),mantle)
    b.orb(head,(.221,.228,.243),raven)
    b.stack(chest,[(-.13,.263,.223),(-.082,.357,.23),(.102,.384,.226)],[brass,dye],14,.084)
    b.orb(chest+V((0,-.233,-.045)),(.071,.061,.076),glow)
    for s in (-1,1):
        root=head+V((.119*s,.026,.121))
        for j in range(1,7):
            t=j/6
            end=head+V((s*(.119+.293*sin(2.17*t)),.088+.164*t,.121+.42*t*t))
            b.rod(root,end,.127-.12*(t-1/6),.125-.123*t,shade if j<5 else violet)
            root=end
        b.rod(head+V((.023*s,-.224,-.009)),head+V((.139*s,-.178,.042)),.034,.014,glow)
        elbow=chest+V((s*.511,-.062-.17*hit,-.245+.087*drift))
        hand=chest+V((s*(.57-.145*hit),-.317-.5*hit,-.124+.177*hit+.134*guard+.064*s*drift))
        b.rod(chest+V((s*.234,0,0)),elbow,.187,.108,mantle)
        b.rod(elbow,hand,.155,.082,shade)
        b.band(elbow,hand,.34,.54,.148,dye)
        b.orb(hand,(.114,.133,.104),violet)
        for j in range(-1,2):
            start=hand+V((.061*j,-.094,.033))
            b.rod(start,start+V((.054*j,-.142,.176-.08*hit)),.039,.004,amethyst)
        radius=.056+.109*hit+.026*drift
        b.orb(hand+V((0,-.139,.12)),(radius,)*3,glow)
    return b


if __name__ == "__main__":
    render(argv[1], {"skeleton":skeleton, "shadow":shadow}[argv[1]])
