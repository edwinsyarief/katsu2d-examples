package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	"github.com/edwinsyarief/katsu2d"
	"github.com/edwinsyarief/teishoku"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	WindowWidth  = 960
	WindowHeight = 600

	ChunksX   = 8
	ChunksY   = 8
	ChunkSize = 16
	TileSize  = 32

	WorldWidth  = ChunksX * ChunkSize * TileSize // 4096
	WorldHeight = ChunksY * ChunkSize * TileSize // 4096

	WorldStorageDir  = "./worlds"
	EmeraldWorldName = "emerald_realms"
	EmeraldSeed      = int64(202601)
	CrimsonWorldName = "crimson_wilds"
	CrimsonSeed      = int64(778899)
	TitleSceneName   = "title"

	PlayerWidth  = 32
	PlayerHeight = 32
	TagPlayer    = "player"

	MinimapSize = ChunksX * ChunkSize // 128
	MinimapX    = WindowWidth - 12 - MinimapSize - 6
	MinimapY    = 18.0

	AssetPackPath = "../assets/assets.pak"
	AssetPackKey  = "katsu2d-examples-shared-key-2026"
)

// Biome identifiers for the multi-biome world generator.
const (
	BiomeDeepOcean    katsu2d.BiomeID = 0
	BiomeShallowWater katsu2d.BiomeID = 1
	BiomeBeach        katsu2d.BiomeID = 2
	BiomeMeadow       katsu2d.BiomeID = 3
	BiomeForest       katsu2d.BiomeID = 4
	BiomeHighlands    katsu2d.BiomeID = 5
)

// Input actions bound exclusively via katsu2d.InputComponent.
const (
	ActionMoveUp     katsu2d.Action = "move_up"
	ActionMoveDown   katsu2d.Action = "move_down"
	ActionMoveLeft   katsu2d.Action = "move_left"
	ActionMoveRight  katsu2d.Action = "move_right"
	ActionSprint     katsu2d.Action = "sprint"
	ActionZoomIn     katsu2d.Action = "zoom_in"
	ActionZoomOut    katsu2d.Action = "zoom_out"
	ActionWindGust   katsu2d.Action = "wind_gust"
	ActionCycleBlur  katsu2d.Action = "cycle_blur"
	ActionToggleSun  katsu2d.Action = "toggle_sun"
	ActionSwitchWld  katsu2d.Action = "switch_world"
	ActionRegenWorld katsu2d.Action = "regen_world"
	ActionTitle      katsu2d.Action = "toggle_title"
	ActionConfirm    katsu2d.Action = "confirm"
)

var worldBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionMoveUp:     {katsu2d.NewKeyConfig(ebiten.KeyW), katsu2d.NewKeyConfig(ebiten.KeyUp)},
	ActionMoveDown:   {katsu2d.NewKeyConfig(ebiten.KeyS), katsu2d.NewKeyConfig(ebiten.KeyDown)},
	ActionMoveLeft:   {katsu2d.NewKeyConfig(ebiten.KeyA), katsu2d.NewKeyConfig(ebiten.KeyLeft)},
	ActionMoveRight:  {katsu2d.NewKeyConfig(ebiten.KeyD), katsu2d.NewKeyConfig(ebiten.KeyRight)},
	ActionSprint:     {katsu2d.NewKeyConfig(ebiten.KeyShift)},
	ActionZoomIn:     {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionZoomOut:    {katsu2d.NewKeyConfig(ebiten.KeyQ)},
	ActionWindGust:   {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionCycleBlur:  {katsu2d.NewKeyConfig(ebiten.KeyB)},
	ActionToggleSun:  {katsu2d.NewKeyConfig(ebiten.KeyT)},
	ActionSwitchWld:  {katsu2d.NewKeyConfig(ebiten.KeyN)},
	ActionRegenWorld: {katsu2d.NewKeyConfig(ebiten.KeyG)},
	ActionTitle:      {katsu2d.NewKeyConfig(ebiten.KeyTab)},
}

var titleBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionTitle:     {katsu2d.NewKeyConfig(ebiten.KeyTab)},
	ActionConfirm:   {katsu2d.NewKeyConfig(ebiten.KeyEnter), katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionSwitchWld: {katsu2d.NewKeyConfig(ebiten.KeyN)},
}

var shadowBlurCycle = []float64{2, 4, 0}

type worldPreset struct {
	name       string
	label      string
	seed       int64
	elevBias   float64
	highThresh float64
	moistCut   float64
	edgeRadius float64
}

var (
	emeraldPreset = worldPreset{
		name:       EmeraldWorldName,
		label:      "Emerald Realms",
		seed:       EmeraldSeed,
		elevBias:   0.00,
		highThresh: 0.59,
		moistCut:   0.51,
		edgeRadius: 0.72,
	}
	crimsonPreset = worldPreset{
		name:       CrimsonWorldName,
		label:      "Crimson Wilds",
		seed:       CrimsonSeed,
		elevBias:   0.04,
		highThresh: 0.52,
		moistCut:   0.53,
		edgeRadius: 0.78,
	}
)

func buildBiomeDefs() []katsu2d.BiomeDef {
	return []katsu2d.BiomeDef{
		{
			ID:         BiomeDeepOcean,
			Name:       "Deep Ocean",
			BaseTileID: TileDeepOcean,
			Color:      color.RGBA{R: 18, G: 52, B: 98, A: 255},
		},
		{
			ID:             BiomeShallowWater,
			Name:           "Shallow Coast",
			BaseTileID:     TileShallowWaterA,
			VariantTileIDs: []uint16{TileShallowWaterB},
			Color:          color.RGBA{R: 42, G: 138, B: 168, A: 255},
		},
		{
			ID:             BiomeBeach,
			Name:           "Golden Beach",
			BaseTileID:     TileSandA,
			VariantTileIDs: []uint16{TileSandB},
			Color:          color.RGBA{R: 230, G: 204, B: 132, A: 255},
		},
		{
			ID:             BiomeMeadow,
			Name:           "Sunlit Meadow",
			BaseTileID:     TileMeadowA,
			VariantTileIDs: []uint16{TileMeadowB, TileMeadowC},
			Color:          color.RGBA{R: 96, G: 178, B: 76, A: 255},
		},
		{
			ID:             BiomeForest,
			Name:           "Emerald Forest",
			BaseTileID:     TileForestA,
			VariantTileIDs: []uint16{TileForestB},
			Color:          color.RGBA{R: 44, G: 122, B: 64, A: 255},
		},
		{
			ID:             BiomeHighlands,
			Name:           "Misty Autumn Highlands",
			BaseTileID:     TileHighlandA,
			VariantTileIDs: []uint16{TileHighlandB},
			Color:          color.RGBA{R: 176, G: 102, B: 54, A: 255},
		},
	}
}

func makeWorldGenConfig(preset worldPreset) katsu2d.WorldGenConfig {
	totalTiles := float64(ChunksX * ChunkSize)
	halfTiles := totalTiles * 0.5
	return katsu2d.WorldGenConfig{
		WorldName:          preset.name,
		Seed:               preset.seed,
		StorageDir:         WorldStorageDir,
		ChunksX:            ChunksX,
		ChunksY:            ChunksY,
		ChunkSize:          ChunkSize,
		TileSize:           TileSize,
		LoadMarginChunks:   1,
		UnloadMarginChunks: 2,
		MaxPooledImages:    64,
		ElevationScale:     0.024,
		MoistureScale:      0.020,
		TemperatureScale:   0.018,
		Octaves:            4,
		Biomes:             buildBiomeDefs(),
		Classifier: func(tx, ty int, elev, moist, temp float64) katsu2d.BiomeID {
			dx := (float64(tx) - halfTiles) / halfTiles
			dy := (float64(ty) - halfTiles) / halfTiles
			r := math.Hypot(dx, dy)
			e := elev + preset.elevBias - max(0.0, r-preset.edgeRadius)*0.55
			switch {
			case e < 0.35:
				return BiomeDeepOcean
			case e < 0.42:
				return BiomeShallowWater
			case e < 0.465:
				return BiomeBeach
			case e >= preset.highThresh || (e >= preset.highThresh-0.04 && temp < 0.47):
				return BiomeHighlands
			case moist >= preset.moistCut:
				return BiomeForest
			default:
				return BiomeMeadow
			}
		},
	}
}

// overlayHUD stores entity handles for the engine-level HUD card and minimap.
type overlayHUD struct {
	world         *teishoku.World
	cardEnt       teishoku.Entity
	textEnt       teishoku.Entity
	mapFrameEnt   teishoku.Entity
	mapSpriteEnt  teishoku.Entity
	mapViewBoxEnt teishoku.Entity
	mapPlayerEnt  teishoku.Entity
	mapCaptionEnt teishoku.Entity

	minimapTexID   int
	titleMapTexID  int
	pendingDealloc []*ebiten.Image

	transAccess *teishoku.Builder[katsu2d.TransformComponent]
	textAccess  *teishoku.Builder[katsu2d.TextComponent]
	shapeAccess *teishoku.Builder[katsu2d.ShapeComponent]
	viewRect    *katsu2d.RectangleShape

	basePositions map[teishoku.Entity]float64
	visible       bool
}

func newOverlayHUD(engine *katsu2d.Engine) *overlayHUD {
	w := engine.World()
	tm := engine.TextureManager()

	placeholder := ebiten.NewImage(MinimapSize, MinimapSize)
	minimapTexID := tm.Add(placeholder)
	titlePlaceholder := ebiten.NewImage(MinimapSize, MinimapSize)
	titleMapTexID := tm.Add(titlePlaceholder)

	var staging []*ebiten.Image
	if aw, _ := tm.AtlasSize(); aw > 0 {
		staging = append(staging, placeholder, titlePlaceholder)
	}

	hud := &overlayHUD{
		world:          w,
		minimapTexID:   minimapTexID,
		titleMapTexID:  titleMapTexID,
		pendingDealloc: staging,
		transAccess:    teishoku.NewBuilder[katsu2d.TransformComponent](w),
		textAccess:     teishoku.NewBuilder[katsu2d.TextComponent](w),
		shapeAccess:    teishoku.NewBuilder[katsu2d.ShapeComponent](w),
		basePositions:  make(map[teishoku.Entity]float64, 8),
		visible:        true,
	}

	shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
	textBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](w)
	spriteBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](w)

	// Top-left HUD info card.
	card := katsu2d.NewRectangleShape(636, 88, color.RGBA{R: 10, G: 15, B: 24, A: 214})
	card.SetCornerRadius(8, 8, 8, 8)
	card.SetStroke(1.5, color.RGBA{R: 72, G: 118, B: 156, A: 225})
	ct := katsu2d.NewTransformComponent()
	ct.Position = katsu2d.Point{X: 12, Y: 12}
	ct.Z = 0
	hud.cardEnt = shapeBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(card))

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 22, Y: 20}
	tt.Z = 1
	txt := katsu2d.NewTextComponent("", 0, 12, color.RGBA{R: 234, G: 242, B: 250, A: 255})
	txt.LineSpacing = 17
	hud.textEnt = textBuilder.NewEntityWith(tt, txt)

	// Top-right minimap border frame.
	frame := katsu2d.NewRectangleShape(MinimapSize+12, MinimapSize+12, color.RGBA{R: 10, G: 15, B: 24, A: 225})
	frame.SetCornerRadius(6, 6, 6, 6)
	frame.SetStroke(1.5, color.RGBA{R: 92, G: 146, B: 188, A: 240})
	ft := katsu2d.NewTransformComponent()
	ft.Position = katsu2d.Point{X: MinimapX - 6, Y: MinimapY - 6}
	ft.Z = 0
	hud.mapFrameEnt = shapeBuilder.NewEntityWith(ft, katsu2d.NewShapeComponent(frame))

	// Minimap sprite image.
	mt := katsu2d.NewTransformComponent()
	mt.Position = katsu2d.Point{X: MinimapX, Y: MinimapY}
	mt.Z = 1
	hud.mapSpriteEnt = spriteBuilder.NewEntityWith(mt, katsu2d.NewSpriteComponent(minimapTexID, MinimapSize, MinimapSize))

	// Camera viewport box over minimap.
	hud.viewRect = katsu2d.NewRectangleShape(30, 19, color.RGBA{R: 255, G: 245, B: 180, A: 22})
	hud.viewRect.SetStroke(1.2, color.RGBA{R: 255, G: 245, B: 180, A: 215})
	vt := katsu2d.NewTransformComponent()
	vt.Position = katsu2d.Point{X: MinimapX, Y: MinimapY}
	vt.Z = 2
	hud.mapViewBoxEnt = shapeBuilder.NewEntityWith(vt, katsu2d.NewShapeComponent(hud.viewRect))

	// Glowing player dot on minimap.
	dot := katsu2d.NewCircleShape(3.5, color.RGBA{R: 255, G: 236, B: 112, A: 255})
	dot.SetStroke(1.2, color.RGBA{R: 20, G: 24, B: 36, A: 255})
	dt := katsu2d.NewTransformComponent()
	dt.Position = katsu2d.Point{X: MinimapX + MinimapSize/2 - 3.5, Y: MinimapY + MinimapSize/2 - 3.5}
	dt.Z = 3
	hud.mapPlayerEnt = shapeBuilder.NewEntityWith(dt, katsu2d.NewShapeComponent(dot))

	// Minimap coordinate label.
	mct := katsu2d.NewTransformComponent()
	mct.Position = katsu2d.Point{X: MinimapX, Y: MinimapY + MinimapSize + 10}
	mct.Z = 3
	mctxt := katsu2d.NewTextComponent("MAP (0, 0)", 0, 11, color.RGBA{R: 218, G: 232, B: 245, A: 255})
	hud.mapCaptionEnt = textBuilder.NewEntityWith(mct, mctxt)

	for _, e := range []teishoku.Entity{
		hud.cardEnt, hud.textEnt, hud.mapFrameEnt, hud.mapSpriteEnt,
		hud.mapViewBoxEnt, hud.mapPlayerEnt, hud.mapCaptionEnt,
	} {
		if tr := hud.transAccess.Get(e); tr != nil {
			hud.basePositions[e] = tr.Position.X
		}
	}

	return hud
}

