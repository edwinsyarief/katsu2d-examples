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

	PlayerWidth  = 28
	PlayerHeight = 36

	TagPlayer    = "player"
	TagPillar    = "pillar"
	TagTree      = "tree"
	TagCrate     = "crate"
	TagReflector = "reflector"
)

type ShadowDemoMode int

const (
	ModeProjected ShadowDemoMode = iota
	ModeDrop
	ModeContact
	ModeMixed
)

var modeNames = []string{
	"Projected Skew",
	"Drop Shadow",
	"Contact Blob",
	"Mixed + Reflection",
}

var blurSteps = []float64{0, 3, 6}

const (
	ActionMoveUp       katsu2d.Action = "move_up"
	ActionMoveDown     katsu2d.Action = "move_down"
	ActionMoveLeft     katsu2d.Action = "move_left"
	ActionMoveRight    katsu2d.Action = "move_right"
	ActionJump         katsu2d.Action = "jump"
	ActionModeProj     katsu2d.Action = "mode_projected"
	ActionModeDrop     katsu2d.Action = "mode_drop"
	ActionModeContact  katsu2d.Action = "mode_contact"
	ActionModeMixed    katsu2d.Action = "mode_mixed"
	ActionSunLeft      katsu2d.Action = "sun_left"
	ActionSunRight     katsu2d.Action = "sun_right"
	ActionAutoSweep    katsu2d.Action = "auto_sweep"
	ActionToggleComp   katsu2d.Action = "toggle_composited"
	ActionCycleBlur    katsu2d.Action = "cycle_blur"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionMoveUp:      {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionMoveDown:    {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionMoveLeft:    {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionMoveRight:   {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionJump:        {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionModeProj:    {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionModeDrop:    {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionModeContact: {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionModeMixed:   {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionSunLeft:     {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionSunRight:    {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionAutoSweep:   {katsu2d.NewKeyConfig(ebiten.KeyT)},
	ActionToggleComp:  {katsu2d.NewKeyConfig(ebiten.KeyM)},
	ActionCycleBlur:   {katsu2d.NewKeyConfig(ebiten.KeyB)},
}

// ShadowDemoSystem handles player movement, jump elevation physics, shadow mode switching,
// sun rotation, compositing/blur toggles via InputComponent, and updates the built-in TextComponent HUD.
type ShadowDemoSystem struct {
	shadowSys     *katsu2d.ShadowRenderSystem
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	playerFilter *teishoku.Filter4[
		katsu2d.TransformComponent,
		katsu2d.ShadowComponent,
		katsu2d.TagComponent,
		katsu2d.InputComponent,
	]
	casterFilter *teishoku.Filter3[
		katsu2d.SpriteComponent,
		katsu2d.ShadowComponent,
		katsu2d.TagComponent,
	]
	lightFilter *teishoku.Filter[katsu2d.ShadowLightComponent]

	mode       ShadowDemoMode
	autoSweep  bool
	sunPhase   float64
	blurIndex  int
	jumpHeight float64
	jumpVel    float64

	initialized bool
}

// NewShadowDemoSystem creates a ShadowDemoSystem controlling shadowSys and updating hudTextEnt.
func NewShadowDemoSystem(shadowSys *katsu2d.ShadowRenderSystem, hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *ShadowDemoSystem {
	return &ShadowDemoSystem{
		shadowSys:  shadowSys,
		hudWorld:   hudWorld,
		hudTextEnt: hudTextEnt,
		mode:       ModeProjected,
		sunPhase:   math.Asin(0.6 / 1.35),
	}
}

// Initialize caches ECS filters for the player, casters, global light, and HUD text.
func (s *ShadowDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.playerFilter = teishoku.NewFilter4[
		katsu2d.TransformComponent,
		katsu2d.ShadowComponent,
		katsu2d.TagComponent,
		katsu2d.InputComponent,
	](w)
	s.casterFilter = teishoku.NewFilter3[
		katsu2d.SpriteComponent,
		katsu2d.ShadowComponent,
		katsu2d.TagComponent,
	](w)
	s.lightFilter = teishoku.NewFilter[katsu2d.ShadowLightComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update advances player movement, jump physics, sun lighting, shadow render options, and HUD text.
func (s *ShadowDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	const jumpImpulse = 320.0
	const gravity = 920.0
	const moveSpeed = 200.0

	var sunLeft, sunRight bool
	var switchMode = ShadowDemoMode(-1)

	s.playerFilter.EachChunk(func(
		transforms []katsu2d.TransformComponent,
		shadows []katsu2d.ShadowComponent,
		tags []katsu2d.TagComponent,
		inputs []katsu2d.InputComponent,
	) {
		for i := range tags {
			if tags[i].Tag != TagPlayer {
				continue
			}

			inp := &inputs[i]
			if inp.IsJustPressed(ActionModeProj) {
				switchMode = ModeProjected
			} else if inp.IsJustPressed(ActionModeDrop) {
				switchMode = ModeDrop
			} else if inp.IsJustPressed(ActionModeContact) {
				switchMode = ModeContact
			} else if inp.IsJustPressed(ActionModeMixed) {
				switchMode = ModeMixed
			}

			if inp.IsJustPressed(ActionAutoSweep) {
				s.autoSweep = !s.autoSweep
			}
			if inp.IsJustPressed(ActionToggleComp) && s.shadowSys != nil {
				s.shadowSys.SetComposited(!s.shadowSys.IsComposited())
			}
			if inp.IsJustPressed(ActionCycleBlur) && s.shadowSys != nil {
				s.blurIndex = (s.blurIndex + 1) % len(blurSteps)
				s.shadowSys.SetBlurRadius(blurSteps[s.blurIndex])
			}

			sunLeft = inp.IsPressed(ActionSunLeft)
			sunRight = inp.IsPressed(ActionSunRight)

			if inp.IsJustPressed(ActionJump) && s.jumpHeight == 0 && s.jumpVel == 0 {
				s.jumpVel = jumpImpulse
			}
			if s.jumpHeight > 0 || s.jumpVel > 0 {
				s.jumpHeight += s.jumpVel * dt
				s.jumpVel -= gravity * dt
				if s.jumpHeight <= 0 {
					s.jumpHeight = 0
					s.jumpVel = 0
				}
			}

			var vel katsu2d.Vector
			if inp.IsPressed(ActionMoveUp) {
				vel.Y -= 1
			}
			if inp.IsPressed(ActionMoveDown) {
				vel.Y += 1
			}
			if inp.IsPressed(ActionMoveLeft) {
				vel.X -= 1
			}
			if inp.IsPressed(ActionMoveRight) {
				vel.X += 1
			}

			if !vel.IsZero() {
				delta := vel.Normalize().ScaleF(moveSpeed * dt)
				transforms[i].Position.X = katsu2d.Clamp(
					transforms[i].Position.X+delta.X,
					24,
					WindowWidth-24-PlayerWidth,
				)
				transforms[i].Position.Y = katsu2d.Clamp(
					transforms[i].Position.Y+delta.Y,
					108,
					WindowHeight-24-PlayerHeight,
				)
			}

			// Lift sprite via Origin.Y while keeping ground shadow anchored via Offset.Y.
			transforms[i].Origin.Y = s.jumpHeight
			shadows[i].Elevation = s.jumpHeight
			baseOffsetY := 0.0
			if shadows[i].Type == katsu2d.ShadowTypeDrop {
				baseOffsetY = 10.0
			}
			shadows[i].Offset.Y = baseOffsetY + s.jumpHeight
		}
	})

	if switchMode >= 0 {
		s.setMode(switchMode)
	}

	var angle, length float64
	s.lightFilter.EachChunk(func(lights []katsu2d.ShadowLightComponent) {
		for i := range lights {
			l := &lights[i]
			if s.autoSweep {
				s.sunPhase += dt * 0.75
				l.Angle = math.Sin(s.sunPhase) * 1.35
				l.Length = -0.45 - 0.50*math.Abs(math.Cos(s.sunPhase))
			} else {
				if sunLeft {
					l.Angle = katsu2d.Clamp(l.Angle-1.4*dt, -2.2, 2.2)
				}
				if sunRight {
					l.Angle = katsu2d.Clamp(l.Angle+1.4*dt, -2.2, 2.2)
				}
			}
			angle = l.Angle
			length = l.Length
		}
	})

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			txt.Caption = fmt.Sprintf(
				"SHADOW SYSTEM  |  FPS: %.0f  |  Mode [1-4]: %s\n"+
					"Sun [Q/E]: %.2f  |  Length: %.2f  |  Auto Sweep [T]: %v\n"+
					"Composited [M]: %v  |  Kage Soft Blur [B]: %.0f px\n"+
					"Move: WASD / Arrows  |  [Space] Jump (Elevation: %.0f px)",
				ebiten.ActualFPS(),
				modeNames[s.mode],
				angle,
				length,
				s.autoSweep,
				s.shadowSys.IsComposited(),
				s.shadowSys.BlurRadius(),
				s.jumpHeight,
			)
		}
	}
}

func (s *ShadowDemoSystem) setMode(mode ShadowDemoMode) {
	s.mode = mode
	s.casterFilter.EachChunk(func(sprites []katsu2d.SpriteComponent, shadows []katsu2d.ShadowComponent, tags []katsu2d.TagComponent) {
		for i := range tags {
			sp := &sprites[i]
			tag := tags[i].Tag
			switch mode {
			case ModeProjected:
				sh := katsu2d.NewProjectedShadow(0.6, -0.7)
				sh.UseGlobalLight = true
				shadows[i] = sh
			case ModeDrop:
				sh := katsu2d.NewDropShadow(katsu2d.V(10, 10))
				sh.UseGlobalLight = true
				shadows[i] = sh
			case ModeContact:
				rx := float64(sp.Width) * 0.48
				ry := float64(sp.Width) * 0.22
				sh := katsu2d.NewContactShadow(rx, ry)
				sh.UseGlobalLight = true
				shadows[i] = sh
			case ModeMixed:
				switch tag {
				case TagReflector:
					shadows[i] = katsu2d.NewReflectionShadow(0.85)
				case TagCrate:
					sh := katsu2d.NewDropShadow(katsu2d.V(10, 10))
					sh.UseGlobalLight = true
					shadows[i] = sh
				case TagPlayer:
					sh := katsu2d.NewContactShadow(float64(sp.Width)*0.5, float64(sp.Width)*0.22)
					sh.UseGlobalLight = true
					shadows[i] = sh
				default:
					sh := katsu2d.NewProjectedShadow(0.6, -0.7)
					sh.UseGlobalLight = true
					shadows[i] = sh
				}
			}
		}
	})
}

// Game holds the engine instance for the shadow system demo.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the sunlit courtyard background, shadow scene, and built-in HUD overlay.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Shadow System Demo"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 38, G: 58, B: 38, A: 255}),
	)

	// Background courtyard ground rendered via built-in SpriteSystem on Engine background layer.
	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()
	groundTex := tm.Add(makeCourtyardImage(WindowWidth, WindowHeight))
	gt := katsu2d.NewTransformComponent()
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](globalWorld).NewEntityWith(
		gt,
		katsu2d.NewSpriteComponent(groundTex, WindowWidth, WindowHeight),
	)
	g.engine.AddBackgroundSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		),
	)

	// Screen-space HUD rendered via built-in ShapeRenderSystem + TextSystem on Engine overlay layer.
	hudTextEnt := buildHUD(globalWorld, 560, 82)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	shadowSys := katsu2d.NewShadowRenderSystem(
		katsu2d.WithShadowComposited(true),
		katsu2d.WithShadowGlobalOpacity(0.42),
	)
	demoSys := NewShadowDemoSystem(shadowSys, globalWorld, hudTextEnt)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(demoSys)
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(shadowSys),
			katsu2d.AddSystem(katsu2d.NewOrderedSpriteSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		// Global directional sun light.
		teishoku.NewBuilder[katsu2d.ShadowLightComponent](world).NewEntityWith(
			katsu2d.NewShadowLightComponent(0.6, -0.7, 0.45),
		)

		pillarTex := tm.Add(makePillarSprite(32, 72))
		treeTex := tm.Add(makeTreeSprite(44, 68))
		crateTex := tm.Add(makeCrateSprite(30, 32))
		lanternTex := tm.Add(makeLanternSprite(28, 60))
		playerTex := tm.Add(makeAdventurerSprite(PlayerWidth, PlayerHeight))

		propBuilder := teishoku.NewBuilder5[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.OrderableComponent,
			katsu2d.ShadowComponent,
			katsu2d.TagComponent,
		](world)

		spawnProp := func(texID, w, h int, x, y float64, tag string) {
			t := katsu2d.NewTransformComponent()
			t.Position = katsu2d.Point{X: x, Y: y}
			sp := katsu2d.NewSpriteComponent(texID, w, h)
			ord := katsu2d.NewYOrderableComponent(float64(h))
			sh := katsu2d.NewProjectedShadow(0.6, -0.7)
			sh.UseGlobalLight = true
			propBuilder.NewEntityWith(t, sp, ord, sh, katsu2d.NewTagComponent(tag))
		}

		// Courtyard sandstone pillars.
		for _, pos := range []katsu2d.Point{
			{X: 120, Y: 140},
			{X: 240, Y: 140},
			{X: 120, Y: 290},
			{X: 240, Y: 290},
			{X: 120, Y: 440},
			{X: 240, Y: 440},
		} {
			spawnProp(pillarTex, 32, 72, pos.X, pos.Y, TagPillar)
		}

		// Courtyard trees.
		for _, pos := range []katsu2d.Point{
			{X: 340, Y: 135},
			{X: 520, Y: 130},
			{X: 680, Y: 145},
			{X: 330, Y: 435},
			{X: 690, Y: 465},
		} {
			spawnProp(treeTex, 44, 68, pos.X, pos.Y, TagTree)
		}

		// Wooden crates.
		for _, pos := range []katsu2d.Point{
			{X: 175, Y: 230},
			{X: 208, Y: 242},
			{X: 345, Y: 270},
			{X: 430, Y: 485},
		} {
			spawnProp(crateTex, 30, 32, pos.X, pos.Y, TagCrate)
		}

		// Lantern pillars along the north rim of the water basin for Mode 4 reflections.
		for _, pos := range []katsu2d.Point{
			{X: 455, Y: 278},
			{X: 565, Y: 278},
			{X: 675, Y: 278},
		} {
			spawnProp(lanternTex, 28, 60, pos.X, pos.Y, TagReflector)
		}

		// Movable adventurer with jump elevation shadow demo.
		playerT := katsu2d.NewTransformComponent()
		playerT.Position = katsu2d.Point{X: 380, Y: 360}
		playerSp := katsu2d.NewSpriteComponent(playerTex, PlayerWidth, PlayerHeight)
		playerOrd := katsu2d.NewYOrderableComponent(float64(PlayerHeight))
		playerSh := katsu2d.NewProjectedShadow(0.6, -0.7)
		playerSh.UseGlobalLight = true

		teishoku.NewBuilder6[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.OrderableComponent,
			katsu2d.ShadowComponent,
			katsu2d.TagComponent,
			katsu2d.InputComponent,
		](world).NewEntityWith(
			playerT,
			playerSp,
			playerOrd,
			playerSh,
			katsu2d.NewTagComponent(TagPlayer),
			katsu2d.NewInputComponent(demoBindings),
		)
	}

	g.engine.AddScene("shadow", scene)
	g.engine.SwitchScene("shadow")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 16, B: 24, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 130, G: 118, B: 88, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 238, G: 236, B: 228, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeCourtyardImage(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	img.Fill(color.RGBA{R: 92, G: 136, B: 74, A: 255})

	const padX = 56
	const padTop = 108
	const padBottom = 32
	const tileSize = 48

	pavedW := w - padX*2
	pavedH := h - padTop - padBottom
	paved := ebiten.NewImage(pavedW, pavedH)
	paved.Fill(color.RGBA{R: 184, G: 164, B: 126, A: 255})

	var tileOpts ebiten.DrawImageOptions
	tileLight := ebiten.NewImage(tileSize-2, tileSize-2)
	tileLight.Fill(color.RGBA{R: 222, G: 204, B: 164, A: 255})
	tileWarm := ebiten.NewImage(tileSize-2, tileSize-2)
	tileWarm.Fill(color.RGBA{R: 212, G: 192, B: 152, A: 255})

	for y := 0; y < pavedH; y += tileSize {
		for x := 0; x < pavedW; x += tileSize {
			tileOpts.GeoM.Reset()
			tileOpts.GeoM.Translate(float64(x+1), float64(y+1))
			if ((x/tileSize)+(y/tileSize))%2 == 0 {
				paved.DrawImage(tileLight, &tileOpts)
			} else {
				paved.DrawImage(tileWarm, &tileOpts)
			}
		}
	}
	tileLight.Deallocate()
	tileWarm.Deallocate()

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(padX, padTop)
	img.DrawImage(paved, &op)
	paved.Deallocate()

	const poolX = 425
	const poolY = 335
	const poolW = 295
	const poolH = 105

	rim := ebiten.NewImage(poolW+12, poolH+12)
	rim.Fill(color.RGBA{R: 146, G: 142, B: 132, A: 255})
	op.GeoM.Reset()
	op.GeoM.Translate(poolX-6, poolY-6)
	img.DrawImage(rim, &op)
	rim.Deallocate()

	water := ebiten.NewImage(poolW, poolH)
	water.Fill(color.RGBA{R: 62, G: 130, B: 174, A: 255})
	highlight := ebiten.NewImage(poolW-16, 10)
	highlight.Fill(color.RGBA{R: 96, G: 166, B: 208, A: 140})
	op.GeoM.Reset()
	op.GeoM.Translate(8, 12)
	water.DrawImage(highlight, &op)
	highlight.Deallocate()

	op.GeoM.Reset()
	op.GeoM.Translate(poolX, poolY)
	img.DrawImage(water, &op)
	water.Deallocate()

	return img
}

func makePillarSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 4, 8, w-8, h-14, color.RGBA{R: 214, G: 208, B: 194, A: 255})
	drawRect(img, 8, 10, 6, h-18, color.RGBA{R: 234, G: 229, B: 218, A: 255})
	drawRect(img, w-10, 10, 4, h-18, color.RGBA{R: 174, G: 166, B: 152, A: 255})
	drawRect(img, 0, 0, w, 10, color.RGBA{R: 236, G: 230, B: 218, A: 255})
	drawRect(img, 1, h-8, w-2, 8, color.RGBA{R: 168, G: 160, B: 146, A: 255})
	return img
}

func makeTreeSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, w/2-4, h-24, 8, 24, color.RGBA{R: 118, G: 76, B: 44, A: 255})
	drawCircle(img, float64(w)/2, 22, 19, color.RGBA{R: 46, G: 118, B: 56, A: 255})
	drawCircle(img, float64(w)/2-7, 26, 13, color.RGBA{R: 58, G: 142, B: 68, A: 255})
	drawCircle(img, float64(w)/2+7, 25, 13, color.RGBA{R: 42, G: 108, B: 52, A: 255})
	drawCircle(img, float64(w)/2-2, 15, 13, color.RGBA{R: 84, G: 172, B: 88, A: 255})
	return img
}

func makeCrateSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 0, 0, w, h, color.RGBA{R: 110, G: 72, B: 38, A: 255})
	drawRect(img, 3, 3, w-6, h-6, color.RGBA{R: 174, G: 122, B: 68, A: 255})
	drawRect(img, 3, h/2-1, w-6, 3, color.RGBA{R: 126, G: 82, B: 44, A: 255})
	drawRect(img, w/2-1, 3, 3, h-6, color.RGBA{R: 126, G: 82, B: 44, A: 255})
	return img
}

func makeLanternSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 6, h-8, w-12, 8, color.RGBA{R: 120, G: 124, B: 132, A: 255})
	drawRect(img, w/2-2, 18, 4, h-24, color.RGBA{R: 58, G: 64, B: 74, A: 255})
	drawRect(img, 4, 2, w-8, 4, color.RGBA{R: 50, G: 56, B: 66, A: 255})
	drawRect(img, 6, 6, w-12, 12, color.RGBA{R: 255, G: 196, B: 68, A: 255})
	drawRect(img, 9, 8, w-18, 8, color.RGBA{R: 255, G: 242, B: 170, A: 255})
	drawRect(img, 5, 18, w-10, 3, color.RGBA{R: 50, G: 56, B: 66, A: 255})
	return img
}

