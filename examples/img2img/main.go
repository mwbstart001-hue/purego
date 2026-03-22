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
		inputPath      = flag.String("input", "", "Input image path (required)")
		vaePath        = flag.String("vae", "", "Path to the VAE file (optional)")
		prompt         = flag.String("prompt", "", "Text prompt for generation (required)")
		negativePrompt = flag.String("negative", "", "Negative prompt")
		outputPath     = flag.String("output", "output.png", "Output image path")
		strength       = flag.Float64("strength", 0.75, "Denoising strength (0.0-1.0)")
		steps          = flag.Int("steps", 20, "Number of sampling steps")
		seed           = flag.Int64("seed", -1, "Random seed (-1 for random)")
		cfgScale       = flag.Float64("cfg", 7.0, "CFG scale")
		threads        = flag.Int("threads", 4, "Number of threads")
	)
	flag.Parse()

	if *modelPath == "" || *inputPath == "" || *prompt == "" {
		fmt.Println("Error: Model path, input image, and prompt are required")
		flag.Usage()
		os.Exit(1)
	}

	// Validate strength
	if *strength < 0 || *strength > 1 {
		fmt.Println("Error: Strength must be between 0.0 and 1.0")
		os.Exit(1)
	}

	// Initialize the library
	fmt.Println("Initializing stable-diffusion library...")
	if err := sd.Init(); err != nil {
		log.Fatalf("Failed to initialize library: %v", err)
	}

	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(*outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Load input image
	fmt.Printf("Loading input image: %s\n", *inputPath)
	inputImage, err := sd.LoadImage(*inputPath)
	if err != nil {
		log.Fatalf("Failed to load input image: %v", err)
	}
	fmt.Printf("Input image size: %dx%d\n", inputImage.Width, inputImage.Height)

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
		Width:          inputImage.Width,
		Height:         inputImage.Height,
		SampleSteps:    int32(*steps),
		Seed:           *seed,
		CfgScale:       float32(*cfgScale),
		SampleMethod:   0,
		BatchCount:     1,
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

	// Generate image
	fmt.Printf("Generating image with prompt: %s\n", *prompt)
	fmt.Printf("Denoising strength: %.2f\n", *strength)
	startTime := time.Now()

	images, err := ctx.ImageToImage(inputImage, params, float32(*strength))
	if err != nil {
		log.Fatalf("Image-to-image generation failed: %v", err)
	}

	duration := time.Since(startTime)
	fmt.Printf("Generation completed in %v\n", duration)

	// Save image
	if len(images) > 0 {
		if err := images[0].Save(*outputPath); err != nil {
			log.Fatalf("Failed to save image: %v", err)
		}
		fmt.Printf("Saved image to: %s\n", *outputPath)
	}

	fmt.Println("Done!")
}
