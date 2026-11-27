package main

import (
	"image/color"
	"math"
	"path/filepath"
)

func generateBackdropAssets(srcDir string) error {
	dir := filepath.Join(srcDir, "backdrops")
	jobs := []struct {
		name string
		make func() *canvas
	}{
		{"arena_bg.png", func() *canvas { return makeArenaBackdrop(800, 600) }},
		{"castle_bg.png", func() *canvas { return makeTwilightCastleBackdrop(800, 600) }},
		{"twilight_glade_bg.png", func() *canvas { return makeTwilightGladeBackdrop(800, 600) }},
		{"meadow_bg.png", func() *canvas { return makeMeadowBackdrop(800, 600) }},
		{"clearing_bg.png", func() *canvas { return makeClearingBackdrop(800, 600) }},
		{"vfx_stage_bg.png", func() *canvas { return makeVFXStageBackdrop(800, 600) }},
		{"cosmic_bg.png", func() *canvas { return makeCosmicBackdrop(800, 600) }},
		{"courtyard_bg.png", func() *canvas { return makeCourtyardBackdrop(800, 600) }},
		{"transitions_courtyard.png", func() *canvas { return makeTransitionsCourtyardBackdrop(800, 600) }},
		{"transitions_shrine.png", func() *canvas { return makeTransitionsShrineBackdrop(800, 600) }},
		{"transitions_neon.png", func() *canvas { return makeTransitionsNeonBackdrop(800, 600) }},
	}

	for _, job := range jobs {
		c := job.make()
		if err := c.savePNG(filepath.Join(dir, job.name)); err != nil {
			return err
		}
	}
	return nil
}

// 1. basic -> arena_bg.png (800x600)
func makeArenaBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fill(rgb(18, 23, 34))

	const (
		ax = 48
		ay = 104
	)
	aw := w - 96
	ah := h - 148

	c.fillRect(ax-4, ay-4, aw+8, ah+8, rgba(44, 96, 144, 150))
	c.fillRect(ax-3, ay-3, aw+6, ah+6, rgb(56, 118, 168))
	c.fillRect(ax, ay, aw, ah, rgb(28, 36, 52))

	const tile = 44
	for y := ay; y < ay+ah; y += tile {
		for x := ax; x < ax+aw; x += tile {
			tw := min(tile-2, ax+aw-x-1)
			th := min(tile-2, ay+ah-y-1)
			if tw <= 0 || th <= 0 {
				continue
			}
			col := rgb(34, 44, 62)
			if (((x - ax) / tile) + ((y - ay) / tile))%2 == 1 {
				col = rgb(30, 39, 56)
			}
			c.fillRect(x+1, y+1, tw, th, col)
		}
	}

	cx := float64(ax + aw/2)
	cy := float64(ay + ah/2)
	c.fillRing(cx, cy, 68, 3.0, rgb(52, 84, 118))
	c.fillRing(cx, cy, 24, 1.5, rgba(64, 108, 150, 140))
	c.fillCircle(cx, cy, 6, rgb(68, 132, 184))
	return c
}

