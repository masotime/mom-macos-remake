# Campaign journal

The playtest started on December 12, 2026 Pacific time. Dates below use the game calendar. Entries refer to [surface IDs](surfaces.tsv) and recorded commands in [the playtest directory](README.md). Save names are checkpoints on the current run. The campaign uses the supplied HD start, with Merlin, High Men, the blue banner, two rival wizards and neutral towns. Gameplay uses a human seat with scripted mouse input, plus the in-game Auto option when specified.

## 1400

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 1 | T001, Granary, Funded, BeforeNext | Merged the field army into Alderkeep. Inspected the Orc swordsman from the garrison, including Large Shield and Recruit help. Changed production, bought the Granary, tried the spell and power controls, started Endurance, and sent two units east. |
| 2 | Alder02, PostTemple | Selected Bless and queued Marketplace. Entered a Fallen Temple with six units. Inspected Death Knights and their ability pages, opened Info, cast True Light and checked Info again. Used Auto to resolve the battle. Death Knights and Ghouls destroyed the expedition. Lost one fame. The capital and scouts survived. |
| 2 | Report | Moved farmers into production. Tested tax changes and all nine advisors from Info, both planes in the atlas, then Game, Settings and Keys. The Cartographer, Mirror, Historian and Astrologer had independent legacy drawing paths. |
| 3–5 | Enchanted, CastBears, April, May, Rates | Cast Endurance on the Swordsmen, continued east, shifted power to research, began War Bears, learned Bless and picked Resist Elements. Adjusted tax to keep the treasury growing. |
| 6–7 | BearEve, July, Patrol | Routed the scouts around an impassable coast. Summoned War Bears, inspected them from the sidebar, put them on patrol in Alderkeep and increased the mana share to cover upkeep. |
| 8–10 | Oct | Continued exploring, saw the research laboratory, learned Resist Elements and began Dispel Magic. |
| 11–12 | Marketplace | Started the Sawmill. Alderkeep grew to 11,000. |

## 1401–1403

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 21–23 | Sawmill | Chose Sages Guild, learned Dispel Magic and began Earth Lore. Population reached 12,000. |
| 30 | Brax | Finished Sages Guild and chose Foresters Guild. Hired Brax for 100 gold, leaving 179. Kept his name, inspected him from Armies, Items and the company, opened Alchemy and set out southeast with the War Bears. |
| 32–40 | Outpost, Basilisk | Scouted the High Elf hamlet Glendale. Declined an Ancient Temple with Wraiths and a cave with Basilisks. |
| 40 | Retreat | Attacked Glendale at (57, 47). Inspected cavalry, spearmen, halberdiers and Brax. Cast Holy Armor three times for 54 mana, leaving 27. Let the defenders approach, fought with the bears and Brax, then used Auto. Lost the bears. Brax survived with 1 of 11 hits. |
| 41–42 | Recovery | Joined the eastern scouts at (56, 45), checked Glendale again and rested on Patrol. Built Foresters Guild and chose University. |
| 47 | Earth Lore | Began researching Awareness. |

## 1404–1406

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 49–50 | Earth Lore | Revealed terrain northeast. Brax advanced to Myrmidon, gaining hits, attack, resistance, defense and Constitution. |
| 55–59 | Donation | University completed. A donation of 970 gold let me spend 531 on Alchemists Guild. Population reached 15,000. Started Bank. |
| 70–73 | Settlers | Finished Bank and trained Settlers. Reassigned farmers and picked a river site at (36, 49) with a maximum population of 25, production bonus of 6% and gold bonus of 20%. Started Shrine. |
| 77–79 | Riverside | Pirates took 329 gold. Finished Shrine, chose Temple and founded Liverpool with 300 people. Inspected the new outpost. |

## 1407–1409

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 86–88 | Channel | Learned Awareness and started casting it for 500 mana. Picked Stone Skin and prioritized mana. Temple finished and work began on Wizards Guild. |
| 90–91 | Liverpool | The outpost became a hamlet. Brax reached Captain. Tried the production shortcut from Cities, opened Liverpool and paid 240 gold for Builders Hall, leaving 190. Moved to Granary. |
| 99–109 | Bad Moon | Learned Stone Skin and picked Enchant Item. Bad Moon started on turn 104. Liverpool finished Granary and chose Library. |
| 111 | Pact | Awareness revealed rival cities and opened first contact. Explored treaty and tribute options. Traded Water Walking for Dark Rituals with Tlaloc. Gave Tauron 33 gold, leaving 303, and signed a Wizard Pact. Inspected both profiles and the spell upkeep in Magic. |
| 111–118 | Invent, Bad Moon | Kept Awareness, returned to Tauron and checked known cities, histories, strengths and the Chancellor. Shifted to 39% mana, 45% research and 16% skill. Bad Moon ended on 114. Liverpool hit 4,000 and Alderkeep reached 18,000. |
| 120 | Parthenon | Wizards Guild opened. Checked Magicians and chose Parthenon. |

