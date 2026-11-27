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

	CardWidth   = 232
	CardHeight  = 212
	StrokeWidth = float32(5)

	TagHeroShape = "hero_shape"

	AssetPackPath = "../assets/assets.pak"
	AssetPackKey  = "katsu2d-examples-shared-key-2026"
)

const (
	ActionToggleAnim   katsu2d.Action = "toggle_anim"
	ActionToggleStroke katsu2d.Action = "toggle_stroke"
	ActionCycleTheme   katsu2d.Action = "cycle_theme"
	ActionResetPose    katsu2d.Action = "reset_pose"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionToggleAnim:   {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionToggleStroke: {katsu2d.NewKeyConfig(ebiten.KeyS)},
	ActionCycleTheme:   {katsu2d.NewKeyConfig(ebiten.KeyG)},
	ActionResetPose:    {katsu2d.NewKeyConfig(ebiten.KeyR)},
}

type gradientTheme struct {
	Name     string
	FillTL   color.RGBA
	FillTR   color.RGBA
	FillBR   color.RGBA
	FillBL   color.RGBA
	StrokeTL color.RGBA
	StrokeTR color.RGBA
	StrokeBR color.RGBA
	StrokeBL color.RGBA
}

var themes = []gradientTheme{
	{
		Name:     "Sunset Coral",
		FillTL:   color.RGBA{R: 255, G: 107, B: 107, A: 255},
		FillTR:   color.RGBA{R: 255, G: 169, B: 77, A: 255},
		FillBR:   color.RGBA{R: 230, G: 73, B: 128, A: 255},
		FillBL:   color.RGBA{R: 255, G: 212, B: 59, A: 255},
		StrokeTL: color.RGBA{R: 255, G: 224, B: 204, A: 255},
		StrokeTR: color.RGBA{R: 255, G: 240, B: 170, A: 255},
		StrokeBR: color.RGBA{R: 255, G: 168, B: 204, A: 255},
		StrokeBL: color.RGBA{R: 255, G: 196, B: 162, A: 255},
	},
	{
		Name:     "Oceanic Mint",
		FillTL:   color.RGBA{R: 34, G: 211, B: 238, A: 255},
		FillTR:   color.RGBA{R: 52, G: 211, B: 153, A: 255},
		FillBR:   color.RGBA{R: 14, G: 116, B: 144, A: 255},
		FillBL:   color.RGBA{R: 59, G: 130, B: 246, A: 255},
		StrokeTL: color.RGBA{R: 186, G: 248, B: 255, A: 255},
		StrokeTR: color.RGBA{R: 182, G: 248, B: 218, A: 255},
		StrokeBR: color.RGBA{R: 125, G: 211, B: 252, A: 255},
		StrokeBL: color.RGBA{R: 162, G: 206, B: 255, A: 255},
	},
	{
		Name:     "Neon Dusk",
		FillTL:   color.RGBA{R: 168, G: 85, B: 247, A: 255},
		FillTR:   color.RGBA{R: 236, G: 72, B: 153, A: 255},
		FillBR:   color.RGBA{R: 6, G: 182, B: 212, A: 255},
		FillBL:   color.RGBA{R: 99, G: 102, B: 241, A: 255},
		StrokeTL: color.RGBA{R: 236, G: 216, B: 255, A: 255},
		StrokeTR: color.RGBA{R: 255, G: 204, B: 234, A: 255},
		StrokeBR: color.RGBA{R: 165, G: 243, B: 252, A: 255},
		StrokeBL: color.RGBA{R: 199, G: 210, B: 254, A: 255},
	},
	{
		Name:     "Golden Amber",
		FillTL:   color.RGBA{R: 250, G: 204, B: 21, A: 255},
		FillTR:   color.RGBA{R: 249, G: 115, B: 22, A: 255},
		FillBR:   color.RGBA{R: 220, G: 38, B: 38, A: 255},
		FillBL:   color.RGBA{R: 245, G: 158, B: 11, A: 255},
		StrokeTL: color.RGBA{R: 254, G: 243, B: 160, A: 255},
		StrokeTR: color.RGBA{R: 255, G: 222, B: 180, A: 255},
		StrokeBR: color.RGBA{R: 255, G: 198, B: 198, A: 255},
		StrokeBL: color.RGBA{R: 254, G: 232, B: 148, A: 255},
	},
}

type quadGradientShape interface {
	SetColor(topLeft, topRight, bottomRight, bottomLeft color.RGBA)
	SetStroke(width float32, col color.RGBA)
	SetStrokeColor(topLeft, topRight, bottomRight, bottomLeft color.RGBA)
}

// GalleryDemoSystem drives interactive theme cycling, stroke toggling, gentle idle animation,
// pose resetting via InputComponent, and live HUD text updates.
type GalleryDemoSystem struct {
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	inputFilter *teishoku.Filter[katsu2d.InputComponent]
	heroFilter  *teishoku.Filter3[katsu2d.TransformComponent, katsu2d.ShapeComponent, katsu2d.TagComponent]

	themeIdx    int
	animating   bool
	strokeOn    bool
	animTime    float64
	initialized bool
}

// NewGalleryDemoSystem creates a GalleryDemoSystem bound to the overlay HUD text entity.
func NewGalleryDemoSystem(hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *GalleryDemoSystem {
	return &GalleryDemoSystem{
		hudWorld:   hudWorld,
		hudTextEnt: hudTextEnt,
		animating:  true,
		strokeOn:   true,
	}
}

// Initialize caches ECS filters and HUD text accessors once.
func (s *GalleryDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.heroFilter = teishoku.NewFilter3[katsu2d.TransformComponent, katsu2d.ShapeComponent, katsu2d.TagComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.applyThemeAndStroke()
	s.refreshHUD()
	s.initialized = true
}

// Update reads InputComponent actions, animates the 6 hero shapes, and refreshes HUD text.
func (s *GalleryDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	var toggleAnim, toggleStroke, cycleTheme, resetPose bool
	s.inputFilter.EachChunk(func(inputs []katsu2d.InputComponent) {
		for i := range inputs {
			inp := &inputs[i]
			if inp.IsJustPressed(ActionToggleAnim) {
				toggleAnim = true
			}
			if inp.IsJustPressed(ActionToggleStroke) {
				toggleStroke = true
			}
			if inp.IsJustPressed(ActionCycleTheme) {
				cycleTheme = true
			}
			if inp.IsJustPressed(ActionResetPose) {
				resetPose = true
			}
		}
	})

	if toggleAnim {
		s.animating = !s.animating
	}
	if toggleStroke {
		s.strokeOn = !s.strokeOn
	}
	if cycleTheme {
		s.themeIdx = (s.themeIdx + 1) % len(themes)
	}
	if toggleStroke || cycleTheme {
		s.applyThemeAndStroke()
	}

	if resetPose {
		s.animTime = 0
		s.heroFilter.EachChunk(func(transforms []katsu2d.TransformComponent, _ []katsu2d.ShapeComponent, tags []katsu2d.TagComponent) {
			for i := range tags {
				if tags[i].Tag != TagHeroShape {
					continue
				}
				transforms[i].Rotation = 0
				transforms[i].Scale = katsu2d.Point{X: 1, Y: 1}
			}
		})
	} else if s.animating {
		s.animTime += dt
		shapeIdx := 0
		s.heroFilter.EachChunk(func(transforms []katsu2d.TransformComponent, _ []katsu2d.ShapeComponent, tags []katsu2d.TagComponent) {
			for i := range tags {
				if tags[i].Tag != TagHeroShape {
					continue
				}
				dir := 1.0
				if shapeIdx%2 == 1 {
					dir = -1.0
				}
				transforms[i].Rotation = s.animTime * 0.42 * dir
				scale := 1.0 + 0.055*math.Sin(s.animTime*2.2+float64(shapeIdx)*0.75)*math.Min(1.0, s.animTime*2.0)
				transforms[i].Scale = katsu2d.Point{X: scale, Y: scale}
				shapeIdx++
			}
		})
	}

	s.refreshHUD()
}

func (s *GalleryDemoSystem) applyThemeAndStroke() {
	theme := themes[s.themeIdx]
	sw := float32(0)
	if s.strokeOn {
		sw = StrokeWidth
	}

	s.heroFilter.EachChunk(func(_ []katsu2d.TransformComponent, shapes []katsu2d.ShapeComponent, tags []katsu2d.TagComponent) {
		for i := range tags {
			if tags[i].Tag != TagHeroShape || shapes[i].Shape == nil {
				continue
			}
			applyThemeToShape(shapes[i].Shape, theme, sw)
		}
	})
}

func (s *GalleryDemoSystem) refreshHUD() {
	if s.hudTextAccess == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}
	animLabel := "PAUSED"
	if s.animating {
		animLabel = "ON"
	}
	strokeLabel := "OFF (0px)"
	if s.strokeOn {
		strokeLabel = "ON (5px)"
	}
	txt.Caption = fmt.Sprintf(
		"PROCEDURAL VECTOR SHAPE GALLERY  |  FPS: %.0f  |  Theme: %s\n"+
			"[Space] Animate: %s  |  [S] Stroke: %s  |  [G] Theme  |  [R] Reset Pose",
		ebiten.ActualFPS(),
		themes[s.themeIdx].Name,
		animLabel,
		strokeLabel,
	)
}

func applyThemeToShape(shape katsu2d.Shape, theme gradientTheme, strokeWidth float32) {
	switch sh := shape.(type) {
	case *katsu2d.TriangleShape:
		sh.SetColor(theme.FillTL, theme.FillTR, theme.FillBR)
		sh.FillColors[3] = theme.FillBL
		sh.SetStroke(strokeWidth, theme.StrokeBL)
		sh.SetStrokeColor(theme.StrokeTL, theme.StrokeTR, theme.StrokeBR)
	case quadGradientShape:
		sh.SetColor(theme.FillTL, theme.FillTR, theme.FillBR, theme.FillBL)
		sh.SetStroke(strokeWidth, theme.StrokeBL)
		sh.SetStrokeColor(theme.StrokeTL, theme.StrokeTR, theme.StrokeBR, theme.StrokeBL)
	}
}

// Game holds the engine instance for the procedural vector shape gallery.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the window, HUD overlay layer, gallery scene, and hero vector shapes.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Procedural Vector Shape Gallery"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 15, G: 19, B: 28, A: 255}),
	)

	if err := g.engine.InitAssetReader(AssetPackPath, []byte(AssetPackKey)); err != nil {
		log.Fatal(err)
	}
	fontID := g.engine.FontManager().LoadFromAssetPacker("fonts/pixel_code.otf")

	hudWorld := g.engine.World()
	hudTextEnt := buildHUD(hudWorld, 728, 60, fontID)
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
	scene.AddSystem(NewGalleryDemoSystem(hudWorld, hudTextEnt))
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		// Input controller entity read by InputSystem and GalleryDemoSystem.
		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		type shapeCardSpec struct {
			label  string
			shape  katsu2d.Shape
			offset katsu2d.Point
		}

		theme := themes[0]

		rect := katsu2d.NewRectangleShape(104, 78, theme.FillTL)
		rect.SetCornerRadius(24, 6, 6, 24)

		circle := katsu2d.NewCircleShape(46, theme.FillTL)

		triangle := katsu2d.NewTriangleShape(96, 88, theme.FillBL)
		triangle.SetCornerRadius(12)

		pentagon := katsu2d.NewPentagonShape(46, theme.FillTL)
		pentagon.SetCornerRadius(8)

		hexagon := katsu2d.NewHexagonShape(46, theme.FillTL)
		hexagon.SetCornerRadius(10)

		octagon := katsu2d.NewPolygonShape(8, 46, theme.FillTL)
		octagon.SetCornerRadius(6)

		specs := []shapeCardSpec{
			{label: "Rounded Rect", shape: rect, offset: katsu2d.Point{X: 52, Y: 39}},
			{label: "Gradient Circle", shape: circle, offset: katsu2d.Point{X: 46, Y: 46}},
			{label: "Rounded Triangle", shape: triangle, offset: katsu2d.Point{X: 48, Y: 44}},
			{label: "Pentagon", shape: pentagon, offset: katsu2d.Point{X: 46, Y: 46}},
			{label: "Hexagon", shape: hexagon, offset: katsu2d.Point{X: 46, Y: 46}},
			{label: "Octagon Polygon", shape: octagon, offset: katsu2d.Point{X: 46, Y: 46}},
		}

		colX := [3]float64{36, 284, 532}
		rowY := [2]float64{104, 344}

		cardBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world)
		heroBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.ShapeComponent, katsu2d.TagComponent](world)
		labelBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world)

		// Spawn all 6 gallery cards first so they render behind the hero shapes.
		for i := range specs {
			x := colX[i%3]
			y := rowY[i/3]

			card := katsu2d.NewRectangleShape(CardWidth, CardHeight, color.RGBA{R: 22, G: 28, B: 41, A: 255})
			card.SetCornerRadius(12, 12, 12, 12)
			card.SetStroke(1.5, color.RGBA{R: 52, G: 66, B: 92, A: 255})

			ct := katsu2d.NewTransformComponent()
			ct.Position = katsu2d.Point{X: x, Y: y}
			cardBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(card))
		}

		// Spawn the 6 centered hero shapes and bottom card labels.
		for i, spec := range specs {
			x := colX[i%3]
			y := rowY[i/3]

			applyThemeToShape(spec.shape, theme, StrokeWidth)

			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: x + CardWidth*0.5, Y: y + 88}
			st.Offset = spec.offset
			heroBuilder.NewEntityWith(
				st,
				katsu2d.NewShapeComponent(spec.shape),
				katsu2d.NewTagComponent(TagHeroShape),
			)

			lt := katsu2d.NewTransformComponent()
			lt.Position = katsu2d.Point{X: x + CardWidth*0.5, Y: y + CardHeight - 32}
			label := katsu2d.NewTextComponent(spec.label, fontID, 13, color.RGBA{R: 222, G: 232, B: 246, A: 255})
			label.Alignment = katsu2d.TextAlignmentMiddleCenter
			labelBuilder.NewEntityWith(lt, label)
		}
	}

	g.engine.AddScene("shape", scene)
	g.engine.SwitchScene("shape")

	return g
}

func buildHUD(world *teishoku.World, width, height float32, fontID int) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 16, B: 26, A: 220})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 68, G: 108, B: 158, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 36, Y: 18}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 52, Y: 28}
	txt := katsu2d.NewTextComponent("", fontID, 12, color.RGBA{R: 230, G: 240, B: 250, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func main() {
	game := NewGame()
	defer game.engine.CloseAssetReader()
	defer game.engine.Dispose()

	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
