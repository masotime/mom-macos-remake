"""Turn assistant. Use normal UI actions only and return on a decision.

No model setters, hidden assets or outcome shortcuts. An operator handles
new screens, production, purchases, travel and casting. The optional routine
clicks through known notices and selects the next research project.
"""
from play import Run, brief
import argparse
import shutil
import subprocess

def world(r):
    return (r.get("player") == 0 and r["wide"] and r["depth"] == 1
            and not r["layer"] and not r["trace"] and not r["pending"])

def log(r):
    print(brief(r), flush=True)
    if "cities" in r:
        print(r["cities"], r["gold"], r["mana"], r["food"],
              r.get("research",[])[:3], r["casting"], flush=True)

def now(g, r, tag="decision"):
    if not r.get("ended"):
        r=g.do(0,0,"",12,f'{tag}-{r["turn"]+1:04d}-{r["step"]}')
    log(r)
    return r

def next_turn(g, r):
    # Small steps when a new human turn opens so we see brief animations.
    for i in range(400):
        r=g.do(2300,1310,"left" if i==0 else "",85)
        if r["ended"] or r.get("player")==0 or not r["wide"] or r["layer"]:
            return r
    return r

def checkpoint_due(r):
    if r["turn"]%10==0: return True
    if any(c[5]<=1 and c[4] not in ("Housing","Trade Goods") for c in r["cities"]):
        return True
    casting, spent, price = r["casting"]
    study, progress, cost, rate = r["research"]
    return ((casting and price-spent <= r["skill"])
            or (study and cost-progress <= max(2*rate,1)))

def review(g,r,study_others=False,reserve=False):
    # This is the pre-patch sample's research picker. The old book and
    # the reworked book have different click targets. Stop on surprises.
    tag = f'{r["turn"]+1:04d}-{r["step"]}'
    def snap(label):
        return label+"-"+tag
    phase = (r.get("trace") or [""])[0]
    # An AI stack can repeatedly withdraw from the same position. Only
    # acknowledge the identical victory panel already checked on 910–916.
    # Do not click based on doCombat alone, which also covers live fights.
    if reserve and phase=="game.doCombat" and not r["wide"] and r["depth"]==3:
        shot=snap("battle")
        frame=g.do(ticks=16,shot=shot)
        if frame["ended"] or not shutil.which("magick"):
            return frame if frame["ended"] else None
        args=["magick",str(g.d/"captures"/(shot+".png")), "-crop", "1100x495+730+368", "+repage", "-format", "%#", "info:"]
        if subprocess.check_output(args,text=True).strip()=="f07c0d754ca154352a6e719c65fc763f84a43e7d4ee768ff3e9a5641fc9b854b":
            return g.do(1204,621,"left",40)
        return None
    # Once the field army is equipped, reserve gold for alchemy.
    # Capture each offer and use the original sample's Decline button.
    if reserve and phase=="game.doMerchant" and not r["wide"] and r["layer"]==1:
        g.do(ticks=25,shot=snap("offer"))
        return g.do(2121,1130,"left",59)
    if phase in ("game.showScroll","game.showHeroLevelUpPopup"):
        if not r["action"]["Shot"]:
            g.do(ticks=24, shot=snap("notice" if phase=="game.showScroll" else "rank"))
        return g.do(1252,622,"left",62)
    # HD discovery and inscription advance themselves. Never click during
    # this transition as the next update may already be the live picker.
    if phase in ("game.discovery", "spellbook.showInscription"):
        return g.do(ticks=76,shot=snap("lab" if phase=="game.discovery" else "learned"))
    if phase=="game.wizlabAnimation":
        g.do(ticks=16,shot=snap("lab"))
        r=g.do(1315,545,"left",35,snap("learned"))
        if (r.get("trace") or [])[:2]!=["spellbook.ShowSpellBook","game.doLearnSpell"]:
            return r
        return g.do(937,643,"left",51,snap("research"))
    if (r.get("trace") or [])[:2]==["spellbook.ShowSpellBook","game.ResearchNewSpell"]:
        choices = r.get("candidates") or []
        if not (0<len(choices)<=8):
            return None
        eligible=[i for i,sp in enumerate(choices) if not sp.startswith("Spell of Mastery/")]
        if not eligible or (not study_others and len(eligible)<len(choices)):
            return None
        # Favor the least expensive study to open up later options.
        i=min(eligible,key=lambda j:int(choices[j].rsplit("/",1)[1]))
        x,y=160+7*(68 if i<4 else 217),20+7*(47+35*(i%4))
        if not r["action"]["Shot"]:g.do(ticks=10,shot=snap("research"))
        r=g.do(x,y,"left",65)
        if r.get("research",[""])[0]!=choices[i].rsplit("/",1)[0]:
            raise RuntimeError("Research selection needs review at "+tag)
        print(tag,"Studying",choices[i],flush=True)
        return r

def advance(g, turns=8, max_actions=60, sentries=False, routine=False, study_others=False, reserve=False):
    r=g.last()
    last=r["turn"]+turns
    for _ in range(max_actions):
        if r["ended"] or r.get("defeated") or r.get("banished"):
            log(r)
            return r
        trace=r.get('trace') or []
        if world(r):
            log(r)
            if r["turn"]>=last or r["food"]<0 or min(r["gold"][0]+r["gold"][1],r["mana"][0]+r["mana"][1])<0:
                break
            if "selected" in r:
                if not sentries:break
                # Explicit player order to guard the current tile.
                r=g.do(2420,1275,"left",32)
            else:
                if checkpoint_due(r):
                    r=g.do(ticks=1, save=f'Before-{r["turn"]+1:04d}-{r["step"]}')
                r=next_turn(g,r)
        elif (trace and trace[0] in ('game.doAiUpdate','game.doNextTurn','game.doMoveSelectedUnit','game.showMovement')
            or (not trace and r.get("player",0)>0 and r["wide"])):
            r=g.do(ticks=80)
        elif routine:
            updated=review(g,r,study_others,reserve)
            if updated is None:break
            r=updated
        else:break
    return now(g,r)

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("run")
    p.add_argument("--turns",type=int,default=8)
    p.add_argument("--max-actions",type=int,default=60)
    p.add_argument("--sentries",action="store_true")
    p.add_argument("--routine", action="store_true",help="Record and acknowledge ordinary scrolls, promotions and low-cost research picks")
    p.add_argument("--study-others",action="store_true",help="Continue ordinary study while leaving Spell of Mastery for later")
    p.add_argument("--reserve",action="store_true",help="Record and decline shop offers on the original quest HUD")
    args=p.parse_args()
    if args.reserve and args.run!="quest":
        p.error("The original shop hot spots apply only to quest")
    advance(Run(args.run),args.turns,args.max_actions,args.sentries,args.routine,args.study_others,args.reserve)