func (h *overlayHUD) setVisible(visible bool) {
	if h.visible == visible {
		return
	}
	h.visible = visible
	for e, baseX := range h.basePositions {
		if tr := h.transAccess.Get(e); tr != nil {
			if visible {
				tr.Position.X = baseX
			} else {
				tr.Position.X = -4000
			}
		}
	}
}

func (h *overlayHUD) uploadMinimap(gen *katsu2d.WorldGenerator) {
	if gen == nil {
		return
	}
	tm := katsu2d.GetTextureManager(h.world)
	if tm == nil {
		return
	}
	fresh := gen.BuildMinimap()
	if fresh == nil {
		return
	}

	blitInto := func(texID int) {
		dst := tm.Get(texID)
		if dst == nil {
			return
		}
		dst.Clear()
		var op ebiten.DrawImageOptions
		b := dst.Bounds()
		op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
		op.Blend = ebiten.BlendCopy
		dst.DrawImage(fresh, &op)
	}

	blitInto(h.minimapTexID)
	blitInto(h.titleMapTexID)
	// Deallocate fresh on the next frame once GPU draws are flushed.
	h.pendingDealloc = append(h.pendingDealloc, fresh)
}

func (h *overlayHUD) flushPendingDealloc() {
	if len(h.pendingDealloc) == 0 {
		return
	}
	for i, img := range h.pendingDealloc {
		if img != nil {
			img.Deallocate()
			h.pendingDealloc[i] = nil
		}
	}
	h.pendingDealloc = h.pendingDealloc[:0]
}

func (h *overlayHUD) dispose() {
	h.flushPendingDealloc()
}

// worldSession encapsulates one playable biome world scene and its ECS state.
type worldSession struct {
	game           *Game
	preset         worldPreset
	otherWorldName string
	scene          *katsu2d.Scene

	gen        *katsu2d.WorldGenerator
	worldSys   *katsu2d.WorldSystem
	grassSys   *katsu2d.GrassControllerSystem
	foliageSys *katsu2d.FoliageSystem
	clothSys   *katsu2d.ClothSystem
	shadowSys  *katsu2d.ShadowRenderSystem
	orderSys   *katsu2d.OrderedSpriteSystem

	playerEnt      teishoku.Entity
	camEnt         teishoku.Entity
	rainEmitterEnt teishoku.Entity
	grassCtrl      *katsu2d.GrassControllerComponent
	foliageCtrl    *katsu2d.FoliageControllerComponent

	bootstrapped       bool
	reloadOnNextEnter  bool
	needGrassQTRebuild bool
	blurIdx            int
	autoSun            bool
	sunPhase           float64
	targetZoom         float64
	playerDir          int

	// Pre-allocated builders & scratch buffers (zero hot-path allocations).
	propShadowOrderBuilder *teishoku.Builder4[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent]
	propOrderBuilder       *teishoku.Builder3[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.OrderableComponent]
	campfireBuilder        *teishoku.Builder5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.AnimationComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent]
	grassBuilder           *teishoku.Builder4[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.GrassComponent, katsu2d.OrderableComponent]
	foliageBuilder         *teishoku.Builder6[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.MeshComponent, katsu2d.FoliageComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent]
	clothBuilder           *teishoku.Builder5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.MeshComponent, katsu2d.ClothComponent, katsu2d.OrderableComponent]
	emitterBuilder         *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent]
	orderedEmitterBuilder  *teishoku.Builder3[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent, katsu2d.OrderableComponent]
	spawnScratch           []teishoku.Entity
	particleCleanupScratch []teishoku.Entity
	particleFilter         *teishoku.Filter[katsu2d.ParticleComponent]
}

