package sdgo

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	ErrLibraryNotLoaded = errors.New("stable-diffusion library not loaded")
	ErrInvalidParam     = errors.New("invalid parameter")
	ErrModelNotLoaded   = errors.New("model not loaded")
	ErrGenerationFailed = errors.New("image generation failed")
)

type SDContext struct {
	handle uintptr
	mu     sync.Mutex
	loaded bool
}

type GenerateParams struct {
	Prompt         string
	NegativePrompt string
	Width          int
	Height         int
	Steps          int
	Seed           int64
	CFGScale       float32
	SampleMethod   string
	Scheduler      string
}

type SDLibrary struct {
	libHandle uintptr
	mu        sync.RWMutex

	sd_new_context                    uintptr
	sd_free_context                   uintptr
	sd_load_model                     uintptr
	sd_free_model                     uintptr
	sd_generate_image                 uintptr
	sd_get_last_error                 uintptr
	sd_set_log_callback               uintptr
	sd_set_progress_callback          uintptr
	sd_get_model_info                 uintptr
	sd_set_scheduler                  uintptr
	sd_get_available_schedulers       uintptr
	sd_set_sample_method              uintptr
	sd_get_available_sample_methods   uintptr
	sd_convert_model                  uintptr
	sd_get_version                    uintptr
	sd_set_number_threads             uintptr
	sd_get_number_threads             uintptr
	sd_set_rng_seed                   uintptr
	sd_enable_vae_tiling              uintptr
	sd_enable_vae_slicing             uintptr
	sd_set_typed_context              uintptr
	sd_get_typed_context              uintptr
	sd_free_image                     uintptr
	sd_save_image                     uintptr
	sd_load_image                     uintptr
	sd_resize_image                   uintptr
	sd_normalize_image                uintptr
	sd_get_image_width                uintptr
	sd_get_image_height               uintptr
	sd_get_image_channels             uintptr
	sd_get_image_data                 uintptr
	sd_set_image_data                 uintptr
	sd_new_image                      uintptr
	sd_new_image_from_file            uintptr
	sd_new_image_from_buffer          uintptr
	sd_save_image_to_file             uintptr
	sd_save_image_to_buffer           uintptr
	sd_get_image_size                 uintptr
	sd_copy_image                     uintptr
	sd_is_image_empty                 uintptr
	sd_set_control_net                uintptr
	sd_free_control_net               uintptr
	sd_set_control_net_image          uintptr
	sd_get_control_net_image          uintptr
	sd_set_control_net_strength       uintptr
	sd_get_control_net_strength       uintptr
	sd_set_control_net_model          uintptr
	sd_get_control_net_model          uintptr
	sd_set_control_net_preprocessor   uintptr
	sd_get_control_net_preprocessor   uintptr
	sd_set_control_net_guess_mode     uintptr
	sd_get_control_net_guess_mode     uintptr
	sd_set_control_net_guidance_start uintptr
	sd_get_control_net_guidance_start uintptr
	sd_set_control_net_guidance_end   uintptr
	sd_get_control_net_guidance_end   uintptr
	sd_set_inpaint                    uintptr
	sd_set_inpaint_image              uintptr
	sd_set_inpaint_mask               uintptr
	sd_set_inpaint_blend_original     uintptr
	sd_set_inpaint_fill               uintptr
	sd_set_inpaint_strength           uintptr
	sd_set_inpaint_soft_inpaint       uintptr
	sd_set_inpaint_mask_blur          uintptr
	sd_set_inpaint_mask_dilate        uintptr
	sd_set_inpaint_mask_erode         uintptr
	sd_set_inpaint_mask_invert        uintptr
	sd_set_inpaint_mask_threshold     uintptr
	sd_set_inpaint_mask_type          uintptr
	sd_set_inpaint_mask_source        uintptr
	sd_set_inpaint_mask_source_image  uintptr
	sd_set_inpaint_mask_source_buffer uintptr
	sd_set_inpaint_mask_source_file   uintptr
	sd_set_inpaint_mask_source_url    uintptr
	sd_set_inpaint_mask_source_base64 uintptr
	sd_set_inpaint_mask_source_data   uintptr
	sd_set_inpaint_mask_source_empty  uintptr
	sd_set_inpaint_mask_source_random uintptr
	sd_set_inpaint_mask_source_text   uintptr
	sd_set_inpaint_mask_source_json   uintptr
	sd_set_inpaint_mask_source_yaml   uintptr
	sd_set_inpaint_mask_source_xml    uintptr
	sd_set_inpaint_mask_source_csv    uintptr
	sd_set_inpaint_mask_source_toml   uintptr
	sd_set_inpaint_mask_source_ini    uintptr
	sd_set_inpaint_mask_source_cfg    uintptr
	sd_set_inpaint_mask_source_conf   uintptr
	sd_set_inpaint_mask_source_dotenv uintptr
	sd_set_inpaint_mask_source_env    uintptr
	sd_set_inpaint_mask_source_args   uintptr
	sd_set_inpaint_mask_source_stdin  uintptr
	sd_set_inpaint_mask_source_stdout uintptr
	sd_set_inpaint_mask_source_stderr uintptr
	sd_set_inpaint_mask_source_null   uintptr
	sd_set_inpaint_mask_source_zero   uintptr
	sd_set_inpaint_mask_source_one    uintptr
	sd_set_inpaint_mask_source_two    uintptr
	sd_set_inpaint_mask_source_three  uintptr
	sd_set_inpaint_mask_source_four   uintptr
	sd_set_inpaint_mask_source_five   uintptr
	sd_set_inpaint_mask_source_six    uintptr
	sd_set_inpaint_mask_source_seven  uintptr
	sd_set_inpaint_mask_source_eight  uintptr
	sd_set_inpaint_mask_source_nine   uintptr
	sd_set_inpaint_mask_source_ten    uintptr
}

