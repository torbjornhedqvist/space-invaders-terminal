package game

// Tuning holds the speeds that can be changed from the configuration file.
// Pixel values are in the logical 224x256 playfield. The game runs at
// TicksPerSecond ticks per second. A State takes a copy when it is created
// and never changes it, so a game always runs at one fixed tuning.
type Tuning struct {
	PlayerSpeed     int // cannon movement, pixels per tick
	ShotSpeed       int // player's missile, pixels per tick
	BombSpeed       int // bomb fall, pixels per step
	BombSpeedFast   int // bomb fall when fewer than BombFastBelow invaders remain
	BombStepTicks   int // ticks between two steps of one bomb (at least 3)
	InvaderStep     int // rack sideways move per sweep, pixels
	InvaderLastStep int // sideways move when one invader remains, pixels
	InvaderDrop     int // rack drop at each edge, pixels
	SaucerSpeed     int // mystery ship, pixels per step
	SaucerStepTicks int // ticks between two steps of the mystery ship
}

// DefaultTuning returns the original speeds: the constants of this package,
// and one pixel per tick for the cannon.
func DefaultTuning() Tuning {
	return Tuning{
		PlayerSpeed:     1,
		ShotSpeed:       ShotSpeed,
		BombSpeed:       BombSpeed,
		BombSpeedFast:   BombSpeedFast,
		BombStepTicks:   BombStepTicks,
		InvaderStep:     StepDX,
		InvaderLastStep: LastDX,
		InvaderDrop:     DropPixels,
		SaucerSpeed:     SaucerSpeed,
		SaucerStepTicks: SaucerStepTicks,
	}
}