func newWorldSession(game *Game, preset worldPreset, otherWorldName string) *worldSession {
	s := &worldSession{
		game:           game,
		preset:         preset,
		otherWorldName: otherWorldName,
		scene:          katsu2d.NewSceneWithInitialCapacity(4096),
		targetZoom:     1.0,
		sunPhase:       0.45,
		spawnScratch:   make([]teishoku.Entity, 0, 128),
	}

	s.scene.OnEnter = s.onEnter
	s.scene.OnExit = s.onExit
	return s
}

func (s *worldSession) attachSystems() {
	s.scene.ClearSystems()
	s.scene.AddSystem(katsu2d.NewInputSystem())
	s.scene.AddSystem(&worldControlSystem{session: s})
	s.scene.AddSystem(katsu2d.NewCameraSystem())
	s.scene.AddSystem(s.worldSys)
	s.scene.AddSystem(&grassQuadtreeSyncSystem{session: s})
	s.scene.AddSystem(s.grassSys)
	s.scene.AddSystem(s.foliageSys)
	s.scene.AddSystem(s.clothSys)
	s.scene.AddSystem(katsu2d.NewAnimationSystem())
	s.scene.AddSystem(katsu2d.NewParticleEmitterSystem())
	s.scene.AddSystem(katsu2d.NewParticleUpdateSystem())

	// Draw order: terrain chunks -> composited/blurred shadows -> Y-sorted sprites/meshes -> particles.
	s.scene.AddDrawSystem(s.shadowSys)
	s.scene.AddSystem(s.orderSys)
	s.scene.AddDrawSystem(katsu2d.NewParticleRenderSystem())
}

func (s *worldSession) createWorldGeneratorAndSystem() {
	cfg := makeWorldGenConfig(s.preset)
	gen, err := katsu2d.NewWorldGenerator(cfg)
	if err != nil {
		log.Fatalf("biome_world: init world %q: %v", s.preset.name, err)
	}
	s.gen = gen
	s.worldSys = katsu2d.NewWorldSystem(
		gen,
		katsu2d.WithWorldTileTextures(s.game.assets.TileTextures),
		katsu2d.WithWorldTilePainter(s.game.assets.NewTilePainter(gen)),
		katsu2d.WithWorldFallbackColor(color.RGBA{R: 26, G: 69, B: 112, A: 255}),
		katsu2d.WithWorldOnChunkLoad(s.onChunkLoad),
		katsu2d.WithWorldOnChunkUnload(s.onChunkUnload),
	)
}

func (s *worldSession) onEnter(engine *katsu2d.Engine) {
	w := s.scene.World()
	s.game.activeWorldScene = s.preset.name
	s.game.hud.setVisible(true)

	if !s.bootstrapped {
		s.initBuilders(w)
		s.grassSys = katsu2d.NewGrassControllerSystem()
		s.foliageSys = katsu2d.NewFoliageSystem()
		s.clothSys = katsu2d.NewClothSystem()
		s.shadowSys = katsu2d.NewShadowRenderSystem(
			katsu2d.WithShadowComposited(true),
			katsu2d.WithShadowGlobalOpacity(0.38),
			katsu2d.WithShadowBlur(shadowBlurCycle[s.blurIdx]),
			katsu2d.WithShadowBlurDownsample(0.5),
		)
		s.orderSys = katsu2d.NewOrderedSpriteSystem()

		s.createWorldGeneratorAndSystem()
		s.spawnStaticEntities(w)
		s.attachSystems()
		s.bootstrapped = true
	} else if s.reloadOnNextEnter {
		s.reloadOnNextEnter = false
		s.createWorldGeneratorAndSystem()
		s.attachSystems()
		s.needGrassQTRebuild = true
	}

	// Ensure player starts on safe land on first spawn.
	if s.gen != nil {
		s.game.hud.uploadMinimap(s.gen)
	}
}

func (s *worldSession) onExit(engine *katsu2d.Engine) {
	w := s.scene.World()
	if s.worldSys != nil {
		s.worldSys.UnloadAll(w)
		if s.game.pendingWorldSwitch {
			s.worldSys.Dispose()
			s.worldSys = nil
			s.reloadOnNextEnter = true
		}
	}
	// Clear transient particles so none linger when returning.
	if s.particleFilter != nil {
		s.particleCleanupScratch = s.particleCleanupScratch[:0]
		q := s.particleFilter.Query()
		for q.Next() {
			s.particleCleanupScratch = append(s.particleCleanupScratch, q.Entity())
		}
		if len(s.particleCleanupScratch) > 0 {
			w.RemoveEntities(s.particleCleanupScratch)
		}
	}
	s.needGrassQTRebuild = true
}

func (s *worldSession) initBuilders(w *teishoku.World) {
	s.propShadowOrderBuilder = teishoku.NewBuilder4[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent](w)
	s.propOrderBuilder = teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.OrderableComponent](w)
	s.campfireBuilder = teishoku.NewBuilder5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.AnimationComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent](w)
	s.grassBuilder = teishoku.NewBuilder4[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.GrassComponent, katsu2d.OrderableComponent](w)
	s.foliageBuilder = teishoku.NewBuilder6[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.MeshComponent, katsu2d.FoliageComponent, katsu2d.ShadowComponent, katsu2d.OrderableComponent](w)
	s.clothBuilder = teishoku.NewBuilder5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.MeshComponent, katsu2d.ClothComponent, katsu2d.OrderableComponent](w)
	s.emitterBuilder = teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent](w)
	s.orderedEmitterBuilder = teishoku.NewBuilder3[katsu2d.TransformComponent, katsu2d.ParticleEmitterComponent, katsu2d.OrderableComponent](w)
	s.particleFilter = teishoku.NewFilter[katsu2d.ParticleComponent](w)
}

