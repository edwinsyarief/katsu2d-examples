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

	HeroFlagWidth  = 220
	HeroFlagHeight = 130
	BannerWidth    = 92
	BannerHeight   = 185
	BuntingWidth   = 190
	BuntingHeight  = 82

	ForceRadius      = 78.0
	PushStrength     = 135.0
	TugStrength      = -190.0
	DefaultWindForce = 360.0
	DefaultGravityY  = 240.0
	DefaultShade     = 0.34
	MaxWindForce     = 1000.0

	TagHeroFlag = "hero_flag"
)

const (
	ActionFlag1         katsu2d.Action = "flag_1"
	ActionFlag2         katsu2d.Action = "flag_2"
	ActionFlag3         katsu2d.Action = "flag_3"
	ActionFlag4         katsu2d.Action = "flag_4"
	ActionWindDown      katsu2d.Action = "wind_down"
	ActionWindUp        katsu2d.Action = "wind_up"
	ActionFlipWind      katsu2d.Action = "flip_wind"
	ActionWindGust      katsu2d.Action = "wind_gust"
	ActionToggleGravity katsu2d.Action = "toggle_gravity"
	ActionToggleShading katsu2d.Action = "toggle_shading"
	ActionReset         katsu2d.Action = "reset"
	ActionTugMouse      katsu2d.Action = "tug_mouse"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionFlag1:         {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionFlag2:         {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionFlag3:         {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionFlag4:         {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionWindDown:      {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionWindUp:        {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionFlipWind:      {katsu2d.NewKeyConfig(ebiten.KeyF)},
	ActionWindGust:      {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionToggleGravity: {katsu2d.NewKeyConfig(ebiten.KeyG)},
	ActionToggleShading: {katsu2d.NewKeyConfig(ebiten.KeyL)},
	ActionReset:         {katsu2d.NewKeyConfig(ebiten.KeyR)},
	ActionTugMouse:      {katsu2d.NewKeyConfig(ebiten.MouseButtonLeft)},
}

var flagNames = [4]string{
	"Royal Crest",
	"Racing Checkers",
	"Sunset Stripes",
	"Katsu2D Banner",
}

// ClothDemoSystem handles all InputComponent controls, swaps hero flag textures,
// drives mouse force interaction via ScaleCursorPosition, spawns wind gusts,
// and updates the engine overlay HUD and cursor wind-force ring.
type ClothDemoSystem struct {
	clothSys   *katsu2d.ClothSystem
	sceneLayer *katsu2d.LayerSystem
	flagTexIDs [4]int

	hudWorld        *teishoku.World
	hudTextEnt      teishoku.Entity
	cursorRingEnt   teishoku.Entity
	cursorRingShape *katsu2d.CircleShape
	hudTextAccess   *teishoku.Builder[katsu2d.TextComponent]
	ringTransAccess *teishoku.Builder[katsu2d.TransformComponent]

	inputFilter     *teishoku.Filter[katsu2d.InputComponent]
	clothFilter     *teishoku.Filter[katsu2d.ClothComponent]
	heroSpriteTagF  *teishoku.Filter2[katsu2d.SpriteComponent, katsu2d.TagComponent]
	activeFlagIndex int
	windForce       float64
	windDirSign     float64
	gravityEnabled  bool
	shadingEnabled  bool
	wasTugging      bool
	hudRefreshTimer float64
	initialized     bool
}

// NewClothDemoSystem creates a ClothDemoSystem wired to the cloth system, scene layer,
// procedural flag texture IDs, and engine overlay HUD entities.
func NewClothDemoSystem(
	clothSys *katsu2d.ClothSystem,
	sceneLayer *katsu2d.LayerSystem,
	flagTexIDs [4]int,
	hudWorld *teishoku.World,
	hudTextEnt, cursorRingEnt teishoku.Entity,
	cursorRingShape *katsu2d.CircleShape,
) *ClothDemoSystem {
	return &ClothDemoSystem{
		clothSys:        clothSys,
		sceneLayer:      sceneLayer,
		flagTexIDs:      flagTexIDs,
		hudWorld:        hudWorld,
		hudTextEnt:      hudTextEnt,
		cursorRingEnt:   cursorRingEnt,
		cursorRingShape: cursorRingShape,
		windForce:       DefaultWindForce,
		windDirSign:     1.0,
		gravityEnabled:  true,
		shadingEnabled:  true,
	}
}

// Initialize caches ECS filters and overlay builders once.
func (s *ClothDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.clothFilter = teishoku.NewFilter[katsu2d.ClothComponent](w)
	s.heroSpriteTagF = teishoku.NewFilter2[katsu2d.SpriteComponent, katsu2d.TagComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
		s.ringTransAccess = teishoku.NewBuilder[katsu2d.TransformComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update reads InputComponent actions, updates cloth wind/gravity/shading parameters,
// applies cursor force interaction, and refreshes the overlay HUD.
func (s *ClothDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	var (
		nextFlagIdx   = -1
		windDelta     float64
		flipWind      bool
		triggerGust   bool
		toggleGravity bool
		toggleShading bool
		resetAll      bool
		tugging       bool
	)

	inpQ := s.inputFilter.Query()
	for inpQ.Next() {
		inp := inpQ.Get()
		if inp.IsJustPressed(ActionFlag1) {
			nextFlagIdx = 0
		} else if inp.IsJustPressed(ActionFlag2) {
			nextFlagIdx = 1
		} else if inp.IsJustPressed(ActionFlag3) {
			nextFlagIdx = 2
		} else if inp.IsJustPressed(ActionFlag4) {
			nextFlagIdx = 3
		}
		if inp.IsPressed(ActionWindDown) {
			windDelta -= 320.0 * dt
		}
		if inp.IsPressed(ActionWindUp) {
			windDelta += 320.0 * dt
		}
		if inp.IsJustPressed(ActionFlipWind) {
			flipWind = true
		}
		if inp.IsJustPressed(ActionWindGust) {
			triggerGust = true
		}
		if inp.IsJustPressed(ActionToggleGravity) {
			toggleGravity = true
		}
		if inp.IsJustPressed(ActionToggleShading) {
			toggleShading = true
		}
		if inp.IsJustPressed(ActionReset) {
			resetAll = true
		}
		if inp.IsPressed(ActionTugMouse) {
			tugging = true
		}
	}

	if nextFlagIdx >= 0 && nextFlagIdx != s.activeFlagIndex {
		s.activeFlagIndex = nextFlagIdx
		texID := s.flagTexIDs[nextFlagIdx]
		s.heroSpriteTagF.EachChunk(func(sprites []katsu2d.SpriteComponent, tags []katsu2d.TagComponent) {
			for i := range tags {
				if tags[i].Tag == TagHeroFlag {
					sprites[i].TextureID = texID
				}
			}
		})
	}

	clothChanged := false
	if windDelta != 0 {
		s.windForce = katsu2d.Clamp(s.windForce+windDelta, 0, MaxWindForce)
		clothChanged = true
	}
	if flipWind {
		s.windDirSign = -s.windDirSign
		clothChanged = true
	}
	if toggleGravity {
		s.gravityEnabled = !s.gravityEnabled
		clothChanged = true
	}
	if toggleShading {
		s.shadingEnabled = !s.shadingEnabled
		clothChanged = true
	}
	if resetAll {
		s.windForce = DefaultWindForce
		s.windDirSign = 1.0
		s.gravityEnabled = true
		s.shadingEnabled = true
		clothChanged = true
	}

	if clothChanged || resetAll {
		gravY := 0.0
		if s.gravityEnabled {
			gravY = DefaultGravityY
		}
		shade := 0.0
		if s.shadingEnabled {
			shade = DefaultShade
		}
		windDir := katsu2d.V(s.windDirSign, -0.04).Normalize()
		turb := 55.0 + s.windForce*0.22
		speed := 2.2 + (s.windForce/MaxWindForce)*2.6

		s.clothFilter.EachChunk(func(cloths []katsu2d.ClothComponent) {
			for i := range cloths {
				c := &cloths[i]
				c.SetWind(windDir, s.windForce)
				c.WindSpeed = speed
				c.WindTurbulence = turb
				c.Gravity = katsu2d.V(0, gravY)
				c.ShadeStrength = shade
				if resetAll {
					c.Reset()
				}
			}
		})
	}

	if triggerGust && s.clothSys != nil {
		startX := -120.0
		endX := float64(WindowWidth) + 120.0
		if s.windDirSign < 0 {
			startX, endX = endX, startX
		}
		s.clothSys.AddWindGust(katsu2d.StrongWindGust{
			StartPos:        katsu2d.V(startX, 275),
			EndPos:          katsu2d.V(endX, 275),
			Direction:       katsu2d.V(s.windDirSign, -0.03),
			Width:           460,
			Length:          260,
			Strength:        420,
			Duration:        2.2,
			FadeInDuration:  0.22,
			FadeOutDuration: 0.65,
		})
	}

	cursor := s.sceneLayer.ScaleCursorPosition()
	if s.clothSys != nil {
		strength := PushStrength
		radius := ForceRadius
		if tugging {
			strength = TugStrength
			radius = ForceRadius * 1.15
		}
		s.clothSys.SetForceSources(katsu2d.ForceSource{
			Position: cursor,
			Radius:   radius,
			Strength: strength,
		})
	}

	if s.ringTransAccess != nil {
		if rt := s.ringTransAccess.Get(s.cursorRingEnt); rt != nil {
			rt.Position = katsu2d.Point{X: cursor.X - ForceRadius, Y: cursor.Y - ForceRadius}
		}
	}
	if s.cursorRingShape != nil && tugging != s.wasTugging {
		s.wasTugging = tugging
		if tugging {
			s.cursorRingShape.SetColor(
				color.RGBA{R: 255, G: 138, B: 96, A: 24},
				color.RGBA{R: 255, G: 138, B: 96, A: 24},
				color.RGBA{R: 255, G: 138, B: 96, A: 24},
				color.RGBA{R: 255, G: 138, B: 96, A: 24},
			)
			s.cursorRingShape.SetStroke(1.6, color.RGBA{R: 255, G: 158, B: 112, A: 145})
		} else {
			s.cursorRingShape.SetColor(
				color.RGBA{R: 130, G: 215, B: 255, A: 18},
				color.RGBA{R: 130, G: 215, B: 255, A: 18},
				color.RGBA{R: 130, G: 215, B: 255, A: 18},
				color.RGBA{R: 130, G: 215, B: 255, A: 18},
			)
			s.cursorRingShape.SetStroke(1.5, color.RGBA{R: 155, G: 225, B: 255, A: 115})
		}
	}

	s.hudRefreshTimer -= dt
	if clothChanged || resetAll || nextFlagIdx >= 0 || s.hudRefreshTimer <= 0 {
		s.hudRefreshTimer = 0.12
		s.refreshHUD()
	}
}

func (s *ClothDemoSystem) refreshHUD() {
	if s.hudTextAccess == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}

	dirLabel := "East ->"
	if s.windDirSign < 0 {
		dirLabel = "<- West"
	}
	gravLabel := "ON"
	if !s.gravityEnabled {
		gravLabel = "OFF"
	}
	shadeLabel := "ON"
	if !s.shadingEnabled {
		shadeLabel = "OFF"
	}

	txt.Caption = fmt.Sprintf(
		"2D CLOTH & WIND  |  FPS: %.0f  |  Flag [1-4]: %s\n"+
			"Wind [Q/E]: %.0f px/s^2 (%s [F])  |  Gravity [G]: %s  |  Shading [L]: %s\n"+
			"Mouse: Push / LMB Tug  |  [Space] Wind Gust  |  [R] Reset",
		ebiten.ActualFPS(),
		flagNames[s.activeFlagIndex],
		s.windForce,
		dirLabel,
		gravLabel,
		shadeLabel,
	)
}

// Game holds the engine instance for the 2D cloth and flag wind simulation example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the twilight castle backdrop, overlay HUD, and 3 simulated cloth entities.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - 2D Cloth & Flag Wind Simulation"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 16, G: 20, B: 38, A: 255}),
	)

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Engine background layer: scenic twilight coastal castle battlements.
	bgTex := tm.Add(makeTwilightCastleBackdrop(WindowWidth, WindowHeight))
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

	// Engine overlay layer: translucent cursor wind-force ring + rounded HUD panel + TextComponent.
	cursorRing := katsu2d.NewCircleShape(float32(ForceRadius), color.RGBA{R: 130, G: 215, B: 255, A: 18})
	cursorRing.SetStroke(1.5, color.RGBA{R: 155, G: 225, B: 255, A: 115})
	ringT := katsu2d.NewTransformComponent()
	ringT.Position = katsu2d.Point{X: -200, Y: -200}
	cursorRingEnt := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](globalWorld).NewEntityWith(
		ringT,
		katsu2d.NewShapeComponent(cursorRing),
	)
	hudTextEnt := buildHUD(globalWorld, 776, 82)

	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	flagTexIDs := [4]int{
		tm.Add(makeRoyalCrestFlag(HeroFlagWidth, HeroFlagHeight)),
		tm.Add(makeRacingCheckersFlag(HeroFlagWidth, HeroFlagHeight)),
		tm.Add(makeSunsetStripesFlag(HeroFlagWidth, HeroFlagHeight)),
		tm.Add(makeKatsuBannerFlag(HeroFlagWidth, HeroFlagHeight)),
	}
	heraldicTexID := tm.Add(makeHeraldicBanner(BannerWidth, BannerHeight))
	buntingTexID := tm.Add(makeFestivalBunting(BuntingWidth, BuntingHeight))

	clothSys := katsu2d.NewClothSystem()
	sceneLayer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.AddSystem(katsu2d.NewShadowRenderSystem(katsu2d.WithShadowGlobalOpacity(0.28))),
		katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
	)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewClothDemoSystem(clothSys, sceneLayer, flagTexIDs, globalWorld, hudTextEnt, cursorRingEnt, cursorRing))
	scene.AddSystem(clothSys)
	scene.AddSystem(sceneLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		// Grounded contact shadows beneath architectural mounting points.
		shadowBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShadowComponent](world)
		contactPoints := []struct {
			x, y, rx, ry float64
		}{
			{112, 286, 22, 7}, // Main tower flagpole socket
			{327, 344, 20, 6}, // Left bunting merlon cap
			{551, 344, 20, 6}, // Right bunting merlon cap
			{676, 220, 52, 8}, // Right watchtower iron crossbar shadow
		}
		for _, cp := range contactPoints {
			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: cp.x, Y: cp.y}
			sh := katsu2d.NewContactShadow(cp.rx, cp.ry)
			sh.Opacity = 0.28
			shadowBuilder.NewEntityWith(st, sh)
		}

		// 1. Hero Waving Flag (220x130, 16x10 grid, ClothPinLeftEdge) on main tower flagpole.
		heroT := katsu2d.NewTransformComponent()
		heroT.Position = katsu2d.Point{X: 114, Y: 145}
		heroT.Z = 3
		teishoku.NewBuilder5[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.MeshComponent,
			katsu2d.ClothComponent,
			katsu2d.TagComponent,
		](world).NewEntityWith(
			heroT,
			katsu2d.NewSpriteComponent(flagTexIDs[0], HeroFlagWidth, HeroFlagHeight),
			katsu2d.NewGridMeshComponent(10, 16),
			katsu2d.NewClothComponent(
				16, 10,
				katsu2d.WithClothPinMode(katsu2d.ClothPinLeftEdge),
				katsu2d.WithClothGravity(0, DefaultGravityY),
				katsu2d.WithClothWind(katsu2d.V(1, -0.04), DefaultWindForce, 3.2, 134),
				katsu2d.WithClothShading(DefaultShade),
				katsu2d.WithClothPhase(0.0),
			),
			katsu2d.NewTagComponent(TagHeroFlag),
		)

		clothBuilder := teishoku.NewBuilder4[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.MeshComponent,
			katsu2d.ClothComponent,
		](world)

		// 2. Vertical Heraldic Banner (92x185, 8x14 grid, ClothPinTopEdge) on right watchtower bracket.
		bannerT := katsu2d.NewTransformComponent()
		bannerT.Position = katsu2d.Point{X: 630, Y: 220}
		bannerT.Z = 2
		clothBuilder.NewEntityWith(
			bannerT,
			katsu2d.NewSpriteComponent(heraldicTexID, BannerWidth, BannerHeight),
			katsu2d.NewGridMeshComponent(14, 8),
			katsu2d.NewClothComponent(
				8, 14,
				katsu2d.WithClothPinMode(katsu2d.ClothPinTopEdge),
				katsu2d.WithClothGravity(0, DefaultGravityY),
				katsu2d.WithClothWind(katsu2d.V(1, -0.04), DefaultWindForce, 3.0, 128),
				katsu2d.WithClothShading(DefaultShade),
				katsu2d.WithClothPhase(1.7),
			),
		)

		// 3. Draped Festival Tapestry / Bunting (190x82, 14x7 grid, ClothPinTopCorners) between merlons.
		buntingT := katsu2d.NewTransformComponent()
		buntingT.Position = katsu2d.Point{X: 344, Y: 358}
		buntingT.Z = 2
		clothBuilder.NewEntityWith(
			buntingT,
			katsu2d.NewSpriteComponent(buntingTexID, BuntingWidth, BuntingHeight),
			katsu2d.NewGridMeshComponent(7, 14),
			katsu2d.NewClothComponent(
				14, 7,
				katsu2d.WithClothPinMode(katsu2d.ClothPinTopCorners),
				katsu2d.WithClothGravity(0, DefaultGravityY),
				katsu2d.WithClothWind(katsu2d.V(1, -0.04), DefaultWindForce, 3.1, 120),
				katsu2d.WithClothShading(DefaultShade),
				katsu2d.WithClothPhase(3.1),
			),
		)
	}

	g.engine.AddScene("cloth", scene)
	g.engine.SwitchScene("cloth")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 16, B: 28, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 112, G: 140, B: 196, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 234, G: 240, B: 252, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

type rgbaCanvas struct {
	w, h int
	pix  []byte
}

func newRGBACanvas(w, h int) *rgbaCanvas {
	return &rgbaCanvas{
		w:   w,
		h:   h,
		pix: make([]byte, w*h*4),
	}
}

func (c *rgbaCanvas) toImage() *ebiten.Image {
	img := ebiten.NewImage(c.w, c.h)
	img.WritePixels(c.pix)
	return img
}

func (c *rgbaCanvas) setOpaque(x, y int, col color.RGBA) {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return
	}
	idx := (y*c.w + x) * 4
	c.pix[idx] = col.R
	c.pix[idx+1] = col.G
	c.pix[idx+2] = col.B
	c.pix[idx+3] = 255
}

func (c *rgbaCanvas) blend(x, y int, col color.RGBA, alpha float64) {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return
	}
	a := alpha * (float64(col.A) / 255.0)
	if a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	idx := (y*c.w + x) * 4
	inv := 1.0 - a
	c.pix[idx] = uint8(float64(col.R)*a + float64(c.pix[idx])*inv)
	c.pix[idx+1] = uint8(float64(col.G)*a + float64(c.pix[idx+1])*inv)
	c.pix[idx+2] = uint8(float64(col.B)*a + float64(c.pix[idx+2])*inv)
	c.pix[idx+3] = uint8(255.0*a + float64(c.pix[idx+3])*inv)
}

func (c *rgbaCanvas) fillRect(x0, y0, w, h int, col color.RGBA) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			c.blend(x, y, col, 1.0)
		}
	}
}

