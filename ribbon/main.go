package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/edwinsyarief/katsu2d"
	"github.com/edwinsyarief/teishoku"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	WindowWidth  = 800
	WindowHeight = 600

	OrbitCenterX = 400.0
	OrbitCenterY = 325.0

	MinLifetime     = 0.25
	MaxLifetime     = 2.00
	LifetimeStep    = 0.25
	DefaultLifetime = 0.85

	MinWidth     = 10.0
	MaxWidth     = 42.0
	WidthStep    = 4.0
	DefaultWidth = 26.0

	GlowSpriteSize  = 36
	RibbonTexWidth  = 64
	RibbonTexHeight = 32
)

const (
	ActionPalette1     katsu2d.Action = "palette_1"
	ActionPalette2     katsu2d.Action = "palette_2"
	ActionPalette3     katsu2d.Action = "palette_3"
	ActionPalette4     katsu2d.Action = "palette_4"
	ActionNextColor    katsu2d.Action = "next_palette"
	ActionToggleAuto   katsu2d.Action = "toggle_auto_orbit"
	ActionToggleDbg    katsu2d.Action = "toggle_debug"
	ActionLifeDown     katsu2d.Action = "lifetime_down"
	ActionLifeUp       katsu2d.Action = "lifetime_up"
	ActionWidthDown    katsu2d.Action = "width_down"
	ActionWidthUp      katsu2d.Action = "width_up"
	ActionCycleTexMode katsu2d.Action = "cycle_tex_mode"
	ActionCyclePattern katsu2d.Action = "cycle_pattern"
	ActionToggleUVFlow katsu2d.Action = "toggle_uv_flow"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionPalette1:     {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionPalette2:     {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionPalette3:     {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionPalette4:     {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionNextColor:    {katsu2d.NewKeyConfig(ebiten.KeyC)},
	ActionToggleAuto:   {katsu2d.NewKeyConfig(ebiten.KeyA)},
	ActionToggleDbg:    {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionLifeDown:     {katsu2d.NewKeyConfig(ebiten.KeyLeftBracket)},
	ActionLifeUp:       {katsu2d.NewKeyConfig(ebiten.KeyRightBracket)},
	ActionWidthDown:    {katsu2d.NewKeyConfig(ebiten.KeyMinus)},
	ActionWidthUp:      {katsu2d.NewKeyConfig(ebiten.KeyEqual)},
	ActionCycleTexMode: {katsu2d.NewKeyConfig(ebiten.KeyT)},
	ActionCyclePattern: {katsu2d.NewKeyConfig(ebiten.KeyP)},
	ActionToggleUVFlow: {katsu2d.NewKeyConfig(ebiten.KeyU)},
}

var ribbonTexModes = []katsu2d.LineTextureMode{
	katsu2d.LineTextureNone,
	katsu2d.LineTextureTile,
	katsu2d.LineTextureStretch,
}

var ribbonPatternNames = [3]string{
	"Arcane Stream",
	"Plasma Bolt",
	"Starburst Flow",
}

type ribbonPalette struct {
	name   string
	colors []color.RGBA
	head   color.RGBA
	halo   color.RGBA
}

var ribbonPalettes = []ribbonPalette{
	{
		name: "Solar Flame",
		colors: []color.RGBA{
			{R: 255, G: 250, B: 215, A: 255},
			{R: 255, G: 175, B: 40, A: 255},
			{R: 215, G: 36, B: 54, A: 255},
			{R: 0, G: 0, B: 0, A: 0},
		},
		head: color.RGBA{R: 255, G: 252, B: 230, A: 255},
		halo: color.RGBA{R: 255, G: 165, B: 48, A: 190},
	},
	{
		name: "Cyber Neon",
		colors: []color.RGBA{
			{R: 168, G: 255, B: 255, A: 255},
			{R: 48, G: 145, B: 255, A: 255},
			{R: 232, G: 44, B: 210, A: 255},
			{R: 0, G: 0, B: 0, A: 0},
		},
		head: color.RGBA{R: 225, G: 255, B: 255, A: 255},
		halo: color.RGBA{R: 56, G: 190, B: 255, A: 190},
	},
	{
		name: "Arcane Violet",
		colors: []color.RGBA{
			{R: 238, G: 220, B: 255, A: 255},
			{R: 168, G: 85, B: 247, A: 255},
			{R: 68, G: 42, B: 175, A: 255},
			{R: 0, G: 0, B: 0, A: 0},
		},
		head: color.RGBA{R: 248, G: 236, B: 255, A: 255},
		halo: color.RGBA{R: 176, G: 96, B: 255, A: 190},
	},
	{
		name: "Frost Aurora",
		colors: []color.RGBA{
			{R: 236, G: 252, B: 255, A: 255},
			{R: 72, G: 238, B: 196, A: 255},
			{R: 24, G: 110, B: 205, A: 255},
			{R: 0, G: 0, B: 0, A: 0},
		},
		head: color.RGBA{R: 242, G: 255, B: 255, A: 255},
		halo: color.RGBA{R: 76, G: 238, B: 200, A: 190},
	},
}

// RibbonSystem updates and renders interactive cursor and orbiting comet ribbon trails,
// processes InputComponent shortcuts, and updates the overlay HUD text.
type RibbonSystem struct {
	sceneLayer    *katsu2d.LayerSystem
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]
	inputFilter   *teishoku.Filter[katsu2d.InputComponent]

	grid           *katsu2d.GridLine
	cursorRibbon   *katsu2d.RibbonTrails
	cometRibbon    *katsu2d.RibbonTrails
	glowImg        *ebiten.Image
	ribbonTextures [3]*ebiten.Image

	gridOpts   ebiten.DrawTrianglesOptions
	ribbonOpts ebiten.DrawTrianglesOptions

	cometPos    katsu2d.Vector
	orbitTime   float64
	paletteIdx  int
	texModeIdx  int
	patternIdx  int
	texOffset   float64
	lifetime    float64
	maxWidth    float64
	autoOrbit   bool
	uvFlow      bool
	isDebug     bool
	initialized bool
}

// NewRibbonSystem creates a RibbonSystem configured with cosmic grid lines,
// textured Catmull-Rom ribbon trails, a glow head sprite, and HUD linkage.
func NewRibbonSystem(hudWorld *teishoku.World, hudTextEnt teishoku.Entity, glowImg *ebiten.Image) *RibbonSystem {
	grid := katsu2d.NewGridLine(katsu2d.V(0, 0), 50, 12, 16, 1.0)
	grid.SetColor(color.RGBA{R: 26, G: 32, B: 56, A: 90})

	s := &RibbonSystem{
		hudWorld:     hudWorld,
		hudTextEnt:   hudTextEnt,
		grid:         grid,
		cursorRibbon: newConfiguredRibbon(),
		cometRibbon:  newConfiguredRibbon(),
		glowImg:      glowImg,
		ribbonTextures: [3]*ebiten.Image{
			makeArcaneStreamTexture(RibbonTexWidth, RibbonTexHeight),
			makePlasmaBoltTexture(RibbonTexWidth, RibbonTexHeight),
			makeStarburstFlowTexture(RibbonTexWidth, RibbonTexHeight),
		},
		gridOpts: ebiten.DrawTrianglesOptions{
			AntiAlias: true,
		},
		ribbonOpts: ebiten.DrawTrianglesOptions{
			AntiAlias: true,
			Address:   ebiten.AddressRepeat,
			Blend: ebiten.Blend{
				BlendOperationRGB:   ebiten.BlendOperationMax,
				BlendOperationAlpha: ebiten.BlendOperationMax,
			},
		},
		cometPos:   katsu2d.V(OrbitCenterX, OrbitCenterY),
		texModeIdx: 1, // LineTextureTile
		patternIdx: 0, // Arcane Stream
		lifetime:   DefaultLifetime,
		maxWidth:   DefaultWidth,
		autoOrbit:  true,
		uvFlow:     true,
	}
	s.applyRibbonSettings()
	return s
}

func newConfiguredRibbon() *katsu2d.RibbonTrails {
	rt := katsu2d.NewRibbonTrails()
	rt.SetJointMode(katsu2d.LineJointRound)
	rt.EnableCatmullRom(true, 6)
	return rt
}

// SetSceneLayer assigns the LayerSystem used to convert screen cursor positions into canvas coordinates.
func (s *RibbonSystem) SetSceneLayer(layer *katsu2d.LayerSystem) {
	s.sceneLayer = layer
}

// Dispose releases GPU resources owned directly by the RibbonSystem.
func (s *RibbonSystem) Dispose() {
	if s.glowImg != nil {
		s.glowImg.Deallocate()
		s.glowImg = nil
	}
	for i := range s.ribbonTextures {
		if s.ribbonTextures[i] != nil {
			s.ribbonTextures[i].Deallocate()
			s.ribbonTextures[i] = nil
		}
	}
}

// Initialize caches ECS filters and HUD text builders.
func (s *RibbonSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update reads InputComponent actions, advances the cursor and auto-comet trails, and refreshes the HUD.
func (s *RibbonSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	settingsChanged := false
	iq := s.inputFilter.Query()
	for iq.Next() {
		inp := iq.Get()

		if inp.IsJustPressed(ActionPalette1) {
			s.paletteIdx = 0
			settingsChanged = true
		} else if inp.IsJustPressed(ActionPalette2) {
			s.paletteIdx = 1
			settingsChanged = true
		} else if inp.IsJustPressed(ActionPalette3) {
			s.paletteIdx = 2
			settingsChanged = true
		} else if inp.IsJustPressed(ActionPalette4) {
			s.paletteIdx = 3
			settingsChanged = true
		} else if inp.IsJustPressed(ActionNextColor) {
			s.paletteIdx = (s.paletteIdx + 1) % len(ribbonPalettes)
			settingsChanged = true
		}

		if inp.IsJustPressed(ActionToggleAuto) {
			s.autoOrbit = !s.autoOrbit
		}

		if inp.IsJustPressed(ActionToggleDbg) {
			s.isDebug = !s.isDebug
			settingsChanged = true
		}

		if inp.IsJustPressed(ActionLifeDown) {
			s.lifetime = katsu2d.Clamp(s.lifetime-LifetimeStep, MinLifetime, MaxLifetime)
			settingsChanged = true
		}
		if inp.IsJustPressed(ActionLifeUp) {
			s.lifetime = katsu2d.Clamp(s.lifetime+LifetimeStep, MinLifetime, MaxLifetime)
			settingsChanged = true
		}

		if inp.IsJustPressed(ActionWidthDown) {
			s.maxWidth = katsu2d.Clamp(s.maxWidth-WidthStep, MinWidth, MaxWidth)
			settingsChanged = true
		}
		if inp.IsJustPressed(ActionWidthUp) {
			s.maxWidth = katsu2d.Clamp(s.maxWidth+WidthStep, MinWidth, MaxWidth)
			settingsChanged = true
		}

		if inp.IsJustPressed(ActionCycleTexMode) {
			s.texModeIdx = (s.texModeIdx + 1) % len(ribbonTexModes)
			settingsChanged = true
		}
		if inp.IsJustPressed(ActionCyclePattern) {
			s.patternIdx = (s.patternIdx + 1) % len(ribbonPatternNames)
			settingsChanged = true
		}
		if inp.IsJustPressed(ActionToggleUVFlow) {
			s.uvFlow = !s.uvFlow
		}
	}

	if settingsChanged {
		s.applyRibbonSettings()
	}

	if s.uvFlow && ribbonTexModes[s.texModeIdx] != katsu2d.LineTextureNone {
		s.texOffset -= dt * 1.25
		if s.texOffset < 0 {
			s.texOffset += 1.0
		}
		s.cursorRibbon.SetTextureOffset(s.texOffset)
		s.cometRibbon.SetTextureOffset(s.texOffset)
	}

	if s.sceneLayer != nil {
		s.cursorRibbon.AddPoint(s.sceneLayer.ScaleCursorPosition())
	} else {
		cx, cy := ebiten.CursorPosition()
		s.cursorRibbon.AddPoint(katsu2d.V(float64(cx), float64(cy)))
	}
	s.cursorRibbon.Update(dt)

	if s.autoOrbit {
		s.orbitTime += dt
		s.cometPos = katsu2d.V(
			OrbitCenterX+255.0*math.Sin(s.orbitTime*1.65)+28.0*math.Cos(s.orbitTime*0.55),
			OrbitCenterY+165.0*math.Sin(s.orbitTime*3.30)+18.0*math.Sin(s.orbitTime*0.85),
		)
		s.cometRibbon.AddPoint(s.cometPos)
	}
	s.cometRibbon.Update(dt)

	s.updateHUD()
}

func (s *RibbonSystem) applyRibbonSettings() {
	pal := ribbonPalettes[s.paletteIdx]
	texMode := ribbonTexModes[s.texModeIdx]
	tex := s.ribbonTextures[s.patternIdx]
	if texMode == katsu2d.LineTextureNone {
		s.ribbonOpts.Address = ebiten.AddressUnsafe
	} else {
		s.ribbonOpts.Address = ebiten.AddressRepeat
	}
	for _, rt := range [2]*katsu2d.RibbonTrails{s.cursorRibbon, s.cometRibbon} {
		rt.SetLifetime(s.lifetime)
		rt.SetWidths(s.maxWidth, s.maxWidth*0.65, 0)
		rt.SetColors(pal.colors...)
		rt.SetTexture(tex)
		rt.SetTextureMode(texMode)
		rt.SetTextureOffset(s.texOffset)
		rt.SetDebugDraw(s.isDebug)
	}
}

func (s *RibbonSystem) updateHUD() {
	if s.hudTextAccess == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}

	txt.Caption = fmt.Sprintf(
		"COSMIC RIBBON TRAILS  |  FPS: %.0f  |  Palette [1-4/C]: %s  |  Auto-Orbit [A]: %s\n"+
			"TexMode [T]: %-7s  |  Pattern [P]: %-14s  |  UV Flow [U]: %s\n"+
			"Lifetime [ / ]: %.2fs  |  Width [-/=]: %.0fpx  |  Debug [Space]: %s  |  Move Mouse: Paint",
		ebiten.ActualFPS(),
		ribbonPalettes[s.paletteIdx].name,
		onOff(s.autoOrbit),
		texModeName(ribbonTexModes[s.texModeIdx]),
		ribbonPatternNames[s.patternIdx],
		onOff(s.uvFlow),
		s.lifetime,
		s.maxWidth,
		onOff(s.isDebug),
	)
}

// Draw renders the cosmic grid, orbiting and cursor ribbon trails, and comet head glow quad.
func (s *RibbonSystem) Draw(w *teishoku.World, rdr *katsu2d.BatchRenderer) {
	rdr.Flush()
	screen := rdr.GetScreen()

	s.grid.Draw(screen, &s.gridOpts)

	if s.autoOrbit {
		s.cometRibbon.Draw(screen, &s.ribbonOpts)
	}
	s.cursorRibbon.Draw(screen, &s.ribbonOpts)

	if s.autoOrbit && s.glowImg != nil {
		pal := ribbonPalettes[s.paletteIdx]
		glowOffset := katsu2d.V(float64(GlowSpriteSize)*0.5, float64(GlowSpriteSize)*0.5)
		pulse := 1.0 + 0.14*math.Sin(s.orbitTime*7.5)
		haloScale := (s.maxWidth / DefaultWidth) * 1.15 * pulse
		coreScale := (s.maxWidth / DefaultWidth) * 0.62 * pulse

		rdr.AddQuad(
			s.cometPos,
			glowOffset,
			katsu2d.ZeroVector,
			katsu2d.V(haloScale, haloScale),
			0,
			s.glowImg,
			pal.halo,
			0, 0, GlowSpriteSize, GlowSpriteSize,
			GlowSpriteSize, GlowSpriteSize,
		)
		rdr.AddQuad(
			s.cometPos,
			glowOffset,
			katsu2d.ZeroVector,
			katsu2d.V(coreScale, coreScale),
			0,
			s.glowImg,
			pal.head,
			0, 0, GlowSpriteSize, GlowSpriteSize,
			GlowSpriteSize, GlowSpriteSize,
		)
	}
}

// Game holds the engine instance for the cosmic ribbon trails example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the cosmic starfield backdrop, HUD overlay, and ribbon showcase scene.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Cosmic Ribbon Trails"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 10, G: 12, B: 24, A: 255}),
	)

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Procedural cosmic starfield & nebula backdrop on Engine background layer.
	bgTex := tm.Add(makeCosmicBackdrop(WindowWidth, WindowHeight))
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](globalWorld).NewEntityWith(
		katsu2d.NewTransformComponent(),
		katsu2d.NewSpriteComponent(bgTex, WindowWidth, WindowHeight),
	)
	g.engine.AddBackgroundSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		),
	)

	// Screen-space rounded HUD panel + TextComponent on Engine overlay layer.
	hudTextEnt := buildHUD(globalWorld, 710, 70)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	glowImg := makeGlowSprite(GlowSpriteSize)
	ribbonSys := NewRibbonSystem(globalWorld, hudTextEnt, glowImg)
	sceneLayer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.AddSystem(ribbonSys),
	)
	ribbonSys.SetSceneLayer(sceneLayer)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(sceneLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		teishoku.NewBuilder[katsu2d.InputComponent](scene.World()).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)
	}
	scene.OnExit = func(e *katsu2d.Engine) {
		sceneLayer.Dispose()
		ribbonSys.Dispose()
	}

	g.engine.AddScene("ribbon", scene)
	g.engine.SwitchScene("ribbon")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 10, G: 14, B: 28, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 78, G: 104, B: 172, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 230, G: 238, B: 252, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeCosmicBackdrop(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	pixels := make([]byte, w*h*4)

	fw := float64(w)
	fh := float64(h)

	for y := range h {
		fy := float64(y)
		ny := (fy/fh - 0.5) * 2.0
		row := y * w
		for x := range w {
			fx := float64(x)
			nx := (fx/fw - 0.5) * 2.0

			// Deep cosmic vignette base.
			distEdge := math.Sqrt(nx*nx + ny*ny)
			vig := katsu2d.Clamp(1.0-0.35*distEdge, 0.55, 1.0)
			r := 9.0 * vig
			g := 11.0 * vig
			b := 24.0 * vig

			// Subtle radial nebula cloud 1 (indigo-violet, upper-left).
			dx1 := (fx - fw*0.28) / (fw * 0.42)
			dy1 := (fy - fh*0.36) / (fh * 0.44)
			d1 := dx1*dx1 + dy1*dy1
			if d1 < 1.0 {
				w1 := (1.0 - d1)
				w1 *= w1
				r += 24.0 * w1
				g += 14.0 * w1
				b += 46.0 * w1
			}

			// Subtle radial nebula cloud 2 (deep cerulean-teal, lower-right).
			dx2 := (fx - fw*0.74) / (fw * 0.45)
			dy2 := (fy - fh*0.66) / (fh * 0.46)
			d2 := dx2*dx2 + dy2*dy2
			if d2 < 1.0 {
				w2 := (1.0 - d2)
				w2 *= w2
				r += 10.0 * w2
				g += 26.0 * w2
				b += 44.0 * w2
			}

			// Subtle central cosmic core bloom.
			dx3 := (fx - fw*0.50) / (fw * 0.34)
			dy3 := (fy - fh*0.54) / (fh * 0.34)
			d3 := dx3*dx3 + dy3*dy3
			if d3 < 1.0 {
				w3 := (1.0 - d3)
				w3 *= w3
				r += 14.0 * w3
				g += 12.0 * w3
				b += 28.0 * w3
			}

			idx := (row + x) * 4
			pixels[idx] = uint8(katsu2d.Clamp(r, 0, 255))
			pixels[idx+1] = uint8(katsu2d.Clamp(g, 0, 255))
			pixels[idx+2] = uint8(katsu2d.Clamp(b, 0, 255))
			pixels[idx+3] = 255
		}
	}

	img.WritePixels(pixels)

	// Procedural starfield layers using temporary star sprites that are deallocated immediately.
	rng := katsu2d.RandomWithSeed(42, 1337)
	star1 := ebiten.NewImage(1, 1)
	star2 := ebiten.NewImage(2, 2)
	var op ebiten.DrawImageOptions

	for range 150 {
		sx := rng.FloatRange(4, fw-4)
		sy := rng.FloatRange(4, fh-4)
		a := uint8(rng.IntRange(75, 190))
		tint := rng.IntRange(0, 3)
		var col color.RGBA
		switch tint {
		case 0:
			col = color.RGBA{R: a, G: a, B: minUint8(a, 35), A: 255}
		case 1:
			col = color.RGBA{R: minUint8(a, 15), G: a, B: a, A: 255}
		default:
			col = color.RGBA{R: a, G: minUint8(a, 10), B: minUint8(a, 25), A: 255}
		}
		star1.Fill(col)
		op.GeoM.Reset()
		op.GeoM.Translate(sx, sy)
		img.DrawImage(star1, &op)
	}

	for range 32 {
		sx := rng.FloatRange(8, fw-8)
		sy := rng.FloatRange(8, fh-8)
		a := uint8(rng.IntRange(140, 235))
		star2.Fill(color.RGBA{R: a, G: a, B: minUint8(a, 20), A: 255})
		op.GeoM.Reset()
		op.GeoM.Translate(sx, sy)
		img.DrawImage(star2, &op)
	}

	star1.Deallocate()
	star2.Deallocate()

	// Soft hero stars with subtle radial halos.
	haloImg := makeGlowSprite(16)
	heroCols := []color.RGBA{
		{R: 180, G: 215, B: 255, A: 185},
		{R: 255, G: 225, B: 175, A: 185},
		{R: 215, G: 185, B: 255, A: 185},
	}
	for i := range 10 {
		sx := rng.FloatRange(24, fw-24)
		sy := rng.FloatRange(90, fh-24)
		col := heroCols[i%len(heroCols)]
		op.GeoM.Reset()
		op.GeoM.Translate(sx-8, sy-8)
		op.ColorScale = katsu2d.RGBAToColorScale(col)
		img.DrawImage(haloImg, &op)
	}
	haloImg.Deallocate()

	return img
}