## 1410–1411

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 123 | Library | Liverpool finished Library and started Sawmill. |
| 124 | Charm, Hammer, Imbue | Learned Enchant Item and started Guardian Spirit. Switched sword designs, combined powers, looked through jewelry, set a staff charge to Holy Armor and declined the no-powers exit on Mace. Chose the third mace design with +1 Attack for 150 mana. Converted 208 gold to 104 mana, leaving 209 gold and 169 mana. |
| 131–132 | Before-0131-1056, Armed | Learned Guardian Spirit and chose Summoning Circle. The mace completed. Sent it to Brax for 20 mana and checked it again. Parthenon finished and work began on Cathedral. |
| 135–136 | Shuri | Alderkeep reached 19,000. Learned Summoning Circle, picked Detect Magic and hired Shuri the Huntress for 100 gold. |

### Item reload regression

The uninterrupted campaign entered turn 132 with 27 mana after spending the last 4 mana on a 150-mana item. A separate load of the previous turn in `forgecheck` reported 146 of 0 and produced 177 mana. The spell catalog price no longer included the item-specific override. In `talisman` the same old save correctly loaded the item price, finished at 27 mana and left 7 after teleportation. See reports 000000 and 000006 of the two checks. New saves retain the casting override, old item saves recover it from the artifact and the turn loop never awards a refund for negative remaining work.

## 1411–1414

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 137 | E05 | Disjunction removed Awareness. The world map returned to local visibility. |
| 139 | Liverpool | Sawmill finished. Chose Miners Guild. |
| 142–143 | Soldiers | Hired veteran High Men swordsmen for 50 gold and put them on patrol with Shuri. |
| 148–150 | Ritual | Learned Detect Magic, started Heroism and spent 30 mana casting Dark Rituals on Alderkeep. Mana income rose from 5 to 8. Read the help and declined cancellation. Brax reached Commander. |
| 152 | Alderkeep | Cathedral finished. Chose Farmers Market, reassigned citizens and raised the tax rate from 1 to 1.5. |
| 155–156 | Watchpost | Learned Heroism and chose Sprites. Farmers Market finished. Started Oracle, moved farmers to work and began Wall of Stone. Shuri reached Myrmidon. |
| 159 | EveWall, Castle | Applied Wall of Stone to the capital. The town used the old wall strip, independently of the illustrated building entry. |
| 161 | Fae, SummonFae | Learned Sprites, chose Holy Weapon and began summoning Sprites for flight across the sea. |
| 163–166 | Wings, Winged | Learned Holy Weapon and started Cracks Call. A flying unit of four Sprites materialized. Sent them across the ocean northwest. |
| 167–171 | Oracle, Third | Liverpool finished Miners Guild and started Sages Guild. Alderkeep finished Oracle and trained Settlers. Compared sites on the western river, picked the 17% production bonus. Learned Cracks Call and chose Recall Hero. |

