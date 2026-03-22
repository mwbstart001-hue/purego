package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/example/sd-go/sd"
)

func main() {
	// Parse command line arguments
	var (
		modelPath      = flag.String("model", "", "Path to the model file (required)")
		vaePath        = flag.String("vae", "", "Path to the VAE file (optional)")
		prompt         = flag.String("prompt", "a beautiful landscape", "Text prompt for generation")
		negativePrompt = flag.String("negative", "", "Negative prompt")
		outputPath     = flag.String("output", "output.png", "Output image path")
		width          = flag.Int("width", 512, "Image width")
		height         = flag.Int("height", 512, "Image height")
		steps          = flag.Int("steps", 20, "Number of sampling steps")
		seed           = flag.Int64("seed", -1, "Random seed (-1 for random)")
		cfgScale       = flag.Float64("cfg", 7.0, "CFG scale")
		batchCount     = flag.Int("batch", 1, "Number of images to generate")
		threads        = flag.Int("threads", 4, "Number of threads")
	)
	flag.Parse()

	if *modelPath == "" {
		fmt.Println("Error: Model path is required")
		flag.Usage()
		os.Exit(1)
	}

	// Initialize the library
	fmt.Println("Initializing stable-diffusion library...")
	if err := sd.Init(); err != nil {
		log.Fatalf("Failed to initialize library: %v", err)
	}

	// Print system info
	fmt.Printf("System Info: %s\n", sd.GetSystemInfo())
	fmt.Printf("Physical CPUs: %d\n", sd.GetNumPhysicalCpus())

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(*outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Set random seed if not specified
	if *seed < 0 {
		*seed = time.Now().UnixNano()
	}

	// Create context parameters
	params := sd.SDParams{
		ModelPath:      *modelPath,
		VaePath:        *vaePath,
		Prompt:         *prompt,
		NegativePrompt: *negativePrompt,
		OutputPath:     *outputPath,
		Width:          int32(*width),
		Height:         int32(*height),
		SampleSteps:    int32(*steps),
		Seed:           *seed,
		CfgScale:       float32(*cfgScale),
		SampleMethod:   0, // Euler
		BatchCount:     int32(*batchCount),
		Threads:        int32(*threads),
		Schedule:       sd.SDScheduleDefault,
	}

	// Create context
	fmt.Println("Loading model...")
	ctx, err := sd.NewContext(params)
	if err != nil {
		log.Fatalf("Failed to create context: %v", err)
	}
	defer ctx.Free()

	// Generate images
	fmt.Printf("Generating %d image(s) with prompt: %s\n", *batchCount, *prompt)
	startTime := time.Now()

	images, err := ctx.Generate(params)
	if err != nil {
		log.Fatalf("Generation failed: %v", err)
	}

	duration := time.Since(startTime)
	fmt.Printf("Generation completed in %v\n", duration)

	// Save images
	for i, img := range images {
		var filename string
		if len(images) == 1 {
			filename = *outputPath
		} else {
			ext := filepath.Ext(*outputPath)
			base := *outputPath[:len(*outputPath)-len(ext)]
			filename = fmt.Sprintf("%s_%d%s", base, i, ext)
		}

		if err := img.Save(filename); err != nil {
			log.Printf("Failed to save image %d: %v", i, err)
			continue
		}
		fmt.Printf("Saved image %d to: %s\n", i+1, filename)
	}

	fmt.Println("Done!")
}
