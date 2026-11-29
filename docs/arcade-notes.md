# Arcade reference notes (task T0.1)

Primary source: the annotated Space Invaders (Taito/Midway, 1978, Intel 8080)
disassembly at <https://www.computerarcheology.com/Arcade/SpaceInvaders/Code.html>
(also `RAMUse.html`). Addresses below are ROM addresses on that page.

What is taken from the original: the game's rules, timings and short tables
(listed below), and the **1:1 sprite bitmaps** in `internal/game/sprites.go`
(invaders, cannon, mystery ship, shields, bombs and explosions), decoded from the
ROM bytes on that page and transposed (the ROM stores them as vertical strips).
The smaller sprite tiers in `internal/gfx` are drawn by hand. No program code or
sound is taken from the ROM.

Status: **partially verified** (see the end for what is still open).

## Verified

| Topic | Fact | Source address |
|---|---|---|
| Alien points | bottom 2 rows 10, middle 20, top 30 (see note 1) | `AlienScores` 1DA0-1DA2 |
| Saucer scores | possible values 50, 100, 150, 300 | 1D4C |
| Saucer score selection | a 16-entry table `10 05 05 10 15 10 10 05 30 10 10 10 05 15 10 05` (BCD, tens: 100,50,50,100,150,100,100,50,**300**,100,100,100,50,150,100,50). A pointer advances **each time the player's shot ends** (explodes) and wraps back to index 0 after 15 entries because of a bug (entry 16 is never used). The score is read from the pointer when the saucer is hit | 1D54, 0447-0453 |
| Saucer direction | decided by bit 0 of the shot counter when the saucer starts: odd -> left to right (dx +2), even -> right to left (dx -2) | 0462-0475 |
| Saucer timing | a countdown from 0x0600 (1536) game loops (about 25.6 s at 60 Hz); only counts while the aliens' reference position is lower than the first rack's start (>= first descent) | 0913-092D |
| Saucer spawn rule | not launched if fewer than 8 aliens remain | 069E-06A3 |
| Extra ship | at 1500 points (DIP switch alternative 1000), awarded once | 0935-094F |
| Wave start heights | first wave `0x78`; waves 2-9: `60 50 48 48 48 40 40 40`; wave 10 restarts at `60` (Y coordinate of the formation reference alien; lower value = lower on screen is to be confirmed against the coordinate system when implementing) | 1DA3-1DAA |
| Alien fire reload | based on the high byte of the score (BCD): <= 02 -> 0x30; <= 10 -> 0x10; <= 20 -> 0x0B; <= 30 -> 0x08; above -> 0x07. A new shot is only started if the other shots' step counts exceed this rate | 1AA1-1AA5, 1CB8, 0563-05B7 |
| Bomb types | three: rolling (targets the player's column specifically), plunger and squiggly (use a firing-column table). Each has 4 animation frames | 0476, 04B6, 1CD0-1CF9 |
| Max bombs | at most one of each type -> 3 | structure at 2035/2045/2055 |
| Plunger rule | the plunger shot is disabled when only one alien is left | 04B7-0508 |
| Shot pacing | the three shots are processed on separate interrupt ticks (task-timer rotation 2/1/0), which slows each of them | 0476 comment |
| Shields | bitmap 16 wide x 22 tall (shape in `ShieldImage`) | 1D20-1D4B |
| Sprite sizes | invaders 8 px tall; widths squid 8, crab 11, octopus 12; player 13x8 (bytes are vertical strips, so ASCII art on the source page is rotated 90 degrees: transpose it when redrawing) | 1BA0-1CF9 |
| Player/alien explosion sprites | exist as 16-byte/8-byte strips | 1CC0, 1C91, 1CDC |

Note 1: the source comments label 10 = "Bottom 2 rows", 20 = "Middle row",
30 = "Highest row". Together with the 5-row formation this gives 1 squid row
(30), 2 crab rows (20), 2 octopus rows (10), the arcade's well-known layout.
The crab-rows count (2 vs 1 "middle row") is to be confirmed when T2.1 extracts the row table.

## Corrections to the specification

1. **UFO score rule.** requirements.md/design.md describe "UFO score from the
   shot count, 23rd-shot rule". The code shows a table pointer advancing at the
   end of every player shot (not the raw shot count), wrapping at 15. The
   widely quoted "23rd shot" is a consequence of the pointer starting position
   plus when the first saucer appears. Design 4.6 is amended to implement the
   pointer exactly as above, and the "23rd shot" wording is dropped.
2. **Saucer spawn:** timer 1536 ticks, needs >= 8 aliens, as above (design only
   said "periodic timer, not when few invaders remain").

## Verified geometry and speeds (second pass)

Coordinates below are converted to this project's logical space: 224 wide x 256
tall, origin top-left, y down. Conversion from the source: display x = Xr - 0x20;
display y(top) = 256 - 8 - Yr for an 8-pixel-tall sprite (Yr counts up from the
bottom; in the source sprite bytes are vertical strips, least significant bit at
the bottom).

| Topic | Value | Source |
|---|---|---|
| Frame rate / tick | 60 Hz; each game object runs once per frame | ISR structure |
| Rack | 11 columns x 5 rows = 55 aliens; pitch 16 px horizontally and vertically; each alien drawn in a 16-pixel-wide cell | 017A-019E |
| Rack start (wave 1) | bottom-left alien cell at x=24, sprite top y=128 (Yr 0x78); rows go up in steps of 16, so the top row is at y=64 | 1B00 init block, 2009/200A |
| Row types / points | rows 0-1 (bottom): octopus "A", 12 wide, 10 pts; rows 2-3: crab "B", 11 wide, 20 pts; row 4 (top): squid "C", 8 wide, 30 pts. Sprite offset in the 16-px cell: A 2, B 3, C 4 | 097C-0987, 1C00-1C5F |
| Alien update rate | exactly **one alien per frame**; a full rack sweep takes (live aliens) frames; after the sweep the reference alien moves and the animation frame toggles (confirms design 4.4) | 0141-01BE |
| Rack movement | moves right +2 px per sweep, left -2; **+3 right when exactly one alien is left** | 00C1-00C7, 1597 comment |
| Edge / drop | when any alien pixel touches the edge line (display column about 9 on the left, 213 on the right) the rack reverses and drops **8 px** | 1597-15D1 |
| Game over by landing | alien reaching the player's row kills the player (the game ends) | 016A-016D |
| Player | sprite 13x8 at y=216 (top); starts at the left; left x range 16..185; speed **1 px per tick** | 038E, 0381, 1B18 |
| Player shot | 1 px wide, 4 px tall; spawns at player x + 8 (centre); moves **4 px per tick** upward | 03FC, 1B2C, 1C90 |
| Player shot end | blows up at the top, on hitting a shield or another bullet; explosion lasts a few ticks (timer 0x10) | 03D1-0447 |
| Alien shot speed | **4 px per step, 5 when 8 or fewer aliens remain**; the three shot types are processed on separate ticks in rotation | 05E5-05ED, 08D8-08E0 |
| Alien shot spawn | below the lowest live alien of the chosen column: shot x = alien x + 7 (centre), y 10 below | 05A9-05B4 |
| Rolling shot | targets the column directly above the player (clamped to column 11) | 061B-062C |
| Column table | `01 07 01 01 01 04 0B 01 06 03 01 01 0B 09 02 08 02 0B 04 07 0A` (columns 1..11); plunger uses indices 0-15, squiggly 6-20, tables wrap | 1D00-1D14 |
| Shot found no alien | if the chosen column has no live alien the attempt is dropped | 05A8 |
| Fire permission | `enableAlienFire`; after the player dies it is off for 0x30 (48) ticks | 029E-02A6 |
| Reload check | a new shot starts only if the step counts of the other two shots exceed the reload rate | 057C-0595 |
| Player explosion | alternates two sprites, changes every 5 ticks | 02A7 |
| Aliens killed | the killed alien shows an explosion sprite for a few ticks; sprites 1CC0 | 3096 |

## Still open (non-blocking; will be approximated and tuned by play)

- Exact explosion durations for aliens and the player (design uses small constants).
- Alien-shot tick rotation: modelled as each shot moving on its own phase of a
  3-tick cycle; to be compared with real play footage.
- Player-shot-vs-alien-shot collision rule (arcade: bullets destroy each other
  with some probability by pixel overlap; we use pixel overlap only).

## Deliberate deviations and tuning (owner feedback, 2026-11-28)

- **Bomb speed:** the arcade moves each bomb 4 px every 3 ticks (each of the three
  types on its own tick of a 3-tick cycle). That felt too fast in the terminal, so
  `BombStepTicks` is 4 (4 px every 4 ticks, 25 % slower, same stagger). Set it to 3
  for the arcade value.
- **Mystery ship speed:** the saucer shares the squiggly bomb's object handler, so it
  moves 2 px every 3 ticks (about 4.6 s to cross the screen), not 2 px per tick.
  This one is arcade-faithful (`SaucerStepTicks = 3`).

## Sound (feature 001-sound)

### How the arcade makes sound

The arcade has no sound chip and no sampled audio. Each effect is a separate
analog circuit on the sound board, switched on and off by single bits on two
output ports. The program only decides *when* a sound plays; how it sounds is
entirely in the hardware. Port bits as used by the code (source addresses as
above):

| Port | Bit | Effect | When the code sets it | Source |
|---|---|---|---|---|
| 3 | 0x01 | Mystery ship | re-triggered every pass while the ship is on screen and not hit (the comment suspects the re-trigger causes the warble) | 1804-1812 |
| 3 | 0x02 | Player shot | held on for as long as the player's shot is active | 172C-173B |
| 3 | 0x04 | Player hit | when the cannon is hit | 0844-0846 |
| 3 | 0x08 | Invader hit | when an invader is destroyed (not in demo mode) | 0A67-0A69 |
| 3 | 0x10 | Extra ship | when the extra ship is awarded, for a timer of 0xFF passes | 0972-0979, 17AA-17B1 |
| 5 | 0x01-0x08 | Fleet march, four tones | one bit at a time, rotating 1 -> 2 -> 4 -> 8 -> 1 | 1792-17A5 |
| 5 | 0x10 | Mystery ship hit | at the start of the ship's explosion | 074B-0753 |
| 5 | 0x20 | (cocktail-cabinet screen flip, not a sound) | | 031D |

The **fleet march has its own timer**, independent of the rack's movement: a
countdown reloaded from a delay table chosen by the number of invaders left
(first entry whose count is at or below the actual number):

| Invaders >= | 50 | 43 | 36 | 28 | 22 | 17 | 13 | 10 | 8 | 7 | 6 | 5 | 4 | 3 | 2 | 1 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Ticks per note | 52 | 46 | 39 | 34 | 28 | 24 | 21 | 19 | 16 | 14 | 13 | 12 | 11 | 9 | 7 | 5 |

(tables at 1A11 and 1A21). The source notes that 52 ticks is "almost in sync"
with the 55-tick sweep of a full rack, so the march and the steps drift apart
slightly. Each tone is held for 4 ticks (`fleetSndHold`).

### What the clone does

The clone cannot reuse any of this: there is no analog circuit to drive. Every
effect is **synthesised in code** (`internal/audio/effects.go`) from square,
pulse, triangle and noise waveforms with sweeps and envelopes, by ear, to
resemble the arcade's sounds. No recordings are used. The trigger points follow
the arcade where it was practical:

| Effect | Arcade | Clone | Same? |
|---|---|---|---|
| Fleet march | own timer from the delay table above | one note per completed rack sweep (`EvFleetStep`) | **No**, see below |
| Player shot | held while the shot flies | fixed 130 ms "pew" when the shot is fired | Trigger yes, length no |
| Invader hit | on each kill | on each kill (110 ms) | Yes |
| Player hit | on the hit | on the hit, 1.6 s explosion (lengthened after play-testing) | Yes |
| Mystery ship | while on screen and not hit | loop while flying, stops when hit or gone | Yes |
| Mystery ship hit | start of its explosion | when it is hit (450 ms) | Yes |
| Extra ship | when awarded | when awarded (four rising notes) | Yes |

**Known deviation, fleet march tempo.** The clone plays a march note each time
the rack completes a sweep, which takes as many ticks as there are invaders.
That matches the arcade with a full rack (55 vs 52 ticks) but drifts as the rack
thins out. With 10 invaders the clone plays a note every 10 ticks (arcade: 19),
and with one invader it plays one every tick (arcade: 5), so the end of a wave
sounds up to five times faster than the original, and each 90 ms note is cut
off by the next one (march notes replace each other). Driving the march from the arcade's delay table would fix this; it
is not done yet.
