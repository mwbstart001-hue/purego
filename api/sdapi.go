package api

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	
	"github.com/stable-diffusion/go-binding/binding"
)

// StableDiffusion 主要API结构体
type StableDiffusion struct {
	binding *binding.SDBinding
	context binding.SDContextInterface
	modelPath string
}

// Config 配置选项
type Config struct {
	LibPath     string
	ModelPath   string
	VaePath     string
	TaesdPath   string
	LoraDir     string
	NumThreads  int
	Verbose     bool
	Schedule    int
	RngType     int
}

// GenerateOptions 生成选项
type GenerateOptions struct {
	Prompt           string
	NegativePrompt   string
	CfgScale         float32
	SampleSteps      int
	Seed             int
	BatchCount       int
	Height           int
	Width            int
	ControlCond      string
	ControlStrength  float32
	InitImage        *image.Image
	Strength         float32
}

// NewStableDiffusion 创建新的StableDiffusion实例
func NewStableDiffusion(config Config) (*StableDiffusion, error) {
	libPath := config.LibPath
	if libPath == "" {
		libPath = getDefaultLibPath()
	}
	
	b, err := binding.NewSDBinding(libPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create binding: %w", err)
	}
	
	ctx, err := b.NewContext(binding.SDParams{
		NumThreads:            config.NumThreads,
		Verbose:               config.Verbose,
		VaeDecodeOnly:         false,
		VaeTiling:             false,
		FreeParamsImmediately: true,
	})
	if err != nil {
		b.Close()
		return nil, fmt.Errorf("failed to create context: %w", err)
	}
	
	sd := &StableDiffusion{
		binding:   b,
		context:   ctx,
		modelPath: config.ModelPath,
	}
	
	if config.ModelPath != "" {
		if err := sd.LoadModel(config.ModelPath, config.VaePath, config.TaesdPath, config.LoraDir, config.Schedule, config.RngType); err != nil {
			sd.Close()
			return nil, err
		}
	}
	
	return sd, nil
}

// LoadModel 加载模型
func (sd *StableDiffusion) LoadModel(modelPath, vaePath, taesdPath, loraDir string, schedule, rngType int) error {
	return sd.context.LoadModelFromFile(modelPath, vaePath, taesdPath, loraDir, schedule, rngType)
}

// GenerateImage 生成单张图像
func (sd *StableDiffusion) GenerateImage(options GenerateOptions) (*image.RGBA, error) {
	if options.Height <= 0 {
		options.Height = 512
	}
	if options.Width <= 0 {
		options.Width = 512
	}
	if options.SampleSteps <= 0 {
		options.SampleSteps = 20
	}
	if options.CfgScale <= 0 {
		options.CfgScale = 7.5
	}
	if options.BatchCount <= 0 {
		options.BatchCount = 1
	}
	
	var imgData []byte
	var err error
	
	if options.InitImage != nil {
		imgData, err = sd.generateFromImage(options)
	} else {
		imgData, err = sd.generateFromText(options)
	}
	
	if err != nil {
		return nil, err
	}
	
	return bytesToImage(imgData, options.Width, options.Height), nil
}

// GenerateBatch 批量生成图像
func (sd *StableDiffusion) GenerateBatch(options GenerateOptions) ([]*image.RGBA, error) {
	// 简化实现，实际应该支持批量生成
	img, err := sd.GenerateImage(options)
	if err != nil {
		return nil, err
	}
	return []*image.RGBA{img}, nil
}

// SaveImage 保存图像到文件
func (sd *StableDiffusion) SaveImage(img *image.RGBA, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	
	return png.Encode(f, img)
}

// Close 释放资源
func (sd *StableDiffusion) Close() {
	if sd.context != nil {
		sd.context.Free()
	}
	if sd.binding != nil {
		sd.binding.Close()
	}
}

func (sd *StableDiffusion) generateFromText(options GenerateOptions) ([]byte, error) {
	return sd.context.Generate(
		options.Prompt,
		options.NegativePrompt,
		options.CfgScale,
		options.SampleSteps,
		options.Seed,
		options.BatchCount,
		options.Height,
		options.Width,
		options.ControlCond,
		options.ControlStrength,
	)
}

func (sd *StableDiffusion) generateFromImage(options GenerateOptions) ([]byte, error) {
	// 简化实现，实际需要处理图像到字节的转换
	return sd.generateFromText(options)
}

func bytesToImage(data []byte, width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	idx := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if idx+3 < len(data) {
				img.Set(x, y, color.RGBA{
					R: data[idx],
					G: data[idx+1],
					B: data[idx+2],
					A: data[idx+3],
				})
			}
			idx += 4
		}
	}
	return img
}

func getDefaultLibPath() string {
	switch runtime.GOOS {
	case "darwin":
		return "libstable-diffusion.dylib"
	case "linux":
		return "libstable-diffusion.so"
	case "windows":
		return "stable-diffusion.dll"
	default:
		return "libstable-diffusion.so"
	}
}
