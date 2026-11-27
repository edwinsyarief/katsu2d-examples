//go:build ignore

// Asset generator for biome_world.
// Run: go run tools_gen_assets.go
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const assetsDir = "assets"

func main() {
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		fatalf("create assets dir: %v", err)
	}

	tileset := buildTilesetSheet()
	if err := savePNG(filepath.Join(assetsDir, "tileset_32x32.png"), tileset); err != nil {
		fatalf("write tileset_32x32.png: %v", err)
	}

	player := buildPlayerSheet()
	if err := savePNG(filepath.Join(assetsDir, "player_32x32.png"), player); err != nil {
		fatalf("write player_32x32.png: %v", err)
	}

	props := buildPropsSheet()
	if err := savePNG(filepath.Join(assetsDir, "props_32x32.png"), props); err != nil {
		fatalf("write props_32x32.png: %v", err)
	}

	fmt.Println("Generated assets/tileset_32x32.png, assets/player_32x32.png, assets/props_32x32.png")
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

type canvas struct {
	w, h int
	img  *image.NRGBA
}

func newCanvas(w, h int) *canvas {
	return &canvas{
		w:   w,
		h:   h,
		img: image.NewNRGBA(image.Rect(0, 0, w, h)),
	}
}

func (c *canvas) set(x, y int, col color.NRGBA) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.img.SetNRGBA(x, y, col)
}

func (c *canvas) at(x, y int) color.NRGBA {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return color.NRGBA{}
	}
	return c.img.NRGBAAt(x, y)
}

func (c *canvas) fill(col color.NRGBA) {
	for y := range c.h {
		for x := range c.w {
			c.set(x, y, col)
		}
	}
}

func (c *canvas) fillRect(x0, y0, w, h int, col color.NRGBA) {
	for dy := range h {
		for dx := range w {
			c.set(x0+dx, y0+dy, col)
		}
	}
}

func (c *canvas) fillEllipse(cx, cy, rx, ry float64, col color.NRGBA) {
	if rx <= 0 || ry <= 0 {
		return
	}
	minX := max(0, int(math.Floor(cx-rx)))
	maxX := min(c.w-1, int(math.Ceil(cx+rx)))
	minY := max(0, int(math.Floor(cy-ry)))
	maxY := min(c.h-1, int(math.Ceil(cy+ry)))
	for y := minY; y <= maxY; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		for x := minX; x <= maxX; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			if dx*dx+dy*dy <= 1.0 {
				c.set(x, y, col)
			}
		}
	}
}

func (c *canvas) fillShadedCluster(cx, cy, rx, ry float64, dark, mid, light, hi color.NRGBA) {
	if rx <= 0 || ry <= 0 {
		return
	}
	minX := max(0, int(math.Floor(cx-rx)))
	maxX := min(c.w-1, int(math.Ceil(cx+rx)))
	minY := max(0, int(math.Floor(cy-ry)))
	maxY := min(c.h-1, int(math.Ceil(cy+ry)))
	for y := minY; y <= maxY; y++ {
		ny := (float64(y) + 0.5 - cy) / ry
		for x := minX; x <= maxX; x++ {
			nx := (float64(x) + 0.5 - cx) / rx
			d2 := nx*nx + ny*ny
			if d2 > 1.0 {
				continue
			}
			// Warm top-left sunlight vector (-0.6, -0.75).
			lightDot := -0.6*nx - 0.75*ny
			dither := ((x + y) & 1) == 0
			col := mid
			switch {
			case lightDot > 0.40 && d2 < 0.72:
				if dither || lightDot > 0.60 {
					col = hi
				} else {
					col = light
				}
			case lightDot > 0.08:
				col = light
			case lightDot < -0.24 || d2 > 0.80:
				if dither && lightDot > -0.44 {
					col = mid
				} else {
					col = dark
				}
			}
			c.set(x, y, col)
		}
	}
}

func (c *canvas) applyOutline(outlineCol color.NRGBA) {
	origAlpha := make([]uint8, c.w*c.h)
	for y := range c.h {
		for x := range c.w {
			origAlpha[y*c.w+x] = c.at(x, y).A
		}
	}
	for y := range c.h {
		for x := range c.w {
			if origAlpha[y*c.w+x] != 0 {
				continue
			}
			hasNeighbor := (x > 0 && origAlpha[y*c.w+x-1] > 0) ||
				(x+1 < c.w && origAlpha[y*c.w+x+1] > 0) ||
				(y > 0 && origAlpha[(y-1)*c.w+x] > 0) ||
				(y+1 < c.h && origAlpha[(y+1)*c.w+x] > 0)
			if hasNeighbor {
				c.set(x, y, outlineCol)
			}
		}
	}
}

func (c *canvas) blitTo(dst *image.NRGBA, dstX, dstY int) {
	for y := range c.h {
		for x := range c.w {
			col := c.at(x, y)
			if col.A > 0 {
				dst.SetNRGBA(dstX+x, dstY+y, col)
			}
		}
	}
}

func (c *canvas) blitOpaqueTo(dst *image.NRGBA, dstX, dstY int) {
	for y := range c.h {
		for x := range c.w {
			dst.SetNRGBA(dstX+x, dstY+y, c.at(x, y))
		}
	}
}

func tileHash(x, y, seed uint32) uint32 {
	h := x*374761393 + y*668265263 + seed*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// -----------------------------------------------------------------------------
// 1. Tileset (384x32, cols 0..11)
// -----------------------------------------------------------------------------

func buildTilesetSheet() *image.NRGBA {
	sheet := image.NewNRGBA(image.Rect(0, 0, 384, 32))
	tiles := []*canvas{
		makeDeepOceanTile(),
		makeShallowWaterTile(false),
		makeShallowWaterTile(true),
		makeSandTile(false),
		makeSandTile(true),
		makeMeadowTile(0),
		makeMeadowTile(1),
		makeMeadowTile(2),
		makeForestTile(false),
		makeForestTile(true),
		makeHighlandTile(false),
		makeHighlandTile(true),
	}
	for i, tile := range tiles {
		tile.blitOpaqueTo(sheet, i*32, 0)
	}
	return sheet
}

func makeDeepOceanTile() *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 26, G: 69, B: 112, A: 255} // #1a4570
	deep := color.NRGBA{R: 22, G: 58, B: 96, A: 255}
	mid := color.NRGBA{R: 32, G: 81, B: 128, A: 255}
	fleck := color.NRGBA{R: 54, G: 118, B: 168, A: 255}

	c.fill(base)
	for y := range 32 {
		fy := float64(y) * (2.0 * math.Pi / 32.0)
		for x := range 32 {
			fx := float64(x) * (2.0 * math.Pi / 32.0)
			swell := 0.65*math.Sin(fy*2.0+0.45*math.Sin(fx)) + 0.35*math.Cos(fy*3.0)
			if swell < -0.58 {
				c.set(x, y, deep)
			} else if swell > 0.62 {
				c.set(x, y, mid)
			}
		}
	}
	// Subtle calm wave flecks (2-3px horizontal).
	for _, f := range [][3]int{{5, 6, 3}, {19, 13, 3}, {9, 22, 2}, {24, 28, 3}, {14, 3, 2}} {
		for dx := range f[2] {
			c.set((f[0]+dx)&31, f[1], fleck)
		}
	}
	return c
}