func (s *worldSession) spawnStaticEntities(w *teishoku.World) {
	tm := s.game.engine.TextureManager()

	// Global directional sunlight for cast shadows.
	light := katsu2d.NewShadowLightComponent(0.55, -0.68, 0.38)
	teishoku.NewBuilder[katsu2d.ShadowLightComponent](w).NewEntityWith(light)

	// GrassControllerComponent with a single empty area so initGrass spawns 0 upfront blades;
	// WorldSystem's OnChunkLoad streams meadow grass blades into GrassControllerComponent.Quadtree!
	s.grassCtrl = katsu2d.NewGrassControllerComponent(
		w, tm,
		WorldWidth, WorldHeight,
		s.game.assets.PropsTex,
		1.0,
		katsu2d.WithGrassTileSize(TileSize),
		katsu2d.WithGrassDensity(1),
		katsu2d.WithGrassAreas([]katsu2d.Area{{X1: 0, Y1: 0, X2: 0, Y2: 0}}),
		katsu2d.WithGrassWindForce(0.32),
		katsu2d.WithGrassWindSpeed(2.6),
		katsu2d.WithGrassWindDirection(1.0, 0.15),
		katsu2d.WithGrassWindShading(0.18),
		katsu2d.WithGrassOrderable(true),
	)
	teishoku.NewBuilder[katsu2d.GrassControllerComponent](w).NewEntityWith(*s.grassCtrl)
	// Retrieve pointer stored in ECS chunk so Quadtree/Wind updates apply to the live component.
	q := teishoku.NewFilter[katsu2d.GrassControllerComponent](w).Query()
	for q.Next() {
		s.grassCtrl = q.Get()
	}

	// FoliageControllerComponent driving all streamed swaying bushes.
	s.foliageCtrl = katsu2d.NewFoliageControllerComponent(
		katsu2d.WithFoliageWindForce(5.0),
		katsu2d.WithFoliageWindSpeed(2.4),
		katsu2d.WithFoliageWindDirection(1.0, 0.12),
		katsu2d.WithFoliageRippleStrength(2.0),
		katsu2d.WithFoliageShading(0.24),
	)
	teishoku.NewBuilder[katsu2d.FoliageControllerComponent](w).NewEntityWith(*s.foliageCtrl)
	fq := teishoku.NewFilter[katsu2d.FoliageControllerComponent](w).Query()
	for fq.Next() {
		s.foliageCtrl = fq.Get()
	}

	// Adventurer player entity spawned on nearest safe land tile, animated via AnimationSystem.
	spawnPos := findSafeSpawnPosition(s.gen)
	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: spawnPos.X, Y: spawnPos.Y}
	pt.Offset = katsu2d.Point{X: 16, Y: 29}
	pt.Z = 1

	pSp := katsu2d.NewSpriteComponent(s.game.assets.PlayerTex, PlayerWidth, PlayerHeight)
	pSp.Bound = s.game.assets.PlayerWalkDown[0]
	pAnim := katsu2d.AnimationComponent{
		Frames: s.game.assets.PlayerWalkDown[:],
		Speed:  0.13,
		Mode:   katsu2d.AnimLoop,
		Active: false,
	}

	pShadow := katsu2d.NewProjectedShadow(0.55, -0.68)
	pShadow.UseGlobalLight = true

	s.playerDir = 0
	s.playerEnt = teishoku.NewBuilder7[
		katsu2d.TransformComponent,
		katsu2d.SpriteComponent,
		katsu2d.AnimationComponent,
		katsu2d.ShadowComponent,
		katsu2d.OrderableComponent,
		katsu2d.TagComponent,
		katsu2d.InputComponent,
	](w).NewEntityWith(
		pt,
		pSp,
		pAnim,
		pShadow,
		katsu2d.NewYOrderableComponent(0),
		katsu2d.NewTagComponent(TagPlayer),
		katsu2d.NewInputComponent(worldBindings),
	)

	// Bounded smooth-follow camera.
	worldBounds := katsu2d.NewRectangle(0, 0, WorldWidth, WorldHeight)
	cam := katsu2d.NewCameraComponent(
		WindowWidth, WindowHeight,
		katsu2d.WithCameraBounds(worldBounds),
		katsu2d.WithCameraZoomLimits(0.5, 2.0),
		katsu2d.WithCameraFollowMode(katsu2d.CameraFollowSmooth),
		katsu2d.WithCameraFollowSpeed(7.5),
	)
	cam.FollowEntityImmediate(s.playerEnt, katsu2d.V(0, -14))
	s.camEnt = teishoku.NewBuilder[katsu2d.CameraComponent](w).NewEntityWith(*cam)

	// Camera-following RainPreset emitter activated dynamically in Misty Autumn Highlands.
	rainEm := katsu2d.RainPreset(s.game.assets.RainTex)
	rainEm.Active = false
	rainEm.EmitRate = 180
	rainEm.MaxParticles = 950
	rainEm.ParticleLifetime = 1.05
	rainEm.InitialParticleSpeedMin = 15
	rainEm.InitialParticleSpeedMax = 38
	rainEm.Gravity = katsu2d.V(-45, 720)
	rainEm.MinScale = 0.85
	rainEm.MaxScale = 1.25
	rainEm.InitialColorMin = color.RGBA{R: 168, G: 210, B: 255, A: 195}
	rainEm.InitialColorMax = color.RGBA{R: 205, G: 230, B: 255, A: 225}
	rainEm.TargetColorMin = color.RGBA{R: 140, G: 185, B: 240, A: 0}
	rainEm.TargetColorMax = color.RGBA{R: 140, G: 185, B: 240, A: 0}

	rt := katsu2d.NewTransformComponent()
	rt.Position = katsu2d.Point{X: spawnPos.X, Y: spawnPos.Y - 320}
	rt.Z = 6
	s.rainEmitterEnt = s.emitterBuilder.NewEntityWith(rt, *rainEm)
}

