package api

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sdgo/sdgo/bind"
	"github.com/sdgo/sdgo/platform"
)

type Client struct {
	lib    *bind.SDLibrary
	model  *bind.Model
	config *Config
	mu     sync.RWMutex
}

type Config struct {
	ModelPath      string
	VaePath        string
	TaesdPath      string
	ControlNetPath string
	LoraModelDir   string
	EmbedDir       string
	Threads        int
	F16Memory      bool
	Quantization   bool
	LibraryPath    string
}

type GenerateRequest struct {
	Prompt         string
	NegativePrompt string
	Width          int
	Height         int
	Steps          int
	Seed           int64
	CFGScale       float32
	SampleMethod   string
	Scheduler      string
	OutputDir      string
	OutputPrefix   string
}

type GenerateResult struct {
	Images     []*Image
	Seed       int64
	Steps      int
	Width      int
	Height     int
	GenerationTime time.Duration
}

type Image struct {
	Path     string
	Data     []byte
	Width    int
	Height   int
	Channels int
}

type ProgressCallback func(step int, total int, progress float64)

func NewClient(config *Config) (*Client, error) {
	if config == nil {
		config = &Config{}
	}

	platformInfo := platform.GetPlatformInfo()
	if !platformInfo.IsSupported() {
		return nil, fmt.Errorf("unsupported platform: %s", platformInfo.String())
	}

	libPath := config.LibraryPath
	if libPath == "" {
		var err error
		libPath, err = platformInfo.FindLibrary()
		if err != nil {
			return nil, fmt.Errorf("failed to find library: %w", err)
		}
	}

	lib, err := bind.NewSDLibrary(bind.WithLibraryPath(libPath))
	if err != nil {
		return nil, fmt.Errorf("failed to load library: %w", err)
	}

	if config.Threads <= 0 {
		config.Threads = platformInfo.GetDefaultThreads()
	}

	return &Client{
		lib:    lib,
		config: config,
	}, nil
}

func (c *Client) LoadModel() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.model != nil {
		c.model.Free()
	}

	model, err := c.lib.LoadModel(bind.ModelParams{
		ModelPath:      c.config.ModelPath,
		VaePath:        c.config.VaePath,
		TaesdPath:      c.config.TaesdPath,
		ControlNetPath: c.config.ControlNetPath,
		LoraModelDir:   c.config.LoraModelDir,
		EmbedDir:       c.config.EmbedDir,
		Threads:        c.config.Threads,
		F16Memory:      c.config.F16Memory,
		Quantization:   c.config.Quantization,
	})

	if err != nil {
		return fmt.Errorf("failed to load model: %w", err)
	}

	c.model = model
	return nil
}

func (c *Client) Generate(ctx context.Context, req GenerateRequest) (*GenerateResult, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.model == nil {
		return nil, fmt.Errorf("model not loaded")
	}

	if req.Width <= 0 {
		req.Width = 512
	}
	if req.Height <= 0 {
		req.Height = 512
	}
	if req.Steps <= 0 {
		req.Steps = 20
	}
	if req.CFGScale <= 0 {
		req.CFGScale = 7.0
	}
	if req.SampleMethod == "" {
		req.SampleMethod = "euler_a"
	}

	start := time.Now()

	images, err := c.model.Generate(bind.GenerateParams{
		Prompt:         req.Prompt,
		NegativePrompt: req.NegativePrompt,
		Width:          req.Width,
		Height:         req.Height,
		Steps:          req.Steps,
		Seed:           req.Seed,
		CFGScale:       req.CFGScale,
		SampleMethod:   req.SampleMethod,
		Scheduler:      req.Scheduler,
	})

	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	result := &GenerateResult{
		Seed:           req.Seed,
		Steps:          req.Steps,
		Width:          req.Width,
		Height:         req.Height,
		GenerationTime: time.Since(start),
	}

	if req.OutputDir != "" {
		if err := os.MkdirAll(req.OutputDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create output directory: %w", err)
		}
	}

	for i, img := range images {
		data := img.Data()

		outputPath := ""
		if req.OutputDir != "" {
			filename := fmt.Sprintf("%s_%d_%d.png", req.OutputPrefix, time.Now().Unix(), i)
			if req.OutputPrefix == "" {
				filename = fmt.Sprintf("output_%d_%d.png", time.Now().Unix(), i)
			}
			outputPath = filepath.Join(req.OutputDir, filename)

			if err := img.SaveToFile(outputPath); err != nil {
				return nil, fmt.Errorf("failed to save image: %w", err)
			}
		}

		result.Images = append(result.Images, &Image{
			Path:     outputPath,
			Data:     data,
			Width:    img.Width,
			Height:   img.Height,
			Channels: img.Channels,
		})

		img.Free()
	}

	return result, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.model != nil {
		c.model.Free()
		c.model = nil
	}

	if c.lib != nil {
		return c.lib.Close()
	}

	return nil
}

