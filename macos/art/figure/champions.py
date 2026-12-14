"""Hero costumes and mounts, in the order of the three companion plates."""
from atelier import *
from companies import Company

# Profile, mane, cut, complexion, hair, signature colour, metal, detail.
PROFILES={
    "gunther":("axe","amazon","braid",skin,tan,steel,silver,"paint"),
    "zaldron":("mage","rider","beard",cream,pearl,midnight,brass,"bald"),
    "bshan":("ranger","courser","beard",copper,ink,aqua,bronze,"turban"),
    "rakir":("axe","amazon","long",copper,ink,leather,tan,"leopard"),
    "valana":("blade","shuri","flow",cream,beard,jade,brass,"feather"),
    "bahgtru":("axe","brax","braid",moss,ink,steel,bronze,"tusks"),
    "serena":("priest","paladin","long",skin,umber,pearl,gilt,"veil"),
    "theria":("dagger","rider","flow",skin,umber,midnight,bronze,"cowl"),
    "greyfairer":("mage","rider","beard",skin,ash,olive,bone,"leaves"),
    "taki":("monk","courser","bare",copper,ink,amber,brass,"beads"),
    "reywind":("blade","knight","flow",cream,pearl,violet,silver,"circlet"),
    "malleus":("mage","rider","beard",skin,tan,wine,gilt,"stars"),
    "tumu":("dagger","knight","crop",copper,ink,ink,slate,"mask"),
    "jaer":("mage","courser","wild",cream,tan,azure,frost,"scarf"),
    "marcus":("ranger","rider","beard",skin,umber,olive,leather,"cowl"),
    "fang":("blade",None,"bare",garnet,bronze,garnet,silver,"dragon"),
    "morgana":("mage","knight","flow",cream,raven,violet,brass,"moon"),
    "aureus":("mage","paladin","wild",cream,tan,brass,gilt,"sun"),
    "shinbo":("dagger",None,"crop",copper,ink,midnight,slate,"bandana"),
    "spyder":("blade","rider","crop",copper,raven,leather,pearl,"scarlet"),
    "yramrag":("mage","knight","beard",cream,raven,wine,midnight,"collar"),
    "mysticx":("mage","knight","bare",raven,ink,violet,gilt,"nebula"),
    "aerie":("mage","courser","long",lilac,pearl,silver,azure,"wings"),
    "dethstryke":("blade","rider","wild",skin,raven,slate,steel,"scar"),
    "elana":("priest","paladin","flow",copper,raven,pearl,brass,"diadem"),
    "roland":("paladin","paladin","wild",skin,beard,brass,gilt,"lion"),
    "mortu":("knight","knight","bare",raven,ink,midnight,slate,"black"),
    "alorra":("ranger","courser","braid",cream,beard,jade,gilt,"elf"),
    "sirharold":("blade","paladin","crop",skin,umber,steel,silver,"helm"),
    "ravashack":("mage","knight","bare",ash,ink,raven,bone,"bones"),
    "warrax":("knight","knight","wild",copper,raven,wine,amber,"horns"),
    "torin":("paladin","paladin","flow",cream,tan,azure,brass,"star"),
}


def sparks(b,center,i,paint,n=6):
    for j in range(n):
        t=tau*j/n+i
        p=center+V((.171*sin(t),.171*cos(t),.158*sin(2*t)))
        b.orb(p,(.036,)*3,paint)


def simple_cap(b,p,paint,brim):
    b.stack(p,[(.046,brim,brim),(.082,brim,brim),(.101,.218,.247),(.257,.187,.238),(.291,.137,.171)],
            [brass,paint,paint,paint],18)