func makeShallowWaterTile(variant bool) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 45, G: 130, B: 168, A: 255} // #2d82a8
	trough := color.NRGBA{R: 40, G: 118, B: 154, A: 255}
	caustic := color.NRGBA{R: 60, G: 152, B: 186, A: 255}
	ripple := color.NRGBA{R: 118, G: 204, B: 222, A: 255}
	glint := color.NRGBA{R: 168, G: 232, B: 240, A: 255}
	if variant {
		base = color.NRGBA{R: 51, G: 140, B: 178, A: 255} // #338cb2
		trough = color.NRGBA{R: 45, G: 126, B: 164, A: 255}
		caustic = color.NRGBA{R: 66, G: 160, B: 194, A: 255}
	}

	c.fill(base)
	phase := 0.0
	if variant {
		phase = 1.7
	}
	for y := range 32 {
		fy := float64(y) * (2.0 * math.Pi / 32.0)
		for x := range 32 {
			fx := float64(x) * (2.0 * math.Pi / 32.0)
			// Gentle horizontal-flowing turquoise water bands without diagonal slant.
			v := 0.68*math.Sin(fy*2.0+phase+0.45*math.Sin(fx)) + 0.32*math.Cos(fy*3.0+phase)
			if v < -0.56 {
				c.set(x, y, trough)
			} else if v > 0.58 {
				c.set(x, y, caustic)
			}
		}
	}
	if variant {
		c.fillRect(6, 8, 4, 1, ripple)
		c.set(7, 8, glint)
		c.fillRect(20, 21, 5, 1, ripple)
		c.set(22, 21, glint)
		c.fillRect(13, 28, 3, 1, ripple)
	} else {
		c.fillRect(10, 5, 5, 1, ripple)
		c.set(12, 5, glint)
		c.fillRect(22, 17, 4, 1, ripple)
		c.set(23, 17, glint)
		c.fillRect(4, 25, 3, 1, ripple)
	}
	return c
}

func makeSandTile(variant bool) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 232, G: 208, B: 148, A: 255} // #e8d094
	warm := color.NRGBA{R: 216, G: 188, B: 126, A: 255}
	bright := color.NRGBA{R: 244, G: 224, B: 168, A: 255}
	pebble := color.NRGBA{R: 164, G: 140, B: 98, A: 255}
	shell := color.NRGBA{R: 248, G: 236, B: 222, A: 255}
	shellPink := color.NRGBA{R: 226, G: 184, B: 168, A: 255}

	c.fill(base)
	seed := uint32(17)
	if variant {
		seed = 43
	}
	for y := range 32 {
		for x := range 32 {
			h := tileHash(uint32(x), uint32(y), seed)
			switch h % 23 {
			case 0, 1:
				c.set(x, y, warm)
			case 2:
				c.set(x, y, bright)
			case 3:
				if (x+y)%3 == 0 {
					c.set(x, y, warm)
				}
			}
		}
	}
	if variant {
		// Tiny beach shell & smooth pebble.
		c.set(8, 10, shell)
		c.set(9, 10, shell)
		c.set(8, 11, shellPink)
		c.set(9, 11, shell)
		c.set(22, 23, pebble)
		c.set(23, 23, pebble)
		c.set(22, 22, bright)
	} else {
		c.set(18, 13, pebble)
		c.set(19, 13, warm)
		c.set(6, 24, bright)
		c.set(7, 24, warm)
	}
	return c
}

func drawGrassTuft(c *canvas, x, y int, base, mid, hi color.NRGBA) {
	c.set(x&31, y&31, base)
	c.set((x+1)&31, y&31, base)
	c.set((x-1)&31, (y-1)&31, mid)
	c.set(x&31, (y-1)&31, hi)
	c.set((x+1)&31, (y-1)&31, mid)
	c.set((x-1)&31, (y-2)&31, hi)
	c.set((x+2)&31, (y-2)&31, hi)
}

func makeMeadowTile(variant int) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 92, G: 164, B: 71, A: 255} // #5ca447
	dark := color.NRGBA{R: 76, G: 142, B: 58, A: 255}
	mid := color.NRGBA{R: 108, G: 182, B: 82, A: 255}
	tip := color.NRGBA{R: 136, G: 206, B: 98, A: 255}
	if variant == 1 {
		base = color.NRGBA{R: 98, G: 171, B: 75, A: 255} // #62ab4b
	}

	c.fill(base)
	seed := uint32(61 + variant*29)
	for y := range 32 {
		for x := range 32 {
			h := tileHash(uint32(x), uint32(y), seed)
			switch h % 19 {
			case 0, 1:
				c.set(x, y, dark)
			case 2, 3:
				c.set(x, y, mid)
			}
		}
	}

	// Subtle hand-pixelled 3-blade grass tufts.
	switch variant {
	case 0:
		drawGrassTuft(c, 8, 12, dark, mid, tip)
		drawGrassTuft(c, 22, 25, dark, mid, tip)
	case 1:
		drawGrassTuft(c, 19, 9, dark, mid, tip)
		// Tiny 3-leaf clover.
		cloverDark := color.NRGBA{R: 64, G: 132, B: 54, A: 255}
		cloverHi := color.NRGBA{R: 124, G: 200, B: 92, A: 255}
		for _, pt := range [][2]int{{7, 22}, {25, 21}} {
			c.set(pt[0], pt[1], cloverDark)
			c.set(pt[0]+1, pt[1], cloverHi)
			c.set(pt[0], pt[1]+1, cloverHi)
		}
	case 2:
		drawGrassTuft(c, 12, 20, dark, mid, tip)
		// Tiny clover + miniature white/gold meadow blossom.
		petalW := color.NRGBA{R: 248, G: 246, B: 232, A: 255}
		petalY := color.NRGBA{R: 250, G: 214, B: 74, A: 255}
		c.set(22, 10, petalW)
		c.set(23, 9, petalW)
		c.set(23, 11, petalW)
		c.set(24, 10, petalW)
		c.set(23, 10, petalY)
	}
	return c
}

