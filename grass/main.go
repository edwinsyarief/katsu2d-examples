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
	WindowWidth      = 800
	WindowHeight     = 600
	ForceRadius      = 85.0
	GrassWindShading = 0.18
)

const (
	ActionGust          katsu2d.Action = "gust"
	ActionCalm          katsu2d.Action = "wind_calm"
	ActionBreeze        katsu2d.Action = "wind_breeze"
	ActionStorm         katsu2d.Action = "wind_storm"
	ActionCycleWindDir  katsu2d.Action = "cycle_wind_dir"
	ActionToggleShading katsu2d.Action = "toggle_shading"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionGust:          {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionCalm:          {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionBreeze:        {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionStorm:         {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionCycleWindDir:  {katsu2d.NewKeyConfig(ebiten.KeyF)},
	ActionToggleShading: {katsu2d.NewKeyConfig(ebiten.KeyL)},
}

type windPreset struct {
	name  string
	force float64
	speed float64
}

var windPresets = []windPreset{
	{name: "Calm Breeze", force: 0.28, speed: 2.0},
	{name: "Meadow Wind", force: 0.55, speed: 3.6},
	{name: "Storm Gale", force: 0.95, speed: 6.2},
}

type windDirectionPreset struct {
	name      string
	dir       katsu2d.Vector
	gustStart katsu2d.Vector
	gustEnd   katsu2d.Vector
	gustWidth float64
}

var windDirections = []windDirectionPreset{
	{
		name:      "East ->",
		dir:       katsu2d.V(1, 0),
		gustStart: katsu2d.V(-120, WindowHeight*0.55),
		gustEnd:   katsu2d.V(WindowWidth+120, WindowHeight*0.55),
		gustWidth: 240,
	},
	{
		name:      "South-East",
		dir:       katsu2d.V(1, 1).Normalize(),
		gustStart: katsu2d.V(-100, -100),
		gustEnd:   katsu2d.V(WindowWidth+100, WindowHeight+100),
		gustWidth: 340,
	},
	{
		name:      "South v",
		dir:       katsu2d.V(0, 1),
		gustStart: katsu2d.V(WindowWidth*0.5, -120),
		gustEnd:   katsu2d.V(WindowWidth*0.5, WindowHeight+120),
		gustWidth: 380,
	},
	{
		name:      "<- West",
		dir:       katsu2d.V(-1, 0),
		gustStart: katsu2d.V(WindowWidth+120, WindowHeight*0.55),
		gustEnd:   katsu2d.V(-120, WindowHeight*0.55),
		gustWidth: 240,
	},
}

// MeadowDemoSystem handles wind presets, 2D wind direction cycling, wind shading toggle,
// spacebar gusts, cursor force interaction via InputComponent, and overlay HUD updates.
type MeadowDemoSystem struct {
	sceneLayer      *katsu2d.LayerSystem
	hudWorld        *teishoku.World
	hudTextEnt      teishoku.Entity
	cursorRingEnt   teishoku.Entity
	hudTextAccess   *teishoku.Builder[katsu2d.TextComponent]
	ringTransAccess *teishoku.Builder[katsu2d.TransformComponent]

	inputFilter       *teishoku.Filter[katsu2d.InputComponent]
	grassCtrlFilter   *teishoku.Filter[katsu2d.GrassControllerComponent]
	grassFilter       *teishoku.Filter[katsu2d.GrassComponent]
	grassSpriteFilter *teishoku.Filter2[katsu2d.SpriteComponent, katsu2d.GrassComponent]

	presetIdx      int
	windDirIdx     int
	shadingEnabled bool
	initialized    bool
}

// NewMeadowDemoSystem creates a MeadowDemoSystem linked to the scene LayerSystem and overlay HUD entities.
func NewMeadowDemoSystem(sceneLayer *katsu2d.LayerSystem, hudWorld *teishoku.World, hudTextEnt, cursorRingEnt teishoku.Entity) *MeadowDemoSystem {
	return &MeadowDemoSystem{
		sceneLayer:     sceneLayer,
		hudWorld:       hudWorld,
		hudTextEnt:     hudTextEnt,
		cursorRingEnt:  cursorRingEnt,
		presetIdx:      1,
		windDirIdx:     0,
		shadingEnabled: true,
	}
}

// Initialize caches ECS filters and overlay builders.
func (s *MeadowDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.grassCtrlFilter = teishoku.NewFilter[katsu2d.GrassControllerComponent](w)
	s.grassFilter = teishoku.NewFilter[katsu2d.GrassComponent](w)
	s.grassSpriteFilter = teishoku.NewFilter2[katsu2d.SpriteComponent, katsu2d.GrassComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
		s.ringTransAccess = teishoku.NewBuilder[katsu2d.TransformComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update processes InputComponent controls, pushes grass around the cursor, and updates HUD text.
func (s *MeadowDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	var grassCtrl *katsu2d.GrassControllerComponent
	ctrlQ := s.grassCtrlFilter.Query()
	for ctrlQ.Next() {
		grassCtrl = ctrlQ.Get()
	}
	if grassCtrl == nil {
		return
	}

	var triggerGust bool
	var changedWind bool
	var toggledShading bool
	inpQ := s.inputFilter.Query()
	for inpQ.Next() {
		inp := inpQ.Get()
		if inp.IsJustPressed(ActionGust) {
			triggerGust = true
		}
		if inp.IsJustPressed(ActionCalm) {
			s.presetIdx = 0
			changedWind = true
		} else if inp.IsJustPressed(ActionBreeze) {
			s.presetIdx = 1
			changedWind = true
		} else if inp.IsJustPressed(ActionStorm) {
			s.presetIdx = 2
			changedWind = true
		}
		if inp.IsJustPressed(ActionCycleWindDir) {
			s.windDirIdx = (s.windDirIdx + 1) % len(windDirections)
			changedWind = true
		}
		if inp.IsJustPressed(ActionToggleShading) {
			s.shadingEnabled = !s.shadingEnabled
			toggledShading = true
		}
	}

	if changedWind {
		p := windPresets[s.presetIdx]
		grassCtrl.WindForce = p.force
		grassCtrl.WindSpeed = p.speed
		grassCtrl.WindDirection = windDirections[s.windDirIdx].dir
	}

	if toggledShading {
		if s.shadingEnabled {
			grassCtrl.WindShadingStrength = GrassWindShading
		} else {
			grassCtrl.WindShadingStrength = 0.0
			s.grassSpriteFilter.EachChunk(func(sprites []katsu2d.SpriteComponent, _ []katsu2d.GrassComponent) {
				for i := range sprites {
					sprites[i].Color = color.RGBA{R: 255, G: 255, B: 255, A: 255}
				}
			})
		}
	}

	if triggerGust {
		wd := windDirections[s.windDirIdx]
		grassCtrl.AddStrongWindGust(katsu2d.StrongWindGust{
			Width:           wd.gustWidth,
			StartPos:        wd.gustStart,
			EndPos:          wd.gustEnd,
			Strength:        520,
			Length:          240,
			Duration:        3.2,
			FadeInDuration:  0.25,
			FadeOutDuration: 0.75,
		})
	}

	cursor := s.sceneLayer.ScaleCursorPosition()
	grassCtrl.SetForcePositions(katsu2d.ForceSource{
		Radius:   ForceRadius,
		Position: cursor,
		Strength: 115,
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
			for _, g := range grassCtrl.StrongWindGusts {
				if g.Active {
					activeGusts++
				}
			}
			txt.Caption = fmt.Sprintf(
				"INTERACTIVE GRASS  |  FPS: %.0f  |  Blades: %d  |  Active Gusts: %d\n"+
					"Wind [1-3]: %-11s  |  Direction [F]: %-10s  |  Sun Shading [L]: %s\n"+
					"Move Mouse: Push Blades  |  [Space] Trigger 2D Wind Gust  |  [F] 2D Wind Dir",
				ebiten.ActualFPS(),
				s.grassFilter.Count(),
				activeGusts,
				windPresets[s.presetIdx].name,
				windDirections[s.windDirIdx].name,
				shadingState,
			)
		}
	}
}

// Game holds the engine instance for the interactive grass meadow example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the meadow backdrop, dense wheat field, Y-ordered props, and built-in HUD.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Interactive Grass Meadow"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 34, G: 52, B: 30, A: 255}),
	)

	tm := g.engine.TextureManager()
	globalWorld := g.engine.World()

	// Sunlit meadow ground sprite on Engine background layer.
	bgTex := tm.Add(makeMeadowBackdrop(WindowWidth, WindowHeight))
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

	// Cursor force ring + rounded HUD panel + crisp TextComponent on Engine overlay layer.
	cursorRing := katsu2d.NewCircleShape(float32(ForceRadius), color.RGBA{R: 255, G: 245, B: 180, A: 18})
	cursorRing.SetStroke(1.5, color.RGBA{R: 255, G: 235, B: 150, A: 110})
	ringT := katsu2d.NewTransformComponent()
	ringT.Position = katsu2d.Point{X: -200, Y: -200}
	cursorRingEnt := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](globalWorld).NewEntityWith(
		ringT,
		katsu2d.NewShapeComponent(cursorRing),
	)
	hudTextEnt := buildHUD(globalWorld, 635, 68)

	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	wheatImg, _, err := ebitenutil.NewImageFromFile("./wheat.png")
	if err != nil {
		log.Fatalf("failed to load wheat texture: %v", err)
	}
	wheatTexID := tm.Add(wheatImg)
	rockTexID := tm.Add(makeMeadowRock(36, 24))
	flowerATex := tm.Add(makeWildflower(14, 18, color.RGBA{R: 255, G: 215, B: 85, A: 255}))
	flowerBTex := tm.Add(makeWildflower(14, 18, color.RGBA{R: 245, G: 130, B: 165, A: 255}))

	sceneLayer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.AddSystem(katsu2d.NewOrderedSpriteSystem()),
	)

	scene := katsu2d.NewSceneWithInitialCapacity(12000)
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewMeadowDemoSystem(sceneLayer, globalWorld, hudTextEnt, cursorRingEnt))
	scene.AddSystem(katsu2d.NewGrassControllerSystem())
	scene.AddSystem(sceneLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		// Dense wheat/grass meadow patches framing a central footpath.
		grassTransform := katsu2d.NewTransformComponent()
		grassCtrl := katsu2d.NewGrassControllerComponent(
			world, tm,
			WindowWidth, WindowHeight, wheatTexID, grassTransform.Z,
			katsu2d.WithGrassOrderable(true),
			katsu2d.WithGrassTileSize(32),
			katsu2d.WithGrassDensity(14),
			katsu2d.WithGrassWindDirection(windDirections[0].dir.X, windDirections[0].dir.Y),
			katsu2d.WithGrassWindForce(windPresets[1].force),
			katsu2d.WithGrassWindSpeed(windPresets[1].speed),
			katsu2d.WithGrassWindShading(GrassWindShading),
			katsu2d.WithGrassAreas([]katsu2d.Area{
				{X1: 1, Y1: 3, X2: 11, Y2: 18},
				{X1: 14, Y1: 3, X2: 24, Y2: 18},
				{X1: 11, Y1: 3, X2: 14, Y2: 7},
				{X1: 11, Y1: 14, X2: 14, Y2: 18},
			}),
		)
		teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.GrassControllerComponent](world).NewEntityWith(
			grassTransform,
			*grassCtrl,
		)

		// Y-ordered mossy rocks and wildflowers nestled in the meadow.
		propBuilder := teishoku.NewBuilder3[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.OrderableComponent,
		](world)

		rocks := []katsu2d.Point{
			{X: 332, Y: 250},
			{X: 438, Y: 375},
			{X: 160, Y: 430},
			{X: 625, Y: 220},
		}
		for _, pos := range rocks {
			t := katsu2d.NewTransformComponent()
			t.Position = pos
			propBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(rockTexID, 36, 24), katsu2d.NewYOrderableComponent(24))
		}

		flowers := []struct {
			pos katsu2d.Point
			tex int
		}{
			{katsu2d.Point{X: 110, Y: 195}, flowerATex},
			{katsu2d.Point{X: 250, Y: 320}, flowerBTex},
			{katsu2d.Point{X: 290, Y: 480}, flowerATex},
			{katsu2d.Point{X: 520, Y: 270}, flowerBTex},
			{katsu2d.Point{X: 590, Y: 450}, flowerATex},
			{katsu2d.Point{X: 695, Y: 345}, flowerBTex},
		}
		for _, fl := range flowers {
			t := katsu2d.NewTransformComponent()
			t.Position = fl.pos
			propBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(fl.tex, 14, 18), katsu2d.NewYOrderableComponent(18))
		}
	}

	g.engine.AddScene("grass", scene)
	g.engine.SwitchScene("grass")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 18, B: 14, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 120, G: 162, B: 92, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 236, G: 244, B: 228, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeMeadowBackdrop(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	img.Fill(color.RGBA{R: 62, G: 102, B: 50, A: 255})

	// Soft patchwork sunlit grass tiles.
	const tile = 40
	tLight := ebiten.NewImage(tile, tile)
	tLight.Fill(color.RGBA{R: 72, G: 116, B: 58, A: 255})
	tDark := ebiten.NewImage(tile, tile)
	tDark.Fill(color.RGBA{R: 66, G: 108, B: 53, A: 255})
	var op ebiten.DrawImageOptions
	for y := 0; y < h; y += tile {
		for x := 0; x < w; x += tile {
			op.GeoM.Reset()
			op.GeoM.Translate(float64(x), float64(y))
			if ((x/tile)+(y/tile))%2 == 0 {
				img.DrawImage(tLight, &op)
			} else {
				img.DrawImage(tDark, &op)
			}
		}
	}
	tLight.Deallocate()
	tDark.Deallocate()

	// Warm sandy dirt clearing & footpath through center.
	drawCircle(img, 400, 340, 82, color.RGBA{R: 158, G: 136, B: 96, A: 255})
	drawCircle(img, 400, 340, 68, color.RGBA{R: 174, G: 150, B: 108, A: 255})

	// Stepping stones along the path.
	stones := [][3]float64{
		{385, 295, 16},
		{416, 326, 18},
		{386, 360, 15},
		{412, 392, 16},
	}
	for _, st := range stones {
		drawCircle(img, st[0], st[1]+2, st[2], color.RGBA{R: 116, G: 104, B: 82, A: 255})
		drawCircle(img, st[0], st[1], st[2]-1.5, color.RGBA{R: 186, G: 182, B: 170, A: 255})
	}
	return img
}

func makeMeadowRock(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	drawCircle(img, float64(w)*0.5, float64(h)*0.62, float64(h)*0.45, color.RGBA{R: 96, G: 102, B: 108, A: 255})
	drawCircle(img, float64(w)*0.34, float64(h)*0.66, float64(h)*0.36, color.RGBA{R: 112, G: 118, B: 124, A: 255})
	drawCircle(img, float64(w)*0.66, float64(h)*0.66, float64(h)*0.34, color.RGBA{R: 84, G: 90, B: 96, A: 255})
	drawCircle(img, float64(w)*0.44, float64(h)*0.46, float64(h)*0.24, color.RGBA{R: 150, G: 156, B: 162, A: 255})
	return img
}

func makeWildflower(w, h int, petal color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	stem := ebiten.NewImage(2, h-7)
	stem.Fill(color.RGBA{R: 54, G: 128, B: 48, A: 255})
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(w/2-1), 7)
	img.DrawImage(stem, &op)
	stem.Deallocate()
	drawCircle(img, float64(w)/2, 6, 4.5, petal)
	drawCircle(img, float64(w)/2, 6, 1.8, color.RGBA{R: 255, G: 245, B: 190, A: 255})
	return img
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
