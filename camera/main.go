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
	WorldWidth   = 1600
	WorldHeight  = 1200
	TileSize     = 100
	PlayerSize   = 24
	MarkerSize   = 20

	PlayerTag = "player"
	MarkerTag = "marker"
)

const (
	ActionMoveUp      katsu2d.Action = "move_up"
	ActionMoveDown    katsu2d.Action = "move_down"
	ActionMoveLeft    katsu2d.Action = "move_left"
	ActionMoveRight   katsu2d.Action = "move_right"
	ActionModeSmooth  katsu2d.Action = "mode_smooth"
	ActionModeSpring  katsu2d.Action = "mode_spring"
	ActionModeDeadZ   katsu2d.Action = "mode_deadzone"
	ActionModeInstant katsu2d.Action = "mode_instant"
	ActionZoomIn      katsu2d.Action = "zoom_in"
	ActionZoomOut     katsu2d.Action = "zoom_out"
	ActionRotLeft     katsu2d.Action = "rot_left"
	ActionRotRight    katsu2d.Action = "rot_right"
	ActionResetView   katsu2d.Action = "reset_view"
	ActionShake       katsu2d.Action = "shake"
	ActionBump        katsu2d.Action = "bump"
	ActionToggleBound katsu2d.Action = "toggle_bounds"
	ActionPickWorld   katsu2d.Action = "pick_world"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionMoveUp:      {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionMoveDown:    {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionMoveLeft:    {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionMoveRight:   {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionModeSmooth:  {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionModeSpring:  {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionModeDeadZ:   {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionModeInstant: {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionZoomIn:      {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionZoomOut:     {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionRotLeft:     {katsu2d.NewKeyConfig(ebiten.KeyZ)},
	ActionRotRight:    {katsu2d.NewKeyConfig(ebiten.KeyC)},
	ActionResetView:   {katsu2d.NewKeyConfig(ebiten.KeyR)},
	ActionShake:       {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionBump:        {katsu2d.NewKeyConfig(ebiten.KeyF)},
	ActionToggleBound: {katsu2d.NewKeyConfig(ebiten.KeyL)},
	ActionPickWorld:   {katsu2d.NewKeyConfig(ebiten.MouseButtonLeft)},
}

// CameraDemoSystem handles player movement, camera hotkeys via InputComponent,
// click-to-world picking, viewport resizing, and live HUD text updates.
type CameraDemoSystem struct {
	playerFilter    *teishoku.Filter3[katsu2d.TransformComponent, katsu2d.TagComponent, katsu2d.InputComponent]
	markerFilter    *teishoku.Filter2[katsu2d.TransformComponent, katsu2d.TagComponent]
	camFilter       *teishoku.Filter[katsu2d.CameraComponent]
	activeCamHandle teishoku.ResourceHandle[katsu2d.ActiveCamera]

	hudWorld     *teishoku.World
	hudTextEnt   teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	worldBounds      katsu2d.Rectangle
	lastDir          katsu2d.Vector
	targetZoom       float64
	targetRot        float64
	pendingW         int
	pendingH         int
	hasPendingResize bool
	initialized      bool
}

// NewCameraDemoSystem creates a CameraDemoSystem bound to the given world bounds and overlay HUD text entity.
func NewCameraDemoSystem(bounds katsu2d.Rectangle, hudWorld *teishoku.World, hudTextEnt teishoku.Entity) *CameraDemoSystem {
	return &CameraDemoSystem{
		hudWorld:    hudWorld,
		hudTextEnt:  hudTextEnt,
		worldBounds: bounds,
		lastDir:     katsu2d.V(1, 0),
		targetZoom:  1.0,
	}
}

// Initialize caches ECS filters, resource handles, and subscribes to layout changes.
func (s *CameraDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.playerFilter = teishoku.NewFilter3[katsu2d.TransformComponent, katsu2d.TagComponent, katsu2d.InputComponent](w)
	s.markerFilter = teishoku.NewFilter2[katsu2d.TransformComponent, katsu2d.TagComponent](w)
	s.camFilter = teishoku.NewFilter[katsu2d.CameraComponent](w)
	s.activeCamHandle = teishoku.UseResource[katsu2d.ActiveCamera](w.Resources())
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}

	if info := katsu2d.GetHiResDisplayInfo(w); info != nil && info.Width > 0 && info.Height > 0 {
		s.pendingW = info.Width
		s.pendingH = info.Height
		s.hasPendingResize = true
	}
	katsu2d.Subscribe(w, s.onLayoutChanged)
	s.initialized = true
}

func (s *CameraDemoSystem) onLayoutChanged(evt katsu2d.EngineLayoutChangedEvent) {
	if evt.Width > 0 && evt.Height > 0 {
		s.pendingW = evt.Width
		s.pendingH = evt.Height
		s.hasPendingResize = true
	}
}

// Update advances player movement, processes InputComponent camera actions, and refreshes HUD text.
func (s *CameraDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	const speed = 260.0
	const margin = 16.0

	var inpSnapshot *katsu2d.InputComponent
	s.playerFilter.EachChunk(func(transforms []katsu2d.TransformComponent, tags []katsu2d.TagComponent, inputs []katsu2d.InputComponent) {
		for i := range tags {
			if tags[i].Tag != PlayerTag {
				continue
			}

			inp := &inputs[i]
			inpSnapshot = inp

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
				dir := vel.Normalize()
				s.lastDir = dir
				delta := dir.ScaleF(speed * dt)
				transforms[i].Position.X = katsu2d.Clamp(
					transforms[i].Position.X+delta.X,
					margin,
					WorldWidth-margin-PlayerSize,
				)
				transforms[i].Position.Y = katsu2d.Clamp(
					transforms[i].Position.Y+delta.Y,
					margin,
					WorldHeight-margin-PlayerSize,
				)
			}
		}
	})

	var pickedWorldPos katsu2d.Vector
	hasPick := false
	modeName := "Smooth"
	clampBounds := true

	chunks := s.camFilter.Chunks()
	for chunks.Next() {
		cams := chunks.Get()
		for i := range cams {
			cam := &cams[i]

			if s.hasPendingResize {
				cam.SetViewportSize(float64(s.pendingW), float64(s.pendingH))
			}

			if inpSnapshot != nil {
				if inpSnapshot.IsJustPressed(ActionModeSmooth) {
					cam.FollowMode = katsu2d.CameraFollowSmooth
				} else if inpSnapshot.IsJustPressed(ActionModeSpring) {
					cam.FollowMode = katsu2d.CameraFollowSpring
				} else if inpSnapshot.IsJustPressed(ActionModeDeadZ) {
					cam.FollowMode = katsu2d.CameraFollowDeadZone
				} else if inpSnapshot.IsJustPressed(ActionModeInstant) {
					cam.FollowMode = katsu2d.CameraFollowInstant
				}

				zoomDelta := 0.0
				if inpSnapshot.IsJustPressed(ActionZoomIn) {
					zoomDelta += 0.2
				}
				if inpSnapshot.IsJustPressed(ActionZoomOut) {
					zoomDelta -= 0.2
				}
				if inpSnapshot.MouseWheelY != 0 {
					zoomDelta += inpSnapshot.MouseWheelY * 0.15
				}
				if zoomDelta != 0 {
					s.targetZoom = katsu2d.Clamp(s.targetZoom+zoomDelta, cam.MinZoom, cam.MaxZoom)
					cam.ZoomTo(s.targetZoom, 0.25, katsu2d.CubicOut)
				}

				rotDelta := 0.0
				if inpSnapshot.IsJustPressed(ActionRotLeft) {
					rotDelta -= math.Pi / 12.0
				}
				if inpSnapshot.IsJustPressed(ActionRotRight) {
					rotDelta += math.Pi / 12.0
				}
				if rotDelta != 0 {
					s.targetRot += rotDelta
					cam.RotateTo(s.targetRot, 0.28, katsu2d.CubicOut)
				}

				if inpSnapshot.IsJustPressed(ActionResetView) {
					s.targetZoom = 1.0
					s.targetRot = 0.0
					cam.ZoomTo(s.targetZoom, 0.30, katsu2d.CubicOut)
					cam.RotateTo(s.targetRot, 0.30, katsu2d.CubicOut)
				}

				if inpSnapshot.IsJustPressed(ActionShake) {
					cam.ShakeWithRotation(0.45, 14, 0.04)
				}

				if inpSnapshot.IsJustPressed(ActionBump) {
					cam.Bump(s.lastDir.ScaleF(28))
					cam.BumpZoom(0.18)
				}

				if inpSnapshot.IsJustPressed(ActionToggleBound) {
					if cam.ClampBounds {
						cam.ClearBounds()
					} else {
						cam.SetBounds(s.worldBounds)
					}
				}

				if inpSnapshot.IsJustPressed(ActionPickWorld) {
					cx, cy := ebiten.CursorPosition()
					pickedWorldPos = cam.ScreenToWorld(katsu2d.V(float64(cx), float64(cy)))
					hasPick = true
				}
			}

			modeName = followModeName(cam.FollowMode)
			clampBounds = cam.ClampBounds
		}
	}
	s.hasPendingResize = false

	if hasPick {
		s.markerFilter.EachChunk(func(transforms []katsu2d.TransformComponent, tags []katsu2d.TagComponent) {
			for i := range tags {
				if tags[i].Tag == MarkerTag {
					transforms[i].Position = katsu2d.Point{X: pickedWorldPos.X, Y: pickedWorldPos.Y}
				}
			}
		})
	}

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			var camPos, worldMouse katsu2d.Vector
			var zoom, rotDeg float64
			if ac := s.activeCamHandle.Get(); ac != nil && ac.HasCamera {
				camPos = ac.Position
				zoom = ac.Zoom
				rotDeg = ac.Rotation * (180.0 / math.Pi)
				cx, cy := ebiten.CursorPosition()
				worldMouse = ac.ScreenToWorld(katsu2d.V(float64(cx), float64(cy)))
			}
			txt.Caption = fmt.Sprintf(
				"2D CAMERA  |  FPS: %.0f  |  Follow [1-4]: %s  |  Bounds [L]: %v\n"+
					"Zoom [Q/E/Wheel]: %.2fx  |  Rot [Z/C]: %.1f deg  |  [R] Reset\n"+
					"Cam: (%.0f, %.0f)  |  Mouse World [LClick]: (%.0f, %.0f)\n"+
					"Move: WASD / Arrows  |  [Space] Shake  |  [F] Directional Bump",
				ebiten.ActualFPS(),
				modeName,
				clampBounds,
				zoom,
				rotDeg,
				camPos.X,
				camPos.Y,
				worldMouse.X,
				worldMouse.Y,
			)
		}
	}
}

func followModeName(mode katsu2d.CameraFollowMode) string {
	switch mode {
	case katsu2d.CameraFollowInstant:
		return "Instant"
	case katsu2d.CameraFollowSmooth:
		return "Smooth"
	case katsu2d.CameraFollowSpring:
		return "Spring"
	case katsu2d.CameraFollowDeadZone:
		return "DeadZone"
	default:
		return "Unknown"
	}
}

// Game holds the engine instance for the interactive 2D camera example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the engine, HUD overlay, and camera showcase scene.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - 2D Camera Demo"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 16, G: 20, B: 28, A: 255}),
	)

	// Screen-space HUD on the global engine world using built-in ShapeRenderSystem + TextSystem.
	hudWorld := g.engine.World()
	hudTextEnt := buildHUD(hudWorld, 560, 82)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	worldBounds := katsu2d.NewRectangle(0, 0, WorldWidth, WorldHeight)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewCameraDemoSystem(worldBounds, hudWorld, hudTextEnt))
	scene.AddSystem(katsu2d.NewCameraSystem())
	scene.AddSystem(katsu2d.NewSpriteSystem())

	scene.OnEnter = func(e *katsu2d.Engine) {
		tm := e.TextureManager()
		world := scene.World()

		tileATex := tm.Add(makeTileImage(TileSize, color.RGBA{R: 34, G: 44, B: 58, A: 255}, color.RGBA{R: 46, G: 60, B: 78, A: 255}))
		tileBTex := tm.Add(makeTileImage(TileSize, color.RGBA{R: 28, G: 37, B: 50, A: 255}, color.RGBA{R: 40, G: 53, B: 70, A: 255}))

		borderHImg := ebiten.NewImage(WorldWidth, 16)
		borderHImg.Fill(color.RGBA{R: 224, G: 92, B: 84, A: 255})
		borderHTex := tm.Add(borderHImg)

		borderVImg := ebiten.NewImage(16, WorldHeight)
		borderVImg.Fill(color.RGBA{R: 224, G: 92, B: 84, A: 255})
		borderVTex := tm.Add(borderVImg)

		beaconTex := tm.Add(makeBeaconImage(44))
		playerTex := tm.Add(makePlayerImage(PlayerSize))
		markerTex := tm.Add(makeMarkerImage(MarkerSize))

		spriteBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](world)

		// Procedural checkerboard world floor across 1600x1200.
		cols := WorldWidth / TileSize
		rows := WorldHeight / TileSize
		for row := range rows {
			for col := range cols {
				texID := tileATex
				if (row+col)%2 == 1 {
					texID = tileBTex
				}
				t := katsu2d.NewTransformComponent()
				t.Position = katsu2d.Point{X: float64(col * TileSize), Y: float64(row * TileSize)}
				t.Z = 0
				spriteBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(texID, TileSize, TileSize))
			}
		}

		// Bounded world perimeter frame so bounds clamping is immediately visible.
		borders := []struct {
			x, y float64
			w, h int
			tex  int
		}{
			{0, 0, WorldWidth, 16, borderHTex},
			{0, WorldHeight - 16, WorldWidth, 16, borderHTex},
			{0, 0, 16, WorldHeight, borderVTex},
			{WorldWidth - 16, 0, 16, WorldHeight, borderVTex},
		}
		for _, b := range borders {
			t := katsu2d.NewTransformComponent()
			t.Position = katsu2d.Point{X: b.x, Y: b.y}
			t.Z = 1
			spriteBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(b.tex, b.w, b.h))
		}

		// Corner beacons.
		corners := []katsu2d.Point{
			{X: 24, Y: 24},
			{X: WorldWidth - 68, Y: 24},
			{X: 24, Y: WorldHeight - 68},
			{X: WorldWidth - 68, Y: WorldHeight - 68},
		}
		for _, pos := range corners {
			t := katsu2d.NewTransformComponent()
			t.Position = pos
			t.Z = 2
			spriteBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(beaconTex, 44, 44))
		}

		// Colored landmarks scattered across the bounded world.
		landmarks := []struct {
			pos katsu2d.Point
			col color.RGBA
		}{
			{katsu2d.Point{X: 350, Y: 260}, color.RGBA{R: 235, G: 130, B: 68, A: 255}},
			{katsu2d.Point{X: 640, Y: 440}, color.RGBA{R: 112, G: 214, B: 120, A: 255}},
			{katsu2d.Point{X: 960, Y: 440}, color.RGBA{R: 88, G: 174, B: 245, A: 255}},
			{katsu2d.Point{X: 1240, Y: 280}, color.RGBA{R: 235, G: 196, B: 74, A: 255}},
			{katsu2d.Point{X: 360, Y: 900}, color.RGBA{R: 196, G: 112, B: 235, A: 255}},
			{katsu2d.Point{X: 640, Y: 740}, color.RGBA{R: 240, G: 100, B: 138, A: 255}},
			{katsu2d.Point{X: 960, Y: 740}, color.RGBA{R: 92, G: 216, B: 204, A: 255}},
			{katsu2d.Point{X: 1240, Y: 900}, color.RGBA{R: 244, G: 158, B: 82, A: 255}},
		}
		for _, lm := range landmarks {
			tex := tm.Add(makePillarImage(40, lm.col))
			t := katsu2d.NewTransformComponent()
			t.Position = lm.pos
			t.Z = 2
			spriteBuilder.NewEntityWith(t, katsu2d.NewSpriteComponent(tex, 40, 40))
		}

		// Movable player entity centered in the world.
		playerTransform := katsu2d.NewTransformComponent()
		playerTransform.Position = katsu2d.Point{X: WorldWidth/2 - PlayerSize/2, Y: WorldHeight/2 - PlayerSize/2}
		playerTransform.Z = 3

		playerEntity := teishoku.NewBuilder4[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.TagComponent,
			katsu2d.InputComponent,
		](world).NewEntityWith(
			playerTransform,
			katsu2d.NewSpriteComponent(playerTex, PlayerSize, PlayerSize),
			katsu2d.NewTagComponent(PlayerTag),
			katsu2d.NewInputComponent(demoBindings),
		)

		// World-space click marker centered on its transform position.
		markerTransform := katsu2d.NewTransformComponent()
		markerTransform.Position = katsu2d.Point{X: WorldWidth/2 + 90, Y: WorldHeight / 2}
		markerTransform.Offset = katsu2d.Point{X: MarkerSize / 2, Y: MarkerSize / 2}
		markerTransform.Z = 4

		teishoku.NewBuilder3[
			katsu2d.TransformComponent,
			katsu2d.SpriteComponent,
			katsu2d.TagComponent,
		](world).NewEntityWith(
			markerTransform,
			katsu2d.NewSpriteComponent(markerTex, MarkerSize, MarkerSize),
			katsu2d.NewTagComponent(MarkerTag),
		)

		// Bounded 2D camera tracking the player's center.
		cam := katsu2d.NewCameraComponent(
			WindowWidth,
			WindowHeight,
			katsu2d.WithCameraBounds(worldBounds),
			katsu2d.WithCameraZoomLimits(0.45, 3.0),
			katsu2d.WithCameraFollowMode(katsu2d.CameraFollowSmooth),
			katsu2d.WithCameraFollowSpeed(7.5),
			katsu2d.WithCameraSpring(140, 16),
			katsu2d.WithCameraDeadZone(katsu2d.V(0.08, 0.12)),
		)
		cam.FollowEntityImmediate(playerEntity, katsu2d.V(PlayerSize/2, PlayerSize/2))
		teishoku.NewBuilder[katsu2d.CameraComponent](world).NewEntityWith(*cam)
	}

	g.engine.AddScene("camera", scene)
	g.engine.SwitchScene("camera")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 10, G: 14, B: 22, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 62, G: 98, B: 138, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 230, G: 238, B: 248, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeTileImage(size int, fill, border color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(border)
	inner := ebiten.NewImage(size-2, size-2)
	inner.Fill(fill)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(1, 1)
	img.DrawImage(inner, &op)
	inner.Deallocate()
	return img
}

func makePillarImage(size int, col color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{R: 18, G: 22, B: 30, A: 255})

	body := ebiten.NewImage(size-6, size-6)
	body.Fill(col)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(3, 3)
	img.DrawImage(body, &op)
	body.Deallocate()

	core := ebiten.NewImage(size/3, size/3)
	core.Fill(color.RGBA{R: 245, G: 248, B: 255, A: 220})
	op.GeoM.Reset()
	op.GeoM.Translate(float64(size-size/3)/2, float64(size-size/3)/2)
	img.DrawImage(core, &op)
	core.Deallocate()
	return img
}

