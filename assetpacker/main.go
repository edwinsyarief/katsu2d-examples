package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"strings"

	"github.com/edwinsyarief/assetpacker"
	"github.com/edwinsyarief/katsu2d"
	"github.com/edwinsyarief/teishoku"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	WindowWidth  = 800
	WindowHeight = 600

	vaultPakPath     = "../assets/assets.pak"
	initialSharedKey = "katsu2d-examples-shared-key-2026"

	backdropAssetPath = "backdrops/twilight_glade_bg.png"
	fontAssetPath     = "fonts/pixel_code.otf"
	loopAudioPath     = "audio/vault_loop.wav"
	chimeAudioPath    = "audio/vault_chime.wav"
	shaderAssetPath   = "shaders/hologram.kage"
	manifestAssetPath = "data/manifest.json"

	pedestalCenterX = 236.0
	relicBaseY      = 248.0
)

const (
	ActionRelic1         katsu2d.Action = "relic_1"
	ActionRelic2         katsu2d.Action = "relic_2"
	ActionRelic3         katsu2d.Action = "relic_3"
	ActionToggleHologram katsu2d.Action = "toggle_hologram"
	ActionToggleAmbient  katsu2d.Action = "toggle_ambient"
	ActionPlayChime      katsu2d.Action = "play_chime"
	ActionRepackVault    katsu2d.Action = "repack_vault"
)

var vaultBindings = map[katsu2d.Action][]katsu2d.KeyConfig{
	ActionRelic1:         {katsu2d.NewKeyConfig(ebiten.Key1)},
	ActionRelic2:         {katsu2d.NewKeyConfig(ebiten.Key2)},
	ActionRelic3:         {katsu2d.NewKeyConfig(ebiten.Key3)},
	ActionToggleHologram: {katsu2d.NewKeyConfig(ebiten.KeyE)},
	ActionToggleAmbient:  {katsu2d.NewKeyConfig(ebiten.KeySpace)},
	ActionPlayChime:      {katsu2d.NewKeyConfig(ebiten.KeyS)},
	ActionRepackVault:    {katsu2d.NewKeyConfig(ebiten.KeyR)},
}

// VaultManifest mirrors data/manifest.json inside assets.pak and tracks in-memory re-pack metadata.
type VaultManifest struct {
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	Cipher        string   `json:"cipher"`
	SharedKeyHint string   `json:"shared_key_hint"`
	Categories    []string `json:"categories"`
	AssetCount    int      `json:"asset_count"`
	Description   string   `json:"description"`
	RepackCount   int      `json:"repack_count,omitempty"`
	KeyID         string   `json:"key_id,omitempty"`
}

type relicSpec struct {
	name   string
	keyTag string
	path   string
	accent color.RGBA
	glow   color.RGBA
}

var relicSpecs = [3]relicSpec{
	{
		name:   "RUBY RELIC",
		keyTag: "[1] RUBY",
		path:   "sprites/relic_ruby.png",
		accent: color.RGBA{R: 255, G: 98, B: 122, A: 255},
		glow:   color.RGBA{R: 224, G: 58, B: 92, A: 72},
	},
	{
		name:   "EMERALD RELIC",
		keyTag: "[2] EMERALD",
		path:   "sprites/relic_emerald.png",
		accent: color.RGBA{R: 78, G: 236, B: 162, A: 255},
		glow:   color.RGBA{R: 48, G: 196, B: 128, A: 72},
	},
	{
		name:   "SAPPHIRE RELIC",
		keyTag: "[3] SAPPHIRE",
		path:   "sprites/relic_sapphire.png",
		accent: color.RGBA{R: 92, G: 194, B: 255, A: 255},
		glow:   color.RGBA{R: 56, G: 146, B: 232, A: 72},
	},
}

// VaultShowcaseSystem processes InputComponent actions, animates pedestal visuals,
// manages live in-memory AES-256-GCM vault re-encryption, and updates HUD/telemetry text.
type VaultShowcaseSystem struct {
	engine *katsu2d.Engine

	// Loaded packed asset handles.
	relicTexIDs  [3]int
	vaultFontID  int
	loopTrackID  katsu2d.TrackID
	chimeTrackID katsu2d.TrackID
	shaderID     int

	// Live vault & showcase state.
	manifest        VaultManifest
	vaultSource     string
	keyFingerprint  string
	keySourceLabel  string
	archiveSizeKiB  float64
	repackCount     int
	texReloadCount  int
	activeRelic     int
	hologramEnabled bool
	lastEvent       string

	// Animation timers.
	elapsed     float64
	relicPulse  float64
	repackFlash float64
	chimePulse  float64

	// ECS handles (global overlay HUD + scene entities).
	hudWorld      *teishoku.World
	hudTextEnt    teishoku.Entity
	hudTextAccess *teishoku.Builder[katsu2d.TextComponent]

	inputFilter     *teishoku.Filter[katsu2d.InputComponent]
	shapeAccess     *teishoku.Builder2[katsu2d.TransformComponent, katsu2d.ShapeComponent]
	spriteAccess    *teishoku.Builder[katsu2d.SpriteComponent]
	textAccess      *teishoku.Builder[katsu2d.TextComponent]
	outerRingEnt    teishoku.Entity
	hexSealEnt      teishoku.Entity
	glowHaloEnt     teishoku.Entity
	pedestalTrimEnt teishoku.Entity
	telemetryBoxEnt teishoku.Entity
	relicBadgeEnt   teishoku.Entity
	telemetryEnt    teishoku.Entity
	eventBannerEnt  teishoku.Entity
	cardShapeEnts   [3]teishoku.Entity
	cardSpriteEnts  [3]teishoku.Entity

	initialized bool
}

