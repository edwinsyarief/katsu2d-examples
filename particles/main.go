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
// stage layer, overlay HUD text entity, and procedural particle textures.
func NewParticleDemoSystem(
	stageLayer *katsu2d.LayerSystem,
	hudWorld *teishoku.World,
	hudTextEnt teishoku.Entity,
	rainTexID, sparkTexID int,
) *ParticleDemoSystem {
	return &ParticleDemoSystem{
		stageLayer:     stageLayer,
		hudWorld:       hudWorld,
		hudTextEnt:     hudTextEnt,
		rainTexID:      rainTexID,
		sparkTexID:     sparkTexID,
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
		em := katsu2d.SmokePreset([]int{s.sparkTexID})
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
		em.MinScale = 0.9
		em.MaxScale = 1.5
		em.TargetScaleMin = 2.4
		em.TargetScaleMax = 3.4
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

// NewGame configures the engine, procedural stage backdrop, overlay HUD, and particle scene.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Particle VFX Stage"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 12, G: 15, B: 22, A: 255}),
	)

	tm := g.engine.TextureManager()
	hudWorld := g.engine.World()

	backdropTexID := tm.Add(makeStageBackdropImage(WindowWidth, WindowHeight))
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

	sparkTexID := tm.Add(makeSparkImage(16))
	rainTexID := tm.Add(makeRainImage(3, 12))

	stageLayer := katsu2d.NewLayerSystem(
		StageWidth, StageHeight,
		katsu2d.AddSystem(katsu2d.NewParticleRenderSystem()),
	)

	demoSys := NewParticleDemoSystem(stageLayer, hudWorld, hudTextEnt, rainTexID, sparkTexID)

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

func makeSparkImage(size int) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	pixels := make([]byte, size*size*4)
	half := float64(size) * 0.5

	for y := range size {
		dy := (float64(y) + 0.5) - half
		for x := range size {
			dx := (float64(x) + 0.5) - half
			r := math.Hypot(dx, dy) / half
			if r >= 1.0 {
				continue
			}
			inv := 1.0 - r
			alpha := 0.68*inv*inv + 0.32*inv*inv*inv
			a := byte(katsu2d.Clamp(alpha*255.0, 0, 255))
			idx := (y*size + x) * 4
			pixels[idx], pixels[idx+1], pixels[idx+2], pixels[idx+3] = a, a, a, a
		}
	}

	img.WritePixels(pixels)
	return img
}

func makeRainImage(width, height int) *ebiten.Image {
	img := ebiten.NewImage(width, height)
	pixels := make([]byte, width*height*4)
	halfW := float64(width) * 0.5

	for y := range height {
		v := (float64(y) + 0.5) / float64(height)
		// Taper from faint top tail to crisp droplet tip near the bottom.
		vAlpha := math.Pow(v, 0.75)
		if y == height-1 {
			vAlpha *= 0.65
		}
		for x := range width {
			dx := math.Abs((float64(x)+0.5)-halfW) / halfW
			hAlpha := katsu2d.Clamp(1.0-dx*0.72, 0, 1)
			a := byte(katsu2d.Clamp(vAlpha*hAlpha*255.0, 0, 255))
			idx := (y*width + x) * 4
			pixels[idx], pixels[idx+1], pixels[idx+2], pixels[idx+3] = a, a, a, a
		}
	}

	img.WritePixels(pixels)
	return img
}

