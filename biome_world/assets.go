package main

import (
	"image"

	"github.com/edwinsyarief/katsu2d"
	"github.com/hajimehoshi/ebiten/v2"
)

// Tile IDs registered into WorldSystem's tile texture palette (col 0..11 of tileset_32x32.png).
const (
	TileDeepOcean     uint16 = 1
	TileShallowWaterA uint16 = 2
	TileShallowWaterB uint16 = 3
	TileSandA         uint16 = 4
	TileSandB         uint16 = 5
	TileMeadowA       uint16 = 6
	TileMeadowB       uint16 = 7
	TileMeadowC       uint16 = 8
	TileForestA       uint16 = 9
	TileForestB       uint16 = 10
	TileHighlandA     uint16 = 11
	TileHighlandB     uint16 = 12
)

const tilesetTileCount = 12

// AssetPack holds TextureManager IDs, animation frame bounds, prop sub-rects,
// and terrain tile textures loaded from the shared encrypted asset vault.
type AssetPack struct {
	TilesetTex int
	PlayerTex  int
	PropsTex   int

	SparkTex int
	EmberTex int
	SmokeTex int
	RainTex  int

	TileTextures map[uint16]*ebiten.Image
	DualTileset  *katsu2d.DualGridTileset

	// Player directional walk frames (4 rows x 4 cols of 32x32).
	PlayerWalkDown  [4]katsu2d.Bound
	PlayerWalkUp    [4]katsu2d.Bound
	PlayerWalkLeft  [4]katsu2d.Bound
	PlayerWalkRight [4]katsu2d.Bound

	// Prop sub-rects inside props_32x32.png.
	OakTreeBound     katsu2d.Bound
	PineTreeBound    katsu2d.Bound
	MapleTreeBound   katsu2d.Bound
	PalmTreeBound    katsu2d.Bound
	BoulderBound     katsu2d.Bound
	RuinPillarBound  katsu2d.Bound
	BushBound        katsu2d.Bound
	GrassTuftABound  katsu2d.Bound
	GrassTuftBBound  katsu2d.Bound
	WildflowerABound katsu2d.Bound
	WildflowerBBound katsu2d.Bound
	FlagpoleBound    katsu2d.Bound
	CampfireFrames   [4]katsu2d.Bound
	OutpostFlagBound katsu2d.Bound
	CampBannerBound  katsu2d.Bound

	stagingImages []*ebiten.Image
}

// ReleaseStaging deallocates temporary staging images once Ebitengine has flushed atlas draws.
func (a *AssetPack) ReleaseStaging() {
	for i, img := range a.stagingImages {
		if img != nil {
			img.Deallocate()
			a.stagingImages[i] = nil
		}
	}
	a.stagingImages = a.stagingImages[:0]
}

// Dispose deallocates any remaining staging images and disposes the dual-grid tileset atlas.
func (a *AssetPack) Dispose() {
	if a == nil {
		return
	}
	a.ReleaseStaging()
	if a.DualTileset != nil {
		a.DualTileset.Dispose()
		a.DualTileset = nil
	}
}

func makeBound(x, y, w, h int) katsu2d.Bound {
	return katsu2d.Bound{
		Min: katsu2d.Point{X: float64(x), Y: float64(y)},
		Max: katsu2d.Point{X: float64(x + w), Y: float64(y + h)},
	}
}