func minUint8(base, add uint8) uint8 {
	if int(base)+int(add) > 255 {
		return 255
	}
	return base + add
}

func makeGlowSprite(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	pixels := make([]byte, size*size*4)
	center := float64(size) * 0.5
	invRadius := 1.0 / center

	for y := range size {
		dy := (float64(y) + 0.5 - center) * invRadius
		row := y * size
		for x := range size {
			dx := (float64(x) + 0.5 - center) * invRadius
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < 1.0 {
				t := 1.0 - dist
				glow := t * t * (0.45 + 0.55*t)
				v := uint8(katsu2d.Clamp(glow*255.0, 0, 255))
				idx := (row + x) * 4
				pixels[idx] = v
				pixels[idx+1] = v
				pixels[idx+2] = v
				pixels[idx+3] = v
			}
		}
	}

	img.WritePixels(pixels)
	return img
}

func texModeName(mode katsu2d.LineTextureMode) string {
	switch mode {
	case katsu2d.LineTextureNone:
		return "None"
	case katsu2d.LineTextureTile:
		return "Tile"
	case katsu2d.LineTextureStretch:
		return "Stretch"
	default:
		return "Unknown"
	}
}

func onOff(v bool) string {
	if v {
		return "ON"
	}
	return "OFF"
}

// makeArcaneStreamTexture creates a seamless 64x32 intertwined arcane ribbon texture.
func makeArcaneStreamTexture(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	pixels := make([]byte, w*h*4)

	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := katsu2d.Clamp(1.0-av/0.48, 0.0, 1.0)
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

			val := katsu2d.Clamp((0.35*coreAura+0.78*math.Max(strand1, strand2)*sigilPulse)*edgeEnv, 0.0, 1.0)
			if val > 0 {
				c := katsu2d.PremultiplyRGBA(val, val, val, val)
				idx := (y*w + x) * 4
				pixels[idx] = c.R
				pixels[idx+1] = c.G
				pixels[idx+2] = c.B
				pixels[idx+3] = c.A
			}
		}
	}

	img.WritePixels(pixels)
	return img
}