// 2. cloth -> castle_bg.png (800x600)
func makeTwilightCastleBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)

	skyTop := rgb(16, 22, 52)
	skyMid := rgb(72, 48, 96)
	skyLow := rgb(214, 108, 84)
	skyGlow := rgb(245, 168, 96)
	horizonY := 378

	for y := range horizonY {
		t := float64(y) / float64(horizonY)
		var rowCol color.NRGBA
		switch {
		case t < 0.48:
			rowCol = lerpColor(skyTop, skyMid, t/0.48)
		case t < 0.85:
			rowCol = lerpColor(skyMid, skyLow, (t-0.48)/0.37)
		default:
			rowCol = lerpColor(skyLow, skyGlow, (t-0.85)/0.15)
		}
		for x := range w {
			c.setOpaque(x, y, rowCol)
		}
	}

	sunX, sunY := 448.0, 366.0
	for y := 230; y < horizonY; y++ {
		dy := float64(y) - sunY
		for x := 240; x < 660; x++ {
			dx := float64(x) - sunX
			d := math.Hypot(dx, dy)
			if d < 145 {
				glow := math.Pow(1.0-d/145.0, 2.2)
				c.blend(x, y, rgb(255, 205, 132), glow*0.42)
			}
		}
	}
	c.fillCircle(sunX, sunY, 26, rgba(255, 228, 165, 190))

	stars := [][3]float64{
		{612, 46, 1.4}, {664, 82, 1.1}, {728, 38, 1.6}, {760, 108, 1.2},
		{596, 118, 1.0}, {694, 134, 1.3}, {228, 116, 1.1}, {356, 128, 1.2},
		{482, 118, 1.0}, {546, 74, 1.3}, {38, 92, 1.2}, {28, 178, 1.1},
	}
	for _, st := range stars {
		c.fillCircle(st[0], st[1], st[2], rgba(245, 242, 255, 195))
	}

	seaTop := rgb(28, 44, 74)
	seaBot := rgb(15, 26, 46)
	for y := horizonY; y < h; y++ {
		t := float64(y-horizonY) / float64(h-horizonY)
		base := lerpColor(seaTop, seaBot, t)
		wave := math.Sin(float64(y)*0.55) * 3.0
		for x := range w {
			col := base
			dx := math.Abs(float64(x) - sunX)
			shimmerWidth := 32.0 + t*95.0
			if dx < shimmerWidth && y < 485 {
				ripple := math.Max(0, math.Sin(float64(x)*0.16+float64(y)*0.9+wave))
				factor := (1.0 - dx/shimmerWidth) * ripple * (1.0 - t*0.85) * 0.55
				col = lerpColor(col, rgb(248, 174, 108), factor)
			}
			c.setOpaque(x, y, col)
		}
	}

	for x := range w {
		fx := float64(x)
		leftRidge := 356.0 + 18.0*math.Sin(fx*0.011) + 7.0*math.Cos(fx*0.031)
		if x < 310 {
			for y := int(leftRidge); y < horizonY; y++ {
				c.setOpaque(x, y, rgb(30, 28, 52))
			}
		}
		if x > 555 {
			rightRidge := 352.0 + 14.0*math.Sin(fx*0.015+1.2)
			for y := int(rightRidge); y < horizonY; y++ {
				c.setOpaque(x, y, rgb(28, 26, 48))
			}
		}
	}

	drawStoneBlock := func(bx, by, bw, bh int, baseCol color.NRGBA) {
		for y := by; y < by+bh; y++ {
			for x := bx; x < bx+bw; x++ {
				noise := math.Sin(float64(x)*0.27+float64(y)*0.19)*6.0 +
					math.Cos(float64(x)*0.13-float64(y)*0.31)*4.0
				col := rgb(
					clampByte(float64(baseCol.R)+noise),
					clampByte(float64(baseCol.G)+noise),
					clampByte(float64(baseCol.B)+noise),
				)
				if x == bx+bw-1 || y == by+bh-1 {
					col = lerpColor(col, rgb(18, 22, 32), 0.45)
				} else if x == bx || y == by {
					col = lerpColor(col, rgb(120, 126, 148), 0.22)
				}
				c.setOpaque(x, y, col)
			}
		}
	}

	drawStoneWall := func(wx, wy, ww, wh, brickW, brickH int, baseCol color.NRGBA) {
		row := 0
		for y := wy; y < wy+wh; y += brickH {
			offset := 0
			if row%2 == 1 {
				offset = brickW / 2
			}
			for x := wx - offset; x < wx+ww; x += brickW {
				x0 := max(wx, x)
				x1 := min(wx+ww, x+brickW)
				y1 := min(wy+wh, y+brickH)
				if x1 > x0 && y1 > y {
					drawStoneBlock(x0, y, x1-x0, y1-y, baseCol)
				}
			}
			row++
		}
	}

	towerStone := rgb(66, 72, 88)
	wallStone := rgb(56, 62, 78)
	capStone := rgb(88, 94, 112)

	// Left main tower
	drawStoneWall(60, 288, 104, h-288, 26, 16, towerStone)
	drawStoneBlock(54, 284, 116, 10, capStone)
	for _, mx := range []int{58, 98, 138} {
		drawStoneBlock(mx, 268, 26, 18, capStone)
	}
	c.fillRect(108, 342, 8, 34, rgb(18, 20, 30))
	c.fillRect(102, 355, 20, 5, rgb(18, 20, 30))
	c.fillRect(110, 346, 4, 26, rgba(235, 158, 74, 140))

	// Center curtain wall + merlon pillars
	drawStoneWall(164, 444, 472, h-444, 28, 16, wallStone)
	drawStoneBlock(164, 438, 472, 10, capStone)
	for _, mx := range []int{190, 248, 582} {
		drawStoneBlock(mx, 418, 28, 20, capStone)
	}
	drawStoneWall(306, 346, 40, 96, 20, 14, towerStone)
	drawStoneBlock(302, 340, 48, 8, capStone)
	drawStoneWall(532, 346, 40, 96, 20, 14, towerStone)
	drawStoneBlock(528, 340, 48, 8, capStone)

	// Right watchtower
	drawStoneWall(636, 178, 112, h-178, 28, 16, towerStone)
	drawStoneBlock(630, 174, 124, 10, capStone)
	for _, mx := range []int{634, 678, 722} {
		drawStoneBlock(mx, 158, 28, 18, capStone)
	}
	c.fillRect(688, 445, 10, 38, rgb(18, 20, 30))
	c.fillRect(690, 449, 6, 30, rgba(225, 148, 68, 115))

	for y := 268; y < h; y++ {
		c.blend(163, y, rgb(245, 162, 102), 0.25)
	}

	// Main tower flagpole
	c.fillRect(104, 276, 16, 10, rgb(38, 42, 54))
	c.fillRect(109, 132, 6, 146, rgb(48, 54, 68))
	c.fillRect(110, 132, 2, 146, rgb(118, 128, 148))
	c.fillCircle(112, 128, 6.5, rgb(224, 182, 74))
	c.fillCircle(110.5, 126.5, 2.5, rgb(255, 242, 184))

	// Merlon tie-rings
	for _, rx := range []float64{344, 534} {
		c.fillCircle(rx, 358, 5.0, rgb(46, 52, 66))
		c.fillCircle(rx, 358, 2.2, rgb(214, 176, 82))
	}

	// Watchtower banner crossbar
	c.fillRect(622, 214, 108, 6, rgb(46, 52, 66))
	c.fillRect(622, 215, 108, 2, rgb(122, 132, 154))
	c.fillRect(646, 220, 8, 14, rgb(38, 42, 54))
	c.fillRect(698, 220, 8, 14, rgb(38, 42, 54))
	c.fillCircle(620, 217, 5.0, rgb(214, 176, 82))
	c.fillCircle(732, 217, 5.0, rgb(214, 176, 82))
	return c
}

