package gfx

import "github.com/torbjornhedqvist/space-invaders-terminal/internal/game"

// T4: scale 1, for terminals from 224 columns x 130 rows. The sprites are the
// arcade-size shapes from package game.
var tierT4 = &Tier{Name: "T4", Num: 1, Den: 1, spr: t4Sprites()}

// fromBitmap converts a logical bitmap into a drawing sprite.
func fromBitmap(b game.Bitmap) Sprite {
	rows := make(Sprite, b.H)
	for y := 0; y < b.H; y++ {
		row := make([]byte, b.W)
		for x := 0; x < b.W; x++ {
			if b.At(x, y) {
				row[x] = '#'
			} else {
				row[x] = '.'
			}
		}
		rows[y] = string(row)
	}
	return rows
}

func t4Sprites() *spriteSet {
	s := &spriteSet{
		invBoom:  fromBitmap(game.InvaderExplosion),
		player:   fromBitmap(game.PlayerSprite),
		ufo:      fromBitmap(game.SaucerSprite),
		ufoBoom:  fromBitmap(game.SaucerSprite), // shown in a different colour by the score text
		shot:     fromBitmap(game.PlayerShotSprite),
		shotBoom: fromBitmap(game.PlayerShotExplosion),
		bombBoom: fromBitmap(game.BombExplosion),
	}
	for t := range game.InvaderSprites {
		for f := range game.InvaderSprites[t] {
			s.invader[t][f] = fromBitmap(game.InvaderSprites[t][f])
		}
	}
	for f := range game.PlayerBlowup {
		s.plrBoom[f] = fromBitmap(game.PlayerBlowup[f])
	}
	for t := range game.BombSprites {
		for f := range game.BombSprites[t] {
			s.bomb[t][f] = fromBitmap(game.BombSprites[t][f])
		}
	}
	return s
}
