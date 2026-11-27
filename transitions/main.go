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

	minDuration  = 0.25
	maxDuration  = 2.00
	durationStep = 0.25
	holdDuration = 0.25
)

const (
	ActionPresetFade      katsu2d.Action = "preset_fade"
	ActionPresetSpotlight katsu2d.Action = "preset_spotlight"
	ActionPresetLetterbox katsu2d.Action = "preset_letterbox"
	ActionPresetWipe      katsu2d.Action = "preset_wipe"
	ActionPresetCrossFade katsu2d.Action = "preset_crossfade"
	ActionPresetSlide     katsu2d.Action = "preset_slide"
	ActionNextScene       katsu2d.Action = "next_scene"
	ActionDurationDown    katsu2d.Action = "duration_down"
	ActionDurationUp      katsu2d.Action = "duration_up"
	ActionCycleEase       katsu2d.Action = "cycle_ease"
	ActionToggleHold      katsu2d.Action = "toggle_hold"
	ActionToggleOverlay   katsu2d.Action = "toggle_overlay"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionPresetFade:      {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionPresetSpotlight: {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionPresetLetterbox: {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionPresetWipe:      {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionPresetCrossFade: {katsu2d.NewKeyConfig(ebiten.Key5)},
	ActionPresetSlide:     {katsu2d.NewKeyConfig(ebiten.Key6)},
	ActionNextScene:       {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionDurationDown:    {katsu2d.NewKeyConfig(ebiten.KeyBracketLeft)},
	ActionDurationUp:      {katsu2d.NewKeyConfig(ebiten.KeyBracketRight)},
	ActionCycleEase:       {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionToggleHold:      {katsu2d.NewKeyConfig(ebiten.KeyH)},
	ActionToggleOverlay:   {katsu2d.NewKeyConfig(ebiten.KeyB)},
}

type transitionPreset int

const (
	presetFade transitionPreset = iota
	presetSpotlight
	presetLetterbox
	presetWipe
	presetCrossFade
	presetSlide
)

var presetNames = []string{
	"Fade",
	"Spotlight",
	"Letterbox",
	"Wipe",
	"CrossFade",
	"Slide",
}

type easeOption struct {
	name string
	ease katsu2d.EaseType
}

var easeOptions = []easeOption{
	{name: "CubicInOut", ease: katsu2d.CubicInOut},
	{name: "QuadInOut", ease: katsu2d.QuadInOut},
	{name: "ExpoInOut", ease: katsu2d.ExpoInOut},
	{name: "BackInOut", ease: katsu2d.BackInOut},
	{name: "Linear", ease: katsu2d.Linear},
}

type directionOption struct {
	name string
	dir  katsu2d.TransitionDirection
}

var directionOptions = []directionOption{
	{name: "Right", dir: katsu2d.TransitionDirRight},
	{name: "Down", dir: katsu2d.TransitionDirDown},
	{name: "Left", dir: katsu2d.TransitionDirLeft},
	{name: "Up", dir: katsu2d.TransitionDirUp},
}

type sceneDescriptor struct {
	key   string
	title string
}

var sceneDescriptors = []sceneDescriptor{
	{key: "courtyard", title: "Sunlit Courtyard"},
	{key: "shrine", title: "Twilight Shrine"},
	{key: "arcade", title: "Neon Arcade"},
}

// transitionDemoState shares transition configuration and scene status between
// per-scene InputComponent controllers and the global overlay HUD system.
type transitionDemoState struct {
	engine       *katsu2d.Engine
	sceneIdx     int
	preset       transitionPreset
	duration     float64
	easeIdx      int
	dirIdx       int
	holdEnabled  bool
	belowOverlay bool
}

func newTransitionDemoState(engine *katsu2d.Engine) *transitionDemoState {
	return &transitionDemoState{
		engine:       engine,
		preset:       presetSpotlight,
		duration:     0.75,
		easeIdx:      0,
		dirIdx:       0,
		holdEnabled:  false,
		belowOverlay: true,
	}
}

func (s *transitionDemoState) activeStyleLabel() string {
	name := presetNames[s.preset]
	if s.preset == presetWipe || s.preset == presetSlide {
		return fmt.Sprintf("%s (%s)", name, directionOptions[s.dirIdx].name)
	}
	return name
}

func (s *transitionDemoState) activeHoldSeconds() float64 {
	if s.holdEnabled {
		return holdDuration
	}
	return 0.0
}

func (s *transitionDemoState) triggerNextScene() {
	if s.engine == nil || s.engine.IsTransitioning() {
		return
	}
	nextIdx := (s.sceneIdx + 1) % len(sceneDescriptors)
	target := sceneDescriptors[nextIdx].key

	ease := easeOptions[s.easeIdx].ease
	dir := directionOptions[s.dirIdx].dir
	opts := []katsu2d.TransitionOption{
		katsu2d.WithTransitionEase(ease, ease),
		katsu2d.WithTransitionHold(s.activeHoldSeconds()),
		katsu2d.WithTransitionCenter(0.5, 0.5),
		katsu2d.WithTransitionBlockInput(true),
		katsu2d.WithTransitionBelowOverlay(s.belowOverlay),
		katsu2d.WithTransitionOnMidpoint(func() {
			s.sceneIdx = nextIdx
		}),
	}

	var cfg katsu2d.TransitionConfig
	switch s.preset {
	case presetFade:
		cfg = katsu2d.FadeTransition(s.duration, color.RGBA{R: 10, G: 12, B: 18, A: 255}, opts...)
	case presetSpotlight:
		cfg = katsu2d.SpotlightTransition(s.duration, color.RGBA{R: 8, G: 10, B: 16, A: 255}, opts...)
	case presetLetterbox:
		cfg = katsu2d.LetterboxTransition(s.duration, color.RGBA{R: 6, G: 8, B: 14, A: 255}, opts...)
	case presetWipe:
		cfg = katsu2d.WipeTransition(s.duration, dir, color.RGBA{R: 18, G: 22, B: 42, A: 255}, opts...)
	case presetCrossFade:
		cfg = katsu2d.CrossFadeTransition(s.duration, opts...)
	case presetSlide:
		cfg = katsu2d.SlideTransition(s.duration, dir, opts...)
	}

	if s.engine.TransitionTo(target, cfg) && (s.preset == presetWipe || s.preset == presetSlide) {
		s.dirIdx = (s.dirIdx + 1) % len(directionOptions)
	}
}

// HUDUpdateSystem keeps the overlay HUD TextComponent synchronized with live FPS,
// active scene name, transition preset settings, and IsTransitioning() state.
type HUDUpdateSystem struct {
	state         *transitionDemoState
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]
	initialized   bool
}

// NewHUDUpdateSystem creates a HUDUpdateSystem bound to the shared transition state and HUD entity.
func NewHUDUpdateSystem(state *transitionDemoState, hudTextEnt teishoku.Entity) *HUDUpdateSystem {
	return &HUDUpdateSystem{
		state:      state,
		hudTextEnt: hudTextEnt,
	}
}

// Initialize caches the HUD TextComponent accessor once.
func (s *HUDUpdateSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](w)
	s.initialized = true
}

// Update refreshes the HUD caption every frame, including during active transitions.
func (s *HUDUpdateSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	if s.hudTextAccess == nil || s.state == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}

	transLabel := "IDLE"
	if s.state.engine.IsTransitioning() {
		transLabel = "ACTIVE (Input Blocked)"
	}
	belowLabel := "OFF"
	if s.state.belowOverlay {
		belowLabel = "ON"
	}
	sceneDesc := sceneDescriptors[s.state.sceneIdx]

	txt.Caption = fmt.Sprintf(
		"SCENE TRANSITIONS | FPS: %.0f | Scene %d/%d: %s | State: %s\n"+
			"Style [1-6]: %s | Duration [[ / ]]: %.2fs | Ease [E]: %s\n"+
			"Mid Hold [H]: %.2fs | BelowOverlay [B]: %s | [Space] Transition Scene\n"+
			"[1] Fade  [2] Spotlight  [3] Letterbox  [4] Wipe  [5] CrossFade  [6] Slide",
		ebiten.ActualFPS(),
		s.state.sceneIdx+1,
		len(sceneDescriptors),
		sceneDesc.title,
		transLabel,
		s.state.activeStyleLabel(),
		s.state.duration,
		easeOptions[s.state.easeIdx].name,
		s.state.activeHoldSeconds(),
		belowLabel,
	)
}

// SceneInputSystem reads per-scene InputComponent actions so Katsu2D's automatic
// transition BlockInput guards against re-triggering during active transitions.
type SceneInputSystem struct {
	state       *transitionDemoState
	inputFilter *teishoku.Filter[katsu2d.InputComponent]
	initialized bool
}

// NewSceneInputSystem creates a SceneInputSystem linked to the shared transition state.
func NewSceneInputSystem(state *transitionDemoState) *SceneInputSystem {
	return &SceneInputSystem{state: state}
}

// Initialize caches the InputComponent filter once per scene world.
func (s *SceneInputSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.initialized = true
}

// Update handles preset selection, timing, easing, overlay toggle, and scene transitions.
func (s *SceneInputSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	if s.state == nil {
		return
	}

	s.inputFilter.EachChunk(func(inputs []katsu2d.InputComponent) {
		for i := range inputs {
			inp := &inputs[i]
			if inp.IsJustPressed(ActionPresetFade) {
				s.state.preset = presetFade
			} else if inp.IsJustPressed(ActionPresetSpotlight) {
				s.state.preset = presetSpotlight
			} else if inp.IsJustPressed(ActionPresetLetterbox) {
				s.state.preset = presetLetterbox
			} else if inp.IsJustPressed(ActionPresetWipe) {
				s.state.preset = presetWipe
			} else if inp.IsJustPressed(ActionPresetCrossFade) {
				s.state.preset = presetCrossFade
			} else if inp.IsJustPressed(ActionPresetSlide) {
				s.state.preset = presetSlide
			}

			if inp.IsJustPressed(ActionDurationDown) {
				s.state.duration = math.Max(minDuration, math.Round((s.state.duration-durationStep)*100)/100)
			}
			if inp.IsJustPressed(ActionDurationUp) {
				s.state.duration = math.Min(maxDuration, math.Round((s.state.duration+durationStep)*100)/100)
			}
			if inp.IsJustPressed(ActionCycleEase) {
				s.state.easeIdx = (s.state.easeIdx + 1) % len(easeOptions)
			}
			if inp.IsJustPressed(ActionToggleHold) {
				s.state.holdEnabled = !s.state.holdEnabled
			}
			if inp.IsJustPressed(ActionToggleOverlay) {
				s.state.belowOverlay = !s.state.belowOverlay
			}
			if inp.IsJustPressed(ActionNextScene) {
				s.state.triggerNextScene()
			}
		}
	})
}

type motionSpec struct {
	baseX    float64
	baseY    float64
	ampX     float64
	ampY     float64
	speed    float64
	phase    float64
	rotSpeed float64
	pulseAmp float64
	wrapTop  float64
	wrapBot  float64
	riseRate float64
	fadeBase float64
	fadeAmp  float64
}

type sceneMotionComponent struct {
	spec motionSpec
}

// SceneMotionSystem animates tagged props, floating motes, fireflies, and prisms
// with zero per-frame allocations.
type SceneMotionSystem struct {
	shapeFilter  *teishoku.Filter2[katsu2d.TransformComponent, sceneMotionComponent]
	spriteFilter *teishoku.Filter3[katsu2d.TransformComponent, katsu2d.SpriteComponent, sceneMotionComponent]
	elapsed      float64
	initialized  bool
}

// NewSceneMotionSystem creates a SceneMotionSystem for live animated scene props.
func NewSceneMotionSystem() *SceneMotionSystem {
	return &SceneMotionSystem{}
}

// Initialize caches ECS filters once.
func (s *SceneMotionSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.shapeFilter = teishoku.NewFilter2[katsu2d.TransformComponent, sceneMotionComponent](w)
	s.spriteFilter = teishoku.NewFilter3[katsu2d.TransformComponent, katsu2d.SpriteComponent, sceneMotionComponent](w)
	s.initialized = true
}

// Update advances all animated shapes and sprites in the scene world.
func (s *SceneMotionSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	if dt <= 0 {
		return
	}
	s.elapsed += dt

	s.shapeFilter.EachChunk(func(transforms []katsu2d.TransformComponent, motions []sceneMotionComponent) {
		for i := range motions {
			m := &motions[i].spec
			t := &transforms[i]
			if m.rotSpeed != 0 {
				t.Rotation += m.rotSpeed * dt
			}
			if m.ampX != 0 || m.ampY != 0 {
				t.Position.X = m.baseX + math.Sin(s.elapsed*m.speed+m.phase)*m.ampX
				t.Position.Y = m.baseY + math.Cos(s.elapsed*m.speed*0.85+m.phase)*m.ampY
			}
			if m.pulseAmp != 0 {
				sc := 1.0 + math.Sin(s.elapsed*m.speed+m.phase)*m.pulseAmp
				t.Scale = katsu2d.Point{X: sc, Y: sc}
			}
		}
	})

	s.spriteFilter.EachChunk(func(transforms []katsu2d.TransformComponent, sprites []katsu2d.SpriteComponent, motions []sceneMotionComponent) {
		for i := range motions {
			m := &motions[i].spec
			t := &transforms[i]
			if m.rotSpeed != 0 {
				t.Rotation += m.rotSpeed * dt
			}
			if m.riseRate > 0 {
				span := m.wrapBot - m.wrapTop
				if span > 0 {
					y := t.Position.Y - m.riseRate*dt
					if y < m.wrapTop {
						y += span
					}
					t.Position.Y = y
				}
				t.Position.X = m.baseX + math.Sin(s.elapsed*m.speed+m.phase)*m.ampX
			} else if m.ampX != 0 || m.ampY != 0 {
				t.Position.X = m.baseX + math.Sin(s.elapsed*m.speed+m.phase)*m.ampX
				t.Position.Y = m.baseY + math.Sin(s.elapsed*m.speed*1.37+m.phase)*m.ampY
			}
			if m.fadeAmp > 0 {
				sprites[i].Opacity = katsu2d.Clamp(m.fadeBase+math.Sin(s.elapsed*m.speed*1.7+m.phase)*m.fadeAmp, 0.15, 1.0)
			}
		}
	})
}

// Game holds the engine instance and layered resources for the transitions example.
type Game struct {
	engine *katsu2d.Engine
	layers []*katsu2d.LayerSystem
}

// NewGame initializes the window, HUD overlay, shared transition state, and 3 animated scenes.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Built-in Scene Transitions"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 12, G: 14, B: 20, A: 255}),
	)

	state := newTransitionDemoState(g.engine)

	hudWorld := g.engine.World()
	hudTextEnt := buildHUD(hudWorld, 776, 92)
	hudLayer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.IgnoreCamera(true),
		katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
		katsu2d.AddSystem(katsu2d.NewTextSystem()),
	)
	g.layers = append(g.layers, hudLayer)

	g.engine.AddUpdateSystem(NewHUDUpdateSystem(state, hudTextEnt))
	g.engine.AddOverlaySystem(hudLayer)

	courtyardScene, courtyardLayer := buildCourtyardScene(state)
	shrineScene, shrineLayer := buildShrineScene(state)
	arcadeScene, arcadeLayer := buildArcadeScene(state)
	g.layers = append(g.layers, courtyardLayer, shrineLayer, arcadeLayer)

	g.engine.AddScene("courtyard", courtyardScene)
	g.engine.AddScene("shrine", shrineScene)
	g.engine.AddScene("arcade", arcadeScene)
	g.engine.SwitchScene("courtyard")

	return g
}