func (c *rgbaCanvas) fillCircle(cx, cy, r float64, col color.RGBA) {
	minX := max(0, int(math.Floor(cx-r-1)))
	maxX := min(c.w-1, int(math.Ceil(cx+r+1)))
	minY := max(0, int(math.Floor(cy-r-1)))
	maxY := min(c.h-1, int(math.Ceil(cy+r+1)))
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Hypot(dx, dy)
			if d <= r+0.6 {
				aa := katsu2d.Clamp(r+0.6-d, 0, 1)
				c.blend(x, y, col, aa)
			}
		}
	}
}

func (c *rgbaCanvas) fillStar(cx, cy, outerR, innerR float64, points int, col color.RGBA) {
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
				aa := katsu2d.Clamp(maxR+0.6-d, 0, 1)
				c.blend(x, y, col, aa)
			}
		}
	}
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	t = katsu2d.Clamp(t, 0, 1)
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

func applyWeaveTint(col color.RGBA, x, y int) color.RGBA {
	weave := 0.96 + 0.04*math.Sin(float64(x)*0.45)*math.Cos(float64(y)*0.45)
	return color.RGBA{
		R: uint8(katsu2d.Clamp(float64(col.R)*weave, 0, 255)),
		G: uint8(katsu2d.Clamp(float64(col.G)*weave, 0, 255)),
		B: uint8(katsu2d.Clamp(float64(col.B)*weave, 0, 255)),
		A: col.A,
	}
}