func (s *worldSession) onChunkLoad(w *teishoku.World, chunk *katsu2d.WorldChunk) []teishoku.Entity {
	s.spawnScratch = s.spawnScratch[:0]
	rng := katsu2d.RandomWithSeed(chunk.Seed, chunk.Seed^0x5bf03635)
	assets := s.game.assets

	newPropSprite := func(wPx, hPx int, bound katsu2d.Bound) katsu2d.SpriteComponent {
		sp := katsu2d.NewSpriteComponent(assets.PropsTex, wPx, hPx)
		sp.Bound = bound
		return sp
	}

	spawnFlag := func(px, py float64, highland bool) {
		px = math.Round(px)
		py = math.Round(py)
		poleT := katsu2d.NewTransformComponent()
		poleT.Position = katsu2d.Point{X: px, Y: py}
		poleT.Offset = katsu2d.Point{X: 16, Y: 60}
		poleT.Z = 1
		poleSh := katsu2d.NewProjectedShadow(0.55, -0.68)
		poleSh.UseGlobalLight = true
		poleEnt := s.propShadowOrderBuilder.NewEntityWith(
			poleT,
			newPropSprite(32, 64, assets.FlagpoleBound),
			poleSh,
			katsu2d.NewOrderableComponent(py),
		)
		s.spawnScratch = append(s.spawnScratch, poleEnt)

		flagBound := assets.OutpostFlagBound
		if highland {
			flagBound = assets.CampBannerBound
		}
		ft := katsu2d.NewTransformComponent()
		ft.Position = katsu2d.Point{X: math.Round(px + 1), Y: math.Round(py - 52)}
		ft.Z = 1
		cloth := katsu2d.NewClothComponent(
			10, 6,
			katsu2d.WithClothPinMode(katsu2d.ClothPinLeftEdge),
			katsu2d.WithClothWind(katsu2d.V(1, -0.05), 360, 3.2, 130),
			katsu2d.WithClothGravity(0, 140),
			katsu2d.WithClothShading(0.32),
			katsu2d.WithClothPhase(rng.Rad()),
		)
		flagEnt := s.clothBuilder.NewEntityWith(
			ft,
			newPropSprite(56, 28, flagBound),
			katsu2d.NewGridMeshComponent(6, 10),
			cloth,
			katsu2d.NewOrderableComponent(py+0.1),
		)
		s.spawnScratch = append(s.spawnScratch, flagEnt)
	}

	spawnBush := func(px, py float64) {
		px = math.Round(px)
		py = math.Round(py)
		bt := katsu2d.NewTransformComponent()
		bt.Position = katsu2d.Point{X: px, Y: py}
		bt.Offset = katsu2d.Point{X: 16, Y: 29}
		bt.Z = 1
		bushEnt := s.foliageBuilder.NewEntityWith(
			bt,
			newPropSprite(32, 32, assets.BushBound),
			katsu2d.NewGridMeshComponent(4, 4),
			katsu2d.NewFoliageComponent(rng.FloatRange(0, 100), katsu2d.V(0.5, 1.0)),
			katsu2d.NewContactShadow(15, 6),
			katsu2d.NewOrderableComponent(py),
		)
		s.spawnScratch = append(s.spawnScratch, bushEnt)
	}

	spawnTree := func(bound katsu2d.Bound, px, py float64) {
		px = math.Round(px)
		py = math.Round(py)
		tt := katsu2d.NewTransformComponent()
		tt.Position = katsu2d.Point{X: px, Y: py}
		tt.Offset = katsu2d.Point{X: 32, Y: 60}
		tt.Z = 1
		sh := katsu2d.NewProjectedShadow(0.55, -0.68)
		sh.UseGlobalLight = true
		ent := s.propShadowOrderBuilder.NewEntityWith(
			tt,
			newPropSprite(64, 64, bound),
			sh,
			katsu2d.NewOrderableComponent(py),
		)
		s.spawnScratch = append(s.spawnScratch, ent)
	}

	spawnBoulder := func(px, py float64) {
		px = math.Round(px)
		py = math.Round(py)
		bt := katsu2d.NewTransformComponent()
		bt.Position = katsu2d.Point{X: px, Y: py}
		bt.Offset = katsu2d.Point{X: 16, Y: 28}
		bt.Z = 1
		ent := s.propShadowOrderBuilder.NewEntityWith(
			bt,
			newPropSprite(32, 32, assets.BoulderBound),
			katsu2d.NewContactShadow(13, 6),
			katsu2d.NewOrderableComponent(py),
		)
		s.spawnScratch = append(s.spawnScratch, ent)
	}

	spawnRuinPillar := func(px, py float64) {
		px = math.Round(px)
		py = math.Round(py)
		rt := katsu2d.NewTransformComponent()
		rt.Position = katsu2d.Point{X: px, Y: py}
		rt.Offset = katsu2d.Point{X: 16, Y: 60}
		rt.Z = 1
		sh := katsu2d.NewProjectedShadow(0.55, -0.68)
		sh.UseGlobalLight = true
		ent := s.propShadowOrderBuilder.NewEntityWith(
			rt,
			newPropSprite(32, 64, assets.RuinPillarBound),
			sh,
			katsu2d.NewOrderableComponent(py),
		)
		s.spawnScratch = append(s.spawnScratch, ent)
	}

	for ly := range chunk.Size {
		tileY := chunk.WorldY + float64(ly*TileSize)
		for lx := range chunk.Size {
			tileX := chunk.WorldX + float64(lx*TileSize)
			biome := chunk.BiomeAt(lx, ly)
			px := math.Round(tileX + rng.FloatRange(6, float64(TileSize)-6))
			py := math.Round(tileY + rng.FloatRange(10, float64(TileSize)-2))

			switch biome {
			case BiomeBeach:
				roll := rng.Float64()
				if roll < 0.045 {
					spawnTree(assets.PalmTreeBound, px, py)
				} else if roll < 0.090 {
					spawnBoulder(px, py)
				} else if roll < 0.098 {
					spawnRuinPillar(px, py)
				}

			case BiomeMeadow:
				// Dense interactive swaying grass tufts.
				if rng.Chance(0.28) {
					count := 1
					if rng.Chance(0.35) {
						count = 2
					}
					for range count {
						gx := math.Round(tileX + rng.FloatRange(4, float64(TileSize)-4))
						gy := math.Round(tileY + rng.FloatRange(10, float64(TileSize)-2))
						gBound := assets.GrassTuftABound
						if rng.Bool() {
							gBound = assets.GrassTuftBBound
						}
						gt := katsu2d.NewTransformComponent()
						gt.Position = katsu2d.Point{X: gx, Y: gy}
						gt.Offset = katsu2d.Point{X: 16, Y: 30}
						gt.Z = 1
						gEnt := s.grassBuilder.NewEntityWith(
							gt,
							newPropSprite(32, 32, gBound),
							katsu2d.GrassComponent{SwaySeed: rng.Rad()},
							katsu2d.NewOrderableComponent(gy),
						)
						if s.grassCtrl != nil && s.grassCtrl.Quadtree != nil {
							s.grassCtrl.Quadtree.Insert(gEnt)
						}
						s.spawnScratch = append(s.spawnScratch, gEnt)
					}
				}
				roll := rng.Float64()
				if roll < 0.085 {
					ft := katsu2d.NewTransformComponent()
					ft.Position = katsu2d.Point{X: px, Y: py}
					ft.Offset = katsu2d.Point{X: 16, Y: 29}
					ft.Z = 1
					fBound := assets.WildflowerABound
					if rng.Bool() {
						fBound = assets.WildflowerBBound
					}
					fEnt := s.propOrderBuilder.NewEntityWith(
						ft,
						newPropSprite(32, 32, fBound),
						katsu2d.NewOrderableComponent(py),
					)
					s.spawnScratch = append(s.spawnScratch, fEnt)
				} else if roll < 0.115 {
					spawnBush(px, py)
				}

			case BiomeForest:
				roll := rng.Float64()
				if roll < 0.065 {
					spawnTree(assets.OakTreeBound, px, py)
				} else if roll < 0.125 {
					spawnTree(assets.PineTreeBound, px, py)
				} else if roll < 0.200 {
					spawnBush(px, py)
				} else if roll < 0.212 {
					spawnRuinPillar(px, py)
				}

			case BiomeHighlands:
				roll := rng.Float64()
				if roll < 0.080 {
					spawnTree(assets.MapleTreeBound, px, py)
				} else if roll < 0.140 {
					spawnBoulder(px, py)
				} else if roll < 0.155 {
					spawnRuinPillar(px, py)
				}
			}
		}
	}

	// Landmarks per chunk center.
	cx := math.Round(chunk.WorldX + float64(chunk.Size*TileSize)*0.5)
	cy := math.Round(chunk.WorldY + float64(chunk.Size*TileSize)*0.5)
	centerBiome := chunk.BiomeAt(chunk.Size/2, chunk.Size/2)

	switch centerBiome {
	case BiomeMeadow:
		if rng.Chance(0.60) {
			spawnFlag(cx, cy, false)
		}
	case BiomeForest:
		// Ambient drifting golden forest fireflies.
		ff := katsu2d.WhimsicalPreset(assets.SparkTex)
		ff.EmitRate = 5
		ff.MaxParticles = 950
		ff.ParticleLifetime = 3.2
		ff.InitialParticleSpeedMin = 8
		ff.InitialParticleSpeedMax = 20
		ff.ParticleSpawnOffset = katsu2d.V(240, 240)
		ff.InitialColorMin = color.RGBA{R: 215, G: 255, B: 110, A: 220}
		ff.InitialColorMax = color.RGBA{R: 255, G: 225, B: 90, A: 240}
		ff.TargetColorMin = color.RGBA{R: 160, G: 255, B: 90, A: 0}
		ff.TargetColorMax = color.RGBA{R: 160, G: 255, B: 90, A: 0}
		ff.MinScale = 0.25
		ff.MaxScale = 0.55
		ff.TargetScaleMin = 0.10
		ff.TargetScaleMax = 0.25

		et := katsu2d.NewTransformComponent()
		et.Position = katsu2d.Point{X: chunk.WorldX + 136, Y: chunk.WorldY + 136}
		et.Z = 3
		s.spawnScratch = append(s.spawnScratch, s.emitterBuilder.NewEntityWith(et, *ff))

	case BiomeHighlands:
		if rng.Chance(0.65) {
			// Animated crackling expedition campfire + smoke + highland camp banner.
			ct := katsu2d.NewTransformComponent()
			ct.Position = katsu2d.Point{X: cx, Y: cy}
			ct.Offset = katsu2d.Point{X: 16, Y: 28}
			ct.Z = 1
			campSp := newPropSprite(32, 32, assets.CampfireFrames[0])
			campAnim := katsu2d.AnimationComponent{
				Frames: assets.CampfireFrames[:],
				Speed:  0.12,
				Mode:   katsu2d.AnimLoop,
				Active: true,
			}
			campEnt := s.campfireBuilder.NewEntityWith(
				ct,
				campSp,
				campAnim,
				katsu2d.NewContactShadow(14, 6),
				katsu2d.NewOrderableComponent(cy),
			)
			s.spawnScratch = append(s.spawnScratch, campEnt)

			fire := katsu2d.FirePreset(assets.EmberTex)
			fire.EmitRate = 32
			fire.MaxParticles = 950
			fire.ParticleLifetime = 0.75
			fire.InitialParticleSpeedMin = 6
			fire.InitialParticleSpeedMax = 18
			fire.ParticleSpawnOffset = katsu2d.V(10, 5)
			fire.MinScale = 0.70
			fire.MaxScale = 1.25
			fire.Gravity = katsu2d.V(0, -110)

			ft := katsu2d.NewTransformComponent()
			ft.Position = katsu2d.Point{X: cx - 5, Y: cy - 12}
			ft.Z = 1
			s.spawnScratch = append(s.spawnScratch, s.orderedEmitterBuilder.NewEntityWith(ft, *fire, katsu2d.NewOrderableComponent(cy+0.05)))

			smoke := katsu2d.SmokePreset([]int{assets.SmokeTex})
			smoke.EmitRate = 5
			smoke.MaxParticles = 950
			smoke.ParticleLifetime = 2.6
			smoke.InitialParticleSpeedMin = 4
			smoke.InitialParticleSpeedMax = 10
			smoke.MinScale = 0.30
			smoke.MaxScale = 0.75
			smoke.Gravity = katsu2d.V(12, -32)

			st := katsu2d.NewTransformComponent()
			st.Position = katsu2d.Point{X: cx - 2, Y: cy - 18}
			st.Z = 1
			s.spawnScratch = append(s.spawnScratch, s.orderedEmitterBuilder.NewEntityWith(st, *smoke, katsu2d.NewOrderableComponent(cy+0.05)))

			spawnFlag(cx+44, cy+6, true)
		}
	}

	return s.spawnScratch
}

func (s *worldSession) onChunkUnload(_ *teishoku.World, _ *katsu2d.WorldChunk) {
	s.needGrassQTRebuild = true
}

func (s *worldSession) rebuildGrassQuadtree(w *teishoku.World) {
	if s.grassCtrl == nil || s.grassCtrl.Quadtree == nil {
		return
	}
	s.grassCtrl.Quadtree.Clear()
	q := teishoku.NewFilter[katsu2d.GrassComponent](w).Query()
	for q.Next() {
		s.grassCtrl.Quadtree.Insert(q.Entity())
	}
	s.needGrassQTRebuild = false
}