## 1414–1417

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 173–174 | Barracks, Relief | Alderkeep produced a second group of settlers before I changed the queue to Armory. The first party went west and the second southeast. The Sprites crossed the sea into a Fallen Temple with two Guardian Spirits. Opened the enemy card and spell help, fired at the nearer guardian, tried Holy Weapon and cast Stone Skin. Four volleys defeated one spirit. Auto handled the last melee and the Sprites were lost. B26–B42. |
| 175–177 | Venture, Bremen | Armory finished. Started Stables. Founded Bremen on the western river at (26, 50). Liverpool completed Sages Guild and began University. Started Fighters Guild in the capital after Stables. |
| 179–182 | BremenTown, Masons | Conjunction of Chaos began. Bremen grew from outpost to hamlet. Rushed Builders Hall for 240 gold and Granary for 160. Started Sawmill. Learned Recall Hero and picked Disenchant Area. Fighters Guild finished in the capital. Chose Armorers Guild. |
| 187–191 | Shores, Inlet, Notts | Learned Disenchant Area and began Summon Hero. Surveyed a southern strait, chose the river site three squares west, and founded Nottingham at (39, 56). Chaos ended on 189. Armorers Guild finished and opened War College and Paladins. Selected the college. |
| 194–200 | Riverside194, Hail | Liverpool replaced its finished University with an Alchemists Guild project. Robenaar experienced a population boom. Learned Summon Hero, chose Unicorns and spent 300 mana over several turns to call a hero. Nottingham became a hamlet. Used the cities list to choose Sawmill. |
| 203–208 | Gnolls, Gallop, Gold | Finished War College, trained Paladins and declined veteran Gnoll Swordsmen. Bremen began Library after Sawmill. Liverpool began Wizards Guild after Alchemists Guild. Checked the new veteran Paladins, set them on patrol and changed Alderkeep to Trade Goods. The treasury forecast rose from −4 to +20. |
| 209–211 | Before-0210-1780, Shalla | The boom ended. Learned Unicorns and chose Cockatrices. Summoned Shalla the Amazon. The pre-summon save produced Greyfairer on a second roll in the separate check. The campaign retained Shalla. |

## 1417–1423

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 211 | Shalla | Inspected both pages of Shalla’s offer, accepted and kept the name. Checked the equipment slots, traits and selection in the garrison, then set her to patrol. Returning between pages exposed a drawing order bug on a patched replay. H22–H28. |
| 215–221 | Bremen | Completed the library and selected Sages Guild. Learned Cockatrices and started Raise Dead. |
| 225–229 | East, EastGranary, GuildBremen | Nottingham completed Sawmill. Paid for Builders Hall and then Granary. Switched to Library. Bremen finished Sages Guild and started University. |
| 235–236 | Triad, Marshal236 | Started Sages Guild at Nottingham after Library. Research moved to Transmute. Conjunction of Sorcery started. Inspected Armies and selected Shuri, the Paladins and Shalla in Alderkeep. E11. |
| 236–237 | AtTower, PathEast | Split off the two riders and Paladins. Declined the original Death Knight fight north of Alderkeep and a Great Wyrm in an Abandoned Keep. Crossed the east river. |
| 238 | Spoils238 | Entered a Fallen Temple at (39, 43) with four Skeleton units and Shadow Demons. Inspected all five unit types. Cast True Light, shot the flyers, moved the riders, cast Star Fires and fought in melee. Shalla fell. Shuri died during the final exchanges on Auto. The Paladins won, gaining one fame. Collected 143 mana and 6 gold. Balances went from 493 to 636 and 491 to 497. B43–B69. |
| 239–246 | Won | Ordered the Paladins to guard the site. Declined two veteran Bowmen for 150 gold with only one spare food. Learned Transmute and chose True Sight. The blue conjunction ended. H29, E12. |
| 249–250 | Nottingham | Learned True Sight. Spell of Mastery appeared as a 60,000 RP choice. Picked Nature’s Cures as the cities build research capacity. Nottingham completed Sages Guild. Bought Foresters Guild for 800 gold, increased farming and started University. |
| 253–260 | Prayers | Liverpool completed Wizards Guild and moved to Shrine then Temple. Bremen finished University and began Alchemists Guild. Learned Nature’s Cures and chose Prayer. |
| 265–277 | Mithril | Surveyors discovered Mithril Ore near Liverpool. Started Parthenon after Temple. Learned Prayer and picked Heavenly Light. Bremen completed Alchemists Guild. E13. |