func makeForestTile(variant bool) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 59, G: 118, B: 56, A: 255} // #3b7638
	deep := color.NRGBA{R: 44, G: 92, B: 44, A: 255}
	moss := color.NRGBA{R: 78, G: 142, B: 68, A: 255}
	fern := color.NRGBA{R: 100, G: 168, B: 82, A: 255}
	needle := color.NRGBA{R: 88, G: 66, B: 44, A: 255}
	if variant {
		base = color.NRGBA{R: 53, G: 108, B: 52, A: 255} // #356c34
	}

	c.fill(base)
	seed := uint32(91)
	if variant {
		seed = 113
	}
	for y := range 32 {
		for x := range 32 {
			h := tileHash(uint32(x), uint32(y), seed)
			switch h % 13 {
			case 0, 1:
				c.set(x, y, deep)
			case 2:
				c.set(x, y, moss)
			}
		}
	}
	if variant {
		// Tiny woodland fern & fallen pine needles.
		c.set(10, 12, deep)
		c.set(9, 11, moss)
		c.set(11, 11, moss)
		c.set(10, 10, fern)
		c.set(8, 10, fern)
		c.set(12, 10, fern)
		c.set(22, 23, needle)
		c.set(23, 24, needle)
		c.set(24, 24, needle)
	} else {
		// Soft moss patch & tiny needles.
		c.fillEllipse(21, 11, 2.5, 1.8, moss)
		c.set(20, 10, fern)
		c.set(8, 24, needle)
		c.set(9, 24, needle)
		c.set(10, 23, needle)
	}
	return c
}

func makeHighlandTile(variant bool) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 155, G: 107, B: 62, A: 255} // #9b6b3e
	shadow := color.NRGBA{R: 126, G: 82, B: 46, A: 255}
	ochre := color.NRGBA{R: 168, G: 142, B: 66, A: 255}
	olive := color.NRGBA{R: 128, G: 122, B: 54, A: 255}
	orangeLeaf := color.NRGBA{R: 230, G: 118, B: 48, A: 255}
	crimsonLeaf := color.NRGBA{R: 202, G: 58, B: 50, A: 255}
	goldLeaf := color.NRGBA{R: 242, G: 184, B: 66, A: 255}
	if variant {
		base = color.NRGBA{R: 143, G: 97, B: 55, A: 255} // #8f6137
	}

	c.fill(base)
	seed := uint32(149)
	if variant {
		seed = 179
	}
	for y := range 32 {
		for x := range 32 {
			h := tileHash(uint32(x), uint32(y), seed)
			switch h % 17 {
			case 0, 1:
				c.set(x, y, shadow)
			case 2:
				c.set(x, y, olive)
			case 3:
				if h%34 == 3 {
					c.set(x, y, ochre)
				}
			}
		}
	}
	if variant {
		// Fallen autumn leaves + olive grass tuft.
		drawGrassTuft(c, 22, 11, shadow, olive, ochre)
		c.set(7, 9, crimsonLeaf)
		c.set(8, 9, crimsonLeaf)
		c.set(8, 10, orangeLeaf)
		c.set(14, 24, orangeLeaf)
		c.set(15, 25, goldLeaf)
	} else {
		drawGrassTuft(c, 9, 21, shadow, olive, ochre)
		c.set(21, 8, orangeLeaf)
		c.set(22, 9, orangeLeaf)
		c.set(24, 23, crimsonLeaf)
		c.set(25, 23, goldLeaf)
	}
	return c
}

// -----------------------------------------------------------------------------
// 2. Player Spritesheet (128x128 = 4 cols x 4 rows of 32x32)
// -----------------------------------------------------------------------------

func buildPlayerSheet() *image.NRGBA {
	sheet := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	for row := range 4 {
		for col := range 4 {
			frame := drawPlayerFrame(row, col)
			frame.blitTo(sheet, col*32, row*32)
		}
	}
	return sheet
}

