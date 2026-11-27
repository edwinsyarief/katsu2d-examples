package main

import (
	"image/color"
	"math"
	"path/filepath"
)

func generateTextureAssets(srcDir string) error {
	dir := filepath.Join(srcDir, "textures")
	jobs := []struct {
		name string
		make func() *canvas
	}{
		// camera
		{"camera_tile_a.png", func() *canvas { return makeCameraTile(100, rgb(34, 44, 58), rgb(46, 60, 78)) }},
		{"camera_tile_b.png", func() *canvas { return makeCameraTile(100, rgb(28, 37, 50), rgb(40, 53, 70)) }},
		{"camera_border_h.png", func() *canvas { return makeCameraBorderH(1600, 16) }},
		{"camera_border_v.png", func() *canvas { return makeCameraBorderV(16, 1200) }},

		// dualgrid (32x32 seamless terrain materials)
		{"dualgrid_ocean.png", func() *canvas { return makeDualGridTile(32, sampleOceanPixel) }},
		{"dualgrid_shallows.png", func() *canvas { return makeDualGridTile(32, sampleShallowsPixel) }},
		{"dualgrid_sand.png", func() *canvas { return makeDualGridTile(32, sampleSandPixel) }},
		{"dualgrid_meadow.png", func() *canvas { return makeDualGridTile(32, sampleMeadowPixel) }},
		{"dualgrid_highlands.png", func() *canvas { return makeDualGridTile(32, sampleHighlandsPixel) }},

		// line
		{"line_rope.png", func() *canvas { return makeRopeTexture(64, 32) }},
		{"line_circuit.png", func() *canvas { return makeCircuitTexture(64, 32) }},
		{"line_chevron.png", func() *canvas { return makeChevronTexture(64, 32) }},
		{"handle_dot.png", func() *canvas { return makeHandleDot(28) }},

		// ribbon
		{"ribbon_arcane.png", func() *canvas { return makeArcaneStreamTexture(64, 32) }},
		{"ribbon_plasma.png", func() *canvas { return makePlasmaBoltTexture(64, 32) }},
		{"ribbon_starburst.png", func() *canvas { return makeStarburstFlowTexture(64, 32) }},
		{"glow_dot.png", func() *canvas { return makeGlowDot(36) }},

		// particles & orderable
		{"particle_spark.png", func() *canvas { return makeParticleSpark(16) }},
		{"particle_smoke.png", func() *canvas { return makeParticleSmoke(28) }},
		{"particle_rain.png", func() *canvas { return makeParticleRain(3, 12) }},
		{"particle_ember.png", func() *canvas { return makeParticleEmber(8) }},

		// transitions
		{"synth_grid.png", func() *canvas { return makeSynthGrid(800, 250) }},
	}

	for _, job := range jobs {
		c := job.make()
		if err := c.savePNG(filepath.Join(dir, job.name)); err != nil {
			return err
		}
	}
	return nil
}

// --- camera ---

func makeCameraTile(size int, fill, border color.NRGBA) *canvas {
	c := newCanvas(size, size)
	c.fill(border)
	c.fillRect(1, 1, size-2, size-2, fill)
	// Subtle corner calibration ticks for technical floor polish
	tick := lerpColor(border, rgb(92, 122, 158), 0.35)
	c.fillRect(3, 3, 5, 1, tick)
	c.fillRect(3, 3, 1, 5, tick)
	c.fillRect(size-8, size-4, 5, 1, tick)
	c.fillRect(size-4, size-8, 1, 5, tick)
	return c
}

func makeCameraBorderH(w, h int) *canvas {
	c := newCanvas(w, h)
	base := rgb(216, 78, 72)
	stripe := rgb(240, 114, 96)
	edge := rgb(148, 42, 42)
	for y := range h {
		for x := range w {
			col := base
			if y == 0 || y == h-1 {
				col = edge
			} else if ((x + y) / 16 % 2) == 0 {
				col = stripe
			}
			c.setOpaque(x, y, col)
		}
	}
	return c
}

