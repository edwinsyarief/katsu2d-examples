package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/edwinsyarief/katsu2d"
	"github.com/edwinsyarief/katsu2d/opensimplex"
	"github.com/edwinsyarief/teishoku"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	WindowWidth  = 960
	WindowHeight = 600

	MapWidth  = 64
	MapHeight = 64
	TileSize  = 32
	ChunkSize = 16

	WorldPixelWidth  = MapWidth * TileSize  // 2048
	WorldPixelHeight = MapHeight * TileSize // 2048

	MinBrushRadius = 1
	MaxBrushRadius = 5
	MinCameraZoom  = 0.5
	MaxCameraZoom  = 2.5

	MapSavePath = "./maps/editor_map.json"
)

// Material IDs registered in the DualGridTileset.
const (
	MatOcean     katsu2d.DualMaterialID = 0
	MatShallows  katsu2d.DualMaterialID = 1
	MatSand      katsu2d.DualMaterialID = 2
	MatMeadow    katsu2d.DualMaterialID = 3
	MatHighlands katsu2d.DualMaterialID = 4
	MatCount                            = 5
)

// Input actions bound exclusively via katsu2d.InputComponent.
const (
	ActionPaint     katsu2d.Action = "paint"
	ActionPick      katsu2d.Action = "pick"
	ActionPanUp     katsu2d.Action = "pan_up"
	ActionPanDown   katsu2d.Action = "pan_down"
	ActionPanLeft   katsu2d.Action = "pan_left"
	ActionPanRight  katsu2d.Action = "pan_right"
	ActionCtrlMod   katsu2d.Action = "ctrl_mod"
	ActionZoomIn    katsu2d.Action = "zoom_in"
	ActionZoomOut   katsu2d.Action = "zoom_out"
	ActionMat1      katsu2d.Action = "mat_1"
	ActionMat2      katsu2d.Action = "mat_2"
	ActionMat3      katsu2d.Action = "mat_3"
	ActionMat4      katsu2d.Action = "mat_4"
	ActionMat5      katsu2d.Action = "mat_5"
	ActionBrushDec  katsu2d.Action = "brush_dec"
	ActionBrushInc  katsu2d.Action = "brush_inc"
	ActionFloodFill katsu2d.Action = "flood_fill"
	ActionCycleGrid katsu2d.Action = "cycle_grid"
	ActionSaveMap   katsu2d.Action = "save_map"
	ActionLoadMap   katsu2d.Action = "load_map"
	ActionResetMap  katsu2d.Action = "reset_map"
)

var editorBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionPaint:     {katsu2d.NewKeyConfig(ebiten.MouseButtonLeft)},
	ActionPick:      {katsu2d.NewKeyConfig(ebiten.MouseButtonRight)},
	ActionPanUp:     {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionPanDown:   {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionPanLeft:   {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionPanRight:  {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionCtrlMod:   {katsu2d.NewKeyConfig(ebiten.KeyControl)},
	ActionZoomIn:    {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionZoomOut:   {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionMat1:      {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionMat2:      {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionMat3:      {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionMat4:      {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionMat5:      {katsu2d.NewKeyConfig(ebiten.Key5)},
	ActionBrushDec:  {katsu2d.NewKeyConfig(ebiten.KeyLeftBracket)},
	ActionBrushInc:  {katsu2d.NewKeyConfig(ebiten.KeyRightBracket)},
	ActionFloodFill: {katsu2d.NewKeyConfig(ebiten.KeyB)},
	ActionCycleGrid: {katsu2d.NewKeyConfig(ebiten.KeyG)},
	ActionSaveMap:   {katsu2d.NewKeyConfig(ebiten.KeyS, ebiten.KeyControl), katsu2d.NewKeyConfig(ebiten.KeyF5)},
	ActionLoadMap:   {katsu2d.NewKeyConfig(ebiten.KeyL)},
	ActionResetMap:  {katsu2d.NewKeyConfig(ebiten.KeyR)},
}

type materialMeta struct {
	id        katsu2d.DualMaterialID
	name      string
	label     string
	swatch    color.RGBA
	maskStyle katsu2d.DualMaskStyle
}

var materialPalette = [MatCount]materialMeta{
	{
		id:        MatOcean,
		name:      "Deep Ocean",
		label:     "[1] Ocean",
		swatch:    color.RGBA{R: 18, G: 58, B: 112, A: 255},
		maskStyle: katsu2d.DualMaskSoft,
	},
	{
		id:        MatShallows,
		name:      "Shallow Water",
		label:     "[2] Shallows",
		swatch:    color.RGBA{R: 44, G: 148, B: 182, A: 255},
		maskStyle: katsu2d.DualMaskSoft,
	},
	{
		id:        MatSand,
		name:      "Golden Sand",
		label:     "[3] Sand",
		swatch:    color.RGBA{R: 230, G: 198, B: 124, A: 255},
		maskStyle: katsu2d.DualMaskSoft,
	},
	{
		id:        MatMeadow,
		name:      "Sunlit Meadow",
		label:     "[4] Meadow",
		swatch:    color.RGBA{R: 88, G: 174, B: 74, A: 255},
		maskStyle: katsu2d.DualMaskOrganic,
	},
	{
		id:        MatHighlands,
		name:      "Highlands",
		label:     "[5] Highlands",
		swatch:    color.RGBA{R: 120, G: 124, B: 118, A: 255},
		maskStyle: katsu2d.DualMaskRocky,
	},
}

const (
	hudCardX = 12.0
	hudCardY = 12.0
	hudCardW = 596.0
	hudCardH = 94.0

	paletteBarX      = 100.0
	paletteBarY      = 534.0
	paletteBarW      = 760.0
	paletteBarH      = 54.0
	paletteSlotW     = 144.0
	paletteSlotH     = 38.0
	paletteSlotGap   = 6.0
	paletteSlotStart = paletteBarX + 8.0
	paletteSlotY     = paletteBarY + 8.0
)

type hudWidgets struct {
	world       *teishoku.World
	textEnt     teishoku.Entity
	textAccess  *teishoku.Builder[katsu2d.TextComponent]
	slotShapes  [MatCount]*katsu2d.RectangleShape
	slotRects   [MatCount]katsu2d.Rectangle
	cardRect    katsu2d.Rectangle
	paletteRect katsu2d.Rectangle
	activeSlot  katsu2d.DualMaterialID
}

func buildEditorHUD(world *teishoku.World) *hudWidgets {
	shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world)
	textBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world)

	// Top-left sleek rounded HUD card.
	card := katsu2d.NewRectangleShape(hudCardW, hudCardH, color.RGBA{R: 10, G: 15, B: 24, A: 218})
	card.SetCornerRadius(8, 8, 8, 8)
	card.SetStroke(1.5, color.RGBA{R: 68, G: 112, B: 152, A: 225})
	ct := katsu2d.NewTransformComponent()
	ct.Position = katsu2d.Point{X: hudCardX, Y: hudCardY}
	ct.Z = 0
	shapeBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(card))

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: hudCardX + 12, Y: hudCardY + 8}
	tt.Z = 1
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 232, G: 240, B: 250, A: 255})
	txt.LineSpacing = 17
	textEnt := textBuilder.NewEntityWith(tt, txt)

	// Bottom material palette bar.
	bar := katsu2d.NewRectangleShape(paletteBarW, paletteBarH, color.RGBA{R: 10, G: 15, B: 24, A: 224})
	bar.SetCornerRadius(10, 10, 10, 10)
	bar.SetStroke(1.5, color.RGBA{R: 68, G: 112, B: 152, A: 225})
	bt := katsu2d.NewTransformComponent()
	bt.Position = katsu2d.Point{X: paletteBarX, Y: paletteBarY}
	bt.Z = 0
	shapeBuilder.NewEntityWith(bt, katsu2d.NewShapeComponent(bar))

	w := &hudWidgets{
		world:       world,
		textEnt:     textEnt,
		textAccess:  teishoku.NewBuilder[katsu2d.TextComponent](world),
		cardRect:    katsu2d.NewRectangle(hudCardX, hudCardY, hudCardW, hudCardH),
		paletteRect: katsu2d.NewRectangle(paletteBarX, paletteBarY, paletteBarW, paletteBarH),
		activeSlot:  MatMeadow,
	}

	for i := range materialPalette {
		meta := materialPalette[i]
		sx := paletteSlotStart + float64(i)*(paletteSlotW+paletteSlotGap)
		sy := paletteSlotY
		w.slotRects[i] = katsu2d.NewRectangle(sx, sy, paletteSlotW, paletteSlotH)

		slot := katsu2d.NewRectangleShape(paletteSlotW, paletteSlotH, color.RGBA{R: 18, G: 26, B: 38, A: 210})
		slot.SetCornerRadius(6, 6, 6, 6)
		slot.SetStroke(1.0, color.RGBA{R: 54, G: 76, B: 102, A: 190})
		st := katsu2d.NewTransformComponent()
		st.Position = katsu2d.Point{X: sx, Y: sy}
		st.Z = 1
		shapeBuilder.NewEntityWith(st, katsu2d.NewShapeComponent(slot))
		w.slotShapes[i] = slot

		swatch := katsu2d.NewRectangleShape(22, 22, meta.swatch)
		swatch.SetCornerRadius(4, 4, 4, 4)
		swatch.SetStroke(1.0, color.RGBA{R: 228, G: 236, B: 248, A: 210})
		wt := katsu2d.NewTransformComponent()
		wt.Position = katsu2d.Point{X: sx + 8, Y: sy + 8}
		wt.Z = 2
		shapeBuilder.NewEntityWith(wt, katsu2d.NewShapeComponent(swatch))

		lt := katsu2d.NewTransformComponent()
		lt.Position = katsu2d.Point{X: sx + 36, Y: sy + 13}
		lt.Z = 2
		ltxt := katsu2d.NewTextComponent(meta.label, 0, 11.5, color.RGBA{R: 230, G: 238, B: 248, A: 255})
		textBuilder.NewEntityWith(lt, ltxt)
	}

	w.setActiveMaterial(MatMeadow)
	return w
}

func (h *hudWidgets) setActiveMaterial(id katsu2d.DualMaterialID) {
	if int(id) >= MatCount {
		return
	}
	h.activeSlot = id
	for i := range h.slotShapes {
		slot := h.slotShapes[i]
		if slot == nil {
			continue
		}
		if katsu2d.DualMaterialID(i) == id {
			fill := color.RGBA{R: 34, G: 52, B: 76, A: 240}
			slot.SetColor(fill, fill, fill, fill)
			slot.SetStroke(2.0, color.RGBA{R: 255, G: 224, B: 102, A: 255})
		} else {
			fill := color.RGBA{R: 18, G: 26, B: 38, A: 210}
			slot.SetColor(fill, fill, fill, fill)
			slot.SetStroke(1.0, color.RGBA{R: 54, G: 76, B: 102, A: 190})
		}
	}
}

func (h *hudWidgets) isOverUI(pos katsu2d.Vector) bool {
	return h.cardRect.Contains(pos) || h.paletteRect.Contains(pos)
}

func (h *hudWidgets) hitPaletteSlot(pos katsu2d.Vector) (katsu2d.DualMaterialID, bool) {
	for i := range h.slotRects {
		if h.slotRects[i].Contains(pos) {
			return katsu2d.DualMaterialID(i), true
		}
	}
	return 0, false
}

// EditorDemoSystem handles tile painting, flood fill, eyedropper, camera controls,
// map serialization, debug overlays, and live HUD updates via InputComponent.
type EditorDemoSystem struct {
	inputFilter     *teishoku.Filter[katsu2d.InputComponent]
	camFilter       *teishoku.Filter[katsu2d.CameraComponent]
	dgFilter        *teishoku.Filter[katsu2d.DualGridComponent]
	activeCamHandle teishoku.ResourceHandle[katsu2d.ActiveCamera]

	dgSys    *katsu2d.DualGridSystem
	hudLayer *katsu2d.LayerSystem
	hud      *hudWidgets

	stagingImages []*ebiten.Image
	frameCount    uint64

	activeMat   katsu2d.DualMaterialID
	brushRadius int
	gridMode    int
	targetZoom  float64
	panVel      katsu2d.Vector

	statusText  string
	statusTimer float64
	initialized bool
}

// NewEditorDemoSystem creates an EditorDemoSystem wired to the HUD layer and DualGridSystem.
func NewEditorDemoSystem(
	dgSys *katsu2d.DualGridSystem,
	hudLayer *katsu2d.LayerSystem,
	hud *hudWidgets,
	stagingImages []*ebiten.Image,
) *EditorDemoSystem {
	return &EditorDemoSystem{
		dgSys:         dgSys,
		hudLayer:      hudLayer,
		hud:           hud,
		stagingImages: stagingImages,
		activeMat:     MatMeadow,
		brushRadius:   2,
		gridMode:      0,
		targetZoom:    1.0,
		statusText:    "Ready - Paint terrain or press [G] for grid",
		statusTimer:   4.0,
	}
}

// Initialize caches ECS filters once.
func (s *EditorDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.camFilter = teishoku.NewFilter[katsu2d.CameraComponent](w)
	s.dgFilter = teishoku.NewFilter[katsu2d.DualGridComponent](w)
	s.activeCamHandle = teishoku.UseResource[katsu2d.ActiveCamera](w.Resources())
	s.initialized = true
}

func (s *EditorDemoSystem) setStatus(msg string) {
	s.statusText = msg
	s.statusTimer = 3.5
}

func (s *EditorDemoSystem) releaseStaging() {
	if len(s.stagingImages) == 0 {
		return
	}
	for i, img := range s.stagingImages {
		if img != nil {
			img.Deallocate()
			s.stagingImages[i] = nil
		}
	}
	s.stagingImages = s.stagingImages[:0]
}

// Update processes InputComponent actions, camera movement, map editing, and HUD status.
func (s *EditorDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	// Deallocate procedural staging textures after the first frame flush.
	if s.frameCount > 0 && len(s.stagingImages) > 0 {
		s.releaseStaging()
	}
	s.frameCount++

	if s.statusTimer > 0 {
		s.statusTimer -= dt
		if s.statusTimer <= 0 {
			s.statusTimer = 0
			s.statusText = ""
		}
	}

	var inp *katsu2d.InputComponent
	iq := s.inputFilter.Query()
	for iq.Next() {
		inp = iq.Get()
		break
	}

	var cam *katsu2d.CameraComponent
	cq := s.camFilter.Query()
	for cq.Next() {
		cam = cq.Get()
		break
	}

	var dgComp *katsu2d.DualGridComponent
	dq := s.dgFilter.Query()
	for dq.Next() {
		dgComp = dq.Get()
		break
	}

	if inp != nil {
		s.handleKeyboardActions(inp, dgComp)
		s.handleCameraInput(inp, cam, dt)
	}

	hoveredText := "Outside"
	if dgComp != nil && dgComp.Map != nil {
		if !s.activeCamHandle.Has() {
			s.activeCamHandle = teishoku.UseResource[katsu2d.ActiveCamera](w.Resources())
		}
		ac := s.activeCamHandle.Get()
		if (ac != nil && ac.HasCamera) || cam != nil {
			cx, cy := ebiten.CursorPosition()
			screenPos := katsu2d.V(float64(cx), float64(cy))
			hudPos := screenPos
			if s.hudLayer != nil {
				hudPos = s.hudLayer.ScreenToCanvas(screenPos.X, screenPos.Y)
			}
			overUI := s.hud != nil && s.hud.isOverUI(hudPos)

			if overUI && inp != nil && inp.IsJustPressed(ActionPaint) {
				if matID, ok := s.hud.hitPaletteSlot(hudPos); ok {
					s.selectMaterial(matID)
				}
			}

			var worldPos katsu2d.Vector
			if ac != nil && ac.HasCamera {
				worldPos = ac.ScreenToWorld(screenPos)
			} else {
				worldPos = cam.ScreenToWorld(screenPos)
			}
			tx, ty := dgComp.Map.WorldToTile(worldPos.X, worldPos.Y)
			inBounds := tx >= 0 && ty >= 0 && tx < dgComp.Map.Width() && ty < dgComp.Map.Height()

			if !overUI && inBounds {
				dgComp.HasHover = true
				dgComp.HoverX = tx
				dgComp.HoverY = ty
				curMat := dgComp.Map.TileAt(tx, ty)
				hoveredText = fmt.Sprintf("(%d, %d) %s", tx, ty, materialName(curMat))

				if inp != nil {
					if inp.IsPressed(ActionPaint) {
						dgComp.Map.PaintBrush(tx, ty, s.brushRadius, s.activeMat)
					}
					if inp.IsJustPressed(ActionPick) {
						s.selectMaterial(curMat)
						s.setStatus(fmt.Sprintf("Picked %s", materialName(curMat)))
					}
					if inp.IsJustPressed(ActionFloodFill) {
						filled := dgComp.Map.FloodFill(tx, ty, s.activeMat)
						if filled > 0 {
							s.setStatus(fmt.Sprintf("Flood filled %d tiles with %s", filled, materialName(s.activeMat)))
						}
					}
				}
			} else {
				dgComp.HasHover = false
			}
		}
	}

	s.refreshHUD(cam, hoveredText)
}

func (s *EditorDemoSystem) selectMaterial(id katsu2d.DualMaterialID) {
	if int(id) >= MatCount {
		return
	}
	s.activeMat = id
	if s.hud != nil {
		s.hud.setActiveMaterial(id)
	}
}

func (s *EditorDemoSystem) handleKeyboardActions(inp *katsu2d.InputComponent, dgComp *katsu2d.DualGridComponent) {
	matActions := [MatCount]katsu2d.Action{ActionMat1, ActionMat2, ActionMat3, ActionMat4, ActionMat5}
	for i, act := range matActions {
		if inp.IsJustPressed(act) {
			s.selectMaterial(katsu2d.DualMaterialID(i))
		}
	}

	if inp.IsJustPressed(ActionBrushDec) && s.brushRadius > MinBrushRadius {
		s.brushRadius--
	}
	if inp.IsJustPressed(ActionBrushInc) && s.brushRadius < MaxBrushRadius {
		s.brushRadius++
	}

	if inp.IsJustPressed(ActionCycleGrid) && dgComp != nil {
		s.gridMode = (s.gridMode + 1) % 3
		dgComp.ShowLogicalGrid = s.gridMode >= 1
		dgComp.ShowDualCorners = s.gridMode == 2
	}

	if dgComp == nil || dgComp.Map == nil {
		return
	}

	if inp.IsJustPressed(ActionSaveMap) {
		if err := dgComp.Map.SaveJSON(MapSavePath); err != nil {
			s.setStatus(fmt.Sprintf("Save failed: %v", err))
		} else {
			s.setStatus("Saved map to " + MapSavePath)
		}
	}

	if inp.IsJustPressed(ActionLoadMap) {
		if err := dgComp.Map.LoadJSON(MapSavePath); err != nil {
			s.setStatus("Load failed: no saved map yet")
		} else {
			s.setStatus("Loaded map from " + MapSavePath)
		}
	}

	if inp.IsJustPressed(ActionResetMap) {
		populateArchipelago(dgComp.Map)
		s.setStatus("Reset map to starter archipelago")
	}
}

func (s *EditorDemoSystem) handleCameraInput(inp *katsu2d.InputComponent, cam *katsu2d.CameraComponent, dt float64) {
	if cam == nil {
		return
	}

	var dir katsu2d.Vector
	if inp.IsPressed(ActionPanUp) {
		dir.Y -= 1
	}
	if inp.IsPressed(ActionPanDown) && !inp.IsPressed(ActionCtrlMod) {
		dir.Y += 1
	}
	if inp.IsPressed(ActionPanLeft) {
		dir.X -= 1
	}
	if inp.IsPressed(ActionPanRight) {
		dir.X += 1
	}

	const panSpeed = 520.0
	var desiredVel katsu2d.Vector
	if !dir.IsZero() {
		desiredVel = dir.Normalize().ScaleF(panSpeed / math.Max(MinCameraZoom, cam.Zoom))
	}

	alpha := 1.0 - math.Exp(-14.0*dt)
	s.panVel = s.panVel.Lerp(desiredVel, alpha)
	if s.panVel.LengthSquared() < 0.25 && dir.IsZero() {
		s.panVel = katsu2d.ZeroVector
	}
	if !s.panVel.IsZero() {
		cam.Pan(s.panVel.ScaleF(dt))
	}

	zoomDelta := 0.0
	if inp.IsJustPressed(ActionZoomIn) {
		zoomDelta += 0.25
	}
	if inp.IsJustPressed(ActionZoomOut) {
		zoomDelta -= 0.25
	}
	if inp.MouseWheelY != 0 {
		zoomDelta += inp.MouseWheelY * 0.15
	}
	if zoomDelta != 0 {
		s.targetZoom = katsu2d.Clamp(s.targetZoom+zoomDelta, cam.MinZoom, cam.MaxZoom)
		cam.ZoomTo(s.targetZoom, 0.20, katsu2d.CubicOut)
	}
}

func (s *EditorDemoSystem) refreshHUD(cam *katsu2d.CameraComponent, hoveredText string) {
	if s.hud == nil || s.hud.textAccess == nil {
		return
	}
	txt := s.hud.textAccess.Get(s.hud.textEnt)
	if txt == nil {
		return
	}

	zoom := s.targetZoom
	if cam != nil {
		zoom = cam.Zoom
	}
	chunks := 0
	if s.dgSys != nil {
		chunks = s.dgSys.Stats().LoadedChunks
	}

	gridLabel := "Off"
	switch s.gridMode {
	case 1:
		gridLabel = "Logical Grid"
	case 2:
		gridLabel = "Grid + Corners"
	}

	line4 := "WASD/Arrows: Pan  |  Q/E/Wheel: Zoom  |  1-5 / Click Bar: Material"
	if s.statusText != "" {
		line4 = "Status: " + s.statusText
	}

	txt.Caption = fmt.Sprintf(
		"DUAL-GRID MAP EDITOR  |  FPS: %.0f  |  Zoom: %.2fx  |  Active Chunks: %d\n"+
			"Brush [1-5 / [/]]: %s (r=%d)  |  Tile: %s  |  Grid [G]: %s\n"+
			"LClick: Paint  |  RClick: Pick  |  [B] Flood Fill  |  [Ctrl+S/L] Save/Load  |  [R] Reset\n"+
			"%s",
		ebiten.ActualFPS(),
		zoom,
		chunks,
		materialName(s.activeMat),
		s.brushRadius,
		hoveredText,
		gridLabel,
		line4,
	)
}

func materialName(id katsu2d.DualMaterialID) string {
	if int(id) < MatCount {
		return materialPalette[id].name
	}
	return "Unknown"
}

// buildProceduralTileset generates 5 crisp 32x32 pixel-art terrain textures using
// WritePixels RGBA buffers and registers them with built-in dual-grid masks.
func buildProceduralTileset() (*katsu2d.DualGridTileset, []*ebiten.Image) {
	tileset := katsu2d.NewDualGridTileset(TileSize)

	softMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskSoft)
	organicMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskOrganic)
	rockyMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskRocky)
	staging := []*ebiten.Image{softMask, organicMask, rockyMask}

	masksByStyle := map[katsu2d.DualMaskStyle]*ebiten.Image{
		katsu2d.DualMaskSoft:    softMask,
		katsu2d.DualMaskOrganic: organicMask,
		katsu2d.DualMaskRocky:   rockyMask,
	}

	for i := range materialPalette {
		meta := materialPalette[i]
		texImg := makeTerrainTexture(meta.id)
		tileset.AddMaterialWithMask(
			meta.name,
			texImg,
			masksByStyle[meta.maskStyle],
			katsu2d.WithDualMaterialColor(meta.swatch),
		)
		staging = append(staging, texImg)
	}

	tileset.BuildAtlas()
	return tileset, staging
}

