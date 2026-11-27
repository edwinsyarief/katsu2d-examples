package main

import (
	"bytes"
	"embed"
	"image"
	_ "image/png"
	"log"

	"github.com/edwinsyarief/katsu2d"
	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var embeddedAssets embed.FS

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
// and decoded terrain tile pixels loaded from embedded PNG spritesheets.
type AssetPack struct {
	TilesetTex int
	PlayerTex  int
	PropsTex   int

	SparkTex int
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

// LoadAssetPack initializes engine's embedded FS, loads the 3 crisp PNG spritesheets
// into the texture atlas, and populates all animation/prop sub-bounds.
func LoadAssetPack(engine *katsu2d.Engine) *AssetPack {
	engine.InitFS(embeddedAssets)
	tm := engine.TextureManager()

	pack := &AssetPack{
		TileTextures: make(map[uint16]*ebiten.Image, tilesetTileCount),
		TilesetTex:   tm.LoadEmbedded("assets/tileset_32x32.png"),
		PlayerTex:    tm.LoadEmbedded("assets/player_32x32.png"),
		PropsTex:     tm.LoadEmbedded("assets/props_32x32.png"),
	}

	// Slice tile sub-images from the atlas-packed tileset for WorldSystem fallback/inspection.
	if tsImg := tm.Get(pack.TilesetTex); tsImg != nil {
		b := tsImg.Bounds()
		for col := range tilesetTileCount {
			r := image.Rect(b.Min.X+col*TileSize, b.Min.Y, b.Min.X+(col+1)*TileSize, b.Min.Y+TileSize)
			pack.TileTextures[uint16(col+1)] = tsImg.SubImage(r).(*ebiten.Image)
		}
	}

	// Build DualGridTileset from 32x32 terrain tiles in tileset_32x32.png + built-in corner masks.
	tilesetImg := decodeEmbeddedPNG("assets/tileset_32x32.png")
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
		tileRect := image.Rect(spec.col*TileSize, 0, (spec.col+1)*TileSize, TileSize)
		tileImg := ebiten.NewImageFromImage(subImage(tilesetImg, tileRect))
		pack.DualTileset.AddMaterialWithMask(spec.name, tileImg, spec.mask)
		pack.stagingImages = append(pack.stagingImages, tileImg)
	}
	pack.DualTileset.BuildAtlas()

	// Slice dedicated small particle textures from props_32x32.png row y=192..224
	// so ParticleEmitterSystem renders crisp atlas-packed particles.
	propsImg := decodeEmbeddedPNG("assets/props_32x32.png")
	addSubTexture := func(rect image.Rectangle) int {
		sub := ebiten.NewImageFromImage(subImage(propsImg, rect))
		id := tm.Add(sub)
		if w, _ := tm.AtlasSize(); w > 0 {
			pack.stagingImages = append(pack.stagingImages, sub)
		}
		return id
	}
	pack.SparkTex = addSubTexture(image.Rect(4, 196, 28, 220))
	pack.SmokeTex = addSubTexture(image.Rect(34, 194, 62, 222))
	pack.RainTex = addSubTexture(image.Rect(76, 197, 84, 219))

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

func decodeEmbeddedPNG(path string) image.Image {
	data, err := embeddedAssets.ReadFile(path)
	if err != nil {
		log.Fatalf("biome_world: read embedded %q: %v", path, err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("biome_world: decode embedded %q: %v", path, err)
	}
	return img
}

func subImage(src image.Image, rect image.Rectangle) image.Image {
	type subImager interface {
		SubImage(r image.Rectangle) image.Image
	}
	if si, ok := src.(subImager); ok {
		return si.SubImage(rect)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	for y := range rect.Dy() {
		for x := range rect.Dx() {
			dst.Set(x, y, src.At(rect.Min.X+x, rect.Min.Y+y))
		}
	}
	return dst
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