func (s *worldSession) regenerateCurrentWorld(w *teishoku.World) {
	if s.gen == nil || s.worldSys == nil {
		return
	}
	newSeed := time.Now().UnixNano() & 0x7fffffff
	if newSeed == s.gen.Seed() {
		newSeed += 1337
	}
	if err := s.gen.Regenerate(newSeed); err != nil {
		log.Printf("biome_world: regenerate failed: %v", err)
		return
	}
	s.worldSys.UnloadAll(w)
	s.needGrassQTRebuild = true
	s.game.hud.uploadMinimap(s.gen)

	// Move adventurer to nearest safe land tile on the new map.
	spawn := findSafeSpawnPosition(s.gen)
	if pt := teishoku.NewBuilder[katsu2d.TransformComponent](w).Get(s.playerEnt); pt != nil {
		pt.Position = katsu2d.Point{X: spawn.X, Y: spawn.Y}
	}
	if cam := teishoku.NewBuilder[katsu2d.CameraComponent](w).Get(s.camEnt); cam != nil {
		cam.SnapToTarget()
	}
}

func findSafeSpawnPosition(gen *katsu2d.WorldGenerator) katsu2d.Vector {
	wTiles, hTiles := gen.WorldTileSize()
	cx := wTiles / 2
	cy := hTiles / 2
	ts := float64(TileSize)

	isLand := func(b katsu2d.BiomeID) bool {
		return b != BiomeDeepOcean && b != BiomeShallowWater
	}

	for r := 0; r < max(wTiles, hTiles); r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if absInt(dx) != r && absInt(dy) != r {
					continue
				}
				tx := cx + dx
				ty := cy + dy
				if tx < 2 || ty < 2 || tx >= wTiles-2 || ty >= hTiles-2 {
					continue
				}
				if isLand(gen.BiomeAt(tx, ty)) {
					return katsu2d.V((float64(tx)+0.5)*ts, (float64(ty)+0.5)*ts)
				}
			}
		}
	}
	return katsu2d.V(WorldWidth*0.5, WorldHeight*0.5)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// worldControlSystem drives player movement, camera zoom, wind gusts, weather, sun sweep,
// world switching transitions, and the live HUD overlay.
type worldControlSystem struct {
	session         *worldSession
	playerFilter    *teishoku.Filter5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.AnimationComponent, katsu2d.TagComponent, katsu2d.InputComponent]
	camFilter       *teishoku.Filter[katsu2d.CameraComponent]
	lightFilter     *teishoku.Filter[katsu2d.ShadowLightComponent]
	activeCamHandle teishoku.ResourceHandle[katsu2d.ActiveCamera]
	emitterAccess   *teishoku.Builder[katsu2d.ParticleEmitterComponent]
	transformAccess *teishoku.Builder[katsu2d.TransformComponent]
	allEntities     *teishoku.Filter[katsu2d.TransformComponent]
	initialized     bool
}

func (c *worldControlSystem) Initialize(w *teishoku.World) {
	if c.initialized || w == nil {
		return
	}
	c.playerFilter = teishoku.NewFilter5[katsu2d.TransformComponent, katsu2d.SpriteComponent, katsu2d.AnimationComponent, katsu2d.TagComponent, katsu2d.InputComponent](w)
	c.camFilter = teishoku.NewFilter[katsu2d.CameraComponent](w)
	c.lightFilter = teishoku.NewFilter[katsu2d.ShadowLightComponent](w)
	c.activeCamHandle = teishoku.UseResource[katsu2d.ActiveCamera](w.Resources())
	c.emitterAccess = teishoku.NewBuilder[katsu2d.ParticleEmitterComponent](w)
	c.transformAccess = teishoku.NewBuilder[katsu2d.TransformComponent](w)
	c.allEntities = teishoku.NewFilter[katsu2d.TransformComponent](w)
	c.initialized = true
}

func (c *worldControlSystem) Update(w *teishoku.World, dt float64) {
	if !c.initialized {
		c.Initialize(w)
	}
	s := c.session
	s.game.hud.flushPendingDealloc()

	var playerPos katsu2d.Vector
	var inpSnap *katsu2d.InputComponent

	c.playerFilter.EachChunk(func(
		transforms []katsu2d.TransformComponent,
		sprites []katsu2d.SpriteComponent,
		anims []katsu2d.AnimationComponent,
		tags []katsu2d.TagComponent,
		inputs []katsu2d.InputComponent,
	) {
		for i := range tags {
			if tags[i].Tag != TagPlayer {
				continue
			}
			inp := &inputs[i]
			inpSnap = inp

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

			speed := 210.0
			animSpeed := 0.13
			if inp.IsPressed(ActionSprint) {
				speed = 350.0
				animSpeed = 0.085
			}
			if !vel.IsZero() {
				delta := vel.Normalize().ScaleF(speed * dt)
				transforms[i].Position.X = katsu2d.Clamp(transforms[i].Position.X+delta.X, 16, WorldWidth-16)
				transforms[i].Position.Y = katsu2d.Clamp(transforms[i].Position.Y+delta.Y, 36, WorldHeight-8)

				dir := s.playerDir
				if math.Abs(vel.X) > math.Abs(vel.Y) {
					if vel.X < 0 {
						dir = 2
					} else {
						dir = 3
					}
				} else if vel.Y < 0 {
					dir = 1
				} else if vel.Y > 0 {
					dir = 0
				}

				var frames []katsu2d.Bound
				switch dir {
				case 1:
					frames = s.game.assets.PlayerWalkUp[:]
				case 2:
					frames = s.game.assets.PlayerWalkLeft[:]
				case 3:
					frames = s.game.assets.PlayerWalkRight[:]
				default:
					frames = s.game.assets.PlayerWalkDown[:]
				}
				anims[i].Speed = animSpeed
				if dir != s.playerDir || !anims[i].Active {
					s.playerDir = dir
					anims[i].Frames = frames
					anims[i].Current = 1
					anims[i].Elapsed = 0
					anims[i].Active = true
					sprites[i].Bound = frames[1]
				}
			} else if anims[i].Active {
				anims[i].Active = false
				anims[i].Current = 0
				anims[i].Elapsed = 0
				if len(anims[i].Frames) > 0 {
					sprites[i].Bound = anims[i].Frames[0]
				}
			}
			playerPos = katsu2d.Vector(transforms[i].Position)
		}
	})

	// Apply player radial force to grass, foliage, and cloth flags.
	if s.grassCtrl != nil {
		s.grassCtrl.SetForcePositions(katsu2d.ForceSource{
			Position: playerPos,
			Radius:   46,
			Strength: 105,
		})
	}
	if s.foliageCtrl != nil {
		s.foliageCtrl.SetForcePositions(katsu2d.ForceSource{
			Position: playerPos,
			Radius:   44,
			Strength: 4.5,
		})
	}
	if s.clothSys != nil {
		s.clothSys.SetForceSources(katsu2d.ForceSource{
			Position: playerPos,
			Radius:   56,
			Strength: 12,
		})
	}

	// Process discrete actions from InputComponent.
	if inpSnap != nil {
		if inpSnap.IsJustPressed(ActionCycleBlur) && s.shadowSys != nil {
			s.blurIdx = (s.blurIdx + 1) % len(shadowBlurCycle)
			s.shadowSys.SetBlurRadius(shadowBlurCycle[s.blurIdx])
		}
		if inpSnap.IsJustPressed(ActionToggleSun) {
			s.autoSun = !s.autoSun
		}
		if inpSnap.IsJustPressed(ActionWindGust) {
			c.triggerWindGust(playerPos)
		}
		if inpSnap.IsJustPressed(ActionRegenWorld) {
			s.regenerateCurrentWorld(w)
		}
		if inpSnap.IsJustPressed(ActionSwitchWld) {
			s.game.pendingWorldSwitch = true
			s.game.engine.TransitionTo(
				s.otherWorldName,
				katsu2d.SpotlightTransition(0.85, color.RGBA{R: 10, G: 14, B: 22, A: 255}, katsu2d.WithTransitionHold(0.08)),
			)
		}
		if inpSnap.IsJustPressed(ActionTitle) {
			s.game.pendingWorldSwitch = false
			s.game.engine.TransitionTo(
				TitleSceneName,
				katsu2d.FadeTransition(0.50, color.RGBA{R: 10, G: 14, B: 22, A: 255}),
			)
		}

		// Camera zoom via Q / E / MouseWheel.
		zoomDelta := 0.0
		if inpSnap.IsJustPressed(ActionZoomIn) {
			zoomDelta += 0.2
		}
		if inpSnap.IsJustPressed(ActionZoomOut) {
			zoomDelta -= 0.2
		}
		if inpSnap.MouseWheelY != 0 {
			zoomDelta += inpSnap.MouseWheelY * 0.15
		}
		if zoomDelta != 0 {
			c.camFilter.EachChunk(func(cams []katsu2d.CameraComponent) {
				for i := range cams {
					s.targetZoom = katsu2d.Clamp(s.targetZoom+zoomDelta, cams[i].MinZoom, cams[i].MaxZoom)
					cams[i].ZoomTo(s.targetZoom, 0.22, katsu2d.CubicOut)
				}
			})
		}
	}

	// Optional day-night sun sweep on global ShadowLightComponent.
	if s.autoSun {
		s.sunPhase += dt * 0.55
		c.lightFilter.EachChunk(func(lights []katsu2d.ShadowLightComponent) {
			for i := range lights {
				lights[i].Angle = math.Sin(s.sunPhase) * 1.25
				lights[i].Length = -0.45 - 0.45*math.Abs(math.Cos(s.sunPhase))
			}
		})
	}

	// Active biome & dynamic highland rain weather.
	biomeName := "Unknown"
	isHighlands := false
	if s.gen != nil {
		bid := s.gen.BiomeAtWorld(playerPos.X, playerPos.Y)
		if def, ok := s.gen.BiomeDefByID(bid); ok {
			biomeName = def.Name
		}
		isHighlands = bid == BiomeHighlands
	}

	ac := c.activeCamHandle.Get()
	if rainEm := c.emitterAccess.Get(s.rainEmitterEnt); rainEm != nil {
		rainEm.Active = isHighlands
		if ac != nil && ac.HasCamera {
			vb := ac.ViewBounds
			if rt := c.transformAccess.Get(s.rainEmitterEnt); rt != nil {
				rt.Position = katsu2d.Point{X: vb.Min.X - 60, Y: vb.Min.Y - 30}
			}
			rainEm.ParticleSpawnOffset = katsu2d.V(vb.Width()+140, 40)
		}
	}

	// Update HUD card and minimap indicators.
	c.refreshHUD(playerPos, biomeName, isHighlands, ac)
}