func makeTerrainTexture(mat katsu2d.DualMaterialID) *ebiten.Image {
	pixels := make([]byte, TileSize*TileSize*4)

	for py := range TileSize {
		for px := range TileSize {
			var c color.RGBA
			switch mat {
			case MatOcean:
				c = sampleOceanPixel(px, py)
			case MatShallows:
				c = sampleShallowsPixel(px, py)
			case MatSand:
				c = sampleSandPixel(px, py)
			case MatMeadow:
				c = sampleMeadowPixel(px, py)
			case MatHighlands:
				c = sampleHighlandsPixel(px, py)
			}
			idx := (py*TileSize + px) * 4
			pixels[idx] = c.R
			pixels[idx+1] = c.G
			pixels[idx+2] = c.B
			pixels[idx+3] = 255
		}
	}

	img := ebiten.NewImage(TileSize, TileSize)
	img.WritePixels(pixels)
	return img
}

func pixelHash(x, y, salt uint32) uint32 {
	h := (x&31)*374761393 + (y&31)*668265263 + salt*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

func sampleOceanPixel(px, py int) color.RGBA {
	u := float64(px) / float64(TileSize)
	v := float64(py) / float64(TileSize)
	wave := math.Sin(2*math.Pi*(u*2.0+v*1.0))*0.5 + math.Cos(2*math.Pi*(v*3.0-u*1.0))*0.5
	h := pixelHash(uint32(px), uint32(py), 11) & 0xFF

	switch {
	case wave > 0.72 && (px+py)%4 == 0:
		return color.RGBA{R: 48, G: 108, B: 170, A: 255}
	case wave > 0.42:
		return color.RGBA{R: 28, G: 78, B: 136, A: 255}
	case wave < -0.48 || h < 28:
		return color.RGBA{R: 13, G: 44, B: 92, A: 255}
	default:
		return color.RGBA{R: 18, G: 58, B: 112, A: 255}
	}
}

func sampleShallowsPixel(px, py int) color.RGBA {
	u := float64(px) / float64(TileSize)
	v := float64(py) / float64(TileSize)
	caustic := math.Sin(2*math.Pi*(u*3.0+v*2.0)) * math.Cos(2*math.Pi*(u*2.0-v*3.0))
	h := pixelHash(uint32(px), uint32(py), 23) & 0xFF

	switch {
	case caustic > 0.56:
		return color.RGBA{R: 98, G: 198, B: 222, A: 255}
	case caustic > 0.22:
		return color.RGBA{R: 64, G: 172, B: 202, A: 255}
	case caustic < -0.40 || h < 22:
		return color.RGBA{R: 34, G: 126, B: 162, A: 255}
	default:
		return color.RGBA{R: 44, G: 148, B: 182, A: 255}
	}
}

func sampleSandPixel(px, py int) color.RGBA {
	u := float64(px) / float64(TileSize)
	v := float64(py) / float64(TileSize)
	dune := math.Sin(2*math.Pi*(u*2.0+v*3.0) + 0.6*math.Cos(2*math.Pi*u*2.0))
	h := pixelHash(uint32(px), uint32(py), 37) & 0xFF

	switch {
	case h < 10:
		return color.RGBA{R: 190, G: 152, B: 88, A: 255}
	case h > 246:
		return color.RGBA{R: 248, G: 226, B: 172, A: 255}
	case dune > 0.45:
		return color.RGBA{R: 240, G: 210, B: 142, A: 255}
	case dune < -0.45:
		return color.RGBA{R: 214, G: 178, B: 104, A: 255}
	default:
		return color.RGBA{R: 230, G: 198, B: 124, A: 255}
	}
}

func sampleMeadowPixel(px, py int) color.RGBA {
	h := pixelHash(uint32(px), uint32(py), 53) & 0xFF
	hAbove := pixelHash(uint32(px), uint32((py+1)&31), 53) & 0xFF

	// Occasional tiny pixel wildflowers / clover flecks.
	if h == 254 {
		return color.RGBA{R: 248, G: 238, B: 152, A: 255}
	}
	if h == 253 {
		return color.RGBA{R: 238, G: 158, B: 172, A: 255}
	}
	// Crisp 2px vertical grass blade tufts.
	if h > 218 {
		return color.RGBA{R: 118, G: 200, B: 88, A: 255}
	}
	if hAbove > 218 {
		return color.RGBA{R: 66, G: 142, B: 56, A: 255}
	}
	if h < 34 {
		return color.RGBA{R: 74, G: 156, B: 64, A: 255}
	}
	return color.RGBA{R: 88, G: 174, B: 74, A: 255}
}

func sampleHighlandsPixel(px, py int) color.RGBA {
	// Periodic faceted stone cobble/slab grid.
	cellX := px / 8
	cellY := py / 8
	lx := px % 8
	ly := py % 8
	if cellY%2 == 1 {
		shifted := (px + 4) % 32
		cellX = shifted / 8
		lx = shifted % 8
	}

	cellHash := pixelHash(uint32(cellX), uint32(cellY), 71) & 0xFF
	pxHash := pixelHash(uint32(px), uint32(py), 89) & 0xFF

	// Dark stone crevices along slab edges.
	if lx == 0 || ly == 0 {
		return color.RGBA{R: 72, G: 76, B: 82, A: 255}
	}
	// Mossy highland patches on top edges of select stones.
	if cellHash > 170 && ly <= 2 && pxHash > 55 {
		if ly == 1 {
			return color.RGBA{R: 104, G: 164, B: 78, A: 255}
		}
		return color.RGBA{R: 80, G: 136, B: 64, A: 255}
	}
	// Highlight bevel along top-left stone face.
	if lx == 1 || ly == 1 {
		return color.RGBA{R: 148, G: 152, B: 154, A: 255}
	}
	// Subtle rock grain.
	if pxHash < 36 {
		return color.RGBA{R: 98, G: 102, B: 106, A: 255}
	}
	if cellHash < 85 {
		return color.RGBA{R: 108, G: 112, B: 116, A: 255}
	}
	return color.RGBA{R: 124, G: 128, B: 124, A: 255}
}

// populateArchipelago fills m with a procedural 64x64 island archipelago using
// opensimplex.NewNormalized(2026).
func populateArchipelago(m *katsu2d.DualGridMap) {
	if m == nil {
		return
	}
	noise := opensimplex.NewNormalized(2026)

	w := m.Width()
	h := m.Height()
	cx := float64(w) * 0.5
	cy := float64(h) * 0.5
	invHalfW := 1.0 / cx
	invHalfH := 1.0 / cy

	for ty := range h {
		dy := (float64(ty) - cy) * invHalfH
		for tx := range w {
			dx := (float64(tx) - cx) * invHalfW
			fx := float64(tx)
			fy := float64(ty)

			// Multi-octave normalized OpenSimplex elevation.
			n1 := noise.Eval2(fx*0.055, fy*0.055)
			n2 := noise.Eval2(fx*0.12+19.3, fy*0.12-7.1)
			n3 := noise.Eval2(fx*0.24-41.7, fy*0.24+13.9)
			fbm := n1*0.60 + n2*0.28 + n3*0.12

			// Main central island + subtle coastal archipelago lobes.
			dist := math.Hypot(dx, dy)
			lobe := 0.14 * math.Sin(math.Atan2(dy, dx)*3.0+0.7) * dist
			falloff := max(0.0, dist+lobe-0.28) * 0.72
			elev := fbm + 0.18 - falloff

			var mat katsu2d.DualMaterialID
			switch {
			case elev < 0.36:
				mat = MatOcean
			case elev < 0.45:
				mat = MatShallows
			case elev < 0.52:
				mat = MatSand
			case elev < 0.67:
				mat = MatMeadow
			default:
				mat = MatHighlands
			}
			m.SetTile(tx, ty, mat)
		}
	}
	m.MarkAllDirty()
}

// Game owns the engine, procedural dual-grid tileset, overlay HUD layer, and scene systems.
type Game struct {
	engine   *katsu2d.Engine
	tileset  *katsu2d.DualGridTileset
	dgSys    *katsu2d.DualGridSystem
	hudLayer *katsu2d.LayerSystem
	demoSys  *EditorDemoSystem
}

// NewGame initializes the window, HUD overlay, procedural tileset, archipelago map,
// and interactive map editor scene.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Dual-Grid Top-Down Map Editor"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 12, G: 20, B: 34, A: 255}),
	)

	hudWorld := g.engine.World()
	hud := buildEditorHUD(hudWorld)
	g.hudLayer = katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.IgnoreCamera(true),
		katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
		katsu2d.AddSystem(katsu2d.NewTextSystem()),
	)
	g.engine.AddOverlaySystem(g.hudLayer)

	var staging []*ebiten.Image
	g.tileset, staging = buildProceduralTileset()
	g.dgSys = katsu2d.NewDualGridSystem(
		katsu2d.WithDualGridLoadMargin(1),
		katsu2d.WithDualGridUnloadMargin(2),
		katsu2d.WithDualGridMaxPooledImages(64),
	)
	g.demoSys = NewEditorDemoSystem(g.dgSys, g.hudLayer, hud, staging)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(g.demoSys)
	scene.AddSystem(katsu2d.NewCameraSystem())
	scene.AddSystem(g.dgSys)

	scene.OnEnter = func(_ *katsu2d.Engine) {
		w := scene.World()

		dgMap := katsu2d.NewDualGridMap(
			MapWidth, MapHeight, TileSize, MatOcean,
			katsu2d.WithDualGridChunkSize(ChunkSize),
		)
		populateArchipelago(dgMap)

		teishoku.NewBuilder[katsu2d.DualGridComponent](w).NewEntityWith(
			katsu2d.NewDualGridComponent(dgMap, g.tileset),
		)

		teishoku.NewBuilder[katsu2d.InputComponent](w).NewEntityWith(
			katsu2d.NewInputComponent(editorBindings),
		)

		worldBounds := katsu2d.NewRectangle(0, 0, WorldPixelWidth, WorldPixelHeight)
		cam := katsu2d.NewCameraComponent(
			WindowWidth, WindowHeight,
			katsu2d.WithCameraPosition(katsu2d.V(WorldPixelWidth*0.5, WorldPixelHeight*0.5)),
			katsu2d.WithCameraZoom(1.0),
			katsu2d.WithCameraZoomLimits(MinCameraZoom, MaxCameraZoom),
			katsu2d.WithCameraBounds(worldBounds),
			katsu2d.WithCameraPixelSnap(true),
		)
		teishoku.NewBuilder[katsu2d.CameraComponent](w).NewEntityWith(*cam)
	}

	g.engine.AddScene("editor", scene)
	g.engine.SwitchScene("editor")

	return g
}

// Dispose releases GPU tileset atlases, dual-grid chunk pools, HUD buffers, and engine resources.
func (g *Game) Dispose() {
	if g.demoSys != nil {
		g.demoSys.releaseStaging()
	}
	if g.tileset != nil {
		g.tileset.Dispose()
	}
	if g.dgSys != nil {
		g.dgSys.Dispose()
	}
	if g.hudLayer != nil {
		g.hudLayer.Dispose()
	}
	if g.engine != nil {
		g.engine.Dispose()
	}
}

func main() {
	game := NewGame()
	defer game.Dispose()

	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
