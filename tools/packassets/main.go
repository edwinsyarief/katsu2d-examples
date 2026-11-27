package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/edwinsyarief/assetpacker"
)

const defaultSharedKey = "katsu2d-examples-shared-key-2026"

func main() {
	var (
		generate = flag.Bool("generate", false, "regenerate all procedural PNGs, WAVs, hologram.kage, and manifest.json (preserves copied external assets)")
		srcFlag  = flag.String("src", "", "source assets directory (auto-detects ./assets or ../../assets)")
		outFlag  = flag.String("out", "", "output .pak archive path (defaults to <src>/assets.pak)")
		keyFlag  = flag.String("key", defaultSharedKey, "AES-128/192/256 encryption key (16, 24, or 32 bytes)")
		keyEnv   = flag.String("key-env", "", "optional environment variable name holding the encryption key")
	)
	flag.Parse()

	srcDir := resolveSrcDir(*srcFlag)
	outPath := *outFlag
	if outPath == "" {
		outPath = filepath.Join(srcDir, "assets.pak")
	}

	keyStr := *keyFlag
	if *keyEnv != "" {
		if envVal := os.Getenv(*keyEnv); envVal != "" {
			keyStr = envVal
		}
	}
	key := []byte(keyStr)
	switch len(key) {
	case 16, 24, 32:
	default:
		log.Fatalf("invalid AES key length %d bytes (must be 16, 24, or 32 bytes)", len(key))
	}

	if *generate {
		fmt.Printf("Generating procedural assets into %s ...\n", srcDir)
		if err := generateSpriteAssets(srcDir); err != nil {
			log.Fatalf("generate sprites: %v", err)
		}
		if err := generateTextureAssets(srcDir); err != nil {
			log.Fatalf("generate textures: %v", err)
		}
		if err := generateBackdropAssets(srcDir); err != nil {
			log.Fatalf("generate backdrops: %v", err)
		}
		if err := generateMediaAssets(srcDir); err != nil {
			log.Fatalf("generate media: %v", err)
		}
	}

	manifest, err := updateManifest(srcDir)
	if err != nil {
		log.Fatalf("update manifest: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}

	fmt.Printf("Packing %s -> %s ...\n", srcDir, outPath)
	err = assetpacker.PackDir(
		srcDir,
		outPath,
		key,
		assetpacker.WithExclude("*.pak", ".DS_Store", "Thumbs.db"),
	)
	if err != nil {
		log.Fatalf("pack directory: %v", err)
	}

	if err := verifyArchive(outPath, key, manifest.AssetCount); err != nil {
		log.Fatalf("verify archive: %v", err)
	}
}

func resolveSrcDir(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	for _, candidate := range []string{"./assets", filepath.Join("..", "..", "assets")} {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return filepath.Join("..", "..", "assets")
}

func verifyArchive(pakPath string, key []byte, expectedCount int) error {
	reader, err := assetpacker.NewAssetReader(pakPath, key)
	if err != nil {
		return fmt.Errorf("open archive for verification: %w", err)
	}

	paths := reader.List()
	if len(paths) != expectedCount {
		_ = reader.Close()
		return fmt.Errorf("asset count mismatch: archive has %d entries, manifest recorded %d", len(paths), expectedCount)
	}

	catCounts := make(map[string]int)
	var totalRawBytes int64
	for _, p := range paths {
		asset, err := reader.GetAsset(p)
		if err != nil {
			_ = reader.Close()
			return fmt.Errorf("decrypt %q: %w", p, err)
		}
		if len(asset.Content) == 0 {
			_ = reader.Close()
			return fmt.Errorf("asset %q decrypted to 0 bytes", p)
		}
		totalRawBytes += int64(len(asset.Content))
		cat := "root"
		if idx := strings.IndexByte(p, '/'); idx > 0 {
			cat = p[:idx]
		}
		catCounts[cat]++
	}

	if err := reader.Close(); err != nil {
		return fmt.Errorf("close archive reader: %w", err)
	}

	info, err := os.Stat(pakPath)
	if err != nil {
		return fmt.Errorf("stat archive: %w", err)
	}

	cats := make([]string, 0, len(catCounts))
	for cat := range catCounts {
		cats = append(cats, cat)
	}
	slices.Sort(cats)

	fmt.Printf("Verified %d assets in %s (archive: %.2f KiB, raw: %.2f KiB)\n",
		len(paths), pakPath, float64(info.Size())/1024.0, float64(totalRawBytes)/1024.0)
	for _, cat := range cats {
		fmt.Printf("  %-10s : %d\n", cat, catCounts[cat])
	}
	return nil
}