func makeCameraBorderV(w, h int) *canvas {
	c := newCanvas(w, h)
	base := rgb(216, 78, 72)
	stripe := rgb(240, 114, 96)
	edge := rgb(148, 42, 42)
	for y := range h {
		for x := range w {
			col := base
			if x == 0 || x == w-1 {
				col = edge
			} else if ((x + y) / 16 % 2) == 0 {
				col = stripe
			}
			c.setOpaque(x, y, col)
		}
	}
	return c
}

// --- dualgrid ---

func makeDualGridTile(size int, sampler func(px, py, size int) color.NRGBA) *canvas {
	c := newCanvas(size, size)
	for py := range size {
		for px := range size {
			c.setOpaque(px, py, sampler(px, py, size))
		}
	}
	return c
}

func sampleOceanPixel(px, py, size int) color.NRGBA {
	u := float64(px) / float64(size)
	v := float64(py) / float64(size)
	wave := math.Sin(2*math.Pi*(u*2.0+v*1.0))*0.5 + math.Cos(2*math.Pi*(v*3.0-u*1.0))*0.5
	h := pixelHash(uint32(px), uint32(py), 11) & 0xFF
	switch {
	case wave > 0.72 && (px+py)%4 == 0:
		return rgb(48, 108, 170)
	case wave > 0.42:
		return rgb(28, 78, 136)
	case wave < -0.48 || h < 28:
		return rgb(13, 44, 92)
	default:
		return rgb(18, 58, 112)
	}
}

func sampleShallowsPixel(px, py, size int) color.NRGBA {
	u := float64(px) / float64(size)
	v := float64(py) / float64(size)
	caustic := math.Sin(2*math.Pi*(u*3.0+v*2.0)) * math.Cos(2*math.Pi*(u*2.0-v*3.0))
	h := pixelHash(uint32(px), uint32(py), 23) & 0xFF
	switch {
	case caustic > 0.56:
		return rgb(98, 198, 222)
	case caustic > 0.22:
		return rgb(64, 172, 202)
	case caustic < -0.40 || h < 22:
		return rgb(34, 126, 162)
	default:
		return rgb(44, 148, 182)
	}
}

func sampleSandPixel(px, py, size int) color.NRGBA {
	u := float64(px) / float64(size)
	v := float64(py) / float64(size)
	dune := math.Sin(2*math.Pi*(u*2.0+v*3.0) + 0.6*math.Cos(2*math.Pi*u*2.0))
	h := pixelHash(uint32(px), uint32(py), 37) & 0xFF
	switch {
	case h < 10:
		return rgb(190, 152, 88)
	case h > 246:
		return rgb(248, 226, 172)
	case dune > 0.45:
		return rgb(240, 210, 142)
	case dune < -0.45:
		return rgb(214, 178, 104)
	default:
		return rgb(230, 198, 124)
	}
}

func sampleMeadowPixel(px, py, _ int) color.NRGBA {
	h := pixelHash(uint32(px), uint32(py), 53) & 0xFF
	hAbove := pixelHash(uint32(px), uint32((py+1)&31), 53) & 0xFF
	if h == 254 {
		return rgb(248, 238, 152)
	}
	if h == 253 {
		return rgb(238, 158, 172)
	}
	if h > 218 {
		return rgb(118, 200, 88)
	}
	if hAbove > 218 {
		return rgb(66, 142, 56)
	}
	if h < 34 {
		return rgb(74, 156, 64)
	}
	return rgb(88, 174, 74)
}

func sampleHighlandsPixel(px, py, _ int) color.NRGBA {
	cellX := px / 8
	cellY := py / 8
	lx := px % 8
	ly := py % 8
	if cellY%2 == 1 {
		shifted := (px + 4) % 32
		cellX = shifted / 8
		lx = shifted % 8
	}
	cellHash := pixelHash(uint32(cellX), uint32(cellY), 71) & 0xFF
	pxHash := pixelHash(uint32(px), uint32(py), 89) & 0xFF
	if lx == 0 || ly == 0 {
		return rgb(72, 76, 82)
	}
	if cellHash > 170 && ly <= 2 && pxHash > 55 {
		if ly == 1 {
			return rgb(104, 164, 78)
		}
		return rgb(80, 136, 64)
	}
	if lx == 1 || ly == 1 {
		return rgb(148, 152, 154)
	}
	if pxHash < 36 {
		return rgb(98, 102, 106)
	}
	if cellHash < 85 {
		return rgb(108, 112, 116)
	}
	return rgb(124, 128, 124)
}

