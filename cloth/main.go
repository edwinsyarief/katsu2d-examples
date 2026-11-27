package main

import (
	"fmt"
	"image/color"
	"log"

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
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Engine background layer: scenic twilight coastal castle battlements.
	bgTex := tm.LoadFromAssetPacker("backdrops/castle_bg.png")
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
		tm.LoadFromAssetPacker("sprites/cloth_flag_royal.png"),
		tm.LoadFromAssetPacker("sprites/cloth_flag_checkers.png"),
		tm.LoadFromAssetPacker("sprites/cloth_flag_sunset.png"),
		tm.LoadFromAssetPacker("sprites/cloth_flag_katsu.png"),
	}
	heraldicTexID := tm.LoadFromAssetPacker("sprites/cloth_banner_heraldic.png")
	buntingTexID := tm.LoadFromAssetPacker("sprites/cloth_bunting_festival.png")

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

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - 2D Cloth & Flag Wind Simulation"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 16, G: 20, B: 38, A: 255}),
	)
	if err := engine.InitAssetReader("../assets/assets.pak", []byte("katsu2d-examples-shared-key-2026")); err != nil {
		log.Fatal(err)
	}
	defer engine.CloseAssetReader()

	game := NewGame(engine)
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
