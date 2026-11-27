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

	StageWidth   = 400
	StageHeight  = 300
	StageCenterX = 200.0
	StageCenterY = 175.0

	RainOriginX = 0.0
	RainOriginY = -10.0

	BurstAmount = 120
)

const (
	presetFire = iota
	presetRain
	presetSmoke
	presetExplosion
	presetWhimsical
)

var particleTypes = []string{"Fire", "Rain", "Smoke", "Explosion", "Whimsical"}

const (
	ActionPrevPreset      katsu2d.Action = "prev_preset"
	ActionNextPreset      katsu2d.Action = "next_preset"
	ActionPresetFire      katsu2d.Action = "preset_fire"
	ActionPresetRain      katsu2d.Action = "preset_rain"
	ActionPresetSmoke     katsu2d.Action = "preset_smoke"
	ActionPresetExplosion katsu2d.Action = "preset_explosion"
	ActionPresetWhimsical katsu2d.Action = "preset_whimsical"
	ActionBurst           katsu2d.Action = "burst"
	ActionMoveEmitter     katsu2d.Action = "move_emitter"
	ActionResetEmitter    katsu2d.Action = "reset_emitter"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionPrevPreset:      {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionNextPreset:      {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionPresetFire:      {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionPresetRain:      {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionPresetSmoke:     {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionPresetExplosion: {katsu2d.NewKeyConfig(ebiten.Key4)},
	ActionPresetWhimsical: {katsu2d.NewKeyConfig(ebiten.Key5)},
	ActionBurst:           {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionMoveEmitter:     {katsu2d.NewKeyConfig(ebiten.MouseButtonLeft)},
	ActionResetEmitter:    {katsu2d.NewKeyConfig(ebiten.KeyR)},
}

// ParticleDemoSystem handles preset switching, burst triggers, cursor emitter
// placement via InputComponent, and dynamic HUD telemetry updates.
type ParticleDemoSystem struct {
	stageLayer *katsu2d.LayerSystem
	hudWorld   *teishoku.World
	hudTextEnt teishoku.Entity
	rainTexID  int
	sparkTexID int
	smokeTexID int

	selectedParticle int
	prevParticle     int
	restoreActive    bool
	emitterDisplay   katsu2d.Point

	inputFilter   *teishoku.Filter[katsu2d.InputComponent]
	pFilter       *teishoku.Filter[katsu2d.ParticleComponent]
	emFilter      *teishoku.Filter[katsu2d.ParticleEmitterComponent]
	emBuilder     *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent]
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]
	entities      []teishoku.Entity
	initialized   bool
}

// NewParticleDemoSystem creates a ParticleDemoSystem wired to the scaled particle
// stage layer, overlay HUD text entity, and bundled particle textures.
func NewParticleDemoSystem(
	stageLayer *katsu2d.LayerSystem,
	hudWorld *teishoku.World,
	hudTextEnt teishoku.Entity,
	rainTexID, sparkTexID, smokeTexID int,
) *ParticleDemoSystem {
	return &ParticleDemoSystem{
		stageLayer:     stageLayer,
		hudWorld:       hudWorld,
		hudTextEnt:     hudTextEnt,
		rainTexID:      rainTexID,
		sparkTexID:     sparkTexID,
		smokeTexID:     smokeTexID,
		emitterDisplay: katsu2d.Point{X: StageCenterX, Y: StageCenterY},
	}
}

// Initialize caches ECS filters, component builders, and HUD text access.
func (s *ParticleDemoSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.pFilter = teishoku.NewFilter[katsu2d.ParticleComponent](w)
	s.emFilter = teishoku.NewFilter[katsu2d.ParticleEmitterComponent](w)
	s.emBuilder = teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update processes InputComponent actions, updates emitter state, and refreshes the HUD.
func (s *ParticleDemoSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}

	if s.restoreActive {
		s.restoreActive = false
		if s.selectedParticle != presetExplosion {
			s.setEmitterActive(true)
		}
	}

	var inp *katsu2d.InputComponent
	chunks := s.inputFilter.Chunks()
	for chunks.Next() {
		inputs := chunks.Get()
		if len(inputs) > 0 {
			inp = &inputs[0]
			break
		}
	}

	if inp != nil {
		if inp.IsJustPressed(ActionPrevPreset) {
			s.selectedParticle = (s.selectedParticle - 1 + len(particleTypes)) % len(particleTypes)
		}
		if inp.IsJustPressed(ActionNextPreset) {
			s.selectedParticle = (s.selectedParticle + 1) % len(particleTypes)
		}
		if inp.IsJustPressed(ActionPresetFire) {
			s.selectedParticle = presetFire
		} else if inp.IsJustPressed(ActionPresetRain) {
			s.selectedParticle = presetRain
		} else if inp.IsJustPressed(ActionPresetSmoke) {
			s.selectedParticle = presetSmoke
		} else if inp.IsJustPressed(ActionPresetExplosion) {
			s.selectedParticle = presetExplosion
		} else if inp.IsJustPressed(ActionPresetWhimsical) {
			s.selectedParticle = presetWhimsical
		}

		if s.selectedParticle != s.prevParticle {
			s.prevParticle = s.selectedParticle
			s.restoreActive = false
			s.applyPreset(w, s.selectedParticle)
		} else {
			if inp.IsJustPressed(ActionResetEmitter) {
				s.resetEmitterPosition()
			}

			if inp.IsJustPressed(ActionMoveEmitter) && s.stageLayer != nil {
				cursor := s.stageLayer.ScaleCursorPosition()
				cx := katsu2d.Clamp(cursor.X, 0, StageWidth)
				cy := katsu2d.Clamp(cursor.Y, 0, StageHeight)
				if s.selectedParticle != presetRain {
					s.moveEmitterTo(cx, cy, s.selectedParticle == presetExplosion)
				}
			}

			if inp.IsJustPressed(ActionBurst) {
				s.triggerBurst()
			}
		}
	}

	s.updateHUD()
}

func (s *ParticleDemoSystem) setEmitterActive(active bool) {
	s.entities = append(s.entities[:0], s.emFilter.Entities()...)
	for _, entity := range s.entities {
		_, em := s.emBuilder.Get(entity)
		if em == nil {
			continue
		}
		em.Active = active
	}
}

func (s *ParticleDemoSystem) triggerBurst() {
	s.entities = append(s.entities[:0], s.emFilter.Entities()...)
	for _, entity := range s.entities {
		_, em := s.emBuilder.Get(entity)
		if em == nil {
			continue
		}
		// ParticleEmitterSystem processes BurstCount only when Active is false;
		// pause continuous emission for one tick on active presets so the burst fires cleanly.
		if em.Active {
			em.Active = false
			s.restoreActive = true
		}
		em.BurstCount = BurstAmount
	}
}

func (s *ParticleDemoSystem) moveEmitterTo(cx, cy float64, detonate bool) {
	s.entities = append(s.entities[:0], s.emFilter.Entities()...)
	for _, entity := range s.entities {
		transform, em := s.emBuilder.Get(entity)
		if transform == nil || em == nil {
			continue
		}
		transform.Position = katsu2d.Point{
			X: cx - em.ParticleSpawnOffset.X*0.5,
			Y: cy - em.ParticleSpawnOffset.Y*0.5,
		}
		transform.IsDirty = true
		s.emitterDisplay = katsu2d.Point{X: cx, Y: cy}
		if detonate {
			em.BurstCount = BurstAmount
		}
	}
}

func (s *ParticleDemoSystem) resetEmitterPosition() {
	if s.selectedParticle == presetRain {
		s.entities = append(s.entities[:0], s.emFilter.Entities()...)
		for _, entity := range s.entities {
			transform, _ := s.emBuilder.Get(entity)
			if transform == nil {
				continue
			}
			transform.Position = katsu2d.Point{X: RainOriginX, Y: RainOriginY}
			transform.IsDirty = true
		}
		s.emitterDisplay = katsu2d.Point{X: StageCenterX, Y: RainOriginY}
		return
	}
	s.moveEmitterTo(StageCenterX, StageCenterY, false)
}

func (s *ParticleDemoSystem) applyPreset(w *teishoku.World, presetIndex int) {
	s.entities = append(s.entities[:0], s.emFilter.Entities()...)
	for _, entity := range s.entities {
		transform, _ := s.emBuilder.Get(entity)
		if transform == nil {
			continue
		}
		preset := s.buildPreset(presetIndex, transform)
		transform.IsDirty = true
		teishoku.SetComponent(w, entity, *preset)
	}
}

func (s *ParticleDemoSystem) buildPreset(presetIndex int, transform *katsu2d.TransformComponent) *katsu2d.ParticleEmitterComponent {
	switch presetIndex {
	case presetRain:
		em := katsu2d.RainPreset(s.rainTexID)
		em.MaxParticles = 1400
		em.EmitRate = 480
		em.ParticleLifetime = 1.05
		em.InitialColorMin = color.RGBA{R: 135, G: 190, B: 255, A: 195}
		em.InitialColorMax = color.RGBA{R: 185, G: 225, B: 255, A: 245}
		em.TargetColorMin = color.RGBA{R: 90, G: 145, B: 230, A: 0}
		em.TargetColorMax = color.RGBA{R: 120, G: 175, B: 255, A: 0}
		em.MinScale = 0.75
		em.MaxScale = 1.3
		em.InitialParticleSpeedMin = 10
		em.InitialParticleSpeedMax = 45
		em.DirectionMode = katsu2d.ParticleDirectionModeLinear
		em.Gravity = katsu2d.V(0, 560)
		em.ParticleSpawnOffset = katsu2d.V(StageWidth, 0)
		transform.Position = katsu2d.Point{X: RainOriginX, Y: RainOriginY}
		s.emitterDisplay = katsu2d.Point{X: StageCenterX, Y: RainOriginY}
		return em

	case presetSmoke:
		em := katsu2d.SmokePreset([]int{s.smokeTexID})
		em.EmitRate = 32
		em.MaxParticles = 450
		em.ParticleLifetime = 3.2
		em.ParticleSpawnOffset = katsu2d.V(18, 6)
		em.InitialParticleSpeedMin = 6
		em.InitialParticleSpeedMax = 16
		em.InitialColorMin = color.RGBA{R: 150, G: 158, B: 172, A: 135}
		em.InitialColorMax = color.RGBA{R: 192, G: 198, B: 212, A: 165}
		em.TargetColorMin = color.RGBA{R: 62, G: 68, B: 82, A: 0}
		em.TargetColorMax = color.RGBA{R: 88, G: 94, B: 110, A: 0}
		em.FadeMode = katsu2d.ParticleFadeModeFadeInOut
		em.ScaleMode = katsu2d.ParticleScaleModeScaleOut
		em.MinScale = 0.65
		em.MaxScale = 1.05
		em.TargetScaleMin = 1.6
		em.TargetScaleMax = 2.2
		em.DirectionMode = katsu2d.ParticleDirectionModeNoise
		em.NoiseFactor = 0.35
		em.Gravity = katsu2d.V(8, -32)
		s.centerTransformOnStage(transform, em)
		return em

	case presetExplosion:
		em := katsu2d.ExplosionPreset([]int{s.sparkTexID})
		em.BurstCount = BurstAmount
		em.MaxParticles = 700
		em.ParticleLifetime = 0.85
		em.ParticleSpawnOffset = katsu2d.V(4, 4)
		em.InitialParticleSpeedMin = 55
		em.InitialParticleSpeedMax = 185
		em.InitialColorMin = color.RGBA{R: 255, G: 220, B: 95, A: 255}
		em.InitialColorMax = color.RGBA{R: 255, G: 120, B: 30, A: 255}
		em.TargetColorMin = color.RGBA{R: 220, G: 30, B: 10, A: 0}
		em.TargetColorMax = color.RGBA{R: 255, G: 60, B: 15, A: 0}
		em.ScaleMode = katsu2d.ParticleScaleModeScaleOut
		em.MinScale = 0.65
		em.MaxScale = 1.35
		em.TargetScaleMin = 0.05
		em.TargetScaleMax = 0.2
		em.Gravity = katsu2d.V(0, 140)
		s.centerTransformOnStage(transform, em)
		return em

	case presetWhimsical:
		em := katsu2d.WhimsicalPreset(s.sparkTexID)
		em.EmitRate = 80
		em.MaxParticles = 550
		em.ParticleLifetime = 2.8
		em.ParticleSpawnOffset = katsu2d.V(24, 16)
		em.InitialParticleSpeedMin = 15
		em.InitialParticleSpeedMax = 38
		em.InitialColorMin = color.RGBA{R: 255, G: 95, B: 235, A: 245}
		em.InitialColorMax = color.RGBA{R: 80, G: 240, B: 255, A: 245}
		em.TargetColorMin = color.RGBA{R: 255, G: 225, B: 90, A: 0}
		em.TargetColorMax = color.RGBA{R: 110, G: 255, B: 165, A: 0}
		em.MinScale = 0.45
		em.MaxScale = 1.0
		em.TargetScaleMin = 0.1
		em.TargetScaleMax = 0.35
		em.NoiseFactor = 0.25
		em.Gravity = katsu2d.V(0, -18)
		s.centerTransformOnStage(transform, em)
		return em

	default:
		em := katsu2d.FirePreset(s.sparkTexID)
		em.EmitRate = 240
		em.MaxParticles = 700
		em.ParticleLifetime = 1.15
		em.ParticleSpawnOffset = katsu2d.V(26, 8)
		em.InitialParticleSpeedMin = 8
		em.InitialParticleSpeedMax = 24
		em.InitialColorMin = color.RGBA{R: 255, G: 240, B: 110, A: 255}
		em.InitialColorMax = color.RGBA{R: 255, G: 135, B: 25, A: 255}
		em.TargetColorMin = color.RGBA{R: 220, G: 40, B: 10, A: 0}
		em.TargetColorMax = color.RGBA{R: 255, G: 70, B: 10, A: 0}
		em.ScaleMode = katsu2d.ParticleScaleModeScaleInOut
		em.MinScale = 0.7
		em.MaxScale = 1.25
		em.TargetScaleMin = 0.15
		em.TargetScaleMax = 0.35
		em.Gravity = katsu2d.V(0, -140)
		s.centerTransformOnStage(transform, em)
		return em
	}
}

func (s *ParticleDemoSystem) centerTransformOnStage(transform *katsu2d.TransformComponent, em *katsu2d.ParticleEmitterComponent) {
	transform.Position = katsu2d.Point{
		X: StageCenterX - em.ParticleSpawnOffset.X*0.5,
		Y: StageCenterY - em.ParticleSpawnOffset.Y*0.5,
	}
	s.emitterDisplay = katsu2d.Point{X: StageCenterX, Y: StageCenterY}
}

func (s *ParticleDemoSystem) updateHUD() {
	if s.hudTextAccess == nil {
		return
	}
	txt := s.hudTextAccess.Get(s.hudTextEnt)
	if txt == nil {
		return
	}

	blendLabel := "Additive"
	if s.selectedParticle == presetRain || s.selectedParticle == presetSmoke {
		blendLabel = "Alpha"
	}

	posLabel := fmt.Sprintf("(%.0f, %.0f)", s.emitterDisplay.X, s.emitterDisplay.Y)
	if s.selectedParticle == presetRain {
		posLabel = "Top [0..400, -10]"
	}

	txt.Caption = fmt.Sprintf(
		"PARTICLE VFX STAGE  |  FPS: %.0f  |  Particles: %d  |  Preset [%d/5]: %s\n"+
			"Emitter: %s  |  Blend: %s  |  [Q/E] Cycle  |  [1-5] Select\n"+
			"[Space] Burst (%d)  |  [LClick] Move / Detonate  |  [R] Reset Center",
		ebiten.ActualFPS(),
		s.pFilter.Count(),
		s.selectedParticle+1,
		particleTypes[s.selectedParticle],
		posLabel,
		blendLabel,
		BurstAmount,
	)
}

// Game holds the engine instance for the particle VFX stage example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame configures the engine, stage backdrop, overlay HUD, and particle scene.
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	tm := g.engine.TextureManager()
	hudWorld := g.engine.World()

	backdropTexID := tm.LoadFromAssetPacker("backdrops/vfx_stage_bg.png")
	bt := katsu2d.NewTransformComponent()
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](hudWorld).NewEntityWith(
		bt,
		katsu2d.NewSpriteComponent(backdropTexID, WindowWidth, WindowHeight),
	)

	hudTextEnt := buildHUD(hudWorld, 636, 72)

	g.engine.AddBackgroundSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		),
	)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	sparkTexID := tm.LoadFromAssetPacker("textures/particle_spark.png")
	smokeTexID := tm.LoadFromAssetPacker("textures/particle_smoke.png")
	rainTexID := tm.LoadFromAssetPacker("textures/particle_rain.png")

	stageLayer := katsu2d.NewLayerSystem(
		StageWidth, StageHeight,
		katsu2d.AddSystem(katsu2d.NewParticleRenderSystem()),
	)

	demoSys := NewParticleDemoSystem(stageLayer, hudWorld, hudTextEnt, rainTexID, sparkTexID, smokeTexID)

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(demoSys)
	scene.AddSystem(katsu2d.NewParticleEmitterSystem())
	scene.AddSystem(katsu2d.NewParticleUpdateSystem())
	scene.AddSystem(stageLayer)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		emitterTransform := katsu2d.NewTransformComponent()
		firePreset := demoSys.buildPreset(presetFire, &emitterTransform)

		teishoku.NewBuilder3[
			katsu2d.TransformComponent,
			katsu2d.ParticleEmitterComponent,
			katsu2d.InputComponent,
		](world).NewEntityWith(
			emitterTransform,
			*firePreset,
			katsu2d.NewInputComponent(demoBindings),
		)
	}

	g.engine.AddScene("particles", scene)
	g.engine.SwitchScene("particles")

	return g
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 10, G: 14, B: 22, A: 215})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 64, G: 98, B: 140, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 230, G: 238, B: 248, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Particle VFX Stage"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 12, G: 15, B: 22, A: 255}),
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
