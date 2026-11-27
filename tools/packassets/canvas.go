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

// canvas wraps an *image.NRGBA (straight alpha) for crisp deterministic
// procedural pixel-art and texture generation without Ebitengine.
type canvas struct {
	img *image.NRGBA
	w   int
	h   int
}

func newCanvas(w, h int) *canvas {
	return &canvas{
		img: image.NewNRGBA(image.Rect(0, 0, w, h)),
		w:   w,
		h:   h,
	}
}

func (c *canvas) fill(col color.NRGBA) {
	pix := c.img.Pix
	for i := 0; i < len(pix); i += 4 {
		pix[i] = col.R
		pix[i+1] = col.G
		pix[i+2] = col.B
		pix[i+3] = col.A
	}
}

func (c *canvas) set(x, y int, col color.NRGBA) {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return
	}
	i := c.img.PixOffset(x, y)
	c.img.Pix[i] = col.R
	c.img.Pix[i+1] = col.G
	c.img.Pix[i+2] = col.B
	c.img.Pix[i+3] = col.A
}

func (c *canvas) setOpaque(x, y int, col color.NRGBA) {
	col.A = 255
	c.set(x, y, col)
}

// blend composites straight-alpha col with extra opacity factor over the existing pixel.
func (c *canvas) blend(x, y int, col color.NRGBA, alpha float64) {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return
	}
	sa := clamp01(alpha * (float64(col.A) / 255.0))
	if sa <= 0 {
		return
	}
	i := c.img.PixOffset(x, y)
	da := float64(c.img.Pix[i+3]) / 255.0
	outA := sa + da*(1.0-sa)
	if outA <= 0 {
		return
	}
	sr, sg, sb := float64(col.R), float64(col.G), float64(col.B)
	dr, dg, db := float64(c.img.Pix[i]), float64(c.img.Pix[i+1]), float64(c.img.Pix[i+2])
	inv := da * (1.0 - sa)
	c.img.Pix[i] = clampByte((sr*sa + dr*inv) / outA)
	c.img.Pix[i+1] = clampByte((sg*sa + dg*inv) / outA)
	c.img.Pix[i+2] = clampByte((sb*sa + db*inv) / outA)
	c.img.Pix[i+3] = clampByte(outA * 255.0)
}

func (c *canvas) fillRect(x0, y0, w, h int, col color.NRGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			c.blend(x, y, col, 1.0)
		}
	}
}

func (c *canvas) fillCircle(cx, cy, r float64, col color.NRGBA) {
	minX := max(0, int(math.Floor(cx-r-1)))
	maxX := min(c.w-1, int(math.Ceil(cx+r+1)))
	minY := max(0, int(math.Floor(cy-r-1)))
	maxY := min(c.h-1, int(math.Ceil(cy+r+1)))
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Hypot(dx, dy)
			if d <= r+0.55 {
				aa := clamp01(r + 0.55 - d)
				c.blend(x, y, col, aa)
			}
		}
	}
}

func (c *canvas) fillHardCircle(cx, cy, r float64, col color.NRGBA) {
	minX := max(0, int(math.Floor(cx-r-1)))
	maxX := min(c.w-1, int(math.Ceil(cx+r+1)))
	minY := max(0, int(math.Floor(cy-r-1)))
	maxY := min(c.h-1, int(math.Ceil(cy+r+1)))
	r2 := r * r
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			if dx*dx+dy*dy <= r2 {
				c.blend(x, y, col, 1.0)
			}
		}
	}
}

func (c *canvas) fillRing(cx, cy, r, thickness float64, col color.NRGBA) {
	outer := r + thickness*0.5
	inner := r - thickness*0.5
	minX := max(0, int(math.Floor(cx-outer-1)))
	maxX := min(c.w-1, int(math.Ceil(cx+outer+1)))
	minY := max(0, int(math.Floor(cy-outer-1)))
	maxY := min(c.h-1, int(math.Ceil(cy+outer+1)))
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Hypot(dx, dy)
			if d <= outer+0.6 && d >= inner-0.6 {
				aa := clamp01(outer+0.6-d) * clamp01(d-(inner-0.6))
				c.blend(x, y, col, aa)
			}
		}
	}
}

