// Package config reads the optional YAML file that changes the game's speeds.
//
// A missing file, a missing key, or a rejected value all mean "use the
// original value": the game always starts. Problems are returned as warnings
// for the caller to show; see the design of the speed configuration feature.
package config

import "github.com/torbjornhedqvist/space-invaders-terminal/internal/game"

// param describes one configurable value. The table below is the single
// source of truth for key names, defaults and allowed ranges.
type param struct {
	Group, Key string
	Def        int
	Min, Max   int
	field      func(*game.Tuning) *int
}

// Name returns the dotted key, for example "bombs.speed".
func (p param) Name() string { return p.Group + "." + p.Key }

// params lists every key of the file, in the order of the example file.
var params = []param{
	{"player", "speed", 1, 1, 4, func(t *game.Tuning) *int { return &t.PlayerSpeed }},
	{"player_shot", "speed", 4, 1, 6, func(t *game.Tuning) *int { return &t.ShotSpeed }},
	{"bombs", "speed", 4, 1, 6, func(t *game.Tuning) *int { return &t.BombSpeed }},
	{"bombs", "speed_fast", 5, 1, 6, func(t *game.Tuning) *int { return &t.BombSpeedFast }},
	{"bombs", "step_ticks", 4, 3, 12, func(t *game.Tuning) *int { return &t.BombStepTicks }},
	{"invaders", "step_pixels", 2, 1, 4, func(t *game.Tuning) *int { return &t.InvaderStep }},
	{"invaders", "last_step_pixels", 3, 1, 6, func(t *game.Tuning) *int { return &t.InvaderLastStep }},
	{"invaders", "drop_pixels", 8, 1, 16, func(t *game.Tuning) *int { return &t.InvaderDrop }},
	{"saucer", "speed", 2, 1, 4, func(t *game.Tuning) *int { return &t.SaucerSpeed }},
	{"saucer", "step_ticks", 3, 1, 12, func(t *game.Tuning) *int { return &t.SaucerStepTicks }},
}

// lookup returns the parameter for a group and key.
func lookup(group, key string) (param, bool) {
	for _, p := range params {
		if p.Group == group && p.Key == key {
			return p, true
		}
	}
	return param{}, false
}

// knownGroup reports whether the table has any key in the group.
func knownGroup(group string) bool {
	for _, p := range params {
		if p.Group == group {
			return true
		}
	}
	return false
}