// LoadAssetPack loads all PNG spritesheets and particle textures from the active
// asset packer bundle into the texture atlas, and populates all animation/prop sub-bounds.
func LoadAssetPack(engine *katsu2d.Engine) *AssetPack {
	tm := engine.TextureManager()

	pack := &AssetPack{
		TileTextures: make(map[uint16]*ebiten.Image, tilesetTileCount),
		TilesetTex:   tm.LoadFromAssetPacker("sprites/tileset_32x32.png"),
		PlayerTex:    tm.LoadFromAssetPacker("sprites/player_32x32.png"),
		PropsTex:     tm.LoadFromAssetPacker("sprites/props_32x32.png"),
		SparkTex:     tm.LoadFromAssetPacker("textures/particle_spark.png"),
		EmberTex:     tm.LoadFromAssetPacker("textures/particle_ember.png"),
		SmokeTex:     tm.LoadFromAssetPacker("textures/particle_smoke.png"),
		RainTex:      tm.LoadFromAssetPacker("textures/particle_rain.png"),
	}

	// Slice tile sub-images from the atlas-packed tileset for WorldSystem fallback/inspection
	// and dual-grid material generation.
	if tsImg := tm.Get(pack.TilesetTex); tsImg != nil {
		b := tsImg.Bounds()
		for col := range tilesetTileCount {
			r := image.Rect(b.Min.X+col*TileSize, b.Min.Y, b.Min.X+(col+1)*TileSize, b.Min.Y+TileSize)
			pack.TileTextures[uint16(col+1)] = tsImg.SubImage(r).(*ebiten.Image)
		}
	}

	// Build DualGridTileset from the 32x32 terrain tiles in tileset_32x32.png + built-in corner masks.
	softMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskSoft)
	organicMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskOrganic)
	rockyMask := katsu2d.NewDualGridMask(TileSize, katsu2d.DualMaskRocky)
	pack.stagingImages = append(pack.stagingImages, softMask, organicMask, rockyMask)

	pack.DualTileset = katsu2d.NewDualGridTileset(TileSize)
	type dualMaterialSpec struct {
		name string
		col  int
		mask *ebiten.Image
	}
	dualSpecs := []dualMaterialSpec{
		{name: "Deep Ocean", col: 0, mask: softMask},
		{name: "Shallow Coast Water", col: 1, mask: softMask},
		{name: "Golden Sand Beach", col: 3, mask: softMask},
		{name: "Sunlit Meadow", col: 5, mask: organicMask},
		{name: "Emerald Forest Floor", col: 8, mask: organicMask},
		{name: "Misty Autumn Highlands", col: 10, mask: rockyMask},
	}
	for _, spec := range dualSpecs {
		tileImg := pack.TileTextures[uint16(spec.col+1)]
		pack.DualTileset.AddMaterialWithMask(spec.name, tileImg, spec.mask)
	}
	pack.DualTileset.BuildAtlas()

	// Player 4x4 directional walk animation bounds.
	for col := range 4 {
		x := col * 32
		pack.PlayerWalkDown[col] = makeBound(x, 0, 32, 32)
		pack.PlayerWalkUp[col] = makeBound(x, 32, 32, 32)
		pack.PlayerWalkLeft[col] = makeBound(x, 64, 32, 32)
		pack.PlayerWalkRight[col] = makeBound(x, 96, 32, 32)
	}

	// Props bounds on 256x256 sheet.
	pack.OakTreeBound = makeBound(0, 0, 64, 64)
	pack.PineTreeBound = makeBound(64, 0, 64, 64)
	pack.MapleTreeBound = makeBound(128, 0, 64, 64)
	pack.PalmTreeBound = makeBound(192, 0, 64, 64)

	pack.BoulderBound = makeBound(0, 64, 32, 32)
	pack.RuinPillarBound = makeBound(32, 64, 32, 64)
	pack.BushBound = makeBound(64, 64, 32, 32)
	pack.GrassTuftABound = makeBound(96, 64, 32, 32)
	pack.GrassTuftBBound = makeBound(128, 64, 32, 32)
	pack.WildflowerABound = makeBound(160, 64, 32, 32)
	pack.WildflowerBBound = makeBound(192, 64, 32, 32)
	pack.FlagpoleBound = makeBound(224, 64, 32, 64)

	for col := range 4 {
		pack.CampfireFrames[col] = makeBound(col*32, 128, 32, 32)
	}
	pack.OutpostFlagBound = makeBound(0, 160, 64, 32)
	pack.CampBannerBound = makeBound(64, 160, 64, 32)

	return pack
}

// NewTilePainter returns a GPU-batched WorldSystem TilePainter backed by DualTileset.
func (a *AssetPack) NewTilePainter(gen *katsu2d.WorldGenerator) katsu2d.TilePainter {
	return katsu2d.NewDualGridTilePainter(
		gen,
		a.DualTileset,
		func(_, _ int, _ uint16, biome katsu2d.BiomeID) katsu2d.DualMaterialID {
			switch biome {
			case BiomeDeepOcean:
				return 0
			case BiomeShallowWater:
				return 1
			case BiomeBeach:
				return 2
			case BiomeMeadow:
				return 3
			case BiomeForest:
				return 4
			case BiomeHighlands:
				return 5
			default:
				return 0
			}
		},
	)
}
