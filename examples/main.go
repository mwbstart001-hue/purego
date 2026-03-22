package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/stable-diffusion/go-binding/api"
)

var (
	Version   = "0.1.0"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// 命令行参数
	prompt := flag.String("prompt", "A beautiful landscape with mountains and lake", "Text prompt for image generation")
	negativePrompt := flag.String("negative", "", "Negative prompt to avoid certain features")
	output := flag.String("output", "output.png", "Output image path")
	width := flag.Int("width", 512, "Image width")
	height := flag.Int("height", 512, "Image height")
	steps := flag.Int("steps", 20, "Number of sampling steps")
	cfgScale := flag.Float64("cfg", 7.5, "CFG scale")
	seed := flag.Int("seed", -1, "Random seed (-1 for random)")
	modelPath := flag.String("model", "", "Path to model file")
	libPath := flag.String("lib", "", "Path to stable-diffusion library")
	numThreads := flag.Int("threads", runtime.NumCPU(), "Number of threads")
	verbose := flag.Bool("verbose", false, "Enable verbose output")
	showVersion := flag.Bool("version", false, "Show version information")
	batchCount := flag.Int("batch", 1, "Batch count for generation")

	flag.Parse()

	if *showVersion {
		fmt.Printf("Stable Diffusion Go Binding\n")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
		fmt.Printf("Git Commit: %s\n", GitCommit)
		fmt.Printf("Go Version: %s\n", runtime.Version())
		fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
		os.Exit(0)
	}

	if *modelPath == "" {
		fmt.Println("Error: model path is required")
		fmt.Println("Use -model flag to specify the model file path")
		flag.Usage()
		os.Exit(1)
	}

	// 检查模型文件是否存在
	if _, err := os.Stat(*modelPath); os.IsNotExist(err) {
		fmt.Printf("Error: model file not found: %s\n", *modelPath)
		os.Exit(1)
	}

	// 配置
	config := api.Config{
		LibPath:    *libPath,
		ModelPath:  *modelPath,
		NumThreads: *numThreads,
		Verbose:    *verbose,
	}

	// 生成实际seed
	actualSeed := *seed
	if actualSeed < 0 {
		actualSeed = int(time.Now().UnixNano())
	}

	fmt.Printf("Stable Diffusion Go Binding v%s\n", Version)
	fmt.Printf("Generating image with prompt: %s\n", *prompt)
	fmt.Printf("Seed: %d, Steps: %d, CFG Scale: %.1f\n", actualSeed, *steps, *cfgScale)
	fmt.Printf("Output: %s\n", *output)

	// 创建SD实例
	start := time.Now()
	sd, err := api.NewStableDiffusion(config)
	if err != nil {
		fmt.Printf("Error creating Stable Diffusion instance: %v\n", err)
		os.Exit(1)
	}
	defer sd.Close()

	fmt.Printf("Initialized in %.2f seconds\n", time.Since(start).Seconds())

	// 生成图像
	start = time.Now()
	img, err := sd.GenerateImage(api.GenerateOptions{
		Prompt:         *prompt,
		NegativePrompt: *negativePrompt,
		CfgScale:       float32(*cfgScale),
		SampleSteps:    *steps,
		Seed:           actualSeed,
		BatchCount:     *batchCount,
		Height:         *height,
		Width:          *width,
	})
	if err != nil {
		fmt.Printf("Error generating image: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated in %.2f seconds\n", time.Since(start).Seconds())

	// 保存图像
	start = time.Now()
	outputDir := filepath.Dir(*output)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Printf("Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	if err := sd.SaveImage(img, *output); err != nil {
		fmt.Printf("Error saving image: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Saved in %.2f seconds\n", time.Since(start).Seconds())
	fmt.Printf("Success! Image saved to: %s\n", *output)
}