// Initialize caches ECS filters and component builders.
func (s *VaultShowcaseSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.inputFilter = teishoku.NewFilter[katsu2d.InputComponent](w)
	s.shapeAccess = teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](w)
	s.spriteAccess = teishoku.NewBuilder[katsu2d.SpriteComponent](w)
	s.textAccess = teishoku.NewBuilder[katsu2d.TextComponent](w)
	if s.hudWorld != nil {
		s.hudTextAccess = teishoku.NewBuilder[katsu2d.TextComponent](s.hudWorld)
	}
	s.initialized = true
}

func (s *VaultShowcaseSystem) activeRelicTexID() int {
	return s.relicTexIDs[s.activeRelic]
}

// Update handles vault showcase controls, animations, and telemetry HUD updates.
func (s *VaultShowcaseSystem) Update(w *teishoku.World, dt float64) {
	if !s.initialized {
		s.Initialize(w)
	}
	s.elapsed += dt

	q := s.inputFilter.Query()
	for q.Next() {
		inp := q.Get()

		if inp.IsJustPressed(ActionRelic1) {
			s.selectRelic(0)
		} else if inp.IsJustPressed(ActionRelic2) {
			s.selectRelic(1)
		} else if inp.IsJustPressed(ActionRelic3) {
			s.selectRelic(2)
		}

		if inp.IsJustPressed(ActionToggleHologram) {
			s.hologramEnabled = !s.hologramEnabled
			s.relicPulse = 0.85
			if s.hologramEnabled {
				s.lastEvent = "Shader hologram.kage enabled"
			} else {
				s.lastEvent = "Shader hologram.kage disabled"
			}
		}

		if inp.IsJustPressed(ActionToggleAmbient) {
			s.toggleAmbientLoop()
		}

		if inp.IsJustPressed(ActionPlayChime) {
			s.playChime()
			s.lastEvent = "Played vault_chime.wav SFX"
		}

		if inp.IsJustPressed(ActionRepackVault) {
			s.repackAndHotReload()
		}
	}

	s.relicPulse = math.Max(0, s.relicPulse-dt*2.8)
	s.repackFlash = math.Max(0, s.repackFlash-dt*1.6)
	s.chimePulse = math.Max(0, s.chimePulse-dt*2.4)

	s.animatePedestal()
	s.refreshText()
}

func (s *VaultShowcaseSystem) selectRelic(idx int) {
	if idx < 0 || idx >= len(relicSpecs) {
		return
	}
	s.activeRelic = idx
	s.relicPulse = 1.0
	s.playChime()
	s.lastEvent = fmt.Sprintf("Selected %s", relicSpecs[idx].name)
}

func (s *VaultShowcaseSystem) toggleAmbientLoop() {
	am := s.engine.AudioManager()
	if am.IsTrackPlaying(s.loopTrackID) {
		am.StopByTrackID(s.loopTrackID)
		s.lastEvent = "Ambient vault_loop.wav stopped"
		return
	}
	if _, err := am.PlayMusic(s.loopTrackID, true); err != nil {
		s.lastEvent = fmt.Sprintf("Loop error: %v", err)
		return
	}
	s.lastEvent = "Ambient vault_loop.wav looping"
}

func (s *VaultShowcaseSystem) playChime() {
	am := s.engine.AudioManager()
	_, err := am.PlaySound(s.chimeTrackID, 0, &katsu2d.StackingConfig{
		Enabled:  true,
		MaxStack: 4,
	})
	if err == nil {
		s.chimePulse = 1.0
	}
}

