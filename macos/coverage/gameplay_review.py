"""Publish selected frames from the focused gameplay checks to a fresh private folder."""
import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
import screenshots

# Use stable probe IDs. A partial run should make a useful report on its own.
# Names and actual values come from the campaign visible in each capture.
CHAPTERS = {
    "Town": [
        ("CI00", "Town header", "Open a city. The race and population above the citizens each lead to a different report."),
        ("CI01", "Growth", "Click Population to compare the food limit on the left with next month’s change on the right."),
        ("CI02", "Race", "Click the race to compare each citizen’s base output with local production after buildings and staffing."),
        ("BT056", "Construction", "Opening a completion notice reveals the new building from the foundations upward."),
        ("BTback", "Return visit", "Reopening the same town shows the finished building. The effect plays once."),
        ("RI0048", "Summoning Circle", "The blue ring and pillars of light mark where the Summoning Circle appears, even behind other buildings."),
    ],
    "Magic": [
        ("IN00", "Distribution", "Click any heading or amount, or Power Base. Closing a report preserves the sliders and locks."),
        ("IN04", "Power base", "Follow contributions from towns, guilds and nodes before allocation. Use Itemize in the game for individual sources."),
        ("IN01", "Mana", "Unit costs and spells add up before the Channeler discount. The subtotal covers the entire empire."),
        ("IN05", "Unit costs", "Itemize separates the costs. The empire subtotal and adjustments stay below the list."),
        ("IN06", "Other costs", "Turn the page to check additional costs against the same subtotal and payment."),
        ("IN07", "Gold", "Fame reduces army pay up to the full cost of wages. Building costs stay unchanged."),
        ("IN02", "Research", "Buildings and Sage heroes can produce research even when the slider is at zero. Check the current topic below the total."),
        ("IN03", "Skill", "The top shows training points per turn. Below, see what each hero at the fortress contributes to overland casting."),
    ],
    "Longbowmen": [
        ("WE0", "Mithril", "The cyan weapon and shield icons match the metal named on the card. Click a row or its bonus in the game."),
        ("WE2", "Ranged attack", "Read strength and accuracy separately. Mithril adds one point of bow strength and ten percentage points to hit."),
        ("WE1", "Melee attack", "Compare training, weapon material and innate accuracy with the bow calculation."),
        ("WE3", "Armor", "The shield row separates rank from equipment. Mithril contributes one point of defense."),
        ("BT00", "New recruit", "This card was opened after the town completed its queued Longbowmen, using its own guild and deposit."),
        ("WM10", "Magic weapons", "Comparison recruit with enchanted weapons. Gold indicates the accuracy bonus without extra attack strength or armor."),
        ("WM20", "Adamantium", "Comparison recruit with adamantium. Violet indicates the stronger material."),
    ],
    "Hero": [
        ("HE0", "Equipment", "Choose an equipped hero and inspect the bonuses at the right of the stat rows."),
        ("HE2", "Ranged attack", "The breakdown names any item affecting this attack and separates its contribution from rank."),
        ("HE3", "Armor", "Check the equipped items that contribute defense, including secondary powers on weapons."),
        ("HE1", "Melee attack", "Compare this with the ranged report. A bow’s attack bonus is specific to ranged attacks."),
    ],
    "Phantoms": [
        ("PH05", "Enter the wall", "The hint and outlines mark reachable sections. Non-Corporeal units can pass through a clear wall square between towers."),
        ("PH08", "Inside the city", "The summoned Phantom Warriors have crossed the south wall using ordinary movement commands."),
        ("PH09", "Leave the city", "The same path works in reverse. An occupied square or a corner tower still blocks the route."),
        ("ND00", "Sorcery node", "In a separate encounter, the attacking wizard summons Phantom Warriors in a matching node."),
        ("ND01", "First round", "Inspect the summoned unit immediately. Melee, armor and resistance already have their node bonuses."),
        ("ND02", "Node bonus", "The melee breakdown attributes two points to the node. The bonus applies once."),
    ],
    "Auto-combat": [
        ("AU00", "Arrival", "The wizard chooses Fire Elemental. The rest of the army waits while the creature rises."),
        ("AU01", "Summon complete", "The elemental has reached the ground. The Spearmen are still in place."),
        ("AU02", "First move", "The Spearmen begin marching after the circle and rise have both finished."),
        ("AU03", "Heroism", "In this second fight, Warlord and Crusade have already raised 60 XP Spearmen to Ultra Elite. Heroism promotes them to Champion before movement."),
    ],
    "Spellbook": [
        ("LW15", "Overland", "The paper carries the text around the curl. The reverse side shows the incoming page."),
        ("LF15", "Combat", "The combat book uses the same turning sheet with the battle’s available spells and costs."),
    ],
    "Banishment": [
        ("BN026", "Approach", "Watch the defender’s feet against the stone floor before the guards arrive."),
        ("BN174", "Guard", "The defender crouches, shielding the eyes with one arm and reaching toward the light with the other."),
        ("BN193", "Strike", "The discharge crosses the room. The cry starts on impact."),
        ("BN221", "Recoil", "The white flash opens into a ring, revealing the defender thrown back against the force of the spell."),
        ("BN303", "Ascent", "The defender rises and dissolves, leaving sparks behind."),
        ("BR210", "Raiders", "A neutral army enters. The defender stays braced with both feet on the floor."),
        ("BS01", "Defender detail", "In Cutscene Studio choose Defender below the timeline shortcuts to follow the head and hands."),
        ("BS02", "Feet detail", "Switch to Feet on the same frame to check the hem against the floor."),
    ],
    "Artifacts": [
        ("VT01", "Three finds", "Black Asp is on the cursor. The vault shows that two prizes are waiting. The heading opens the item description."),
        ("VT02", "Next prize", "Putting down the sword immediately picks up the shield. The vault stays open."),
        ("VT03", "Swap gear", "The shield replaced a staff. The staff stays on the cursor, and the final prize waits."),
        ("VT04", "Last prize", "Putting down the staff picks up the final prize without leaving the screen."),
        ("VT05", "Ready to leave", "All four items are in the vault. OK can now close this screen."),
    ],
    "Scouting": [
        ("CO0-hover", "Map owner", "Inspect the town in the lower left. The owner shares the survey panel with terrain and resources."),
        ("CO0-town", "Rival town", "The banner and owner appear in the top row. Your diplomatic relationship appears below."),
        ("CO1-hover", "Neutral on the map", "Compare the same plot under independent rule."),
        ("CO1-town", "Neutral town", "The title identifies the owner as Neutral."),
        ("CO2-town", "Out of sight", "With no scout or Awareness, both the ruler and garrison are hidden."),
        ("CO3-hover", "Awareness on the map", "The lower corner identifies Soraya even outside scouting range."),
        ("CO3-town", "Awareness in town", "The banner and owner return. Troops still require local sight."),
        ("CO4-town", "Change of hands", "Awareness shows the new ruler as soon as the town becomes independent."),
    ],
    "Troops": [
        ("TN01", "Recruitment", "The production list and selected unit name both identify the High Elf Swordsmen."),
        ("TN02", "Mixed army", "Compare the first two units in the sidebar. The Orc and High Elf Swordsmen keep their own names. Longbowmen already have a unique name."),
        ("TN03", "Battlefield", "The selected company is named at the bottom and the highlighted enemy at the upper right."),
    ],
    "Combat Info": [
        ("BH01", "Active spells", "Open Info in battle. Each entry names the battlefield effect and its source."),
        ("BH02", "True Light", "Choose True Light. Life creatures on either side receive bonuses, including Torin. Escape returns to the list."),
        ("XI00", "Battlefield idle", "The Longbowmen have the turn. Watch the Great Wyrm as you step through one second in thirds."),
        ("XI20", "One third", "The Great Wyrm, Fire Elemental and Sky Drake move even with another unit selected."),
        ("XI40", "Two thirds", "Compare the Wyrm’s head and coils. To watch the full loop, choose Great Wyrm and Idle in Combat Studio."),
    ],
    "Return": [
        ("RT0011", "Capital", "The Spell of Return opens on the town receiving the wizard."),
        ("RT0056", "Fortress rising", "Follow the rising ring as it reveals the tower on its actual building plot."),
        ("RT0115", "Restored tower", "The tower stays visible after the light fades. Click or press Escape to leave."),
        ("RT1056", "Unseen rival", "When the rival capital is out of sight, the report shows just the tower and withholds the location."),
    ],
    "Detect Magic": [
        ("CM04-065", "Artifact", "The report names the caster and the type of spell. The artifact’s private name stays hidden."),
        ("CM05-065", "Champion", "The wizard is still visible when the visitor changes."),
        ("CM08-018", "The circle opens", "As Freya starts casting, the Sky Drake’s horns appear just above the circle."),
        ("CM08-188", "Sky Drake", "The drake has risen into full view and Freya has raised her hand."),
        ("CM08-600", "After ten seconds", "The report is still open. Click, press Escape, Space or Return to acknowledge it."),
    ],
    "Familiars": [
        ("WF01-190", "Dove", "Watch the folded wings rise as the bird turns toward the book."),
        ("WF02-036", "Scarab at rest", "All six feet touch the stone. Step forward to compare the same position with open wings."),
        ("WF02-100", "Wings open", "The scarab raises its covers for a short wingbeat."),
        ("WF03-100", "Snake", "The head tracks the light over a stationary coil."),
        ("WF04-268", "Cat", "The tip of the tail lifts beside the paws."),
        ("WF05-190", "Imp", "The wings and tail move around planted feet. Compare all five in Discovery using the Familiar selector."),
    ],
}