func drawPlayerFrame(dir, step int) *canvas {
	c := newCanvas(32, 32)
	outline := color.NRGBA{R: 27, G: 24, B: 36, A: 255} // #1b1824

	hatDark := color.NRGBA{R: 98, G: 60, B: 34, A: 255}
	hatMid := color.NRGBA{R: 138, G: 88, B: 48, A: 255}
	hatHi := color.NRGBA{R: 174, G: 118, B: 68, A: 255}
	gold := color.NRGBA{R: 244, G: 196, B: 74, A: 255}

	skin := color.NRGBA{R: 244, G: 200, B: 158, A: 255}
	skinShade := color.NRGBA{R: 214, G: 160, B: 120, A: 255}
	eye := color.NRGBA{R: 27, G: 24, B: 36, A: 255}

	scarfDark := color.NRGBA{R: 158, G: 32, B: 48, A: 255}
	scarfMid := color.NRGBA{R: 216, G: 52, B: 68, A: 255}
	scarfHi := color.NRGBA{R: 244, G: 98, B: 108, A: 255}

	cloakDark := color.NRGBA{R: 28, G: 84, B: 124, A: 255}
	cloakMid := color.NRGBA{R: 44, G: 122, B: 168, A: 255}
	cloakHi := color.NRGBA{R: 76, G: 164, B: 206, A: 255}

	tunic := color.NRGBA{R: 214, G: 190, B: 148, A: 255}
	belt := color.NRGBA{R: 108, G: 64, B: 36, A: 255}
	pants := color.NRGBA{R: 58, G: 52, B: 76, A: 255}
	bootMid := color.NRGBA{R: 92, G: 56, B: 36, A: 255}
	bootDark := color.NRGBA{R: 62, G: 36, B: 22, A: 255}

	packMid := color.NRGBA{R: 132, G: 84, B: 48, A: 255}
	packDark := color.NRGBA{R: 96, G: 58, B: 32, A: 255}
	bedroll := color.NRGBA{R: 202, G: 184, B: 126, A: 255}

	bob := 0
	if step == 1 || step == 3 {
		bob = -1
	}

	switch dir {
	case 0: // Walk Down
		// Boots & legs (feet at y=28, outline hits y=29)
		lBootY, rBootY := 26, 26
		if step == 1 {
			lBootY = 25
			rBootY = 27
		} else if step == 3 {
			lBootY = 27
			rBootY = 25
		}
		c.fillRect(12, 23, 3, 3, pants)
		c.fillRect(17, 23, 3, 3, pants)
		c.fillRect(11, lBootY, 4, 3, bootMid)
		c.fillRect(11, lBootY+2, 4, 1, bootDark)
		c.fillRect(17, rBootY, 4, 3, bootMid)
		c.fillRect(17, rBootY+2, 4, 1, bootDark)

		// Torso: cloak shoulders, inner tunic, belt, swinging hands
		ty := 17 + bob
		c.fillRect(10, ty, 12, 7, cloakMid)
		c.fillRect(18, ty, 4, 7, cloakDark)
		c.fillRect(10, ty, 3, 6, cloakHi)
		c.fillRect(13, ty+1, 6, 5, tunic)
		c.fillRect(11, ty+5, 10, 1, belt)
		c.fillRect(15, ty+5, 2, 1, gold)

		// Swinging arms/hands
		lArmY, rArmY := ty+2, ty+2
		if step == 1 {
			lArmY = ty + 1
			rArmY = ty + 3
		} else if step == 3 {
			lArmY = ty + 3
			rArmY = ty + 1
		}
		c.fillRect(9, lArmY, 2, 3, cloakMid)
		c.fillRect(9, lArmY+3, 2, 2, skin)
		c.fillRect(21, rArmY, 2, 3, cloakDark)
		c.fillRect(21, rArmY+3, 2, 2, skinShade)

		// Crimson scarf around neck + short tail
		c.fillRect(11, ty-1, 10, 2, scarfMid)
		c.fillRect(11, ty-1, 4, 1, scarfHi)
		c.fillRect(18, ty+1, 2, 2, scarfDark)
		if step == 1 {
			c.fillRect(19, ty+1, 2, 3, scarfMid)
		}

		// Face
		hy := 9 + bob
		c.fillRect(12, hy+2, 8, 5, skin)
		c.fillRect(12, hy+6, 8, 1, skinShade)
		// Crisp dark eyes
		c.fillRect(13, hy+3, 1, 2, eye)
		c.fillRect(18, hy+3, 1, 2, eye)

		// Wide-brim explorer hat
		c.fillRect(9, hy+1, 14, 2, hatDark)
		c.fillRect(10, hy, 12, 2, hatMid)
		c.fillRect(11, hy-3, 10, 4, hatMid)
		c.fillRect(11, hy-4, 8, 2, hatHi)
		c.fillRect(11, hy-1, 10, 1, gold)

	case 1: // Walk Up
		lBootY, rBootY := 26, 26
		if step == 1 {
			lBootY = 25
			rBootY = 27
		} else if step == 3 {
			lBootY = 27
			rBootY = 25
		}
		c.fillRect(12, 23, 3, 3, pants)
		c.fillRect(17, 23, 3, 3, pants)
		c.fillRect(11, lBootY, 4, 3, bootMid)
		c.fillRect(11, lBootY+2, 4, 1, bootDark)
		c.fillRect(17, rBootY, 4, 3, bootMid)
		c.fillRect(17, rBootY+2, 4, 1, bootDark)

		ty := 17 + bob
		// Cloak back + swaying hem
		c.fillRect(10, ty, 12, 7, cloakMid)
		c.fillRect(10, ty, 3, 7, cloakHi)
		c.fillRect(18, ty, 4, 7, cloakDark)

		lArmY, rArmY := ty+2, ty+2
		if step == 1 {
			lArmY = ty + 3
			rArmY = ty + 1
		} else if step == 3 {
			lArmY = ty + 1
			rArmY = ty + 3
		}
		c.fillRect(9, lArmY, 2, 3, cloakMid)
		c.fillRect(9, lArmY+3, 2, 2, skin)
		c.fillRect(21, rArmY, 2, 3, cloakDark)
		c.fillRect(21, rArmY+3, 2, 2, skinShade)

		// Backpack + rolled bedroll
		c.fillRect(12, ty-1, 8, 2, bedroll)
		c.fillRect(12, ty+1, 8, 5, packMid)
		c.fillRect(17, ty+1, 3, 5, packDark)
		c.fillRect(14, ty+2, 4, 1, gold)

		// Back of head/hair + scarf + hat (connected solidly to torso/backpack)
		hy := 9 + bob
		hair := color.NRGBA{R: 78, G: 48, B: 30, A: 255}
		c.fillRect(12, hy+2, 8, 4, hair)
		c.fillRect(11, hy+5, 10, 2, scarfMid)
		c.fillRect(11, hy+6, 10, 1, scarfDark)
		c.fillRect(9, hy+1, 14, 2, hatDark)
		c.fillRect(10, hy, 12, 2, hatMid)
		c.fillRect(11, hy-3, 10, 4, hatMid)
		c.fillRect(11, hy-4, 8, 2, hatHi)
		c.fillRect(11, hy-1, 10, 1, gold)

	case 2, 3: // Walk Left (2) / Walk Right (3)
		// Build facing left on temp canvas, mirror horizontally if dir==3.
		lc := newCanvas(32, 32)

		// Legs & boots stride
		switch step {
		case 0, 2:
			lc.fillRect(14, 23, 4, 3, pants)
			lc.fillRect(13, 26, 5, 3, bootMid)
			lc.fillRect(13, 28, 5, 1, bootDark)
		case 1: // Left leg forward, right leg back
			lc.fillRect(11, 23, 3, 3, pants)
			lc.fillRect(10, 26, 4, 3, bootMid)
			lc.fillRect(18, 23, 3, 3, pants)
			lc.fillRect(18, 25, 4, 3, bootDark)
		case 3: // Opposite stride
			lc.fillRect(18, 23, 3, 3, pants)
			lc.fillRect(18, 26, 4, 3, bootMid)
			lc.fillRect(11, 23, 3, 3, pants)
			lc.fillRect(10, 25, 4, 3, bootDark)
		}

		ty := 17 + bob
		// Backpack tucked on back (right side)
		lc.fillRect(19, ty+1, 3, 5, packMid)
		lc.fillRect(19, ty-1, 3, 2, bedroll)

		// Cloak torso
		lc.fillRect(12, ty, 8, 7, cloakMid)
		lc.fillRect(12, ty, 3, 6, cloakHi)
		lc.fillRect(17, ty, 3, 7, cloakDark)
		lc.fillRect(12, ty+5, 8, 1, belt)
		lc.fillRect(13, ty+5, 2, 1, gold)

		// Swinging arm
		armX := 14
		if step == 1 {
			armX = 16
		} else if step == 3 {
			armX = 12
		}
		lc.fillRect(armX, ty+1, 3, 4, cloakHi)
		lc.fillRect(armX, ty+5, 2, 2, skin)

		// Crimson scarf wrapping neck & trailing right
		lc.fillRect(11, ty-1, 9, 2, scarfMid)
		lc.fillRect(12, ty-1, 4, 1, scarfHi)
		tailLen := 4
		tailDy := 0
		if step == 1 {
			tailLen = 6
			tailDy = -1
		} else if step == 3 {
			tailLen = 5
			tailDy = 1
		}
		lc.fillRect(20, ty+tailDy, tailLen, 2, scarfMid)
		lc.fillRect(20, ty+1+tailDy, tailLen-1, 1, scarfDark)

		// Side profile face + single crisp dark eye
		hy := 9 + bob
		lc.fillRect(11, hy+2, 7, 5, skin)
		lc.fillRect(15, hy+2, 3, 5, skinShade)
		lc.fillRect(12, hy+3, 1, 2, eye)

		// Wide-brim hat facing left
		lc.fillRect(8, hy+1, 15, 2, hatDark)
		lc.fillRect(9, hy, 13, 2, hatMid)
		lc.fillRect(11, hy-3, 10, 4, hatMid)
		lc.fillRect(11, hy-4, 8, 2, hatHi)
		lc.fillRect(11, hy-1, 10, 1, gold)

		if dir == 2 {
			c = lc
		} else {
			for y := range 32 {
				for x := range 32 {
					col := lc.at(x, y)
					if col.A > 0 {
						c.set(31-x, y, col)
					}
				}
			}
		}
	}

	c.applyOutline(outline)
	return c
}