type LibraryOption func(*SDLibrary) error

func WithLibraryPath(path string) LibraryOption {
	return func(l *SDLibrary) error {
		return l.loadFromPath(path)
	}
}

func NewSDLibrary(opts ...LibraryOption) (*SDLibrary, error) {
	lib := &SDLibrary{}

	for _, opt := range opts {
		if err := opt(lib); err != nil {
			return nil, err
		}
	}

	if lib.libHandle == 0 {
		if err := lib.loadDefaultLibrary(); err != nil {
			return nil, err
		}
	}

	if err := lib.resolveSymbols(); err != nil {
		return nil, err
	}

	return lib, nil
}

func (l *SDLibrary) loadDefaultLibrary() error {
	var libName string
	switch runtime.GOOS {
	case "darwin":
		libName = "libstable-diffusion.dylib"
	case "linux":
		libName = "libstable-diffusion.so"
	case "windows":
		libName = "stable-diffusion.dll"
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return l.loadFromPath(libName)
}

func (l *SDLibrary) loadFromPath(path string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.libHandle != 0 {
		return nil
	}

	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("failed to load library from %s: %w", path, err)
	}

	l.libHandle = handle
	return nil
}

func (l *SDLibrary) resolveSymbols() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.libHandle == 0 {
		return ErrLibraryNotLoaded
	}

	symbols := map[string]*uintptr{
		"sd_new_context":                    &l.sd_new_context,
		"sd_free_context":                   &l.sd_free_context,
		"sd_load_model":                     &l.sd_load_model,
		"sd_free_model":                     &l.sd_free_model,
		"sd_generate_image":                 &l.sd_generate_image,
		"sd_get_last_error":                 &l.sd_get_last_error,
		"sd_set_log_callback":               &l.sd_set_log_callback,
		"sd_set_progress_callback":          &l.sd_set_progress_callback,
		"sd_get_model_info":                 &l.sd_get_model_info,
		"sd_set_scheduler":                  &l.sd_set_scheduler,
		"sd_get_available_schedulers":       &l.sd_get_available_schedulers,
		"sd_set_sample_method":              &l.sd_set_sample_method,
		"sd_get_available_sample_methods":   &l.sd_get_available_sample_methods,
		"sd_convert_model":                  &l.sd_convert_model,
		"sd_get_version":                    &l.sd_get_version,
		"sd_set_number_threads":             &l.sd_set_number_threads,
		"sd_get_number_threads":             &l.sd_get_number_threads,
		"sd_set_rng_seed":                   &l.sd_set_rng_seed,
		"sd_enable_vae_tiling":              &l.sd_enable_vae_tiling,
		"sd_enable_vae_slicing":             &l.sd_enable_vae_slicing,
		"sd_free_image":                     &l.sd_free_image,
		"sd_save_image":                     &l.sd_save_image,
		"sd_load_image":                     &l.sd_load_image,
		"sd_resize_image":                   &l.sd_resize_image,
		"sd_new_image":                      &l.sd_new_image,
		"sd_new_image_from_file":            &l.sd_new_image_from_file,
		"sd_save_image_to_file":             &l.sd_save_image_to_file,
		"sd_set_control_net":                &l.sd_set_control_net,
		"sd_free_control_net":               &l.sd_free_control_net,
		"sd_set_inpaint":                    &l.sd_set_inpaint,
	}

	for name, ptr := range symbols {
		if err := purego.Dlsym(l.libHandle, name, ptr); err != nil {
			return fmt.Errorf("failed to resolve symbol %s: %w", name, err)
		}
	}

	return nil
}

func (l *SDLibrary) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.libHandle != 0 {
		purego.Dlclose(l.libHandle)
		l.libHandle = 0
	}
	return nil
}

func (l *SDLibrary) NewContext() *SDContext {
	return &SDContext{}
}

func (l *SDLibrary) GetLastError() string {
	if l.sd_get_last_error == 0 {
		return ""
	}

	var fn func() uintptr
	purego.RegisterFunc(&fn, l.sd_get_last_error)

	ptr := fn()
	if ptr == 0 {
		return ""
	}

	return GoString(ptr)
}

func GoString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}

	var length int
	for {
		b := *(*byte)(unsafe.Pointer(ptr + uintptr(length)))
		if b == 0 {
			break
		}
		length++
	}

	if length == 0 {
		return ""
	}

	bytes := make([]byte, length)
	for i := 0; i < length; i++ {
		bytes[i] = *(*byte)(unsafe.Pointer(ptr + uintptr(i)))
	}

	return string(bytes)
}
