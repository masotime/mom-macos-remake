"""Generate an offline contact sheet in play order with links to per-action state."""
from html import escape
from pathlib import Path

SECTIONS = {
    "opening": ("Turn 1", "From the field to Alderkeep",
                "Select the field army, inspect the Orc Swordsmen twice and purchase a Granary."),
    "temple": ("Turn 2", "The Fallen Temple",
               "Inspect the Death Knights, cast True Light and return to the world after battle."),
    "victory": ("Turns 1,355–1,356", "Spell of Mastery",
                "End the turn. The campaign plays the ritual and victory sequence, then returns to the menu."),
}

NAMES = {
    "opening":"Initial garrison", "selected":"Field army", "field-orc":"Swordsmen in the field",
    "income-gold":"Gold income", "income-mana":"Mana income", "income-food":"Food income",
    "march-preview":"Two steps to Alderkeep", "march-cancel":"Canceled march",
    "march-again":"Confirm the march", "temple-preview":"Route to the Fallen Temple",
    "march":"Joined garrison", "garrison":"Eight units at Alderkeep", "orc":"Swordsmen in the city",
    "shield-help":"Large Shield help", "rank-help":"Recruit help", "stats":"Unit attributes",
    "production":"Current production", "chosen":"Project selected", "buy":"Confirm purchase",
    "decision":"Granary funded", "after-buy":"Return to the map", "ready":"Restored position",
    "ruins":"Enter the Fallen Temple", "temple":"Opening deployment", "battle":"Defender moves",
    "combat-ready":"Before opening Info", "info":"Battlefield effects", "rider-card":"Inspect Death Knights",
    "traits":"Immunities", "close-card":"Close inspection", "combat-cast":"Combat spellbook",
    "true-light":"Cast True Light", "illuminated":"After casting", "active-info":"Active enchantment",
    "auto":"Automatic combat", "clash":"First exchange", "fight":"Battle report", "loss-return":"Return to the map",
    "handover":"Next turn", "ritual":"Victory ritual", "hall":"Hall of Fame", "menu":"Main menu",
}


def page(log, totals):
    nav, sections = [], []
    for key, (period,title,caption) in SECTIONS.items():
        nav.append(f'<a href="#{key}">{period}</a>')
        info = totals[key]
        cards=[]
        for name,step,turn,tick,button,x,y,duration,phase,_,_,_,file,*_ in log[1:]:
            if name!=key or not file:
                continue
            shot = Path(file).stem
            heading = NAMES.get(shot,shot.replace("-"," ").capitalize())
            if key=="victory" and shot.startswith(("throne-","vortex-")):
                if "main.runMainMenu" in phase:
                    heading="Return to the menu"
                elif "game.endCampaign" in phase:
                    heading="Campaign score"
                elif "mastery.EndScreen" in phase:
                    heading="Victory"
                else:
                    heading="Inside the vortex"
            if key=="temple" and shot.startswith(("fight","outcome-")) and "doCombat" in phase:
                heading="Battle and aftermath"
            verb = (f"{button} · {x}, {y}" if button!="wait" else "wait") + f" · {duration} ticks"
            tag = f"{key}-{shot}"
            preview = Path(file.replace("/captures/", "/previews/")).with_suffix(".png").as_posix()
            cards.append(f"""<article id="{escape(tag)}"><a href="{escape(file)}" title="Open at full resolution">
<img loading="lazy" width="1024" height="576" src="{escape(preview)}" alt="{escape(heading)} on turn {turn}"></a>
<div class="label"><h3><a href="#{escape(tag)}">{escape(heading)}</a></h3><code>{tick:,} t</code></div>
<div class="meta"><span>{escape(verb)}</span><a href="{key}/out/{step:06}.json">State {step:02} ↗</a></div></article>""")
        sections.append(f"""<section id="{key}"><p class="kicker">{period}　 /　{info['ticks']:,} frames traced</p>
<h2>{title}</h2><p>{caption}</p><div class="grid">{''.join(cards)}</div></section>""")
    shots = sum(r["captures"] for r in totals.values())
    ticks = sum(r["ticks"] for r in totals.values())
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' file:; style-src 'unsafe-inline'">
<title>Campaign replays · HD graphics review</title>
<style>
*{{box-sizing:border-box}}
html{{color-scheme:dark;background:#061416;color:#efe8d5;font:16px/1.55 -apple-system,BlinkMacSystemFont,system-ui,sans-serif}}
body{{margin:0 auto;padding:0 clamp(16px,4vw,80px) 5rem;max-width:1980px}}
a{{color:#9bddd2;text-underline-offset:4px;text-decoration-thickness:1px}}
a:hover,a:focus-visible{{color:#ffe0a0}}
nav{{display:flex;flex-wrap:wrap;align-items:center;gap:.65em 1.4em;border-bottom:1px solid #395254;padding:19px 0;font-size:14px}}
nav b{{margin-right:auto;color:#e9c577;letter-spacing:.12em;text-transform:uppercase;font-size:.76rem}}
header{{padding:clamp(24px,4vw,60px) 0 18px}}
h1,h2,h3{{margin:0;font-weight:500;font-family:Georgia,serif;line-height:1.15;text-wrap:balance}}
h1{{font-size:clamp(36px,4.5vw,76px);letter-spacing:-.04em}}
h2{{font-size:clamp(29px,2.8vw,45px);letter-spacing:-.03em}}
h3{{font-size:clamp(18px,1.3vw,24px)}}
p{{margin:12px 0 20px;max-width:75ch;color:#bfd3cc}}
.kicker,code,.meta{{font:13px/1.45 ui-monospace,Menlo,monospace;color:#9bb4ae}}
.kicker{{color:#e5bd70;letter-spacing:.08em;text-transform:uppercase;margin:0 0 10px}}
section{{padding:38px 0 44px;border-top:1px solid #395254}}
.grid{{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,370px),1fr));gap:28px 22px}}
article{{border:1px solid #334b49;background:#102327;scroll-margin-block:2rem}}
article:target{{outline:2px solid #f0cb79;outline-offset:4px}}
img{{width:100%;height:auto;display:block;background:#0b1f21}}
.label,.meta{{display:flex;justify-content:space-between;align-items:baseline;gap:8px;padding:13px 16px 0}}
.label a{{color:inherit;text-decoration:none}}
.label code{{white-space:nowrap}}
.meta{{flex-wrap:wrap;padding:6px 16px 16px;font-size:12px}}
.meta a{{color:#9bddd2}}
@media(max-width:700px){{nav b{{width:100%}}.grid{{gap:20px}}}}
</style>
</head>
<body>
<nav><b>Master of Magic　 /　 HD</b>{''.join(nav)}<a href="steps.tsv">Steps</a><a href="results.json">Results</a></nav>
<header><h1>Campaign replays</h1>
<p>Three saved turns on Metal. The monitor traced {ticks:,} frames and detected no original bitmap submissions.
These {shots} captures show selected moments. Open an image at 2560 × 1440 or select its state to inspect the input, game data and artwork. Tick counts restart with each save.</p></header>
{''.join(sections)}
</body>
</html>
"""
