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
	windowWidth  = 800
	windowHeight = 600

	hudX      = 12
	hudY      = 12
	hudWidth  = 650
	hudHeight = 92

	minLineWidth = 4.0
	maxLineWidth = 44.0
	lineStepW    = 2.0

	handleTexSize = 28
)

const (
	actionAddPoint       katsu2d.Action = "add_point"
	actionUndoPoint      katsu2d.Action = "undo_point"
	actionToggleClosed   katsu2d.Action = "toggle_closed"
	actionCycleJoint     katsu2d.Action = "cycle_joint"
	actionCycleCap       katsu2d.Action = "cycle_cap"
	actionToggleSmooth   katsu2d.Action = "toggle_smooth"
	actionWidthDecrease  katsu2d.Action = "width_decrease"
	actionWidthIncrease  katsu2d.Action = "width_increase"
	actionToggleDebug    katsu2d.Action = "toggle_debug"
	actionClearPoints    katsu2d.Action = "clear_points"
	actionCycleTexMode   katsu2d.Action = "cycle_tex_mode"
	actionCyclePattern   katsu2d.Action = "cycle_pattern"
	actionToggleUVScroll katsu2d.Action = "toggle_uv_scroll"
)

var lineBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	actionAddPoint:       {katsu2d.NewKeyConfig(ebiten.MouseButtonLeft)},
	actionUndoPoint:      {katsu2d.NewKeyConfig(ebiten.MouseButtonRight)},
	actionToggleClosed:   {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	actionCycleJoint:     {katsu2d.NewKeyConfig(ebiten.KeyJ)},
	actionCycleCap:       {katsu2d.NewKeyConfig(ebiten.KeyC)},
	actionToggleSmooth:   {katsu2d.NewKeyConfig(ebiten.KeyS)},
	actionWidthDecrease:  {katsu2d.NewKeyConfig(ebiten.KeyBracketLeft)},
	actionWidthIncrease:  {katsu2d.NewKeyConfig(ebiten.KeyBracketRight)},
	actionToggleDebug:    {katsu2d.NewKeyConfig(ebiten.KeyD)},
	actionClearPoints:    {katsu2d.NewKeyConfig(ebiten.KeyR)},
	actionCycleTexMode:   {katsu2d.NewKeyConfig(ebiten.KeyT)},
	actionCyclePattern:   {katsu2d.NewKeyConfig(ebiten.KeyP)},
	actionToggleUVScroll: {katsu2d.NewKeyConfig(ebiten.KeyU)},
}

var jointModes = []katsu2d.LineJointMode{
	katsu2d.LineJointSharp,
	katsu2d.LineJointBevel,
	katsu2d.LineJointRound,
}

var capModes = []katsu2d.LineCapMode{
	katsu2d.LineCapNone,
	katsu2d.LineCapRound,
	katsu2d.LineCapBox,
}

var lineTextureModes = []katsu2d.LineTextureMode{
	katsu2d.LineTextureNone,
	katsu2d.LineTextureTile,
	katsu2d.LineTextureStretch,
}

var linePatternNames = [3]string{
	"Braided Rope",
	"Neon Circuit",
	"Energy Chevrons",
}

// LineStudioSystem manages blueprint grid rendering, spline styling controls,
// textured line modes, control-point placement/editing via InputComponent, and live HUD telemetry.
type LineStudioSystem struct {
	line      *katsu2d.Line
	minorGrid *katsu2d.GridLine
	majorGrid *katsu2d.GridLine
	layer     *katsu2d.LayerSystem

	inputFilter   *teishoku.Filter[katsu2d.InputComponent]
	tmHandle      teishoku.ResourceHandle[katsu2d.TextureManager]
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	scratchPts    []katsu2d.Vector
	triOpts       ebiten.DrawTrianglesOptions
	handleTexID   int
	patternTexIDs [3]int

	width       float64
	jointIdx    int
	capIdx      int
	texModeIdx  int
	patternIdx  int
	texOffset   float64
	uvScroll    bool
	closed      bool
	smooth      bool
	debug       bool
	initialized bool
}