func (c *worldControlSystem) triggerWindGust(playerPos katsu2d.Vector) {
	s := c.session
	span := 580.0
	yCenter := playerPos.Y
	if ac := c.activeCamHandle.Get(); ac != nil && ac.HasCamera {
		span = ac.ViewBounds.Width()*0.5 + 140
		yCenter = ac.Position.Y
	}
	startPos := katsu2d.V(playerPos.X-span, yCenter)
	endPos := katsu2d.V(playerPos.X+span, yCenter)

	if s.grassCtrl != nil {
		s.grassCtrl.AddStrongWindGust(katsu2d.StrongWindGust{
			Width:           280,
			StartPos:        startPos,
			EndPos:          endPos,
			Strength:        520,
			Length:          260,
			Duration:        2.4,
			FadeInDuration:  0.20,
			FadeOutDuration: 0.60,
		})
	}
	if s.foliageCtrl != nil {
		s.foliageCtrl.AddStrongWindGust(katsu2d.StrongWindGust{
			Width:           280,
			StartPos:        startPos,
			EndPos:          endPos,
			Strength:        7.5,
			Length:          260,
			Duration:        2.4,
			FadeInDuration:  0.20,
			FadeOutDuration: 0.60,
		})
	}
	if s.clothSys != nil {
		s.clothSys.AddWindGust(katsu2d.StrongWindGust{
			Width:           280,
			StartPos:        startPos,
			EndPos:          endPos,
			Strength:        28,
			Length:          260,
			Duration:        2.4,
			FadeInDuration:  0.20,
			FadeOutDuration: 0.60,
		})
	}
}

func (c *worldControlSystem) refreshHUD(playerPos katsu2d.Vector, biomeName string, raining bool, ac *katsu2d.ActiveCamera) {
	s := c.session
	hud := s.game.hud
	if !hud.visible {
		return
	}

	var stats katsu2d.WorldStreamStats
	if s.worldSys != nil {
		stats = s.worldSys.Stats()
	}

	cacheBadge := "GENERATED"
	if stats.LoadedFromCache {
		cacheBadge = "CACHED JSON"
	}
	weatherLabel := "Clear"
	if raining {
		weatherLabel = "Highland Rain"
	}
	sunLabel := "Fixed"
	if s.autoSun {
		sunLabel = "Sweep"
	}
	zoom := s.targetZoom
	if ac != nil && ac.HasCamera {
		zoom = ac.Zoom
	}
	blurPx := 0.0
	if s.shadowSys != nil {
		blurPx = s.shadowSys.BlurRadius()
	}

	if txt := hud.textAccess.Get(hud.textEnt); txt != nil {
		txt.Caption = fmt.Sprintf(
			"BIOME WORLD  |  World: %s  |  Seed: %d  [%s]\n"+
				"Biome: %s  |  FPS: %.0f  |  Zoom: %.2fx  |  Weather: %s\n"+
				"Chunks (Vis/Load/Tot): %d / %d / %d  |  Entities: %d  |  Blur [B]: %.0fpx  |  Sun [T]: %s\n"+
				"WASD+Shift: Move  |  Space: Gust  |  Q/E/Wheel: Zoom  |  N: Switch World  |  G: New Seed  |  Tab: Title",
			s.preset.label,
			stats.Seed,
			cacheBadge,
			biomeName,
			ebiten.ActualFPS(),
			zoom,
			weatherLabel,
			stats.VisibleChunks,
			stats.LoadedChunks,
			stats.TotalChunks,
			c.allEntities.Count(),
			blurPx,
			sunLabel,
		)
	}

	// Update minimap player dot & viewport rectangle.
	scale := float64(MinimapSize) / float64(WorldWidth)
	if dotTr := hud.transAccess.Get(hud.mapPlayerEnt); dotTr != nil {
		dotTr.Position.X = MinimapX + playerPos.X*scale - 3.5
		dotTr.Position.Y = MinimapY + playerPos.Y*scale - 3.5
	}
	if ac != nil && ac.HasCamera && hud.viewRect != nil {
		vx0 := katsu2d.Clamp(ac.ViewBounds.Min.X*scale, 0, MinimapSize)
		vy0 := katsu2d.Clamp(ac.ViewBounds.Min.Y*scale, 0, MinimapSize)
		vx1 := katsu2d.Clamp(ac.ViewBounds.Max.X*scale, 0, MinimapSize)
		vy1 := katsu2d.Clamp(ac.ViewBounds.Max.Y*scale, 0, MinimapSize)
		vw := max(4.0, vx1-vx0)
		vh := max(4.0, vy1-vy0)
		if vt := hud.transAccess.Get(hud.mapViewBoxEnt); vt != nil {
			vt.Position.X = MinimapX + vx0
			vt.Position.Y = MinimapY + vy0
		}
		if float32(vw) != hud.viewRect.Width || float32(vh) != hud.viewRect.Height {
			hud.viewRect.Width = float32(vw)
			hud.viewRect.Height = float32(vh)
			hud.viewRect.Dirty = true
		}
	}
	if mcTxt := hud.textAccess.Get(hud.mapCaptionEnt); mcTxt != nil {
		tx := int(playerPos.X) / TileSize
		ty := int(playerPos.Y) / TileSize
		mcTxt.Caption = fmt.Sprintf("MAP TILE (%d, %d)", tx, ty)
	}
}

// grassQuadtreeSyncSystem keeps GrassControllerComponent.Quadtree free of stale
// entities whenever chunks unload or regenerate.
type grassQuadtreeSyncSystem struct {
	session *worldSession
}

func (g *grassQuadtreeSyncSystem) Initialize(_ *teishoku.World) {}

func (g *grassQuadtreeSyncSystem) Update(w *teishoku.World, _ float64) {
	if g.session.needGrassQTRebuild {
		g.session.rebuildGrassQuadtree(w)
	}
}

// titleControlSystem handles input on the Title / Atlas Overview scene.
type titleControlSystem struct {
	game        *Game
	infoEnt     teishoku.Entity
	inputFilter *teishoku.Filter[katsu2d.InputComponent]
	textAccess  *teishoku.Builder[katsu2d.TextComponent]
	initialized bool
}

func (t *titleControlSystem) Initialize(w *teishoku.World) {
	if t.initialized || w == nil {
		return
	}
	t.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	t.textAccess = teishoku.NewBuilder[katsu2d.TextComponent](w)
	t.initialized = true
}

