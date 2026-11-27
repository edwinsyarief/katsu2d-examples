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
	BarCount     = 16
)

const (
	ActionPlayMusic katsu2d.Action = "play_music"
	ActionStopMusic katsu2d.Action = "stop_music"
	ActionPlaySfx   katsu2d.Action = "play_sfx"
	ActionPanLeft   katsu2d.Action = "pan_left"
	ActionPanRight  katsu2d.Action = "pan_right"
	ActionPanReset  katsu2d.Action = "pan_reset"
	ActionStack1    katsu2d.Action = "stack_1"
	ActionStack3    katsu2d.Action = "stack_3"
	ActionStack6    katsu2d.Action = "stack_6"
)

var demoBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionPlayMusic: {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionStopMusic: {katsu2d.NewKeyConfig(ebiten.KeyF)},
	ActionPlaySfx:   {katsu2d.NewKeyConfig(ebiten.KeyS)},
	ActionPanLeft:   {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionPanRight:  {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionPanReset:  {katsu2d.NewKeyConfig(ebiten.KeyR)},
	ActionStack1:    {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionStack3:    {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionStack6:    {katsu2d.NewKeyConfig(ebiten.Key3)},
}

// AudioDeckSystem drives AudioManager playback, stereo panning, animated equalizer bars,
// pad glow feedback, and HUD text via built-in ShapeComponent and TextComponent entities.
type AudioDeckSystem struct {
	audioManager *katsu2d.AudioManager
	trackID      katsu2d.TrackID
	sfxID        katsu2d.TrackID
	musicPlayID  katsu2d.PlaybackID
	hasMusicID   bool

	pan        float64
	maxStack   int
	sfxPulse   float64
	musicPulse float64
	elapsed    float64

	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	inputFilter   *teishoku.Filter[katsu2d.InputComponent]
	shapeAccess   *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ShapeComponent]
	barEntities   []teishoku.Entity
	musicPadEnt   teishoku.Entity
	sfxPadEnt     teishoku.Entity
	panKnobEnt    teishoku.Entity
	statusTextEnt teishoku.Entity
	textAccess    *teishoku.Builder[katsu2d.TextComponent]

	initialized bool
}

// Initialize caches ECS filters and builders.
func (s *AudioDeckSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.shapeAccess = teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
	s.textAccess = teishoku.NewBuilder[katsu2d.TextComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

// Update handles audio controls from InputComponent and animates the studio deck visuals.
func (s *AudioDeckSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	s.elapsed += dt

	q := s.inputFilter.Query()
	for q.Next() {
		inp := q.Get()

		if inp.IsJustPressed(ActionPlayMusic) {
			id, err := s.audioManager.FadeSound(s.trackID, s.pan, 3.0, katsu2d.AudioFadeIn, &katsu2d.StackingConfig{
				Enabled:  true,
				MaxStack: 1,
			})
			if err == nil {
				s.musicPlayID = id
				s.hasMusicID = true
				s.musicPulse = 1.0
			}
		}

		if inp.IsJustPressed(ActionStopMusic) {
			s.audioManager.StopByTrackID(s.trackID)
			s.hasMusicID = false
		}

		if inp.IsJustPressed(ActionPlaySfx) {
			_, err := s.audioManager.PlaySound(s.sfxID, s.pan, &katsu2d.StackingConfig{
				Enabled:  true,
				MaxStack: s.maxStack,
			})
			if err == nil {
				s.sfxPulse = 1.0
			}
		}

		panChanged := false
		if inp.IsPressed(ActionPanLeft) {
			s.pan = katsu2d.Clamp(s.pan-1.4*dt, -1.0, 1.0)
			panChanged = true
		}
		if inp.IsPressed(ActionPanRight) {
			s.pan = katsu2d.Clamp(s.pan+1.4*dt, -1.0, 1.0)
			panChanged = true
		}
		if inp.IsJustPressed(ActionPanReset) {
			s.pan = 0.0
			panChanged = true
		}
		if panChanged && s.hasMusicID && s.audioManager.IsPlaying(s.musicPlayID) {
			_ = s.audioManager.SetPan(s.musicPlayID, s.pan)
		}

		if inp.IsJustPressed(ActionStack1) {
			s.maxStack = 1
		} else if inp.IsJustPressed(ActionStack3) {
			s.maxStack = 3
		} else if inp.IsJustPressed(ActionStack6) {
			s.maxStack = 6
		}
	}

	s.sfxPulse = math.Max(0, s.sfxPulse-dt*3.2)
	s.musicPulse = math.Max(0, s.musicPulse-dt*1.8)

	musicPlaying := s.audioManager.IsTrackPlaying(s.trackID)
	sfxPlaying := s.audioManager.IsTrackPlaying(s.sfxID)

	// Animate equalizer spectrum bars using TransformComponent scale.
	const baseY = 300.0
	for i, barEnt := range s.barEntities {
		tr, _ := s.shapeAccess.Get(barEnt)
		if tr == nil {
			continue
		}
		norm := float64(i) / float64(BarCount-1)
		// Bias stereo bar energy according to pan (-1 left .. +1 right).
		panWeight := 1.0
		if s.pan < 0 {
			panWeight = katsu2d.Lerp(1.0, 1.0+s.pan*0.65, norm)
		} else if s.pan > 0 {
			panWeight = katsu2d.Lerp(1.0-s.pan*0.65, 1.0, norm)
		}

		level := 0.08 + 0.04*math.Sin(s.elapsed*2.5+float64(i)*0.45)
		if musicPlaying {
			wave := 0.55 + 0.35*math.Sin(s.elapsed*6.2+float64(i)*0.7) + 0.20*math.Cos(s.elapsed*11.0-float64(i)*0.4)
			level = katsu2d.Clamp(wave*panWeight, 0.12, 1.0)
		}
		if s.sfxPulse > 0 {
			distCenter := math.Abs(norm - (s.pan*0.5 + 0.5))
			bump := s.sfxPulse * math.Max(0, 1.0-distCenter*2.2) * 0.85
			level = katsu2d.Clamp(level+bump, 0.08, 1.15)
		}

		tr.Scale.Y = level
		tr.Position.Y = baseY - 120.0*level
	}

	// Highlight active pad borders via ShapeComponent.
	if _, sh := s.shapeAccess.Get(s.musicPadEnt); sh != nil {
		if rect, ok := sh.Shape.(*katsu2d.RectangleShape); ok {
			if musicPlaying {
				rect.SetStroke(3, color.RGBA{R: 84, G: 224, B: 176, A: 255})
			} else {
				rect.SetStroke(2, color.RGBA{R: 62, G: 96, B: 128, A: 220})
			}
		}
	}
	if _, sh := s.shapeAccess.Get(s.sfxPadEnt); sh != nil {
		if rect, ok := sh.Shape.(*katsu2d.RectangleShape); ok {
			if sfxPlaying || s.sfxPulse > 0.1 {
				rect.SetStroke(3, color.RGBA{R: 255, G: 184, B: 74, A: 255})
			} else {
				rect.SetStroke(2, color.RGBA{R: 128, G: 92, B: 62, A: 220})
			}
		}
	}

	// Move stereo pan knob along track (x = 180..620).
	if knobTr, _ := s.shapeAccess.Get(s.panKnobEnt); knobTr != nil {
		knobTr.Position.X = 400 + s.pan*210 - 11
	}

	if statusTxt := s.textAccess.Get(s.statusTextEnt); statusTxt != nil {
		state := "IDLE"
		if musicPlaying {
			state = "PLAYING (FADE-IN)"
		}
		statusTxt.Caption = fmt.Sprintf(
			"MUSIC: %s   |   STEREO PAN: %+.2f   |   SFX MAX STACK: %d",
			state, s.pan, s.maxStack,
		)
	}

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			txt.Caption = fmt.Sprintf(
				"AUDIO STUDIO DECK  |  FPS: %.0f  |  Pan [A/D/R]: %+.2f  |  Stack [1-3]: %d\n"+
					"[Space] Fade-In Piano Music  |  [F] Stop Music  |  [S] Play Wood-Step SFX",
				ebiten.ActualFPS(),
				s.pan,
				s.maxStack,
			)
		}
	}
}

// Game holds the engine instance for the audio studio deck example.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame initializes the AudioManager, loads tracks from the shared asset bundle, builds the studio deck UI, and starts the scene.
func NewGame(engine *katsu2d.Engine) *Game {
	g := &Game{engine: engine}

	am := g.engine.AudioManager()
	trackID, err := am.LoadFromAssetPacker("audio/piano.ogg")
	if err != nil {
		log.Fatalf("failed to load audio/piano.ogg: %v", err)
	}
	sfxID, err := am.LoadFromAssetPacker("audio/wood-step.mp3")
	if err != nil {
		log.Fatalf("failed to load audio/wood-step.mp3: %v", err)
	}

	globalWorld := g.engine.World()
	hudTextEnt := buildHUD(globalWorld, 620, 52)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	deckSys := &AudioDeckSystem{
		audioManager: am,
		trackID:      trackID,
		sfxID:        sfxID,
		maxStack:     3,
		hudWorld:     globalWorld,
		hudTextEnt:   hudTextEnt,
	}

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(deckSys)
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(demoBindings),
		)

		shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world)
		textBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world)

		// Studio deck chassis backdrop.
		chassis := katsu2d.NewRectangleShape(720, 464, color.RGBA{R: 22, G: 27, B: 40, A: 255})
		chassis.SetCornerRadius(14, 14, 14, 14)
		chassis.SetStroke(2, color.RGBA{R: 48, G: 62, B: 88, A: 255})
		ct := katsu2d.NewTransformComponent()
		ct.Position = katsu2d.Point{X: 40, Y: 96}
		shapeBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(chassis))

		// Spectrum analyzer bay.
		bay := katsu2d.NewRectangleShape(656, 176, color.RGBA{R: 13, G: 17, B: 26, A: 255})
		bay.SetCornerRadius(10, 10, 10, 10)
		bay.SetStroke(1.5, color.RGBA{R: 40, G: 54, B: 78, A: 255})
		bt := katsu2d.NewTransformComponent()
		bt.Position = katsu2d.Point{X: 72, Y: 138}
		shapeBuilder.NewEntityWith(bt, katsu2d.NewShapeComponent(bay))

		// 16 gradient equalizer bars.
		deckSys.barEntities = make([]teishoku.Entity, 0, BarCount)
		for i := range BarCount {
			bar := katsu2d.NewRectangleShape(28, 120, color.RGBA{R: 64, G: 204, B: 228, A: 255})
			bar.SetCornerRadius(4, 4, 2, 2)
			bar.SetColor(
				color.RGBA{R: 92, G: 236, B: 192, A: 255},
				color.RGBA{R: 92, G: 236, B: 192, A: 255},
				color.RGBA{R: 44, G: 122, B: 214, A: 255},
				color.RGBA{R: 44, G: 122, B: 214, A: 255},
			)
			tr := katsu2d.NewTransformComponent()
			tr.Position = katsu2d.Point{X: 94 + float64(i)*39, Y: 280}
			tr.Scale = katsu2d.Point{X: 1, Y: 0.15}
			deckSys.barEntities = append(deckSys.barEntities, shapeBuilder.NewEntityWith(tr, katsu2d.NewShapeComponent(bar)))
		}

		// Live status strip.
		st := katsu2d.NewTransformComponent()
		st.Position = katsu2d.Point{X: 400, Y: 118}
		statusTxt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 170, G: 204, B: 238, A: 255})
		statusTxt.Alignment = katsu2d.TextAlignmentMiddleCenter
		deckSys.statusTextEnt = textBuilder.NewEntityWith(st, statusTxt)

		// Stereo pan rail & knob.
		rail := katsu2d.NewRectangleShape(440, 8, color.RGBA{R: 40, G: 52, B: 74, A: 255})
		rail.SetCornerRadius(4, 4, 4, 4)
		rt := katsu2d.NewTransformComponent()
		rt.Position = katsu2d.Point{X: 180, Y: 350}
		shapeBuilder.NewEntityWith(rt, katsu2d.NewShapeComponent(rail))

		knob := katsu2d.NewCircleShape(11, color.RGBA{R: 92, G: 214, B: 248, A: 255})
		knob.SetStroke(2.5, color.RGBA{R: 236, G: 246, B: 255, A: 255})
		kt := katsu2d.NewTransformComponent()
		kt.Position = katsu2d.Point{X: 400 - 11, Y: 354 - 11}
		deckSys.panKnobEnt = shapeBuilder.NewEntityWith(kt, katsu2d.NewShapeComponent(knob))

		addCenteredText(textBuilder, "LEFT [A]", 122, 354, 12, color.RGBA{R: 160, G: 178, B: 206, A: 255})
		addCenteredText(textBuilder, "RIGHT [D]", 678, 354, 12, color.RGBA{R: 160, G: 178, B: 206, A: 255})

		// Music Pad (left).
		musicPad := katsu2d.NewRectangleShape(308, 126, color.RGBA{R: 26, G: 44, B: 56, A: 255})
		musicPad.SetCornerRadius(12, 12, 12, 12)
		musicPad.SetColor(
			color.RGBA{R: 30, G: 54, B: 68, A: 255},
			color.RGBA{R: 26, G: 42, B: 58, A: 255},
			color.RGBA{R: 18, G: 30, B: 44, A: 255},
			color.RGBA{R: 22, G: 38, B: 52, A: 255},
		)
		musicPad.SetStroke(2, color.RGBA{R: 62, G: 96, B: 128, A: 220})
		mpt := katsu2d.NewTransformComponent()
		mpt.Position = katsu2d.Point{X: 72, Y: 398}
		deckSys.musicPadEnt = shapeBuilder.NewEntityWith(mpt, katsu2d.NewShapeComponent(musicPad))

		addCenteredText(textBuilder, "MUSIC PAD  —  piano.ogg", 226, 434, 14, color.RGBA{R: 128, G: 238, B: 196, A: 255})
		addCenteredText(textBuilder, "[Space] Fade-In (3.0s)   |   [F] Stop", 226, 474, 12, color.RGBA{R: 210, G: 224, B: 236, A: 255})

		// SFX Pad (right).
		sfxPad := katsu2d.NewRectangleShape(308, 126, color.RGBA{R: 48, G: 36, B: 28, A: 255})
		sfxPad.SetCornerRadius(12, 12, 12, 12)
		sfxPad.SetColor(
			color.RGBA{R: 62, G: 44, B: 30, A: 255},
			color.RGBA{R: 48, G: 34, B: 26, A: 255},
			color.RGBA{R: 34, G: 24, B: 20, A: 255},
			color.RGBA{R: 44, G: 30, B: 24, A: 255},
		)
		sfxPad.SetStroke(2, color.RGBA{R: 128, G: 92, B: 62, A: 220})
		spt := katsu2d.NewTransformComponent()
		spt.Position = katsu2d.Point{X: 420, Y: 398}
		deckSys.sfxPadEnt = shapeBuilder.NewEntityWith(spt, katsu2d.NewShapeComponent(sfxPad))

		addCenteredText(textBuilder, "SFX PAD  —  wood-step.mp3", 574, 434, 14, color.RGBA{R: 255, G: 198, B: 96, A: 255})
		addCenteredText(textBuilder, "[S] Trigger SFX   |   [1/2/3] Max Stack", 574, 474, 12, color.RGBA{R: 234, G: 222, B: 208, A: 255})
	}

	g.engine.AddScene("audio", scene)
	g.engine.SwitchScene("audio")

	return g
}

func addCenteredText(b *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.TextComponent], caption string, x, y, size float64, col color.RGBA) {
	t := katsu2d.NewTransformComponent()
	t.Position = katsu2d.Point{X: x, Y: y}
	txt := katsu2d.NewTextComponent(caption, 0, size, col)
	txt.Alignment = katsu2d.TextAlignmentMiddleCenter
	b.NewEntityWith(t, txt)
}

func buildHUD(world *teishoku.World, width, height float32) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(width, height, color.RGBA{R: 12, G: 16, B: 26, A: 220})
	panel.SetCornerRadius(8, 8, 8, 8)
	panel.SetStroke(1.5, color.RGBA{R: 72, G: 124, B: 176, A: 220})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 12, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 24, Y: 20}
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 232, G: 240, B: 250, A: 255})
	txt.LineSpacing = 18
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func main() {
	engine := katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Audio Studio Deck"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 15, G: 18, B: 28, A: 255}),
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