// NewLineStudioSystem creates a pre-seeded interactive spline studio system.
func NewLineStudioSystem(hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *LineStudioSystem {
	minorGrid := katsu2d.NewGridLine(katsu2d.V(0, 0), 40, 15, 20, 1.0)
	minorGrid.InterpolateColor(
		katsu2d.PremultiplyRGBA(0.22, 0.55, 0.85, 0.16),
		katsu2d.PremultiplyRGBA(0.18, 0.45, 0.78, 0.11),
		katsu2d.PremultiplyRGBA(0.16, 0.42, 0.75, 0.11),
		katsu2d.PremultiplyRGBA(0.24, 0.58, 0.88, 0.16),
	)

	majorGrid := katsu2d.NewGridLine(katsu2d.V(0, 0), 160, 4, 5, 1.5)
	majorGrid.InterpolateColor(
		katsu2d.PremultiplyRGBA(0.28, 0.72, 0.96, 0.34),
		katsu2d.PremultiplyRGBA(0.24, 0.60, 0.90, 0.24),
		katsu2d.PremultiplyRGBA(0.22, 0.56, 0.88, 0.24),
		katsu2d.PremultiplyRGBA(0.32, 0.76, 0.98, 0.36),
	)

	line := katsu2d.NewLine()
	initialWidth := 20.0
	jointIdx := 2   // LineJointRound
	capIdx := 1     // LineCapRound
	texModeIdx := 1 // LineTextureTile
	patternIdx := 2 // Energy Chevrons

	line.SetWidth(initialWidth)
	line.SetJointMode(jointModes[jointIdx])
	line.SetCapMode(capModes[capIdx], capModes[capIdx])
	line.SetTextureMode(lineTextureModes[texModeIdx])
	line.EnableCatmullRom(true, 12)
	line.SetInterpolatedColors(
		color.RGBA{R: 34, G: 211, B: 238, A: 255},  // Cyan
		color.RGBA{R: 59, G: 130, B: 246, A: 255},  // Electric blue
		color.RGBA{R: 168, G: 85, B: 247, A: 255},  // Violet
		color.RGBA{R: 251, G: 191, B: 36, A: 255},  // Amber
	)

	seedPoints := []katsu2d.Vector{
		katsu2d.V(125, 420),
		katsu2d.V(230, 210),
		katsu2d.V(355, 460),
		katsu2d.V(480, 195),
		katsu2d.V(595, 415),
		katsu2d.V(685, 265),
	}
	for _, pt := range seedPoints {
		line.AddPoint(pt)
	}

	return &LineStudioSystem{
		line:       line,
		minorGrid:  minorGrid,
		majorGrid:  majorGrid,
		hudWorld:   hudWorld,
		hudTextEnt: hudTextEnt,
		scratchPts: make([]katsu2d.Vector, 0, 32),
		triOpts: ebiten.DrawTrianglesOptions{
			AntiAlias: true,
			Address:   ebiten.AddressRepeat,
		},
		width:      initialWidth,
		jointIdx:   jointIdx,
		capIdx:     capIdx,
		texModeIdx: texModeIdx,
		patternIdx: patternIdx,
		uvScroll:   true,
		smooth:     true,
	}
}

// Initialize caches ECS filters, resource handles, and HUD text access once.
func (s *LineStudioSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.tmHandle = teishoku.UseResource[katsu2d.TextureManager](w.Resources())
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.applyTexture()
	s.refreshHUD()
	s.initialized = true
}

func (s *LineStudioSystem) applyTexture() {
	tm := s.tmHandle.Get()
	if tm != nil {
		s.line.SetTexture(tm.Get(s.patternTexIDs[s.patternIdx]))
	}
	mode := lineTextureModes[s.texModeIdx]
	s.line.SetTextureMode(mode)
	if mode == katsu2d.LineTextureNone {
		s.triOpts.Address = ebiten.AddressUnsafe
	} else {
		s.triOpts.Address = ebiten.AddressRepeat
	}
}

// Update processes bound InputComponent actions, advances UV scrolling, and refreshes the HUD readout.
func (s *LineStudioSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	s.inputFilter.EachChunk(func(inputs []katsu2d.InputComponent) {
		for i := range inputs {
			inp := &inputs[i]

			if inp.IsJustPressed(actionAddPoint) && s.layer != nil {
				pos := s.layer.ScaleCursorPosition()
				if isValidCanvasPoint(pos) {
					s.line.AddPoint(pos)
				}
			}

			if inp.IsJustPressed(actionUndoPoint) {
				pts := s.line.GetPoints()
				if len(pts) > 0 {
					s.scratchPts = append(s.scratchPts[:0], pts[:len(pts)-1]...)
					s.line.ClearPoints()
					for _, pt := range s.scratchPts {
						s.line.AddPoint(pt)
					}
				}
			}

			if inp.IsJustPressed(actionToggleClosed) {
				s.closed = !s.closed
				s.line.SetIsClosed(s.closed)
			}

			if inp.IsJustPressed(actionCycleJoint) {
				s.jointIdx = (s.jointIdx + 1) % len(jointModes)
				s.line.SetJointMode(jointModes[s.jointIdx])
			}

			if inp.IsJustPressed(actionCycleCap) {
				s.capIdx = (s.capIdx + 1) % len(capModes)
				mode := capModes[s.capIdx]
				s.line.SetCapMode(mode, mode)
			}

			if inp.IsJustPressed(actionToggleSmooth) {
				s.smooth = !s.smooth
				s.line.EnableCatmullRom(s.smooth, 12)
			}

			if inp.IsJustPressed(actionWidthDecrease) {
				s.width = katsu2d.Clamp(s.width-lineStepW, minLineWidth, maxLineWidth)
				s.line.SetWidth(s.width)
			}

			if inp.IsJustPressed(actionWidthIncrease) {
				s.width = katsu2d.Clamp(s.width+lineStepW, minLineWidth, maxLineWidth)
				s.line.SetWidth(s.width)
			}

			if inp.IsJustPressed(actionToggleDebug) {
				s.debug = !s.debug
				s.line.SetDebugDraw(s.debug)
			}

			if inp.IsJustPressed(actionClearPoints) {
				s.line.ClearPoints()
			}

			if inp.IsJustPressed(actionCycleTexMode) {
				s.texModeIdx = (s.texModeIdx + 1) % len(lineTextureModes)
				s.applyTexture()
			}

			if inp.IsJustPressed(actionCyclePattern) {
				s.patternIdx = (s.patternIdx + 1) % len(linePatternNames)
				s.applyTexture()
			}

			if inp.IsJustPressed(actionToggleUVScroll) {
				s.uvScroll = !s.uvScroll
			}
		}
	})

	if s.uvScroll && lineTextureModes[s.texModeIdx] != katsu2d.LineTextureNone {
		s.texOffset -= dt * 1.15
		if s.texOffset < 0 {
			s.texOffset += 1.0
		}
		s.line.SetTextureOffset(s.texOffset)
	}

	s.refreshHUD()
}

// Draw renders the blueprint grids, anti-aliased gradient spline, and control-point handles.
func (s *LineStudioSystem) Draw(w *teishoku.World, rdr *katsu2d.BatchRenderer) {
	rdr.Flush()
	screen := rdr.GetScreen()

	s.minorGrid.Draw(screen, &s.triOpts)
	s.majorGrid.Draw(screen, &s.triOpts)
	s.line.Draw(screen, &s.triOpts)

	pts := s.line.GetPoints()
	if len(pts) == 0 {
		return
	}

	tm := s.tmHandle.Get()
	if tm == nil {
		return
	}

	// Draw subtle control-hull guide segments when Catmull-Rom smoothing is active.
	if s.smooth && len(pts) >= 2 {
		whiteImg := tm.Get(0)
		hullColor := katsu2d.PremultiplyRGBA(0.45, 0.78, 0.98, 0.26)
		hullOffset := katsu2d.V(0, 0.5)
		hullScale := katsu2d.V(1, 1)

		for i := 0; i < len(pts)-1; i++ {
			drawGuideSegment(rdr, pts[i], pts[i+1], hullOffset, hullScale, whiteImg, hullColor)
		}
		if s.closed && len(pts) >= 3 {
			drawGuideSegment(rdr, pts[len(pts)-1], pts[0], hullOffset, hullScale, whiteImg, hullColor)
		}
	}

	handleImg := tm.Get(s.handleTexID)
	handleSizeF := float64(handleTexSize)
	handleSize32 := float32(handleTexSize)
	handleOffset := katsu2d.V(handleSizeF*0.5, handleSizeF*0.5)
	handleScale := katsu2d.V(1, 1)

	startColor := color.RGBA{R: 56, G: 232, B: 255, A: 255}
	midColor := color.RGBA{R: 125, G: 211, B: 252, A: 255}
	endColor := color.RGBA{R: 251, G: 191, B: 36, A: 255}

	for i, pt := range pts {
		clr := midColor
		if i == 0 {
			clr = startColor
		} else if i == len(pts)-1 {
			clr = endColor
		}
		rdr.AddQuad(
			pt,
			handleOffset,
			katsu2d.ZeroVector,
			handleScale,
			0,
			handleImg,
			clr,
			0, 0, handleSize32, handleSize32,
			handleSizeF, handleSizeF,
		)
	}
}

func (s *LineStudioSystem) refreshHUD() {
	if s.hudTextAccess == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}

	txt.Caption = fmt.Sprintf(
		"LINE STUDIO  |  FPS: %.0f  |  Points: %d  |  Width: %.0fpx\n"+
			"Joint [J]: %-5s  |  Cap [C]: %-5s  |  Closed [Space]: %-3s  |  Smooth [S]: %-3s  |  Debug [D]: %s\n"+
			"TexMode [T]: %-7s  |  Pattern [P]: %-15s  |  UV Scroll [U]: %s\n"+
			"LClick: Add Pt  |  RClick: Undo  |  [/]: Width  |  [R]: Clear",
		ebiten.ActualFPS(),
		len(s.line.GetPoints()),
		s.width,
		jointModeName(jointModes[s.jointIdx]),
		capModeName(capModes[s.capIdx]),
		onOff(s.closed),
		onOff(s.smooth),
		onOff(s.debug),
		textureModeName(lineTextureModes[s.texModeIdx]),
		linePatternNames[s.patternIdx],
		onOff(s.uvScroll),
	)
}