// 3. foliage -> twilight_glade_bg.png (800x600)
func makeTwilightGladeBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	topCol := rgb(20, 30, 48)
	midCol := rgb(46, 76, 96)
	horCol := rgb(136, 158, 144)

	for y := range 350 {
		var col color.NRGBA
		if y < 190 {
			col = lerpColor(topCol, midCol, float64(y)/190.0)
		} else {
			col = lerpColor(midCol, horCol, float64(y-190)/160.0)
		}
		for x := range w {
			c.setOpaque(x, y, col)
		}
	}

	// Soft moonlight halo & moon disk
	for y := 40; y < 240; y++ {
		dy := float64(y) - 140.0
		for x := 550; x < 750; x++ {
			dx := float64(x) - 650.0
			d := math.Hypot(dx, dy)
			if d < 96 {
				g := math.Pow(1.0-d/96.0, 2.2)
				c.blend(x, y, rgb(248, 240, 206), g*0.35)
			}
		}
	}
	c.fillCircle(650, 140, 42, rgb(244, 234, 196))
	c.fillCircle(650, 140, 32, rgb(255, 248, 222))

	// Rolling distant & foreground hills
	c.fillCircle(180, 480, 260, rgb(44, 78, 62))
	c.fillCircle(610, 495, 290, rgb(38, 70, 56))
	c.fillRect(0, 350, w, h-350, rgb(42, 76, 52))
	c.fillRect(0, 430, w, h-430, rgb(34, 64, 44))
	c.fillRect(0, 520, w, h-520, rgb(26, 50, 36))
	return c
}