// -----------------------------------------------------------------------------
// 3. Props Spritesheet (256x256, 32x32 cell grid)
// -----------------------------------------------------------------------------

func buildPropsSheet() *image.NRGBA {
	sheet := image.NewNRGBA(image.Rect(0, 0, 256, 256))

	// Row 0..1 (y=0..64): 4 Trees (64x64 each)
	makeOakTree().blitTo(sheet, 0, 0)
	makePineTree().blitTo(sheet, 64, 0)
	makeMapleTree().blitTo(sheet, 128, 0)
	makePalmTree().blitTo(sheet, 192, 0)

	// Row 2..3 (y=64..128): Props
	makeMossyBoulder().blitTo(sheet, 0, 64)       // (0,64)-(32,96)
	makeStoneRuinPillar().blitTo(sheet, 32, 64)   // (32,64)-(64,128)
	makeFoliageBush().blitTo(sheet, 64, 64)       // (64,64)-(96,96)
	makeGrassTuft(false).blitTo(sheet, 96, 64)    // (96,64)-(128,96)
	makeGrassTuft(true).blitTo(sheet, 128, 64)    // (128,64)-(160,96)
	makeWildflower(false).blitTo(sheet, 160, 64)  // (160,64)-(192,96)
	makeWildflower(true).blitTo(sheet, 192, 64)   // (192,64)-(224,96)
	makeFlagpole().blitTo(sheet, 224, 64)         // (224,64)-(256,128)

	// Row 4 (y=128..160): 4 Campfire Animation Frames (32x32 each)
	for frame := range 4 {
		makeCampfireFrame(frame).blitTo(sheet, frame*32, 128)
	}

	// Row 5 (y=160..192): Outpost Flag & Highland Banner (64x32 each)
	makeFlag(false).blitTo(sheet, 0, 160)
	makeFlag(true).blitTo(sheet, 64, 160)

	// Row 6 (y=192..224): Particle Sprites (32x32 each)
	makeSparkParticle().blitTo(sheet, 0, 192)
	makeSmokeParticle().blitTo(sheet, 32, 192)
	makeRaindropParticle().blitTo(sheet, 64, 192)

	return sheet
}

func makeOakTree() *canvas {
	c := newCanvas(64, 64)
	barkDark := color.NRGBA{R: 68, G: 44, B: 30, A: 255}
	barkMid := color.NRGBA{R: 104, G: 68, B: 44, A: 255}
	barkLight := color.NRGBA{R: 134, G: 90, B: 58, A: 255}

	// Grooved trunk & flared roots (bottom at y=60)
	c.fillRect(27, 34, 10, 26, barkMid)
	c.fillRect(33, 34, 4, 26, barkDark)
	c.fillRect(27, 36, 2, 23, barkLight)
	c.fillRect(24, 56, 4, 4, barkMid)
	c.fillRect(36, 57, 4, 3, barkDark)
	c.fillRect(26, 59, 12, 2, barkDark)
	// Bark groove flecks
	c.fillRect(30, 44, 1, 7, barkDark)
	c.fillRect(32, 48, 1, 6, barkDark)

	dark := color.NRGBA{R: 28, G: 84, B: 46, A: 255}
	mid := color.NRGBA{R: 50, G: 134, B: 66, A: 255}
	light := color.NRGBA{R: 86, G: 174, B: 82, A: 255}
	hi := color.NRGBA{R: 132, G: 210, B: 102, A: 255}

	c.fillShadedCluster(32, 31, 21, 14, dark, mid, light, hi)
	c.fillShadedCluster(19, 25, 13, 11, dark, mid, light, hi)
	c.fillShadedCluster(45, 26, 13, 11, dark, mid, light, hi)
	c.fillShadedCluster(32, 16, 16, 12, dark, mid, light, hi)
	c.fillShadedCluster(25, 19, 11, 9, dark, mid, light, hi)

	c.applyOutline(color.NRGBA{R: 20, G: 38, B: 28, A: 255})
	return c
}