func drawGuideSegment(
	rdr *katsu2d.BatchRenderer,
	p1, p2, offset, scale katsu2d.Vector,
	img *ebiten.Image,
	clr color.RGBA,
) {
	diff := p2.Sub(p1)
	length := diff.Length()
	if length <= 1e-3 {
		return
	}
	rdr.AddQuad(
		p1,
		offset,
		katsu2d.ZeroVector,
		scale,
		diff.Angle(),
		img,
		clr,
		0, 0, 1, 1,
		length, 1.0,
	)
}

func isValidCanvasPoint(pos katsu2d.Vector) bool {
	if pos.X < 0 || pos.X > windowWidth || pos.Y < 0 || pos.Y > windowHeight {
		return false
	}
	const margin = 4.0
	if pos.X >= hudX-margin && pos.X <= hudX+hudWidth+margin &&
		pos.Y >= hudY-margin && pos.Y <= hudY+hudHeight+margin {
		return false
	}
	return true
}

func jointModeName(mode katsu2d.LineJointMode) string {
	switch mode {
	case katsu2d.LineJointSharp:
		return "Sharp"
	case katsu2d.LineJointBevel:
		return "Bevel"
	case katsu2d.LineJointRound:
		return "Round"
	default:
		return "Unknown"
	}
}