func (c *canvas) fillStar(cx, cy, outerR, innerR float64, points int, col color.NRGBA) {
	minX := max(0, int(math.Floor(cx-outerR-1)))
	maxX := min(c.w-1, int(math.Ceil(cx+outerR+1)))
	minY := max(0, int(math.Floor(cy-outerR-1)))
	maxY := min(c.h-1, int(math.Ceil(cy+outerR+1)))
	step := math.Pi / float64(points)
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Hypot(dx, dy)
			if d > outerR+1 {
				continue
			}
			ang := math.Atan2(dy, dx) + math.Pi*0.5
			if ang < 0 {
				ang += 2 * math.Pi
			}
			sector := math.Mod(ang, 2*step)
			t := math.Abs(sector-step) / step
			maxR := innerR + (outerR-innerR)*(1.0-t)
			if d <= maxR+0.6 {
				aa := clamp01(maxR + 0.6 - d)
				c.blend(x, y, col, aa)
			}
		}
	}
}

func (c *canvas) drawLine(x0, y0, x1, y1, radius float64, col color.NRGBA) {
	dx := x1 - x0
	dy := y1 - y0
	length := math.Hypot(dx, dy)
	if length < 1e-6 {
		c.fillCircle(x0, y0, radius, col)
		return
	}
	steps := int(math.Ceil(length * 2.0))
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.fillCircle(x0+dx*t, y0+dy*t, radius, col)
	}
}

// fillPolygon fills a convex or simple polygon with anti-aliased edges using point-in-polygon + distance.
func (c *canvas) fillPolygon(pts [][2]float64, col color.NRGBA) {
	if len(pts) < 3 {
		return
	}
	minX, maxX := pts[0][0], pts[0][0]
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts[1:] {
		if p[0] < minX {
			minX = p[0]
		}
		if p[0] > maxX {
			maxX = p[0]
		}
		if p[1] < minY {
			minY = p[1]
		}
		if p[1] > maxY {
			maxY = p[1]
		}
	}
	x0 := max(0, int(math.Floor(minX-1)))
	x1 := min(c.w-1, int(math.Ceil(maxX+1)))
	y0 := max(0, int(math.Floor(minY-1)))
	y1 := min(c.h-1, int(math.Ceil(maxY+1)))

	for y := y0; y <= y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x <= x1; x++ {
			px := float64(x) + 0.5
			if pointInPoly(px, py, pts) {
				c.blend(x, y, col, 1.0)
			}
		}
	}
}

func pointInPoly(px, py float64, pts [][2]float64) bool {
	inside := false
	n := len(pts)
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := pts[i][0], pts[i][1]
		xj, yj := pts[j][0], pts[j][1]
		if (yi > py) != (yj > py) && px < (xj-xi)*(py-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

func (c *canvas) savePNG(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir for %s: %w", path, err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := png.Encode(f, c.img); err != nil {
		_ = f.Close()
		return fmt.Errorf("encode png %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func rgb(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func rgba(r, g, b, a uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float64) float64 {
	return clampF(v, 0, 1)
}

func clampByte(v float64) uint8 {
	return uint8(math.Round(clampF(v, 0, 255)))
}

func lerpF(a, b, t float64) float64 {
	return a + (b-a)*t
}

func lerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp01(t)
	return color.NRGBA{
		R: clampByte(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: clampByte(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: clampByte(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: clampByte(float64(a.A) + (float64(b.A)-float64(a.A))*t),
	}
}

func smoothStep(edge0, edge1, x float64) float64 {
	t := clamp01((x - edge0) / (edge1 - edge0))
	return t * t * (3.0 - 2.0*t)
}

func applyWeaveTint(col color.NRGBA, x, y int) color.NRGBA {
	weave := 0.96 + 0.04*math.Sin(float64(x)*0.45)*math.Cos(float64(y)*0.45)
	return color.NRGBA{
		R: clampByte(float64(col.R) * weave),
		G: clampByte(float64(col.G) * weave),
		B: clampByte(float64(col.B) * weave),
		A: col.A,
	}
}

func pixelHash(x, y, salt uint32) uint32 {
	h := (x&31)*374761393 + (y&31)*668265263 + salt*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// detRand is a deterministic splitmix64/xorshift64* PRNG for reproducible starfields and noise.
type detRand struct {
	state uint64
}

func newDetRand(seed uint64) *detRand {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	return &detRand{state: seed}
}

func (r *detRand) nextU64() uint64 {
	x := r.state
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.state = x
	return x * 2685821657736338717
}

func (r *detRand) float01() float64 {
	return float64(r.nextU64()>>11) / float64(uint64(1)<<53)
}

func (r *detRand) floatRange(lo, hi float64) float64 {
	return lo + r.float01()*(hi-lo)
}

func (r *detRand) intRange(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + int(r.nextU64()%uint64(hi-lo))
}
