package sd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInit(t *testing.T) {
	// Note: This test requires the shared library to be present
	// Skip if library is not available
	err := Init()
	if err != nil {
		t.Skipf("Library not available: %v", err)
	}
}

func TestGetSystemInfo(t *testing.T) {
	err := Init()
	if err != nil {
		t.Skipf("Library not available: %v", err)
	}

	info := GetSystemInfo()
	if info == "" {
		t.Error("GetSystemInfo returned empty string")
	}
	t.Logf("System Info: %s", info)
}

func TestGetNumPhysicalCpus(t *testing.T) {
	err := Init()
	if err != nil {
		t.Skipf("Library not available: %v", err)
	}

	cpus := GetNumPhysicalCpus()
	if cpus <= 0 {
		t.Errorf("Expected positive CPU count, got %d", cpus)
	}
	t.Logf("Physical CPUs: %d", cpus)
}

func TestSDParamsDefaults(t *testing.T) {
	params := SDParams{
		ModelPath:      "test-model.safetensors",
		Prompt:         "a beautiful landscape",
		NegativePrompt: "blurry, low quality",
		Width:          512,
		Height:         512,
		SampleSteps:    20,
		Seed:           42,
		CfgScale:       7.0,
		BatchCount:     1,
		Threads:        4,
	}

	if params.Width != 512 {
		t.Errorf("Expected width 512, got %d", params.Width)
	}
	if params.Height != 512 {
		t.Errorf("Expected height 512, got %d", params.Height)
	}
	if params.Seed != 42 {
		t.Errorf("Expected seed 42, got %d", params.Seed)
	}
}

func TestSDImageConversion(t *testing.T) {
	// Create a simple test image
	img := &SDImage{
		Width:   64,
		Height:  64,
		Channel: 3,
		Data:    make([]byte, 64*64*3),
	}

	// Fill with test data
	for i := range img.Data {
		img.Data[i] = byte(i % 256)
	}

	// Convert to Go image
	goImg := img.ToGoImage()
	if goImg == nil {
		t.Error("ToGoImage returned nil")
	}

	bounds := goImg.Bounds()
	if bounds.Dx() != 64 || bounds.Dy() != 64 {
		t.Errorf("Expected 64x64 image, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestSDImageSaveAndLoad(t *testing.T) {
	// Create a temporary directory
	tmpDir := t.TempDir()

	// Create a simple test image
	img := &SDImage{
		Width:   32,
		Height:  32,
		Channel: 3,
		Data:    make([]byte, 32*32*3),
	}

	// Fill with red color
	for i := 0; i < len(img.Data); i += 3 {
		img.Data[i] = 255   // R
		img.Data[i+1] = 0   // G
		img.Data[i+2] = 0   // B
	}

	// Save the image
	savePath := filepath.Join(tmpDir, "test.png")
	err := img.Save(savePath)
	if err != nil {
		t.Fatalf("Failed to save image: %v", err)
	}

	// Check file exists
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		t.Error("Saved image file does not exist")
	}
}

func TestPlatformSupport(t *testing.T) {
	supportedPlatforms := []string{"darwin", "linux", "windows"}
	found := false
	for _, platform := range supportedPlatforms {
		if runtime.GOOS == platform {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Platform %s is not supported", runtime.GOOS)
	}
}

func TestLibraryPaths(t *testing.T) {
	paths, ok := libPaths[runtime.GOOS]
	if !ok {
		t.Fatalf("No library paths defined for platform: %s", runtime.GOOS)
	}
	if len(paths) == 0 {
		t.Error("Library paths slice is empty")
	}

	for _, path := range paths {
		if path == "" {
			t.Error("Empty library path found")
		}
	}
}

func TestSDTypeConstants(t *testing.T) {
	// Verify SDType constants are defined
	types := []SDType{
		SDTypeF32, SDTypeF16, SDTypeQ4_0, SDTypeQ4_1,
		SDTypeQ5_0, SDTypeQ5_1, SDTypeQ8_0, SDTypeQ8_1,
		SDTypeQ2_K, SDTypeQ3_K, SDTypeQ4_K, SDTypeQ5_K,
		SDTypeQ6_K, SDTypeQ8_K, SDTypeI8, SDTypeI16, SDTypeI32,
	}

	for i, typ := range types {
		if typ != SDType(i+1) {
			t.Errorf("SDType constant at index %d has unexpected value", i)
		}
	}
}

func TestSDScheduleConstants(t *testing.T) {
	schedules := []SDSchedule{
		SDScheduleDefault, SDScheduleDiscrete, SDScheduleKarras,
		SDScheduleExponential, SDScheduleAYS, SDScheduleGITS,
	}

	for i, sched := range schedules {
		if sched != SDSchedule(i) {
			t.Errorf("SDSchedule constant at index %d has unexpected value", i)
		}
	}
}

func TestSDModeConstants(t *testing.T) {
	modes := []SDMode{
		SDModeTxt2Img, SDModeImg2Img, SDModeUpscale,
	}

	for i, mode := range modes {
		if mode != SDMode(i) {
			t.Errorf("SDMode constant at index %d has unexpected value", i)
		}
	}
}

func TestSDLogLevelConstants(t *testing.T) {
	levels := []SDLogLevel{
		SDLogLevelDebug, SDLogLevelInfo, SDLogLevelWarn, SDLogLevelError,
	}

	for i, level := range levels {
		if level != SDLogLevel(i) {
			t.Errorf("SDLogLevel constant at index %d has unexpected value", i)
		}
	}
}

func BenchmarkSDImageToGoImage(b *testing.B) {
	img := &SDImage{
		Width:   512,
		Height:  512,
		Channel: 3,
		Data:    make([]byte, 512*512*3),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = img.ToGoImage()
	}
}