class Champion(Outfit):
    def __init__(self,name):
        self.name=name
        style,self.mount,self.cut,self.flesh,self.hair,self.sig,self.metal,self.mark=PROFILES[name]
        super().__init__(style)

    def head(self,b,p,sway):
        mark,sig=self.mark,self.sig
        if mark=="dragon":
            Company("draconian","swordsmen").head(b,p,sway)
            return
        if mark=="black":
            Outfit("knight").head(b,p,sway)
            for s in (-1,1):
                b.rod(p+V((s*.025,-.257,-.018)),p+V((s*.15,-.205,.021)),.027,.017,flame)
            return
        if mark=="tusks":
            Company("orc","swordsmen").head(b,p,sway)
            for s in (-1,1):
                q=p+V((s*.175,0,.032))
                for i in range(6):
                    b.orb(q+V((.04*s,.067*i,-.07*i)),(.081,)*3,ink if i!=4 else brass)
            return
        eye=cyan if mark in ("wings","nebula") else flame if mark in ("horns","bones") else ink
        face(b,p,self.flesh,self.hair,eye,self.cut,sway)
        if mark in ("bald","leaves"):
            b.orb(p+V((0,0,.125)),(.22,.223,.184),self.flesh)
            for j in range(-2,3):
                b.rod(p+V((.068*j,-.18,-.091)),p+V((.031*j,-.297,-.61+.086*abs(j))),.089,.016,self.hair)
        if mark in ("paint","scar"):
            for j in range(1 if mark=="scar" else 3):
                q=p+V((j*.066-.1,-.206,.096))
                b.rod(q,q+V((.107,0,-.196)),.022,.014,azure if mark=="paint" else wine)
        if mark=="leaves":
            for j in range(16):
                q=p+V((.215*sin(j*tau/16),.227*cos(j*tau/16),.123))
                b.rod(q,q+V((.133*sin(j),.082,.159+.07*sin(j))),.074,.006,olive if j%2 else moss)
        if mark=="leopard":
            b.orb(p+V((0,.042,.137)),(.284,.288,.212),tan)
            b.orb(p+V((0,-.211,.129)),(.182,.124,.102),bone)
            for s in (-1,1):
                b.orb(p+V((.214*s,0,.273)),(.102,.051,.105),umber)
                b.orb(p+V((.123*s,-.224,.175)),(.042,.044,.047),ink)
                for j in range(7):
                    b.orb(p+V((.267*s,.111*sin(j),.144+.096*cos(j))),(.044,)*3,ink)
        if mark=="turban":
            for j in range(5):
                b.orb(p+V((.032*sin(j),0,.105+.043*j)),(.258,.263,.101),[bone,pearl,wine,brass,pearl][j])
            b.orb(p+V((0,-.246,.136)),(.073,.043,.073),azure)
        if mark in ("circlet","diadem","star","elf","horns","wings"):
            crest(b,p,self.metal,flame if mark=="horns" else frost)
        if mark in ("veil","diadem"):
            b.orb(p+V((0,.064,.165)),(.256,.232,.136),pearl)
            for s in (-1,1):
                q=p+V((s*.186,.045,.173))
                end=q+V((s*.163,.299+sway,-.693))
                pipe(b,[q,q+V((s*.057,-.055,-.216)),end],[.105,.122,.079],pearl)
                b.rod(q,end,.018,.013,brass)
        if mark in ("elf","wings","horns"):
            for s in (-1,1):
                if mark=="horns":
                    horn(b,p+V((s*.173,0,.131)),s,1.27)
                elif mark=="elf":
                    b.rod(p+V((s*.181,-.041,-.039)),p+V((s*.345,.143,.1)),.079,.003,cream)
                else:
                    for i in range(5):
                        q=p+V((s*.211,.03*i-.031,.094-.036*i))
                        b.rod(q,q+V((s*.181,.063+.053*i,.325-.062*i)),.059,.003,frost)
        if mark in ("moon","stars","feather"):
            simple_cap(b,p,sig,.435)
            if mark=="feather":
                for j in range(3):
                    q=p+V((-.197,.06+.032*j,.16))
                    b.rod(q,q+V((-.248,.155,.319-.091*j)),.061,.003,wine if j else garnet)
            else:
                b.stack(p,[(.147,.256,.258),(.206,.246,.246),(.436,.182,.16,.103),(.689,.046,.038,.274),
                           (.702,.013,.018,.38)],[gilt,sig,sig,sig],18)
                for j in range(8):
                    a=tau*j/8
                    q=p+V((.217*sin(a),.021+.217*cos(a),.28))
                    b.orb(q,(.048,.049,.067),gilt if mark=="stars" else orchid)
        if mark in ("cowl","mask","nebula"):
            b.stack(p,[(.014,.264,.247),(.141,.264,.273),(.328,.139,.144,.091),(.378,.048,.063,.241)],
                    [self.metal,sig,sig],14)
            for s in (-1,1):
                b.rod(p+V((.189*s,-.115,.085)),p+V((.237*s,-.096,-.266)),.089,.063,sig)
            if mark=="nebula":
                b.orb(p+V((0,-.182,-.055)),(.167,.127,.155),midnight)
                b.orb(p+V((0,-.309,-.052)),(.065,.033,.068),cyan)
                sparks(b,p+V((0,-.321,-.07)),sway,orchid)
        if mark in ("mask","bandana","scarlet"):
            b.stack(p,[(.01,.229,.235),(.097,.229,.235)],wine if mark!="mask" else slate)
            if mark!="scarlet":
                b.orb(p+V((0,-.139,-.117)),(.197,.132,.107),ink)
            for j in (-1,1):
                q=p+V((-.165,.123,.064))
                b.rod(q,q+V((-.133,.466,.145*j+sway)),.067,.014,wine if mark!="mask" else slate)
        if mark=="helm":
            b.helmet(p,sway)
            b.stack(p,[(.016,.253,.26),(.105,.255,.24)],[silver])
        if mark in ("sun","star"):
            for i in range(16):
                a=i*tau/16
                q=p+V((.276*sin(a),.195,.271*cos(a)))
                b.rod(q,q+V((.166*sin(a),0,.166*cos(a))),.039,.003,sun if mark=="sun" else gilt)

    def hand(self,b,s,h,hit,guard,step,march):
        if self.style=="axe":
            if s<0:
                axe(b,h,hit,size=1.175)
            else:
                b.shield(h+V((.022,-.114,0)),.34)
        elif self.style=="dagger":
            Company.hand(self,b,s,h,hit,guard,step,march)
        elif self.style=="monk":
            if s<0:
                pole(b,h,hit,"stick")
            else:
                b.orb(h+V((0,-.052,.064)),(.131,.094,.123),gilt)
        else:
            super().hand(b,s,h,hit,guard,step,march)
        if s>0 and self.style in ("mage","priest"):
            q=h+V((0,-.157,.152+.322*hit+.048*sin(step)))
            b.orb(q,(.122+.057*hit,)*3,orchid if self.mount=="knight" else sun if self.style=="priest" else cyan)
            sparks(b,q,step+hit*pi,self.metal)

    def finish(self,b,chest,step,hit,march):
        m=self.mark
        if m in ("bones","beads","leopard","lion","leaves"):
            for j in range(11):
                a=pi*j/10
                q=chest+V((.299*cos(a),-.251*sin(a),.103-.193*sin(a)))
                if m in ("bones","leopard","leaves"):
                    b.rod(q,q+V((.051*cos(a),-.057,-.142-.109*sin(a))),.075,.009,
                          {"bones":bone,"leaves":olive,"leopard":tan}[m])
                else:
                    b.orb(q,(.076,)*3,wine if m=="beads" else gilt)
        if self.style=="ranger":
            Outfit.finish(self,b,chest,step,hit,march)
        if m in ("collar","bones","bald","horns"):
            for s in (-1,1):
                q=chest+V((s*.202,.119,.035))
                b.slab([q,q+V((s*.291,.015,.116)),q+V((s*.285,.126,.534)),q+V((0,.117,.306))],self.sig)
                b.rod(q,q+V((s*.285,.126,.534)),.033,.015,self.metal)
        if m=="scarf":
            for j in range(4):
                q=chest+V((.081*j,.164,.034))
                pipe(b,[q,q+V((.089,.339,.172)),q+V((.061*j,.804,.044+.275*sin(step+j)))],
                     [.103,.091,.004],frost if j%2 else azure)
        if m=="dragon":
            for s in (-1,1):
                membrane(b,chest,s,step+.4 if march else .65-hit,1.21,wine,garnet)
            levitate(b,.346+.108*sin(step))
            resize(b,1.16,1.12,1.1)
        if m=="nebula":
            sparks(b,chest+V((0,0,.711)),step+hit*pi,frost)
        tint(b,{steel:self.sig,silver:self.metal,brass:self.metal if m=="black" else brass})
        if m=="black":
            tint(b,{brass:slate,gilt:steel,frost:flame})
        if m=="helm":
            tint(b,{highlight:violet})

    @property
    def job(self):
        return self.name