func drawHoistSleeveAndGrommets(c *rgbaCanvas, sleeveW int, sleeveCol color.RGBA) {
	c.fillRect(0, 0, sleeveW, c.h, sleeveCol)
	c.fillRect(sleeveW-1, 0, 1, c.h, color.RGBA{R: 18, G: 20, B: 28, A: 140})
	grommetYs := []float64{16, float64(c.h) * 0.5, float64(c.h) - 16}
	for _, gy := range grommetYs {
		c.fillCircle(float64(sleeveW)*0.5, gy, 4.2, color.RGBA{R: 214, G: 176, B: 82, A: 255})
		c.fillCircle(float64(sleeveW)*0.5, gy, 2.0, color.RGBA{R: 32, G: 36, B: 46, A: 255})
	}
}

func makeTwilightCastleBackdrop(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)

	// 1. Twilight gradient sky (top indigo -> mid plum -> warm sunset horizon).
	skyTop := color.RGBA{R: 16, G: 22, B: 52, A: 255}
	skyMid := color.RGBA{R: 72, G: 48, B: 96, A: 255}
	skyLow := color.RGBA{R: 214, G: 108, B: 84, A: 255}
	skyGlow := color.RGBA{R: 245, G: 168, B: 96, A: 255}
	horizonY := 378

	for y := 0; y < horizonY; y++ {
		t := float64(y) / float64(horizonY)
		var rowCol color.RGBA
		switch {
		case t < 0.48:
			rowCol = lerpColor(skyTop, skyMid, t/0.48)
		case t < 0.85:
			rowCol = lerpColor(skyMid, skyLow, (t-0.48)/0.37)
		default:
			rowCol = lerpColor(skyLow, skyGlow, (t-0.85)/0.15)
		}
		for x := 0; x < w; x++ {
			c.setOpaque(x, y, rowCol)
		}
	}

	// Soft setting sun radial glow near center-right horizon.
	sunX, sunY := 448.0, 366.0
	for y := 230; y < horizonY; y++ {
		dy := float64(y) - sunY
		for x := 240; x < 660; x++ {
			dx := float64(x) - sunX
			d := math.Hypot(dx, dy)
			if d < 145 {
				glow := math.Pow(1.0-d/145.0, 2.2)
				c.blend(x, y, color.RGBA{R: 255, G: 205, B: 132, A: 255}, glow*0.42)
			}
		}
	}
	c.fillCircle(sunX, sunY, 26, color.RGBA{R: 255, G: 228, B: 165, A: 190})

	// Subtle twilight stars in upper sky.
	stars := [][3]float64{
		{612, 46, 1.4}, {664, 82, 1.1}, {728, 38, 1.6}, {760, 108, 1.2},
		{596, 118, 1.0}, {694, 134, 1.3}, {228, 116, 1.1}, {356, 128, 1.2},
		{482, 118, 1.0}, {546, 74, 1.3}, {38, 92, 1.2}, {28, 178, 1.1},
	}
	for _, st := range stars {
		c.fillCircle(st[0], st[1], st[2], color.RGBA{R: 245, G: 242, B: 255, A: 195})
	}

	// 2. Distant coastal ocean horizon with sunset water shimmer.
	seaTop := color.RGBA{R: 28, G: 44, B: 74, A: 255}
	seaBot := color.RGBA{R: 15, G: 26, B: 46, A: 255}
	for y := horizonY; y < h; y++ {
		t := float64(y-horizonY) / float64(h-horizonY)
		base := lerpColor(seaTop, seaBot, t)
		wave := math.Sin(float64(y)*0.55) * 3.0
		for x := 0; x < w; x++ {
			col := base
			dx := math.Abs(float64(x) - sunX)
			shimmerWidth := 32.0 + t*95.0
			if dx < shimmerWidth && y < 485 {
				ripple := math.Max(0, math.Sin(float64(x)*0.16+float64(y)*0.9+wave))
				factor := (1.0 - dx/shimmerWidth) * ripple * (1.0 - t*0.85) * 0.55
				col = lerpColor(col, color.RGBA{R: 248, G: 174, B: 108, A: 255}, factor)
			}
			c.setOpaque(x, y, col)
		}
	}

	// Distant coastal headlands.
	for x := 0; x < w; x++ {
		fx := float64(x)
		leftRidge := 356.0 + 18.0*math.Sin(fx*0.011) + 7.0*math.Cos(fx*0.031)
		if x < 310 {
			for y := int(leftRidge); y < horizonY; y++ {
				c.setOpaque(x, y, color.RGBA{R: 30, G: 28, B: 52, A: 255})
			}
		}
		if x > 555 {
			rightRidge := 352.0 + 14.0*math.Sin(fx*0.015+1.2)
			for y := int(rightRidge); y < horizonY; y++ {
				c.setOpaque(x, y, color.RGBA{R: 28, G: 26, B: 48, A: 255})
			}
		}
	}

	// 3. Stone castle battlements, towers, merlons, iron flagpoles & hanging brackets.
	drawStoneBlock := func(bx, by, bw, bh int, baseCol color.RGBA) {
		for y := by; y < by+bh; y++ {
			for x := bx; x < bx+bw; x++ {
				noise := math.Sin(float64(x)*0.27+float64(y)*0.19)*6.0 +
					math.Cos(float64(x)*0.13-float64(y)*0.31)*4.0
				r := katsu2d.Clamp(float64(baseCol.R)+noise, 0, 255)
				g := katsu2d.Clamp(float64(baseCol.G)+noise, 0, 255)
				b := katsu2d.Clamp(float64(baseCol.B)+noise, 0, 255)
				col := color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
				if x == bx+bw-1 || y == by+bh-1 {
					col = lerpColor(col, color.RGBA{R: 18, G: 22, B: 32, A: 255}, 0.45)
				} else if x == bx || y == by {
					col = lerpColor(col, color.RGBA{R: 120, G: 126, B: 148, A: 255}, 0.22)
				}
				c.setOpaque(x, y, col)
			}
		}
	}

	drawStoneWall := func(wx, wy, ww, wh, brickW, brickH int, baseCol color.RGBA) {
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

	towerStone := color.RGBA{R: 66, G: 72, B: 88, A: 255}
	wallStone := color.RGBA{R: 56, G: 62, B: 78, A: 255}
	capStone := color.RGBA{R: 88, G: 94, B: 112, A: 255}

	// Left main tower (supports Hero Flag flagpole).
	drawStoneWall(60, 288, 104, h-288, 26, 16, towerStone)
	drawStoneBlock(54, 284, 116, 10, capStone) // Cornice ledge
	for _, mx := range []int{58, 98, 138} {
		drawStoneBlock(mx, 268, 26, 18, capStone)
	}
	// Tower arrow slit window.
	c.fillRect(108, 342, 8, 34, color.RGBA{R: 18, G: 20, B: 30, A: 255})
	c.fillRect(102, 355, 20, 5, color.RGBA{R: 18, G: 20, B: 30, A: 255})
	c.fillRect(110, 346, 4, 26, color.RGBA{R: 235, G: 158, B: 74, A: 140}) // Warm interior glow

	// Center curtain wall + merlon pillars (supports Draped Festival Tapestry).
	drawStoneWall(164, 444, 472, h-444, 28, 16, wallStone)
	drawStoneBlock(164, 438, 472, 10, capStone)
	for _, mx := range []int{190, 248, 582} {
		drawStoneBlock(mx, 418, 28, 20, capStone)
	}
	// Two taller stone merlon pillars anchoring the festival bunting at (344, 358) and (534, 358).
	drawStoneWall(306, 346, 40, 96, 20, 14, towerStone)
	drawStoneBlock(302, 340, 48, 8, capStone)
	drawStoneWall(532, 346, 40, 96, 20, 14, towerStone)
	drawStoneBlock(528, 340, 48, 8, capStone)

	// Right watchtower (supports Vertical Heraldic Banner).
	drawStoneWall(636, 178, 112, h-178, 28, 16, towerStone)
	drawStoneBlock(630, 174, 124, 10, capStone)
	for _, mx := range []int{634, 678, 722} {
		drawStoneBlock(mx, 158, 28, 18, capStone)
	}
	c.fillRect(688, 445, 10, 38, color.RGBA{R: 18, G: 20, B: 30, A: 255})
	c.fillRect(690, 449, 6, 30, color.RGBA{R: 225, G: 148, B: 68, A: 115})

	// Warm sunset rim-light along right/upper stone edges.
	for y := 268; y < h; y++ {
		c.blend(163, y, color.RGBA{R: 245, G: 162, B: 102, A: 255}, 0.25)
	}

	// Main tower wrought-iron flagpole for Hero Flag at x = 112, y = 132..284.
	c.fillRect(104, 276, 16, 10, color.RGBA{R: 38, G: 42, B: 54, A: 255}) // Iron socket base
	c.fillRect(109, 132, 6, 146, color.RGBA{R: 48, G: 54, B: 68, A: 255})
	c.fillRect(110, 132, 2, 146, color.RGBA{R: 118, G: 128, B: 148, A: 255}) // Specular edge
	c.fillCircle(112, 128, 6.5, color.RGBA{R: 224, G: 182, B: 74, A: 255})  // Gold finial orb
	c.fillCircle(110.5, 126.5, 2.5, color.RGBA{R: 255, G: 242, B: 184, A: 255})

	// Iron tie-rings on merlon pillars for Draped Festival Tapestry.
	for _, rx := range []float64{344, 534} {
		c.fillCircle(rx, 358, 5.0, color.RGBA{R: 46, G: 52, B: 66, A: 255})
		c.fillCircle(rx, 358, 2.2, color.RGBA{R: 214, G: 176, B: 82, A: 255})
	}

	// Wrought-iron hanging crossbar on right watchtower for Vertical Heraldic Banner.
	c.fillRect(622, 214, 108, 6, color.RGBA{R: 46, G: 52, B: 66, A: 255})
	c.fillRect(622, 215, 108, 2, color.RGBA{R: 122, G: 132, B: 154, A: 255})
	c.fillRect(646, 220, 8, 14, color.RGBA{R: 38, G: 42, B: 54, A: 255})
	c.fillRect(698, 220, 8, 14, color.RGBA{R: 38, G: 42, B: 54, A: 255})
	c.fillCircle(620, 217, 5.0, color.RGBA{R: 214, G: 176, B: 82, A: 255})
	c.fillCircle(732, 217, 5.0, color.RGBA{R: 214, G: 176, B: 82, A: 255})

	return c.toImage()
}

