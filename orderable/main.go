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
	PlayerWidth  = 28
	PlayerHeight = 36

	TagPlayer = "player"
)

const (
	ActionMoveUp      katsu2d.Action = "move_up"
	ActionMoveDown    katsu2d.Action = "move_down"
	ActionMoveLeft    katsu2d.Action = "move_left"
	ActionMoveRight   katsu2d.Action = "move_right"
	ActionToggleTorch katsu2d.Action = "toggle_torch"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionMoveUp:      {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionMoveDown:    {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionMoveLeft:    {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionMoveRight:   {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionToggleTorch: {katsu2d.NewKeyConfig(ebiten.KeySpace)},
}

// GroveDemoSystem moves the torch-bearing player, toggles the FirePreset emitter via InputComponent,
// and refreshes the built-in TextComponent HUD with live Y-order diagnostics.
type GroveDemoSystem struct {
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	playerFilter *teishoku.Filter4[
		katsu2d.TransformComponent,
		katsu2d.TagComponent,
		katsu2d.InputComponent,
		katsu2d.ParticleEmitterComponent,
	]
	orderFilter *teishoku.Filter[katsu2d.OrderableComponent]
	torchLit    bool
	initialized bool
}

// NewGroveDemoSystem creates a GroveDemoSystem bound to the overlay HUD text entity.
func NewGroveDemoSystem(hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *GroveDemoSystem {
	return &GroveDemoSystem{
		hudWorld:   hudWorld,
		hudTextEnt: hudTextEnt,
		torchLit:   true,
	}
}

// Initialize caches ECS filters and HUD text accessor.
func (s *GroveDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.playerFilter = teishoku.NewFilter4[
		katsu2d.TransformComponent,
		katsu2d.TagComponent,
		katsu2d.InputComponent,
		katsu2d.ParticleEmitterComponent,
	](w)
	s.orderFilter = teishoku.NewFilter[katsu2d.OrderableComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update advances player movement, torch toggle, and HUD text.
func (s *GroveDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	const speed = 190.0
	var footY float64

	s.playerFilter.EachChunk(func(
		transforms []katsu2d.TransformComponent,
		tags []katsu2d.TagComponent,
		inputs []katsu2d.InputComponent,
		emitters []katsu2d.ParticleEmitterComponent,
	) {
		for i := range tags {
			if tags[i].Tag != TagPlayer {
				continue
			}

			inp := &inputs[i]
			if inp.IsJustPressed(ActionToggleTorch) {
				s.torchLit = !s.torchLit
				emitters[i].Active = s.torchLit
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
				delta := vel.Normalize().ScaleF(speed * dt)
				transforms[i].Position.X = katsu2d.Clamp(transforms[i].Position.X+delta.X, 28, WindowWidth-28-PlayerWidth)
				transforms[i].Position.Y = katsu2d.Clamp(transforms[i].Position.Y+delta.Y, 96, WindowHeight-28-PlayerHeight)
			}
			footY = transforms[i].Position.Y + PlayerHeight
		}
	})

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			torchState := "LIT"
			if !s.torchLit {
				torchState = "EXTINGUISHED"
			}
			txt.Caption = fmt.Sprintf(
				"Y-ORDERED SPRITES  |  FPS: %.0f  |  Sorted Entities: %d  |  Player Foot Y: %.0f\n"+
					"Walk behind & in front of trees: WASD / Arrows  |  [Space] Torch: %s",
				ebiten.ActualFPS(),
				s.orderFilter.Count(),
				footY,
				torchState,
			)
		}
	}
}

// Game holds the engine instance for the autumn torchlit grove Y-ordering showcase.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the autumn clearing backdrop, Y-sorted trees/shrines/player, torch particles, and HUD.
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Autumn woodland clearing ground and bundled sprites loaded from the shared asset vault.
	bgTex := tm.LoadFromAssetPacker("backdrops/clearing_bg.png")
	amberTreeTex := tm.LoadFromAssetPacker("sprites/tree_autumn_amber.png")
	crimsonTreeTex := tm.LoadFromAssetPacker("sprites/tree_autumn_crimson.png")
	pineTreeTex := tm.LoadFromAssetPacker("sprites/tree_autumn_pine.png")
	shrineTex := tm.LoadFromAssetPacker("sprites/stone_shrine.png")
	fenceTex := tm.LoadFromAssetPacker("sprites/fence_post.png")
	playerTex := tm.LoadFromAssetPacker("sprites/torch_adventurer.png")
	emberTex := tm.LoadFromAssetPacker("textures/particle_ember.png")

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

	// Screen-space HUD on Engine overlay layer.
	hudTextEnt := buildHUD(globalWorld, 610, 52)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewGroveDemoSystem(globalWorld, hudTextEnt))
	scene.AddSystem(katsu2d.NewParticleEmitterSystem())
	scene.AddSystem(katsu2d.NewParticleUpdateSystem())
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewShadowRenderSystem(katsu2d.WithShadowComposited(true), katsu2d.WithShadowGlobalOpacity(0.36))),
			katsu2d.AddSystem(katsu2d.NewOrderedSpriteSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		// Warm autumn afternoon sun for projected shadows.
		teishoku.NewBuilder[katsu2d.ShadowLightComponent](world).NewEntityWith(
			katsu2d.NewShadowLightComponent(0.55, -0.55, 0.36),
		)

		propBuilder := teishoku.NewBuilder4[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.OrderableComponent,
			katsu2d.ShadowComponent,
		](world)

		spawnProp := func(tex, w, h int, x, y float64) {
			t := katsu2d.NewTransformComponent()
			t.Position = katsu2d.Point{X: x, Y: y}
			sh := katsu2d.NewProjectedShadow(0.55, -0.55)
			sh.UseGlobalLight = true
			propBuilder.NewEntityWith(
				t,
				katsu2d.NewSpriteComponent(tex, w, h),
				katsu2d.NewYOrderableComponent(float64(h)),
				sh,
			)
		}

		// Two staggered autumn tree avenues so walking up/down immediately tests Y-sorting.
		row1 := []struct {
			x   float64
			tex int
			w   int
			h   int
		}{
			{75, amberTreeTex, 52, 80},
			{185, pineTreeTex, 48, 76},
			{295, crimsonTreeTex, 52, 80},
			{455, amberTreeTex, 52, 80},
			{570, crimsonTreeTex, 52, 80},
			{680, pineTreeTex, 48, 76},
		}
		for _, item := range row1 {
			spawnProp(item.tex, item.w, item.h, item.x, 150)
		}

		row2 := []struct {
			x   float64
			tex int
			w   int
			h   int
		}{
			{95, crimsonTreeTex, 52, 80},
			{220, amberTreeTex, 52, 80},
			{520, pineTreeTex, 48, 76},
			{645, amberTreeTex, 52, 80},
		}
		for _, item := range row2 {
			spawnProp(item.tex, item.w, item.h, item.x, 325)
		}

		// Bottom row foreground trees.
		spawnProp(pineTreeTex, 48, 76, 150, 455)
		spawnProp(crimsonTreeTex, 52, 80, 350, 465)
		spawnProp(amberTreeTex, 52, 80, 585, 455)

		// Stone shrines & wooden fence posts along the clearing.
		spawnProp(shrineTex, 32, 54, 384, 215)
		spawnProp(shrineTex, 32, 54, 384, 365)
		for _, fx := range []float64{290, 322, 454, 486} {
			spawnProp(fenceTex, 24, 34, fx, 290)
		}

		// Torch-bearing player entity with live FirePreset embers + Y-ordering.
		pt := katsu2d.NewTransformComponent()
		pt.Position = katsu2d.Point{X: 386, Y: 295}

		pSh := katsu2d.NewContactShadow(13, 6)
		pSh.Opacity = 0.42

		fireEmitter := katsu2d.FirePreset(emberTex)
		fireEmitter.MinScale = 0.45
		fireEmitter.MaxScale = 1.05
		fireEmitter.EmitRate = 38
		fireEmitter.ParticleSpawnOffset = katsu2d.V(3, 3)
		fireEmitter.Gravity = katsu2d.V(0, -85)
		fireEmitter.MaxParticles = 140

		teishoku.NewBuilder7[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.TagComponent,
			katsu2d.InputComponent,
			katsu2d.OrderableComponent,
			katsu2d.ShadowComponent,
			katsu2d.ParticleEmitterComponent,
		](world).NewEntityWith(
			pt,
			katsu2d.NewSpriteComponent(playerTex, PlayerWidth, PlayerHeight),
			katsu2d.NewTagComponent(TagPlayer),
			katsu2d.NewInputComponent(demoBindings),
			katsu2d.NewYOrderableComponent(PlayerHeight),
			pSh,
			*fireEmitter,
		)
	}

	g.engine.AddScene("orderable", scene)
	g.engine.SwitchScene("orderable")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 18, G: 16, B: 14, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 196, G: 132, B: 68, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 244, G: 236, B: 224, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Y-Ordered Autumn Grove"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 36, G: 44, B: 30, A: 255}),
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