func (g *Game) dispose() {
	for _, layer := range g.layers {
		if layer != nil {
			layer.Dispose()
		}
	}
	if g.engine != nil {
		g.engine.Dispose()
	}
}

func newSceneBase(state *transitionDemoState) (*katsu2d.Scene, *katsu2d.LayerSystem) {
	scene := katsu2d.NewScene()
	layer := katsu2d.NewLayerSystem(
		WindowWidth, WindowHeight,
		katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
		katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		katsu2d.AddSystem(katsu2d.NewTextSystem()),
	)
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(NewSceneInputSystem(state))
	scene.AddSystem(NewSceneMotionSystem())
	scene.AddSystem(layer)
	return scene, layer
}

func buildCourtyardScene(state *transitionDemoState) (*katsu2d.Scene, *katsu2d.LayerSystem) {
	scene, layer := newSceneBase(state)
	built := false

	scene.OnEnter = func(e *katsu2d.Engine) {
		if built {
			return
		}
		built = true

		w := scene.World()
		tm := e.TextureManager()

		teishoku.NewBuilder[katsu2d.InputComponent](w).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
		motionShapeBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.ShapeComponent, sceneMotionComponent](w)
		spriteMotionBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.SpriteComponent, sceneMotionComponent](w)

		// Warm golden sky gradient.
		sky := katsu2d.NewRectangleShape(WindowWidth, 370, color.RGBA{R: 72, G: 132, B: 196, A: 255})
		sky.SetColor(
			color.RGBA{R: 56, G: 112, B: 178, A: 255},
			color.RGBA{R: 88, G: 148, B: 204, A: 255},
			color.RGBA{R: 248, G: 188, B: 108, A: 255},
			color.RGBA{R: 252, G: 210, B: 132, A: 255},
		)
		spawnStaticShape(shapeBuilder, 0, 0, sky)

		// Pulsing sun halo and core.
		sunHalo := katsu2d.NewCircleShape(82, color.RGBA{R: 255, G: 224, B: 130, A: 68})
		spawnMotionShape(motionShapeBuilder, 190, 200, 82, 82, sunHalo, motionSpec{
			baseX: 190, baseY: 200, speed: 1.6, pulseAmp: 0.08,
		})
		sunCore := katsu2d.NewCircleShape(48, color.RGBA{R: 255, G: 244, B: 190, A: 245})
		sunCore.SetColor(
			color.RGBA{R: 255, G: 250, B: 215, A: 255},
			color.RGBA{R: 255, G: 235, B: 165, A: 255},
			color.RGBA{R: 255, G: 196, B: 92, A: 255},
			color.RGBA{R: 255, G: 222, B: 138, A: 255},
		)
		spawnStaticShapeCentered(shapeBuilder, 190, 200, 48, 48, sunCore)

		// Rolling sunlit hills.
		hillBack := katsu2d.NewTriangleShape(460, 180, color.RGBA{R: 132, G: 156, B: 106, A: 255})
		hillBack.SetColor(
			color.RGBA{R: 158, G: 178, B: 116, A: 255},
			color.RGBA{R: 112, G: 136, B: 94, A: 255},
			color.RGBA{R: 124, G: 146, B: 98, A: 255},
		)
		spawnStaticShape(shapeBuilder, -40, 215, hillBack)

		hillRight := katsu2d.NewTriangleShape(440, 165, color.RGBA{R: 118, G: 144, B: 94, A: 255})
		spawnStaticShape(shapeBuilder, 420, 230, hillRight)

		// Sandstone courtyard floor and perspective paving bands.
		floor := katsu2d.NewRectangleShape(WindowWidth, 235, color.RGBA{R: 226, G: 184, B: 128, A: 255})
		floor.SetColor(
			color.RGBA{R: 236, G: 198, B: 142, A: 255},
			color.RGBA{R: 228, G: 186, B: 128, A: 255},
			color.RGBA{R: 176, G: 122, B: 76, A: 255},
			color.RGBA{R: 192, G: 138, B: 88, A: 255},
		)
		spawnStaticShape(shapeBuilder, 0, 365, floor)

		// Courtyard wall & sunlit archways.
		wall := katsu2d.NewRectangleShape(WindowWidth, 34, color.RGBA{R: 214, G: 174, B: 122, A: 255})
		wall.SetStroke(1.5, color.RGBA{R: 162, G: 116, B: 74, A: 255})
		spawnStaticShape(shapeBuilder, 0, 344, wall)

		for i := range 8 {
			x := float64(40 + i*98)
			paving := katsu2d.NewRectangleShape(64, 16, color.RGBA{R: 244, G: 212, B: 162, A: 110})
			paving.SetCornerRadius(4, 4, 4, 4)
			spawnStaticShape(shapeBuilder, x, 432+float64(i%2)*42, paving)

			post := katsu2d.NewRectangleShape(22, 46, color.RGBA{R: 232, G: 192, B: 140, A: 255})
			post.SetCornerRadius(3, 3, 2, 2)
			spawnStaticShape(shapeBuilder, x+18, 314, post)
		}

		// Windmill tower and roof on the right-center focal point.
		tower := katsu2d.NewRectangleShape(92, 168, color.RGBA{R: 242, G: 226, B: 198, A: 255})
		tower.SetColor(
			color.RGBA{R: 250, G: 236, B: 210, A: 255},
			color.RGBA{R: 226, G: 194, B: 156, A: 255},
			color.RGBA{R: 204, G: 162, B: 122, A: 255},
			color.RGBA{R: 236, G: 208, B: 172, A: 255},
		)
		tower.SetCornerRadius(6, 6, 4, 4)
		tower.SetStroke(2, color.RGBA{R: 152, G: 108, B: 74, A: 255})
		spawnStaticShape(shapeBuilder, 534, 240, tower)

		roof := katsu2d.NewTriangleShape(118, 62, color.RGBA{R: 196, G: 84, B: 62, A: 255})
		roof.SetColor(
			color.RGBA{R: 224, G: 104, B: 72, A: 255},
			color.RGBA{R: 158, G: 60, B: 46, A: 255},
			color.RGBA{R: 208, G: 88, B: 62, A: 255},
		)
		roof.SetCornerRadius(6)
		spawnStaticShape(shapeBuilder, 521, 184, roof)

		door := katsu2d.NewRectangleShape(30, 52, color.RGBA{R: 112, G: 72, B: 48, A: 255})
		door.SetCornerRadius(15, 15, 2, 2)
		spawnStaticShape(shapeBuilder, 565, 356, door)

		// Courtyard rotating sun-beacon prism on a stone plinth.
		plinth := katsu2d.NewRectangleShape(84, 34, color.RGBA{R: 212, G: 176, B: 132, A: 255})
		plinth.SetCornerRadius(4, 4, 4, 4)
		plinth.SetStroke(1.5, color.RGBA{R: 156, G: 116, B: 78, A: 255})
		spawnStaticShape(shapeBuilder, 278, 422, plinth)

		beaconGem := katsu2d.NewHexagonShape(30, color.RGBA{R: 255, G: 214, B: 92, A: 255})
		beaconGem.SetColor(
			color.RGBA{R: 255, G: 244, B: 156, A: 255},
			color.RGBA{R: 255, G: 194, B: 74, A: 255},
			color.RGBA{R: 235, G: 122, B: 56, A: 255},
			color.RGBA{R: 255, G: 220, B: 112, A: 255},
		)
		beaconGem.SetStroke(2.5, color.RGBA{R: 255, G: 250, B: 224, A: 240})
		spawnMotionShape(motionShapeBuilder, 320, 382, 30, 30, beaconGem, motionSpec{
			baseX: 320, baseY: 382, ampY: 7, speed: 2.1, rotSpeed: 0.9,
		})

		// Animated procedural windmill blades sprite.
		bladesTex := tm.Add(makeWindmillBladesImage(190))
		bt := katsu2d.NewTransformComponent()
		bt.Position = katsu2d.Point{X: 580, Y: 258}
		bt.Offset = katsu2d.Point{X: 95, Y: 95}
		bt.Z = 4
		spriteMotionBuilder.NewEntityWith(
			bt,
			katsu2d.NewSpriteComponent(bladesTex, 190, 190),
			sceneMotionComponent{spec: motionSpec{rotSpeed: 1.05}},
		)

		// Floating golden sun motes.
		moteTex := tm.Add(makeSoftOrbImage(22, color.RGBA{R: 255, G: 238, B: 150, A: 255}))
		rng := katsu2d.RandomWithSeed(101, 202)
		for i := range 18 {
			x := rng.FloatRange(40, WindowWidth-40)
			y := rng.FloatRange(130, WindowHeight-40)
			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: x, Y: y}
			st.Offset = katsu2d.Point{X: 11, Y: 11}
			sc := rng.FloatRange(0.55, 1.15)
			st.Scale = katsu2d.Point{X: sc, Y: sc}
			st.Z = 5
			spriteMotionBuilder.NewEntityWith(
				st,
				katsu2d.NewSpriteComponent(moteTex, 22, 22),
				sceneMotionComponent{spec: motionSpec{
					baseX:    x,
					ampX:     rng.FloatRange(10, 26),
					speed:    rng.FloatRange(0.8, 1.8),
					phase:    float64(i) * 0.65,
					wrapTop:  120,
					wrapBot:  WindowHeight - 20,
					riseRate: rng.FloatRange(16, 32),
					fadeBase: 0.55,
					fadeAmp:  0.32,
				}},
			)
		}

		spawnSceneBadge(w, "01 // SUNLIT COURTYARD", color.RGBA{R: 54, G: 36, B: 20, A: 195}, color.RGBA{R: 255, G: 238, B: 190, A: 255})
	}

	return scene, layer
}