// --- line ---

func makeRopeTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeAlpha := 1.0 - smoothStep(0.39, 0.46, av)
		if edgeAlpha <= 0 {
			continue
		}
		cyl := math.Sqrt(math.Max(0.0, 1.0-(av/0.46)*(av/0.46)))
		for x := range w {
			u := float64(x) / float64(w)
			s1 := 0.5 + 0.5*math.Cos(2.0*math.Pi*(u*3.0+v*1.55))
			s2 := 0.5 + 0.5*math.Cos(2.0*math.Pi*(u*3.0-v*1.55))
			weave := math.Max(s1, s2)
			groove := math.Abs(s1 - s2)
			fiber := 0.84 + 0.16*math.Cos(2.0*math.Pi*(u*12.0+v*4.0))

			lum := (0.28 + 0.62*math.Pow(weave, 1.35) + 0.14*groove) * fiber * (0.42 + 0.58*cyl)
			r := clamp01(lum * 1.04)
			g := clamp01(lum * 0.97)
			b := clamp01(lum * 0.86)
			c.set(x, y, rgba(clampByte(r*255), clampByte(g*255), clampByte(b*255), clampByte(edgeAlpha*255)))
		}
	}
	return c
}

func makeCircuitTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		bodyAlpha := 1.0 - smoothStep(0.41, 0.47, av)
		if bodyAlpha <= 0 {
			continue
		}
		outerRail := math.Exp(-math.Pow((av-0.34)/0.045, 2.0))
		centerBus := math.Exp(-math.Pow(v/0.055, 2.0))

		for x := range w {
			u := float64(x) / float64(w)
			jog := 0.16 + 0.08*math.Tanh(4.0*math.Sin(2.0*math.Pi*u))
			traceDist := math.Abs(av - jog)
			sideTrace := math.Exp(-math.Pow(traceDist/0.038, 2.0))

			du1 := math.Abs(u - 0.25)
			du2 := math.Abs(u - 0.75)
			nodeA := math.Exp(-(du1*du1*64.0 + (v-0.16)*(v-0.16)*64.0))
			nodeB := math.Exp(-(du2*du2*64.0 + (v+0.16)*(v+0.16)*64.0))

			pulse := 0.45 + 0.55*math.Pow(0.5+0.5*math.Cos(2.0*math.Pi*(u*2.0)), 3.0)
			glow := clamp01(math.Max(outerRail*0.85, math.Max(centerBus*pulse, math.Max(sideTrace*0.85, math.Max(nodeA, nodeB)))))

			r := 0.10 + 0.85*glow
			g := 0.15 + 0.85*glow
			b := 0.24 + 0.76*glow
			a := bodyAlpha * (0.72 + 0.28*glow)
			c.set(x, y, rgba(clampByte(r*255), clampByte(g*255), clampByte(b*255), clampByte(a*255)))
		}
	}
	return c
}

func makeChevronTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeAlpha := 1.0 - smoothStep(0.39, 0.47, av)
		if edgeAlpha <= 0 {
			continue
		}
		coreSpine := math.Exp(-v * v * 22.0)

		for x := range w {
			u := float64(x) / float64(w)
			phase := u*2.0 - av*1.45
			frac := phase - math.Floor(phase)
			band := math.Exp(-math.Pow((frac-0.58)/0.14, 2.0))
			wake := math.Max(0.0, 1.0-math.Abs(frac-0.38)/0.38) * 0.35

			intensity := clamp01(0.22 + 0.68*band + 0.25*wake + 0.42*coreSpine)
			alpha := edgeAlpha * clamp01(0.35+0.65*band+0.25*coreSpine)
			vByte := clampByte(intensity * 255)
			c.set(x, y, rgba(vByte, vByte, vByte, clampByte(alpha*255)))
		}
	}
	return c
}