func makeAdventurerSprite(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 6, h-6, 6, 6, color.RGBA{R: 78, G: 50, B: 32, A: 255})
	drawRect(img, w-12, h-6, 6, 6, color.RGBA{R: 78, G: 50, B: 32, A: 255})
	drawRect(img, 5, 14, w-10, 16, color.RGBA{R: 48, G: 132, B: 214, A: 255})
	drawRect(img, 5, 22, w-10, 3, color.RGBA{R: 218, G: 168, B: 64, A: 255})
	drawRect(img, 6, 3, w-12, 12, color.RGBA{R: 244, G: 204, B: 168, A: 255})
	drawRect(img, 5, 1, w-10, 5, color.RGBA{R: 218, G: 76, B: 64, A: 255})
	drawRect(img, 9, 9, 2, 3, color.RGBA{R: 28, G: 32, B: 42, A: 255})
	drawRect(img, w-11, 9, 2, 3, color.RGBA{R: 28, G: 32, B: 42, A: 255})
	return img
}

func drawRect(dst *ebiten.Image, x, y, w, h int, col color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	sub := ebiten.NewImage(w, h)
	sub.Fill(col)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(sub, &op)
	sub.Deallocate()
}

func drawCircle(dst *ebiten.Image, cx, cy, r float64, col color.RGBA) {
	b := dst.Bounds()
	r2 := r * r
	for y := b.Min.Y; y < b.Max.Y; y++ {
		dy := float64(y) + 0.5 - cy
		for x := b.Min.X; x < b.Max.X; x++ {
			dx := float64(x) + 0.5 - cx
			if dx*dx+dy*dy <= r2 {
				dst.Set(x, y, col)
			}
		}
	}
}

func main() {
	game := NewGame()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
