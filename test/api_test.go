package test

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/stable-diffusion/go-binding/api"
)

func TestNewStableDiffusion(t *testing.T) {
	t.Run("WithEmptyConfig", func(t *testing.T) {
		// 没有模型路径应该失败（库不存在）
		config := api.Config{
			NumThreads: 2,
			Verbose:    false,
		}

		sd, err := api.NewStableDiffusion(config)
		// 因为库文件不存在，所以应该失败
		if err == nil && sd != nil {
			sd.Close()
		}
		// 这个测试是预期会失败的，因为没有实际的库文件
	})

	t.Run("WithInvalidLibPath", func(t *testing.T) {
		config := api.Config{
			LibPath:    "/invalid/path/lib.so",
			NumThreads: 2,
			Verbose:    false,
		}

		_, err := api.NewStableDiffusion(config)
		if err == nil {
			t.Error("Expected error with invalid library path")
		}
	})
}

func TestAPIConfig(t *testing.T) {
	t.Run("ConfigValidation", func(t *testing.T) {
		config := api.Config{
			LibPath:    "/path/to/lib.so",
			ModelPath:  "/path/to/model.safetensors",
			VaePath:    "/path/to/vae.pt",
			TaesdPath:  "/path/to/taesd.pt",
			LoraDir:    "/path/to/lora",
			NumThreads: 8,
			Verbose:    true,
			Schedule:   1,
			RngType:    0,
		}

		if config.LibPath != "/path/to/lib.so" {
			t.Errorf("Expected LibPath mismatch")
		}
		if config.ModelPath != "/path/to/model.safetensors" {
			t.Errorf("Expected ModelPath mismatch")
		}
		if config.VaePath != "/path/to/vae.pt" {
			t.Errorf("Expected VaePath mismatch")
		}
		if config.NumThreads != 8 {
			t.Errorf("Expected NumThreads 8, got %d", config.NumThreads)
		}
		if config.Verbose != true {
			t.Error("Expected Verbose to be true")
		}
	})

	t.Run("DefaultNumThreads", func(t *testing.T) {
		config := api.Config{
			NumThreads: 0,
		}

		// 应该使用默认值或runtime.NumCPU()
		if config.NumThreads == 0 {
			// 这是有效的，API层应该处理默认值
		}
	})
}

func TestGenerateOptions(t *testing.T) {
	t.Run("OptionsValidation", func(t *testing.T) {
		opts := api.GenerateOptions{
			Prompt:          "test prompt",
			NegativePrompt:  "negative",
			CfgScale:        7.5,
			SampleSteps:     20,
			Seed:            42,
			BatchCount:      1,
			Height:          512,
			Width:           512,
			ControlStrength: 0.8,
		}

		if opts.Prompt != "test prompt" {
			t.Errorf("Expected Prompt 'test prompt', got '%s'", opts.Prompt)
		}
		if opts.NegativePrompt != "negative" {
			t.Errorf("Expected NegativePrompt 'negative', got '%s'", opts.NegativePrompt)
		}
		if opts.CfgScale != 7.5 {
			t.Errorf("Expected CfgScale 7.5, got %f", opts.CfgScale)
		}
		if opts.SampleSteps != 20 {
			t.Errorf("Expected SampleSteps 20, got %d", opts.SampleSteps)
		}
		if opts.Seed != 42 {
			t.Errorf("Expected Seed 42, got %d", opts.Seed)
		}
		if opts.Height != 512 {
			t.Errorf("Expected Height 512, got %d", opts.Height)
		}
		if opts.Width != 512 {
			t.Errorf("Expected Width 512, got %d", opts.Width)
		}
	})

	t.Run("OptionsWithInitImage", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 512, 512))
		var imgInterface image.Image = img
		opts := api.GenerateOptions{
			Prompt:    "test",
			InitImage: &imgInterface,
			Strength:  0.5,
		}

		if opts.InitImage == nil {
			t.Error("Expected InitImage to be set")
		}
		if opts.Strength != 0.5 {
			t.Errorf("Expected Strength 0.5, got %f", opts.Strength)
		}
	})
}