func buildShrineScene(state *transitionDemoState) (*katsu2d.Scene, *katsu2d.LayerSystem) {
	scene, layer := newSceneBase(state)
	built := false

	scene.OnEnter = func(e *katsu2d.Engine) {
		if built {
			return
		}
		built = true

		w := scene.World()
		tm := e.TextureManager()

		teishoku.NewBuilder[katsu2d.InputComponent](w).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
		motionShapeBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.ShapeComponent, sceneMotionComponent](w)
		spriteMotionBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.SpriteComponent, sceneMotionComponent](w)

		// Deep indigo dusk gradient sky.
		sky := katsu2d.NewRectangleShape(WindowWidth, 395, color.RGBA{R: 14, G: 18, B: 46, A: 255})
		sky.SetColor(
			color.RGBA{R: 11, G: 14, B: 38, A: 255},
			color.RGBA{R: 20, G: 20, B: 56, A: 255},
			color.RGBA{R: 116, G: 52, B: 96, A: 255},
			color.RGBA{R: 72, G: 40, B: 90, A: 255},
		)
		spawnStaticShape(shapeBuilder, 0, 0, sky)

		// Glowing full moon + pulsing halo.
		moonHalo := katsu2d.NewCircleShape(88, color.RGBA{R: 245, G: 224, B: 168, A: 48})
		spawnMotionShape(motionShapeBuilder, 595, 205, 88, 88, moonHalo, motionSpec{
			baseX: 595, baseY: 205, speed: 1.35, pulseAmp: 0.09,
		})
		moon := katsu2d.NewCircleShape(50, color.RGBA{R: 252, G: 242, B: 206, A: 255})
		moon.SetColor(
			color.RGBA{R: 255, G: 250, B: 230, A: 255},
			color.RGBA{R: 246, G: 226, B: 176, A: 255},
			color.RGBA{R: 228, G: 196, B: 146, A: 255},
			color.RGBA{R: 246, G: 230, B: 188, A: 255},
		)
		spawnStaticShapeCentered(shapeBuilder, 595, 205, 50, 50, moon)

		// Distant twilight mountain silhouettes.
		mtnLeft := katsu2d.NewTriangleShape(420, 175, color.RGBA{R: 26, G: 20, B: 52, A: 255})
		spawnStaticShape(shapeBuilder, -30, 225, mtnLeft)
		mtnRight := katsu2d.NewTriangleShape(480, 155, color.RGBA{R: 32, G: 24, B: 62, A: 255})
		spawnStaticShape(shapeBuilder, 360, 245, mtnRight)

		// Tranquil shrine pond & reflection gradient.
		pond := katsu2d.NewRectangleShape(WindowWidth, 210, color.RGBA{R: 20, G: 18, B: 48, A: 255})
		pond.SetColor(
			color.RGBA{R: 48, G: 28, B: 68, A: 255},
			color.RGBA{R: 62, G: 32, B: 74, A: 255},
			color.RGBA{R: 12, G: 14, B: 34, A: 255},
			color.RGBA{R: 14, G: 16, B: 38, A: 255},
		)
		spawnStaticShape(shapeBuilder, 0, 390, pond)

		// Shimmering moon reflection bars on water.
		for i := range 5 {
			wBar := float32(72 - i*10)
			bar := katsu2d.NewRectangleShape(wBar, 5, color.RGBA{R: 250, G: 228, B: 176, A: uint8(130 - i*18)})
			bar.SetCornerRadius(2, 2, 2, 2)
			bx := 595.0 - float64(wBar)*0.5
			by := 424.0 + float64(i)*18.0
			spawnMotionShape(motionShapeBuilder, bx, by, 0, 0, bar, motionSpec{
				baseX: bx, baseY: by, ampX: 6.0 + float64(i)*1.5, speed: 1.8, phase: float64(i) * 0.9,
			})
		}

		// Stone shrine terrace.
		terrace := katsu2d.NewRectangleShape(320, 26, color.RGBA{R: 54, G: 52, B: 76, A: 255})
		terrace.SetCornerRadius(4, 4, 2, 2)
		terrace.SetStroke(1.5, color.RGBA{R: 92, G: 88, B: 120, A: 255})
		spawnStaticShape(shapeBuilder, 190, 412, terrace)

		// Crimson Torii-inspired pillars and crossbeams.
		baseL := katsu2d.NewRectangleShape(36, 28, color.RGBA{R: 32, G: 32, B: 48, A: 255})
		baseR := katsu2d.NewRectangleShape(36, 28, color.RGBA{R: 32, G: 32, B: 48, A: 255})
		spawnStaticShape(shapeBuilder, 236, 390, baseL)
		spawnStaticShape(shapeBuilder, 428, 390, baseR)

		pillarL := katsu2d.NewRectangleShape(24, 210, color.RGBA{R: 212, G: 48, B: 56, A: 255})
		pillarL.SetColor(
			color.RGBA{R: 232, G: 66, B: 64, A: 255},
			color.RGBA{R: 166, G: 32, B: 42, A: 255},
			color.RGBA{R: 146, G: 24, B: 36, A: 255},
			color.RGBA{R: 204, G: 48, B: 54, A: 255},
		)
		pillarR := katsu2d.NewRectangleShape(24, 210, color.RGBA{R: 212, G: 48, B: 56, A: 255})
		pillarR.SetColor(
			color.RGBA{R: 232, G: 66, B: 64, A: 255},
			color.RGBA{R: 166, G: 32, B: 42, A: 255},
			color.RGBA{R: 146, G: 24, B: 36, A: 255},
			color.RGBA{R: 204, G: 48, B: 54, A: 255},
		)
		spawnStaticShape(shapeBuilder, 242, 186, pillarL)
		spawnStaticShape(shapeBuilder, 434, 186, pillarR)

		nuki := katsu2d.NewRectangleShape(264, 16, color.RGBA{R: 204, G: 46, B: 54, A: 255})
		nuki.SetCornerRadius(3, 3, 3, 3)
		spawnStaticShape(shapeBuilder, 218, 224, nuki)

		kasagi := katsu2d.NewRectangleShape(304, 20, color.RGBA{R: 228, G: 58, B: 60, A: 255})
		kasagi.SetCornerRadius(6, 6, 2, 2)
		kasagi.SetStroke(1.5, color.RGBA{R: 46, G: 22, B: 34, A: 255})
		spawnStaticShape(shapeBuilder, 198, 174, kasagi)

		capRoof := katsu2d.NewRectangleShape(318, 10, color.RGBA{R: 32, G: 26, B: 44, A: 255})
		capRoof.SetCornerRadius(4, 4, 1, 1)
		spawnStaticShape(shapeBuilder, 191, 166, capRoof)

		plaque := katsu2d.NewRectangleShape(28, 36, color.RGBA{R: 28, G: 22, B: 38, A: 255})
		plaque.SetStroke(1.5, color.RGBA{R: 236, G: 190, B: 96, A: 255})
		spawnStaticShape(shapeBuilder, 336, 192, plaque)

		// Glowing paper lanterns hanging under the torii beam.
		for idx, lx := range []float64{294, 406} {
			lantern := katsu2d.NewCircleShape(13, color.RGBA{R: 255, G: 196, B: 92, A: 245})
			lantern.SetStroke(2, color.RGBA{R: 224, G: 96, B: 56, A: 220})
			spawnMotionShape(motionShapeBuilder, lx, 254, 13, 13, lantern, motionSpec{
				baseX: lx, baseY: 254, ampX: 3.5, speed: 2.2, phase: float64(idx) * 1.4, pulseAmp: 0.05,
			})
		}

		// Drifting golden firefly orbs.
		fireflyTex := tm.Add(makeSoftOrbImage(24, color.RGBA{R: 255, G: 224, B: 96, A: 255}))
		starTex := tm.Add(makeSoftOrbImage(12, color.RGBA{R: 220, G: 230, B: 255, A: 220}))
		rng := katsu2d.RandomWithSeed(303, 404)

		for i := range 16 {
			sx := rng.FloatRange(24, WindowWidth-24)
			sy := rng.FloatRange(118, 280)
			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: sx, Y: sy}
			st.Offset = katsu2d.Point{X: 6, Y: 6}
			sc := rng.FloatRange(0.4, 0.85)
			st.Scale = katsu2d.Point{X: sc, Y: sc}
			st.Z = 2
			spriteMotionBuilder.NewEntityWith(
				st,
				katsu2d.NewSpriteComponent(starTex, 12, 12),
				sceneMotionComponent{spec: motionSpec{
					baseX: sx, baseY: sy, speed: rng.FloatRange(1.0, 2.4), phase: float64(i),
					fadeBase: 0.55, fadeAmp: 0.35,
				}},
			)
		}

		for i := range 22 {
			fx := rng.FloatRange(45, WindowWidth-45)
			fy := rng.FloatRange(190, WindowHeight-45)
			ft := katsu2d.NewTransformComponent()
			ft.Position = katsu2d.Point{X: fx, Y: fy}
			ft.Offset = katsu2d.Point{X: 12, Y: 12}
			sc := rng.FloatRange(0.65, 1.35)
			ft.Scale = katsu2d.Point{X: sc, Y: sc}
			ft.Z = 6
			spriteMotionBuilder.NewEntityWith(
				ft,
				katsu2d.NewSpriteComponent(fireflyTex, 24, 24),
				sceneMotionComponent{spec: motionSpec{
					baseX: fx, baseY: fy,
					ampX:     rng.FloatRange(16, 44),
					ampY:     rng.FloatRange(10, 28),
					speed:    rng.FloatRange(0.7, 1.6),
					phase:    float64(i) * 0.72,
					fadeBase: 0.58,
					fadeAmp:  0.40,
				}},
			)
		}

		spawnSceneBadge(w, "02 // TWILIGHT SHRINE", color.RGBA{R: 24, G: 16, B: 46, A: 200}, color.RGBA{R: 248, G: 218, B: 170, A: 255})
	}

	return scene, layer
}

