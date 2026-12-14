"""Race-specific anatomy, field dress and animation for recruitable troops."""
from atelier import *

# complexion, hair, metal, trim, relative breadth and relative height
CLOTH = {
    "barbarian":(skin,beard,slate,bronze,1.13,1.06),
    "beastmen":(rust,tan,bronze,silver,1.17,1.045),
    "darkelf":(lilac,silver,midnight,violet,.95,1.024),
    "draconian":(wine,garnet,bronze,brass,1.07,1.0),
    "dwarf":(skin,beard,slate,amber,1.25,.795),
    "gnoll":(fur,darkfur,leather,bronze,1.056,.947),
    "halfling":(cream,umber,leather,bronze,.922,.747),
    "highelf":(cream,tan,silver,gilt,.967,1.033),
    "highmen":(skin,umber,steel,silver,1,1),
    "klackon":(amber,midnight,midnight,amber,1.054,.981),
    "lizardmen":(jade,beard,bronze,brass,1.07,1.04),
    "nomad":(copper,ink,leather,bronze,.99,1.015),
    "orc":(moss,raven,slate,bronze,1.115,1.018),
    "troll":(olive,ash,slate,leather,1.33,1.211),
}


def uniform(job):
    return {
        "bowmen":"ranger","longbowmen":"ranger","horsebowmen":"ranger","rangers":"ranger",
        "centaurs":"ranger","pegasai":"ranger",
        "shaman":"priest","shamans":"priest","priests":"priest","warlocks":"mage",
        "magicians":"mage","nightmares":"mage","halberdiers":"halberd",
        "engineers":"hammer","settlers":"pack","spearmen":"spear","pikemen":"pike",
        "javelineers":"javelin","slingers":"sling","nightblades":"dagger",
        "berserkers":"twin","wartrolls":"axe","minotaurs":"axe","elvenlord":"paladin",
    }.get(job,"blade")


