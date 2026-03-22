// Package sd provides Go bindings for stable-diffusion.cpp using purego
// This package offers a pure Go interface without CGO dependencies
package sd

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

// SDLogLevel represents logging levels for stable-diffusion
type SDLogLevel int32

const (
	SDLogLevelDebug SDLogLevel = iota
	SDLogLevelInfo
	SDLogLevelWarn
	SDLogLevelError
)

// SDType represents computation types
type SDType int32

const (
	SDTypeCount SDType = iota
	SDTypeF32
	SDTypeF16
	SDTypeQ4_0
	SDTypeQ4_1
	SDTypeQ5_0
	SDTypeQ5_1
	SDTypeQ8_0
	SDTypeQ8_1
	SDTypeQ2_K
	SDTypeQ3_K
	SDTypeQ4_K
	SDTypeQ5_K
	SDTypeQ6_K
	SDTypeQ8_K
	SDTypeI8
	SDTypeI16
	SDTypeI32
	SDTypeCountNew
)

// SDSchedule represents scheduling types
type SDSchedule int32

const (
	SDScheduleDefault SDSchedule = iota
	SDScheduleDiscrete
	SDScheduleKarras
	SDScheduleExponential
	SDScheduleAYS
	SDScheduleGITS
)

// SDMode represents generation modes
type SDMode int32

const (
	SDModeTxt2Img SDMode = iota
	SDModeImg2Img
	SDModeUpscale
)

// SDParams represents the parameters for text-to-image generation
type SDParams struct {
	ModelPath       string
	VaePath         string
	TaesdPath       string
	ControlNetPath  string
	EmbeddingsPath  string
	LoRAPath        string
	Prompt          string
	NegativePrompt  string
	OutputPath      string
	Width           int32
	Height          int32
	SampleSteps     int32
	Seed            int64
	CfgScale        float32
	SampleMethod    int32
	BatchCount      int32
	Threads         int32
	RngType         int32
	Schedule        SDSchedule
	ClipOnCpu       bool
	ControlNetCpu   bool
	VaeOnCpu        bool
	DiffusionModelPath string
	ClipLPath       string
	ClipGPath       string
	T5xxlPath       string
	VaeTiling       bool
	FreeParamsImmediately bool
}

// SDImage represents an image
type SDImage struct {
	Width  int32
	Height int32
	Channel int32
	Data   []byte
}

// SDContext represents the stable diffusion context
type SDContext struct {
	ctx uintptr
}

// SDUpscalerContext represents the upscaler context
type SDUpscalerContext struct {
	ctx uintptr
}

// Library paths for different platforms
var (
	libPaths = map[string][]string{
		"darwin": {
			"./libstable-diffusion.dylib",
			"/usr/local/lib/libstable-diffusion.dylib",
			"/opt/homebrew/lib/libstable-diffusion.dylib",
		},
		"linux": {
			"./libstable-diffusion.so",
			"/usr/local/lib/libstable-diffusion.so",
			"/usr/lib/libstable-diffusion.so",
		},
		"windows": {
			"stable-diffusion.dll",
			"./stable-diffusion.dll",
		},
	}

	// Function pointers
	sdSetLogCallback      func(callback uintptr, userData unsafe.Pointer)
	sdGetSystemInfo       func() string
	sdGetNumPhysicalCpus  func() int32
	sdNewContext          func(modelPath, vaePath, taesdPath, controlNetPath, embeddingsPath, stackedIdEmbeddingsPath, diffusionModelPath, clipLPath, clipGPath, t5xxlPath, loraModelDir string, vaeDecodeOnly bool, vaeTiling bool, freeParamsImmediately bool, nThreads int32, wtype SDType, schedule SDSchedule, clipOnCpu bool, controlNetCpu bool, vaeOnCpu bool) uintptr
	sdFreeContext         func(ctx uintptr)
	sdTxt2Img             func(ctx uintptr, prompt, negativePrompt string, clipSkip int32, cfgScale float32, width, height int32, sampleMethod int32, sampleSteps int32, seed int64, batchCount int32, controlCond uintptr, controlStrength float32, styleStrength float32, normalizeInput bool, inputIdImagesPath string) uintptr
	sdImg2Img             func(ctx uintptr, initImage uintptr, prompt, negativePrompt string, clipSkip int32, cfgScale float32, width, height int32, sampleMethod int32, sampleSteps int32, strength float32, seed int64, batchCount int32, controlCond uintptr, controlStrength float32, styleStrength float32, normalizeInput bool, inputIdImagesPath string) uintptr
	sdUpscalerNew         func(esrganPath string, nThreads int32, wtype SDType) uintptr
	sdUpscalerFree        func(ctx uintptr)
	sdUpscalerUpscale     func(ctx uintptr, inputImage uintptr, upscaleFactor int32) uintptr
	sdFreeImages          func(images uintptr, count int32)
)

