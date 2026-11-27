package main

import (
	"image/color"
	"math"
	"path/filepath"
)

func generateSpriteAssets(srcDir string) error {
	dir := filepath.Join(srcDir, "sprites")
	jobs := []struct {
		name string
		make func() *canvas
	}{
		// basic
		{"basic_bot.png", func() *canvas { return makeBasicBot(32) }},
		{"basic_orb.png", func() *canvas { return makeBasicOrb(18) }},

		// camera
		{"camera_beacon.png", func() *canvas { return makeCameraBeacon(44) }},
		{"camera_player.png", func() *canvas { return makeCameraPlayer(24) }},
		{"camera_marker.png", func() *canvas { return makeCameraMarker(20) }},
		{"camera_pillar.png", func() *canvas { return makeCameraPillar(40) }},

		// cloth
		{"cloth_flag_royal.png", func() *canvas { return makeRoyalCrestFlag(220, 130) }},
		{"cloth_flag_checkers.png", func() *canvas { return makeRacingCheckersFlag(220, 130) }},
		{"cloth_flag_sunset.png", func() *canvas { return makeSunsetStripesFlag(220, 130) }},
		{"cloth_flag_katsu.png", func() *canvas { return makeKatsuBannerFlag(220, 130) }},
		{"cloth_banner_heraldic.png", func() *canvas { return makeHeraldicBanner(92, 185) }},
		{"cloth_bunting_festival.png", func() *canvas { return makeFestivalBunting(190, 82) }},

		// grass
		{"meadow_rock.png", func() *canvas { return makeMeadowRock(36, 24) }},
		{"wildflower_gold.png", func() *canvas { return makeWildflower(14, 18, rgb(255, 215, 85)) }},
		{"wildflower_pink.png", func() *canvas { return makeWildflower(14, 18, rgb(245, 130, 165)) }},

		// orderable
		{"tree_autumn_amber.png", func() *canvas { return makeAutumnTree(52, 80, rgb(214, 118, 46), rgb(246, 174, 68)) }},
		{"tree_autumn_crimson.png", func() *canvas { return makeAutumnTree(52, 80, rgb(174, 52, 48), rgb(228, 92, 70)) }},
		{"tree_autumn_pine.png", func() *canvas { return makeAutumnTree(48, 76, rgb(44, 104, 60), rgb(78, 154, 88)) }},
		{"stone_shrine.png", func() *canvas { return makeStoneShrine(32, 54) }},
		{"fence_post.png", func() *canvas { return makeFencePost(24, 34) }},
		{"torch_adventurer.png", func() *canvas { return makeTorchAdventurer(28, 36) }},

		// shadow
		{"shadow_pillar.png", func() *canvas { return makeShadowPillar(32, 72) }},
		{"shadow_tree.png", func() *canvas { return makeShadowTree(44, 68) }},
		{"shadow_crate.png", func() *canvas { return makeShadowCrate(30, 32) }},
		{"shadow_lantern.png", func() *canvas { return makeShadowLantern(28, 60) }},
		{"shadow_adventurer.png", func() *canvas { return makeShadowAdventurer(28, 36) }},

		// transitions
		{"windmill_blades.png", func() *canvas { return makeWindmillBlades(190) }},
		{"sun_mote.png", func() *canvas { return makeSoftOrb(22, rgb(255, 238, 150)) }},
		{"firefly_orb.png", func() *canvas { return makeSoftOrb(24, rgb(255, 224, 96)) }},
		{"star_mote.png", func() *canvas { return makeSoftOrb(12, rgba(220, 230, 255, 220)) }},
		{"arcade_spark_cyan.png", func() *canvas { return makeDiamondSpark(16, rgb(64, 248, 255)) }},
		{"arcade_spark_pink.png", func() *canvas { return makeDiamondSpark(16, rgb(255, 72, 210)) }},

		// assetpacker relics (64x64)
		{"relic_ruby.png", func() *canvas { return makeRelicRuby(64) }},
		{"relic_emerald.png", func() *canvas { return makeRelicEmerald(64) }},
		{"relic_sapphire.png", func() *canvas { return makeRelicSapphire(64) }},
	}

	for _, job := range jobs {
		c := job.make()
		if err := c.savePNG(filepath.Join(dir, job.name)); err != nil {
			return err
		}
	}
	return nil
}

// --- basic ---

func makeBasicBot(size int) *canvas {
	c := newCanvas(size, size)
	// Outer armored bevel & drop edge
	c.fillRect(2, 2, size-4, size-4, rgb(22, 34, 52))
	c.fillRect(3, 3, size-6, size-6, rgb(232, 244, 255))
	c.fillRect(5, 5, size-10, size-10, rgb(44, 174, 232))
	// Top highlight & lower chassis shadow
	c.fillRect(5, 5, size-10, 3, rgb(124, 222, 255))
	c.fillRect(5, size-8, size-10, 3, rgb(28, 122, 178))
	// Antenna nub
	c.fillRect(size/2-2, 0, 4, 3, rgb(255, 198, 76))
	// Visor housing & glowing amber eyes
	c.fillRect(7, 9, size-14, 9, rgb(16, 24, 38))
	c.fillRect(8, 10, size-16, 1, rgb(42, 62, 92))
	c.fillRect(10, 12, 4, 4, rgb(255, 226, 96))
	c.fillRect(11, 13, 2, 2, rgb(255, 252, 210))
	c.fillRect(size-14, 12, 4, 4, rgb(255, 226, 96))
	c.fillRect(size-13, 13, 2, 2, rgb(255, 252, 210))
	// Orange energy trim bar
	c.fillRect(8, size-10, size-16, 3, rgb(255, 132, 82))
	c.fillRect(10, size-9, size-20, 1, rgb(255, 204, 148))
	return c
}