func makeBeaconImage(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.RGBA{R: 255, G: 210, B: 70, A: 255})
	inner := ebiten.NewImage(size-12, size-12)
	inner.Fill(color.RGBA{R: 220, G: 70, B: 60, A: 255})
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(6, 6)
	img.DrawImage(inner, &op)
	inner.Deallocate()
	return img
}

func makePlayerImage(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.Fill(color.White)

	body := ebiten.NewImage(size-4, size-4)
	body.Fill(color.RGBA{R: 56, G: 204, B: 242, A: 255})
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(2, 2)
	img.DrawImage(body, &op)
	body.Deallocate()

	core := ebiten.NewImage(8, 8)
	core.Fill(color.RGBA{R: 255, G: 230, B: 100, A: 255})
	op.GeoM.Reset()
	op.GeoM.Translate(float64(size-8)/2, float64(size-8)/2)
	img.DrawImage(core, &op)
	core.Deallocate()
	return img
}

func makeMarkerImage(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	c := float64(size) * 0.5
	for y := range size {
		for x := range size {
			dx := math.Abs(float64(x)+0.5-c)
			dy := math.Abs(float64(y)+0.5-c)
			manhattan := dx + dy
			if manhattan <= c && manhattan >= c-3.2 {
				img.Set(x, y, color.RGBA{R: 255, G: 84, B: 214, A: 255})
			} else if dx < 1.5 || dy < 1.5 {
				if manhattan < c-3.2 {
					img.Set(x, y, color.RGBA{R: 255, G: 240, B: 120, A: 255})
				}
			}
		}
	}
	return img
}

func main() {
	game := NewGame()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