func makePineTree() *canvas {
	c := newCanvas(64, 64)
	trunkDark := color.NRGBA{R: 62, G: 40, B: 28, A: 255}
	trunkMid := color.NRGBA{R: 92, G: 60, B: 40, A: 255}
	c.fillRect(28, 46, 8, 14, trunkMid)
	c.fillRect(33, 46, 3, 14, trunkDark)

	deep := color.NRGBA{R: 22, G: 68, B: 48, A: 255}
	mid := color.NRGBA{R: 36, G: 106, B: 70, A: 255}
	light := color.NRGBA{R: 58, G: 146, B: 86, A: 255}
	hi := color.NRGBA{R: 96, G: 184, B: 108, A: 255}

	tiers := []struct {
		topY, botY int
		halfW      float64
	}{
		{30, 50, 22},
		{20, 39, 18},
		{11, 28, 13},
		{4, 17, 9},
	}
	for _, tier := range tiers {
		h := float64(tier.botY - tier.topY)
		for y := tier.topY; y <= tier.botY; y++ {
			t := float64(y-tier.topY) / h
			span := int(math.Round(tier.halfW * t))
			for dx := -span; dx <= span; dx++ {
				// Scalloped bough fringe at tier bottom.
				if y == tier.botY && (absInt(dx)%4 == 1) {
					continue
				}
				col := mid
				switch {
				case y >= tier.botY-2:
					col = deep
				case dx < -span/3 && t < 0.75:
					col = hi
				case dx < 2:
					col = light
				case dx > span/2:
					col = deep
				}
				c.set(32+dx, y, col)
			}
		}
	}

	c.applyOutline(color.NRGBA{R: 16, G: 34, B: 28, A: 255})
	return c
}

func makeMapleTree() *canvas {
	c := newCanvas(64, 64)
	barkDark := color.NRGBA{R: 72, G: 48, B: 42, A: 255}
	barkMid := color.NRGBA{R: 108, G: 76, B: 64, A: 255}
	barkLight := color.NRGBA{R: 138, G: 102, B: 86, A: 255}

	c.fillRect(27, 34, 9, 26, barkMid)
	c.fillRect(33, 34, 3, 26, barkDark)
	c.fillRect(27, 36, 2, 22, barkLight)
	c.fillRect(24, 57, 15, 3, barkDark)

	dark := color.NRGBA{R: 142, G: 40, B: 34, A: 255}
	mid := color.NRGBA{R: 204, G: 72, B: 38, A: 255}
	light := color.NRGBA{R: 236, G: 126, B: 44, A: 255}
	hi := color.NRGBA{R: 250, G: 188, B: 64, A: 255}

	c.fillShadedCluster(32, 30, 20, 13, dark, mid, light, hi)
	c.fillShadedCluster(19, 25, 12, 11, dark, mid, light, hi)
	c.fillShadedCluster(45, 26, 12, 10, dark, mid, light, hi)
	c.fillShadedCluster(32, 15, 15, 11, dark, mid, light, hi)

	c.applyOutline(color.NRGBA{R: 54, G: 20, B: 22, A: 255})
	return c
}

func makePalmTree() *canvas {
	c := newCanvas(64, 64)
	trunkDark := color.NRGBA{R: 108, G: 74, B: 44, A: 255}
	trunkMid := color.NRGBA{R: 148, G: 104, B: 64, A: 255}
	trunkLight := color.NRGBA{R: 178, G: 132, B: 86, A: 255}

	for y := 20; y < 61; y++ {
		t := float64(61-y) / 41.0
		cx := int(math.Round(28.0 + math.Sin(t*1.65)*6.5))
		halfW := 2
		if y > 53 {
			halfW = 3
		}
		for dx := -halfW; dx <= halfW; dx++ {
			col := trunkMid
			if dx == -halfW {
				col = trunkLight
			} else if dx == halfW || y%4 == 0 {
				col = trunkDark
			}
			c.set(cx+dx, y, col)
		}
	}

	frondDark := color.NRGBA{R: 42, G: 118, B: 48, A: 255}
	frondMid := color.NRGBA{R: 76, G: 162, B: 62, A: 255}
	frondHi := color.NRGBA{R: 128, G: 204, B: 82, A: 255}

	crownX, crownY := 34.0, 19.0
	for _, ang := range []float64{-2.78, -2.02, -0.92, -0.18, 0.52} {
		dx := math.Cos(ang)
		dy := math.Sin(ang)
		for s := 1.0; s <= 21.0; s += 0.55 {
			archY := s*s*0.028 - s*0.16
			px := int(math.Round(crownX + dx*s))
			py := int(math.Round(crownY + dy*s*0.64 + archY))
			col := frondMid
			if s < 8 {
				col = frondHi
			} else if s > 15 {
				col = frondDark
			}
			c.fillEllipse(float64(px), float64(py), 1.8, 1.4, col)
			if int(s)%3 == 0 {
				c.set(px, py+2, frondDark)
			}
		}
	}

	coco := color.NRGBA{R: 92, G: 58, B: 34, A: 255}
	c.fillEllipse(32, 22, 2.2, 2.2, coco)
	c.fillEllipse(36, 22, 2.2, 2.2, coco)

	c.applyOutline(color.NRGBA{R: 24, G: 46, B: 24, A: 255})
	return c
}

func makeMossyBoulder() *canvas {
	c := newCanvas(32, 32)
	dark := color.NRGBA{R: 72, G: 80, B: 94, A: 255}
	mid := color.NRGBA{R: 112, G: 124, B: 140, A: 255}
	light := color.NRGBA{R: 158, G: 170, B: 186, A: 255}
	hi := color.NRGBA{R: 186, G: 198, B: 212, A: 255}
	moss := color.NRGBA{R: 76, G: 146, B: 66, A: 255}
	mossHi := color.NRGBA{R: 118, G: 192, B: 88, A: 255}

	c.fillShadedCluster(16, 19, 11.5, 8.2, dark, mid, light, hi)
	// Flatten boulder base at y=27..28
	c.fillRect(6, 26, 20, 2, dark)
	c.fillRect(6, 28, 20, 4, color.NRGBA{})

	// Emerald moss cap on top-left ridge
	c.fillEllipse(13, 13, 5.2, 2.3, moss)
	c.fillEllipse(11, 12, 3.0, 1.3, mossHi)
	c.set(17, 15, moss)

	c.applyOutline(color.NRGBA{R: 32, G: 36, B: 46, A: 255})
	return c
}

