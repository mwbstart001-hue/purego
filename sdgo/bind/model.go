package sdgo

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

type ModelType int

const (
	ModelTypeSDXL ModelType = iota
	ModelTypeSD15
	ModelTypeSD21
	ModelTypeSD14
	ModelTypeSVD
	ModelTypeCustom
)

type Schedule int

const (
	ScheduleDefault Schedule = iota
	ScheduleDiscrete
	ScheduleKarras
	ScheduleExponential
	ScheduleAYNS
	ScheduleSimple
	ScheduleDDIM
)

type SampleMethod int

const (
	SampleEuler SampleMethod = iota
	SampleEulerA
	SampleHeun
	SampleDPM2
	SampleDPM2A
	SampleDPMPP2MSDE
	SampleDPMPP2MSDEA
	SampleDPMPP2M
	SampleDPMPP2MA
	SampleDPMPPSDE
	SampleDPMPPSDEA
	SampleLCM
)

type Model struct {
	handle  uintptr
	lib     *SDLibrary
	context *SDContext
}

type ModelParams struct {
	ModelPath      string
	VaePath        string
	TaesdPath      string
	ControlNetPath string
	LoraModelDir   string
	EmbedDir       string
	Type           ModelType
	Threads        int
	F16Memory      bool
	Quantization   bool
}

func (l *SDLibrary) LoadModel(params ModelParams) (*Model, error) {
	if l.libHandle == 0 {
		return nil, ErrLibraryNotLoaded
	}

	if params.ModelPath == "" {
		return nil, fmt.Errorf("%w: model path is required", ErrInvalidParam)
	}

	if params.Threads <= 0 {
		params.Threads = 4
	}

	var newContextFunc func(int) uintptr
	purego.RegisterFunc(&newContextFunc, l.sd_new_context)

	ctx := newContextFunc(params.Threads)
	if ctx == 0 {
		return nil, fmt.Errorf("failed to create context: %s", l.GetLastError())
	}

	model := &Model{
		lib:     l,
		context: &SDContext{handle: ctx},
	}

	var loadModelFunc func(uintptr, *CChar, *CChar, *CChar, *CChar, *CChar, *CChar, int, int, int, int) uintptr
	purego.RegisterFunc(&loadModelFunc, l.sd_load_model)

	modelPath := NewCChar(params.ModelPath)
	defer modelPath.Free()

	var vaePath, taesdPath, controlNetPath, loraDir, embedDir *CChar

	if params.VaePath != "" {
		vaePath = NewCChar(params.VaePath)
		defer vaePath.Free()
	}
	if params.TaesdPath != "" {
		taesdPath = NewCChar(params.TaesdPath)
		defer taesdPath.Free()
	}
	if params.ControlNetPath != "" {
		controlNetPath = NewCChar(params.ControlNetPath)
		defer controlNetPath.Free()
	}
	if params.LoraModelDir != "" {
		loraDir = NewCChar(params.LoraModelDir)
		defer loraDir.Free()
	}
	if params.EmbedDir != "" {
		embedDir = NewCChar(params.EmbedDir)
		defer embedDir.Free()
	}

	f16Memory := 0
	if params.F16Memory {
		f16Memory = 1
	}

	quantization := 0
	if params.Quantization {
		quantization = 1
	}

	handle := loadModelFunc(
		ctx,
		modelPath,
		vaePath,
		taesdPath,
		controlNetPath,
		loraDir,
		embedDir,
		int(params.Type),
		params.Threads,
		f16Memory,
		quantization,
	)

	if handle == 0 {
		return nil, fmt.Errorf("failed to load model: %s", l.GetLastError())
	}

	model.handle = handle
	return model, nil
}

func (m *Model) Free() error {
	if m.handle == 0 || m.lib.libHandle == 0 {
		return nil
	}

	var freeModelFunc func(uintptr)
	purego.RegisterFunc(&freeModelFunc, m.lib.sd_free_model)

	freeModelFunc(m.handle)
	m.handle = 0

	if m.context.handle != 0 {
		var freeContextFunc func(uintptr)
		purego.RegisterFunc(&freeContextFunc, m.lib.sd_free_context)
		freeContextFunc(m.context.handle)
		m.context.handle = 0
	}

	return nil
}

type Image struct {
	handle  uintptr
	lib     *SDLibrary
	Width   int
	Height  int
	Channels int
}

func (img *Image) Free() {
	if img.handle == 0 || img.lib.libHandle == 0 {
		return
	}

	var freeImageFunc func(uintptr)
	purego.RegisterFunc(&freeImageFunc, img.lib.sd_free_image)
	freeImageFunc(img.handle)
	img.handle = 0
}