func (c *Client) IsLoaded() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.model != nil
}

func (c *Client) GetLastError() string {
	return c.lib.GetLastError()
}

type BatchGenerateRequest struct {
	Prompts        []string
	NegativePrompt string
	Width          int
	Height         int
	Steps          int
	Seed           int64
	CFGScale       float32
	SampleMethod   string
	Scheduler      string
	OutputDir      string
	OutputPrefix   string
}

type BatchGenerateResult struct {
	Results []*GenerateResult
	TotalTime time.Duration
}

func (c *Client) BatchGenerate(ctx context.Context, req BatchGenerateRequest) (*BatchGenerateResult, error) {
	start := time.Now()
	result := &BatchGenerateResult{
		Results: make([]*GenerateResult, 0, len(req.Prompts)),
	}

	for i, prompt := range req.Prompts {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		genReq := GenerateRequest{
			Prompt:         prompt,
			NegativePrompt: req.NegativePrompt,
			Width:          req.Width,
			Height:         req.Height,
			Steps:          req.Steps,
			Seed:           req.Seed + int64(i),
			CFGScale:       req.CFGScale,
			SampleMethod:   req.SampleMethod,
			Scheduler:      req.Scheduler,
			OutputDir:      req.OutputDir,
			OutputPrefix:   fmt.Sprintf("%s_%d", req.OutputPrefix, i),
		}

		genResult, err := c.Generate(ctx, genReq)
		if err != nil {
			return result, fmt.Errorf("batch generation failed at prompt %d: %w", i, err)
		}

		result.Results = append(result.Results, genResult)
	}

	result.TotalTime = time.Since(start)
	return result, nil
}

type ModelInfo struct {
	Type        string
	Width       int
	Height      int
	Channels    int
	HasVae      bool
	HasTaesd    bool
	HasLora     bool
	HasEmbed    bool
	Quantized   bool
}

func (c *Client) GetModelInfo() (*ModelInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.model == nil {
		return nil, fmt.Errorf("model not loaded")
	}

	return &ModelInfo{
		Type:      "stable-diffusion",
		Width:     512,
		Height:    512,
		Channels:  3,
		HasVae:    c.config.VaePath != "",
		HasTaesd:  c.config.TaesdPath != "",
		HasLora:   c.config.LoraModelDir != "",
		HasEmbed:  c.config.EmbedDir != "",
		Quantized: c.config.Quantization,
	}, nil
}

func GetPlatformInfo() string {
	info := platform.GetPlatformInfo()
	caps := platform.GetPlatformCapabilities()

	result := fmt.Sprintf("Platform: %s\n", info.String())
	result += "Capabilities:\n"
	for cap, enabled := range caps {
		status := "disabled"
		if enabled {
			status = "enabled"
		}
		result += fmt.Sprintf("  - %s: %s\n", cap, status)
	}

	return result
}
