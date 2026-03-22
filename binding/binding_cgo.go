//go:build cgo

package binding

/*
#cgo LDFLAGS: -ldl
#include <stdlib.h>
#include <dlfcn.h>

typedef void* sd_ctx_t;

typedef struct {
    int n_threads;
    int verbose;
    int vae_decode_only;
    int vae_tiling;
    int free_params_immediately;
} sd_ctx_params;

extern sd_ctx_t new_sd_context(sd_ctx_params* params);
extern void free_sd_context(sd_ctx_t ctx);
extern int load_from_file(sd_ctx_t ctx, const char* path, const char* vae_path, const char* taesd_path, const char* lora_model_dir, int schedule, int rng_type);
extern void* generate(sd_ctx_t ctx, const char* prompt, const char* negative_prompt, float cfg_scale, int sample_steps, int seed, int batch_count, int height, int width, const char* control_cond, float control_strength);
extern void* generate_image(sd_ctx_t ctx, const unsigned char* init_images, int image_count, const char* prompt, const char* negative_prompt, float cfg_scale, int sample_steps, int seed, int batch_count, int height, int width, float strength);
extern int result_get_image_count(void* result);
extern unsigned char* result_get_image_data(void* result, int index);
extern void result_free(void* result);
*/
import "C"
import (
	"errors"
	"unsafe"
)

// SDContext stable-diffusion上下文
type SDContext struct {
	handle unsafe.Pointer
	binding *SDBinding
}

// SDBinding CGO绑定结构体
type SDBinding struct {
	libHandle unsafe.Pointer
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

// NewSDBinding 创建新的CGO绑定实例
func NewSDBinding(libPath string) (*SDBinding, error) {
	b := &SDBinding{}

	libPathC := C.CString(libPath)
	defer C.free(unsafe.Pointer(libPathC))

	b.libHandle = C.dlopen(libPathC, C.RTLD_LAZY|C.RTLD_LOCAL)
	if b.libHandle == nil {
		return nil, ErrLoadLibrary
	}

	return b, nil
}

// NewContext 创建新的SD上下文
func (b *SDBinding) NewContext(params SDParams) (SDContextInterface, error) {
	cParams := &C.sd_ctx_params{
		n_threads:               C.int(params.NumThreads),
		verbose:                 C.int(boolToInt(params.Verbose)),
		vae_decode_only:         C.int(boolToInt(params.VaeDecodeOnly)),
		vae_tiling:              C.int(boolToInt(params.VaeTiling)),
		free_params_immediately: C.int(boolToInt(params.FreeParamsImmediately)),
	}

	handle := C.new_sd_context(cParams)
	if handle == nil {
		return nil, errors.New("failed to create SD context")
	}

	return &SDContext{handle: unsafe.Pointer(handle), binding: b}, nil
}

// Close 释放资源
func (b *SDBinding) Close() {
	if b.libHandle != nil {
		C.dlclose(b.libHandle)
		b.libHandle = nil
	}
}

// LoadModelFromFile 从文件加载模型
func (ctx *SDContext) LoadModelFromFile(modelPath, vaePath, taesdPath, loraModelDir string, schedule, rngType int) error {
	modelPathC := C.CString(modelPath)
	defer C.free(unsafe.Pointer(modelPathC))

	vaePathC := C.CString(vaePath)
	defer C.free(unsafe.Pointer(vaePathC))

	taesdPathC := C.CString(taesdPath)
	defer C.free(unsafe.Pointer(taesdPathC))

	loraModelDirC := C.CString(loraModelDir)
	defer C.free(unsafe.Pointer(loraModelDirC))

	result := C.load_from_file(
		C.sd_ctx_t(ctx.handle),
		modelPathC,
		vaePathC,
		taesdPathC,
		loraModelDirC,
		C.int(schedule),
		C.int(rngType),
	)
	if result != 0 {
		return errors.New("failed to load model")
	}

	return nil
}

// Generate 生成图像
func (ctx *SDContext) Generate(prompt, negativePrompt string, cfgScale float32, sampleSteps, seed, batchCount, height, width int, controlCond string, controlStrength float32) ([]byte, error) {
	promptC := C.CString(prompt)
	defer C.free(unsafe.Pointer(promptC))

	negativePromptC := C.CString(negativePrompt)
	defer C.free(unsafe.Pointer(negativePromptC))

	controlCondC := C.CString(controlCond)
	defer C.free(unsafe.Pointer(controlCondC))

	result := C.generate(
		C.sd_ctx_t(ctx.handle),
		promptC,
		negativePromptC,
		C.float(cfgScale),
		C.int(sampleSteps),
		C.int(seed),
		C.int(batchCount),
		C.int(height),
		C.int(width),
		controlCondC,
		C.float(controlStrength),
	)
	if result == nil {
		return nil, errors.New("generation failed")
	}
	defer C.result_free(result)

	count := int(C.result_get_image_count(result))
	if count == 0 {
		return nil, errors.New("no images generated")
	}

	imgData := C.result_get_image_data(result, 0)
	if imgData == nil {
		return nil, errors.New("failed to get image data")
	}

	// 假设RGBA格式，每个图像4个通道
	imgSize := height * width * 4
	return C.GoBytes(unsafe.Pointer(imgData), C.int(imgSize)), nil
}

// Free 释放上下文
func (ctx *SDContext) Free() {
	if ctx.handle != nil {
		C.free_sd_context(C.sd_ctx_t(ctx.handle))
		ctx.handle = nil
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