func makeHandleDot(size int) *canvas {
	c := newCanvas(size, size)
	center := float64(size) * 0.5
	maxR := center - 1.0
	for y := range size {
		dy := (float64(y) + 0.5) - center
		for x := range size {
			dx := (float64(x) + 0.5) - center
			dist := math.Hypot(dx, dy)
			var alpha float64
			switch {
			case dist <= 2.3:
				alpha = 0.95
			case dist <= 3.7:
				alpha = 0.22
			case dist <= 5.6:
				alpha = 0.92
			case dist <= maxR:
				t := 1.0 - (dist-5.6)/(maxR-5.6)
				alpha = 0.42 * t * t
			}
			if alpha > 0 {
				c.set(x, y, rgba(255, 255, 255, clampByte(alpha*255)))
			}
		}
	}
	return c
}

// --- ribbon ---

func makeArcaneStreamTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := clamp01(1.0 - av/0.48)
		edgeEnv = edgeEnv * edgeEnv * (3.0 - 2.0*edgeEnv)
		if edgeEnv <= 0 {
			continue
		}
		coreAura := math.Exp(-v * v * 16.0)
		for x := range w {
			u := float64(x) / float64(w)
			wave1 := 0.20 * math.Sin(2.0*math.Pi*(u*2.0))
			wave2 := -0.20 * math.Sin(2.0*math.Pi*(u*2.0))
			strand1 := math.Exp(-math.Pow((v-wave1)/0.075, 2.0))
			strand2 := math.Exp(-math.Pow((v-wave2)/0.075, 2.0))
			sigilPulse := 0.55 + 0.45*math.Cos(2.0*math.Pi*(u*4.0))
			val := clamp01((0.35*coreAura + 0.78*math.Max(strand1, strand2)*sigilPulse) * edgeEnv)
			if val > 0 {
				b := clampByte(val * 255)
				c.set(x, y, rgba(b, b, b, b))
			}
		}
	}
	return c
}

func makePlasmaBoltTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := clamp01(1.0 - av/0.48)
		if edgeEnv <= 0 {
			continue
		}
		for x := range w {
			u := float64(x) / float64(w)
			arcCenter := 0.11*math.Sin(2.0*math.Pi*u*2.0) +
				0.06*math.Sin(2.0*math.Pi*u*5.0) +
				0.03*math.Cos(2.0*math.Pi*u*9.0)
			secCenter := -0.13*math.Cos(2.0*math.Pi*u*3.0) +
				0.05*math.Sin(2.0*math.Pi*u*7.0)
			mainCore := math.Exp(-math.Pow((v-arcCenter)/0.045, 2.0))
			mainHalo := math.Exp(-math.Pow((v-arcCenter)/0.14, 2.0)) * 0.45
			secArc := math.Exp(-math.Pow((v-secCenter)/0.055, 2.0)) * 0.65
			val := clamp01((mainCore + mainHalo + secArc) * edgeEnv)
			if val > 0 {
				b := clampByte(val * 255)
				c.set(x, y, rgba(b, b, b, b))
			}
		}
	}
	return c
}

func makeStarburstFlowTexture(w, h int) *canvas {
	c := newCanvas(w, h)
	stars := [4][3]float64{
		{0.125, -0.12, 1.0},
		{0.375, 0.14, 0.85},
		{0.625, -0.06, 0.95},
		{0.875, 0.11, 0.80},
	}
	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := clamp01(1.0 - av/0.48)
		edgeEnv = edgeEnv * edgeEnv * (3.0 - 2.0*edgeEnv)
		if edgeEnv <= 0 {
			continue
		}
		mist := math.Exp(-v*v*18.0) * 0.36
		for x := range w {
			u := float64(x) / float64(w)
			spark := 0.0
			for _, st := range stars {
				du := u - st[0]
				if du > 0.5 {
					du -= 1.0
				} else if du < -0.5 {
					du += 1.0
				}
				dv := v - st[1]
				r := math.Hypot(du*1.8, dv*1.8)
				core := math.Exp(-r * r * 55.0)
				cross := math.Exp(-math.Abs(du)*24.0)*math.Exp(-math.Abs(dv)*5.0) +
					math.Exp(-math.Abs(dv)*24.0)*math.Exp(-math.Abs(du)*5.0)
				spark = math.Max(spark, (core+0.72*cross)*st[2])
			}
			val := clamp01((mist + spark) * edgeEnv)
			if val > 0 {
				b := clampByte(val * 255)
				c.set(x, y, rgba(b, b, b, b))
			}
		}
	}
	return c
}

