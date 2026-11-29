package game

// Logical playfield, as the arcade (rotated CRT): 224 wide, 256 tall, y down.
const (
	FieldW = 224
	FieldH = 256

	// TicksPerSecond is the fixed logic rate.
	TicksPerSecond = 60
)

// Player.
const (
	PlayerY       = 216 // top of the 16x8 window
	PlayerMinX    = 16  // window origin
	PlayerMaxX    = 185
	PlayerShotDX  = 8 // shot spawns at window origin + 8
	PlayerLives   = 3
	ExtraLifeAt   = 1500
	DeathTicks    = 60 // 12 frames of 5 ticks
	DeathFrameLen = 5
	FireDelay     = 48 // ticks after respawn before aliens may fire
)

// Player shot.
const (
	ShotSpeed    = 4
	ShotStartY   = 212 // top of the 1x4 bullet
	ShotCeilingY = 32  // bullet explodes at or above this line
	ShotExplode  = 16  // ticks the burst / alien explosion blocks a new shot
)

// Invader rack.
const (
	RackCols   = 11
	RackRows   = 5
	RackPitch  = 16
	RackStartX = 24
	EdgeLeft   = 9   // rack reverses when an alien pixel touches this column ...
	EdgeRight  = 213 // ... or this one
	DropPixels = 8
	LandingY   = 208 // an invader window below this ends the game
	InvaderW   = 16
	InvaderH   = 8
	StepDX     = 2
	LastDX     = 3 // right-moving speed when exactly one invader remains

	InvaderExplodeTicks = 16
)

// waveStartYr holds the arcade's rack start heights (distance of the bottom
// row from the bottom of the screen, 0x78 for wave 1 then the table).
var waveStartYr = []int{0x78, 0x60, 0x50, 0x48, 0x48, 0x48, 0x40, 0x40, 0x40}

// RackStartY returns the top y of the bottom invader row for a wave (1-based).
func RackStartY(wave int) int {
	idx := 0
	if wave >= 2 {
		idx = 1 + (wave-2)%(len(waveStartYr)-1)
	}
	return FieldH - InvaderH - waveStartYr[idx]
}

// Bombs.
const (
	BombSpeed     = 4
	BombSpeedFast = 5 // when 8 or fewer invaders remain
	// BombStepTicks is the number of ticks between two steps of one bomb. The
	// arcade uses 3; the clone uses 4 because 3 felt too fast in a terminal
	// (owner feedback). Each of the three bomb types acts on its own tick of
	// the cycle, as in the arcade.
	BombStepTicks   = 4
	BombFastBelow   = 9
	BombGroundY     = 227 // a bomb whose top reaches this line explodes
	BombExplodeTick = 4
	MaxBombs        = 3
)

// ColumnTable is the arcade's firing-column table (columns 1..11).
var ColumnTable = []int{1, 7, 1, 1, 1, 4, 11, 1, 6, 3, 1, 1, 11, 9, 2, 8, 2, 11, 4, 7, 10}

// Column table windows per bomb type: [start, end).
const (
	plungerColStart  = 0
	plungerColEnd    = 16
	squigglyColStart = 6
	squigglyColEnd   = 21
)

// ReloadRate returns how many steps the other bombs must have made before a
// new one may be dropped; it shortens as the score rises (arcade table).
func ReloadRate(score int) int {
	switch {
	case score <= 200:
		return 0x30
	case score <= 1000:
		return 0x10
	case score <= 2000:
		return 0x0B
	case score <= 3000:
		return 0x08
	}
	return 0x07
}

// Mystery ship.
const (
	SaucerY          = 40
	SaucerTimer      = 0x600
	SaucerMinAliens  = 8
	SaucerSpeed      = 2   // pixels per step
	SaucerStepTicks  = 3   // the saucer shares the squiggly bomb's slow schedule
	SaucerLeftStartX = 9   // moving right
	SaucerRightStart = 192 // moving left
	SaucerMinX       = 8
	SaucerMaxX       = 193
	SaucerHitTicks   = 32
	SaucerTimerBelow = 128 // timer runs only once the rack bottom row is below this y
)

// SaucerScores is the 16-entry score table; the pointer wraps after 15
// entries (an arcade bug kept on purpose).
var SaucerScores = []int{100, 50, 50, 100, 150, 100, 100, 50, 300, 100, 100, 100, 50, 150, 100, 50}

const saucerScoreWrap = 15

// Shields.
const (
	ShieldCount = 4
	ShieldX0    = 32
	ShieldPitch = 45
	ShieldY     = 192
)

// InvaderPoints returns the score for a kill in the given rack row (0 = bottom).
func InvaderPoints(row int) int {
	switch {
	case row <= 1:
		return 10
	case row <= 3:
		return 20
	}
	return 30
}

// InvaderType returns the sprite type for a rack row (0 = bottom).
func InvaderType(row int) int {
	switch {
	case row <= 1:
		return Octopus
	case row <= 3:
		return Crab
	}
	return Squid
}

// Fleet march timing (arcade tables at 1A11 and 1A21). The march has its own
// timer, independent of the rack's movement: after each note it waits the
// delay of the first entry whose invader count is at or below the number of
// invaders left.
var (
	marchAliens = []int{50, 43, 36, 28, 22, 17, 13, 10, 8, 7, 6, 5, 4, 3, 2, 1}
	marchDelay  = []int{52, 46, 39, 34, 28, 24, 21, 19, 16, 14, 13, 12, 11, 9, 7, 5}
)

// MarchDelay returns the ticks between two fleet march notes for the given
// number of invaders left. It is 0 when none are left (no march).
func MarchDelay(alive int) int {
	for i, n := range marchAliens {
		if alive >= n {
			return marchDelay[i]
		}
	}
	return 0
}

// WaveClearTicks is the pause between clearing a wave and the next rack.
const WaveClearTicks = 90
