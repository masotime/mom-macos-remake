package ui

import (
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/help"
)

// Update the visual instructions at presentation time, after looking up art
// with the original key. A headline alone is ambiguous (three reduced maps,
// two enchantment lists, and spells that share their title with a control).
// Restrict substitutions to the corresponding English descriptions.
func hdInstructions(e help.HelpEntry) help.HelpEntry {
	const statKey = " The gold number includes all bonuses and penalties. The signed value shows the change from base strength. Each symbol is one point, in groups of five, up to fifteen."
	replace := func(clue, text string) {
		if strings.Contains(e.Text, clue) {
			e.Text = text
		}
	}
	rename := func(clue, title, text string) {
		if strings.Contains(e.Text, clue) {
			e.Headline, e.Text = title, text
		}
	}

	switch e.Headline {
	case "DETECT MAGIC":
		// Preserve the structured spell metadata and paragraph separators.
		e.Text = strings.Replace(e.Text, "at the top of each wizard's gem", "below each known wizard's portrait", 1)
	case "REDUCED MAP":
		replace("displays the entire plane", "The pale frame marks your view on the main map. Drag the frame to pan or click a spot to center the view there. Point at a square on the main map to survey it. Choose Cartographer from Info to see the whole plane.")
		replace("actual location of the unit", "The pale ring at the center of the map marks the selected unit.")
		replace("actual location of the city", "The pale ring at the center of the map marks the selected city.")
	case "GRAY GEM":
		rename("The gray gem indicates", "UNKNOWN WIZARD", "An unknown portrait marks a wizard you have yet to meet or an unused place in a game with fewer than five wizards.")
	case "SHATTERED GEM":
		rename("The shattered gem indicates", "DEFEATED WIZARD", "A faded portrait marked Defeated identifies a wizard who has been eliminated from the game.")
	case "POWER DISTRIBUTION":
		replace("height on each staff", "Adjust the bars to divide your power among mana, research and casting skill. Choose Lock to hold a share steady while you adjust the others. Each bar shows the points earned per turn, including bonuses.")
	case "ENCHANTMENTS":
		replace("all current overland enchantments", "Each active overland enchantment shows its caster, banner color and mana upkeep per turn. Right-click a spell to read about it. Click one of your own spells to cancel it.")
		replace("have cast on a city", "This list shows the spells active in the city. The stripe beside a spell shows the caster’s banner color. Right-click the spell to read about it.")
	case "RELATIONS":
		replace("portrait appears in the gem", "A rival’s card shows their attitude toward you. To open it, right-click their portrait. From worst to best the states are hate, troubled, tense, restless, unease, neutral, relaxed, calm, peaceful, friendly and harmony.")
	case "FOOD":
		replace("a small gray food icon", "Made shows the harvest. Used shows what the citizens eat. Net is the food left in this city. Empire combines all cities and feeds the army before converting surplus food to gold. Click any amount for a breakdown.")
	case "PRODUCTION":
		replace("10 production", "Production goes toward the building or unit the city is working on. Output per worker depends on race. Click the total to see where the production comes from.")
	case "GOLD":
		replace("10 gold, while the smaller icon", "Made shows the city’s income. Used covers building upkeep. Net is the gold left in this city. Empire includes all cities, army wages, fame, nobles and food conversion. Click any amount for a breakdown.")
	case "GOLD MAINTENANCE":
		replace("gold the city is losing", "The Used column shows what the city pays to operate its buildings each turn. Click the amount to see the cost of each building.")
	case "MAGICAL POWER":
		replace("10 power, while the smaller icon", "Power is the amount the city contributes to your magical power each turn. Some races produce power naturally. Religious buildings can also provide it. Click the total for a breakdown.")
	case "SPELL RESEARCH":
		replace("10 research, while the smaller icon", "Research shows the points this city adds each turn to your study of spells. Click the total to see which buildings contribute. The power you allocate to research adds to the output of all your cities.")
	case "CITY VIEW":
		replace("darkened corners", "Your city works the surrounding land except for the four corners. A ½ marks a tile shared with another city. Each city receives half its yield.")
	case "PORTRAIT":
		replace("on a gem corresponding", "The portrait identifies the wizard. Point to a special ability beside the portrait to see its effects.")
	case "STATISTICS":
		replace("personality of the wizard", "A rival’s card shows fame, attitude and any treaty with you. The shelf shows their spellbooks by realm. The bottom of the card lists their heroes.")
	case "SPELL RANKS":
		replace("one book indicating one spell pick", "Each spine represents one spellbook. The numbers below the shelf show how many books the wizard owns in each realm.")
	case "MAP":
		replace("units are shown as tiny dots", "The map shows explored territory. Dots mark cities and rings mark visible armies. Their colors identify the owners. Point to a tile for its terrain and coordinates. Click to center the main map there. Right-click or press Esc to close without moving the view.")
	case "CHANGE PLANES":
		replace("clicking on the fold", "Choose Arcanus or Myrror to view the other plane. Click a tile to center the main map there. Browsing the map never transports your units.")
	case "ALCHEMY TOGGLE":
		replace("The arrow button", "Choose Swap to switch between converting gold to mana and mana to gold.")
	case "MELEE":
		replace("A gold icon", "Melee is the strength of a figure’s close attack."+statKey)
	case "RANGE":
		replace("A gold icon", "Ranged, Magic or Boulder gives the strength of a figure’s ranged attack."+statKey)
	case "ARMOR":
		replace("A gold icon", "Armor measures a figure’s defense against attacks."+statKey)
	case "RESISTANCE":
		replace("A gold icon", "Resist measures a figure’s ability to resist magical effects."+statKey)
	case "HITS":
		replace("A darkened icon", "Hits / fig. gives the full hit points of one figure, including bonuses and penalties. Each heart represents one point, up to fifteen. The header shows remaining and maximum HP for the entire unit and the damage it has taken.")
	case "ROAD BUILDING":
		replace("A red line indicates", "Choose a destination on explored land. A gold path shows the route your engineers will take. Check the estimated time and choose OK to start work. If no route is available, choose a different tile.")
	case "QUIT TO DOS":
		rename("return to DOS", "QUIT", "Quit the game and return to the desktop.")
	case "SAVED GAMES":
		replace("an existing file", "Choose an occupied slot and click Load to resume that game.")
		replace("Click on a file name", "Choose a slot, then click Load to resume the game in that slot. To save your current game, choose a slot, edit the name and click Save.")
	case "TREATIES":
		replace("the peace symbol", "Beside each wizard, a sealed scroll means a wizard pact, clasped hands mean an alliance and a blade means war. The background shows the other wizard’s banner color. Point to a symbol to see the treaty and the other wizard’s name.")
	default:
		e.Text = ruleDescription(e)
	}
	return e
}