func (t *titleControlSystem) Update(w *teishoku.World, _ float64) {
	if !t.initialized {
		t.Initialize(w)
	}
	t.game.hud.flushPendingDealloc()

	active := t.game.activeSession()
	if active != nil && active.gen != nil {
		if txt := t.textAccess.Get(t.infoEnt); txt != nil {
			badge := "GENERATED"
			if active.gen.LoadedFromCache() {
				badge = "CACHED JSON"
			}
			txt.Caption = fmt.Sprintf(
				"Active Realm: %s  (%s)\nSeed: %d  |  Status: [%s]\nSize: 4,096 x 4,096 px (64 Chunks)",
				active.preset.label,
				active.preset.name,
				active.gen.Seed(),
				badge,
			)
		}
	}

	q := t.inputFilter.Query()
	for q.Next() {
		inp := q.Get()
		if inp.IsJustPressed(ActionTitle) || inp.IsJustPressed(ActionConfirm) {
			t.game.pendingWorldSwitch = false
			t.game.engine.TransitionTo(
				t.game.activeWorldScene,
				katsu2d.FadeTransition(0.50, color.RGBA{R: 10, G: 14, B: 22, A: 255}),
			)
			return
		}
		if inp.IsJustPressed(ActionSwitchWld) && active != nil {
			t.game.pendingWorldSwitch = true
			t.game.engine.TransitionTo(
				active.otherWorldName,
				katsu2d.SpotlightTransition(0.85, color.RGBA{R: 10, G: 14, B: 22, A: 255}, katsu2d.WithTransitionHold(0.08)),
			)
			return
		}
	}
}

func buildTitleScene(game *Game) *katsu2d.Scene {
	scene := katsu2d.NewScene()
	w := scene.World()

	teishoku.NewBuilder[katsu2d.InputComponent](w).NewEntityWith(katsu2d.NewInputComponent(titleBindings))

	shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
	textBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](w)
	spriteBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](w)

	// Atmospheric backdrop panel.
	panel := katsu2d.NewRectangleShape(760, 470, color.RGBA{R: 14, G: 21, B: 32, A: 245})
	panel.SetCornerRadius(14, 14, 14, 14)
	panel.SetStroke(2.0, color.RGBA{R: 214, G: 178, B: 88, A: 235})
	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 100, Y: 65}
	pt.Z = 0
	shapeBuilder.NewEntityWith(pt, katsu2d.NewShapeComponent(panel))

	titleT := katsu2d.NewTransformComponent()
	titleT.Position = katsu2d.Point{X: 136, Y: 96}
	titleT.Z = 1
	textBuilder.NewEntityWith(
		titleT,
		katsu2d.NewTextComponent("KATSU2D — BIOME WORLD EXPLORER", 0, 28, color.RGBA{R: 248, G: 220, B: 122, A: 255}),
	)

	subT := katsu2d.NewTransformComponent()
	subT.Position = katsu2d.Point{X: 136, Y: 138}
	subT.Z = 1
	textBuilder.NewEntityWith(
		subT,
		katsu2d.NewTextComponent("Chunked 4,096x4,096 Worlds  |  RLE JSON Persistence  |  Verlet Cloth  |  Swaying Foliage & Grass  |  Kage Shadows", 0, 12, color.RGBA{R: 176, G: 204, B: 228, A: 255}),
	)

	// Minimap preview box.
	mapBg := katsu2d.NewRectangleShape(204, 204, color.RGBA{R: 8, G: 12, B: 18, A: 255})
	mapBg.SetCornerRadius(8, 8, 8, 8)
	mapBg.SetStroke(1.5, color.RGBA{R: 92, G: 146, B: 188, A: 235})
	mbt := katsu2d.NewTransformComponent()
	mbt.Position = katsu2d.Point{X: 136, Y: 186}
	mbt.Z = 1
	shapeBuilder.NewEntityWith(mbt, katsu2d.NewShapeComponent(mapBg))

	mapSprT := katsu2d.NewTransformComponent()
	mapSprT.Position = katsu2d.Point{X: 142, Y: 192}
	mapSprT.Scale = katsu2d.Point{X: 1.5, Y: 1.5}
	mapSprT.Z = 2
	spriteBuilder.NewEntityWith(mapSprT, katsu2d.NewSpriteComponent(game.hud.titleMapTexID, MinimapSize, MinimapSize))

	// World info + Biome Legend.
	infoT := katsu2d.NewTransformComponent()
	infoT.Position = katsu2d.Point{X: 376, Y: 192}
	infoT.Z = 2
	infoTxt := katsu2d.NewTextComponent("", 0, 15, color.RGBA{R: 232, G: 240, B: 248, A: 255})
	infoTxt.LineSpacing = 22
	infoEnt := textBuilder.NewEntityWith(infoT, infoTxt)

	biomes := buildBiomeDefs()
	for i, b := range biomes {
		rowY := 292.0 + float64(i)*26.0
		chip := katsu2d.NewRectangleShape(16, 16, b.Color)
		chip.SetCornerRadius(3, 3, 3, 3)
		chip.SetStroke(1, color.RGBA{R: 225, G: 235, B: 245, A: 200})
		ct := katsu2d.NewTransformComponent()
		ct.Position = katsu2d.Point{X: 376, Y: rowY}
		ct.Z = 2
		shapeBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(chip))

		lt := katsu2d.NewTransformComponent()
		lt.Position = katsu2d.Point{X: 402, Y: rowY + 1}
		lt.Z = 2
		textBuilder.NewEntityWith(lt, katsu2d.NewTextComponent(b.Name, 0, 13, color.RGBA{R: 210, G: 224, B: 238, A: 255}))
	}

	promptT := katsu2d.NewTransformComponent()
	promptT.Position = katsu2d.Point{X: 136, Y: 484}
	promptT.Z = 2
	textBuilder.NewEntityWith(
		promptT,
		katsu2d.NewTextComponent("Press [Tab] or [Enter] to Explore World   |   Press [N] to Switch Cached World", 0, 14, color.RGBA{R: 138, G: 232, B: 162, A: 255}),
	)

	scene.OnEnter = func(_ *katsu2d.Engine) {
		game.hud.setVisible(false)
		if active := game.activeSession(); active != nil && active.gen != nil {
			game.hud.uploadMinimap(active.gen)
		}
	}

	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(&titleControlSystem{game: game, infoEnt: infoEnt})
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	return scene
}

// Game owns the Engine, procedural assets, overlay HUD, and biome world scenes.
type Game struct {
	engine *katsu2d.Engine
	assets *AssetPack
	hud    *overlayHUD

	emerald            *worldSession
	crimson            *worldSession
	activeWorldScene   string
	pendingWorldSwitch bool
}

func (g *Game) activeSession() *worldSession {
	if g.activeWorldScene == CrimsonWorldName {
		return g.crimson
	}
	return g.emerald
}

// NewGame initializes the engine, shared encrypted asset vault, overlay HUD, and scenes.
func NewGame() *Game {
	g := &Game{
		activeWorldScene: EmeraldWorldName,
	}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Biome World Explorer"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithTextureAtlas(true),
		katsu2d.WithClearColor(color.RGBA{R: 12, G: 22, B: 38, A: 255}),
	)

	if err := g.engine.InitAssetReader(AssetPackPath, []byte(AssetPackKey)); err != nil {
		log.Fatal(err)
	}

	g.assets = LoadAssetPack(g.engine)
	g.hud = newOverlayHUD(g.engine)
	g.hud.pendingDealloc = append(g.hud.pendingDealloc, g.assets.stagingImages...)
	g.assets.stagingImages = g.assets.stagingImages[:0]

	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	g.emerald = newWorldSession(g, emeraldPreset, CrimsonWorldName)
	g.crimson = newWorldSession(g, crimsonPreset, EmeraldWorldName)
	titleScene := buildTitleScene(g)

	g.engine.AddScene(EmeraldWorldName, g.emerald.scene)
	g.engine.AddScene(CrimsonWorldName, g.crimson.scene)
	g.engine.AddScene(TitleSceneName, titleScene)
	g.engine.SwitchScene(EmeraldWorldName)

	return g
}

// Dispose releases all chunk pools, shadow offscreen targets, minimap staging images, and engine buffers.
func (g *Game) Dispose() {
	for _, s := range []*worldSession{g.emerald, g.crimson} {
		if s == nil {
			continue
		}
		if s.worldSys != nil {
			s.worldSys.Dispose()
		}
		if s.shadowSys != nil {
			s.shadowSys.Dispose()
		}
		if s.grassCtrl != nil {
			s.grassCtrl.Dispose()
		}
	}
	if g.assets != nil {
		g.assets.Dispose()
	}
	if g.hud != nil {
		g.hud.dispose()
	}
	if g.engine != nil {
		g.engine.Dispose()
	}
}

func main() {
	game := NewGame()
	defer game.engine.CloseAssetReader()
	defer game.Dispose()

	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
