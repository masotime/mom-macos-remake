"""Open a disposable copy of the local evidence gallery in a clean Chrome profile."""
import argparse
import json
from html import escape
from urllib.parse import quote
from pathlib import Path
import re
import subprocess
import tempfile

root = Path(__file__).resolve().parents[2]
checks = r"""
<script>
(function auditTest(){
 const body=document.body, entry=location.hash;
 function assert(v,why){if(!v)throw Error(why)}
 function eq(v,w,why){assert(v===w,why+" ("+v+" instead of "+w+")")}
 function searchFor(q){$("search").value=q;updateSearch()}
 try{
  eq(deck.frame.length, stats.frames, "frames");
  eq(deck.art.length, 1520, "art");
  eq(deck.model.length,196,"models");
  eq(deck.code.length,stats.calls,"calls");
  eq(deck.check.length,stats.groups+1,"checks");
  openId("frame/D04");
  assert($("full").href.endsWith("/"+framePath("D04")),"frame link");
  $("both").click();
  if(stats.before){
   eq($("stage").querySelectorAll("img").length,2,"paired capture");
   $("splitter").value="67";$("splitter").dispatchEvent(new Event("input"));
   eq($("compare").style.getPropertyValue("--pct"),"67%","slider");
   $("then").click();assert($("full").href.endsWith("/"+framePath("D04",true)),"earlier image");
  }
  $("now").click();
  $("inspect").click();
  assert($("inspection")&&$("glass").querySelectorAll(".cut").length===(stats.before?2:1),"detail panes");
  $("inspection").dispatchEvent(new KeyboardEvent("keydown",{key:"ArrowRight",bubbles:true}));
  $("inspection").dispatchEvent(new KeyboardEvent("keydown",{key:"ArrowDown",shiftKey:true,bubbles:true}));
  eq($("readout").innerText,"(1281, 730)","keyboard position");
  $("inspection").querySelector('[data-zoom="4"]').click();
  assert(location.hash.endsWith("/@1281,730,4"),"detail link");
  route();
  eq($("readout").innerText,"(1281, 730)","restore detail");
  eq($("glass").querySelector("img").style.width,"10240px","detail scale");
  if(stats.before){
    $("align").click();
    $("inspection").dispatchEvent(new KeyboardEvent("keydown",{key:"ArrowLeft",bubbles:true}));
    assert(location.hash.endsWith("/@1281,730,4,1280,730"),"independent alignment");
    route();
    assert(!$("match").hidden,"saved alignment");
    $("inspection").dispatchEvent(new KeyboardEvent("keydown",{key:"ArrowDown",bubbles:true}));
    assert(location.hash.endsWith("/@1281,731,4,1280,731"),"retain alignment");
    $("match").click();
    assert(location.hash.endsWith("/@1281,731,4"),"shared position");
  }
  $("inspection").dispatchEvent(new KeyboardEvent("keydown",{key:"Escape",bubbles:true}));
  assert(!$("inspection")&&location.hash==="#frame/D04","close detail");
  const peak=$("page").querySelector(".pixeljump");
  peak.click();
  assert(location.hash.endsWith("/@"+peak.dataset.pos+",2"),"pixel peak link");
  $("now").click();
  searchFor("city-screen.go smithy");
  assert(rows.some(r=>r.key==="ES06"),"file and scene search");
  searchFor("ES12");
  assert(rows.length===1&&$("then").disabled,"new frame");
  searchFor("XF01S");
  eq($("pinSelect").options.length,frames.XF01S.models.length+1,"company count");
  $("pinSelect").selectedIndex=1;
  $("pinSelect").dispatchEvent(new Event("change"));
  assert($("dot")&&$("pinLink").innerText,"company selection");
  searchFor("No_such_title");eq(rows.length,0,"no results");
  $("reset").click();
  openId("art/T01-01");
  if(stats.before)eq($("page").querySelectorAll(".pane img").length,1,"no earlier art");
  searchFor("artifact shield");
  eq(rows.filter(r=>r.ref.kind==="Shield").length,10,"shield appearances");
  searchFor("Invisiblity");
  assert(rows.some(r=>r.title==="Invisibility"),"spelling alias");
  const spell=spells[62];
  assert(spell.pages.length>0 && frames[spell.pages[0]].spells.includes(62),"book backlink");
  openId("art/U01-01");
  assert($("page").querySelector('a[href^="#model/"]'),"model link");
  openId("model/"+icons.find(it=>it.k==="U").model);
  $("actual").click();
  assert($("sprite").getBoundingClientRect().width<=280,"original model size");
  $("detail").click();
  assert(!$("sprite").classList.contains("original"),"model zoom");
  $("poses").querySelector('[data-pose="11"]').click();
  $("faces").querySelector('[data-face="7"]').click();
  assert($("sheet").href.endsWith("-11.png"),"pose");
  assert($("sprite").lastElementChild.style.transform.includes("-75%")&&$("sprite").lastElementChild.style.transform.includes("-50%"),"direction");
  $("forward").click();eq(motion.pose,0,"wrap");
  $("action").value="strike";$("action").dispatchEvent(new Event("change"));
  $("play").click();eq(motion.run,true,"play");
  $("play").click();eq(motion.run,false,"pause");
  openId("code/"+start.code);
  searchFor("drawPlotCaption");assert(rows.length>=4,"Go function");
  $("filter").value="block entered";$("filter").dispatchEvent(new Event("change"));
  assert(rows.length&&rows.every(r=>r.ref[5]==="entered"),"filter");
  openId("check/overview");
  assert($("page").querySelector('a[href="calls.tsv"]'),"table link");
  openId("check/help");
  eq($("contact").childElementCount,36,"topic thumbnails");
  $("more").click();eq($("contact").childElementCount,72,"pagination");
  openId("frame/H806");
  assert($("page").querySelector('a[href^="#art/"]'), "last topic art");
  assert($("list").querySelector('[aria-current="true"]'),"selection");
  for(const it of icons) assert(byId.has(iconHref(it))&&frames[it.frame],"image address");
  for(const u of units){
   assert(icons[u.pic].model===u.code,"roster index");
   for(const key of Object.keys(poses))assert(frames["XF"+u.board+key].models.includes(u.code),"board");
  }
  openId("check/overview");
  marked="";
  motion.run=false;motion.pattern="move";motion.pose=3;motion.face=3;
  history.replaceState(null,'',entry);
  route();
  if(REQUEST_COMPARE&&mode==="frame"&&!$("both").disabled)$("both").click();
  body.dataset.check="pending";
  const finish=()=>{
    const errors=[];
    for(const im of $("page").querySelectorAll('img:not([loading="lazy"])'))if(!im.naturalWidth)errors.push("image "+im.src);
    if(document.documentElement.scrollWidth>innerWidth+2||$("main").scrollWidth>$("main").clientWidth+2)errors.push("horizontal overflow");
    for(const a of $("page").querySelectorAll("a[href^='#']")){
     const target=a.getAttribute("href").slice(1).split("/")[0]==="frame"?a.getAttribute("href").slice(1).split("/").slice(0,2).join("/"):a.getAttribute("href").slice(1);
     if(!byId.has(target))errors.push("missing "+target);
    }
    const crop=$("inspection")&&location.hash.match(/\/@[\d,]+$/);
    body.dataset.scene=active+(marked?"/"+marked:"")+(crop?crop[0]:"");
    if(marked&&((!$("dot")&&!crop)||!$("pinLink")||$("pinSelect").value!==marked))errors.push("missing selection");
    if(mode==="model"){
     const cell=$("sprite").getBoundingClientRect(),sheet=$("sprite").firstElementChild.getBoundingClientRect();
     if(Math.abs(cell.width*4-sheet.width)>1 || Math.abs(cell.height*2-sheet.height)>1)errors.push("pose sheet size");
    }
    body.dataset.check=errors.length?errors.join(", "):"passed";
    if(parent!==window)parent.postMessage({check:body.dataset.check,scene:body.dataset.scene,width:innerWidth},"*");
  };
  if(document.readyState==="complete")finish();else window.addEventListener("load",finish);
 }catch(e){body.dataset.check=String(e);body.prepend("CHECK FAILED "+String(e))}
})();
</script>"""