func (s *VaultShowcaseSystem) repackAndHotReload() {
	// 1. Generate a fresh cryptographically random 32-byte AES-256 key.
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		s.lastEvent = fmt.Sprintf("Keygen failed: %v", err)
		return
	}
	newFingerprint := keyFingerprint(newKey)

	// 2. Decrypt the 3 relic PNGs from the currently active encrypted vault.
	var relicPayloads [3][]byte
	for i, spec := range relicSpecs {
		raw, err := s.engine.ReadBundledFile(spec.path)
		if err != nil {
			s.lastEvent = fmt.Sprintf("Read %s failed: %v", spec.path, err)
			return
		}
		relicPayloads[i] = raw
	}

	// 3. Build updated manifest.json noting the rotation count and new key fingerprint.
	nextRepack := s.repackCount + 1
	updatedManifest := s.manifest
	updatedManifest.RepackCount = nextRepack
	updatedManifest.KeyID = newFingerprint
	updatedManifest.SharedKeyHint = "ephemeral-crypto-rand-aes256"
	updatedManifest.Categories = []string{"data", "sprites"}
	updatedManifest.AssetCount = 4

	manifestBytes, err := json.MarshalIndent(updatedManifest, "", "  ")
	if err != nil {
		s.lastEvent = fmt.Sprintf("Manifest encode failed: %v", err)
		return
	}

	// 4. Pack the 3 relics + updated manifest into an in-memory APAK v2 archive.
	pakBytes, err := assetpacker.PackAssetsToBytes([]assetpacker.Asset{
		{Path: relicSpecs[0].path, Type: "image", Content: relicPayloads[0]},
		{Path: relicSpecs[1].path, Type: "image", Content: relicPayloads[1]},
		{Path: relicSpecs[2].path, Type: "image", Content: relicPayloads[2]},
		{Path: manifestAssetPath, Type: "json", Content: manifestBytes},
	}, newKey)
	if err != nil {
		s.lastEvent = fmt.Sprintf("PackAssetsToBytes failed: %v", err)
		return
	}

	// 5. Switch Engine's active reader to the freshly encrypted in-memory archive.
	if err := s.engine.InitAssetReaderFromBytes(pakBytes, newKey); err != nil {
		s.lastEvent = fmt.Sprintf("InitReaderFromBytes err: %v", err)
		return
	}

	// 6. Verify round-trip by reading data/manifest.json back from the new archive.
	verifiedRaw, err := s.engine.ReadBundledFile(manifestAssetPath)
	if err != nil {
		s.lastEvent = fmt.Sprintf("Verify manifest failed: %v", err)
		return
	}
	var verifiedManifest VaultManifest
	if err := json.Unmarshal(verifiedRaw, &verifiedManifest); err != nil {
		s.lastEvent = fmt.Sprintf("Verify JSON failed: %v", err)
		return
	}

	// 7. Hot-reload the active relic texture directly from the newly encrypted vault.
	reloadedTexID := s.engine.TextureManager().LoadFromAssetPacker(relicSpecs[s.activeRelic].path)
	s.relicTexIDs[s.activeRelic] = reloadedTexID
	if sp := s.spriteAccess.Get(s.cardSpriteEnts[s.activeRelic]); sp != nil {
		sp.TextureID = reloadedTexID
	}

	s.manifest = verifiedManifest
	s.repackCount = verifiedManifest.RepackCount
	s.texReloadCount++
	s.keyFingerprint = newFingerprint
	s.keySourceLabel = "CRYPTO/RAND (32B)"
	s.vaultSource = "IN-MEMORY APAK v2"
	s.archiveSizeKiB = float64(len(pakBytes)) / 1024.0
	s.repackFlash = 1.0
	s.relicPulse = 1.0

	s.playChime()
	s.lastEvent = fmt.Sprintf("Re-encrypted vault! Key #%d [%s]", s.repackCount, s.keyFingerprint[:8])
}

func (s *VaultShowcaseSystem) animatePedestal() {
	spec := relicSpecs[s.activeRelic]
	flashCol := color.RGBA{R: 112, G: 255, B: 204, A: 255}
	ringStroke := lerpRGBA(spec.accent, flashCol, s.repackFlash)

	// Slowly rotate arcane hexagon seal behind the relic.
	if tr, sh := s.shapeAccess.Get(s.hexSealEnt); tr != nil && sh != nil {
		tr.Rotation = s.elapsed * 0.35
		pulseScale := 1.0 + 0.03*math.Sin(s.elapsed*2.4) + s.repackFlash*0.08
		tr.Scale = katsu2d.Point{X: pulseScale, Y: pulseScale}
		if hexShape, ok := sh.Shape.(*katsu2d.HexagonShape); ok {
			hexStroke := ringStroke
			hexStroke.A = uint8(130 + int(95*math.Max(s.repackFlash, s.chimePulse)))
			hexShape.SetStroke(2.0, hexStroke)
		}
	}

	// Pulse outer vault circle ring.
	if tr, sh := s.shapeAccess.Get(s.outerRingEnt); tr != nil && sh != nil {
		ringScale := 1.0 + 0.025*math.Sin(s.elapsed*1.8) + s.chimePulse*0.05
		tr.Scale = katsu2d.Point{X: ringScale, Y: ringScale}
		if circ, ok := sh.Shape.(*katsu2d.CircleShape); ok {
			stroke := ringStroke
			stroke.A = uint8(150 + int(90*math.Max(s.repackFlash, s.relicPulse)))
			circ.SetStroke(2.5, stroke)
		}
	}

	// Update soft relic glow halo behind the centerpiece.
	if tr, sh := s.shapeAccess.Get(s.glowHaloEnt); tr != nil && sh != nil {
		tr.Position.Y = relicBaseY + math.Sin(s.elapsed*2.4)*7.0
		haloScale := 0.96 + 0.06*math.Sin(s.elapsed*3.0) + s.relicPulse*0.14
		tr.Scale = katsu2d.Point{X: haloScale, Y: haloScale}
		if circ, ok := sh.Shape.(*katsu2d.CircleShape); ok {
			glowCol := lerpRGBA(spec.glow, color.RGBA{R: 120, G: 255, B: 224, A: 120}, s.repackFlash)
			circ.SetColor(glowCol, glowCol, glowCol, glowCol)
		}
	}

	// Pedestal accent bar tracks active relic accent.
	if _, sh := s.shapeAccess.Get(s.pedestalTrimEnt); sh != nil {
		if rect, ok := sh.Shape.(*katsu2d.RectangleShape); ok {
			rect.SetColor(ringStroke, ringStroke, ringStroke, ringStroke)
		}
	}

	// Telemetry panel border flashes bright emerald-cyan on live re-encrypt.
	if _, sh := s.shapeAccess.Get(s.telemetryBoxEnt); sh != nil {
		if rect, ok := sh.Shape.(*katsu2d.RectangleShape); ok {
			baseBorder := color.RGBA{R: 72, G: 132, B: 186, A: 220}
			borderCol := lerpRGBA(baseBorder, flashCol, s.repackFlash)
			rect.SetStroke(1.5+float32(s.repackFlash)*1.5, borderCol)
		}
	}

	// Highlight selected relic card border.
	for i := range relicSpecs {
		_, sh := s.shapeAccess.Get(s.cardShapeEnts[i])
		if sh == nil {
			continue
		}
		rect, ok := sh.Shape.(*katsu2d.RectangleShape)
		if !ok {
			continue
		}
		if i == s.activeRelic {
			rect.SetStroke(2.5, relicSpecs[i].accent)
		} else {
			rect.SetStroke(1.5, color.RGBA{R: 56, G: 76, B: 108, A: 200})
		}
	}
}