// 4. grass -> meadow_bg.png (800x600)
func makeMeadowBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	const tile = 40
	for y := 0; y < h; y += tile {
		for x := 0; x < w; x += tile {
			col := rgb(66, 108, 53)
			if ((x/tile)+(y/tile))%2 == 0 {
				col = rgb(72, 116, 58)
			}
			c.fillRect(x, y, tile, tile, col)
		}
	}

	// Warm sandy dirt clearing & footpath
	c.fillCircle(400, 340, 82, rgb(158, 136, 96))
	c.fillCircle(400, 340, 68, rgb(174, 150, 108))

	stones := [][3]float64{
		{385, 295, 16},
		{416, 326, 18},
		{386, 360, 15},
		{412, 392, 16},
	}
	for _, st := range stones {
		c.fillCircle(st[0], st[1]+2, st[2], rgb(116, 104, 82))
		c.fillCircle(st[0], st[1], st[2]-1.5, rgb(186, 182, 170))
		c.fillCircle(st[0]-3, st[1]-3, st[2]*0.38, rgba(214, 210, 198, 180))
	}
	return c
}

// 5. orderable -> clearing_bg.png (800x600)
func makeClearingBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	const tile = 48
	for y := 0; y < h; y += tile {
		for x := 0; x < w; x += tile {
			col := rgb(78, 104, 62)
			if ((x/tile)+(y/tile))%2 == 1 {
				col = rgb(70, 95, 56)
			}
			c.fillRect(x, y, tile, tile, col)
		}
	}

	// Winding woodland stone footpath
	c.fillRect(366, 84, 68, h-108, rgb(144, 128, 98))
	c.fillRect(80, 294, w-160, 56, rgb(144, 128, 98))
	c.fillCircle(400, 322, 68, rgb(158, 142, 112))

	leaves := [][2]int{
		{130, 240}, {260, 260}, {510, 245}, {620, 265},
		{180, 410}, {320, 430}, {490, 420}, {675, 435},
	}
	for i, lf := range leaves {
		col := rgb(214, 118, 44)
		if i%2 == 1 {
			col = rgb(192, 66, 52)
		}
		c.fillRect(lf[0], lf[1], 6, 4, col)
		c.fillRect(lf[0]+14, lf[1]+8, 5, 4, rgb(236, 174, 64))
	}
	return c
}

// 6. particles -> vfx_stage_bg.png (800x600)
func makeVFXStageBackdrop(width, height int) *canvas {
	c := newCanvas(width, height)
	const horizonY = 396.0
	cx := float64(width) * 0.5
	floorGlowY := 418.0

	for y := range height {
		fy := float64(y)
		for x := range width {
			fx := float64(x)
			var r, g, b float64
			if fy < horizonY {
				t := fy / horizonY
				r = lerpF(11, 22, t)
				g = lerpF(14, 28, t)
				b = lerpF(23, 42, t)
				rib := math.Abs(math.Mod(fx+24, 160) - 80)
				if rib < 2.0 {
					r += 3.5
					g += 4.5
					b += 7.0
				}
			} else {
				t := (fy - horizonY) / (float64(height) - horizonY)
				r = lerpF(19, 9, t)
				g = lerpF(24, 11, t)
				b = lerpF(35, 18, t)

				depth := (fy - horizonY) + 28.0
				perspX := (fx - cx) / depth
				if math.Abs(math.Mod(perspX*12.0+100.0, 1.0)-0.5) > 0.475 {
					r += 5.0 * (1.0 - t)
					g += 7.0 * (1.0 - t)
					b += 11.0 * (1.0 - t)
				}
				rowSpacing := math.Mod(math.Sqrt(depth)*3.2, 1.0)
				if rowSpacing < 0.055 {
					r += 4.0 * (1.0 - t)
					g += 6.0 * (1.0 - t)
					b += 9.0 * (1.0 - t)
				}
			}

			dx := (fx - cx) / 260.0
			dy := (fy - floorGlowY) / 120.0
			glowDist := math.Hypot(dx, dy)
			if glowDist < 1.0 {
				glow := math.Pow(1.0-glowDist, 2.2)
				r += 20.0 * glow
				g += 28.0 * glow
				b += 44.0 * glow
			}

			vx := (fx - cx) / cx
			vy := (fy - float64(height)*0.5) / (float64(height) * 0.5)
			vig := clampF(1.0-0.36*(vx*vx*0.75+vy*vy), 0.45, 1.0)

			c.setOpaque(x, y, rgb(clampByte(r*vig), clampByte(g*vig), clampByte(b*vig)))
		}
	}

	c.fillRect(0, 0, 38, height, rgb(10, 13, 20))
	c.fillRect(width-38, 0, 38, height, rgb(10, 13, 20))
	c.fillRect(38, 0, 2, height, rgb(38, 50, 72))
	c.fillRect(width-40, 0, 2, height, rgb(38, 50, 72))
	c.fillRect(40, int(horizonY)-1, width-80, 2, rgb(44, 58, 82))

	centerX := width / 2
	c.fillRect(centerX-92, 434, 184, 12, rgba(6, 8, 14, 190))
	c.fillRect(centerX-76, 420, 152, 18, rgb(28, 34, 48))
	c.fillRect(centerX-76, 420, 152, 2, rgb(64, 78, 104))
	c.fillRect(centerX-56, 396, 112, 24, rgb(34, 42, 58))
	c.fillRect(centerX-56, 396, 112, 2, rgb(74, 90, 118))
	c.fillRect(centerX-28, 407, 56, 3, rgba(72, 124, 172, 210))
	c.fillRect(centerX-22, 378, 44, 18, rgb(24, 30, 42))
	c.fillRect(centerX-48, 362, 96, 16, rgb(30, 36, 50))
	c.fillRect(centerX-54, 356, 108, 6, rgb(68, 82, 108))
	c.fillRect(centerX-54, 356, 108, 2, rgb(110, 130, 162))
	c.fillRect(centerX-40, 358, 80, 4, rgb(48, 32, 28))
	return c
}