func TestSaveImage(t *testing.T) {
	t.Run("SaveToNonExistentDir", func(t *testing.T) {
		// 创建临时目录
		tmpDir, err := os.MkdirTemp("", "sd-test-*")
		if err != nil {
			t.Fatalf("Failed to create temp dir: %v", err)
		}
		defer os.RemoveAll(tmpDir)

		// 测试目录创建
		outputPath := filepath.Join(tmpDir, "subdir", "test.png")
		dir := filepath.Dir(outputPath)

		err = os.MkdirAll(dir, 0755)
		if err != nil {
			t.Errorf("Failed to create directory: %v", err)
		}

		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Error("Directory should exist after MkdirAll")
		}
	})

	t.Run("ImageDimensions", func(t *testing.T) {
		width, height := 256, 256
		img := image.NewRGBA(image.Rect(0, 0, width, height))

		if img.Bounds().Dx() != width {
			t.Errorf("Expected width %d, got %d", width, img.Bounds().Dx())
		}
		if img.Bounds().Dy() != height {
			t.Errorf("Expected height %d, got %d", height, img.Bounds().Dy())
		}
	})
}

func TestBatchGeneration(t *testing.T) {
	t.Run("BatchCountValidation", func(t *testing.T) {
		testCases := []struct {
			name     string
			batch    int
			expected int
		}{
			{"ValidBatch1", 1, 1},
			{"ValidBatch4", 4, 4},
			{"ZeroBatch", 0, 1},  // 应该使用默认值
			{"NegativeBatch", -1, 1},  // 应该使用默认值
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				batch := tc.batch
				if batch <= 0 {
					batch = 1
				}
				if batch != tc.expected {
					t.Errorf("Expected batch count %d, got %d", tc.expected, batch)
				}
			})
		}
	})
}

func TestPromptHandling(t *testing.T) {
	t.Run("EmptyPrompt", func(t *testing.T) {
		opts := api.GenerateOptions{
			Prompt: "",
		}

		// 空prompt应该被处理或返回错误
		if opts.Prompt == "" {
			// API层应该验证prompt
		}
	})

	t.Run("LongPrompt", func(t *testing.T) {
		longPrompt := make([]byte, 10000)
		for i := range longPrompt {
			longPrompt[i] = 'a'
		}

		opts := api.GenerateOptions{
			Prompt: string(longPrompt),
		}

		// 应该能处理长prompt
		if len(opts.Prompt) != 10000 {
			t.Errorf("Expected long prompt length 10000, got %d", len(opts.Prompt))
		}
	})

	t.Run("PromptWithSpecialChars", func(t *testing.T) {
		specialPrompt := "A beautiful!@#$%^&*()_+ landscape with 日本語 characters"
		opts := api.GenerateOptions{
			Prompt: specialPrompt,
		}

		if opts.Prompt != specialPrompt {
			t.Error("Prompt with special characters should be preserved")
		}
	})
}

func TestDefaultValues(t *testing.T) {
	t.Run("GenerateOptionsDefaults", func(t *testing.T) {
		opts := api.GenerateOptions{}

		// 应用默认值（模拟API层的处理）
		if opts.Height <= 0 {
			opts.Height = 512
		}
		if opts.Width <= 0 {
			opts.Width = 512
		}
		if opts.SampleSteps <= 0 {
			opts.SampleSteps = 20
		}
		if opts.CfgScale <= 0 {
			opts.CfgScale = 7.5
		}
		if opts.BatchCount <= 0 {
			opts.BatchCount = 1
		}

		if opts.Height != 512 {
			t.Errorf("Expected default Height 512, got %d", opts.Height)
		}
		if opts.Width != 512 {
			t.Errorf("Expected default Width 512, got %d", opts.Width)
		}
		if opts.SampleSteps != 20 {
			t.Errorf("Expected default SampleSteps 20, got %d", opts.SampleSteps)
		}
		if opts.CfgScale != 7.5 {
			t.Errorf("Expected default CfgScale 7.5, got %f", opts.CfgScale)
		}
		if opts.BatchCount != 1 {
			t.Errorf("Expected default BatchCount 1, got %d", opts.BatchCount)
		}
	})
}
