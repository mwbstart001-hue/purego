//go:build !cgo

package binding

import (
	"errors"
	"reflect"
	"unsafe"

	"github.com/ebitengine/purego"
)

// SDContext stable-diffusion上下文
type SDContext struct {
	handle uintptr
	binding *SDBinding
}

// SDBinding purego绑定结构体
type SDBinding struct {
	lib uintptr

	// 函数指针
	newSdContext        func(params *SDParams) uintptr
	freeSdContext       func(ctx uintptr)
	loadFromFile        func(ctx uintptr, path *byte, vaePath *byte, taesdPath *byte, loraModelDir *byte, schedule int, rngType int) int
	generate            func(ctx uintptr, prompt *byte, negativePrompt *byte, cfgScale float32, sampleSteps int, seed int, batchCount int, height int, width int, controlCond *byte, controlStrength float32) uintptr
	generateImage       func(ctx uintptr, initImages *byte, imageCount int, prompt *byte, negativePrompt *byte, cfgScale float32, sampleSteps int, seed int, batchCount int, height int, width int, strength float32) uintptr
	resultGetImageCount func(result uintptr) int
	resultGetImageData  func(result uintptr, index int) *byte
	resultFree          func(result uintptr)
}

// SDParams 初始化参数
type SDParams struct {
	NumThreads            int
	Verbose               bool
	VaeDecodeOnly         bool
	VaeTiling             bool
	FreeParamsImmediately bool
}

var (
	ErrLibraryNotLoaded = errors.New("stable-diffusion library not loaded")
	ErrLoadLibrary      = errors.New("failed to load stable-diffusion library")
	ErrLoadFunction     = errors.New("failed to load function from library")
)

// NewSDBinding 创建新的purego绑定实例
func NewSDBinding(libPath string) (*SDBinding, error) {
	b := &SDBinding{}

	lib, err := purego.Dlopen(libPath, purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, ErrLoadLibrary
	}
	b.lib = lib

	// 加载函数指针
	if err := b.loadFunctions(); err != nil {
		purego.Dlclose(b.lib)
		return nil, err
	}

	return b, nil
}

func (b *SDBinding) loadFunctions() error {
	funcs := []struct {
		name string
		ptr  interface{}
	}{
		{"new_sd_context", &b.newSdContext},
		{"free_sd_context", &b.freeSdContext},
		{"load_from_file", &b.loadFromFile},
		{"generate", &b.generate},
		{"generate_image", &b.generateImage},
		{"result_get_image_count", &b.resultGetImageCount},
		{"result_get_image_data", &b.resultGetImageData},
		{"result_free", &b.resultFree},
	}

	for _, f := range funcs {
		purego.RegisterLibFunc(f.ptr, b.lib, f.name)
		
		// 通过反射检查函数指针是否成功加载
		v := reflect.ValueOf(f.ptr).Elem()
		if v.IsNil() {
			return ErrLoadFunction
		}
	}

	return nil
}

// NewContext 创建新的SD上下文
func (b *SDBinding) NewContext(params SDParams) (SDContextInterface, error) {
	if b.lib == 0 {
		return nil, ErrLibraryNotLoaded
	}

	handle := b.newSdContext(&params)
	if handle == 0 {
		return nil, errors.New("failed to create SD context")
	}

	return &SDContext{handle: handle, binding: b}, nil
}

// Close 释放资源
func (b *SDBinding) Close() {
	if b.lib != 0 {
		purego.Dlclose(b.lib)
		b.lib = 0
	}
}

// LoadModelFromFile 从文件加载模型
func (ctx *SDContext) LoadModelFromFile(modelPath, vaePath, taesdPath, loraModelDir string, schedule, rngType int) error {
	if ctx.handle == 0 {
		return ErrLibraryNotLoaded
	}

	modelPathPtr := cString(modelPath)
	defer freeCString(modelPathPtr)
	vaePathPtr := cString(vaePath)
	defer freeCString(vaePathPtr)
	taesdPathPtr := cString(taesdPath)
	defer freeCString(taesdPathPtr)
	loraModelDirPtr := cString(loraModelDir)
	defer freeCString(loraModelDirPtr)

	result := ctx.binding.loadFromFile(ctx.handle, modelPathPtr, vaePathPtr, taesdPathPtr, loraModelDirPtr, schedule, rngType)
	if result != 0 {
		return errors.New("failed to load model")
	}

	return nil
}

// Generate 生成图像
func (ctx *SDContext) Generate(prompt, negativePrompt string, cfgScale float32, sampleSteps, seed, batchCount, height, width int, controlCond string, controlStrength float32) ([]byte, error) {
	if ctx.handle == 0 {
		return nil, ErrLibraryNotLoaded
	}

	promptPtr := cString(prompt)
	defer freeCString(promptPtr)
	negativePromptPtr := cString(negativePrompt)
	defer freeCString(negativePromptPtr)
	controlCondPtr := cString(controlCond)
	defer freeCString(controlCondPtr)

	result := ctx.binding.generate(ctx.handle, promptPtr, negativePromptPtr, cfgScale, sampleSteps, seed, batchCount, height, width, controlCondPtr, controlStrength)
	if result == 0 {
		return nil, errors.New("generation failed")
	}
	defer ctx.binding.resultFree(result)

	count := ctx.binding.resultGetImageCount(result)
	if count == 0 {
		return nil, errors.New("no images generated")
	}

	imgData := ctx.binding.resultGetImageData(result, 0)
	if imgData == nil {
		return nil, errors.New("failed to get image data")
	}

	// 假设RGBA格式，每个图像4个通道
	imgSize := height * width * 4
	return unsafe.Slice(imgData, imgSize), nil
}

// Free 释放上下文
func (ctx *SDContext) Free() {
	if ctx.handle != 0 {
		ctx.binding.freeSdContext(ctx.handle)
		ctx.handle = 0
	}
}

// 辅助函数
func cString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func freeCString(p *byte) {
	// 由Go GC自动回收
}