## 1423–1430

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 277–279 | Bremen | Started Wizards Guild. Nottingham finished University and began Alchemists Guild. Liverpool’s Parthenon led to Cathedral. Learned Heavenly Light and studied Disjunction. |
| 288–301 | Research | Switched to Basilisk at 288 and Elemental Armor at 299. Began Wizards Guild in Nottingham at 296 and Foresters Guild after Liverpool's Cathedral at 301. |
| 304–307 | Mana Short | All power dried up. Research continued through city buildings. Ordered Settlers in Liverpool, rushed Bremen’s Wizards Guild for 1,094 gold and started Shrine. E14–E15, M09. |
| 308 | Eastmarch, Pass | Learned Elemental Armor and picked Petrify. Surveyed settlement sites. Sent Liverpool’s first Settlers toward the pass at (35, 43), a productive site with room for 20,000 people. |
| 309–310 | Fallen310 | Lost Bremen at (26, 50) without a warning. Inspected two adjacent Raider companies. Sent the new Settlers to (32, 52), ordered Magicians at Liverpool and Paladins at Alderkeep. Replaying Pass confirmed the loss and the new report. W08, A15, U08–U09. |
| 311–313 | Guard, Defend, Borders, Sentinel | Spent 439 gold to rush the Paladins. Mana Short ended on 312. Posted both new units to guard their cities and switched production to Trade Goods. C45–C46, E16, U10. |
| 314–315 | FirstHill, Hastings, Lowland, Orchard | Founded Hastings and a second outpost in the south. The suggested name was Bremen again, six columns east and two rows south of the original. Cast Dark Rituals on Liverpool. C47–C49. |
| 315–321 | Light, Radiance | Cast Heavenly Light over Alderkeep. The old sky cut across the valley. Learned Petrify, chose Create Artifact, saw Hastings grow into a hamlet. S22–S23. |
| 324–332 | TurnWest, Rider, Journey | Lost Hastings. The replay identified Raiders. Bremen grew into a hamlet. Sent the Paladins after the raiders, then to garrison Nottingham. W09. |
| 332–333 | NottinghamWatch, Invest | Spent 639 gold on the Wizards Guild, moved the queue to Shrine. Learned Create Artifact and selected Stone Giant. |
| 333–346 | Jeweller, Armor | Ordered Plate of Invulnerability with Defense +2 and Invulnerability for 1,600 mana. Nottingham completed Shrine, then Temple, and started Parthenon. Learned Stone Giant and chose Lionheart. I37–I41. |
| 346–358 | NewHall, Wood | Rushed Builders Hall and Sawmill in the new Bremen. Finished Granary, purchased Foresters Guild. Learned Lionheart and began Righteousness. |
| 359–362 | Harvest, Legion | Good Moon started, then Nottingham’s Parthenon and Bremen’s Foresters Guild finished. Moved to Cathedral and Library. Hired two Lizardmen Halberdier companies for 160 gold. E17–E18, H30, C50, U11. |
| 362–366 | Beyond, Fords, West, Delta | Dispatched the two new companies with Paladins after the Magicians. Learned Righteousness and began Ice Storm. Switched from Library to Spearmen in Bremen as the opposing company moved around our field army. |
| 367 | LastStand, StandFast | Restored Library after raising the Spearmen. Raiders attacked. Inspected both units and cast Cracks Call twice. The Magicians killed five of the eight defenders, then the last three after I moved forward. Two buildings destroyed in the report. The raiders razed the second Bremen. The spell succeeded on an independent recheck. B70–B79, W10. |
| 368–371 | Front, Defiance, MarchHome | Good Moon ended. The loss of food disbanded the capital’s last Swordsmen. Reassigned farmers to bring the surplus to six, ordered Magicians at Alderkeep and sent the field army home. E19, W11, C51. |

## 1431–1441

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 373–374 | FinalPlate | The field army returned to Alderkeep. Finished the plate, paid 20 mana to send it to Brax across the sea and inspected the equipped item. I42–I47. |
| 376–377 | North, HighPass, Spire | Learned Ice Storm and chose Summon Champion. Returned the capital to Trade Goods after raising a third company of Magicians. Left one there and sent the other two with Paladins and two Lizardmen Halberdiers to the site of the first army’s defeat. |
| 378 | Home | Reentered the Fallen Temple north of Alderkeep, checked both armies, cast Prayer, fired at Death Knights, advanced, then cast Fireball on Ghouls with the Magicians. Used Auto to finish the fight. Lost all five companies. The recheck identified a hidden notice and an omitted casualty when one company rose as undead. B80–B100. |
| 379–385 | Rescue, Deep | Paladins at Nottingham defeated Magicians on three separate raids. Cast Cracks Call. On the third defense it failed and I finished with Auto. Cathedral complete, began Miners Guild. B101–B104, C52–C53. |
| 389–405 | Oracle, Champion | Finished the guild, set Trade Goods, cast Summon Champion and researched Altar of Battle and Holy Word. Pirates took 889 gold. E20. |
| 406 | Stryke, Chant, Ceremony | Recruited Deth Stryke, checked both pages and put him on patrol. Started Altar of Battle. Nottingham held off two more attacks in succession. A separate summon produced Sir Harold. H31–H37, B105–B108. |
| 411–413 | Gunther, Reclaimed | Hired Gunther for 100 gold. Cast Altar of Battle and Dark Rituals at Nottingham, checked the capital and its two active enchantments. The river’s dotted highlights were also visible in the HD treatment. C54–C56, H38, S24–S26. |
| 419–458 | Seer, Clarity | Learned Holy Word and Nature Awareness, saw Deth and Gunther promoted and reviewed repeated city growth notices. Started casting Nature Awareness. |
| 463–471 | Ranges, Eye | Paid 300 gold for veteran Nomad Rangers. Inspected them in the garrison and posted them to guard Alderkeep. Learned Holy Arms and began Consecration. H39–H40. |
| 474 | Wide, Progress | Nature Awareness revealed both planes. Compared world, atlas, Astrologer and Historian. Tauron was far ahead in power. Adjusted the Magic allocation to keep some income while studying. The loaded map had lost Myrror’s palette on every view. S27–S29, A16–A19, W12–W14. |
| 478–486 | Decline, Tumu, Increase | Declined the Staff Of Confusion at 3,500 gold. Hired Tumu for 150 and put him on patrol. A Population Boom was announced at Braunschweig, a foreign capital. H41, I48–I49, E21. |
| 494–497 | Wand | The boom ended. Learned Consecration and started Colossus. Bought the Wand of Arcanus for 750, put it in the first vault slot and inspected it there. E22, I50–I53. |