def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--out",type=Path,default=root/"dist/Coverage")
    ap.add_argument("--chrome",type=Path,default=Path("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"))
    ap.add_argument("--scene",default="frame/D04")
    ap.add_argument("--size",default="1512,982")
    ap.add_argument("--name",default="gallery-check")
    ap.add_argument("--compare",action="store_true")
    args=ap.parse_args()
    dest=args.out.resolve()
    page=(dest/"index.html").read_text()
    stage=root/".build/coverage"
    stage.mkdir(parents=True,exist_ok=True)
    script=checks.replace("REQUEST_COMPARE",json.dumps(args.compare))
    shot=stage/(args.name+".png")
    with tempfile.NamedTemporaryFile(dir=dest,suffix=".html",prefix="verify-",mode="w") as copy:
        copy.write(page.replace("</body>",script+"</body>"))
        copy.flush()
        with tempfile.TemporaryDirectory(dir=stage) as profile:
            url=Path(copy.name).as_uri()+"#"+quote(args.scene,safe="/,@-")
            w,h=map(int,args.size.split(","))
            if w<560:
                # Chrome can give a hidden window a wider layout than its
                # screenshot. Exercise the requested CSS width in an iframe.
                container=Path(profile)/"narrow.html"
                container.write_text(f"""<!doctype html><body style="margin:0"><script>
                onmessage=e=>{{
                    if(e.source!==frames[0]||e.data.width!=={w})return;
                    document.body.dataset.check=e.data.check;
                    document.body.dataset.scene=e.data.scene;
                }};
                </script><iframe style="border:0;display:block" width="{w}" height="{h}" src="{escape(url)}"></iframe>""")
                url=container.as_uri()
            run=[args.chrome,"--headless=new","--no-first-run","--no-default-browser-check","--user-data-dir="+profile,
                 "--disable-background-networking","--disable-sync","--disable-extensions","--no-pings","--hide-scrollbars",
                 "--window-size="+args.size,"--virtual-time-budget=4000","--dump-dom","--screenshot="+str(shot),
                 url]
            result=subprocess.run(run,capture_output=True,text=True,timeout=75)
            summary=re.search(r"<body[^>]*>",result.stdout)
            print("browser",result.returncode,summary and summary.group())
            if (result.returncode or not summary or 'data-check="passed"' not in summary.group()
                        or 'data-scene="'+args.scene+'"' not in summary.group()):
                (stage/(args.name+".log")).write_text(result.stdout+"\n"+result.stderr)
                raise RuntimeError("See "+str(stage/(args.name+".log")))
            print(shot)


if __name__=="__main__":
    main()
