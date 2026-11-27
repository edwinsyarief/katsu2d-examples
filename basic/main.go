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
	PlayerSize   = 32
	OrbSize      = 18

	ArenaMinX = 48.0
	ArenaMinY = 104.0
	ArenaMaxX = float64(WindowWidth) - 48.0
	ArenaMaxY = float64(WindowHeight) - 44.0

	TagPlayer = "player"
	TagOrb    = "orb"
)

const (
	ActionMoveUp    katsu2d.Action = "move_up"
	ActionMoveDown  katsu2d.Action = "move_down"
	ActionMoveLeft  katsu2d.Action = "move_left"
	ActionMoveRight katsu2d.Action = "move_right"
	ActionRespawn   katsu2d.Action = "respawn_orbs"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionMoveUp:    {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionMoveDown:  {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionMoveLeft:  {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionMoveRight: {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionRespawn:   {katsu2d.NewKeyConfig(ebiten.KeyR)},
}

// ArenaDemoSystem handles player movement, orb collection, gentle orb floating, and HUD text updates.
type ArenaDemoSystem struct {
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	playerFilter *teishoku.Filter3[katsu2d.TransformComponent, katsu2d.TagComponent, katsu2d.InputComponent]
	orbFilter    *teishoku.Filter2[katsu2d.TransformComponent, katsu2d.TagComponent]
	orbBuilder   *teishoku.Builder4[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.ShadowComponent, katsu2d.TagComponent]
	toRemove     []teishoku.Entity

	orbTexID    int
	score       int
	elapsed     float64
	rng         *katsu2d.Rand
	initialized bool
}

// NewArenaDemoSystem creates an ArenaDemoSystem linked to the overlay HUD text entity.
func NewArenaDemoSystem(orbTexID int, hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *ArenaDemoSystem {
	return &ArenaDemoSystem{
		hudWorld:   hudWorld,
		hudTextEnt: hudTextEnt,
		orbTexID:   orbTexID,
		rng:        katsu2d.RandomWithSeed(42, 99),
	}
}

// Initialize caches ECS filters, builders, and HUD text accessors.
func (s *ArenaDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.playerFilter = teishoku.NewFilter3[katsu2d.TransformComponent, katsu2d.TagComponent, katsu2d.InputComponent](w)
	s.orbFilter = teishoku.NewFilter2[katsu2d.TransformComponent, katsu2d.TagComponent](w)
	s.orbBuilder = teishoku.NewBuilder4[
		katsu2d.TransformComponent,
		katsu2d.SpriteComponent,
		katsu2d.ShadowComponent,
		katsu2d.TagComponent,
	](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.spawnOrbs(8)
	s.initialized = true
}

func (s *ArenaDemoSystem) spawnOrbs(count int) {
	for range count {
		t := katsu2d.NewTransformComponent()
		t.Position = katsu2d.Point{
			X: s.rng.FloatRange(ArenaMinX+32, ArenaMaxX-32-OrbSize),
			Y: s.rng.FloatRange(ArenaMinY+32, ArenaMaxY-32-OrbSize),
		}
		t.Z = 2
		sh := katsu2d.NewContactShadow(9, 4)
		sh.Opacity = 0.35
		s.orbBuilder.NewEntityWith(
			t,
			katsu2d.NewSpriteComponent(s.orbTexID, OrbSize, OrbSize),
			sh,
			katsu2d.NewTagComponent(TagOrb),
		)
	}
}

// Update advances player movement, checks orb pickups, animates orb bobbing, and refreshes HUD text.
func (s *ArenaDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	s.elapsed += dt

	const speed = 240.0
	var playerPos katsu2d.Point
	var respawn bool

	s.playerFilter.EachChunk(func(transforms []katsu2d.TransformComponent, tags []katsu2d.TagComponent, inputs []katsu2d.InputComponent) {
		for i := range tags {
			if tags[i].Tag != TagPlayer {
				continue
			}

			inp := &inputs[i]
			if inp.IsJustPressed(ActionRespawn) {
				respawn = true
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
				transforms[i].Position.X = katsu2d.Clamp(transforms[i].Position.X+delta.X, ArenaMinX+6, ArenaMaxX-6-PlayerSize)
				transforms[i].Position.Y = katsu2d.Clamp(transforms[i].Position.Y+delta.Y, ArenaMinY+6, ArenaMaxY-6-PlayerSize)
				transforms[i].Rotation = vel.X * 0.12
			} else {
				transforms[i].Rotation *= 0.85
			}
			playerPos = transforms[i].Position
		}
	})

	// Bob orbs gently and collect any overlapping the player.
	s.toRemove = s.toRemove[:0]
	px := playerPos.X + PlayerSize*0.5
	py := playerPos.Y + PlayerSize*0.5
	remaining := 0

	q := s.orbFilter.Query()
	for q.Next() {
		tr, tag := q.Get()
		if tag.Tag != TagOrb {
			continue
		}
		tr.Origin.Y = math.Sin(s.elapsed*4.0+tr.Position.X*0.05) * 3.5
		ox := tr.Position.X + OrbSize*0.5
		oy := tr.Position.Y + OrbSize*0.5
		dx := px - ox
		dy := py - oy
		if dx*dx+dy*dy <= 26*26 {
			s.toRemove = append(s.toRemove, q.Entity())
			s.score++
		} else {
			remaining++
		}
	}
	if len(s.toRemove) > 0 {
		w.RemoveEntities(s.toRemove)
	}
	if respawn || remaining == 0 {
		s.spawnOrbs(8)
		remaining += 8
	}

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			txt.Caption = fmt.Sprintf(
				"BASIC MOVEMENT & ECS  |  FPS: %.0f  |  Orbs Collected: %d  |  Remaining: %d\n"+
					"Position: (%.0f, %.0f)  |  Move: WASD / Arrows  |  [R] Spawn More Orbs",
				ebiten.ActualFPS(),
				s.score,
				remaining,
				playerPos.X,
				playerPos.Y,
			)
		}
	}
}

// Game holds the engine instance for the basic movement & ECS showcase.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the studio arena background, player, collectible orbs, and built-in HUD.
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Studio arena backdrop rendered on Engine background layer via SpriteSystem.
	bgTex := tm.LoadFromAssetPacker("backdrops/arena_bg.png")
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

	// Screen-space HUD rendered via ShapeRenderSystem + TextSystem on Engine overlay layer.
	hudTextEnt := buildHUD(globalWorld, 580, 52)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	playerTex := tm.LoadFromAssetPacker("sprites/basic_bot.png")
	orbTex := tm.LoadFromAssetPacker("sprites/basic_orb.png")

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewArenaDemoSystem(orbTex, globalWorld, hudTextEnt))
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewShadowRenderSystem(katsu2d.WithShadowGlobalOpacity(0.42))),
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		pt := katsu2d.NewTransformComponent()
		pt.Position = katsu2d.Point{X: WindowWidth/2 - PlayerSize/2, Y: WindowHeight/2 - PlayerSize/2}
		pt.Z = 3

		sh := katsu2d.NewContactShadow(15, 7)
		sh.Opacity = 0.45

		teishoku.NewBuilder5[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.ShadowComponent,
			katsu2d.TagComponent,
			katsu2d.InputComponent,
		](world).NewEntityWith(
			pt,
			katsu2d.NewSpriteComponent(playerTex, PlayerSize, PlayerSize),
			sh,
			katsu2d.NewTagComponent(TagPlayer),
			katsu2d.NewInputComponent(demoBindings),
		)
	}

	g.engine.AddScene("basic", scene)
	g.engine.SwitchScene("basic")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 16, B: 26, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 70, G: 146, B: 204, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 230, G: 240, B: 250, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Basic Movement & ECS"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 16, G: 20, B: 30, A: 255}),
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
