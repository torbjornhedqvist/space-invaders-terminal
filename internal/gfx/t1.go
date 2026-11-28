package gfx

// spriteSet holds the sprites of one tier: hand-drawn for T1-T3, the
// arcade's own bitmaps for T4.
type spriteSet struct {
	invader  [3][2]Sprite // [type][frame]: octopus, crab, squid
	invBoom  Sprite
	player   Sprite
	plrBoom  [2]Sprite
	ufo      Sprite
	ufoBoom  Sprite
	shot     Sprite
	shotBoom Sprite
	bomb     [3][4]Sprite // [type][frame]
	bombBoom Sprite
}

// T1: scale 3/8, for terminals from 120x50. Uniform scaling (decision D1).
var tierT1 = &Tier{Name: "T1", Num: 3, Den: 8, spr: &spriteSet{
	invader: [3][2]Sprite{
		{{".###.", "#####", ".#.#."}, {".###.", "#####", "#...#"}},
		{{"#.#.#", "#####", "#...#"}, {".#.#.", "#####", "#.#.#"}},
		{{".###.", "#####", "#.#.#"}, {".###.", "#####", ".#.#."}},
	},
	invBoom:  Sprite{"#.#.#", ".###.", "#.#.#"},
	player:   Sprite{"..#..", "#####", "#####"},
	plrBoom:  [2]Sprite{{"#.#.#", ".###.", "#####"}, {".#.#.", "#####", ".###."}},
	ufo:      Sprite{".#####.", "#######", ".#.#.#."},
	ufoBoom:  Sprite{"#.###.#", ".#####.", "#.#.#.#"},
	shot:     Sprite{"#", "#"},
	shotBoom: Sprite{"#.#", ".#.", "#.#"},
	bomb: [3][4]Sprite{
		pair(Sprite{"#", "#", "#"}, Sprite{"#", "#", "#"}),
		pair(Sprite{".#.", "###", ".#."}, Sprite{".#.", ".#.", "###"}),
		pair(Sprite{"#.", ".#", "#."}, Sprite{".#", "#.", ".#"}),
	},
	bombBoom: Sprite{"#.#", ".#.", "#.#"},
}}

// pair repeats two animation frames to fill a four-frame bomb cycle.
func pair(a, b Sprite) [4]Sprite { return [4]Sprite{a, b, a, b} }
