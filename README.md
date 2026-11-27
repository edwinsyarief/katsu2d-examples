# Katsu2D Examples

A collection of 16 standalone `800×600` interactive showcase applications demonstrating [Katsu2D](https://github.com/edwinsyarief/katsu2d), built on [Ebitengine](https://ebitengine.org/) and the [Teishoku](https://github.com/edwinsyarief/teishoku) archetype ECS.

Every example follows the same idiomatic Katsu2D architecture:
- **`katsu2d.Scene` + `Engine` Overlays**: World systems run inside a `Scene` while screen-space HUD panels and typography run on the `Engine` overlay layer via built-in `LayerSystem`, `ShapeRenderSystem`, and `TextSystem` (using Katsu2D's embedded `pixel_code.otf` font at `FontID: 0`, or vault-loaded `fonts/pixel_code.otf`).
- **Built-in `InputSystem` + `InputComponent`**: All keyboard actions, mouse buttons, and mouse wheel input flow through `katsu2d.InputComponent`.
- **Shared Encrypted Asset Vault (`assets/assets.pak`)**: All 16 examples load real PNG textures, spritesheets, backdrops, audio, fonts, shaders, and metadata through `Engine.InitAssetReader("../assets/assets.pak", ...)` with zero runtime procedural placeholder images.
- **HiDPI & Resizable Windows**: Aspect-preserving `LayerSystem` scaling (or viewport-synced `CameraComponent`) ensures crisp rendering at any DPI scaling or window size.

## Prerequisites

- **Go** 1.26+
- **Ebitengine** v2.10.6
- **Teishoku** v1.8.0
- **Katsu2D** v1.0.1
- **AssetPacker** v1.1.0

## Examples

| Example | Description | Showcased Built-in Systems & Features | Controls |
| :--- | :--- | :--- | :--- |
| [`assetpacker`](./assetpacker) | Interactive AES-256-GCM Encrypted Asset Vault displaying packed relic sprites, `hologram.kage` shader FX, packed font/audio, JSON manifest telemetry, and live in-memory re-encryption & hot-reload | `Engine.InitAssetReader`, `Engine.InitAssetReaderFromBytes`, `Engine.ReadBundledFile`, `Engine.CloseAssetReader`, `TextureManager.LoadFromAssetPacker`, `FontManager.LoadFromAssetPacker`, `AudioManager.LoadFromAssetPacker`, `ShaderManager.LoadFromAssetPacker`, `hologram.kage`, `InputSystem`, `LayerSystem`, `TextSystem` | `1-3`: swap relics; `E`: toggle hologram shader; `Space`: toggle ambient loop; `S`: play chime; `R`: live re-encrypt & hot-reload |
| [`audio`](./audio) | Interactive Audio Studio Deck with animated spectrum bars, stereo panner, and tactile pads | `AudioManager`, `FadeSound`, `PlaySound`, `SetPan`, `StackingConfig`, `InputSystem`, `ShapeRenderSystem`, `TextSystem`, `LayerSystem` | `Space`: fade-in music; `F`: stop music; `S`: play SFX; `A`/`D`: stereo pan; `R`: center pan; `1-3`: max SFX stack |
| [`basic`](./basic) | Top-down studio arena with styled bot movement, contact shadows, and collectible energy orbs | `Scene`, `InputSystem`, `ShadowRenderSystem`, `SpriteSystem`, `ShapeRenderSystem`, `TextSystem`, `TagComponent`, `Builder5` | `WASD` / Arrows: move bot; `R`: spawn more orbs |
| [`biome_world`](./biome_world) | Flagship multi-biome pixel-art exploration game with `NewDualGridTilePainter` smooth dual-grid terrain, chunked `WorldSystem` streaming, Minecraft-style JSON caching by world name & seed, minimap, `AnimationSystem` 4-directional `32×32` PNG spritesheets, 1,000+ culled shadows, grass, foliage, cloth flags, Y-ordered campfire particles plus fireflies/rain, and world transitions | `Scene`, `WorldGenerator`, `WorldSystem`, `NewDualGridTilePainter`, `DualGridTileset`, `BuildMinimap`, `CameraSystem`, `AnimationSystem`, `ShadowRenderSystem`, `GrassControllerSystem`, `FoliageSystem`, `ClothSystem`, `ParticleEmitterSystem`, `OrderedSpriteSystem`, `TransitionTo`, `LayerSystem`, `TextSystem` | Keyboard / Mouse: explore biomes, trigger wind gusts, inspect minimap, regenerate seed, and transition worlds |
| [`camera`](./camera) | Bounded 2D world with 4 follow modes, zoom/rotation tweens, shake, bump, and world picking | `Scene`, `InputSystem`, `CameraSystem`, `CameraComponent`, `ActiveCamera`, `SpriteSystem`, `ShapeRenderSystem`, `TextSystem` | `WASD` / Arrows: move; `1-4`: follow mode; `Q`/`E`/Wheel: zoom; `Z`/`C`: rotate; `R`: reset; `Space`: shake; `F`: bump; `L`: bounds; Left Click: place marker |
| [`cloth`](./cloth) | 2D Verlet cloth & flag wind simulation with left-edge flag, top-edge banner, top-corners tapestry, 4 swappable textures, gusts, fold shading, and mouse interaction | `Scene`, `InputSystem`, `ClothSystem`, `ClothComponent`, `ClothPinLeftEdge`, `ClothPinTopEdge`, `ClothPinTopCorners`, `MeshComponent`, `AddWindGust`, `SetForceSources`, `SpriteSystem`, `LayerSystem`, `TextSystem` | Mouse: push/pull cloth; swap textures, trigger wind gusts, and adjust wind/fold shading |
| [`dualgrid`](./dualgrid) | Interactive Top-Down Dual-Grid Map Editor with 5 layered terrains, brush/rect/flood-fill painting, eyedropper, logical-grid & dual-corner debug overlay, pixel-snapped camera, and RLE JSON save/load | `Scene`, `DualGridSystem`, `DualGridComponent`, `DualGridTileset`, `DualGridMap` (`PaintBrush`, `PaintRect`, `FloodFill`, `SaveJSON`, `LoadJSON`), `NewDualGridMask`, `CameraSystem`, `CameraComponent.PixelSnap`, `InputSystem`, `LayerSystem`, `TextSystem` | Mouse / Keyboard: paint brush/rect/flood-fill, eyedropper, toggle logical/dual-corner overlays, pan/zoom camera, and save/load RLE JSON |
| [`foliage`](./foliage) | Twilight botanical glade with layered multi-scale swaying foliage meshes, wind shading, gusts, and live wind tuning | `Scene`, `InputSystem`, `FoliageSystem`, `FoliageControllerComponent`, `FoliageComponent`, `WithFoliageShading`, `StrongWindGust`, `ForceSource`, `MeshComponent`, `ShadowRenderSystem`, `SpriteSystem`, `TextSystem` | `Q`/`E`: wind force; `A`/`D`: wind speed; `W`/`S`: ripple strength; `R`: reset wind |
| [`grass`](./grass) | Sunlit meadow with dense spatial-quadtree wheat field, wind-crest shading, Y-ordered props, cursor force ring, and wind gusts | `Scene`, `InputSystem`, `GrassControllerSystem`, `GrassControllerComponent`, `WithGrassWindShading`, `StrongWindGust`, `ForceSource`, `LayerSystem`, `OrderedSpriteSystem`, `ShapeRenderSystem`, `TextSystem` | Mouse: push blades; `Space`: wind gust; `1-3`: wind presets; `F`: flip wind direction |
| [`line`](./line) | Vector Blueprint Line Studio with drafting grids, gradient & textured splines, UV scrolling, and live joint/cap controls | `Scene`, `InputSystem`, `GridLine`, `Line`, `LineJoint*`, `LineCap*`, `LineTextureTile`, `LineTextureStretch`, `SetTextureMode`, `SetTextureOffset`, `EnableCatmullRom`, `LayerSystem`, `ShapeRenderSystem`, `TextSystem` | Left Click: add point; Right Click: undo; `Space`: closed loop; `J`: joint mode; `C`: cap mode; `S`: Catmull-Rom smooth; `T`: texture mode; `P`: pattern; `U`: UV scroll; `[`/`]`: width; `D`: wireframe; `R`: clear |
| [`orderable`](./orderable) | Autumn torchlit grove with dynamic Y-sorted trees, shrines, projected shadows, and live ember torch | `Scene`, `InputSystem`, `ShadowRenderSystem`, `OrderedSpriteSystem`, `NewYOrderableComponent`, `ParticleEmitterSystem`, `ParticleUpdateSystem`, `FirePreset` | `WASD` / Arrows: walk behind & in front of props; `Space`: toggle torch embers |
| [`particles`](./particles) | Atmospheric VFX stage showcasing all 5 particle presets on a 2x pixel-art layer | `Scene`, `InputSystem`, `ParticleEmitterSystem`, `ParticleUpdateSystem`, `ParticleRenderSystem`, `LayerSystem`, `FirePreset`, `RainPreset`, `SmokePreset`, `ExplosionPreset`, `WhimsicalPreset` | `Q`/`E` or `1-5`: switch presets; Left Click: move/detonate emitter; `Space`: burst; `R`: recenter |
| [`ribbon`](./ribbon) | Cosmic Ribbon Trails studio with multi-stop palettes, textured UV-flowing ribbons, starfield backdrop, and orbiting auto-comet | `Scene`, `InputSystem`, `GridLine`, `RibbonTrails`, `LineTextureTile`, `LineTextureStretch`, `SetTextureMode`, `SetTextureOffset`, `EnableCatmullRom`, `LayerSystem`, `ShapeRenderSystem`, `TextSystem` | Mouse: draw trail; `1-4`/`C`: palette; `A`: toggle auto-comet; `T`: texture mode; `P`: pattern; `U`: UV flow; `[`/`]`: lifetime; `-`/`=`: width; `Space`: wireframe |
| [`shadow`](./shadow) | Sunlit courtyard with projected, drop, contact, and reflection shadows plus Kage Gaussian soft blur | `Scene`, `InputSystem`, `SpriteSystem`, `ShadowRenderSystem`, `ShadowComponent`, `ShadowLightComponent`, `OrderedSpriteSystem`, `ShapeRenderSystem`, `TextSystem` | `WASD` / Arrows: move; `Space`: jump (elevation); `1-4`: shadow mode; `Q`/`E`: sun angle; `T`: auto-sweep; `M`: composited; `B`: blur radius |
| [`shape`](./shape) | Procedural Vector Shape Gallery displaying all 6 built-in shape primitives in labeled studio cards | `Scene`, `InputSystem`, `ShapeRenderSystem`, `TextSystem`, `RectangleShape`, `CircleShape`, `TriangleShape`, `PentagonShape`, `HexagonShape`, `PolygonShape` | `Space`: toggle animation; `S`: toggle strokes; `G`: cycle gradient themes; `R`: reset pose |
| [`transitions`](./transitions) | 6 built-in high-performance scene transitions — Fade, Spotlight, Letterbox, Wipe, CrossFade, Slide — across 3 animated scenes | `Scene`, `Engine.TransitionTo`, `FadeTransition`, `SpotlightTransition`, `LetterboxTransition`, `WipeTransition`, `CrossFadeTransition`, `SlideTransition`, `TransitionOption`, `InputSystem`, `LayerSystem`, `TextSystem` | Trigger transitions across the 3 animated scenes to preview all 6 transition styles |

## Shared Real-PNG Asset Vault (`assets/` & `tools/packassets`)

All 16 examples load real PNG textures, spritesheets, backdrops, audio (`piano.ogg`, `wood-step.mp3`, `vault_loop.wav`, `vault_chime.wav`), fonts (`pixel_code.otf`), shaders (`hologram.kage`), and JSON metadata (`manifest.json`) directly from the shared AES-256-GCM encrypted archive [`assets/assets.pak`](./assets/assets.pak) — with zero runtime procedural placeholder images.

Source assets are organized under [`assets/`](./assets) (`sprites/`, `textures/`, `backdrops/`, `audio/`, `fonts/`, `shaders/`, `data/`). After editing or replacing any `.png` or asset file, repack the vault from the repository root:

```bash
go run ./tools/packassets
```

To regenerate all procedural source PNGs, WAVs, `hologram.kage`, and `manifest.json` before repacking (while preserving copied external assets):

```bash
go run ./tools/packassets -generate
```

## Quick Start

Run any example from its directory (all examples open `../assets/assets.pak` relative to the example folder):

```bash
cd camera
go run .
```

## Workspace Setup

The root [`go.work`](./go.work) configures a Go 1.26 multi-module workspace linking all 16 example modules and `./tools/packassets` against local sibling checkouts of `../assetpacker`, `../katsu2d`, and `../teishoku`:

```
go 1.26.0

use (
	../assetpacker
	../katsu2d
	../teishoku
	./assetpacker
	./audio
	./basic
	./biome_world
	./camera
	./cloth
	./dualgrid
	./foliage
	./grass
	./line
	./orderable
	./particles
	./ribbon
	./shadow
	./shape
	./tools/packassets
	./transitions
)
```

This lets you run and test any example immediately against local `assetpacker`, `katsu2d`, and `teishoku` changes without publishing module tags.