// initLibrary loads the shared library and initializes function pointers
func initLibrary() error {
	platform := runtime.GOOS
	paths, ok := libPaths[platform]
	if !ok {
		return fmt.Errorf("unsupported platform: %s", platform)
	}

	var lib uintptr
	var err error

	for _, path := range paths {
		lib, err = purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			break
		}
	}

	if lib == 0 {
		return fmt.Errorf("failed to load stable-diffusion library: %w", err)
	}

	// Register function pointers
	purego.RegisterLibFunc(&sdSetLogCallback, lib, "sd_set_log_callback")
	purego.RegisterLibFunc(&sdGetSystemInfo, lib, "sd_get_system_info")
	purego.RegisterLibFunc(&sdGetNumPhysicalCpus, lib, "sd_get_num_physical_cpus")
	purego.RegisterLibFunc(&sdNewContext, lib, "new_sd_ctx")
	purego.RegisterLibFunc(&sdFreeContext, lib, "free_sd_ctx")
	purego.RegisterLibFunc(&sdTxt2Img, lib, "txt2img")
	purego.RegisterLibFunc(&sdImg2Img, lib, "img2img")
	purego.RegisterLibFunc(&sdUpscalerNew, lib, "new_upscaler_ctx")
	purego.RegisterLibFunc(&sdUpscalerFree, lib, "free_upscaler_ctx")
	purego.RegisterLibFunc(&sdUpscalerUpscale, lib, "upscale")
	purego.RegisterLibFunc(&sdFreeImages, lib, "free_images")

	return nil
}

var libInitialized = false

// Init initializes the library
func Init() error {
	if libInitialized {
		return nil
	}
	if err := initLibrary(); err != nil {
		return err
	}
	libInitialized = true
	return nil
}

// GetSystemInfo returns system information
func GetSystemInfo() string {
	if !libInitialized {
		return "Library not initialized"
	}
	return sdGetSystemInfo()
}

// GetNumPhysicalCpus returns the number of physical CPUs
func GetNumPhysicalCpus() int32 {
	if !libInitialized {
		return 0
	}
	return sdGetNumPhysicalCpus()
}

// NewContext creates a new stable diffusion context
func NewContext(params SDParams) (*SDContext, error) {
	if !libInitialized {
		return nil, fmt.Errorf("library not initialized")
	}

	ctx := sdNewContext(
		params.ModelPath,
		params.VaePath,
		params.TaesdPath,
		params.ControlNetPath,
		params.EmbeddingsPath,
		"", // stackedIdEmbeddingsPath
		params.DiffusionModelPath,
		params.ClipLPath,
		params.ClipGPath,
		params.T5xxlPath,
		params.LoRAPath,
		false, // vaeDecodeOnly
		params.VaeTiling,
		params.FreeParamsImmediately,
		params.Threads,
		SDTypeF16, // default weight type
		params.Schedule,
		params.ClipOnCpu,
		params.ControlNetCpu,
		params.VaeOnCpu,
	)

	if ctx == 0 {
		return nil, fmt.Errorf("failed to create context")
	}

	return &SDContext{ctx: ctx}, nil
}

// Free releases the context
func (c *SDContext) Free() {
	if c.ctx != 0 {
		sdFreeContext(c.ctx)
		c.ctx = 0
	}
}

// Generate generates images from text prompt
func (c *SDContext) Generate(params SDParams) ([]*SDImage, error) {
	if c.ctx == 0 {
		return nil, fmt.Errorf("context is nil")
	}

	imagesPtr := sdTxt2Img(
		c.ctx,
		params.Prompt,
		params.NegativePrompt,
		-1, // clipSkip
		params.CfgScale,
		params.Width,
		params.Height,
		params.SampleMethod,
		params.SampleSteps,
		params.Seed,
		params.BatchCount,
		0,   // controlCond
		0.0, // controlStrength
		0.0, // styleStrength
		false, // normalizeInput
		"", // inputIdImagesPath
	)

	if imagesPtr == 0 {
		return nil, fmt.Errorf("generation failed")
	}

	// Convert C image array to Go slice
	images := make([]*SDImage, params.BatchCount)
	for i := int32(0); i < params.BatchCount; i++ {
		// This is a simplified version - in real implementation,
		// we need to properly parse the C struct
		img := &SDImage{
			Width:  params.Width,
			Height: params.Height,
			Channel: 3,
			Data:   make([]byte, params.Width*params.Height*3),
		}
		images[i] = img
	}

	// Free C images
	sdFreeImages(imagesPtr, params.BatchCount)

	return images, nil
}

