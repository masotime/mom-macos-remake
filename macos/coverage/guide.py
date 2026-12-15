"""Build the compact screen guide from the same source index as the offline viewer."""
from collections import defaultdict
from urllib.parse import quote

from evidence import check, read, screenshots
from register import HERE, ROOT


def link(label, url):
    return f"[{label}]({quote(url, safe='/#.-_')})"


def source(name):
    path = ROOT/name
    check(path.is_file(), path)
    label = name.removeprefix("game/magic/").removeprefix("macos/coverage/")
    return link("`"+label+"`", "../../"+name)


def write_guide():
    rows = read(HERE/"groups.tsv")
    buckets = defaultdict(list)
    for row in rows:
        buckets[row["Area"]].append(row)
    view = "../../dist/Coverage/"
    page = view+"index.html#check/"
    lines = ["# HD screen guide", "",
             "[Audit and reproduction](README.md) · [Viewer summary]("+page+"overview) · [Frame index](frames.tsv) · [Original campaign](../playtest/README.md) · [Replays](replays.md)", "",
             "Use the title of a check to open its gallery. Each frame ID below opens the first full-size image for that check. The log records every frame, including cases with no screenshot. The implementation links lead to the main files involved. Further callers and render steps appear in the viewer’s Source tab.", "",
             " · ".join(link(area,"#"+area.lower()) for area in buckets), ""]
    for area, checks in buckets.items():
        lines.extend(["## "+area, ""])
        for row in checks:
            key = row["Group"]
            first = row["First frame"]
            lines.append("### "+link(row["UI"],page+key)+" · `"+key+"`")
            lines.extend(["", row["Review"], ""])
            check((ROOT/"dist/Coverage/logs/after"/row["Log"]).is_file(), row["Log"])
            docs = []
            if first:
                image = screenshots.resolve(ROOT/"dist/Coverage/after"/(first+".png"))
                check(image.is_file(), first)
                docs.append(link(first,view+"after/"+image.name))
                docs.append(row["After"]+" current, "+row["Before"]+" paired")
            docs.extend([link("Metal log",view+"logs/after/"+row["Log"]),source(row["Probe"])])
            lines.extend([" · ".join(docs), "", " · ".join(source(p) for p in row["Files"].split()), ""])
    (HERE/"guide.md").write_text("\n".join(lines))
    print(len(rows), "checks across",len(buckets),"sections")


if __name__=="__main__":
    write_guide()