func (img *Image) Data() []byte {
	if img.handle == 0 {
		return nil
	}

	var getImageDataFunc func(uintptr) uintptr
	purego.RegisterFunc(&getImageDataFunc, img.lib.sd_get_image_data)

	ptr := getImageDataFunc(img.handle)
	if ptr == 0 {
		return nil
	}

	size := img.Width * img.Height * img.Channels
	data := make([]byte, size)

	for i := 0; i < size; i++ {
		data[i] = *(*byte)(unsafe.Pointer(ptr + uintptr(i)))
	}

	return data
}

func (img *Image) SaveToFile(path string) error {
	if img.handle == 0 {
		return errors.New("image handle is nil")
	}

	var saveImageFunc func(uintptr, *CChar) int
	purego.RegisterFunc(&saveImageFunc, img.lib.sd_save_image_to_file)

	cPath := NewCChar(path)
	defer cPath.Free()

	result := saveImageFunc(img.handle, cPath)
	if result != 0 {
		return fmt.Errorf("failed to save image to %s", path)
	}

	return nil
}

type CChar struct {
	ptr uintptr
	len int
}

func NewCChar(s string) *CChar {
	bytes := []byte(s)
	length := len(bytes) + 1

	ptr := make([]byte, length)
	copy(ptr, bytes)
	ptr[length-1] = 0

	return &CChar{
		ptr: uintptr(unsafe.Pointer(&ptr[0])),
		len: length,
	}
}

func (c *CChar) Ptr() uintptr {
	return c.ptr
}

func (c *CChar) Free() {
}

func (m *Model) Generate(params GenerateParams) ([]*Image, error) {
	if m.handle == 0 {
		return nil, ErrModelNotLoaded
	}

	if params.Width <= 0 {
		params.Width = 512
	}
	if params.Height <= 0 {
		params.Height = 512
	}
	if params.Steps <= 0 {
		params.Steps = 20
	}
	if params.CFGScale <= 0 {
		params.CFGScale = 7.0
	}

	var generateFunc func(uintptr, *CChar, *CChar, int, int, int, int, float32, int, int, int) uintptr
	purego.RegisterFunc(&generateFunc, m.lib.sd_generate_image)

	prompt := NewCChar(params.Prompt)
	defer prompt.Free()

	negPrompt := NewCChar(params.NegativePrompt)
	defer negPrompt.Free()

	sampleMethod := getSampleMethodID(params.SampleMethod)
	schedule := getScheduleID(params.Scheduler)

	handle := generateFunc(
		m.handle,
		prompt,
		negPrompt,
		params.Width,
		params.Height,
		params.Steps,
		int(params.Seed),
		params.CFGScale,
		sampleMethod,
		schedule,
		1,
	)

	if handle == 0 {
		return nil, fmt.Errorf("%w: %s", ErrGenerationFailed, m.lib.GetLastError())
	}

	img := &Image{
		handle:   handle,
		lib:      m.lib,
		Width:    params.Width,
		Height:   params.Height,
		Channels: 3,
	}

	return []*Image{img}, nil
}

func getSampleMethodID(method string) int {
	methods := map[string]int{
		"euler":        int(SampleEuler),
		"euler_a":      int(SampleEulerA),
		"heun":         int(SampleHeun),
		"dpm2":         int(SampleDPM2),
		"dpm2_a":       int(SampleDPM2A),
		"dpmpp2msde":   int(SampleDPMPP2MSDE),
		"dpmpp2msde_a": int(SampleDPMPP2MSDEA),
		"dpmpp2m":      int(SampleDPMPP2M),
		"dpmpp2m_a":    int(SampleDPMPP2MA),
		"dpmppsde":     int(SampleDPMPPSDE),
		"dpmppsde_a":   int(SampleDPMPPSDEA),
		"lcm":          int(SampleLCM),
	}

	if id, ok := methods[method]; ok {
		return id
	}
	return int(SampleEulerA)
}

func getScheduleID(schedule string) int {
	schedules := map[string]int{
		"default":     int(ScheduleDefault),
		"discrete":    int(ScheduleDiscrete),
		"karras":      int(ScheduleKarras),
		"exponential": int(ScheduleExponential),
		"ayns":        int(ScheduleAYNS),
		"simple":      int(ScheduleSimple),
		"ddim":        int(ScheduleDDIM),
	}

	if id, ok := schedules[schedule]; ok {
		return id
	}
	return int(ScheduleDefault)
}
