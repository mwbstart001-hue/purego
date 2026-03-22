package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sdgo/sdgo/api"
)

func main() {
	config := &api.Config{
		ModelPath:    os.Getenv("SD_MODEL_PATH"),
		VaePath:      os.Getenv("SD_VAE_PATH"),
		Threads:      4,
		F16Memory:    true,
		Quantization: false,
	}

	if config.ModelPath == "" {
		log.Fatal("SD_MODEL_PATH environment variable is required")
	}

	fmt.Println("Creating client...")
	client, err := api.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	fmt.Println("Loading model...")
	if err := client.LoadModel(); err != nil {
		log.Fatalf("Failed to load model: %v", err)
	}
	fmt.Println("Model loaded successfully!")

	fmt.Println("\nPlatform Information:")
	fmt.Println(api.GetPlatformInfo())

	fmt.Println("\nGenerating image...")
	start := time.Now()

	result, err := client.Generate(context.Background(), api.GenerateRequest{
		Prompt:         "a beautiful sunset over mountains, highly detailed, 4k",
		NegativePrompt: "blurry, low quality, distorted",
		Width:          512,
		Height:         512,
		Steps:          20,
		Seed:           42,
		CFGScale:       7.0,
		SampleMethod:   "euler_a",
		Scheduler:      "karras",
		OutputDir:      "./output",
		OutputPrefix:   "example",
	})

	if err != nil {
		log.Fatalf("Generation failed: %v", err)
	}

	fmt.Printf("\nGeneration completed in %v\n", result.GenerationTime)
	fmt.Printf("Seed: %d\n", result.Seed)
	fmt.Printf("Steps: %d\n", result.Steps)
	fmt.Printf("Size: %dx%d\n", result.Width, result.Height)

	for i, img := range result.Images {
		fmt.Printf("Image %d saved to: %s\n", i, img.Path)
	}

	fmt.Println("\nBatch generation example...")
	batchResult, err := client.BatchGenerate(context.Background(), api.BatchGenerateRequest{
		Prompts: []string{
			"a cat sitting on a chair",
			"a dog running in a park",
			"a bird flying in the sky",
		},
		NegativePrompt: "blurry, low quality",
		Width:          512,
		Height:         512,
		Steps:          15,
		Seed:           100,
		CFGScale:       7.0,
		SampleMethod:   "euler_a",
		OutputDir:      "./output",
		OutputPrefix:   "batch",
	})

	if err != nil {
		log.Printf("Batch generation failed: %v", err)
	} else {
		fmt.Printf("Batch generation completed in %v\n", batchResult.TotalTime)
		fmt.Printf("Generated %d images\n", len(batchResult.Results))
	}
}