def publish(folders, out):
    if out.exists():
        raise FileExistsError(f"Choose a fresh output folder. {out} already exists.")
    sources, chapters = {}, {}
    for title, rows in CHAPTERS.items():
        for row in rows:
            key = row[0]
            files = [screenshots.resolve(p / "frames" / (key + ".png")) for p in folders]
            found = [p for p in files if p.is_file()]
            if not found:
                continue
            if len(found) != 1 or screenshots.size(found[0]) != (2560, 1440):
                raise ValueError(f"Expected one 1440p frame for {key}, found {found}")
            sources[key] = found[0]
            chapters.setdefault(title, []).append(row)
    if not sources:
        raise ValueError("No focused gameplay frames in the supplied runs")
    out.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=out.parent.resolve()) as tmp:
        site = Path(tmp) / "review"
        frames, small = site / "frames", site / "small"
        site.mkdir(mode=0o700)
        frames.mkdir()
        small.mkdir()
        for key, src in sources.items():
            dst = frames / src.name
            if not screenshots.clone(src, dst):
                shutil.copyfile(src, dst)
            subprocess.run(["sips", "--resampleWidth", "1440", "-s", "format", "jpeg",
                            "-s", "formatOptions", "90", src, "--out", small / (key + ".jpg")],
                           stdout=subprocess.DEVNULL, check=True)
        screenshots.archive_new([(p, None) for p in screenshots.images(frames)])
        template = (HERE / "gameplay_review.html").read_text()
        html = screenshots.viewer(template, site, "frames")
        payload = json.dumps(chapters, ensure_ascii=False).replace("<", r"\u003c")
        (site / "index.html").write_text(html.replace("/*CHAPTERS*/{}", payload))
        site.rename(out)
    print(f"{len(sources)} frames across {len(chapters)} chapters at {out / 'index.html'}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("runs", type=Path, nargs="+", help="Output folders from render.py")
    parser.add_argument("--out", type=Path, required=True, help="New local gallery folder")
    args = parser.parse_args()
    publish(args.runs, args.out.absolute())