## 1442–1444

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 507–508 | Stones, Feat | Bought Sword of Medusa and Bloodmail in successive turns. Equipped both on Deth and verified all eight powers. I54–I58. Began saving gold for alchemy. Subsequent shop offers are captured before declining. |
| 525–535 | Scarlet, Bright | Learned Colossus, chose Life Force and saw a second Conjunction of Chaos start and end. E24–E25. |

## 1445–1461

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 545–575 | Rock | Tumu advanced. Learned Life Force on 556 and picked Earth Gate. An earthquake at Glendale on 575 reported zero casualties and zero buildings destroyed. H42, S30, E26. |
| 591 | Masterwork | Learned Earth Gate and opened the last research choice. Started Spell of Mastery with a 60,000 research requirement. The displayed casting price with this wizard’s other spells known was 39,285 mana. S31–S33. |
| 597–604 | Moonrise | Good Moon began and ended. E27–E28. |
| 605–707 | GoldMine | Promotions for Tumu, Deth Stryke, Gunther and Brax. Declined Sword of Pendulum, Silvermail and Helm of the Tides. A separate purchase replay checked the vault. Gold ore appeared at Nottingham on 681. H43–H48, I59–I64, E29. |
| 708–710 | Alliance, Dock, Trireme, Flagship | A diplomatic marriage brought the coastal High Men settlement of Denislin with 6,090 people into the empire. The treasury held 20,021 gold. Rushed Shipwrights Guild for 400 gold and a Trireme for 240. Tested transport help and the city list. E30, C57–C67, U12–U16. |
| 710–712 | Anchor, Ashores, Ferry, Aboard | Sailed out, hired Spearmen for 40 and embarked them. Checked the final move of a boarding passenger against the ship’s remaining moves. Fixed the stack calculation and rechecked boarding. The passengers landed at (56,58) and the Trireme patrolled at (57,59). W15–W21, C68–C69, H49. |
| 713–720 | Shipyards, Trade, Shelves, Sages, Scholars, Income, Alchemist | Built Builders Hall, Sawmill, Ship Yard, Smithy, Marketplace, Library, Sages Guild and University at Denislin. Inspected Galley, used help on both lists and returned to Trade Goods. Converted 14,784 gold into 7,392 mana. C70–C86, M10–M11. |
| 722 | BShan, Banner | Hired B’Shan for 100 gold. Checked the Noble income of 10 gold per turn, the naming prompt, equipment and ability pages. H50–H52, U17–U20. |
| 733–740 | ScarletSky, NormalSky | Third Conjunction of Chaos and its end. E31–E32. |

