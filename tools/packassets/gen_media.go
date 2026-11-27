package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const hologramShaderSource = `//kage:unit pixels
package main

var Time float

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	src := imageSrc0At(srcPos)
	if src.a <= 0.001 {
		return vec4(0.0)
	}

	// Unpremultiply base color for clean holographic blend.
	rgb := src.rgb / src.a

	origin := imageSrc0Origin()
	size := max(imageSrc0Size(), vec2(1.0))
	uv := (srcPos - origin) / size

	// Subtle animated horizontal scanlines in screen space.
	scan := 0.90 + 0.10*sin(dstPos.y*2.2+Time*5.0)

	// Diagonal cyan-to-gold holographic shimmer wave.
	sweep := fract(uv.x*0.85 + uv.y*0.65 - Time*0.38)
	band := smoothstep(0.36, 0.50, sweep) * (1.0 - smoothstep(0.50, 0.64, sweep))
	prism := 0.5 + 0.5*sin((uv.x+uv.y)*6.28318+Time*2.2)
	shimmerCol := mix(vec3(0.28, 0.92, 1.0), vec3(1.0, 0.84, 0.36), prism)

	// Gentle ambient glow pulse layered onto the sprite.
	pulse := 0.05 + 0.04*sin(Time*3.0)
	holo := clamp(rgb*scan+shimmerCol*(band*0.35+pulse), vec3(0.0), vec3(1.0))

	return vec4(holo*src.a, src.a) * color
}
`

type vaultManifest struct {
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	Cipher        string   `json:"cipher"`
	SharedKeyHint string   `json:"shared_key_hint"`
	Categories    []string `json:"categories"`
	AssetCount    int      `json:"asset_count"`
	Description   string   `json:"description"`
}

func generateMediaAssets(srcDir string) error {
	if err := writeVaultLoopWAV(filepath.Join(srcDir, "audio", "vault_loop.wav")); err != nil {
		return err
	}
	if err := writeVaultChimeWAV(filepath.Join(srcDir, "audio", "vault_chime.wav")); err != nil {
		return err
	}
	shaderPath := filepath.Join(srcDir, "shaders", "hologram.kage")
	if err := os.MkdirAll(filepath.Dir(shaderPath), 0o755); err != nil {
		return fmt.Errorf("mkdir shaders: %w", err)
	}
	if err := os.WriteFile(shaderPath, []byte(hologramShaderSource), 0o644); err != nil {
		return fmt.Errorf("write hologram.kage: %w", err)
	}
	return nil
}

// writeVaultLoopWAV generates a seamlessly loopable 4.0-second 44100 Hz 16-bit stereo PCM WAV
// featuring a warm ambient Dmaj9 synth pad with exact integer cycles over the loop duration.
func writeVaultLoopWAV(outPath string) error {
	const (
		sampleRate = 44100
		duration   = 4.0
		numFrames  = int(sampleRate * duration)
	)

	// Frequencies snapped to integer multiples of 0.25 Hz (1 / 4.0s) so every partial
	// completes an exact integer number of cycles over 4.0s for a click-free loop.
	type voice struct {
		freq float64
		amp  float64
		pan  float64 // -1..+1
		lfo  float64 // cycles per 4s (integer)
	}
	voices := []voice{
		{freq: 146.75, amp: 0.20, pan: -0.20, lfo: 1}, // D3 root
		{freq: 220.00, amp: 0.16, pan: 0.22, lfo: 2},  // A3 fifth
		{freq: 277.25, amp: 0.13, pan: -0.45, lfo: 1}, // C#4 maj7
		{freq: 330.00, amp: 0.12, pan: 0.45, lfo: 2},  // E4 ninth
		{freq: 370.00, amp: 0.11, pan: -0.10, lfo: 3}, // F#4 third
		{freq: 587.25, amp: 0.06, pan: 0.30, lfo: 2},  // D5 shimmer
	}

	pcm := make([]int16, numFrames*2)
	for i := range numFrames {
		t := float64(i) / float64(sampleRate)
		loopPhase := t / duration // 0..1

		var left, right float64
		for vi, v := range voices {
			// Slow breathing amplitude modulation (exact integer cycles over 4.0s).
			breath := 0.72 + 0.28*math.Sin(2.0*math.Pi*v.lfo*loopPhase+float64(vi)*1.1)
			// Warm fundamental + gentle 2nd & 3rd harmonics.
			w := 2.0 * math.Pi * v.freq * t
			sig := math.Sin(w) + 0.22*math.Sin(2.0*w+0.3) + 0.06*math.Sin(3.0*w)
			sample := sig * v.amp * breath

			// Subtle stereo width modulation.
			pan := clampF(v.pan+0.15*math.Sin(2.0*math.Pi*loopPhase+float64(vi)), -1, 1)
			lGain := math.Cos((pan + 1.0) * math.Pi * 0.25)
			rGain := math.Sin((pan + 1.0) * math.Pi * 0.25)
			left += sample * lGain
			right += sample * rGain
		}

		// Soft gentle saturation limiter.
		left = math.Tanh(left*1.05) * 0.78
		right = math.Tanh(right*1.05) * 0.78

		pcm[i*2] = int16(clampF(left, -1, 1) * 32767.0)
		pcm[i*2+1] = int16(clampF(right, -1, 1) * 32767.0)
	}

	return writeStereoPCM16WAV(outPath, sampleRate, pcm)
}