func makeStoneRuinPillar() *canvas {
	c := newCanvas(32, 64)
	sandHi := color.NRGBA{R: 218, G: 196, B: 154, A: 255}
	sandMid := color.NRGBA{R: 180, G: 154, B: 112, A: 255}
	sandDark := color.NRGBA{R: 126, G: 104, B: 74, A: 255}
	moss := color.NRGBA{R: 72, G: 140, B: 64, A: 255}
	mossHi := color.NRGBA{R: 114, G: 186, B: 86, A: 255}

	// Stepped base plinth (bottom at y=60)
	c.fillRect(7, 54, 18, 6, sandMid)
	c.fillRect(7, 54, 18, 2, sandHi)
	c.fillRect(20, 54, 5, 6, sandDark)
	c.fillRect(9, 50, 14, 4, sandMid)
	c.fillRect(19, 50, 4, 4, sandDark)

	// Column shaft with chipped angled top
	c.fillRect(10, 16, 12, 34, sandMid)
	c.fillRect(10, 16, 3, 34, sandHi)
	c.fillRect(19, 16, 3, 34, sandDark)
	// Chipped broken crown
	c.fillRect(10, 12, 7, 4, sandHi)
	c.fillRect(14, 14, 5, 2, sandMid)
	// Fluting cracks
	c.fillRect(14, 20, 1, 24, sandDark)
	c.fillRect(17, 24, 1, 18, sandDark)
	// Moss vine draping down left side
	c.fillRect(10, 12, 5, 4, moss)
	c.fillRect(11, 12, 3, 2, mossHi)
	c.fillRect(10, 16, 3, 12, moss)
	c.fillRect(10, 28, 2, 7, mossHi)
	c.fillRect(12, 33, 2, 5, moss)

	c.applyOutline(color.NRGBA{R: 40, G: 34, B: 30, A: 255})
	return c
}

func makeFoliageBush() *canvas {
	c := newCanvas(32, 32)
	dark := color.NRGBA{R: 32, G: 90, B: 48, A: 255}
	mid := color.NRGBA{R: 54, G: 138, B: 66, A: 255}
	light := color.NRGBA{R: 86, G: 174, B: 82, A: 255}
	hi := color.NRGBA{R: 126, G: 208, B: 102, A: 255}

	c.fillShadedCluster(16, 20, 12, 8.5, dark, mid, light, hi)
	c.fillShadedCluster(9, 18, 7, 6.5, dark, mid, light, hi)
	c.fillShadedCluster(23, 19, 7, 6.5, dark, mid, light, hi)
	c.fillShadedCluster(16, 13, 9, 7.5, dark, mid, light, hi)

	// Bright crimson berries with crisp 1px shine
	berry := color.NRGBA{R: 226, G: 60, B: 78, A: 255}
	berryHi := color.NRGBA{R: 255, G: 152, B: 162, A: 255}
	for _, b := range [][2]int{{10, 16}, {20, 14}, {15, 22}, {22, 21}} {
		c.fillRect(b[0], b[1], 2, 2, berry)
		c.set(b[0], b[1], berryHi)
	}

	c.applyOutline(color.NRGBA{R: 22, G: 48, B: 30, A: 255})
	return c
}

func makeGrassTuft(variant bool) *canvas {
	c := newCanvas(32, 32)
	base := color.NRGBA{R: 52, G: 118, B: 48, A: 255}
	mid := color.NRGBA{R: 88, G: 172, B: 70, A: 255}
	tip := color.NRGBA{R: 156, G: 226, B: 106, A: 255}

	type blade struct{ x0, xTip, topY int }
	blades := []blade{
		{13, 8, 15},
		{15, 14, 11},
		{17, 20, 13},
		{18, 23, 18},
	}
	if variant {
		blades = []blade{
			{13, 9, 13},
			{15, 16, 10},
			{17, 21, 14},
			{19, 24, 17},
		}
	}

	const botY = 30
	for _, b := range blades {
		span := botY - b.topY
		for y := b.topY; y <= botY; y++ {
			t := float64(botY-y) / float64(span)
			x := int(math.Round(float64(b.x0) + float64(b.xTip-b.x0)*t*t))
			col := mid
			if t < 0.28 {
				col = base
			} else if t > 0.70 {
				col = tip
			}
			c.set(x, y, col)
			if t < 0.55 {
				c.set(x+1, y, base)
			}
		}
	}
	return c
}

func makeWildflower(magenta bool) *canvas {
	c := newCanvas(32, 32)
	stem := color.NRGBA{R: 54, G: 132, B: 54, A: 255}
	leaf := color.NRGBA{R: 88, G: 174, B: 74, A: 255}
	petal := color.NRGBA{R: 250, G: 214, B: 74, A: 255}
	center := color.NRGBA{R: 216, G: 118, B: 38, A: 255}
	if magenta {
		petal = color.NRGBA{R: 232, G: 96, B: 176, A: 255}
		center = color.NRGBA{R: 252, G: 234, B: 120, A: 255}
	}

	// Stems & leaves anchored around y=29
	c.fillRect(11, 19, 1, 10, stem)
	c.fillRect(16, 16, 1, 13, stem)
	c.fillRect(21, 20, 1, 9, stem)
	c.fillRect(9, 24, 2, 2, leaf)
	c.fillRect(17, 23, 2, 2, leaf)
	c.fillRect(22, 25, 2, 2, leaf)

	for _, fl := range [][2]int{{11, 18}, {16, 15}, {21, 19}} {
		c.set(fl[0]-1, fl[1], petal)
		c.set(fl[0]+1, fl[1], petal)
		c.set(fl[0], fl[1]-1, petal)
		c.set(fl[0], fl[1]+1, petal)
		c.set(fl[0]-1, fl[1]-1, petal)
		c.set(fl[0]+1, fl[1]+1, petal)
		c.set(fl[0], fl[1], center)
	}
	c.applyOutline(color.NRGBA{R: 30, G: 58, B: 28, A: 255})
	return c
}

func makeFlagpole() *canvas {
	c := newCanvas(32, 64)
	woodDark := color.NRGBA{R: 78, G: 50, B: 32, A: 255}
	woodMid := color.NRGBA{R: 122, G: 82, B: 50, A: 255}
	woodLight := color.NRGBA{R: 158, G: 112, B: 72, A: 255}
	gold := color.NRGBA{R: 244, G: 198, B: 70, A: 255}
	goldHi := color.NRGBA{R: 255, G: 242, B: 168, A: 255}
	iron := color.NRGBA{R: 64, G: 68, B: 78, A: 255}

	c.fillRect(14, 9, 4, 50, woodMid)
	c.fillRect(14, 9, 1, 50, woodLight)
	c.fillRect(17, 9, 1, 50, woodDark)
	// Brass finial orb
	c.fillRect(13, 4, 6, 5, gold)
	c.fillRect(14, 5, 2, 2, goldHi)
	// Iron base collar
	c.fillRect(13, 56, 6, 4, iron)

	c.applyOutline(color.NRGBA{R: 28, G: 22, B: 20, A: 255})
	return c
}