## 1461–1477

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 742–785 | Guard | B’Shan became Myrmidon, then Captain. Declined one Lizardmen Halberdier company after checking Negate First Strike. Tumu reached Lord. H53–H56, U21. |
| 787 | Stolen, Reserve787 | Pirates took 3,461 gold. Converted 4,029 of the remaining gold to 2,014 mana. E33, M12–M13. |
| 790–791 | Wyverns, Airborne, Grounded | Hired Veteran Orc Wyvern Riders for 500 gold. Inspected Poison Touch. Flew to the Fallen Temple and cast Holy Word for 60 mana. The first exchange left our company with 4 of 20 hit points. The Death Knights destroyed it in the next exchange. No fame change. H57, U22–U24, W22–W24, B109–B133. |
| 791, separate check | Airborne | Replayed the encounter and cast Web instead. The initial animation ended and the persistent web displayed 12 strength on the same knights. Lost the battle before seeing a second round. A model test checked the strength falling to 3 and then clearing. B134–B138. |
| 809–831 | Shaman, Reserve831 | Passed on Hacker, Ray of Light and a Halfling Shamans offer. Inspected Lucky, Purify and Healer. Converted 4,179 gold to 2,089 mana. I65–I66, H58, U25–U27, M14–M15. |
| 841–881 | Felled, DarkMoon | Disjunction cleared world enchantments. B’Shan reached Commander. Declined Tree Tamer. Deth Stryke and Gunther reached Grand Lord. Bad Moon began on 874 and ended on 881. City growth followed immediately, so the attempted conversion after the notice never opened. E34–E36, H59–H61, I67. |
| 906 | Pikes, Reserve906 | Declined three Nomad Pikemen for 480 after reading both traits. Converted 8,930 gold to 4,465 mana. H62, U28–U29, M16–M17. |
| 910–926 | Tlaloc | Repeated defensive victories against Tlaloc every two turns. Two replays confirmed zero reported losses and unchanged fame. The cause of the repeated attacks is still open. B139–B140. |
| 922–935 | Tremors | B’Shan reached Champion. Earthquake in Golcanar destroyed four buildings. Declined Plate Mail of Movement. A meteor struck Rotwood with zero reported losses. H63, E37–E38, I68. |

## 1479–1487

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 955–997 | Shores, Reserve997 | Declined Staff of Horus and Trinket of Strength. Pirates took 4,954 gold. Converted 6,075 of the remaining 6,671 to 3,037 mana. I69–I70, E39, M18–M19. |
| 1006–1030 | LastMoon | Deth Stryke and Gunther reached Super Hero. The second Good Moon ran from 1013 to 1024. B’Shan reached Lord and Brax became a Demigod. H64–H67, E40–E41. |
| 1044–1052 | HarvestMoon | Third Bad Moon. A population boom in Rife began on 1051, one turn before the moon waned. Rechecked the event using that save. E42–E44. |

## 1488–1493

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 1058 | Quiescent, Reserve1058 | The population boom in Rife ended. Converted 7,639 gold into 3,819 mana. E45. |
| 1069 | FinalStudy | The last spell had 59,940 of 60,000 research points. This save crosses the final research threshold during normal turn resolution. |
| 1070 | LearnedLast, MasteryCost, Charged | Learned Spell of Mastery. Inspected the spellbook, its cost and help, then started casting. Redistributed power from 24/54/22 to 29/0/71. The tower warning played immediately. The first payment toward 39,285 mana would come on the next turn. S34–S38, F01–F04. Replayed discovery and casting separately from FinalStudy. |
| 1071 | Recheck only | A plague struck Fell Gorge in the separate apex process. E46 records that variation. |
| 1084–1092 | Crescent, Midpoint | Third Good Moon. Tumu became a Super Hero on 1085. Watched the remaining cost track payments. H68, E47–E48, S39. |
| 1096–1120 | ShamansOrc, CastingSafe, Reserve1120 | Declined Elite High Men Pikemen for 480 and two Orc Shamans for 300. Opened the spellbook with 5,764 mana committed. Answered No to abort and verified the cast continued. Converted 8,140 gold into 4,070 mana. H69–H70, S40–S42. |

## 1495–1501

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 1142 | Dissent | Speger rebelled and became neutral. E49. |
| 1165 | Omen | A Great Meteor struck Oxenaak. Compared Before-1161-15303 and Before-1171-15461. The city lost 13,000 people and 15 buildings. The old message counted thousands as individual residents. Corrected the count and checked the case with no losses. E50–E51. |
| 1172–1178 | Delved, Reserve1175, Bow | B’Shan became Grand Lord. The Liverpool mine at (35,51) depleted on 1175. The message lost its mineral name because the game cleared the tile before reading it. Preserved the removed Mithril Ore for the message. Converted 7,395 gold into 3,697 mana and declined Orc Bowmen. H71–H72, E52. |
| 1200–1211 | Shadow, Fallow, Reserve1211 | Fourth Bad Moon. Declined Nomad Spearmen for 90 on 1206. When the moon waned, converted 5,186 gold into 2,593 mana. E53–E54, H73. |