func buildArcadeScene(state *transitionDemoState) (*katsu2d.Scene, *katsu2d.LayerSystem) {
	scene, layer := newSceneBase(state)
	built := false

	scene.OnEnter = func(e *katsu2d.Engine) {
		if built {
			return
		}
		built = true

		w := scene.World()
		tm := e.TextureManager()

		teishoku.NewBuilder[katsu2d.InputComponent](w).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
		motionShapeBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.ShapeComponent, sceneMotionComponent](w)
		spriteBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](w)
		spriteMotionBuilder := teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.SpriteComponent, sceneMotionComponent](w)

		// Midnight synthwave sky gradient.
		sky := katsu2d.NewRectangleShape(WindowWidth, 355, color.RGBA{R: 9, G: 6, B: 22, A: 255})
		sky.SetColor(
			color.RGBA{R: 8, G: 6, B: 22, A: 255},
			color.RGBA{R: 12, G: 8, B: 30, A: 255},
			color.RGBA{R: 54, G: 14, B: 76, A: 255},
			color.RGBA{R: 38, G: 10, B: 62, A: 255},
		)
		spawnStaticShape(shapeBuilder, 0, 0, sky)

		// Retro synthwave sun with scanlines.
		sun := katsu2d.NewCircleShape(92, color.RGBA{R: 255, G: 82, B: 158, A: 255})
		sun.SetColor(
			color.RGBA{R: 255, G: 224, B: 98, A: 255},
			color.RGBA{R: 255, G: 178, B: 82, A: 255},
			color.RGBA{R: 236, G: 44, B: 148, A: 255},
			color.RGBA{R: 255, G: 66, B: 136, A: 255},
		)
		spawnStaticShapeCentered(shapeBuilder, 400, 304, 92, 92, sun)

		for i := range 5 {
			sl := katsu2d.NewRectangleShape(200, float32(3+i*2), color.RGBA{R: 38, G: 10, B: 60, A: 255})
			spawnStaticShape(shapeBuilder, 300, float64(288+i*14), sl)
		}

		// Procedural perspective synthwave grid floor sprite.
		gridTex := tm.Add(makeSynthGridImage(WindowWidth, 250))
		gt := katsu2d.NewTransformComponent()
		gt.Position = katsu2d.Point{X: 0, Y: 350}
		gt.Z = 1
		spriteBuilder.NewEntityWith(gt, katsu2d.NewSpriteComponent(gridTex, WindowWidth, 250))

		// Glowing horizon laser line.
		horizon := katsu2d.NewRectangleShape(WindowWidth, 3, color.RGBA{R: 52, G: 242, B: 255, A: 245})
		spawnStaticShape(shapeBuilder, 0, 349, horizon)

		// Central rotating cyan/magenta geometric prism stack.
		outerOct := katsu2d.NewPolygonShape(8, 86, color.RGBA{R: 34, G: 220, B: 255, A: 90})
		outerOct.SetColor(
			color.RGBA{R: 24, G: 210, B: 255, A: 65},
			color.RGBA{R: 248, G: 64, B: 214, A: 65},
			color.RGBA{R: 56, G: 128, B: 255, A: 65},
			color.RGBA{R: 24, G: 238, B: 220, A: 65},
		)
		outerOct.SetStroke(2.5, color.RGBA{R: 72, G: 248, B: 255, A: 245})
		outerOct.SetCornerRadius(6)
		spawnMotionShape(motionShapeBuilder, 400, 315, 86, 86, outerOct, motionSpec{
			baseX: 400, baseY: 315, rotSpeed: -0.45, pulseAmp: 0.04, speed: 2.0,
		})

		midHex := katsu2d.NewHexagonShape(56, color.RGBA{R: 244, G: 58, B: 196, A: 215})
		midHex.SetColor(
			color.RGBA{R: 48, G: 246, B: 255, A: 215},
			color.RGBA{R: 255, G: 64, B: 196, A: 215},
			color.RGBA{R: 138, G: 72, B: 255, A: 215},
			color.RGBA{R: 42, G: 186, B: 255, A: 215},
		)
		midHex.SetStroke(3, color.RGBA{R: 255, G: 196, B: 252, A: 255})
		midHex.SetCornerRadius(6)
		spawnMotionShape(motionShapeBuilder, 400, 315, 56, 56, midHex, motionSpec{
			baseX: 400, baseY: 315, rotSpeed: 0.95,
		})

		innerTri := katsu2d.NewTriangleShape(54, 48, color.RGBA{R: 255, G: 244, B: 142, A: 235})
		innerTri.SetColor(
			color.RGBA{R: 255, G: 252, B: 196, A: 255},
			color.RGBA{R: 56, G: 246, B: 255, A: 255},
			color.RGBA{R: 255, G: 84, B: 214, A: 255},
		)
		innerTri.SetStroke(2, color.RGBA{R: 255, G: 255, B: 255, A: 240})
		spawnMotionShape(motionShapeBuilder, 400, 315, 27, 28, innerTri, motionSpec{
			baseX: 400, baseY: 315, rotSpeed: -1.65,
		})

		// Flanking floating neon prisms.
		leftPent := katsu2d.NewPentagonShape(40, color.RGBA{R: 44, G: 238, B: 255, A: 220})
		leftPent.SetColor(
			color.RGBA{R: 52, G: 248, B: 255, A: 230},
			color.RGBA{R: 48, G: 140, B: 255, A: 230},
			color.RGBA{R: 244, G: 64, B: 212, A: 230},
			color.RGBA{R: 54, G: 230, B: 210, A: 230},
		)
		leftPent.SetStroke(2.5, color.RGBA{R: 170, G: 252, B: 255, A: 245})
		leftPent.SetCornerRadius(5)
		spawnMotionShape(motionShapeBuilder, 175, 290, 40, 40, leftPent, motionSpec{
			baseX: 175, baseY: 290, ampY: 16, speed: 1.9, rotSpeed: 0.85,
		})

		rightPent := katsu2d.NewPentagonShape(40, color.RGBA{R: 255, G: 72, B: 196, A: 220})
		rightPent.SetColor(
			color.RGBA{R: 255, G: 82, B: 204, A: 230},
			color.RGBA{R: 255, G: 204, B: 92, A: 230},
			color.RGBA{R: 132, G: 72, B: 255, A: 230},
			color.RGBA{R: 52, G: 238, B: 255, A: 230},
		)
		rightPent.SetStroke(2.5, color.RGBA{R: 255, G: 198, B: 244, A: 245})
		rightPent.SetCornerRadius(5)
		spawnMotionShape(motionShapeBuilder, 625, 290, 40, 40, rightPent, motionSpec{
			baseX: 625, baseY: 290, ampY: 16, speed: 1.9, phase: math.Pi, rotSpeed: -0.85,
		})

		// Rising cyan and magenta arcade sparks.
		cyanSpark := tm.Add(makeDiamondImage(16, color.RGBA{R: 64, G: 248, B: 255, A: 255}))
		pinkSpark := tm.Add(makeDiamondImage(16, color.RGBA{R: 255, G: 72, B: 210, A: 255}))
		rng := katsu2d.RandomWithSeed(505, 606)
		for i := range 20 {
			tex := cyanSpark
			if i%2 == 1 {
				tex = pinkSpark
			}
			sx := rng.FloatRange(36, WindowWidth-36)
			sy := rng.FloatRange(130, WindowHeight-24)
			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: sx, Y: sy}
			st.Offset = katsu2d.Point{X: 8, Y: 8}
			sc := rng.FloatRange(0.5, 1.1)
			st.Scale = katsu2d.Point{X: sc, Y: sc}
			st.Z = 4
			spriteMotionBuilder.NewEntityWith(
				st,
				katsu2d.NewSpriteComponent(tex, 16, 16),
				sceneMotionComponent{spec: motionSpec{
					baseX:    sx,
					ampX:     rng.FloatRange(6, 16),
					speed:    rng.FloatRange(1.4, 2.8),
					phase:    float64(i) * 0.55,
					rotSpeed: rng.FloatRange(-2.0, 2.0),
					wrapTop:  115,
					wrapBot:  WindowHeight - 16,
					riseRate: rng.FloatRange(28, 56),
					fadeBase: 0.65,
					fadeAmp:  0.30,
				}},
			)
		}

		spawnSceneBadge(w, "03 // NEON ARCADE", color.RGBA{R: 18, G: 8, B: 38, A: 210}, color.RGBA{R: 84, G: 248, B: 255, A: 255})
	}

	return scene, layer
}

