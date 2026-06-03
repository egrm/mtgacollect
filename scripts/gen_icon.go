//go:build ignore

// Generates a 1024x1024 app icon (icon_1024.png): a stack of cards with a row of
// MTG mana pips, on a dark gradient. Pure stdlib. Run: go run scripts/gen_icon.go
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func lerp(a, b uint8, t float64) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t) }

func roundRectContains(px, py, x0, y0, x1, y1, r float64) bool {
	if px < x0 || px > x1 || py < y0 || py > y1 {
		return false
	}
	// corner circle checks
	cx, cy := px, py
	if px < x0+r && py < y0+r {
		cx, cy = x0+r, y0+r
	} else if px > x1-r && py < y0+r {
		cx, cy = x1-r, y0+r
	} else if px < x0+r && py > y1-r {
		cx, cy = x0+r, y1-r
	} else if px > x1-r && py > y1-r {
		cx, cy = x1-r, y1-r
	} else {
		return true
	}
	dx, dy := px-cx, py-cy
	return dx*dx+dy*dy <= r*r
}

func main() {
	const S = 1024
	img := image.NewRGBA(image.Rect(0, 0, S, S))

	top := color.RGBA{0x24, 0x1b, 0x3f, 0xff}    // indigo
	bottom := color.RGBA{0x0c, 0x0a, 0x18, 0xff} // near-black
	card := color.RGBA{0xf6, 0xf3, 0xea, 0xff}
	cardBack := color.RGBA{0xcf, 0xc8, 0xda, 0xff}
	border := color.RGBA{0x2a, 0x24, 0x3a, 0xff}

	pips := []color.RGBA{
		{0xff, 0xf9, 0xd0, 0xff}, // W
		{0x4d, 0x9b, 0xf5, 0xff}, // U
		{0x3a, 0x36, 0x42, 0xff}, // B
		{0xf0, 0x55, 0x4b, 0xff}, // R
		{0x4c, 0xc6, 0x6a, 0xff}, // G
	}

	for y := 0; y < S; y++ {
		t := float64(y) / float64(S)
		bg := color.RGBA{lerp(top.R, bottom.R, t), lerp(top.G, bottom.G, t), lerp(top.B, bottom.B, t), 0xff}
		for x := 0; x < S; x++ {
			img.Set(x, y, bg)
		}
	}

	draw := func(x0, y0, x1, y1, r float64, c color.RGBA) {
		for y := int(y0) - 2; y <= int(y1)+2; y++ {
			for x := int(x0) - 2; x <= int(x1)+2; x++ {
				if x < 0 || y < 0 || x >= S || y >= S {
					continue
				}
				if roundRectContains(float64(x), float64(y), x0, y0, x1, y1, r) {
					img.Set(x, y, c)
				}
			}
		}
	}

	// back card (offset, tilted illusion via offset), then front card
	draw(300-6, 250-6, 724-6, 806-6, 40, border)
	draw(300, 250, 724, 806, 40, cardBack)
	draw(360+6, 300+6, 784+6, 856+6, 44, border)
	draw(360, 300, 784, 856, 44, card)

	// row of 5 mana pips on the front card
	pipR := 33.0
	cy := 760.0
	startX := 360.0 + 60.0
	gap := (784.0 - 360.0 - 120.0) / 4.0
	for i, pc := range pips {
		cx := startX + gap*float64(i)
		for y := int(cy - pipR - 3); y <= int(cy+pipR+3); y++ {
			for x := int(cx - pipR - 3); x <= int(cx+pipR+3); x++ {
				dx, dy := float64(x)-cx, float64(y)-cy
				d := math.Sqrt(dx*dx + dy*dy)
				if d <= pipR {
					img.Set(x, y, pc)
				} else if d <= pipR+2 {
					img.Set(x, y, border)
				}
			}
		}
	}

	f, err := os.Create("scripts/icon_1024.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