## 1502–1512

| HUD turn | Save or event | What happened |
| --- | --- | --- |
| 1228–1237 | Cabals, Ministers | Repelled Tlaloc twice. Declined Elite Orc Magicians for 360, two High Men Priests for 400 and the Mail of Pobox for 1,400. Checked Fireball charges, Missile Immunity and Elemental Armor. Fixed right-click lookups that used decorated names. B141, H74–H75, U33–U35, I71. |
| 1282 | FundedMastery | 11,857 mana with a net gain of 13 per turn covered the remaining 11,482. Casting skill still limited the pace. W27. |
| 1291–1295 | Townsfolk, Scouts | A meteor at Creymona 1 killed 9,000 inhabitants, destroyed nine buildings and spared all units. Inspected two Nomad Rangers for 480 and declined. E55, H76, U36. |
| 1300–1305 | Posen, Mounts | Repelled Tlaloc. Iron Ore at (45,79) disappeared between Before-1301-17471 and Posen. Declined Veteran Orc Cavalry for 100. Corrected the unit name. B142, E56, H77. |
| 1322–1337 | NomadPriests, Thicket | B’Shan became a Super Hero. Declined Elite Nomad Priests for 300 and High Elf Halberdiers for 120. Checked the To Hit bonus help. Repelled Tlaloc again. H78–H80, U37–U39, B142. |
| 1341–1351 | Minted, Lucky | Gold Ore appeared near Liverpool. Inspected Halfling Slingers for 250 and declined. Repelled the last two attacks on 1349 and 1351. E57, H81, U40, B142. |
| 1354 | Penultimate | 39,001 of 39,285 mana committed and 1,595 in reserve. W28. |
| 1355 | Vigil | 39,162 committed, 1,447 in reserve. Reopened the book with one turn left. Advanced normally. W29, S43. |
| 1356 | December 1512 | Payment of 123 and net income of 13 left 1,337 mana. Won by Spell of Mastery. Watched both rivals, the portal, the worlds and the coronation through the final fade. The four remaining cities were Alderkeep, Liverpool, Nottingham and Denislin. Treasury 20,102 gold. F05–F25. |

## Endpoint and follow-up runs

The continuous run is **quest**, from command 000000 through 018568 inclusive. The 18,569 command records include waits, input and captures. Command 018542 enters `game.doSpellOfMasteryVictory`, 018566 is in the closing sequence and 018568 records `ended: true`. There was no save reload or replacement of the running executable during the campaign. The direct HD start exits after the ending.

**lastlight** replayed the final payments from Penultimate and saved VigilHD using the revised save format. **endproof** loaded that turn-1355 save and ran the final turn and ending again. This time the load route returned to the main menu at command 000171. F26–F28 compare filtering of the animated globe. P04–P09 and N01 onward follow the postgame menu and additional new-game checks. These are independent tests, outside the 1,356-turn campaign.

**heraldry**, **catalogue**, **aether** and **mirrorland** exercised setup branches including spell selection, backtracking, a normal Arcanus start and a Myrran start. For the latter I chose Myrran, eight Sorcery books, Draconians and purple. The new capital was Doomcastle. The Kingdom save lets later checks compare the same local map and river. **yielding** tested the turn-368 economy again with zero tax to expose the grayscale shortfall display. That tax change only affected the replay.

**drills** and **muster** returned to the first turn of separate HD starts. Selecting Spell during Training produced a blank book, although Info already explained the lack of active effects. After updating the book I closed it, finished the practice battle with Auto, paged through Merlin's regular book and returned to the world. Comparing `muster/out/000001.json`, `000006.json` and `000009.json` showed the same captured state apart from step, requested action and elapsed ticks. B145–B151, W34–W35, S45–S46.

**Checkpoint labels.** The campaign made 523 save writes. Nine labels were reused, leaving 514 files for `quest`. The first writes of Academy (21), Pass (32), BuyGuild (58), Parthenon (120), Income (152), Oracle (168), Shores (187), Spire (279) and Guard (310) no longer have separate save files. The earlier commands and screenshots remain. Verify the HUD turn in `dist/Playtest/checkpoints.tsv`. The updated controller refuses duplicate saves.