func spawnStaticShape(b *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ShapeComponent], x, y float64, sh katsu2d.Shape) {
	t := katsu2d.NewTransformComponent()
	t.Position = katsu2d.Point{X: x, Y: y}
	b.NewEntityWith(t, katsu2d.NewShapeComponent(sh))
}

func spawnStaticShapeCentered(b *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ShapeComponent], x, y, ox, oy float64, sh katsu2d.Shape) {
	t := katsu2d.NewTransformComponent()
	t.Position = katsu2d.Point{X: x, Y: y}
	t.Offset = katsu2d.Point{X: ox, Y: oy}
	b.NewEntityWith(t, katsu2d.NewShapeComponent(sh))
}

func spawnMotionShape(b *teishoku.Builder3[katsu2d.TransformComponent, katsu2d.ShapeComponent, sceneMotionComponent], x, y, ox, oy float64, sh katsu2d.Shape, spec motionSpec) {
	t := katsu2d.NewTransformComponent()
	t.Position = katsu2d.Point{X: x, Y: y}
	t.Offset = katsu2d.Point{X: ox, Y: oy}
	b.NewEntityWith(t, katsu2d.NewShapeComponent(sh), sceneMotionComponent{spec: spec})
}

func spawnSceneBadge(w *teishoku.World, label string, bg, fg color.RGBA) {
	panel := katsu2d.NewRectangleShape(246, 36, bg)
	panel.SetCornerRadius(6, 6, 6, 6)
	panel.SetStroke(1.5, fg)

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 20, Y: WindowHeight - 54}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 143, Y: WindowHeight - 36}
	txt := katsu2d.NewTextComponent(label, 0, 14, fg)
	txt.Alignment = katsu2d.TextAlignmentMiddleCenter
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](w).NewEntityWith(tt, txt)
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 10, G: 14, B: 24, A: 216})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 74, G: 118, B: 172, A: 225})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 22, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 11, color.RGBA{R: 232, G: 240, B: 250, A: 255})
	txt.LineSpacing = 17
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func makeWindmillBladesImage(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	half := float64(size) * 0.5

	armLen := int(half) - 10
	spar := ebiten.NewImage(armLen, 6)
	spar.Fill(color.RGBA{R: 132, G: 84, B: 52, A: 255})

	sail := ebiten.NewImage(armLen-18, 22)
	sail.Fill(color.RGBA{R: 255, G: 248, B: 232, A: 242})
	sailTrim := ebiten.NewImage(armLen-18, 4)
	sailTrim.Fill(color.RGBA{R: 232, G: 162, B: 84, A: 255})

	var trimOp ebiten.DrawImageOptions
	trimOp.GeoM.Translate(0, 18)
	sail.DrawImage(sailTrim, &trimOp)
	sailTrim.Deallocate()

	var op ebiten.DrawImageOptions
	for i := range 4 {
		angle := float64(i) * (math.Pi * 0.5)

		op.GeoM.Reset()
		op.GeoM.Translate(0, -3)
		op.GeoM.Rotate(angle)
		op.GeoM.Translate(half, half)
		img.DrawImage(spar, &op)

		op.GeoM.Reset()
		op.GeoM.Translate(16, 3)
		op.GeoM.Rotate(angle)
		op.GeoM.Translate(half, half)
		img.DrawImage(sail, &op)
	}
	spar.Deallocate()
	sail.Deallocate()

	hub := ebiten.NewImage(20, 20)
	hub.Fill(color.RGBA{R: 218, G: 122, B: 64, A: 255})
	op.GeoM.Reset()
	op.GeoM.Translate(half-10, half-10)
	img.DrawImage(hub, &op)
	hub.Deallocate()

	return img
}