// Flag 1: Royal Crest (crimson & gold cross with golden emblem star).
func makeRoyalCrestFlag(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	crimson := color.RGBA{R: 158, G: 24, B: 40, A: 255}
	darkCrimson := color.RGBA{R: 116, G: 16, B: 30, A: 255}
	gold := color.RGBA{R: 234, G: 186, B: 64, A: 255}
	brightGold := color.RGBA{R: 252, G: 228, B: 136, A: 255}
	trim := color.RGBA{R: 128, G: 86, B: 18, A: 255}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			col := crimson
			if y < 4 || y >= h-4 || x >= w-4 {
				col = trim
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	crossX := 78
	crossY := h / 2
	// Cross border & body.
	c.fillRect(crossX-13, 0, 26, h, trim)
	c.fillRect(0, crossY-13, w, 26, trim)
	c.fillRect(crossX-10, 0, 20, h, gold)
	c.fillRect(0, crossY-10, w, 20, gold)
	c.fillRect(crossX-4, 0, 8, h, brightGold)
	c.fillRect(0, crossY-4, w, 8, brightGold)

	// Central heraldic medallion & 8-point golden star.
	c.fillCircle(float64(crossX), float64(crossY), 24, trim)
	c.fillCircle(float64(crossX), float64(crossY), 21, gold)
	c.fillCircle(float64(crossX), float64(crossY), 17, darkCrimson)
	c.fillStar(float64(crossX), float64(crossY), 14, 5.5, 8, brightGold)

	drawHoistSleeveAndGrommets(c, 10, color.RGBA{R: 102, G: 16, B: 26, A: 255})
	return c.toImage()
}

// Flag 2: Racing Checkers (obsidian & ivory checkers with crimson trim).
func makeRacingCheckersFlag(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	obsidian := color.RGBA{R: 24, G: 28, B: 36, A: 255}
	ivory := color.RGBA{R: 242, G: 238, B: 226, A: 255}
	redTrim := color.RGBA{R: 214, G: 48, B: 56, A: 255}

	const cell = 22
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			col := obsidian
			if ((x/cell)+(y/cell))%2 == 0 {
				col = ivory
			}
			if y < 6 || y >= h-6 || x >= w-6 {
				col = redTrim
			} else if y < 8 || y >= h-8 || x >= w-8 {
				col = color.RGBA{R: 245, G: 210, B: 112, A: 255}
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	drawHoistSleeveAndGrommets(c, 10, color.RGBA{R: 168, G: 36, B: 44, A: 255})
	return c.toImage()
}

// Flag 3: Sunset Stripes (coral, gold, violet & midnight bands with crescent moon).
func makeSunsetStripesFlag(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	bands := [4]color.RGBA{
		{R: 232, G: 102, B: 82, A: 255},
		{R: 242, G: 178, B: 76, A: 255},
		{R: 108, G: 68, B: 138, A: 255},
		{R: 26, G: 34, B: 76, A: 255},
	}

	bandH := float64(h) / 4.0
	for y := 0; y < h; y++ {
		idx := min(3, int(float64(y)/bandH))
		col := bands[idx]
		if y < 3 || y >= h-3 || math.Mod(float64(y), bandH) < 1.5 {
			col = lerpColor(col, color.RGBA{R: 250, G: 224, B: 148, A: 255}, 0.35)
		}
		for x := 0; x < w; x++ {
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	// Crescent moon + companion stars in upper-left canton.
	moonX, moonY := 58.0, 44.0
	for y := 14; y < 74; y++ {
		for x := 28; x < 88; x++ {
			dOuter := math.Hypot(float64(x)+0.5-moonX, float64(y)+0.5-moonY)
			dInner := math.Hypot(float64(x)+0.5-(moonX+8.0), float64(y)+0.5-(moonY-3.5))
			if dOuter <= 20.5 && dInner >= 15.8 {
				aa := katsu2d.Clamp(20.5-dOuter+0.6, 0, 1) * katsu2d.Clamp(dInner-15.8+0.6, 0, 1)
				c.blend(x, y, color.RGBA{R: 255, G: 238, B: 172, A: 255}, aa)
			}
		}
	}
	c.fillStar(84, 34, 6.0, 2.4, 5, color.RGBA{R: 255, G: 242, B: 190, A: 255})
	c.fillStar(96, 52, 4.2, 1.8, 5, color.RGBA{R: 255, G: 238, B: 178, A: 255})

	drawHoistSleeveAndGrommets(c, 10, color.RGBA{R: 22, G: 26, B: 58, A: 255})
	return c.toImage()
}

// Flag 4: Katsu2D Banner (cobalt/teal diagonal emblem with glowing geometric diamond).
func makeKatsuBannerFlag(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	cobalt := color.RGBA{R: 22, G: 50, B: 108, A: 255}
	teal := color.RGBA{R: 24, G: 146, B: 158, A: 255}
	sashWhite := color.RGBA{R: 238, G: 246, B: 255, A: 255}
	sashGold := color.RGBA{R: 246, G: 198, B: 82, A: 255}

	for y := 0; y < h; y++ {
		ny := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			nx := float64(x) / float64(w)
			diag := (nx - (1.0 - ny))
			var col color.RGBA
			switch {
			case math.Abs(diag) < 0.045:
				col = sashWhite
			case math.Abs(diag) < 0.075:
				col = sashGold
			case diag < 0:
				col = lerpColor(cobalt, color.RGBA{R: 34, G: 72, B: 142, A: 255}, nx)
			default:
				col = lerpColor(teal, color.RGBA{R: 42, G: 186, B: 184, A: 255}, ny)
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	// Central glowing faceted geometric diamond.
	cx, cy := float64(w)*0.52, float64(h)*0.5
	for y := int(cy - 34); y <= int(cy+34); y++ {
		dy := math.Abs(float64(y) + 0.5 - cy)
		for x := int(cx - 34); x <= int(cx+34); x++ {
			dx := math.Abs(float64(x) + 0.5 - cx)
			manh := dx + dy
			if manh <= 30 {
				var col color.RGBA
				switch {
				case manh > 25:
					col = sashGold
				case manh > 17:
					col = color.RGBA{R: 18, G: 36, B: 74, A: 255}
				case manh > 9:
					col = color.RGBA{R: 92, G: 232, B: 246, A: 255}
				default:
					col = color.RGBA{R: 244, G: 252, B: 255, A: 255}
				}
				aa := katsu2d.Clamp(30.6-manh, 0, 1)
				c.blend(x, y, col, aa)
			}
		}
	}

	drawHoistSleeveAndGrommets(c, 10, color.RGBA{R: 16, G: 34, B: 78, A: 255})
	return c.toImage()
}

// Vertical Heraldic Banner (92x185) with scalloped/pointed bottom hem.
func makeHeraldicBanner(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	navy := color.RGBA{R: 26, G: 44, B: 88, A: 255}
	burgundy := color.RGBA{R: 142, G: 28, B: 46, A: 255}
	gold := color.RGBA{R: 230, G: 186, B: 68, A: 255}
	darkGold := color.RGBA{R: 146, G: 102, B: 26, A: 255}

	midX := float64(w) * 0.5
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Pointed swallowtail hem in bottom 36px.
			hemCut := float64(h) - 34.0 + 34.0*(1.0-math.Abs(float64(x)-midX)/midX)
			if float64(y) > hemCut {
				continue
			}
			col := navy
			if x >= w/2 {
				col = burgundy
			}
			// Ornate border & pointed bottom trim.
			if x < 5 || x >= w-5 || y < 8 || float64(y) >= hemCut-5 {
				col = gold
				if x < 2 || x >= w-2 || y < 3 || float64(y) >= hemCut-2 {
					col = darkGold
				}
			}
			c.setOpaque(x, y, applyWeaveTint(col, x, y))
		}
	}

	// Golden chevron & emblem star on chest of banner.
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
	c.fillStar(midX, 50, 9.5, 4.0, 5, color.RGBA{R: 142, G: 28, B: 46, A: 255})

	return c.toImage()
}

// Draped Festival Tapestry / Bunting (190x82) with scalloped bottom fringe.
func makeFestivalBunting(w, h int) *ebiten.Image {
	c := newRGBACanvas(w, h)
	crimson := color.RGBA{R: 168, G: 38, B: 52, A: 255}
	teal := color.RGBA{R: 32, G: 116, B: 122, A: 255}
	gold := color.RGBA{R: 238, G: 194, B: 74, A: 255}
	darkGold := color.RGBA{R: 148, G: 102, B: 24, A: 255}

	const scallops = 5.0
	scallopW := float64(w) / scallops

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Scalloped lower hem.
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

			// Diamond pattern inside each panel.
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

	return c.toImage()
}

func main() {
	game := NewGame()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
