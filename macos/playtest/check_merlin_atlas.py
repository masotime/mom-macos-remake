"""Check the private atlas in a temporary desktop and mobile browser profile."""
import argparse
import csv
import json
from pathlib import Path
import re

from check_standard_journal import check_pages
from merlin_atlas import DEST
from merlin_record import require


SCRIPT = r"""
<script>
try {
    function assert(ok, label) { if (!ok) throw Error(label); }
    function go(hash) {
        history.replaceState(null, "", hash);
        navigate();
        assert(selected?.key === hash.slice(1), hash);
        assert(innerWidth===__WIDTH__ && document.documentElement.scrollWidth<=innerWidth,"overflow "+hash);
    }
    function filter(value) {
        options.value = value;
        options.dispatchEvent(new Event("change"));
    }
    assert(selected.key==="site/Myrror-13-5" && shown.length===93, "last node");
    assert(pages.querySelectorAll(".marker").length===46, "Myrror count");
    filter("Books & retorts");
    assert(shown.length===7 && pages.textContent.includes("2 × Sorcery spellbook"), "rewards");
    assert(pages.querySelectorAll(".library .tag").length===8 &&
           pages.textContent.includes("64 → 72"), "last research pool");
    go("#site/Myrror-38-30");
    assert(pages.querySelector('.library a[href="#spell/Mass-Invisibility"]'), "new research link");
    go("#spell/Mass-Invisibility");
    assert(pages.querySelector('a[href="#site/Myrror-38-30"]').textContent.includes("unlocked · T523") &&
           pages.querySelector('a[href="#site/Myrror-26-30"]').textContent.includes("treasure · T583"),
           "book and spell reward");
    go("#site/Both-39-13");
    assert(pages.querySelectorAll(".map").length===2 && shown.length===93,"tower");
    if(data.trials){
        assert(Object.keys(data.trials).length===93, "trial count");
        go("#site/Myrror-42-26");
        const trial=pages.querySelector(".trial");
        trial.open=true;
        trial.querySelector("details").open=true;
        assert(selected.turn===505 && trial.textContent.includes("Guardians held") &&
               trial.querySelector(".log").children.length && !trial.querySelector(".reward") &&
               document.documentElement.scrollWidth<=innerWidth, "separate Auto loss");
        go("#site/Arcanus-4-18");
        assert(!selected.items && pages.querySelector(".trial").textContent.includes("Unguarded"),
               "separate walk-in");
    }
    go("#battle/16900");
    assert(shown.length===198 && pages.querySelectorAll("img").length===4,"battle roster");
    filter("Guardians");
    assert(shown.length===57, "guardian fights");
    filter("Stalemate");
    assert(shown.length===1 && selected.turn===609 && pages.textContent.includes("defenders held"), "draw");
    go("#spell/Warp-Creature");
    assert(shown.length===46 && selected.casts.length===6 && selected.merlin===0, "enemy casts");
    assert(pages.querySelectorAll(".grid img").length>=12, "Studio");
    filter("Cast by Merlin");
    assert(shown.length===21 && shown.reduce((sum,s)=>sum+s.merlin,0)===292, "Merlin spells");
    go("#frame/18668");
    assert(shown.length===784 && selected.caption.includes("Defeat"), "score");
    search.value="T606"; search.dispatchEvent(new Event("input"));
    assert(shown.length && shown.every(f=>f.turn===606), "exact turn filter");
    search.value="absent"; search.dispatchEvent(new Event("input"));
    assert(!shown.length,"no matches");
    $("reset").click();
    go("#check/winner-retained");
    assert(shown.length===57 && selected.commit==="7d4cd22","separate replay");
    go("#check/touch-clear");
    assert(selected.turn===457 && selected.commit==="0e4e873","Death Touch replay");
    go("__FINISH__");
    let photo=pages.querySelector("img");
    function result() {parent.postMessage(photo.naturalWidth===1280?"passed":"missing preview","*");}
    if (photo.complete) result(); else { photo.onload=result; photo.onerror=result; }
} catch(e) { parent.postMessage(e.message,"*"); }
</script>
"""


def verify_files():
    source = (DEST/"index.html").read_text()
    data = json.loads(re.search(r"^const data=(.*);$", source, re.M)[1])
    for shot in data["frames"]+data["checks"]:
        for key in ("preview", "path"):
            require((DEST/shot[key]).stat().st_size > 0, shot["name"])
    for variants in data["studio"].values():
        for take in variants.values():
            for image, _, _ in take:
                require((DEST/"studio"/(image+".jpg")).stat().st_size > 0, image)
    for filename, count in (("sites", 93), ("battles", 198), ("spells", 560)):
        with (DEST/(filename+".csv")).open() as stream:
            require(len(list(csv.DictReader(stream))) == count, filename)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, required=True)
    output = parser.parse_args().out
    output.mkdir(parents=True, exist_ok=True)
    require(not any(output.iterdir()), "Use an empty output directory")
    verify_files()
    check_pages(DEST, "#site/Myrror-13-5", SCRIPT,
                [("1512,982", "#frame/16902"), ("390,844", "#check/winner-retained")], output)