func makeSoftOrbImage(size int, col color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	c := float64(size) * 0.5
	for y := range size {
		for x := range size {
			dx := (float64(x) + 0.5 - c) / c
			dy := (float64(y) + 0.5 - c) / c
			d := math.Hypot(dx, dy)
			if d >= 1.0 {
				continue
			}
			glow := math.Pow(1.0-d, 2.2)
			a := uint8(float64(col.A) * glow)
			r := uint8(float64(col.R) * glow)
			g := uint8(float64(col.G) * glow)
			b := uint8(float64(col.B) * glow)
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: a})
		}
	}
	return img
}

func makeDiamondImage(size int, col color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	c := float64(size) * 0.5
	for y := range size {
		for x := range size {
			dx := math.Abs(float64(x)+0.5-c) / c
			dy := math.Abs(float64(y)+0.5-c) / c
			d := dx + dy
			if d > 1.0 {
				continue
			}
			fade := 1.0 - d*0.45
			img.Set(x, y, color.RGBA{
				R: uint8(float64(col.R) * fade),
				G: uint8(float64(col.G) * fade),
				B: uint8(float64(col.B) * fade),
				A: uint8(float64(col.A) * (1.0 - d*0.35)),
			})
		}
	}
	return img
}

func makeSynthGridImage(w, h int) *ebiten.Image {
	img := ebiten.NewImage(w, h)
	img.Fill(color.RGBA{R: 12, G: 8, B: 28, A: 255})

	// Horizontal perspective scan lines.
	rowLine := ebiten.NewImage(w, 2)
	rowLine.Fill(color.RGBA{R: 236, G: 58, B: 196, A: 170})
	var op ebiten.DrawImageOptions
	for i := range 9 {
		t := float64(i) / 8.0
		y := t * t * float64(h-4)
		op.GeoM.Reset()
		op.GeoM.Translate(0, y)
		img.DrawImage(rowLine, &op)
	}
	rowLine.Deallocate()

	// Perspective radial grid spokes converging toward horizon center.
	horizonX := float64(w) * 0.5
	for i := -9; i <= 9; i++ {
		topX := horizonX + float64(i)*38.0
		botX := horizonX + float64(i)*126.0
		drawAntiAliasedLine(img, topX, 0, botX, float64(h-1), color.RGBA{R: 52, G: 224, B: 255, A: 165})
	}

	return img
}

func drawAntiAliasedLine(dst *ebiten.Image, x0, y0, x1, y1 float64, col color.RGBA) {
	dx := x1 - x0
	dy := y1 - y0
	steps := int(max(math.Abs(dx), math.Abs(dy))) + 1
	if steps <= 0 {
		return
	}
	for i := range steps + 1 {
		t := float64(i) / float64(steps)
		px := int(math.Round(x0 + dx*t))
		py := int(math.Round(y0 + dy*t))
		if px >= 0 && py >= 0 && px < dst.Bounds().Dx() && py < dst.Bounds().Dy() {
			dst.Set(px, py, col)
		}
	}
}

func main() {
	game := NewGame()
	defer game.dispose()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
