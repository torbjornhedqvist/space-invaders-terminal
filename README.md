# space-invaders-terminal

A terminal clone of the 1978 arcade game Space Invaders (Tomohiro Nishikado,
Taito) for Linux terminals, written in Go with
[tcell](https://github.com/gdamore/tcell). Unofficial fan project, not
affiliated with or endorsed by Taito. Space Invaders is a trademark of Taito
Corporation.

The full-size (1:1) sprites in `internal/game/sprites.go`, also used for
collision detection, reproduce the arcade's original bitmaps; they were decoded
from the annotated disassembly listed in `docs/arcade-notes.md`. The smaller
sprite sizes are drawn by hand. The code is original, the sounds are
synthesised imitations, and no other ROM content is included.

Status: playable, under development.

## Install

```bash
go install github.com/torbjornhedqvist/space-invaders-terminal/cmd/space-invaders@latest
space-invaders
```

## Run from a checkout

```bash
go run ./cmd/space-invaders
# or
go build -o space-invaders ./cmd/space-invaders && ./space-invaders
```

Needs a terminal of at least **120 x 50** characters and a font with the Unicode
half-block characters (any modern monospace font). The sprites grow with the window in four steps (120x50, 120x66, 168x98, 224x130 and up). Resize the window at any time;
the game pauses itself if the terminal becomes too small.

## Controls

| Key | Action |
|---|---|
| Left / Right, A / D | move |
| Space, Up, W | fire (hold to keep firing) |
| P | pause |
| Q | quit (asks for confirmation during play) |
| Ctrl-C | quit immediately |

Most terminals do not report key releases. Terminals that implement the
[kitty keyboard protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/)
(Windows Terminal, including under WSL, kitty, WezTerm, foot, Alacritty,
Ghostty, iTerm2) do, and the game then uses exact key state: the cannon moves
while the key is held and stops when it is released. The top-right corner shows
`input: exact` once this is active (after your first key press). In other
terminals (GNOME Terminal, Konsole, xterm) it shows `input: timed`: a key counts
as held for a short time after each auto-repeat event, and movement stutters
briefly after the first press because of the operating system's keyboard repeat
delay (shorten it in your OS keyboard settings to improve this).

`go run ./cmd/keyprobe` prints the raw bytes your terminal sends for keys; use
it to check what your terminal supports.

## Sound

The game synthesises arcade-style sound effects (fleet march, shot, explosions,
mystery ship, extra life). They **imitate** the original analog effects; there
are no recordings. Sound is played through an external program, so install one
of `pacat`/`paplay` (package `pulseaudio-utils`) or `aplay` (`alsa-utils`):

```bash
sudo apt install pulseaudio-utils      # Debian, Ubuntu, WSL2 with WSLg
```

Without a player the game works as before and rings the terminal bell; the title
screen tells you when no player was found. `--sound-test` plays every effect once.
Under WSL2 the sound goes through WSLg's PulseAudio server (`PULSE_SERVER`).

If the audio player dies or stalls mid-game it is restarted automatically (up to
5 times a minute); after that the game falls back to the bell. Set
`SPACE_INVADERS_LOG=/tmp/si.log` to record why sound failed.

### WSL2: sound stops or lags

WSLg forwards audio to Windows over its own bridge. It adds a variable delay
(roughly 0.3-1 s, outside the game's control) and the bridge sometimes drops;
WSLg's log `/mnt/wslg/pulseaudio.log` then shows `rdp-sink ... send failed`.
While it is down, sound is lost without any error, so the game cannot notice.
To restore it:

1. Check with `space-invaders --sound-test`; if that is silent too, the bridge is down.
2. From Windows (PowerShell or cmd): `wsl --shutdown`, then reopen the terminal.
3. If it keeps happening, `wsl --update` installs a newer WSLg.

## Options

```
--ascii      plain ASCII instead of Unicode half blocks (automatic if the locale is not UTF-8)
--no-color   monochrome (NO_COLOR is honoured too)
--mute       disable all sound, including the terminal bell
--volume N   sound volume 0-100 (default 50)
--sound-test play every sound effect once and exit
--version
```

The high score is stored in `$XDG_DATA_HOME/space-invaders/highscore`
(default `~/.local/share/space-invaders/highscore`).

## Development

```bash
go test -race -cover ./...
```

`internal/game` holds the deterministic rules and does not import any terminal
or graphics package; see `docs/arcade-notes.md` for the arcade constants it uses
and where they come from.

## Licence

MIT, see [LICENSE](LICENSE).