func (s *VaultShowcaseSystem) refreshText() {
	spec := relicSpecs[s.activeRelic]
	holoState := "OFF"
	if s.hologramEnabled {
		holoState = "ON"
	}
	ambientState := "STOPPED"
	if s.engine.AudioManager().IsTrackPlaying(s.loopTrackID) {
		ambientState = "LOOPING"
	}

	if badge := s.textAccess.Get(s.relicBadgeEnt); badge != nil {
		badge.Caption = fmt.Sprintf("%s   |   HOLOGRAM: %s", spec.name, holoState)
		badge.Color = spec.accent
	}

	if tel := s.textAccess.Get(s.telemetryEnt); tel != nil {
		cats := strings.Join(s.manifest.Categories, ", ")
		if len(cats) > 29 {
			cats = cats[:26] + "..."
		}
		name := s.manifest.Name
		if len(name) > 34 {
			name = name[:31] + "..."
		}

		tel.Caption = fmt.Sprintf(
			"VAULT MANIFEST (manifest.json)\n"+
				"Name:   %s\n"+
				"Cipher: %s\n"+
				"Source: %s\n"+
				"Assets: %d entries (%.1f KiB)\n"+
				"Groups: %s\n"+
				"\n"+
				"ENCRYPTION KEY TELEMETRY\n"+
				"Key SHA256: %s\n"+
				"Key Mode:   %s\n"+
				"Rotations:  %d   |   Tex Reloads: %d\n"+
				"\n"+
				"LOADED ASSET MANAGERS (5/5)\n"+
				"[OK] TextureManager  4 PNG textures\n"+
				"[OK] FontManager     pixel_code.otf\n"+
				"[OK] AudioManager    2 WAV tracks\n"+
				"[OK] ShaderManager   hologram.kage\n"+
				"[OK] ReadBundledFile manifest.json\n"+
				"\n"+
				"LIVE RUNTIME STATE\n"+
				"Relic:   %s\n"+
				"Shader:  hologram.kage [%s]\n"+
				"Ambient: vault_loop.wav [%s]",
			name,
			s.manifest.Cipher,
			s.vaultSource,
			s.manifest.AssetCount,
			s.archiveSizeKiB,
			cats,
			s.keyFingerprint,
			s.keySourceLabel,
			s.repackCount,
			s.texReloadCount,
			spec.name,
			holoState,
			ambientState,
		)
	}

	if banner := s.textAccess.Get(s.eventBannerEnt); banner != nil {
		banner.Caption = "EVENT: " + s.lastEvent
		if s.repackFlash > 0.1 {
			banner.Color = color.RGBA{R: 120, G: 255, B: 204, A: 255}
		} else {
			banner.Color = color.RGBA{R: 255, G: 214, B: 120, A: 255}
		}
	}

	if s.hudTextAccess != nil {
		if txt := s.hudTextAccess.Get(s.hudTextEnt); txt != nil {
			txt.Caption = fmt.Sprintf(
				"KATSU2D ENCRYPTED ASSET VAULT  |  %s  |  Rotations: %d  |  FPS: %.0f\n"+
					"[1/2/3] Relic   [E] Hologram   [Space] Ambient Loop   [S] Chime SFX   [R] Live Re-Encrypt",
				s.manifest.Cipher,
				s.repackCount,
				ebiten.ActualFPS(),
			)
		}
	}
}

