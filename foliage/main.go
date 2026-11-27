package main

import (
	"fmt"
	"image/color"
	_ "image/png"
	"log"

	"github.com/edwinsyarief/katsu2d"
	"github.com/edwinsyarief/teishoku"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	WindowWidth    = 800
	WindowHeight   = 600
	ForceRadius    = 95.0
	FoliageShading = 0.24
)

const (
	ActionForceDown     katsu2d.Action = "force_down"
	ActionForceUp       katsu2d.Action = "force_up"
	ActionSpeedDown     katsu2d.Action = "speed_down"
	ActionSpeedUp       katsu2d.Action = "speed_up"
	ActionRippleUp      katsu2d.Action = "ripple_up"
	ActionRippleDown    katsu2d.Action = "ripple_down"
	ActionReset         katsu2d.Action = "reset_wind"
	ActionWindGust      katsu2d.Action = "wind_gust"
	ActionToggleShading katsu2d.Action = "toggle_shading"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionForceDown:     {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionForceUp:       {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionSpeedDown:     {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionSpeedUp:       {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionRippleUp:      {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionRippleDown:    {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionReset:         {katsu2d.NewKeyConfig(ebiten.KeyR)},
	ActionWindGust:      {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionToggleShading: {katsu2d.NewKeyConfig(ebiten.KeyL)},
}

// FoliageDemoSystem lets the user interactively tune FoliageControllerComponent wind parameters,
// push foliage with the mouse cursor, trigger traveling wind gusts, toggle vertex shading,
// and updates the built-in overlay HUD and cursor force ring.
type FoliageDemoSystem struct {
	sceneLayer      *katsu2d.LayerSystem
	hudWorld        *teishoku.World
	hudTextEnt      teishoku.Entity
	cursorRingEnt   teishoku.Entity
	hudTextAccess   *teishoku.Builder[katsu2d.TextComponent]
	ringTransAccess *teishoku.Builder[katsu2d.TransformComponent]

	inputFilter   *teishoku.Filter[katsu2d.InputComponent]
	ctrlFilter    *teishoku.Filter[katsu2d.FoliageControllerComponent]
	folFilter     *teishoku.Filter[katsu2d.FoliageComponent]
	folMeshFilter *teishoku.Filter2[katsu2d.MeshComponent, katsu2d.FoliageComponent]

	shadingEnabled bool
	initialized    bool
}

// NewFoliageDemoSystem creates a FoliageDemoSystem linked to the scene LayerSystem and overlay HUD entities.
func NewFoliageDemoSystem(sceneLayer *katsu2d.LayerSystem, hudWorld *teishoku.World, hudTextEnt, cursorRingEnt teishoku.Entity) *FoliageDemoSystem {
	return &FoliageDemoSystem{
		sceneLayer:     sceneLayer,
		hudWorld:       hudWorld,
		hudTextEnt:     hudTextEnt,
		cursorRingEnt:  cursorRingEnt,
		shadingEnabled: true,
	}
}

// Initialize caches ECS filters and overlay builders.
func (s *FoliageDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.ctrlFilter = teishoku.NewFilter[katsu2d.FoliageControllerComponent](w)
	s.folFilter = teishoku.NewFilter[katsu2d.FoliageComponent](w)
	s.folMeshFilter = teishoku.NewFilter2[katsu2d.MeshComponent, katsu2d.FoliageComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
		s.ringTransAccess = teishoku.NewBuilder[katsu2d.TransformComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update reads InputComponent actions, applies cursor force & wind gusts, and refreshes the HUD.
func (s *FoliageDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	var ctrl *katsu2d.FoliageControllerComponent
	cq := s.ctrlFilter.Query()
	for cq.Next() {
		ctrl = cq.Get()
	}
	if ctrl == nil {
		return
	}

	var triggerGust bool
	var toggledShading bool
	iq := s.inputFilter.Query()
	for iq.Next() {
		inp := iq.Get()
		if inp.IsPressed(ActionForceDown) {
			ctrl.WindForce = katsu2d.Clamp(ctrl.WindForce-120*dt, 0, 420)
		}
		if inp.IsPressed(ActionForceUp) {
			ctrl.WindForce = katsu2d.Clamp(ctrl.WindForce+120*dt, 0, 420)
		}
		if inp.IsPressed(ActionSpeedDown) {
			ctrl.WindSpeed = katsu2d.Clamp(ctrl.WindSpeed-2.5*dt, 0.2, 10.0)
		}
		if inp.IsPressed(ActionSpeedUp) {
			ctrl.WindSpeed = katsu2d.Clamp(ctrl.WindSpeed+2.5*dt, 0.2, 10.0)
		}
		if inp.IsPressed(ActionRippleUp) {
			ctrl.RippleStrength = katsu2d.Clamp(ctrl.RippleStrength+40*dt, 0, 120)
		}
		if inp.IsPressed(ActionRippleDown) {
			ctrl.RippleStrength = katsu2d.Clamp(ctrl.RippleStrength-40*dt, 0, 120)
		}
		if inp.IsJustPressed(ActionReset) {
			ctrl.WindForce = 120
			ctrl.WindSpeed = 3.2
			ctrl.RippleStrength = 28
		}
		if inp.IsJustPressed(ActionWindGust) {
			triggerGust = true
		}
		if inp.IsJustPressed(ActionToggleShading) {
			s.shadingEnabled = !s.shadingEnabled
			toggledShading = true
		}
	}

	if toggledShading {
		if s.shadingEnabled {
			ctrl.ShadingStrength = FoliageShading
		} else {
			ctrl.ShadingStrength = 0.0
			s.folMeshFilter.EachChunk(func(meshes []katsu2d.MeshComponent, _ []katsu2d.FoliageComponent) {
				for i := range meshes {
					verts := meshes[i].Vertices
					for v := range verts {
						verts[v].ColorR = 1
						verts[v].ColorG = 1
						verts[v].ColorB = 1
						verts[v].ColorA = 1
					}
				}
			})
		}
	}

	if triggerGust {
		ctrl.AddStrongWindGust(katsu2d.StrongWindGust{
			Width:           440,
			StartPos:        katsu2d.V(-150, 410),
			EndPos:          katsu2d.V(WindowWidth+150, 390),
			Strength:        85,
			Length:          260,
			Duration:        2.8,
			FadeInDuration:  0.30,
			FadeOutDuration: 0.70,
		})
	}

	cursor := s.sceneLayer.ScaleCursorPosition()
	ctrl.SetForcePositions(katsu2d.ForceSource{
		Position: cursor,
		Radius:   ForceRadius,
		Strength: 42,
	})

	if s.ringTransAccess != nil {
		if rt := s.ringTransAccess.Get(s.cursorRingEnt); rt != nil {
			rt.Position = katsu2d.Point{X: cursor.X - ForceRadius, Y: cursor.Y - ForceRadius}
		}
	}

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			shadingState := "OFF"
			if s.shadingEnabled {
				shadingState = "ON"
			}
			activeGusts := 0
			for _, g := range ctrl.StrongWindGusts {
				if g.Active {
					activeGusts++
				}
			}
			txt.Caption = fmt.Sprintf(
				"SWAYING FOLIAGE MESH  |  FPS: %.0f  |  Clumps: %d  |  Gusts: %d\n"+
					"Wind Force [Q/E]: %.0f  |  Speed [A/D]: %.2f  |  Ripple [W/S]: %.0f  |  [R] Reset\n"+
					"[Space] Wind Gust  |  [L] Vertex Shading (%s)  |  Move Mouse: Push Foliage",
				ebiten.ActualFPS(),
				s.folFilter.Count(),
				activeGusts,
				ctrl.WindForce,
				ctrl.WindSpeed,
				ctrl.RippleStrength,
				shadingState,
			)
		}
	}
}

// Game holds the engine instance for the twilight botanical glade foliage showcase.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the glade backdrop, layered foliage mesh clusters, and built-in HUD.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Swaying Foliage Glade"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 18, G: 28, B: 38, A: 255}),
	)

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Twilight sky & hillside meadow backdrop on Engine background layer.
	bgTex := tm.Add(makeTwilightGladeBackdrop(WindowWidth, WindowHeight))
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

	// Cursor force ring + screen-space HUD on Engine overlay layer.
	cursorRing := katsu2d.NewCircleShape(float32(ForceRadius), color.RGBA{R: 165, G: 245, B: 205, A: 18})
	cursorRing.SetStroke(1.5, color.RGBA{R: 155, G: 235, B: 195, A: 110})
	ringT := katsu2d.NewTransformComponent()
	ringT.Position = katsu2d.Point{X: -200, Y: -200}
	cursorRingEnt := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](globalWorld).NewEntityWith(
		ringT,
		katsu2d.NewShapeComponent(cursorRing),
	)
	hudTextEnt := buildHUD(globalWorld, 645, 70)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	foliageImage, _, err := ebitenutil.NewImageFromFile("./grass.png")
	if err != nil {
		log.Fatalf("failed to load foliage texture: %v", err)
	}
	foliageTexID := tm.Add(foliageImage)

	sceneLayer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.AddSystem(katsu2d.NewShadowRenderSystem(katsu2d.WithShadowGlobalOpacity(0.35))),
		katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
	)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewFoliageDemoSystem(sceneLayer, globalWorld, hudTextEnt, cursorRingEnt))
	scene.AddSystem(katsu2d.NewFoliageSystem())
	scene.AddSystem(sceneLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()
		rng := katsu2d.RandomWithSeed(7, 13)

		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		foliageController := katsu2d.NewFoliageControllerComponent(
			katsu2d.WithFoliageWindForce(120),
			katsu2d.WithFoliageWindSpeed(3.2),
			katsu2d.WithFoliageRippleStrength(28),
			katsu2d.WithFoliageShading(FoliageShading),
		)
		teishoku.NewBuilder[katsu2d.FoliageControllerComponent](world).NewEntityWith(*foliageController)

		// Layered botanical glade clusters (back -> mid -> front).
		placements := []struct {
			x, y float64
			size int
			z    float64
			tint color.RGBA
		}{
			// Far ridge silhouettes
			{40, 260, 175, 1, color.RGBA{R: 155, G: 190, B: 185, A: 255}},
			{215, 250, 185, 1, color.RGBA{R: 150, G: 185, B: 182, A: 255}},
			{420, 255, 180, 1, color.RGBA{R: 155, G: 192, B: 186, A: 255}},
			{595, 262, 175, 1, color.RGBA{R: 150, G: 186, B: 182, A: 255}},
			// Midground sunlit clumps
			{95, 320, 215, 2, color.RGBA{R: 210, G: 232, B: 212, A: 255}},
			{310, 310, 230, 2, color.RGBA{R: 222, G: 240, B: 218, A: 255}},
			{520, 322, 215, 2, color.RGBA{R: 212, G: 234, B: 214, A: 255}},
			// Foreground hero foliage
			{-10, 365, 255, 3, color.RGBA{R: 245, G: 252, B: 238, A: 255}},
			{245, 355, 285, 3, color.RGBA{R: 255, G: 255, B: 245, A: 255}},
			{540, 368, 260, 3, color.RGBA{R: 245, G: 252, B: 238, A: 255}},
		}

		b := foliageImage.Bounds()
		folBuilder := teishoku.NewBuilder5[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.MeshComponent,
			katsu2d.FoliageComponent,
			katsu2d.ShadowComponent,
		](world)

		for _, p := range placements {
			tr := katsu2d.NewTransformComponent()
			tr.Position = katsu2d.Point{X: p.x, Y: p.y}
			tr.Z = p.z

			sp := katsu2d.NewSpriteComponent(foliageTexID, p.size, p.size)
			sp.Color = p.tint
			sp.Bound = katsu2d.Bound{
				Min: katsu2d.Point{X: float64(b.Min.X), Y: float64(b.Min.Y)},
				Max: katsu2d.Point{X: float64(b.Max.X), Y: float64(b.Max.Y)},
			}

			sh := katsu2d.NewContactShadow(float64(p.size)*0.34, float64(p.size)*0.09)
			sh.Offset = katsu2d.V(0, -10)
			sh.Opacity = 0.32

			folBuilder.NewEntityWith(
				tr,
				sp,
				katsu2d.NewGridMeshComponent(6, 6),
				katsu2d.NewFoliageComponent(rng.FloatRange(0, 100), katsu2d.V(0.5, 1.0)),
				sh,
			)
		}
	}

	g.engine.AddScene("foliage", scene)
	g.engine.SwitchScene("foliage")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 18, B: 24, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 92, G: 162, B: 132, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 230, G: 244, B: 236, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeTwilightGladeBackdrop(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)

	// Dusk sky gradient bands (top -> horizon).
	topCol := color.RGBA{R: 20, G: 30, B: 48, A: 255}
	midCol := color.RGBA{R: 46, G: 76, B: 96, A: 255}
	horCol := color.RGBA{R: 136, G: 158, B: 144, A: 255}
	for y := 0; y < 350; y++ {
		var col color.RGBA
		if y < 190 {
			col = katsu2d.LerpPremultipliedRGBA(topCol, midCol, float64(y)/190.0)
		} else {
			col = katsu2d.LerpPremultipliedRGBA(midCol, horCol, float64(y-190)/160.0)
		}
		for x := range w {
			img.Set(x, y, col)
		}
	}

	// Warm twilight moon glow.
	drawCircle(img, 650, 140, 42, color.RGBA{R: 244, G: 234, B: 196, A: 255})
	drawCircle(img, 650, 140, 32, color.RGBA{R: 255, G: 248, B: 222, A: 255})

	// Rolling distant & foreground hills.
	drawCircle(img, 180, 480, 260, color.RGBA{R: 44, G: 78, B: 62, A: 255})
	drawCircle(img, 610, 495, 290, color.RGBA{R: 38, G: 70, B: 56, A: 255})
	drawRect(img, 0, 350, w, h-350, color.RGBA{R: 42, G: 76, B: 52, A: 255})
	drawRect(img, 0, 430, w, h-430, color.RGBA{R: 34, G: 64, B: 44, A: 255})
	drawRect(img, 0, 520, w, h-520, color.RGBA{R: 26, G: 50, B: 36, A: 255})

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
