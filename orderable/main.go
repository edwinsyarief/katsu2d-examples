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
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Y-Ordered Autumn Grove"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 36, G: 44, B: 30, A: 255}),
	)

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Autumn woodland clearing ground on Engine background layer.
	bgTex := tm.Add(makeClearingBackdrop(WindowWidth, WindowHeight))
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

		amberTreeTex := tm.Add(makeAutumnTree(52, 80, color.RGBA{R: 214, G: 118, B: 46, A: 255}, color.RGBA{R: 244, G: 162, B: 64, A: 255}))
		crimsonTreeTex := tm.Add(makeAutumnTree(52, 80, color.RGBA{R: 178, G: 58, B: 52, A: 255}, color.RGBA{R: 222, G: 88, B: 68, A: 255}))
		pineTreeTex := tm.Add(makeAutumnTree(48, 76, color.RGBA{R: 48, G: 110, B: 64, A: 255}, color.RGBA{R: 74, G: 148, B: 84, A: 255}))
		shrineTex := tm.Add(makeStoneShrine(32, 54))
		fenceTex := tm.Add(makeFencePost(24, 34))
		playerTex := tm.Add(makeTorchAdventurer(PlayerWidth, PlayerHeight))
		emberTex := tm.Add(makeSoftEmber(8))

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

func makeClearingBackdrop(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	img.Fill(color.RGBA{R: 72, G: 96, B: 58, A: 255})

	const tile = 48
	for y := 0; y < h; y += tile {
		for x := 0; x < w; x += tile {
			col := color.RGBA{R: 78, G: 104, B: 62, A: 255}
			if ((x/tile)+(y/tile))%2 == 1 {
				col = color.RGBA{R: 70, G: 95, B: 56, A: 255}
			}
			drawRect(img, x, y, tile, tile, col)
		}
	}

	// Winding woodland stone footpath.
	drawRect(img, 366, 84, 68, h-108, color.RGBA{R: 144, G: 128, B: 98, A: 255})
	drawRect(img, 80, 294, w-160, 56, color.RGBA{R: 144, G: 128, B: 98, A: 255})
	drawCircle(img, 400, 322, 68, color.RGBA{R: 158, G: 142, B: 112, A: 255})

	// Scattered fallen autumn leaves.
	leaves := [][2]int{
		{130, 240}, {260, 260}, {510, 245}, {620, 265},
		{180, 410}, {320, 430}, {490, 420}, {675, 435},
	}
	for i, lf := range leaves {
		col := color.RGBA{R: 214, G: 118, B: 44, A: 255}
		if i%2 == 1 {
			col = color.RGBA{R: 192, G: 66, B: 52, A: 255}
		}
		drawRect(img, lf[0], lf[1], 6, 4, col)
		drawRect(img, lf[0]+14, lf[1]+8, 5, 4, color.RGBA{R: 236, G: 174, B: 64, A: 255})
	}
	return img
}

func makeAutumnTree(w, h int, dark, bright color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, w/2-5, h-28, 10, 28, color.RGBA{R: 108, G: 68, B: 40, A: 255})
	drawRect(img, w/2-2, h-28, 4, 28, color.RGBA{R: 132, G: 84, B: 50, A: 255})
	drawCircle(img, float64(w)*0.5, 28, 22, dark)
	drawCircle(img, float64(w)*0.33, 33, 15, dark)
	drawCircle(img, float64(w)*0.67, 32, 15, dark)
	drawCircle(img, float64(w)*0.46, 20, 15, bright)
	return img
}

func makeStoneShrine(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 2, h-10, w-4, 10, color.RGBA{R: 132, G: 134, B: 138, A: 255})
	drawRect(img, 7, 16, w-14, h-26, color.RGBA{R: 168, G: 170, B: 174, A: 255})
	drawRect(img, 10, 22, w-20, 10, color.RGBA{R: 255, G: 196, B: 82, A: 255})
	drawRect(img, 0, 8, w, 8, color.RGBA{R: 118, G: 122, B: 128, A: 255})
	drawRect(img, 5, 2, w-10, 6, color.RGBA{R: 146, G: 150, B: 156, A: 255})
	return img
}

func makeFencePost(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawRect(img, 0, 12, w, 5, color.RGBA{R: 134, G: 92, B: 54, A: 255})
	drawRect(img, 0, 22, w, 5, color.RGBA{R: 120, G: 80, B: 46, A: 255})
	drawRect(img, w/2-4, 4, 8, h-4, color.RGBA{R: 152, G: 106, B: 62, A: 255})
	drawRect(img, w/2-4, 4, 8, 4, color.RGBA{R: 178, G: 130, B: 82, A: 255})
	return img
}

func makeTorchAdventurer(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	// Boots
	drawRect(img, 6, h-6, 6, 6, color.RGBA{R: 72, G: 46, B: 30, A: 255})
	drawRect(img, w-12, h-6, 6, 6, color.RGBA{R: 72, G: 46, B: 30, A: 255})
	// Cloak & tunic
	drawRect(img, 5, 14, w-10, 16, color.RGBA{R: 54, G: 126, B: 192, A: 255})
	drawRect(img, 5, 22, w-10, 3, color.RGBA{R: 228, G: 176, B: 72, A: 255})
	// Head & warm scarf
	drawRect(img, 6, 3, w-12, 12, color.RGBA{R: 244, G: 204, B: 168, A: 255})
	drawRect(img, 5, 1, w-10, 5, color.RGBA{R: 168, G: 68, B: 48, A: 255})
	drawRect(img, 9, 9, 2, 3, color.RGBA{R: 28, G: 32, B: 42, A: 255})
	drawRect(img, w-11, 9, 2, 3, color.RGBA{R: 28, G: 32, B: 42, A: 255})
	// Torch stick on left hand (aligned near emitter origin)
	drawRect(img, 1, 6, 3, 14, color.RGBA{R: 122, G: 78, B: 42, A: 255})
	drawRect(img, 0, 3, 5, 5, color.RGBA{R: 255, G: 206, B: 84, A: 255})
	return img
}

func makeSoftEmber(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	c := float64(size) * 0.5
	drawCircle(img, c, c, c, color.RGBA{R: 255, G: 255, B: 255, A: 255})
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