// RelicShowcaseDrawSystem renders the centerpiece relic above the pedestal,
// applying shaders/hologram.kage when enabled or falling back to BatchRenderer.AddQuad.
type RelicShowcaseDrawSystem struct {
	state       *VaultShowcaseSystem
	tmHandle    teishoku.ResourceHandle[katsu2d.TextureManager]
	shmHandle   teishoku.ResourceHandle[katsu2d.ShaderManager]
	shaderOpts  ebiten.DrawRectShaderOptions
	initialized bool
}

// NewRelicShowcaseDrawSystem creates a draw system bound to the given VaultShowcaseSystem.
func NewRelicShowcaseDrawSystem(state *VaultShowcaseSystem) *RelicShowcaseDrawSystem {
	return &RelicShowcaseDrawSystem{
		state: state,
		shaderOpts: ebiten.DrawRectShaderOptions{
			Uniforms: map[string]any{
				"Time": float32(0),
			},
		},
	}
}

// Initialize resolves TextureManager and ShaderManager resource handles.
func (s *RelicShowcaseDrawSystem) Initialize(w *teishoku.World) {
	if s.initialized || w == nil {
		return
	}
	s.tmHandle = teishoku.UseResource[katsu2d.TextureManager](w.Resources())
	s.shmHandle = teishoku.UseResource[katsu2d.ShaderManager](w.Resources())
	s.initialized = true
}

// Draw renders the floating showcase relic with or without the hologram Kage shader.
func (s *RelicShowcaseDrawSystem) Draw(w *teishoku.World, rdr *katsu2d.BatchRenderer) {
	if !s.initialized {
		s.Initialize(w)
	}
	tm := s.tmHandle.Get()
	if tm == nil {
		return
	}
	img := tm.Get(s.state.activeRelicTexID())
	if img == nil {
		return
	}

	bounds := img.Bounds()
	bw, bh := bounds.Dx(), bounds.Dy()
	if bw <= 0 || bh <= 0 {
		return
	}

	centerX := pedestalCenterX
	centerY := relicBaseY + math.Sin(s.state.elapsed*2.4)*8.0
	rot := math.Sin(s.state.elapsed*1.5) * 0.06
	scale := 3.0 + s.state.relicPulse*0.24

	if s.state.hologramEnabled {
		if shm := s.shmHandle.Get(); shm != nil {
			if shader := shm.Get(s.state.shaderID); shader != nil {
				rdr.Flush()
				s.shaderOpts.GeoM.Reset()
				s.shaderOpts.GeoM.Translate(-float64(bw)*0.5, -float64(bh)*0.5)
				s.shaderOpts.GeoM.Scale(scale, scale)
				s.shaderOpts.GeoM.Rotate(rot)
				s.shaderOpts.GeoM.Translate(centerX, centerY)
				s.shaderOpts.Images[0] = img
				s.shaderOpts.Uniforms["Time"] = float32(s.state.elapsed)

				rdr.GetScreen().DrawRectShader(bw, bh, shader, &s.shaderOpts)
				s.shaderOpts.Images[0] = nil
				return
			}
		}
	}

	rdr.AddQuad(
		katsu2d.V(centerX, centerY),
		katsu2d.V(float64(bw)*0.5, float64(bh)*0.5),
		katsu2d.V(0, 0),
		katsu2d.V(scale, scale),
		rot,
		img,
		color.RGBA{R: 255, G: 255, B: 255, A: 255},
		float32(bounds.Min.X), float32(bounds.Min.Y),
		float32(bounds.Max.X), float32(bounds.Max.Y),
		float64(bw), float64(bh),
	)
}

// Game holds the Katsu2D engine instance for the encrypted asset vault showcase.
type Game struct {
	engine *katsu2d.Engine
}