// 7. ribbon -> cosmic_bg.png (800x600)
func makeCosmicBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	fw, fh := float64(w), float64(h)

	for y := range h {
		fy := float64(y)
		ny := (fy/fh - 0.5) * 2.0
		for x := range w {
			fx := float64(x)
			nx := (fx/fw - 0.5) * 2.0

			distEdge := math.Sqrt(nx*nx + ny*ny)
			vig := clampF(1.0-0.35*distEdge, 0.55, 1.0)
			r := 9.0 * vig
			g := 11.0 * vig
			b := 24.0 * vig

			dx1 := (fx - fw*0.28) / (fw * 0.42)
			dy1 := (fy - fh*0.36) / (fh * 0.44)
			if d1 := dx1*dx1 + dy1*dy1; d1 < 1.0 {
				w1 := (1.0 - d1) * (1.0 - d1)
				r += 24.0 * w1
				g += 14.0 * w1
				b += 46.0 * w1
			}

			dx2 := (fx - fw*0.74) / (fw * 0.45)
			dy2 := (fy - fh*0.66) / (fh * 0.46)
			if d2 := dx2*dx2 + dy2*dy2; d2 < 1.0 {
				w2 := (1.0 - d2) * (1.0 - d2)
				r += 10.0 * w2
				g += 26.0 * w2
				b += 44.0 * w2
			}

			dx3 := (fx - fw*0.50) / (fw * 0.34)
			dy3 := (fy - fh*0.54) / (fh * 0.34)
			if d3 := dx3*dx3 + dy3*dy3; d3 < 1.0 {
				w3 := (1.0 - d3) * (1.0 - d3)
				r += 14.0 * w3
				g += 12.0 * w3
				b += 28.0 * w3
			}

			c.setOpaque(x, y, rgb(clampByte(r), clampByte(g), clampByte(b)))
		}
	}

	rng := newDetRand(421337)
	addU8 := func(base, add uint8) uint8 {
		if int(base)+int(add) > 255 {
			return 255
		}
		return base + add
	}
	for range 150 {
		sx := int(rng.floatRange(4, fw-4))
		sy := int(rng.floatRange(4, fh-4))
		a := uint8(rng.intRange(75, 190))
		switch rng.intRange(0, 3) {
		case 0:
			c.setOpaque(sx, sy, rgb(a, a, addU8(a, 35)))
		case 1:
			c.setOpaque(sx, sy, rgb(addU8(a, 15), a, a))
		default:
			c.setOpaque(sx, sy, rgb(a, addU8(a, 10), addU8(a, 25)))
		}
	}
	for range 32 {
		sx := int(rng.floatRange(8, fw-8))
		sy := int(rng.floatRange(8, fh-8))
		a := uint8(rng.intRange(140, 235))
		c.fillRect(sx, sy, 2, 2, rgb(a, a, addU8(a, 20)))
	}

	heroCols := []color.NRGBA{
		rgb(180, 215, 255),
		rgb(255, 225, 175),
		rgb(215, 185, 255),
	}
	for i := range 10 {
		sx := rng.floatRange(24, fw-24)
		sy := rng.floatRange(90, fh-24)
		col := heroCols[i%len(heroCols)]
		for dy := -8; dy <= 8; dy++ {
			for dx := -8; dx <= 8; dx++ {
				dist := math.Hypot(float64(dx), float64(dy)) / 8.0
				if dist < 1.0 {
					t := 1.0 - dist
					glow := t * t * (0.45 + 0.55*t) * 0.72
					c.blend(int(sx)+dx, int(sy)+dy, col, glow)
				}
			}
		}
	}
	return c
}

