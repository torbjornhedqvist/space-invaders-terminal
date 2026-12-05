# space-invaders-terminal

A terminal clone of the 1978 arcade game Space Invaders (Tomohiro Nishikado,
Taito) for Linux terminals, written in Go with
[tcell](https://github.com/gdamore/tcell). Unofficial fan project, not
affiliated with or endorsed by Taito. Space Invaders is a trademark of Taito
Corporation.

![The game in a terminal: the mystery ship at the top, five rows of invaders, a falling bomb, four partly destroyed shields and the player's cannon above the green ground line, with score, high score, wave, lives and key hints below it](docs/screenshot.png)

The full-size (1:1) sprites in `internal/game/sprites.go`, also used for
collision detection, reproduce the arcade's original bitmaps; they were decoded
from the annotated disassembly listed in `docs/arcade-notes.md`. The smaller
sprite sizes are drawn by hand. The code is original, the sounds are
synthesised imitations, and no other ROM content is included.

Status: playable, under development.

## Install

**Ready-made binary** (Linux x86-64 or ARM64, no Go needed): download the
archive for your machine from the
[releases page](https://github.com/torbjornhedqvist/space-invaders-terminal/releases),
check it and unpack it:

```bash
version=v0.3.0
arch=amd64        # or arm64 (uname -m: x86_64 -> amd64, aarch64 -> arm64)
base=https://github.com/torbjornhedqvist/space-invaders-terminal/releases/download/$version
curl -LO "$base/space-invaders-$version-linux-$arch.tar.gz"
curl -LO "$base/SHA256SUMS"
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf "space-invaders-$version-linux-$arch.tar.gz"
./space-invaders-$version-linux-$arch/space-invaders
```

The archive also contains `space-invaders-smooth`, a launcher for smoother
movement in terminals that show `input: timed` (see
[Smooth movement](#smooth-movement-exact-and-timed-input)):
`./space-invaders-$version-linux-$arch/space-invaders-smooth`. It also
contains `config.example.yaml`, a documented file for changing the game speeds
(see [Configuration](#configuration)).

**With Go** (1.24 or newer):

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

Needs a terminal of at least **84 x 42** characters and a font with the Unicode
half-block characters (any modern monospace font). The sprites grow with the
window in four steps (84x42, 112x55, 168x81, 224x107 and up); larger windows
centre the game. Only the part of the arcade screen the game uses is shown:
the arcade's score area above the mystery ship and its lives area below the
ground line are replaced by text rows. Resize the window at any time;
the game pauses itself if the terminal becomes too small.

## Controls

| Key | Action |
|---|---|
| Left / Right, A / D | move |
| Space, Up, W | fire (hold to keep firing) |
| P | pause |
| Q | quit (asks for confirmation during play) |
| Ctrl-C | quit immediately |

### Smooth movement: exact and timed input

Most terminals do not report key releases. Terminals that implement the
[kitty keyboard protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/)
(Windows Terminal, including under WSL, kitty, WezTerm, foot, Alacritty,
Ghostty, iTerm2) do, and the game then uses exact key state: the cannon moves
while the key is held and stops when it is released. The label above the
playfield's right edge shows `input: exact` as soon as the terminal confirms
this.

Other terminals (GNOME Terminal and other VTE-based terminals, Konsole, xterm)
show `input: timed`, as do terminals behind tmux or screen. A key then counts
as held for a short time after each key event, so holding a direction relies on
the keyboard's auto-repeat. The cannon moves, pauses until auto-repeat starts
(typically 500-660 ms), then moves smoothly. To make that pause almost
disappear, shorten the auto-repeat delay while you play.

**The easy way (X11 desktops):** start the game through
[`scripts/space-invaders-smooth`](scripts/space-invaders-smooth). It saves the
current auto-repeat settings, sets a 150 ms delay, runs the game with your
options, and restores the settings when the game ends, also after Ctrl-C,
SIGTERM or closing the terminal window:

```bash
scripts/space-invaders-smooth --mute                                   # from a checkout
./space-invaders-v0.3.0-linux-amd64/space-invaders-smooth --mute       # from an unpacked release archive
```

`go install` installs only the game, not the launcher. To use the launcher
with a `go install`ed game, download it next to the game:

```bash
version=v0.3.0
bin=$(go env GOBIN); bin=${bin:-$(go env GOPATH)/bin}
curl -L -o "$bin/space-invaders-smooth" \
  "https://raw.githubusercontent.com/torbjornhedqvist/space-invaders-terminal/$version/scripts/space-invaders-smooth"
chmod +x "$bin/space-invaders-smooth"
"$bin/space-invaders-smooth"
```

It also switches auto-repeat on for the game if it was off, as some remote
desktops (for example Citrix sessions) do, and off again afterwards.
`SI_REPEAT_DELAY` and `SI_REPEAT_RATE` change the values; without an X11
display or `xset` it just starts the game. To use it from anywhere, copy it
next to the `space-invaders` binary or into a directory on your `PATH`.

**By hand:**

```bash
xset q | grep -A1 "auto repeat"   # current state, delay and rate
xset r on                         # needed if auto-repeat is off
xset r rate 150 33                # first repeat after 150 ms, then 33 per second
```

`xset` changes last until you log out. To undo them in the running session,
set your previous values again (for example `xset r rate 500 33`, plus
`xset -r` if auto-repeat was off), or use `xset r rate` for the X server's
defaults. To keep a short delay permanently, use your desktop's keyboard
settings. On a Wayland desktop `xset` has no effect; use the desktop's
keyboard settings.

Over SSH, the terminal on your own machine is the one that counts: playing on
a remote machine from Windows Terminal gives exact input, as long as tmux or
screen is not in between.

### Checking your terminal

`keyprobe` prints the raw bytes your terminal sends for each key:

```bash
go run ./cmd/keyprobe          # from a checkout, or:
go install github.com/torbjornhedqvist/space-invaders-terminal/cmd/keyprobe@latest
```

Hold the Left arrow for a second, release it, then press `q`.

- A first line `ESC[?…u` and releases shown as `…:3D`: the terminal supports
  exact input.
- Only `ESC[D` lines: timed input. The time between the first two lines is the
  auto-repeat delay that `xset r rate` shortens.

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

## Configuration

The speeds of the cannon, its missile, the bombs, the invaders and the mystery
ship can be changed with an optional YAML file. Without the file the game is
the original one.

```bash
dir="${XDG_CONFIG_HOME:-$HOME/.config}/space-invaders"   # where the game looks, see below
mkdir -p "$dir"
cp config.example.yaml "$dir/config.yaml"                # then edit it
```

With a `go install`ed game there is no example file on disk (`go install`
installs only Go programs); fetch it instead of the `cp`:

```bash
version=v0.3.0
curl -L -o "$dir/config.yaml" \
  "https://raw.githubusercontent.com/torbjornhedqvist/space-invaders-terminal/$version/config.example.yaml"
```

`config.example.yaml` (in the repository and in the release archives) lists
every setting with its default, its allowed range and a description of what a
higher or lower value does; as shipped it changes nothing. Example, for slower
bombs and a faster cannon:

```yaml
bombs:
  step_ticks: 6
player:
  speed: 2
```

- The file is `$XDG_CONFIG_HOME/space-invaders/config.yaml` if that variable
  is set (some desktops and remote sessions set it; `~/.config` is then not
  looked at), otherwise `~/.config/space-invaders/config.yaml`, or the one
  given with `--config FILE`. It is read once at start-up, so restart the game after
  editing it.
- Every key is optional. A missing file, or a missing key, means the original
  value. Values are whole numbers; the game runs 60 ticks per second on a
  224x256 pixel playfield.
- Mistakes do not stop the game. A misspelt key, a value outside its range or
  text instead of a number is reported before the game starts, the game waits
  for Enter, and that one setting keeps its original value. A file that is not
  valid YAML is ignored as a whole. If `--config` names a file that does not
  exist, the game exits with status 2.
- The high score is shared between all settings, so scores from a changed game
  are not comparable with scores from the original game.

## Options

```
--ascii      plain ASCII instead of Unicode half blocks (automatic if the locale is not UTF-8)
--no-color   monochrome (NO_COLOR is honoured too)
--mute       disable all sound, including the terminal bell
--volume N   sound volume 0-100 (default 50)
--config F   read the game speeds from the YAML file F (see Configuration)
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
or graphics package; `internal/config` reads and checks the speed file (the only
package that imports the YAML library); see `docs/arcade-notes.md` for the arcade constants it uses
and where they come from.

**Releasing:** push a tag such as `v0.2.0`
(`git tag -a v0.2.0 -m "space-invaders v0.2.0" && git push origin v0.2.0`). The
release workflow runs the checks, builds the archives with
`scripts/build-release.sh` (which can also be run locally) and publishes them
as a GitHub release.

`go build -tags robustcheck ./cmd/space-invaders` builds a test binary in which
`SPACE_INVADERS_TEST_PANIC=1` makes the game panic shortly after start-up, to
check that the terminal is restored. Normal builds do not contain this hook.

## Performance

Measured on an Intel i7-1185G7 (WSL2), in a pseudo-terminal, while firing
continuously. The game renders at about 34 frames per second and sends only
the screen cells that changed.

| Situation | Terminal | CPU (one core) | Output to terminal |
|---|---|---|---|
| Title screen or paused | 120x50 | 0 % | none |
| Paused, sound on | 200x60 | 0.3 % | none |
| Playing | 120x50 | 3.4 % | 7.4 KiB/s |
| Playing | 200x60 | 4.6 % | 7.5 KiB/s |
| Playing, largest sprites | 230x135 | 9.1 % | 22 KiB/s |
| Playing, sound on | 200x60 | 4.5 % + 0.2 % for `pacat` | 7.5 KiB/s |

The output rate is low enough for play over SSH.

## Licence

MIT, see [LICENSE](LICENSE).