func makeCampfireFrame(frame int) *canvas {
	c := newCanvas(32, 32)
	stoneDark := color.NRGBA{R: 72, G: 76, B: 86, A: 255}
	stoneLight := color.NRGBA{R: 134, G: 140, B: 152, A: 255}
	wood := color.NRGBA{R: 88, G: 54, B: 34, A: 255}
	woodDark := color.NRGBA{R: 58, G: 36, B: 22, A: 255}

	// River stone ring centered at (16, 23)
	for i := range 8 {
		ang := float64(i) * (2.0 * math.Pi / 8.0)
		sx := 16.0 + math.Cos(ang)*9.5
		sy := 23.0 + math.Sin(ang)*4.5
		c.fillEllipse(sx, sy, 2.8, 2.2, stoneDark)
		c.fillEllipse(sx-0.5, sy-0.5, 1.8, 1.3, stoneLight)
	}
	// Crossed logs
	c.fillRect(9, 20, 14, 3, wood)
	c.fillRect(11, 18, 10, 5, woodDark)
	c.fillRect(12, 19, 8, 3, wood)

	// 4 distinct flickering flame frames
	flameOuter := color.NRGBA{R: 234, G: 76, B: 32, A: 255}
	flameMid := color.NRGBA{R: 250, G: 156, B: 42, A: 255}
	flameCore := color.NRGBA{R: 255, G: 232, B: 108, A: 255}
	spark := color.NRGBA{R: 255, G: 244, B: 168, A: 255}

	lean := []int{-1, 0, 2, -2}[frame]
	height := []int{11, 13, 10, 12}[frame]
	for dy := range height {
		t := float64(dy) / float64(height)
		y := 21 - dy
		cx := 16.0 + float64(lean)*t*t
		rx := (1.0 - t*0.82) * 5.2
		for dx := -int(math.Ceil(rx)); dx <= int(math.Ceil(rx)); dx++ {
			dist := math.Abs(float64(dx)) / max(0.5, rx)
			if dist > 1.0 {
				continue
			}
			col := flameOuter
			if dist < 0.65 && t < 0.78 {
				col = flameMid
			}
			if dist < 0.38 && t < 0.50 {
				col = flameCore
			}
			c.set(int(math.Round(cx))+dx, y, col)
		}
	}
	// Rising spark tongue per frame
	c.set(16+lean, 8-frame%2, spark)
	if frame%2 == 1 {
		c.set(14-lean, 11, flameMid)
	}

	c.applyOutline(color.NRGBA{R: 30, G: 26, B: 34, A: 255})
	return c
}

func makeFlag(highland bool) *canvas {
	c := newCanvas(64, 32)
	primary := color.NRGBA{R: 188, G: 42, B: 52, A: 255}
	shade := color.NRGBA{R: 138, G: 26, B: 38, A: 255}
	trim := color.NRGBA{R: 244, G: 198, B: 74, A: 255}
	crest := color.NRGBA{R: 254, G: 234, B: 152, A: 255}
	stripe := primary
	outline := color.NRGBA{R: 48, G: 16, B: 22, A: 255}

	if highland {
		primary = color.NRGBA{R: 36, G: 86, B: 158, A: 255} // Royal cobalt
		shade = color.NRGBA{R: 24, G: 58, B: 114, A: 255}
		stripe = color.NRGBA{R: 235, G: 152, B: 44, A: 255} // Amber stripe
		trim = color.NRGBA{R: 246, G: 224, B: 118, A: 255}
		outline = color.NRGBA{R: 22, G: 30, B: 52, A: 255}
	}

	for y := 2; y < 30; y++ {
		notch := int(math.Abs(float64(y)-16.0) * 0.55)
		maxX := 53 + notch
		for x := 1; x <= maxX; x++ {
			col := primary
			if highland && y >= 13 && y <= 18 {
				col = stripe
			}
			if y <= 3 || y >= 28 || x <= 2 || x >= maxX-1 {
				col = trim
			} else if y > 21 {
				col = shade
			}
			c.set(x, y, col)
		}
	}

	// Heraldic diamond emblem
	c.fillEllipse(24, 16, 5.5, 5.5, trim)
	c.fillEllipse(24, 16, 3.0, 3.0, crest)

	c.applyOutline(outline)
	return c
}

func makeSparkParticle() *canvas {
	c := newCanvas(32, 32)
	const cx, cy = 16.0, 16.0
	const rad = 11.0
	for y := range 32 {
		dy := (float64(y) + 0.5 - cy) / rad
		for x := range 32 {
			dx := (float64(x) + 0.5 - cx) / rad
			r2 := dx*dx + dy*dy
			if r2 >= 1.0 {
				continue
			}
			a := (1.0 - r2) * (1.0 - r2)
			c.set(x, y, color.NRGBA{R: 255, G: 244, B: 196, A: uint8(math.Round(a * 255.0))})
		}
	}
	return c
}

func makeSmokeParticle() *canvas {
	c := newCanvas(32, 32)
	const cx, cy = 16.0, 16.0
	const rad = 13.0
	for y := range 32 {
		dy := (float64(y) + 0.5 - cy) / rad
		for x := range 32 {
			dx := (float64(x) + 0.5 - cx) / rad
			r := math.Hypot(dx, dy)
			if r >= 1.0 {
				continue
			}
			a := (1.0 - r) * 0.65
			c.set(x, y, color.NRGBA{R: 224, G: 230, B: 240, A: uint8(math.Round(a * 255.0))})
		}
	}
	return c
}

func makeRaindropParticle() *canvas {
	c := newCanvas(32, 32)
	for y := 6; y < 26; y++ {
		t := float64(y-6) / 19.0
		a := math.Sin(t * math.Pi)
		alpha := uint8(math.Round(a * 225.0))
		c.set(15, y, color.NRGBA{R: 205, G: 232, B: 255, A: alpha})
		c.set(16, y, color.NRGBA{R: 220, G: 242, B: 255, A: alpha})
	}
	return c
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