// 8. shadow -> courtyard_bg.png (800x600)
func makeCourtyardBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fill(rgb(92, 136, 74))

	const (
		padX      = 56
		padTop    = 108
		padBottom = 32
		tileSize  = 48
	)
	pavedW := w - padX*2
	pavedH := h - padTop - padBottom
	c.fillRect(padX, padTop, pavedW, pavedH, rgb(184, 164, 126))

	for y := 0; y < pavedH; y += tileSize {
		for x := 0; x < pavedW; x += tileSize {
			tw := min(tileSize-2, pavedW-x-1)
			th := min(tileSize-2, pavedH-y-1)
			if tw <= 0 || th <= 0 {
				continue
			}
			col := rgb(212, 192, 152)
			if ((x/tileSize)+(y/tileSize))%2 == 0 {
				col = rgb(222, 204, 164)
			}
			c.fillRect(padX+x+1, padTop+y+1, tw, th, col)
		}
	}

	const (
		poolX = 425
		poolY = 335
		poolW = 295
		poolH = 105
	)
	c.fillRect(poolX-6, poolY-6, poolW+12, poolH+12, rgb(146, 142, 132))
	c.fillRect(poolX-6, poolY-6, poolW+12, 3, rgb(186, 182, 172))
	c.fillRect(poolX, poolY, poolW, poolH, rgb(62, 130, 174))
	c.fillRect(poolX+8, poolY+12, poolW-16, 10, rgba(96, 166, 208, 140))
	c.fillRect(poolX+22, poolY+44, poolW-64, 4, rgba(118, 188, 224, 90))
	return c
}

// 9. transitions -> transitions_courtyard.png (800x600)
func makeTransitionsCourtyardBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)

	// Golden hour sky gradient (y=0..370)
	for y := range 370 {
		ty := float64(y) / 370.0
		for x := range w {
			tx := float64(x) / float64(w)
			top := lerpColor(rgb(56, 112, 178), rgb(88, 148, 204), tx)
			bot := lerpColor(rgb(252, 210, 132), rgb(248, 188, 108), tx)
			c.setOpaque(x, y, lerpColor(top, bot, ty))
		}
	}

	// Warm sun glow near (190, 200)
	for y := 60; y < 340; y++ {
		dy := float64(y) - 200.0
		for x := 50; x < 330; x++ {
			dx := float64(x) - 190.0
			d := math.Hypot(dx, dy)
			if d < 130 {
				g := math.Pow(1.0-d/130.0, 2.0) * 0.45
				c.blend(x, y, rgb(255, 232, 150), g)
			}
		}
	}

	// Rolling sunlit hills
	c.fillPolygon([][2]float64{{-40, 395}, {190, 215}, {420, 395}}, rgb(132, 156, 106))
	c.fillPolygon([][2]float64{{420, 395}, {640, 230}, {860, 395}}, rgb(118, 144, 94))

	// Sandstone courtyard floor gradient (y=365..600)
	for y := 365; y < h; y++ {
		ty := float64(y-365) / float64(h-365)
		rowCol := lerpColor(rgb(232, 192, 136), rgb(182, 128, 82), ty)
		for x := range w {
			c.setOpaque(x, y, rowCol)
		}
	}

	// Courtyard wall & sunlit parapet posts
	c.fillRect(0, 344, w, 34, rgb(214, 174, 122))
	c.fillRect(0, 344, w, 2, rgb(242, 208, 158))
	c.fillRect(0, 376, w, 2, rgb(162, 116, 74))
	for i := range 8 {
		x := 40 + i*98
		c.fillRect(x, 432+(i%2)*42, 64, 16, rgba(244, 212, 162, 110))
		c.fillRect(x+18, 314, 22, 46, rgb(232, 192, 140))
		c.fillRect(x+18, 314, 22, 3, rgb(250, 220, 176))
	}
	return c
}