// NewGame opens assets.pak, loads all 5 asset types from the encrypted bundle,
// configures background, scene, and overlay layers, and enters the showcase scene.
func NewGame() *Game {
	g := &Game{}

	g.engine = katsu2d.NewEngine(
		katsu2d.WithWindowSize(WindowWidth, WindowHeight),
		katsu2d.WithWindowTitle("Katsu2D - Encrypted Asset Vault Showcase"),
		katsu2d.WithWindowResizeMode(ebiten.WindowResizingModeEnabled),
		katsu2d.WithClearColor(color.RGBA{R: 10, G: 14, B: 24, A: 255}),
	)

	// Initialize encrypted APAK v2 asset reader with the shared AES-256 key.
	initialKey := []byte(initialSharedKey)
	if err := g.engine.InitAssetReader(vaultPakPath, initialKey); err != nil {
		log.Fatalf("failed to open encrypted asset vault %q: %v", vaultPakPath, err)
	}

	var archiveKiB float64
	if info, err := os.Stat(vaultPakPath); err == nil {
		archiveKiB = float64(info.Size()) / 1024.0
	}

	// 1. Load bundled JSON manifest via Engine.ReadBundledFile.
	manifestRaw, err := g.engine.ReadBundledFile(manifestAssetPath)
	if err != nil {
		log.Fatalf("failed to read bundled %q: %v", manifestAssetPath, err)
	}
	var manifest VaultManifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		log.Fatalf("failed to decode %q: %v", manifestAssetPath, err)
	}

	// 2. Load textures directly from assets.pak via TextureManager.LoadFromAssetPacker.
	tm := g.engine.TextureManager()
	bgTexID := tm.LoadFromAssetPacker(backdropAssetPath)
	var relicTexIDs [3]int
	for i, spec := range relicSpecs {
		relicTexIDs[i] = tm.LoadFromAssetPacker(spec.path)
	}

	// 3. Load OpenType font directly from assets.pak via FontManager.LoadFromAssetPacker.
	vaultFontID := g.engine.FontManager().LoadFromAssetPacker(fontAssetPath)

	// 4. Load WAV audio tracks directly from assets.pak via AudioManager.LoadFromAssetPacker.
	am := g.engine.AudioManager()
	loopTrackID, err := am.LoadFromAssetPacker(loopAudioPath)
	if err != nil {
		log.Fatalf("failed to load bundled audio %q: %v", loopAudioPath, err)
	}
	chimeTrackID, err := am.LoadFromAssetPacker(chimeAudioPath)
	if err != nil {
		log.Fatalf("failed to load bundled audio %q: %v", chimeAudioPath, err)
	}

	// 5. Load Kage shader directly from assets.pak via ShaderManager.LoadFromAssetPacker.
	shaderID := g.engine.ShaderManager().LoadFromAssetPacker(shaderAssetPath)
	if shaderID < 0 {
		log.Fatalf("failed to compile bundled shader %q", shaderAssetPath)
	}

	// Engine background layer: scenic 800x600 Twilight Glade backdrop from assets.pak.
	globalWorld := g.engine.World()
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](globalWorld).NewEntityWith(
		katsu2d.NewTransformComponent(),
		katsu2d.NewSpriteComponent(bgTexID, WindowWidth, WindowHeight),
	)
	g.engine.AddBackgroundSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
		),
	)

	// Engine overlay HUD using the packed OpenType font.
	hudTextEnt := buildTopHUD(globalWorld, vaultFontID)
	g.engine.AddOverlaySystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.IgnoreCamera(true),
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	vaultSys := &VaultShowcaseSystem{
		engine:          g.engine,
		relicTexIDs:     relicTexIDs,
		vaultFontID:     vaultFontID,
		loopTrackID:     loopTrackID,
		chimeTrackID:    chimeTrackID,
		shaderID:        shaderID,
		manifest:        manifest,
		vaultSource:     "../assets/assets.pak",
		keyFingerprint:  keyFingerprint(initialKey),
		keySourceLabel:  "SHARED AES-256 KEY",
		archiveSizeKiB:  archiveKiB,
		activeRelic:     0,
		hologramEnabled: true,
		lastEvent:       fmt.Sprintf("Loaded %d assets from assets.pak", manifest.AssetCount),
		hudWorld:        globalWorld,
		hudTextEnt:      hudTextEnt,
	}

	scene := katsu2d.NewScene()
	scene.AddSystem(katsu2d.NewInputSystem())
	scene.AddSystem(vaultSys)
	scene.AddSystem(
		katsu2d.NewLayerSystem(
			WindowWidth, WindowHeight,
			katsu2d.AddSystem(katsu2d.NewShapeRenderSystem()),
			katsu2d.AddSystem(katsu2d.NewSpriteSystem()),
			katsu2d.AddSystem(NewRelicShowcaseDrawSystem(vaultSys)),
			katsu2d.AddSystem(katsu2d.NewTextSystem()),
		),
	)

	scene.OnEnter = func(e *katsu2d.Engine) {
		world := scene.World()

		teishoku.NewBuilder[katsu2d.InputComponent](world).NewEntityWith(
			katsu2d.NewInputComponent(vaultBindings),
		)

		shapeBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world)
		spriteBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.SpriteComponent](world)
		textBuilder := teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world)

		// Showcase chamber glass backdrop on left side.
		chamber := katsu2d.NewRectangleShape(416, 492, color.RGBA{R: 10, G: 15, B: 26, A: 176})
		chamber.SetCornerRadius(14, 14, 14, 14)
		chamber.SetStroke(1.5, color.RGBA{R: 62, G: 104, B: 148, A: 190})
		ct := katsu2d.NewTransformComponent()
		ct.Position = katsu2d.Point{X: 28, Y: 82}
		shapeBuilder.NewEntityWith(ct, katsu2d.NewShapeComponent(chamber))

		// Outer arcane vault circle ring centered behind the floating relic.
		const outerR = 114.0
		outerRing := katsu2d.NewCircleShape(outerR, color.RGBA{R: 16, G: 24, B: 42, A: 130})
		outerRing.SetStroke(2.5, relicSpecs[0].accent)
		ort := katsu2d.NewTransformComponent()
		ort.Position = katsu2d.Point{X: pedestalCenterX, Y: relicBaseY}
		ort.Offset = katsu2d.Point{X: outerR, Y: outerR}
		vaultSys.outerRingEnt = shapeBuilder.NewEntityWith(ort, katsu2d.NewShapeComponent(outerRing))

		// Rotating hexagonal arcane seal.
		const hexR = 96.0
		hexSeal := katsu2d.NewHexagonShape(hexR, color.RGBA{R: 20, G: 32, B: 56, A: 110})
		hexSeal.SetCornerRadius(8)
		hexSeal.SetStroke(2.0, color.RGBA{R: 255, G: 98, B: 122, A: 160})
		ht := katsu2d.NewTransformComponent()
		ht.Position = katsu2d.Point{X: pedestalCenterX, Y: relicBaseY}
		ht.Offset = katsu2d.Point{X: hexR, Y: hexR}
		vaultSys.hexSealEnt = shapeBuilder.NewEntityWith(ht, katsu2d.NewShapeComponent(hexSeal))

		// Soft color-matched glow halo behind the floating relic.
		const haloR = 72.0
		halo := katsu2d.NewCircleShape(haloR, relicSpecs[0].glow)
		gt := katsu2d.NewTransformComponent()
		gt.Position = katsu2d.Point{X: pedestalCenterX, Y: relicBaseY}
		gt.Offset = katsu2d.Point{X: haloR, Y: haloR}
		vaultSys.glowHaloEnt = shapeBuilder.NewEntityWith(gt, katsu2d.NewShapeComponent(halo))

		// Pedestal base beneath the floating relic.
		pedestal := katsu2d.NewRectangleShape(228, 28, color.RGBA{R: 26, G: 35, B: 54, A: 245})
		pedestal.SetCornerRadius(8, 8, 4, 4)
		pedestal.SetColor(
			color.RGBA{R: 42, G: 56, B: 82, A: 245},
			color.RGBA{R: 42, G: 56, B: 82, A: 245},
			color.RGBA{R: 18, G: 24, B: 38, A: 245},
			color.RGBA{R: 18, G: 24, B: 38, A: 245},
		)
		pedestal.SetStroke(1.5, color.RGBA{R: 88, G: 118, B: 162, A: 220})
		pt := katsu2d.NewTransformComponent()
		pt.Position = katsu2d.Point{X: pedestalCenterX - 114, Y: 374}
		shapeBuilder.NewEntityWith(pt, katsu2d.NewShapeComponent(pedestal))

		// Glowing accent strip across the pedestal crown.
		trim := katsu2d.NewRectangleShape(176, 4, relicSpecs[0].accent)
		trim.SetCornerRadius(2, 2, 2, 2)
		tt := katsu2d.NewTransformComponent()
		tt.Position = katsu2d.Point{X: pedestalCenterX - 88, Y: 378}
		vaultSys.pedestalTrimEnt = shapeBuilder.NewEntityWith(tt, katsu2d.NewShapeComponent(trim))

		// Active relic title & hologram state badge.
		bt := katsu2d.NewTransformComponent()
		bt.Position = katsu2d.Point{X: pedestalCenterX, Y: 424}
		badgeTxt := katsu2d.NewTextComponent("", vaultFontID, 13, relicSpecs[0].accent)
		badgeTxt.Alignment = katsu2d.TextAlignmentMiddleCenter
		vaultSys.relicBadgeEnt = textBuilder.NewEntityWith(bt, badgeTxt)

		// Three relic selector cards along the bottom of the chamber.
		const cardW = 114.0
		const cardH = 92.0
		const cardGap = 14.0
		startX := pedestalCenterX - (3*cardW+2*cardGap)*0.5
		const cardY = 462.0

		for i, spec := range relicSpecs {
			cx := startX + float64(i)*(cardW+cardGap)

			card := katsu2d.NewRectangleShape(cardW, cardH, color.RGBA{R: 18, G: 25, B: 40, A: 230})
			card.SetCornerRadius(10, 10, 10, 10)
			card.SetStroke(1.5, color.RGBA{R: 56, G: 76, B: 108, A: 200})
			cardTr := katsu2d.NewTransformComponent()
			cardTr.Position = katsu2d.Point{X: cx, Y: cardY}
			vaultSys.cardShapeEnts[i] = shapeBuilder.NewEntityWith(cardTr, katsu2d.NewShapeComponent(card))

			// 64x64 relic thumbnail rendered via SpriteSystem at 0.72x scale (~46x46 px).
			spTr := katsu2d.NewTransformComponent()
			spTr.Position = katsu2d.Point{X: cx + cardW*0.5, Y: cardY + 34}
			spTr.Offset = katsu2d.Point{X: 32, Y: 32}
			spTr.Scale = katsu2d.Point{X: 0.72, Y: 0.72}
			spTr.Z = 2
			vaultSys.cardSpriteEnts[i] = spriteBuilder.NewEntityWith(
				spTr,
				katsu2d.NewSpriteComponent(vaultSys.relicTexIDs[i], 64, 64),
			)

			lblTr := katsu2d.NewTransformComponent()
			lblTr.Position = katsu2d.Point{X: cx + cardW*0.5, Y: cardY + 76}
			lblTxt := katsu2d.NewTextComponent(spec.keyTag, vaultFontID, 11, color.RGBA{R: 218, G: 230, B: 246, A: 255})
			lblTxt.Alignment = katsu2d.TextAlignmentMiddleCenter
			textBuilder.NewEntityWith(lblTr, lblTxt)
		}

		// Right-side live vault telemetry panel.
		telPanel := katsu2d.NewRectangleShape(324, 492, color.RGBA{R: 11, G: 16, B: 28, A: 226})
		telPanel.SetCornerRadius(14, 14, 14, 14)
		telPanel.SetStroke(1.5, color.RGBA{R: 72, G: 132, B: 186, A: 220})
		tpt := katsu2d.NewTransformComponent()
		tpt.Position = katsu2d.Point{X: 460, Y: 82}
		vaultSys.telemetryBoxEnt = shapeBuilder.NewEntityWith(tpt, katsu2d.NewShapeComponent(telPanel))

		// Telemetry body text (packed pixel_code.otf font).
		telTr := katsu2d.NewTransformComponent()
		telTr.Position = katsu2d.Point{X: 476, Y: 98}
		telTxt := katsu2d.NewTextComponent("", vaultFontID, 10.5, color.RGBA{R: 220, G: 234, B: 248, A: 255})
		telTxt.LineSpacing = 17.5
		vaultSys.telemetryEnt = textBuilder.NewEntityWith(telTr, telTxt)

		// Bottom event status pill inside telemetry panel.
		eventPill := katsu2d.NewRectangleShape(292, 34, color.RGBA{R: 18, G: 28, B: 46, A: 235})
		eventPill.SetCornerRadius(8, 8, 8, 8)
		eventPill.SetStroke(1.0, color.RGBA{R: 84, G: 126, B: 170, A: 180})
		ept := katsu2d.NewTransformComponent()
		ept.Position = katsu2d.Point{X: 476, Y: 526}
		shapeBuilder.NewEntityWith(ept, katsu2d.NewShapeComponent(eventPill))

		evTr := katsu2d.NewTransformComponent()
		evTr.Position = katsu2d.Point{X: 486, Y: 543}
		evTxt := katsu2d.NewTextComponent("", vaultFontID, 10, color.RGBA{R: 255, G: 214, B: 120, A: 255})
		evTxt.Alignment = katsu2d.TextAlignmentMiddleRight
		vaultSys.eventBannerEnt = textBuilder.NewEntityWith(evTr, evTxt)

		vaultSys.Initialize(world)
		vaultSys.refreshText()
	}

	g.engine.AddScene("vault", scene)
	g.engine.SwitchScene("vault")

	return g
}