func makeBasicOrb(size int) *canvas {
	c := newCanvas(size, size)
	mid := float64(size) * 0.5
	c.fillCircle(mid, mid, mid-0.6, rgba(255, 152, 36, 175))
	c.fillCircle(mid, mid, mid-1.6, rgb(255, 182, 58))
	c.fillCircle(mid, mid, mid-3.6, rgb(255, 230, 114))
	c.fillCircle(mid-2.0, mid-2.0, 2.5, rgb(255, 255, 244))
	return c
}

// --- camera ---

func makeCameraBeacon(size int) *canvas {
	c := newCanvas(size, size)
	c.fillRect(0, 0, size, size, rgb(32, 28, 22))
	c.fillRect(2, 2, size-4, size-4, rgb(255, 210, 72))
	c.fillRect(4, 4, size-8, 3, rgb(255, 242, 168))
	c.fillRect(7, 7, size-14, size-14, rgb(216, 64, 56))
	c.fillRect(10, 10, size-20, size-20, rgb(246, 96, 82))
	c.fillCircle(float64(size)*0.5, float64(size)*0.5, 6.5, rgb(255, 244, 198))
	return c
}

func makeCameraPlayer(size int) *canvas {
	c := newCanvas(size, size)
	c.fillRect(0, 0, size, size, rgb(244, 248, 255))
	c.fillRect(2, 2, size-4, size-4, rgb(52, 198, 242))
	c.fillRect(2, 2, size-4, 2, rgb(146, 236, 255))
	c.fillRect(2, size-4, size-4, 2, rgb(28, 134, 184))
	c.fillRect(size/2-4, size/2-4, 8, 8, rgb(255, 228, 96))
	c.fillRect(size/2-2, size/2-2, 4, 4, rgb(255, 252, 220))
	return c
}

func makeCameraMarker(size int) *canvas {
	c := newCanvas(size, size)
	mid := float64(size) * 0.5
	for y := range size {
		for x := range size {
			dx := math.Abs(float64(x) + 0.5 - mid)
			dy := math.Abs(float64(y) + 0.5 - mid)
			manh := dx + dy
			if manh <= mid && manh >= mid-3.2 {
				c.setOpaque(x, y, rgb(255, 84, 214))
			} else if (dx < 1.5 || dy < 1.5) && manh < mid-3.2 {
				c.setOpaque(x, y, rgb(255, 240, 120))
			}
		}
	}
	return c
}

// makeCameraPillar builds a neutral high-contrast beveled landmark pillar (40x40)
// designed to be tinted via SpriteComponent.Color so all 8 landmarks share one batched texture.
func makeCameraPillar(size int) *canvas {
	c := newCanvas(size, size)
	c.fillRect(0, 0, size, size, rgb(54, 58, 68))
	c.fillRect(3, 3, size-6, size-6, rgb(224, 228, 234))
	// Top-left bevel highlight & bottom-right bevel shade
	c.fillRect(3, 3, size-6, 3, rgb(252, 254, 255))
	c.fillRect(3, 3, 3, size-6, rgb(246, 248, 252))
	c.fillRect(3, size-6, size-6, 3, rgb(148, 154, 166))
	c.fillRect(size-6, 3, 3, size-6, rgb(148, 154, 166))
	// Central glowing prism core
	core := size / 3
	off := (size - core) / 2
	c.fillRect(off-1, off-1, core+2, core+2, rgb(92, 98, 112))
	c.fillRect(off, off, core, core, rgb(255, 255, 255))
	return c
}

// --- cloth flags & banners ---

func drawHoistSleeveAndGrommets(c *canvas, sleeveW int, sleeveCol color.NRGBA) {
	c.fillRect(0, 0, sleeveW, c.h, sleeveCol)
	c.fillRect(sleeveW-1, 0, 1, c.h, rgba(18, 20, 28, 140))
	grommetYs := []float64{16, float64(c.h) * 0.5, float64(c.h) - 16}
	for _, gy := range grommetYs {
		c.fillCircle(float64(sleeveW)*0.5, gy, 4.2, rgb(214, 176, 82))
		c.fillCircle(float64(sleeveW)*0.5, gy, 2.0, rgb(32, 36, 46))
	}
}