class Company(Outfit):
    def __init__(self,kind,job):
        super().__init__(uniform(job))
        self.kind,self.job=kind,job
        self.skin,self.hair,self.mail,self.edge,self.w,self.h=CLOTH[kind]
        if job=="minotaurs":
            self.w,self.h=1.37,1.23
        if kind=="klackon":
            self.skin={"swordsmen":tan,"halberdiers":azure,"engineers":garnet,"settlers":bronze}.get(job,brass)
        if kind=="draconian":
            self.skin={"spearmen":bronze,"halberdiers":violet,"bowmen":rust,
                       "magicians":azure,"settlers":tan}.get(job,garnet)
        if kind=="beastmen":
            self.skin={"halberdiers":bone,"swordsmen":darkfur,"magicians":raven,
                       "engineers":fur,"priests":pearl,"minotaurs":fur}.get(job,rust)

    def head(self,b,p,sway):
        kind,job,style,f,h=self.kind,self.job,self.style,self.skin,self.hair
        if kind in ("gnoll","beastmen"):
            bovine=job in ("swordsmen","minotaurs","centaurs")
            b.orb(p,(.255,.256,.241),f)
            b.orb(p+V((0,-.244,-.061)),(.172,.22,.121),f if bovine else tan)
            b.orb(p+V((0,-.42,-.042)),(.114,.065,.073),ink)
            b.orb(p+V((0,-.23,-.133)),(.154,.19,.074),bone)
            for s in (-1,1):
                q=p+V((s*.136,-.197,.048))
                b.orb(q,(.056,.04,.039),ink)
                b.orb(q+V((0,-.029,.002)),(.022,.019,.019),gilt)
                b.rod(p+V((s*.171,0,.104)),p+V((s*.39,.066,.30)),.105,.005,f)
                if kind=="beastmen":
                    if job in ("halberdiers","magicians","priests","settlers"):
                        pts=[p+V((s*(.19+.018*k),.18*cos(k*.51),.133+.21*sin(k*.51))) for k in range(12)]
                        pipe(b,pts,[.131-.0115*k for k in range(12)],bone,12)
                    elif style=="ranger":
                        for j in range(3):
                            base=p+V((s*(.19+.064*j),.019*j,.099+.133*j))
                            b.rod(base,base+V((.134*s,.013,.153)),.066,.039,bone)
                            b.rod(base,base+V((-.023*s,-.063,.215)),.046,.003,bone)
                    else:
                        horn(b,p+V((s*.161,0,.083)),s,1.55 if bovine else 1.19)
                else:
                    b.orb(p+V((s*.213,.012,.209)),(.104,.071,.131),fur)
                    for j in range(4):
                        q=p+V((s*.205,.076*j-.11,.046))
                        b.rod(q,q+V((s*.142,.111,-.233-.034*j)),.101,.006,rust)
            if kind=="gnoll":
                for j in range(7):
                    q=p+V((.063*sin(j),.067*j-.078,.18-.021*j*j))
                    b.rod(q,q+V((0,.161,.212+.061*sin(j+sway))),.091,.006,darkfur)
            else:
                b.rod(p+V((0,-.254,-.153)),p+V((0,-.316,-.406)),.112,.009,ink if bovine else tan)
        elif kind=="klackon":
            b.orb(p,(.28,.269,.26),f)
            for s in (-1,1):
                q=p+V((s*.174,-.204,.034))
                b.orb(q,(.116,.081,.17),ink)
                b.orb(q+V((-.015,-.06,.056)),(.045,.027,.063),gilt)
                pipe(b,[p+V((s*.18,-.16,-.114)),p+V((s*.242,-.336,-.24)),
                        p+V((s*.026,-.454,-.14))],[.096,.063,.003],bronze)
                pipe(b,[p+V((s*.101,0,.175)),p+V((s*.285,.026,.517)),
                        p+V((s*.434,-.036+sway,.551)),p+V((s*.546,-.104,.385))],
                     [.031,.026,.018,.012],ink)
                b.orb(p+V((s*.546,-.104,.385)),(.041,)*3,amber)
            b.rod(p+V((0,.14,.21)),p+V((0,-.3,.016)),.046,.026,gilt)
        elif kind in ("draconian","lizardmen","orc","troll"):
            skull(b,p,f,gilt if kind!="troll" else cyan)
            if kind in ("lizardmen","draconian"):
                b.orb(p+V((0,-.206,-.048)),(.185,.221,.096),f)
                b.orb(p+V((0,-.235,-.117)),(.16,.165,.063),bone)
                for s in (-1,1):
                    for j in range(4):
                        q=p+V((.142*s,.076*j,.091-.085*j))
                        b.rod(q,q+V((.245*s,.261,.231-.076*j)),.091,.002,brass if j%2 else f)
                for j in range(4):
                    q=p+V((0,.103*j-.144,.173-.029*j*j))
                    b.rod(q,q+V((0,.177,.284+sway)),.095,.003,h if kind=="lizardmen" else brass)
            else:
                for s in (-1,1):
                    b.rod(p+V((.161*s,0,0)),p+V((s*.408,.099,.158)),.101,.001,f)
                    if kind=="troll":
                        b.rod(p+V((s*.109,-.238,-.141)),p+V((s*.189,-.319,.062)),.066,.002,bone)
                    b.rod(p+V((.028*s,-.219,.055)),p+V((.192*s,-.139,.107)),.056,.019,f)
                for j in range(7):
                    q=p+V((.027*cos(j),.057*j-.123,.174-.012*j*j))
                    b.rod(q,q+V((.056*sin(j),.225,.293+sway)),.081,.009,beard if job=="spearmen" else h)
        elif kind=="dwarf":
            Outfit("brax").head(b,p,sway)
            tint(b,{pearl:beard} if job!="halberdiers" else {pearl:ash})
            if job=="engineers":
                for s in (-1,1):
                    b.orb(p+V((s*.092,-.238,.016)),(.086,.049,.078),bronze)
                    b.orb(p+V((s*.092,-.269,.016)),(.069,.046,.061),aqua)
        elif kind in ("darkelf","highelf"):
            face(b,p,f,h,orchid if kind=="darkelf" else azure,"long",sway)
            for s in (-1,1):
                b.rod(p+V((s*.181,-.09,-.057)),p+V((s*.409,.141,.176)),.074,.001,f)
            if job=="nightblades":
                b.orb(p+V((0,-.122,-.103)),(.201,.145,.115),raven)
                b.stack(p,[(.07,.252,.247),(.16,.23,.221),(.342,.053,.082,.285)],
                        [midnight,raven])
            elif style in ("priest","mage","paladin"):
                crest(b,p,gilt if kind=="highelf" else silver,cyan if kind=="highelf" else orchid)
            else:
                b.stack(p,[(.025,.223,.232),(.076,.231,.233),(.143,.202,.223)],
                        [gilt,self.mail])
                for s in (-1,1):
                    for j in range(3):
                        q=p+V((s*.219,.057*j,.01+.029*j))
                        b.rod(q,q+V((.069*s,.185,.219+.068*j)),.054,.001,self.edge)
        elif kind=="nomad" and job=="rangers":
            # The pathfinders travel on foot. Sand-colored hoods and
            # short split tunics separate them from the garrison bowmen.
            face(b,p,f,h,ink,"crop",sway)
            b.orb(p+V((0,.093,.032)),(.275,.234,.307),tan)
            b.stack(p,[(.081,.265,.254,.018),(.111,.274,.267,.022),
                       (.203,.245,.239,.052),(.289,.17,.166,.105),
                       (.373,.027,.082,.253)], [umber,bone,tan,tan])
            for s in (-1,1):
                q=p+V((s*.191,-.121,.105))
                b.rod(q,q+V((s*.076,.012,-.312)),.073,.105,tan)
                b.rod(q+V((s*.076,.012,-.312)),q+V((s*.18,.212+sway,-.496)),.105,.026,bone)
            b.orb(p+V((0,-.193,-.151)),(.195,.089,.097),umber)
            b.orb(p+V((0,-.239,.137)),(.053,.033,.047),aqua)
        elif kind=="nomad":
            face(b,p,f,pearl if style=="priest" else h,ink,"beard" if style!="ranger" else "long",sway)
            for i in range(4):
                b.orb(p+V((.012*i,.017*i,.094+.047*i)),(.242-.012*i,.243-.011*i,.101),
                      (wine,dye,brass,wine)[i])
            b.orb(p+V((0,-.24,.115)),(.066,.044,.077),aqua)
            b.rod(p+V((-.198,.061,.18)),p+V((-.232,.41+sway,-.46)),.084,.018,plum)
        elif kind=="halfling":
            face(b,p,f,h,ink,"crop",sway)
            for j in range(12):
                a=tau*j/12
                b.orb(p+V((.192*sin(a),.194*cos(a),.094+.025*cos(5*a))),(.079,)*3,h)
            if job in ("bowmen","settlers"):
                b.stack(p,[(.149,.403,.377),(.185,.389,.364),(.201,.23,.24),(.343,.177,.19)],
                        [brass,tan,bronze])
        elif kind=="barbarian":
            face(b,p,f,h,ink,"wild",sway)
            b.stack(p,[(.036,.239,.229),(.106,.236,.223),(.15,.18,.22)],[brass,leather])
            if job=="swordsmen":
                b.stack(p,[(.105,.236,.234),(.241,.179,.188),(.302,.064,.093)],[slate,silver])
            if job in ("shaman","berserkers"):
                for s in (-1,1):
                    horn(b,p+V((s*.176,.01,.091)),s,1.28)
        elif job in ("engineers","settlers","bowmen"):
            face(b,p,f,h,ink,"crop" if job=="bowmen" else "beard",sway)
            b.stack(p,[(.061,.24,.226),(.112,.232,.223),(.197,.241,.226),(.289,.151,.19,.066)],
                    [brass,dye,midnight])
            if job=="bowmen":
                b.rod(p+V((.147,0,.127)),p+V((.22,.239,.432)),.055,.005,pearl)
        else:
            b.helmet(p,sway)


    def hand(self,b,s,h,hit,guard,step,march):
        job,style=self.job,self.style
        if style in ("spear","pike","javelin","pack"):
            if s<0:
                pole(b,h,hit,"stick" if style=="pack" else style)
            elif style!="pack" and style!="pike":
                b.shield(h+V((.033,-.118,-.037)),.41-.195*guard)
            else:
                b.orb(h+V((0,-.058,-.125)),(.136,.095,.139),tan)
        elif style=="sling":
            if s<0:
                arc=.41+5.76*hit
                weighted=h+V((-.17,-.667*sin(arc),.667*cos(arc)))
                for j in (-1,1):
                    mid=h.lerp(weighted,.65)+V((j*.071,0,0))
                    b.rod(h,mid,.016,.014,amber)
                    b.rod(mid,weighted,.014,.016,bone)
                b.orb(weighted,(.082,)*3,slate)
            else:
                b.orb(h,(.132,.174,.175),leather)
        elif style=="dagger":
            q=h+V((s*.175,-.432-.145*hit,.278-.473*hit))
            b.rod(h,q,.089,.006,silver,5)
            b.rod(h+V((s*.151,-.091,.04)),h+V((-s*.151,-.09,.04)),.023,.022,gilt)
        elif style in ("twin","axe"):
            if s<0 or style=="twin":
                axe(b,h,hit if s<0 else hit*.87,s,1.16 if style=="axe" else .89)
            else:
                b.shield(h+V((.033,-.118,-.037)),.41-.195*guard)
        else:
            super().hand(b,s,h,hit,guard,step,march)
            if job in ("shamans","shaman","warlocks") and s>0:
                b.orb(h+V((0,-.134,.148+.198*hit)),(.133,)*3,orchid if job=="warlocks" else frost)
            if job=="engineers" and s>0:
                b.orb(h+V((0,-.136,-.076)),(.127,.151,.205),bronze)
                b.band(h+V((0,-.136,-.286)),h+V((0,-.136,.11)),.24,.69,.148,sun)

    def finish(self,b,chest,step,hit,march):
        kind,style,job=self.kind,self.style,self.job
        garment={steel:self.mail,silver:self.edge}
        if style in ("pack","ranger","sling","hammer"):
            garment[steel]=leather
        if style in ("priest","mage"):
            mantle(b,chest,pearl if job=="priests" else violet if style=="mage" else amber,
                   brass,sin(step)*.085)
            garment[steel]=raven if style=="mage" else leather
        if job=="rangers":
            mantle(b,chest,tan,umber,sin(step)*.059,.811)
            garment.update({steel:tan, silver:amber, brass:bronze})
            b.stack(chest,[(-.088,.362,.269),(.018,.355,.292),(.133,.236,.239)],
                    [umber,bone],18,.035)
        if style=="ranger":
            # Quiver sits in front of the cape, behind the outside shoulder.
            a=chest+V((-.279,.288,-.595))
            q=chest+V((.328,.314,.216))
            b.rod(a,q,.134,.142,leather)
            b.band(a,q,.84,.96,.148,brass)
            for j in range(5):
                end=q+V((.09+.063*j,.059*sin(j),.247+.037*cos(j)))
                b.rod(q,end,.017,.019,bone)
                b.band(q,end,.69,1,.032,dye)
        if style in ("pack","hammer"):
            field_pack(b,chest,step)
        if kind=="klackon":
            b.orb(chest+V((0,.311,-.314)),(.365,.299,.509),self.skin)
            for s in (-1,1):
                for i in range(3):
                    p=chest+V((s*.305,.267,-.135-.111*i))
                    b.rod(p,p+V((s*.082,.235,-.21)),.094,.034,brass)
                q=chest+V((s*.299,.1,-.347))
                elbow=q+V((s*.251,.029,.039))
                claw=elbow+V((s*.041,-.421-.175*hit,.111*sin(step)))
                b.rod(q,elbow,.086,.069,self.skin)
                b.rod(elbow,claw,.098,.055,self.skin)
                b.rod(claw,claw+V((-s*.129,-.115,.121)),.061,.006,brass)
        if kind in ("draconian","lizardmen","gnoll"):
            root=chest+V((0,.095,-.538))
            pts=[root+V((.298*sin(step+j*.57),.167*j,-.683*sin(j*.259))) for j in range(9)]
            pipe(b,pts,[.225-.026*j for j in range(9)],self.skin if kind!="gnoll" else darkfur)
        if kind=="barbarian" or job in ("shaman","shamans","wartrolls"):
            for s in (-1,1):
                for j in range(6):
                    q=chest+V((.335*s,.082*j-.213,.043))
                    b.rod(q,q+V((s*.224,.043,-.216+.049*sin(j+step))),.111,.003,bone if j%3 else umber)
        if kind=="darkelf":
            garment[brass]=silver
            garment[frost]=orchid
        if kind=="orc":
            for s in (-1,1):
                for j in range(3):
                    q=chest+V((s*.351,.084*j-.091,.036))
                    b.rod(q,q+V((s*.152,.059,.153+.053*sin(j))),.069,.007,bone)
        if kind=="draconian":
            for s in (-1,1):
                membrane(b,chest+V((0,.148,0)),s,step+.43 if march else .365-hit,.883,
                         self.skin,self.mail)
            levitate(b,.267+.088*cos(step))
        tint(b,garment)
        resize(b,self.w,self.w*.43+.57,self.h)


def build(role,step=0,hit=0,march=False,guard=0):
    kind,job=role.split("-")
    kit=Company(kind,job)
    if job in ("cavalry","horsebowmen","nightmares","pegasai","elvenlord","centaurs"):
        mount={"darkelf":"knight","nomad":"amazon","highelf":"paladin","orc":"brax"}.get(kind,"rider")
        b=rider(mount,step,hit,march,guard,costume=kit,centaur=job=="centaurs")
        if job=="pegasai":
            for s in (-1,1):
                feathers(b,V((s*.13,-.432,1.464)),s,step+.111 if march else .51-hit,1.09,pearl,silver,guard)
        if job=="nightmares":
            for j in range(9):
                q=V((0,-.885+.055*j,1.916-.041*j))
                b.rod(q,q+V((.084*sin(step+j),.368,.319+.104*sin(j+step))),.093,.003,orchid)
            for s in (-1,1):
                membrane(b,V((.126*s,-.377,1.363)),s,step+.24 if march else .67-hit,.97,violet,midnight,guard)
        if job in ("pegasai","nightmares"):
            levitate(b,.156+.079*sin(step))
        return b
    return pose(step,hit,march,guard,kit)


if __name__=="__main__":
    export(build)