func makeStageBackdropImage(width, height int) *ebiten.Image {
	img := ebiten.NewImage(width, height)
	pixels := make([]byte, width*height*4)

	const horizonY = 396.0
	cx := float64(width) * 0.5
	floorGlowY := 418.0

	for y := range height {
		fy := float64(y)
		for x := range width {
			fx := float64(x)

			var r, g, b float64
			if fy < horizonY {
				t := fy / horizonY
				r = katsu2d.Lerp(11, 22, t)
				g = katsu2d.Lerp(14, 28, t)
				b = katsu2d.Lerp(23, 42, t)

				// Subtle vertical chamber ribs.
				rib := math.Abs(math.Mod(fx+24, 160) - 80)
				if rib < 2.0 {
					r += 3.5
					g += 4.5
					b += 7.0
				}
			} else {
				t := (fy - horizonY) / (float64(height) - horizonY)
				r = katsu2d.Lerp(19, 9, t)
				g = katsu2d.Lerp(24, 11, t)
				b = katsu2d.Lerp(35, 18, t)

				// Perspective floor grid lines converging toward center horizon.
				depth := (fy - horizonY) + 28.0
				perspX := (fx - cx) / depth
				if math.Abs(math.Mod(perspX*12.0+100.0, 1.0)-0.5) > 0.475 {
					r += 5.0 * (1.0 - t)
					g += 7.0 * (1.0 - t)
					b += 11.0 * (1.0 - t)
				}
				rowSpacing := math.Mod(math.Sqrt(depth)*3.2, 1.0)
				if rowSpacing < 0.055 {
					r += 4.0 * (1.0 - t)
					g += 6.0 * (1.0 - t)
					b += 9.0 * (1.0 - t)
				}
			}

			// Radial floor glow centered beneath the brazier.
			dx := (fx - cx) / 260.0
			dy := (fy - floorGlowY) / 120.0
			glowDist := math.Hypot(dx, dy)
			if glowDist < 1.0 {
				glow := math.Pow(1.0-glowDist, 2.2)
				r += 20.0 * glow
				g += 28.0 * glow
				b += 44.0 * glow
			}

			// Soft chamber vignette toward edges.
			vx := (fx - cx) / cx
			vy := (fy - float64(height)*0.5) / (float64(height) * 0.5)
			vig := katsu2d.Clamp(1.0-0.36*(vx*vx*0.75+vy*vy), 0.45, 1.0)

			idx := (y*width + x) * 4
			pixels[idx] = byte(katsu2d.Clamp(r*vig, 0, 255))
			pixels[idx+1] = byte(katsu2d.Clamp(g*vig, 0, 255))
			pixels[idx+2] = byte(katsu2d.Clamp(b*vig, 0, 255))
			pixels[idx+3] = 255
		}
	}
	img.WritePixels(pixels)

	// Side architectural pillars and subtle chamber accent lines.
	drawFilledRect(img, 0, 0, 38, height, color.RGBA{R: 10, G: 13, B: 20, A: 255})
	drawFilledRect(img, width-38, 0, 38, height, color.RGBA{R: 10, G: 13, B: 20, A: 255})
	drawFilledRect(img, 38, 0, 2, height, color.RGBA{R: 38, G: 50, B: 72, A: 255})
	drawFilledRect(img, width-40, 0, 2, height, color.RGBA{R: 38, G: 50, B: 72, A: 255})
	drawFilledRect(img, 40, int(horizonY)-1, width-80, 2, color.RGBA{R: 44, G: 58, B: 82, A: 255})

	// Central stone pedestal and brazier positioned right under (400, 350) / stage (200, 175).
	centerX := width / 2
	// Pedestal shadow ellipse strip.
	drawFilledRect(img, centerX-92, 434, 184, 12, color.RGBA{R: 6, G: 8, B: 14, A: 190})
	// Lower stone plinth.
	drawFilledRect(img, centerX-76, 420, 152, 18, color.RGBA{R: 28, G: 34, B: 48, A: 255})
	drawFilledRect(img, centerX-76, 420, 152, 2, color.RGBA{R: 64, G: 78, B: 104, A: 255})
	// Middle stone tier.
	drawFilledRect(img, centerX-56, 396, 112, 24, color.RGBA{R: 34, G: 42, B: 58, A: 255})
	drawFilledRect(img, centerX-56, 396, 112, 2, color.RGBA{R: 74, G: 90, B: 118, A: 255})
	// Pedestal accent rune bar.
	drawFilledRect(img, centerX-28, 407, 56, 3, color.RGBA{R: 72, G: 124, B: 172, A: 210})
	// Brazier stem.
	drawFilledRect(img, centerX-22, 378, 44, 18, color.RGBA{R: 24, G: 30, B: 42, A: 255})
	// Brazier bowl & metallic rim.
	drawFilledRect(img, centerX-48, 362, 96, 16, color.RGBA{R: 30, G: 36, B: 50, A: 255})
	drawFilledRect(img, centerX-54, 356, 108, 6, color.RGBA{R: 68, G: 82, B: 108, A: 255})
	drawFilledRect(img, centerX-54, 356, 108, 2, color.RGBA{R: 110, G: 130, B: 162, A: 255})
	// Inner ember basin highlight.
	drawFilledRect(img, centerX-40, 358, 80, 4, color.RGBA{R: 48, G: 32, B: 28, A: 255})

	return img
}

func drawFilledRect(dst *ebiten.Image, x, y, w, h int, col color.RGBA) {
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

func main() {
	game := NewGame()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