func buildTopHUD(world *teishoku.World, fontID int) teishoku.Entity {
	panel := katsu2d.NewRectangleShape(768, 54, color.RGBA{R: 11, G: 16, B: 28, A: 226})
	panel.SetCornerRadius(10, 10, 10, 10)
	panel.SetStroke(1.5, color.RGBA{R: 78, G: 146, B: 208, A: 225})

	pt := katsu2d.NewTransformComponent()
	pt.Position = katsu2d.Point{X: 16, Y: 12}
	teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.ShapeComponent](world).NewEntityWith(
		pt,
		katsu2d.NewShapeComponent(panel),
	)

	tt := katsu2d.NewTransformComponent()
	tt.Position = katsu2d.Point{X: 28, Y: 20}
	txt := katsu2d.NewTextComponent("", fontID, 11.5, color.RGBA{R: 234, G: 242, B: 252, A: 255})
	txt.LineSpacing = 19
	return teishoku.NewBuilder2[katsu2d.TransformComponent, katsu2d.TextComponent](world).NewEntityWith(tt, txt)
}

func keyFingerprint(key []byte) string {
	sum := sha256.Sum256(key)
	return strings.ToUpper(hex.EncodeToString(sum[:6]))
}

func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = katsu2d.Clamp(t, 0, 1)
	return color.RGBA{
		R: uint8(math.Round(katsu2d.Lerp(float64(a.R), float64(b.R), t))),
		G: uint8(math.Round(katsu2d.Lerp(float64(a.G), float64(b.G), t))),
		B: uint8(math.Round(katsu2d.Lerp(float64(a.B), float64(b.B), t))),
		A: uint8(math.Round(katsu2d.Lerp(float64(a.A), float64(b.A), t))),
	}
}

func main() {
	game := NewGame()
	defer func() {
		if err := game.engine.CloseAssetReader(); err != nil {
			log.Printf("failed to close asset reader: %v", err)
		}
	}()
	if err := game.engine.Run(); err != nil {
		log.Fatal(err)
	}
}