func capModeName(mode katsu2d.LineCapMode) string {
	switch mode {
	case katsu2d.LineCapNone:
		return "None"
	case katsu2d.LineCapRound:
		return "Round"
	case katsu2d.LineCapBox:
		return "Box"
	default:
		return "Unknown"
	}
}

func textureModeName(mode katsu2d.LineTextureMode) string {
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

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 9, G: 15, B: 28, A: 224})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 56, G: 138, B: 184, A: 230})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: hudX, Y: hudY}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: hudX + 12, Y: hudY + 8}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 224, G: 238, B: 252, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

// Game holds the engine instance for the Vector Blueprint Line Studio example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the HUD overlay layer and interactive blueprint line scene.
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	hudWorld := g.engine.World()
	hudTextEnt := buildHUD(hudWorld, hudWidth, hudHeight)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			windowWidth, windowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	tm := g.engine.TextureManager()
	lineSys := NewLineStudioSystem(hudWorld, hudTextEnt)
	lineSys.handleTexID = tm.LoadFromAssetPacker("textures/handle_dot.png")
	lineSys.patternTexIDs = [3]int{
		tm.LoadFromAssetPacker("textures/line_rope.png"),
		tm.LoadFromAssetPacker("textures/line_circuit.png"),
		tm.LoadFromAssetPacker("textures/line_chevron.png"),
	}
	lineSys.line.SetTexture(tm.Get(lineSys.patternTexIDs[lineSys.patternIdx]))

	sceneLayer := katsu2d.NewLayerSystem(
		windowWidth, windowHeight,
		katsu2d.AddSystem(lineSys),
	)
	lineSys.layer = sceneLayer

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(sceneLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		teishoku.NewBuilder[katsu2d.InputComponent](scene.World()).NewEntityWith(
			katsu2d.NewInputComponent(lineBindings),
		)
	}

	g.engine.AddScene("line", scene)
	g.engine.SwitchScene("line")

	return g
}

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(windowWidth, windowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Vector Blueprint Line Studio"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 13, G: 21, B: 36, A: 255}),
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