func makeGlowDot(size int) *canvas {
	c := newCanvas(size, size)
	center := float64(size) * 0.5
	invRadius := 1.0 / center
	for y := range size {
		dy := (float64(y) + 0.5 - center) * invRadius
		for x := range size {
			dx := (float64(x) + 0.5 - center) * invRadius
			dist := math.Hypot(dx, dy)
			if dist < 1.0 {
				t := 1.0 - dist
				glow := t * t * (0.45 + 0.55*t)
				c.set(x, y, rgba(255, 255, 255, clampByte(glow*255.0)))
			}
		}
	}
	return c
}

// --- particles & orderable ---

func makeParticleSpark(size int) *canvas {
	c := newCanvas(size, size)
	half := float64(size) * 0.5
	for y := range size {
		dy := (float64(y) + 0.5) - half
		for x := range size {
			dx := (float64(x) + 0.5) - half
			r := math.Hypot(dx, dy) / half
			if r >= 1.0 {
				continue
			}
			inv := 1.0 - r
			alpha := 0.68*inv*inv + 0.32*inv*inv*inv
			c.set(x, y, rgba(255, 255, 255, clampByte(alpha*255.0)))
		}
	}
	return c
}

func makeParticleSmoke(size int) *canvas {
	c := newCanvas(size, size)
	half := float64(size) * 0.5
	lobes := [][3]float64{
		{half, half, half * 0.68},
		{half - 4.0, half + 1.5, half * 0.54},
		{half + 4.2, half + 1.2, half * 0.52},
		{half - 1.2, half - 3.6, half * 0.50},
		{half + 2.8, half - 2.6, half * 0.44},
	}
	for y := range size {
		fy := float64(y) + 0.5
		for x := range size {
			fx := float64(x) + 0.5
			density := 0.0
			for _, lb := range lobes {
				d := math.Hypot(fx-lb[0], fy-lb[1]) / lb[2]
				if d < 1.0 {
					t := 1.0 - d
					density += t * t * (3.0 - 2.0*t) * 0.52
				}
			}
			density = clamp01(density)
			if density > 0.01 {
				// Subtle warm top highlight to cool underside shading
				shade := clampByte(lerpF(248, 212, float64(y)/float64(size)))
				c.set(x, y, rgba(shade, shade, clampByte(float64(shade)+6), clampByte(density*235.0)))
			}
		}
	}
	return c
}

func makeParticleRain(width, height int) *canvas {
	c := newCanvas(width, height)
	halfW := float64(width) * 0.5
	for y := range height {
		v := (float64(y) + 0.5) / float64(height)
		vAlpha := math.Pow(v, 0.75)
		if y == height-1 {
			vAlpha *= 0.65
		}
		for x := range width {
			dx := math.Abs((float64(x)+0.5)-halfW) / halfW
			hAlpha := clamp01(1.0 - dx*0.72)
			c.set(x, y, rgba(255, 255, 255, clampByte(vAlpha*hAlpha*255.0)))
		}
	}
	return c
}

func makeParticleEmber(size int) *canvas {
	c := newCanvas(size, size)
	mid := float64(size) * 0.5
	c.fillCircle(mid, mid, mid-0.2, rgb(255, 255, 255))
	return c
}

// --- transitions ---

func makeSynthGrid(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fill(rgb(12, 8, 28))

	// Horizontal perspective magenta scan lines
	for i := range 9 {
		t := float64(i) / 8.0
		y := int(math.Round(t * t * float64(h-4)))
		c.fillRect(0, y, w, 2, rgba(236, 58, 196, 175))
	}

	// Perspective radial cyan spokes converging toward horizon center
	horizonX := float64(w) * 0.5
	for i := -9; i <= 9; i++ {
		topX := horizonX + float64(i)*38.0
		botX := horizonX + float64(i)*126.0
		c.drawLine(topX, 0, botX, float64(h-1), 0.75, rgba(52, 224, 255, 170))
	}
	return c
}
