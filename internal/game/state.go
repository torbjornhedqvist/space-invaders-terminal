// Package game contains the deterministic Space Invaders rules. It has no
// knowledge of terminals, rendering or wall-clock time: Step advances the game
// by exactly one 60 Hz tick.
package game

// Input is the player's controls for one tick.
type Input struct {
	Left, Right, Fire bool
}

// Phase is the coarse game phase.
type Phase int

// Game phases.
const (
	PhasePlaying   Phase = iota // normal play
	PhaseDying                  // player cannon is exploding
	PhaseWaveClear              // all invaders destroyed, short pause
	PhaseGameOver
)

// EventKind identifies something noteworthy that happened in a tick.
type EventKind int

// Event kinds.
const (
	EvPlayerShot EventKind = iota
	EvInvaderKilled
	EvUFOLaunched
	EvUFOKilled
	EvPlayerHit
	EvWaveCleared
	EvExtraLife
	EvInvaded // invaders reached the player's row
	EvGameOver
	EvFleetStep // a fleet march note is due (arcade timer); Event.N counts notes
)

// Event is a tick-level notification, used for sound and tests.
type Event struct {
	Kind   EventKind
	Points int
	N      int // EvFleetStep: running note counter (the march tone is N mod 4)
}

// Invader is one member of the rack. X, Y is the origin of its 16x8 drawing
// window as last drawn; the arcade updates one invader per tick, so invaders
// of one rack can be drawn at slightly different positions.
type Invader struct {
	Alive bool
	X, Y  int
	Frame int
}

// Explosion is a short-lived burst where an invader was destroyed.
type Explosion struct {
	X, Y, Timer int
}

// ShotState is the state of the player's single bullet.
type ShotState int

// Player shot states.
const (
	ShotNone    ShotState = iota
	ShotFlying            // bullet in flight
	ShotBurst             // exploded on ceiling, shield or bomb (visible)
	ShotBlocked           // hit an invader or UFO; invisible, still blocks firing
)

// PlayerShot is the player's bullet. Only one exists at a time.
type PlayerShot struct {
	State ShotState
	X, Y  int
	Timer int
}

// Rack is the invader formation.
type Rack struct {
	Cells       [RackRows][RackCols]Invader // row 0 is the bottom row
	RefX, RefY  int                         // window origin of the bottom-left cell
	DX, DY      int                         // pending move applied after the sweep
	Frame       int
	Cursor      int // index of the invader updated last (row*11+col), -1 at start
	Alive       int
	MovingRight bool
}

// Bomb state.
type bombState int

// Bomb states.
const (
	bombIdle bombState = iota
	bombFlying
	bombBurst
)

// Bomb is one of the three alien bombs (one per type).
type Bomb struct {
	State bombState
	X, Y  int
	Frame int
	Steps int // steps made; used to space out new bombs
	Timer int
}

// Active reports whether the bomb is visible (flying or exploding).
func (b Bomb) Active() bool { return b.State != bombIdle }

// Exploding reports whether the bomb is showing its burst.
func (b Bomb) Exploding() bool { return b.State == bombBurst }

// UFOState is the state of the mystery ship.
type UFOState int

// UFO states.
const (
	UFONone UFOState = iota
	UFOFlying
	UFOHit
)

// UFO is the mystery ship.
type UFO struct {
	State UFOState
	X, DX int
	Timer int
	Score int
}

// Shield is a destructible bunker.
type Shield struct {
	X, Y int
	px   [16][22]bool
}

// At reports whether the shield pixel at local (x, y) is intact.
func (s *Shield) At(x, y int) bool {
	if x < 0 || y < 0 || x >= 22 || y >= 16 {
		return false
	}
	return s.px[y][x]
}

func (s *Shield) clear(x, y int) {
	if x >= 0 && y >= 0 && x < 22 && y < 16 {
		s.px[y][x] = false
	}
}

// Player is the laser cannon.
type Player struct {
	X          int // window origin
	DeathTimer int
}

// State is the complete game state. It is mutated only by Step.
type State struct {
	Phase    Phase
	Tick     uint64
	Score    int
	HiScore  int
	Lives    int // ships left including the one in play
	Wave     int
	Player   Player
	Shot     PlayerShot
	Rack     Rack
	Bombs    [3]Bomb
	UFO      UFO
	Shields  [ShieldCount]Shield
	Explode  []Explosion
	PhaseTmr int

	tune           Tuning // fixed for the whole game
	saucerTimer    int
	fleetSteps     int
	marchTimer     int // ticks until the next fleet march note
	saucerPtr      int
	shotCount      int
	saucerFromLeft bool
	extraLife      bool
	fireDelay      int
	colPtr         [3]int
	rollSkip       bool
	events         []Event
}

// New creates a game at the start of wave 1 with the original speeds.
func New(highScore int) *State {
	return NewWithTuning(highScore, DefaultTuning())
}

// NewWithTuning creates a game at the start of wave 1 with the given speeds.
// The caller must pass valid values (see the config package); zero speeds
// would freeze objects.
func NewWithTuning(highScore int, t Tuning) *State {
	s := &State{
		tune:        t,
		Phase:       PhasePlaying,
		HiScore:     highScore,
		Lives:       PlayerLives,
		Wave:        1,
		saucerTimer: SaucerTimer,
	}
	s.colPtr[Plunger] = plungerColStart
	s.colPtr[Squiggly] = squigglyColStart
	s.Player.X = PlayerMinX
	s.startWave()
	return s
}

// startWave sets up a fresh rack and shields for s.Wave.
func (s *State) startWave() {
	r := &s.Rack
	*r = Rack{
		RefX:        RackStartX,
		RefY:        RackStartY(s.Wave),
		DX:          s.tune.InvaderStep,
		Cursor:      -1,
		Alive:       RackRows * RackCols,
		MovingRight: true,
	}
	for row := 0; row < RackRows; row++ {
		for col := 0; col < RackCols; col++ {
			r.Cells[row][col] = Invader{
				Alive: true,
				X:     RackStartX + RackPitch*col,
				Y:     r.RefY - RackPitch*row,
			}
		}
	}
	for i := range s.Shields {
		sh := &s.Shields[i]
		sh.X = ShieldX0 + ShieldPitch*i
		sh.Y = ShieldY
		for y := 0; y < 16; y++ {
			for x := 0; x < 22; x++ {
				sh.px[y][x] = ShieldTemplate.At(x, y)
			}
		}
	}
	s.Bombs = [3]Bomb{}
	s.rollSkip = true
	s.marchTimer = MarchDelay(s.Rack.Alive)
	s.Explode = s.Explode[:0]
	s.fireDelay = FireDelay
	s.Phase = PhasePlaying
}

func (s *State) emit(k EventKind, points int) {
	s.events = append(s.events, Event{Kind: k, Points: points})
}

func (s *State) addScore(n int) {
	s.Score += n
	if s.Score > s.HiScore {
		s.HiScore = s.Score
	}
	if !s.extraLife && s.Score >= ExtraLifeAt {
		s.extraLife = true
		s.Lives++
		s.emit(EvExtraLife, 0)
	}
}