// 10. transitions -> transitions_shrine.png (800x600)
func makeTransitionsShrineBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)

	// Deep indigo dusk sky gradient (y=0..395)
	for y := range 395 {
		ty := float64(y) / 395.0
		for x := range w {
			tx := float64(x) / float64(w)
			top := lerpColor(rgb(11, 14, 38), rgb(20, 20, 56), tx)
			bot := lerpColor(rgb(72, 40, 90), rgb(116, 52, 96), tx)
			c.setOpaque(x, y, lerpColor(top, bot, ty))
		}
	}

	// Soft moonlight bloom around (595, 205)
	for y := 70; y < 340; y++ {
		dy := float64(y) - 205.0
		for x := 460; x < 730; x++ {
			dx := float64(x) - 595.0
			d := math.Hypot(dx, dy)
			if d < 128 {
				g := math.Pow(1.0-d/128.0, 2.2) * 0.42
				c.blend(x, y, rgb(248, 228, 178), g)
			}
		}
	}

	// Distant twilight mountains
	c.fillPolygon([][2]float64{{-30, 400}, {180, 225}, {390, 400}}, rgb(26, 20, 52))
	c.fillPolygon([][2]float64{{360, 400}, {600, 245}, {840, 400}}, rgb(32, 24, 62))

	// Tranquil shrine pond (y=390..600)
	for y := 390; y < h; y++ {
		ty := float64(y-390) / float64(h-390)
		rowCol := lerpColor(rgb(54, 30, 72), rgb(12, 14, 36), ty)
		for x := range w {
			c.setOpaque(x, y, rowCol)
		}
	}

	// Stone shrine terrace
	c.fillRect(190, 412, 320, 26, rgb(54, 52, 76))
	c.fillRect(190, 412, 320, 2, rgb(96, 92, 126))
	return c
}

// 11. transitions -> transitions_neon.png (800x600)
func makeTransitionsNeonBackdrop(w, h int) *canvas {
	c := newCanvas(w, h)

	// Midnight synthwave sky gradient (y=0..355)
	for y := range 355 {
		ty := float64(y) / 355.0
		for x := range w {
			tx := float64(x) / float64(w)
			top := lerpColor(rgb(8, 6, 22), rgb(12, 8, 30), tx)
			bot := lerpColor(rgb(38, 10, 62), rgb(54, 14, 76), tx)
			c.setOpaque(x, y, lerpColor(top, bot, ty))
		}
	}

	// Retro synthwave gradient sun with horizontal scanline cutouts
	sunCX, sunCY, sunR := 400.0, 304.0, 92.0
	for y := int(sunCY - sunR - 1); y <= int(sunCY+sunR+1); y++ {
		if y >= 352 {
			continue
		}
		dy := float64(y) + 0.5 - sunCY
		ty := clamp01((float64(y) - (sunCY - sunR)) / (2.0 * sunR))
		sunCol := lerpColor(rgb(255, 224, 98), rgb(236, 44, 148), ty)
		for x := int(sunCX - sunR - 1); x <= int(sunCX+sunR+1); x++ {
			dx := float64(x) + 0.5 - sunCX
			d := math.Hypot(dx, dy)
			if d <= sunR {
				aa := clamp01(sunR - d + 0.6)
				c.blend(x, y, sunCol, aa)
			}
		}
	}
	for i := range 5 {
		c.fillRect(300, 288+i*14, 200, 3+i*2, rgb(38, 10, 60))
	}

	// Perspective synthwave grid floor (y=350..600)
	grid := makeSynthGrid(w, h-350)
	for y := range h - 350 {
		for x := range w {
			off := grid.img.PixOffset(x, y)
			c.setOpaque(x, 350+y, rgb(grid.img.Pix[off], grid.img.Pix[off+1], grid.img.Pix[off+2]))
		}
	}

	// Glowing cyan horizon laser line
	c.fillRect(0, 349, w, 3, rgb(52, 242, 255))
	return c
}
