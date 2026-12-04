// Command space-invaders is a terminal clone of the 1978 arcade game.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	xterm "golang.org/x/term"

	"github.com/torbjornhedqvist/space-invaders-terminal/internal/app"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/audio"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/gfx"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/scorefile"
	"github.com/torbjornhedqvist/space-invaders-terminal/internal/term"
)

// version is set at build time with -ldflags "-X main.version=..." (release
// builds). Otherwise versionString falls back to the module version that
// `go install ...@v0.1.0` records in the binary.
var version = "dev"

// versionString returns the version to report.
func versionString() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return version
}

func main() {
	os.Exit(run())
}

func run() (code int) {
	var (
		ascii   = flag.Bool("ascii", false, "use plain ASCII instead of Unicode half blocks")
		noColor = flag.Bool("no-color", false, "monochrome output (also enabled by NO_COLOR)")
		mute    = flag.Bool("mute", false, "disable all sound, including the terminal bell")
		volume  = flag.Int("volume", 50, "sound volume, 0-100")
		soundT  = flag.Bool("sound-test", false, "play every sound effect once and exit")
		showVer = flag.Bool("version", false, "print version and exit")
		cfgPath = flag.String("config", "", "YAML file with the game speeds (default ~/.config/space-invaders/config.yaml)")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: space-invaders [options]\n\nA terminal clone of Space Invaders. Needs a terminal of at least %dx%d.\n\nOptions:\n", gfx.MinCols, gfx.MinRows)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVer {
		fmt.Println("space-invaders", versionString())
		return 0
	}

	if *volume < 0 || *volume > 100 {
		fmt.Fprintln(os.Stderr, "space-invaders: --volume must be between 0 and 100")
		return 2
	}
	if *soundT {
		return soundTest(*volume)
	}

	if fi, err := os.Stdout.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		fmt.Fprintln(os.Stderr, "space-invaders: standard output is not a terminal")
		return 1
	}

	tuning, err := loadTuning(*cfgPath, os.Stdin, os.Stderr, xterm.IsTerminal(int(os.Stdin.Fd())))
	if err != nil {
		fmt.Fprintln(os.Stderr, "space-invaders:", err)
		return 2
	}

	scr, keys, rawKeys, err := term.NewScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "space-invaders: cannot open terminal:", err)
		return 1
	}
	if err := scr.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "space-invaders: cannot initialise terminal:", err)
		return 1
	}
	keys.Enable()
	// Always restore the terminal, including after a panic.
	defer func() {
		r := recover()
		keys.Disable()
		scr.Fini()
		if r != nil {
			panic(r)
		}
	}()

	soundHint := ""
	var sound app.Sounder
	if !*mute {
		eng, _, err := audio.Start(*volume, logSoundFailure)
		if err != nil {
			soundHint = "no sound: install pulseaudio-utils (sudo apt install pulseaudio-utils)"
		} else {
			sound = eng
			defer eng.Close()
		}
	}

	cfg := app.Config{
		ASCII:         *ascii || !term.UTF8Locale(os.Getenv),
		NoColor:       *noColor || term.NoColor(),
		Mute:          *mute,
		HighScorePath: scorefile.DefaultPath(),
		RawKeys:       rawKeys,
		KeysExact:     keys.Supported,
		Sound:         sound,
		SoundHint:     soundHint,
		Tuning:        tuning,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT)
	defer stop()

	a := app.New(scr, cfg, nil)
	if testHook != nil { // only set in builds with -tags robustcheck
		testHook()
	}
	a.Run(ctx)
	return 0
}

// testHook runs after the terminal is set up, just before the main loop. It
// is nil in normal builds; robustcheck.go sets it to verify that the
// terminal is restored after a panic.
var testHook func()

// soundTest plays every effect once so the sounds can be judged and tuned.
func soundTest(volume int) int {
	eng, player, err := audio.Start(volume, func(why string) { fmt.Fprintln(os.Stderr, "space-invaders: sound:", why) })
	if err != nil {
		fmt.Fprintln(os.Stderr, "space-invaders:", err)
		return 1
	}
	defer eng.Close()
	fmt.Printf("playing through %s at volume %d\n", player.Name, volume)
	for _, name := range audio.Names() {
		fmt.Printf("  %s\n", name)
		if err := eng.Play(name); err != nil {
			fmt.Fprintln(os.Stderr, "space-invaders:", err)
			return 1
		}
		time.Sleep(250 * time.Millisecond)
	}
	return 0
}

// logSoundFailure appends a sound failure to the file named
// by SPACE_INVADERS_LOG, if set. It exists to make bug reports possible
// because nothing may be printed over the playfield during play.
func logSoundFailure(reason string) {
	path := os.Getenv("SPACE_INVADERS_LOG")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s sound: %s\n", time.Now().Format(time.RFC3339), reason)
}
