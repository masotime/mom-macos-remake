"""Exercise the offline atlas in headless Chrome with an isolated profile."""
from pathlib import Path
import subprocess
import tempfile

root = Path(__file__).resolve().parents[2]
dest=root/"dist/Playtest"
src=(dest/"index.html").read_text()
script="""
<script>
try{
  function eq(actual,want){if(actual!==want)throw new Error('Got '+actual+' expected '+want)}
  const search=(query)=>{get('term').value=query;get('term').dispatchEvent(new Event('input'))};
  eq(chosen,'U01')
  eq(get('stage').childElementCount,1)
  get('both').click();eq(get('stage').childElementCount,2)
  get('divide').click();eq(get('stage').childElementCount,3)
  for(let val of ['9','51','99']){get('strip').value=val;get('strip').dispatchEvent(new Event('input'));eq(get('stage').childElementCount,3)}
  get('before').click();eq(get('stage').querySelector('img').src.endsWith(sourcePath('quest/orc')),true)
  eq(get('full').href,get('stage').querySelector('img').src)
  get('after').click();eq(get('stage').querySelector('img').src.endsWith(sourcePath('supply/orc')),true)
  eq(get('full').href,get('stage').querySelector('img').src)
  get('next').click();eq(chosen,'U02')
  get('previous').click();eq(chosen,'U01')
  search('B14');eq(list.length,1);eq(chosen,'B14')
  search('B147');eq(list.length,1);eq(get('full').href.endsWith(sourcePath('muster/spells')),true)
  search('T1');eq(list.length>0,true);eq(list.every(r=>refs(r).some(f=>frames[f].turn===1)),true)
  search('F23');eq(chosen,'F23');eq(get('evidence').textContent.includes('Loaded lastlight/VigilHD'),true)
  search('T791 web strength');eq(list.length>0,true)
  search('hd_hud.go T1120');eq(list.length>0,true)
  search('nonexistent search');eq(list.length,0)
  get('view').value='main';search('T791 glide');eq(chosen,'frame/quest/glide791')
  get('view').value='raw';search('lancers/negate');eq(chosen,'frame/lancers/negate')
  get('view').value='items';search('');select('U01')
  document.body.dataset.check='passed';
} catch(e) {document.body.dataset.check=e.message;document.body.prepend("FAILED "+e.message)}
</script>"""
(root/".build").mkdir(exist_ok=True)
with tempfile.NamedTemporaryFile(dir=dest, prefix="check-", suffix=".html", delete=False) as html:
    copy=Path(html.name)
chrome='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
with tempfile.TemporaryDirectory(dir=root/'.build') as profile:
    copy.write_text(src.replace('</body>',script+'</body>'))
    try:
        cmd=[chrome,"--headless=new","--no-first-run","--no-default-browser-check","--user-data-dir="+profile,"--disable-background-networking","--disable-sync","--disable-extensions","--no-pings","--hide-scrollbars","--window-size=1512,982","--virtual-time-budget=3200","--dump-dom","--screenshot="+str(root/".build/atlas-check.png"),copy.as_uri()+"#U01"]
        result=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=50,text=True)
        (root/".build/atlas-check-dom.log").write_text(result.stdout)
        print('browser',result.returncode,result.stderr[-200:])
        print(result.stdout[result.stdout.index("<body"):result.stdout.index("<body")+120])
        result.check_returncode()
        if 'data-check="passed"' not in result.stdout:
            raise RuntimeError("Check .build/atlas-check-dom.log for the failing action")
    finally:copy.unlink(missing_ok=True)
