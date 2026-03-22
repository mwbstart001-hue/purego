package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sdgo/sdgo/api"
)

type GenerateRequest struct {
	Prompt         string  `json:"prompt"`
	NegativePrompt string  `json:"negative_prompt"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	Steps          int     `json:"steps"`
	Seed           int64   `json:"seed"`
	CFGScale       float32 `json:"cfg_scale"`
	SampleMethod   string  `json:"sample_method"`
	Scheduler      string  `json:"scheduler"`
}

type GenerateResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Images  []string `json:"images"`
	Seed    int64    `json:"seed"`
	Time    float64  `json:"time_seconds"`
}

type StatusResponse struct {
	Status     string `json:"status"`
	Model      string `json:"model"`
	Platform   string `json:"platform"`
	Loaded     bool   `json:"loaded"`
	LastError  string `json:"last_error,omitempty"`
}

var client *api.Client

func main() {
	config := &api.Config{
		ModelPath:    os.Getenv("SD_MODEL_PATH"),
		VaePath:      os.Getenv("SD_VAE_PATH"),
		Threads:      getEnvInt("SD_THREADS", 4),
		F16Memory:    getEnvBool("SD_F16_MEMORY", true),
		Quantization: getEnvBool("SD_QUANTIZATION", false),
		LibraryPath:  os.Getenv("SD_LIBRARY_PATH"),
	}

	var err error
	client, err = api.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	if config.ModelPath != "" {
		if err := client.LoadModel(); err != nil {
			log.Printf("Warning: Failed to load model: %v", err)
		}
	}

	http.HandleFunc("/generate", handleGenerate)
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/load", handleLoad)
	http.HandleFunc("/unload", handleUnload)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Prompt == "" {
		json.NewEncoder(w).Encode(GenerateResponse{
			Success: false,
			Message: "prompt is required",
		})
		return
	}

	if !client.IsLoaded() {
		json.NewEncoder(w).Encode(GenerateResponse{
			Success: false,
			Message: "model not loaded",
		})
		return
	}

	outputDir := os.Getenv("SD_OUTPUT_DIR")
	if outputDir == "" {
		outputDir = "/app/output"
	}

	result, err := client.Generate(r.Context(), api.GenerateRequest{
		Prompt:         req.Prompt,
		NegativePrompt: req.NegativePrompt,
		Width:          req.Width,
		Height:         req.Height,
		Steps:          req.Steps,
		Seed:           req.Seed,
		CFGScale:       req.CFGScale,
		SampleMethod:   req.SampleMethod,
		Scheduler:      req.Scheduler,
		OutputDir:      outputDir,
		OutputPrefix:   fmt.Sprintf("img_%d", time.Now().Unix()),
	})

	if err != nil {
		json.NewEncoder(w).Encode(GenerateResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	images := make([]string, len(result.Images))
	for i, img := range result.Images {
		images[i] = img.Path
	}

	json.NewEncoder(w).Encode(GenerateResponse{
		Success: true,
		Message: "generation completed",
		Images:  images,
		Seed:    result.Seed,
		Time:    result.GenerationTime.Seconds(),
	})
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	status := "ready"
	if !client.IsLoaded() {
		status = "no_model"
	}

	json.NewEncoder(w).Encode(StatusResponse{
		Status:    status,
		Model:     os.Getenv("SD_MODEL_PATH"),
		Platform:  api.GetPlatformInfo(),
		Loaded:    client.IsLoaded(),
		LastError: client.GetLastError(),
	})
}

func handleLoad(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if client.IsLoaded() {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "model already loaded",
		})
		return
	}

	if err := client.LoadModel(); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "model loaded successfully",
	})
}

func handleUnload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !client.IsLoaded() {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "no model to unload",
		})
		return
	}

	if err := client.Close(); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "model unloaded successfully",
	})
}

func getEnvInt(key string, defaultValue int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}
	return defaultValue
}