def build(name,step=0,hit=0,march=False,guard=0):
    hero=Champion(name)
    if hero.mount:
        b=rider(hero.mount,step,hit,march,guard,costume=hero)
        # A trailing saddle cloth carries the companion colours and an
        # enamel badge. Keep the original banner dye legible on the torso.
        seat=V((0,.31,1.175-.06*abs(cos(step))*march+.082*hit))
        for s in (-1,1):
            q=seat+V((s*.412,.084,-.088))
            def edge(y,z):
                return q+V((s*(.029+.057*cos(y*5)+.045*z),y,z))
            for j in range(6):
                a=(j-3)*.092
                d=a+.092
                def hem(y):
                    return -.314+.404*abs(y)+.062*sin(11*y+step)
                lo,hi=edge(a,hem(a)),edge(d,hem(d))
                b.slab([edge(a,.257),edge(d,.257),hi,lo],hero.sig)
                b.rod(lo,hi,.028,.024,hero.metal)
            badge=q+V((s*.132,0,.042))
            b.orb(badge,(.05,.141,.149),hero.metal)
            b.orb(badge+V((s*.029,0,0)),(.048,.092,.095),dye)
            if hero.mark in ("sun","star","diadem","lion","wings"):
                for j in range(6):
                    a=tau*j/6
                    b.rod(badge+V((s*.069,0,0)),badge+V((s*.079,.132*sin(a),.132*cos(a))),.034,.004,gilt)
        return b
    return pose(step,hit,march,guard,hero)


if __name__=="__main__":
    export(build)
