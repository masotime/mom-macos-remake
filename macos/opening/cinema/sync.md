# Opening cue sheet

The opening lasts **71.833 seconds**. One picture spans four ticks of the
120 Hz score, two game updates and 1,470 stereo samples at 44.1 kHz.
All frame numbers here start at zero. Shot numbers start at one.

## What sets the pace

The first HD cut assigned five pictures to every one of the 330 archive
exposures. That put the march at 9.50 s and ended the film at 55.00 s.
The local Classic 1.31 score still had 14.325 s to play before the last
note ended. Stretching that cut uniformly to 71.833 s would put the march
at 12.41 s, still about eight seconds early.

To locate the missing time, we measured the original executable against
its first MIDI note using a temporary [DOSBox timing reference](https://github.com/libretro/dosbox-svn/tree/cde336e86fb71a036a560912f6fa19aa6aa3ac41).
We sampled the video output at the emulated display rate, matched it to
the local archive frames, and compared picture changes against MIDI events
on the same emulated clock. The measurements include the fades and holds
on the two logos and the castle. The Mac game plays natively.

| Landmark | Classic at 3,500 cycles | Classic at 15,001 cycles | HD |
| --- | ---: | ---: | ---: |
| First logo reaches full brightness | 2.84 s | 2.85 s | 2.80 s |
| Second logo reaches full brightness | 9.17 s | 9.19 s | 9.17 s |
| Castle and title at full brightness | 17.31 s | 17.25 s | 17.20 s |
| Ridge | 20.66 s | 20.55 s | 20.53 s |
| Challenge | 23.97 s | 23.76 s | 23.97 s |
| Balcony | 28.39 s | 28.08 s | 28.30 s |
| Reply | 34.00 s | 33.59 s | 34.13 s |
| Threat | 38.29 s | 37.77 s | 38.30 s |
| Turret | 43.86 s | 43.23 s | 43.80 s |
| Invocation | 49.11 s | 48.43 s | 49.37 s |
| Ward | 55.52 s | 54.76 s | 55.40 s |
| Reaction | 60.81 s | 59.94 s | 60.60 s |
| First fireball launched | 62.92 s | 61.95 s | 62.77 s |
| Screen filled by the third fireball | 68.14 s | 67.12 s | 68.60 s |

The original picture changes with CPU speed. The HD edit keeps the observed
staging and uses nearby musical attacks for the action cuts. The last flash
lands on the final chord even though the original could reach white earlier.
The choir entrance catches the first glint of the letters partway through
their fade. The next two phrases bring them up to full brightness.

## Effect markers

The [shared edit](../../../game/magic/intro/cut.json) sets the start of each
shot and the local offsets for all Classic exposures. The [animation
markers](edit.py) are relative to each cut. The comparison viewer's cue
menu plays a second of lead-in to each selected marker.

| Event | Shot | Local frame | Film frame | Score tick | Score time |
| --- | ---: | ---: | ---: | ---: | ---: |
| Lettering catches the light | 3 | 114 | 471 | 1,883 | 15.692 s |
| Staff flares | 8 | 125 | 1,274 | 5,095 | 42.458 s |
| Rolling thunder | 9 | 15 | 1,329 | 5,316 | 44.300 s |
| Turret breaks | 9 | 51 | 1,365 | 5,460 | 45.500 s |
| Lightning meets the ward | 11 | 27 | 1,689 | 6,756 | 56.300 s |
| First flyby | 13 | 55 | 1,938 | 7,753 | 64.608 s |
| Second flyby | 13 | 111 | 1,994 | 7,975 | 66.458 s |
| Flash and final chord | 13 | 175 | 2,058 | 8,233 | 68.608 s |

Each thunder take opens with a crack and the heavier roll follows about
0.57 s later. In the two Classic captures, the second crack in shot 9
arrived 22 ms and 8 ms after the sky brightened, one exposure before the
bolt hit the turret. In HD that crack falls on the first visible branch
at 45.367 s, four pictures before the impact. On the ward the heavy roll
lands on contact. In the comparison page the first staff bolt, tower hit
and shield contact match Classic exposures 26, 10 and 7 in their shots.

The [closing effect](../../../game/magic/intro/finale.go) contains both
the scream and the three passes. Moving the whole recording would lose lip
sync by 41 frames. Crossfades in its wind leave the voice, flybys and impact
at their recorded speed. For the tested installation the strongest 20 ms
windows of the three effects landed within 24 ms of the pictures.

The last note releases at tick 8,319 (69.325 s). The synth has a further
2.5 s to decay. The [mixer](../../../game/magic/intro/score.go) checks the
length of the complete render before mixing. Only the last 120 ms fade to
digital silence. The image cools from the flash into embers and fades to
black for the transition to the menu.

## Checking the performances

Watch the [dialogue](performance.py) at normal speed. The lips close on the
consonants while the chin turns only at a change of intent. The hood follows
the crown and settles into the collar. On the balcony one hand rests on
the opposite sleeve. When the arms spread, the open cuffs hang towards the
floor and the gold braid stays on the edge.

To check the repeated head movements, we tracked the hairline, temples and
bridge of the nose on the 1440p renders. These are sums of the distances
travelled in pixels over each shot, using the median displacement of tracked
details between consecutive frames. A camera push contributes to both the
path and the distance from the starting position. Frequent head bobbing
adds much more to the path.

| Shot | Path in the first cut | Revised path | Start to finish in the revision |
| --- | ---: | ---: | ---: |
| 5 · Challenge | 133.6 | 13.2 | 11.4 |
| 7 · Answer | 31.3 | 12.2 | 11.2 |
| 8 · Threat | 177.2 | 21.8 | 19.9 |
| 10 · Invocation | 51.7 | 14.3 | 13.8 |

These are observations for these particular shots. The walk in shot 6 and
the recoil in shot 12 deliberately move the whole body. Check them separately.

## Recheck after an edit

1. Run the [shot tests](test_cinema.py). They check 18 cut and effect
   positions against the score to within half a picture. Keep each moving
   light, its reflection and the object it illuminates on the same marker.
2. [Rebuild the shots](README.md#packaging-the-shots) and package the app.
   Set `MOM_DATA` and `MOM_CINEMA_DATA` as described in the
   [playback tests](README.md#playback-and-audio). The local tests check
   cue alignment and the stereo score through 71.7 s. The voice and effect
   recordings are mono, so subtracting the channels isolates the orchestra
   even during the explosion.
3. [Export and compare](README.md#export-a-preview-with-sound). Check normal
   playback from the first logo to the menu as well as the individual
   markers. The Classic side follows the HD edit. Use the table above
   for the independent measurements of the original run.

Keep all reference frames, recordings, personal installations and previews
local. The repository stores the edit decisions, tests, renderer and silent
project renders.
