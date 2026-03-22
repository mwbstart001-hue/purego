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
		esrganPath   = flag.String("model", "", "Path to the ESRGAN model file (required)")
		inputPath    = flag.String("input", "", "Input image path (required)")
		outputPath   = flag.String("output", "output.png", "Output image path")
		upscaleFactor = flag.Int("factor", 4, "Upscale factor (2, 3, or 4)")
		threads      = flag.Int("threads", 4, "Number of threads")
	)
	flag.Parse()

	if *esrganPath == "" || *inputPath == "" {
		fmt.Println("Error: ESRGAN model path and input image are required")
		flag.Usage()
		os.Exit(1)
	}

	// Validate upscale factor
	if *upscaleFactor != 2 && *upscaleFactor != 3 && *upscaleFactor != 4 {
		fmt.Println("Error: Upscale factor must be 2, 3, or 4")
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

	// Create upscaler context
	fmt.Println("Loading ESRGAN model...")
	upscaler, err := sd.NewUpscaler(*esrganPath, int32(*threads), sd.SDTypeF16)
	if err != nil {
		log.Fatalf("Failed to create upscaler context: %v", err)
	}
	defer upscaler.Free()

	// Upscale image
	fmt.Printf("Upscaling image by factor of %d...\n", *upscaleFactor)
	startTime := time.Now()

	result, err := upscaler.Upscale(inputImage, int32(*upscaleFactor))
	if err != nil {
		log.Fatalf("Upscale failed: %v", err)
	}

	duration := time.Since(startTime)
	fmt.Printf("Upscale completed in %v\n", duration)
	fmt.Printf("Output image size: %dx%d\n", result.Width, result.Height)

	// Save image
	if err := result.Save(*outputPath); err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}
	fmt.Printf("Saved upscaled image to: %s\n", *outputPath)

	fmt.Println("Done!")
}