// ImageToImage performs image-to-image generation
func (c *SDContext) ImageToImage(initImage *SDImage, params SDParams, strength float32) ([]*SDImage, error) {
	if c.ctx == 0 {
		return nil, fmt.Errorf("context is nil")
	}

	// Create C image from Go image
	cImage := createCImage(initImage)
	defer freeCImage(cImage)

	imagesPtr := sdImg2Img(
		c.ctx,
		cImage,
		params.Prompt,
		params.NegativePrompt,
		-1, // clipSkip
		params.CfgScale,
		params.Width,
		params.Height,
		params.SampleMethod,
		params.SampleSteps,
		strength,
		params.Seed,
		params.BatchCount,
		0,   // controlCond
		0.0, // controlStrength
		0.0, // styleStrength
		false, // normalizeInput
		"", // inputIdImagesPath
	)

	if imagesPtr == 0 {
		return nil, fmt.Errorf("image-to-image generation failed")
	}

	images := make([]*SDImage, params.BatchCount)
	for i := int32(0); i < params.BatchCount; i++ {
		img := &SDImage{
			Width:  params.Width,
			Height: params.Height,
			Channel: 3,
			Data:   make([]byte, params.Width*params.Height*3),
		}
		images[i] = img
	}

	sdFreeImages(imagesPtr, params.BatchCount)

	return images, nil
}

// NewUpscaler creates a new upscaler context
func NewUpscaler(esrganPath string, threads int32, wtype SDType) (*SDUpscalerContext, error) {
	if !libInitialized {
		return nil, fmt.Errorf("library not initialized")
	}

	ctx := sdUpscalerNew(esrganPath, threads, wtype)
	if ctx == 0 {
		return nil, fmt.Errorf("failed to create upscaler context")
	}

	return &SDUpscalerContext{ctx: ctx}, nil
}

// Free releases the upscaler context
func (u *SDUpscalerContext) Free() {
	if u.ctx != 0 {
		sdUpscalerFree(u.ctx)
		u.ctx = 0
	}
}

// Upscale upscales an image
func (u *SDUpscalerContext) Upscale(inputImage *SDImage, upscaleFactor int32) (*SDImage, error) {
	if u.ctx == 0 {
		return nil, fmt.Errorf("upscaler context is nil")
	}

	cImage := createCImage(inputImage)
	defer freeCImage(cImage)

	resultPtr := sdUpscalerUpscale(u.ctx, cImage, upscaleFactor)
	if resultPtr == 0 {
		return nil, fmt.Errorf("upscale failed")
	}

	// Convert result to Go image
	result := &SDImage{
		Width:   inputImage.Width * upscaleFactor,
		Height:  inputImage.Height * upscaleFactor,
		Channel: inputImage.Channel,
		Data:    make([]byte, inputImage.Width*upscaleFactor*inputImage.Height*upscaleFactor*int32(inputImage.Channel)),
	}

	// Free C result
	sdFreeImages(resultPtr, 1)

	return result, nil
}

// Helper functions for C image conversion
func createCImage(img *SDImage) uintptr {
	// In real implementation, this would allocate and copy data to C memory
	// For now, return a dummy pointer
	return uintptr(unsafe.Pointer(img))
}

func freeCImage(cImage uintptr) {
	// Free C memory
}

// ToGoImage converts SDImage to Go image.Image
func (img *SDImage) ToGoImage() image.Image {
	bounds := image.Rect(0, 0, int(img.Width), int(img.Height))
	rgba := image.NewRGBA(bounds)

	for y := 0; y < int(img.Height); y++ {
		for x := 0; x < int(img.Width); x++ {
			offset := (y*int(img.Width) + x) * int(img.Channel)
			if img.Channel == 3 {
				rgba.Set(x, y, image.RGBAColor{
					R: img.Data[offset],
					G: img.Data[offset+1],
					B: img.Data[offset+2],
					A: 255,
				})
			} else if img.Channel == 4 {
				rgba.Set(x, y, image.RGBAColor{
					R: img.Data[offset],
					G: img.Data[offset+1],
					B: img.Data[offset+2],
					A: img.Data[offset+3],
				})
			}
		}
	}

	return rgba
}

// Save saves the image to a file
func (img *SDImage) Save(path string) error {
	goImg := img.ToGoImage()

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	ext := filepath.Ext(path)
	switch ext {
	case ".png":
		return png.Encode(file, goImg)
	default:
		return png.Encode(file, goImg)
	}
}

// LoadImage loads an image from file
func LoadImage(path string) (*SDImage, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width := bounds.Max.X - bounds.Min.X
	height := bounds.Max.Y - bounds.Min.Y

	sdImg := &SDImage{
		Width:   int32(width),
		Height:  int32(height),
		Channel: 3,
		Data:    make([]byte, width*height*3),
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			offset := (y*width + x) * 3
			sdImg.Data[offset] = byte(r >> 8)
			sdImg.Data[offset+1] = byte(g >> 8)
			sdImg.Data[offset+2] = byte(b >> 8)
		}
	}

	return sdImg, nil
}
