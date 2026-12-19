"""Check search, replay boundaries, original captions and image size with an isolated browser."""
from pathlib import Path
import re
import subprocess
import tempfile

from standard_journal import DEST, root

CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
SCRIPT = r"""
<script>
function expect(ok,label) { if (!ok) throw Error(label); }
function result(value) {
  parent.postMessage(value,"*");
}
try {
  expect(shown.length === 151 && key(frame) === "solstice131/s09744","score link");
  expect(frame.step === 9745 && current.turns === "609","score command");
  const search = text => {
    query.value = text;
    query.dispatchEvent(new Event("input"));
    if (shown.length) shown[0].button.click();
  };
  search("T28");
  expect(frame.turn === 28,"turn");
  search("#246");
  expect(frame.name === "defeat28" && !byId("notice").hidden,"old label");
  search("January1400.magic-save");
  expect(frame.save === "January1400" && frame.name === "initial","first save");
  search("s09716.png");
  expect(frame.draw.town === "Bangaak","last stalemate");
  search("s09716.jxl");
  expect(frame.name === "s09716","JPEG XL search");
  search("zzz missing");
  expect(!shown.length,"no matches");
  byId("draws").click();
  expect(shown.length === 7 && frame.turn === 608,"seven draws");
  for (const item of shown) {
    item.button.click();
    expect(frame.draw && byId("notice").querySelector("a").hash === corrected,"correction link");
  }
  history.replaceState(null,"",corrected);
  navigate();
  expect(shown.length === 31 && frame.from === "T0025_000168" && frame.turn === 28,"replay checkpoint");
  expect(current.title.includes("Battle timeout"),"shared replay link");
  expect(byId("notice").querySelector("a").hash.startsWith("#solstice131/"),"original link");
  let all = new Set();
  for (const item of shown) {
    item.button.click();
    expect(current.deck.includes(frame) && frame.from && !byId("notice").hidden, "replay identity");
    current.deck.forEach(f => all.add(key(f)));
  }
  expect(all.size === 312,"unique replay frames");
  byId("campaign").click();
  expect(shown.length === 151 && !frame.from,"campaign boundary");
  const deck = shown.flatMap(item => item.c.deck);
  expect(deck.length === 2723 && deck.every((f,i) => f === live[i]),"contiguous coverage");
  seek.value = 0; seek.dispatchEvent(new Event("input"));
  expect(frame.step === 0 && byId("prev").disabled,"opening");
  byId("next").click();
  expect(frame.step === 1 && frame.name === "film","next frame");
  pick.value = "15"; pick.dispatchEvent(new Event("change"));
  expect(frame.name === "freya" && location.hash === "#solstice131/freya","picker");
  history.replaceState(null,"","__FINISH__");
  navigate();
  expect(innerWidth === __WIDTH__ && document.documentElement.scrollWidth <= innerWidth,"horizontal overflow");
  const pic = byId("photo");
  const finish = () => result(pic.naturalWidth === 2560 && pic.naturalHeight === 1440 &&
                              pic.src === byId("frame").href ? "passed" : "missing image");
  if (pic.complete) finish();
  else {pic.onload = finish; pic.onerror = () => result("image failed");}
} catch(e) {result(e.message);}
</script>
"""


def check_pages(dest, start, checks, cases, output):
    src = (dest/"index.html").read_text()
    with tempfile.TemporaryDirectory(dir=root/".build") as profile:
        for size, finish in cases:
            # Some headless builds clamp the layout viewport at 500px
            # and crop their screenshot. Size the actual page in an iframe.
            width, height = size.split(",")
            with (tempfile.NamedTemporaryFile(dir=dest, suffix=".html", mode="w") as page,
                  tempfile.NamedTemporaryFile(dir=dest, suffix=".html", mode="w") as file):
                script = checks.replace("__FINISH__", finish).replace("__WIDTH__", width)
                page.write(src.replace("</html>", script+"</html>"))
                page.flush()
                file.write(f"""<!doctype html><body style="margin:0">
                    <script>onmessage = e => {{
                      if (e.source === frames[0]) document.body.dataset.check = e.data;
                    }}</script>
                    <iframe style="border:0;display:block" width="{width}" height="{height}"
                      src="{Path(page.name).name}{start}"></iframe>""")
                file.flush()
                path = output/f"journal-{size}.png"
                cmd = [CHROME, "--headless=new", "--no-first-run", "--no-default-browser-check",
                       "--user-data-dir="+profile, "--disable-background-networking", "--disable-sync",
                       "--disable-extensions", "--no-pings", "--hide-scrollbars", "--window-size="+size,
                       "--virtual-time-budget=3200", "--dump-dom", "--screenshot="+str(path),
                       Path(file.name).as_uri()]
                status = subprocess.run(cmd, capture_output=True, check=True, timeout=50, text=True)
                match = re.search(r'<body [^>]*data-check="([^"]+)"', status.stdout)
                if not match or match[1] != "passed":
                    raise ValueError(f"{size} failed at {match[1] if match else status.stderr[-300:]}")
                print(f"{size} passed. Inspect {path}")


def main():
    check_pages(DEST, "#solstice131/s09744", SCRIPT,
                [("1512,982", "#verifyBattle131/timeout"), ("420,920", "#solstice131/s09716")],
                root/".build")


if __name__ == "__main__":
    main()