func makeRoyalCrestFlag(w, h int) *canvas {
	c := newCanvas(w, h)
	crimson := rgb(158, 24, 40)
	darkCrimson := rgb(116, 16, 30)
	gold := rgb(234, 186, 64)
	brightGold := rgb(252, 228, 136)
	trim := rgb(128, 86, 18)

	for y := range h {
		for x := range w {
			col := crimson
			if y < 4 || y >= h-4 || x >= w-4 {
				col = trim
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	crossX := 78
	crossY := h / 2
	c.fillRect(crossX-13, 0, 26, h, trim)
	c.fillRect(0, crossY-13, w, 26, trim)
	c.fillRect(crossX-10, 0, 20, h, gold)
	c.fillRect(0, crossY-10, w, 20, gold)
	c.fillRect(crossX-4, 0, 8, h, brightGold)
	c.fillRect(0, crossY-4, w, 8, brightGold)

	c.fillCircle(float64(crossX), float64(crossY), 24, trim)
	c.fillCircle(float64(crossX), float64(crossY), 21, gold)
	c.fillCircle(float64(crossX), float64(crossY), 17, darkCrimson)
	c.fillStar(float64(crossX), float64(crossY), 14, 5.5, 8, brightGold)

	drawHoistSleeveAndGrommets(c, 10, rgb(102, 16, 26))
	return c
}

func makeRacingCheckersFlag(w, h int) *canvas {
	c := newCanvas(w, h)
	obsidian := rgb(24, 28, 36)
	ivory := rgb(242, 238, 226)
	redTrim := rgb(214, 48, 56)

	const cell = 22
	for y := range h {
		for x := range w {
			col := obsidian
			if ((x/cell)+(y/cell))%2 == 0 {
				col = ivory
			}
			if y < 6 || y >= h-6 || x >= w-6 {
				col = redTrim
			} else if y < 8 || y >= h-8 || x >= w-8 {
				col = rgb(245, 210, 112)
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	drawHoistSleeveAndGrommets(c, 10, rgb(168, 36, 44))
	return c
}

func makeSunsetStripesFlag(w, h int) *canvas {
	c := newCanvas(w, h)
	bands := [4]color.NRGBA{
		rgb(232, 102, 82),
		rgb(242, 178, 76),
		rgb(108, 68, 138),
		rgb(26, 34, 76),
	}

	bandH := float64(h) / 4.0
	for y := range h {
		idx := min(3, int(float64(y)/bandH))
		col := bands[idx]
		if y < 3 || y >= h-3 || math.Mod(float64(y), bandH) < 1.5 {
			col = lerpColor(col, rgb(250, 224, 148), 0.35)
		}
		for x := range w {
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	moonX, moonY := 58.0, 44.0
	for y := 14; y < 74; y++ {
		for x := 28; x < 88; x++ {
			dOuter := math.Hypot(float64(x)+0.5-moonX, float64(y)+0.5-moonY)
			dInner := math.Hypot(float64(x)+0.5-(moonX+8.0), float64(y)+0.5-(moonY-3.5))
			if dOuter <= 20.5 && dInner >= 15.8 {
				aa := clamp01(20.5-dOuter+0.6) * clamp01(dInner-15.8+0.6)
				c.blend(x, y, rgb(255, 238, 172), aa)
			}
		}
	}
	c.fillStar(84, 34, 6.0, 2.4, 5, rgb(255, 242, 190))
	c.fillStar(96, 52, 4.2, 1.8, 5, rgb(255, 238, 178))

	drawHoistSleeveAndGrommets(c, 10, rgb(22, 26, 58))
	return c
}

func makeKatsuBannerFlag(w, h int) *canvas {
	c := newCanvas(w, h)
	cobalt := rgb(22, 50, 108)
	teal := rgb(24, 146, 158)
	sashWhite := rgb(238, 246, 255)
	sashGold := rgb(246, 198, 82)

	for y := range h {
		ny := float64(y) / float64(h)
		for x := range w {
			nx := float64(x) / float64(w)
			diag := nx - (1.0 - ny)
			var col color.NRGBA
			switch {
			case math.Abs(diag) < 0.045:
				col = sashWhite
			case math.Abs(diag) < 0.075:
				col = sashGold
			case diag < 0:
				col = lerpColor(cobalt, rgb(34, 72, 142), nx)
			default:
				col = lerpColor(teal, rgb(42, 186, 184), ny)
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	cx, cy := float64(w)*0.52, float64(h)*0.5
	for y := int(cy - 34); y <= int(cy+34); y++ {
		dy := math.Abs(float64(y) + 0.5 - cy)
		for x := int(cx - 34); x <= int(cx+34); x++ {
			dx := math.Abs(float64(x) + 0.5 - cx)
			manh := dx + dy
			if manh <= 30 {
				var col color.NRGBA
				switch {
				case manh > 25:
					col = sashGold
				case manh > 17:
					col = rgb(18, 36, 74)
				case manh > 9:
					col = rgb(92, 232, 246)
				default:
					col = rgb(244, 252, 255)
				}
				aa := clamp01(30.6 - manh)
				c.blend(x, y, col, aa)
			}
		}
	}

	drawHoistSleeveAndGrommets(c, 10, rgb(16, 34, 78))
	return c
}

func makeHeraldicBanner(w, h int) *canvas {
	c := newCanvas(w, h)
	navy := rgb(26, 44, 88)
	burgundy := rgb(142, 28, 46)
	gold := rgb(230, 186, 68)
	darkGold := rgb(146, 102, 26)

	midX := float64(w) * 0.5
	for y := range h {
		for x := range w {
			hemCut := float64(h) - 34.0 + 34.0*(1.0-math.Abs(float64(x)-midX)/midX)
			if float64(y) > hemCut {
				continue
			}
			col := navy
			if x >= w/2 {
				col = burgundy
			}
			if x < 5 || x >= w-5 || y < 8 || float64(y) >= hemCut-5 {
				col = gold
				if x < 2 || x >= w-2 || y < 3 || float64(y) >= hemCut-2 {
					col = darkGold
				}
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	for y := 52; y < 118; y++ {
		for x := 14; x < w-14; x++ {
			dx := math.Abs(float64(x) - midX)
			chevY := 76.0 + dx*0.65
			if math.Abs(float64(y)-chevY) < 5.5 {
				c.setOpaque(x, y, gold)
			}
		}
	}
	c.fillCircle(midX, 50, 15, darkGold)
	c.fillCircle(midX, 50, 12, gold)
	c.fillStar(midX, 50, 9.5, 4.0, 5, burgundy)
	return c
}

func makeFestivalBunting(w, h int) *canvas {
	c := newCanvas(w, h)
	crimson := rgb(168, 38, 52)
	teal := rgb(32, 116, 122)
	gold := rgb(238, 194, 74)
	darkGold := rgb(148, 102, 24)

	const scallops = 5.0
	scallopW := float64(w) / scallops

	for y := range h {
		for x := range w {
			localU := math.Mod(float64(x), scallopW) / scallopW
			arch := math.Sin(localU * math.Pi)
			hemY := float64(h) - 16.0 + 15.0*arch
			if float64(y) > hemY {
				continue
			}
			segIdx := int(float64(x) / scallopW)
			col := crimson
			if segIdx%2 == 1 {
				col = teal
			}
			cx := (float64(segIdx) + 0.5) * scallopW
			cy := 34.0
			if math.Abs(float64(x)-cx)+math.Abs(float64(y)-cy) < 11.0 {
				col = gold
			}
			if y < 6 || float64(y) >= hemY-4 || x < 4 || x >= w-4 {
				col = gold
				if y < 2 || float64(y) >= hemY-1.5 {
					col = darkGold
				}
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}
	return c
}

// --- grass ---

func makeMeadowRock(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillCircle(float64(w)*0.50, float64(h)*0.62, float64(h)*0.45, rgb(88, 94, 102))
	c.fillCircle(float64(w)*0.34, float64(h)*0.66, float64(h)*0.36, rgb(110, 116, 124))
	c.fillCircle(float64(w)*0.66, float64(h)*0.66, float64(h)*0.34, rgb(76, 82, 90))
	c.fillCircle(float64(w)*0.44, float64(h)*0.46, float64(h)*0.24, rgb(156, 162, 168))
	// Moss cap accent
	c.fillCircle(float64(w)*0.56, float64(h)*0.40, float64(h)*0.16, rgb(92, 146, 72))
	return c
}

func makeWildflower(w, h int, petal color.NRGBA) *canvas {
	c := newCanvas(w, h)
	c.fillRect(w/2-1, 7, 2, h-7, rgb(54, 128, 48))
	c.fillRect(w/2-3, h-6, 2, 2, rgb(72, 152, 62))
	c.fillRect(w/2+1, h-8, 2, 2, rgb(72, 152, 62))
	cx := float64(w) * 0.5
	for i := range 5 {
		ang := float64(i) * (2.0 * math.Pi / 5.0)
		c.fillCircle(cx+math.Cos(ang)*2.7, 6.0+math.Sin(ang)*2.7, 2.3, petal)
	}
	c.fillCircle(cx, 6.0, 2.0, rgb(255, 245, 190))
	return c
}

// --- orderable ---

func makeAutumnTree(w, h int, dark, bright color.NRGBA) *canvas {
	c := newCanvas(w, h)
	// Shaded bark trunk + roots
	c.fillRect(w/2-6, h-28, 12, 28, rgb(84, 52, 30))
	c.fillRect(w/2-4, h-28, 8, 28, rgb(112, 70, 42))
	c.fillRect(w/2-2, h-28, 3, 28, rgb(138, 88, 52))
	// Multi-layered canopy foliage
	deep := lerpColor(dark, rgb(24, 18, 16), 0.25)
	c.fillCircle(float64(w)*0.50, 32, 22, deep)
	c.fillCircle(float64(w)*0.33, 34, 15, dark)
	c.fillCircle(float64(w)*0.67, 33, 15, dark)
	c.fillCircle(float64(w)*0.50, 27, 20, dark)
	c.fillCircle(float64(w)*0.45, 20, 14, bright)
	c.fillCircle(float64(w)*0.57, 23, 10, bright)
	return c
}

func makeStoneShrine(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillRect(2, h-10, w-4, 10, rgb(124, 128, 134))
	c.fillRect(2, h-10, w-4, 2, rgb(164, 168, 174))
	c.fillRect(7, 16, w-14, h-26, rgb(158, 162, 168))
	c.fillRect(7, 16, 4, h-26, rgb(184, 188, 194))
	c.fillRect(w-11, 16, 4, h-26, rgb(122, 126, 132))
	// Warm glowing lantern chamber
	c.fillRect(9, 21, w-18, 12, rgb(76, 52, 30))
	c.fillRect(10, 22, w-20, 10, rgb(255, 196, 82))
	c.fillRect(12, 24, w-24, 6, rgb(255, 242, 176))
	// Tiered stone pagoda cap
	c.fillRect(0, 8, w, 8, rgb(116, 120, 128))
	c.fillRect(0, 8, w, 2, rgb(162, 166, 174))
	c.fillRect(5, 2, w-10, 6, rgb(146, 150, 158))
	c.fillRect(w/2-2, 0, 4, 3, rgb(176, 180, 188))
	return c
}

func makeFencePost(w, h int) *canvas {
	c := newCanvas(w, h)
	// Horizontal rails
	c.fillRect(0, 12, w, 5, rgb(134, 92, 54))
	c.fillRect(0, 12, w, 1, rgb(168, 120, 74))
	c.fillRect(0, 22, w, 5, rgb(120, 80, 46))
	c.fillRect(0, 22, w, 1, rgb(152, 106, 64))
	// Vertical post with cap highlight
	c.fillRect(w/2-4, 4, 8, h-4, rgb(148, 102, 58))
	c.fillRect(w/2-4, 4, 3, h-4, rgb(168, 118, 70))
	c.fillRect(w/2+2, 4, 2, h-4, rgb(104, 68, 38))
	c.fillRect(w/2-4, 4, 8, 4, rgb(184, 136, 86))
	return c
}

func makeTorchAdventurer(w, h int) *canvas {
	c := newCanvas(w, h)
	// Boots
	c.fillRect(6, h-6, 6, 6, rgb(72, 46, 30))
	c.fillRect(w-12, h-6, 6, 6, rgb(72, 46, 30))
	// Cloak & tunic with gold belt
	c.fillRect(5, 14, w-10, 16, rgb(52, 122, 188))
	c.fillRect(5, 14, 4, 16, rgb(76, 152, 220))
	c.fillRect(5, 22, w-10, 3, rgb(228, 176, 72))
	c.fillRect(w/2-2, 22, 4, 3, rgb(255, 224, 122))
	// Head & crimson scarf/cap
	c.fillRect(6, 3, w-12, 12, rgb(244, 204, 168))
	c.fillRect(5, 1, w-10, 5, rgb(174, 66, 48))
	c.fillRect(6, 1, w-12, 2, rgb(212, 92, 68))
	c.fillRect(9, 9, 2, 3, rgb(28, 32, 42))
	c.fillRect(w-11, 9, 2, 3, rgb(28, 32, 42))
	// Torch stick on left hand (aligned near emitter origin)
	c.fillRect(1, 6, 3, 14, rgb(122, 78, 42))
	c.fillRect(0, 3, 5, 5, rgb(255, 188, 64))
	c.fillRect(1, 4, 3, 3, rgb(255, 244, 168))
	return c
}

// --- shadow ---

func makeShadowPillar(w, h int) *canvas {
	c := newCanvas(w, h)
	// Column shaft with fluted lighting
	c.fillRect(4, 8, w-8, h-14, rgb(214, 208, 194))
	c.fillRect(7, 10, 5, h-18, rgb(238, 232, 220))
	c.fillRect(15, 10, 3, h-18, rgb(198, 192, 178))
	c.fillRect(w-10, 10, 4, h-18, rgb(168, 160, 146))
	// Capital & base plinth
	c.fillRect(0, 0, w, 10, rgb(236, 230, 218))
	c.fillRect(0, 0, w, 2, rgb(250, 246, 236))
	c.fillRect(2, 8, w-4, 2, rgb(172, 164, 150))
	c.fillRect(1, h-8, w-2, 8, rgb(172, 164, 150))
	c.fillRect(1, h-8, w-2, 2, rgb(222, 216, 202))
	return c
}

func makeShadowTree(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillRect(w/2-4, h-24, 8, 24, rgb(118, 76, 44))
	c.fillRect(w/2-2, h-24, 3, 24, rgb(142, 94, 56))
	c.fillCircle(float64(w)*0.50, 23, 19, rgb(44, 114, 54))
	c.fillCircle(float64(w)*0.50-7, 26, 13, rgb(58, 142, 68))
	c.fillCircle(float64(w)*0.50+7, 25, 13, rgb(38, 102, 48))
	c.fillCircle(float64(w)*0.50-2, 15, 13, rgb(86, 176, 90))
	return c
}

func makeShadowCrate(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillRect(0, 0, w, h, rgb(104, 68, 36))
	c.fillRect(3, 3, w-6, h-6, rgb(176, 124, 70))
	c.fillRect(3, 3, w-6, 2, rgb(204, 154, 96))
	c.fillRect(3, h/2-1, w-6, 3, rgb(124, 80, 42))
	c.fillRect(w/2-1, 3, 3, h-6, rgb(124, 80, 42))
	// Corner iron studs
	c.fillRect(1, 1, 2, 2, rgb(64, 68, 76))
	c.fillRect(w-3, 1, 2, 2, rgb(64, 68, 76))
	c.fillRect(1, h-3, 2, 2, rgb(64, 68, 76))
	c.fillRect(w-3, h-3, 2, 2, rgb(64, 68, 76))
	return c
}

func makeShadowLantern(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillRect(6, h-8, w-12, 8, rgb(120, 124, 132))
	c.fillRect(6, h-8, w-12, 2, rgb(158, 164, 174))
	c.fillRect(w/2-2, 18, 4, h-24, rgb(56, 62, 72))
	c.fillRect(w/2-1, 18, 1, h-24, rgb(92, 100, 114))
	c.fillRect(4, 2, w-8, 4, rgb(48, 54, 64))
	c.fillRect(w/2-2, 0, 4, 2, rgb(76, 84, 98))
	c.fillRect(6, 6, w-12, 12, rgb(255, 196, 68))
	c.fillRect(9, 8, w-18, 8, rgb(255, 244, 178))
	c.fillRect(5, 18, w-10, 3, rgb(48, 54, 64))
	return c
}

func makeShadowAdventurer(w, h int) *canvas {
	c := newCanvas(w, h)
	c.fillRect(6, h-6, 6, 6, rgb(78, 50, 32))
	c.fillRect(w-12, h-6, 6, 6, rgb(78, 50, 32))
	c.fillRect(5, 14, w-10, 16, rgb(48, 132, 214))
	c.fillRect(5, 14, 4, 16, rgb(74, 158, 238))
	c.fillRect(5, 22, w-10, 3, rgb(218, 168, 64))
	c.fillRect(6, 3, w-12, 12, rgb(244, 204, 168))
	c.fillRect(5, 1, w-10, 5, rgb(218, 76, 64))
	c.fillRect(6, 1, w-12, 2, rgb(244, 104, 88))
	c.fillRect(9, 9, 2, 3, rgb(28, 32, 42))
	c.fillRect(w-11, 9, 2, 3, rgb(28, 32, 42))
	return c
}

// --- transitions ---

func makeWindmillBlades(size int) *canvas {
	c := newCanvas(size, size)
	half := float64(size) * 0.5
	armLen := float64(size/2 - 10)
	sailStart := 16.0
	sailEnd := armLen - 2.0

	// 4 arms at 0, 90, 180, 270 degrees
	for i := range 4 {
		ang := float64(i) * (math.Pi * 0.5)
		cosA := math.Cos(ang)
		sinA := math.Sin(ang)

		rotPt := func(lx, ly float64) [2]float64 {
			return [2]float64{
				half + lx*cosA - ly*sinA,
				half + lx*sinA + ly*cosA,
			}
		}

		// Timber spar
		spar := [][2]float64{
			rotPt(0, -3), rotPt(armLen, -3),
			rotPt(armLen, 3), rotPt(0, 3),
		}
		c.fillPolygon(spar, rgb(132, 84, 52))

		// Cream canvas sail
		sail := [][2]float64{
			rotPt(sailStart, 3), rotPt(sailEnd, 3),
			rotPt(sailEnd, 25), rotPt(sailStart, 25),
		}
		c.fillPolygon(sail, rgba(255, 248, 232, 242))

		// Golden trim along outer edge of sail
		trim := [][2]float64{
			rotPt(sailStart, 21), rotPt(sailEnd, 21),
			rotPt(sailEnd, 25), rotPt(sailStart, 25),
		}
		c.fillPolygon(trim, rgb(232, 162, 84))

		// Subtle wooden lattice cross-ribs
		for r := sailStart + 18; r < sailEnd-6; r += 18 {
			rib := [][2]float64{
				rotPt(r, 3), rotPt(r+2, 3),
				rotPt(r+2, 25), rotPt(r, 25),
			}
			c.fillPolygon(rib, rgba(168, 126, 86, 175))
		}
	}

	// Central hub cap
	c.fillCircle(half, half, 12, rgb(118, 70, 42))
	c.fillCircle(half, half, 9, rgb(218, 122, 64))
	c.fillCircle(half-2, half-2, 3.5, rgb(252, 198, 134))
	return c
}

func makeSoftOrb(size int, col color.NRGBA) *canvas {
	c := newCanvas(size, size)
	mid := float64(size) * 0.5
	for y := range size {
		dy := (float64(y) + 0.5 - mid) / mid
		for x := range size {
			dx := (float64(x) + 0.5 - mid) / mid
			d := math.Hypot(dx, dy)
			if d >= 1.0 {
				continue
			}
			glow := math.Pow(1.0-d, 2.2)
			c.set(x, y, rgba(col.R, col.G, col.B, clampByte(float64(col.A)*glow)))
		}
	}
	return c
}

func makeDiamondSpark(size int, col color.NRGBA) *canvas {
	c := newCanvas(size, size)
	mid := float64(size) * 0.5
	for y := range size {
		dy := math.Abs(float64(y)+0.5-mid) / mid
		for x := range size {
			dx := math.Abs(float64(x)+0.5-mid) / mid
			d := dx + dy
			if d > 1.0 {
				continue
			}
			// Hot bright white center transitioning into vivid neon color
			coreMix := clamp01(1.0 - d*1.65)
			r := lerpF(float64(col.R), 255, coreMix*0.7)
			g := lerpF(float64(col.G), 255, coreMix*0.7)
			b := lerpF(float64(col.B), 255, coreMix*0.7)
			a := float64(col.A) * (1.0 - d*0.35)
			c.set(x, y, rgba(clampByte(r), clampByte(g), clampByte(b), clampByte(a)))
		}
	}
	return c
}

// --- assetpacker showcase relics (64x64) ---

func makeRelicRuby(size int) *canvas {
	c := newCanvas(size, size)
	cx, cy := float64(size)*0.5, float64(size)*0.5

	// Soft warm crimson aura
	for y := range size {
		dy := (float64(y) + 0.5 - cy) / (float64(size) * 0.48)
		for x := range size {
			dx := (float64(x) + 0.5 - cx) / (float64(size) * 0.48)
			d := math.Hypot(dx, dy)
			if d < 1.0 {
				g := math.Pow(1.0-d, 2.4) * 0.42
				c.set(x, y, rgba(255, 64, 96, clampByte(g*255)))
			}
		}
	}

	// Ornate golden setting ring & prongs
	c.fillRing(cx, cy, 24.5, 3.0, rgb(214, 168, 62))
	c.fillRing(cx, cy, 22.8, 1.4, rgb(255, 228, 132))
	for i := range 4 {
		ang := float64(i)*math.Pi*0.5 + math.Pi*0.25
		c.fillCircle(cx+math.Cos(ang)*22.5, cy+math.Sin(ang)*22.5, 3.2, rgb(236, 192, 82))
		c.fillCircle(cx+math.Cos(ang)*22.5-0.8, cy+math.Sin(ang)*22.5-0.8, 1.3, rgb(255, 246, 194))
	}

	// Octagonal ruby silhouette (outer outline)
	outer := [][2]float64{
		{cx, cy - 24}, {cx + 15, cy - 13}, {cx + 18, cy + 4},
		{cx + 9, cy + 20}, {cx, cy + 25}, {cx - 9, cy + 20},
		{cx - 18, cy + 4}, {cx - 15, cy - 13},
	}
	c.fillPolygon(outer, rgb(84, 12, 26))

	// Faceted ruby planes
	c.fillPolygon([][2]float64{{cx, cy - 22}, {cx + 13, cy - 12}, {cx, cy - 8}}, rgb(255, 118, 146))
	c.fillPolygon([][2]float64{{cx, cy - 22}, {cx - 13, cy - 12}, {cx, cy - 8}}, rgb(242, 72, 102))
	c.fillPolygon([][2]float64{{cx - 13, cy - 12}, {cx - 16, cy + 3}, {cx - 7, cy + 5}, {cx - 6, cy - 8}}, rgb(198, 28, 56))
	c.fillPolygon([][2]float64{{cx + 13, cy - 12}, {cx + 16, cy + 3}, {cx + 7, cy + 5}, {cx + 6, cy - 8}}, rgb(232, 48, 78))
	c.fillPolygon([][2]float64{{cx - 16, cy + 3}, {cx - 8, cy + 18}, {cx, cy + 23}, {cx - 7, cy + 5}}, rgb(138, 16, 38))
	c.fillPolygon([][2]float64{{cx + 16, cy + 3}, {cx + 8, cy + 18}, {cx, cy + 23}, {cx + 7, cy + 5}}, rgb(172, 22, 48))
	c.fillPolygon([][2]float64{{cx - 7, cy + 5}, {cx + 7, cy + 5}, {cx, cy + 23}}, rgb(156, 18, 44))
	// Crown table facet
	c.fillPolygon([][2]float64{{cx, cy - 12}, {cx + 9, cy - 6}, {cx + 7, cy + 6}, {cx, cy + 12}, {cx - 7, cy + 6}, {cx - 9, cy - 6}}, rgb(224, 38, 68))
	c.fillPolygon([][2]float64{{cx, cy - 10}, {cx + 6, cy - 5}, {cx - 2, cy + 2}, {cx - 7, cy - 4}}, rgb(255, 148, 170))

	// Specular glint star
	c.fillStar(cx-6, cy-11, 5.5, 1.4, 4, rgb(255, 248, 250))
	c.fillCircle(cx+5, cy+10, 1.8, rgba(255, 206, 218, 210))
	return c
}

func makeRelicEmerald(size int) *canvas {
	c := newCanvas(size, size)
	cx, cy := float64(size)*0.5, float64(size)*0.5

	// Soft emerald aura
	for y := range size {
		dy := (float64(y) + 0.5 - cy) / (float64(size) * 0.48)
		for x := range size {
			dx := (float64(x) + 0.5 - cx) / (float64(size) * 0.48)
			d := math.Hypot(dx, dy)
			if d < 1.0 {
				g := math.Pow(1.0-d, 2.4) * 0.42
				c.set(x, y, rgba(52, 240, 152, clampByte(g*255)))
			}
		}
	}

	// Gilded octagonal frame
	frame := [][2]float64{
		{cx - 12, cy - 26}, {cx + 12, cy - 26}, {cx + 22, cy - 16}, {cx + 22, cy + 16},
		{cx + 12, cy + 26}, {cx - 12, cy + 26}, {cx - 22, cy + 16}, {cx - 22, cy - 16},
	}
	c.fillPolygon(frame, rgb(148, 112, 36))
	frameInner := [][2]float64{
		{cx - 11, cy - 24}, {cx + 11, cy - 24}, {cx + 20, cy - 15}, {cx + 20, cy + 15},
		{cx + 11, cy + 24}, {cx - 11, cy + 24}, {cx - 20, cy + 15}, {cx - 20, cy - 15},
	}
	c.fillPolygon(frameInner, rgb(236, 198, 92))

	// Deep emerald body
	body := [][2]float64{
		{cx - 9, cy - 21}, {cx + 9, cy - 21}, {cx + 17, cy - 13}, {cx + 17, cy + 13},
		{cx + 9, cy + 21}, {cx - 9, cy + 21}, {cx - 17, cy + 13}, {cx - 17, cy - 13},
	}
	c.fillPolygon(body, rgb(16, 98, 62))

	// Step-cut emerald facets
	c.fillPolygon([][2]float64{{cx - 9, cy - 21}, {cx + 9, cy - 21}, {cx + 7, cy - 13}, {cx - 7, cy - 13}}, rgb(126, 252, 186))
	c.fillPolygon([][2]float64{{cx - 17, cy - 13}, {cx - 9, cy - 21}, {cx - 7, cy - 13}, {cx - 10, cy + 12}, {cx - 17, cy + 13}}, rgb(34, 178, 112))
	c.fillPolygon([][2]float64{{cx + 17, cy - 13}, {cx + 9, cy - 21}, {cx + 7, cy - 13}, {cx + 10, cy + 12}, {cx + 17, cy + 13}}, rgb(24, 142, 88))
	c.fillPolygon([][2]float64{{cx - 17, cy + 13}, {cx - 9, cy + 21}, {cx + 9, cy + 21}, {cx + 17, cy + 13}, {cx + 10, cy + 12}, {cx - 10, cy + 12}}, rgb(14, 108, 68))

	// Bright central table
	table := [][2]float64{
		{cx - 7, cy - 13}, {cx + 7, cy - 13}, {cx + 10, cy - 9}, {cx + 10, cy + 9},
		{cx + 7, cy + 12}, {cx - 7, cy + 12}, {cx - 10, cy + 9}, {cx - 10, cy - 9},
	}
	c.fillPolygon(table, rgb(44, 214, 134))
	c.fillPolygon([][2]float64{{cx - 7, cy - 12}, {cx + 6, cy - 12}, {cx - 8, cy + 4}}, rgb(156, 255, 206))

	// Sparkle glint
	c.fillStar(cx-6, cy-13, 6.0, 1.5, 4, rgb(244, 255, 250))
	c.fillStar(cx+8, cy+10, 3.8, 1.0, 4, rgb(206, 255, 228))
	return c
}

func makeRelicSapphire(size int) *canvas {
	c := newCanvas(size, size)
	cx, cy := float64(size)*0.5, float64(size)*0.5

	// Soft celestial sapphire aura
	for y := range size {
		dy := (float64(y) + 0.5 - cy) / (float64(size) * 0.48)
		for x := range size {
			dx := (float64(x) + 0.5 - cx) / (float64(size) * 0.48)
			d := math.Hypot(dx, dy)
			if d < 1.0 {
				g := math.Pow(1.0-d, 2.4) * 0.44
				c.set(x, y, rgba(64, 174, 255, clampByte(g*255)))
			}
		}
	}

	// Celestial diamond gold halo & crest finials
	c.fillRing(cx, cy, 24.0, 2.6, rgb(224, 184, 78))
	c.fillStar(cx, cy-25, 5.2, 2.0, 4, rgb(255, 236, 152))
	c.fillStar(cx, cy+25, 4.4, 1.8, 4, rgb(236, 196, 94))
	c.fillCircle(cx-24, cy, 3.0, rgb(242, 204, 102))
	c.fillCircle(cx+24, cy, 3.0, rgb(242, 204, 102))

	// Kite-cut celestial sapphire silhouette
	outer := [][2]float64{
		{cx, cy - 23}, {cx + 19, cy - 2}, {cx, cy + 23}, {cx - 19, cy - 2},
	}
	c.fillPolygon(outer, rgb(14, 34, 96))

	// Faceted sapphire planes
	c.fillPolygon([][2]float64{{cx, cy - 21}, {cx + 17, cy - 2}, {cx, cy - 2}}, rgb(104, 208, 255))
	c.fillPolygon([][2]float64{{cx, cy - 21}, {cx - 17, cy - 2}, {cx, cy - 2}}, rgb(156, 232, 255))
	c.fillPolygon([][2]float64{{cx - 17, cy - 2}, {cx, cy + 21}, {cx, cy - 2}}, rgb(34, 112, 224))
	c.fillPolygon([][2]float64{{cx + 17, cy - 2}, {cx, cy + 21}, {cx, cy - 2}}, rgb(24, 76, 186))

	// Inner crystal diamond core
	core := [][2]float64{
		{cx, cy - 11}, {cx + 9, cy - 2}, {cx, cy + 11}, {cx - 9, cy - 2},
	}
	c.fillPolygon(core, rgb(76, 178, 255))
	c.fillPolygon([][2]float64{{cx, cy - 11}, {cx - 9, cy - 2}, {cx, cy - 2}}, rgb(214, 246, 255))
	c.fillPolygon([][2]float64{{cx, cy - 11}, {cx + 9, cy - 2}, {cx, cy - 2}}, rgb(142, 224, 255))

	// Starburst glint
	c.fillStar(cx-5, cy-8, 6.2, 1.5, 4, rgb(255, 255, 255))
	c.fillCircle(cx+6, cy+6, 1.8, rgba(196, 236, 255, 220))
	return c
}