// makePlasmaBoltTexture creates a seamless 64x32 jagged high-voltage plasma arc texture.
func makePlasmaBoltTexture(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	pixels := make([]byte, w*h*4)

	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := katsu2d.Clamp(1.0-av/0.48, 0.0, 1.0)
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

			val := katsu2d.Clamp((mainCore+mainHalo+secArc)*edgeEnv, 0.0, 1.0)
			if val > 0 {
				c := katsu2d.PremultiplyRGBA(val, val, val, val)
				idx := (y*w + x) * 4
				pixels[idx] = c.R
				pixels[idx+1] = c.G
				pixels[idx+2] = c.B
				pixels[idx+3] = c.A
			}
		}
	}

	img.WritePixels(pixels)
	return img
}

// makeStarburstFlowTexture creates a seamless 64x32 stardust & 4-point starburst ribbon texture.
func makeStarburstFlowTexture(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	pixels := make([]byte, w*h*4)

	stars := [4][3]float64{
		{0.125, -0.12, 1.0},
		{0.375, 0.14, 0.85},
		{0.625, -0.06, 0.95},
		{0.875, 0.11, 0.80},
	}

	for y := range h {
		v := (float64(y)+0.5)/float64(h) - 0.5
		av := math.Abs(v)
		edgeEnv := katsu2d.Clamp(1.0-av/0.48, 0.0, 1.0)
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

			val := katsu2d.Clamp((mist+spark)*edgeEnv, 0.0, 1.0)
			if val > 0 {
				c := katsu2d.PremultiplyRGBA(val, val, val, val)
				idx := (y*w + x) * 4
				pixels[idx] = c.R
				pixels[idx+1] = c.G
				pixels[idx+2] = c.B
				pixels[idx+3] = c.A
			}
		}
	}

	img.WritePixels(pixels)
	return img
}

func main() {
	game := NewGame()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