// writeVaultChimeWAV generates a crisp 0.6-second 44100 Hz 16-bit stereo PCM WAV
// crystalline vault unlock chime (ascending bell triad + sparkly overtones).
func writeVaultChimeWAV(outPath string) error {
	const (
		sampleRate = 44100
		duration   = 0.60
		numFrames  = int(sampleRate * duration)
	)

	type chimeNote struct {
		start float64
		freq  float64
		amp   float64
		decay float64
		pan   float64
	}
	notes := []chimeNote{
		{start: 0.00, freq: 587.33, amp: 0.30, decay: 7.5, pan: -0.35},  // D5
		{start: 0.055, freq: 880.00, amp: 0.28, decay: 7.0, pan: 0.00},  // A5
		{start: 0.110, freq: 1108.73, amp: 0.26, decay: 6.5, pan: 0.30}, // C#6
		{start: 0.165, freq: 1479.98, amp: 0.24, decay: 6.0, pan: 0.15}, // F#6
	}

	pcm := make([]int16, numFrames*2)
	for i := range numFrames {
		t := float64(i) / float64(sampleRate)
		var left, right float64

		for _, n := range notes {
			nt := t - n.start
			if nt < 0 {
				continue
			}
			// Crisp 4ms attack + smooth exponential bell decay.
			attack := clamp01(nt / 0.004)
			env := attack * math.Exp(-nt*n.decay)

			// Crystalline bell partials (1x, 2x, 2.756x metallic sparkle).
			w := 2.0 * math.Pi * n.freq * nt
			sig := 0.72*math.Sin(w) +
				0.20*math.Sin(2.0*w)*math.Exp(-nt*10.0) +
				0.08*math.Sin(2.756*w)*math.Exp(-nt*14.0)

			sample := sig * n.amp * env
			lGain := math.Cos((n.pan + 1.0) * math.Pi * 0.25)
			rGain := math.Sin((n.pan + 1.0) * math.Pi * 0.25)
			left += sample * lGain
			right += sample * rGain
		}

		// Clean fade-out tail in final 25ms to guarantee zero click.
		if remain := duration - t; remain < 0.025 {
			fade := clamp01(remain / 0.025)
			left *= fade
			right *= fade
		}

		left = math.Tanh(left*1.15) * 0.85
		right = math.Tanh(right*1.15) * 0.85

		pcm[i*2] = int16(clampF(left, -1, 1) * 32767.0)
		pcm[i*2+1] = int16(clampF(right, -1, 1) * 32767.0)
	}

	return writeStereoPCM16WAV(outPath, sampleRate, pcm)
}

func writeStereoPCM16WAV(outPath string, sampleRate uint32, pcm []int16) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("mkdir audio: %w", err)
	}
	const (
		channels      uint16 = 2
		bitsPerSample uint16 = 16
	)
	dataSize := uint32(len(pcm) * 2)
	byteRate := sampleRate * uint32(channels) * uint32(bitsPerSample/8)
	blockAlign := channels * (bitsPerSample / 8)

	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 36+dataSize)
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // PCM chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM format
	binary.LittleEndian.PutUint16(buf[22:24], channels)
	binary.LittleEndian.PutUint32(buf[24:28], sampleRate)
	binary.LittleEndian.PutUint32(buf[28:32], byteRate)
	binary.LittleEndian.PutUint16(buf[32:34], blockAlign)
	binary.LittleEndian.PutUint16(buf[34:36], bitsPerSample)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], dataSize)

	offset := 44
	for _, s := range pcm {
		binary.LittleEndian.PutUint16(buf[offset:offset+2], uint16(s))
		offset += 2
	}

	if err := os.WriteFile(outPath, buf, 0o644); err != nil {
		return fmt.Errorf("write wav %s: %w", outPath, err)
	}
	return nil
}

// updateManifest scans srcDir to compute the exact asset count and sorted top-level categories,
// then writes data/manifest.json before packing.
func updateManifest(srcDir string) (vaultManifest, error) {
	catSet := make(map[string]struct{})
	count := 0
	sawManifest := false

	err := filepath.WalkDir(srcDir, func(fullPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if fullPath == srcDir {
			return nil
		}
		name := d.Name()
		if strings.HasPrefix(name, ".") || matchesExclude(name) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}

		rel, err := filepath.Rel(srcDir, fullPath)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if relSlash == "data/manifest.json" {
			sawManifest = true
		}
		if idx := strings.IndexByte(relSlash, '/'); idx > 0 {
			catSet[relSlash[:idx]] = struct{}{}
		}
		count++
		return nil
	})
	if err != nil {
		return vaultManifest{}, fmt.Errorf("scan %s for manifest: %w", srcDir, err)
	}

	if !sawManifest {
		catSet["data"] = struct{}{}
		count++
	}

	categories := make([]string, 0, len(catSet))
	for cat := range catSet {
		categories = append(categories, cat)
	}
	slices.Sort(categories)

	m := vaultManifest{
		Name:          "Katsu2D Examples Shared Asset Vault",
		Version:       "2.0.0",
		Cipher:        "AES-256-GCM (APAK v2)",
		SharedKeyHint: "katsu2d-examples-shared-key-2026",
		Categories:    categories,
		AssetCount:    count,
		Description:   "Encrypted shared PNG sprites, textures, scenic backdrops, audio tracks, OpenType font, Kage shader, and metadata powering all Katsu2D examples.",
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return vaultManifest{}, fmt.Errorf("marshal manifest: %w", err)
	}
	data = append(data, '\n')

	manifestPath := filepath.Join(srcDir, "data", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
		return vaultManifest{}, fmt.Errorf("mkdir data: %w", err)
	}
	if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
		return vaultManifest{}, fmt.Errorf("write manifest.json: %w", err)
	}
	return m, nil
}

func matchesExclude(name string) bool {
	for _, pat := range []string{"*.pak", ".DS_Store", "Thumbs.db"} {
		if ok, _ := path.Match(pat, name); ok {
			return true
		}
	}
	return false
}
