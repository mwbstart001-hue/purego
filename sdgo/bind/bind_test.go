package sdgo

import (
	"os"
	"testing"
)

func TestNewSDLibrary(t *testing.T) {
	libPath := os.Getenv("SD_TEST_LIBRARY_PATH")
	if libPath == "" {
		t.Skip("SD_TEST_LIBRARY_PATH not set, skipping test")
	}

	lib, err := NewSDLibrary(WithLibraryPath(libPath))
	if err != nil {
		t.Fatalf("Failed to create library: %v", err)
	}
	defer lib.Close()

	if lib.libHandle == 0 {
		t.Error("Library handle should not be zero")
	}
}

func TestPlatformInfo(t *testing.T) {
	info := GetPlatformInfo()

	if info.OS == "" {
		t.Error("OS should not be empty")
	}

	if info.Arch == "" {
		t.Error("Arch should not be empty")
	}

	if info.LibName == "" {
		t.Error("LibName should not be empty")
	}

	if len(info.LibPaths) == 0 {
		t.Error("LibPaths should not be empty")
	}
}

func TestPlatformCapabilities(t *testing.T) {
	caps := GetPlatformCapabilities()

	if len(caps) == 0 {
		t.Error("Capabilities should not be empty")
	}

	if !caps["core_generation"] {
		t.Error("core_generation should always be enabled")
	}
}

func TestGetSampleMethodID(t *testing.T) {
	tests := []struct {
		method   string
		expected int
	}{
		{"euler", int(SampleEuler)},
		{"euler_a", int(SampleEulerA)},
		{"heun", int(SampleHeun)},
		{"dpm2", int(SampleDPM2)},
		{"lcm", int(SampleLCM)},
		{"unknown", int(SampleEulerA)},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			result := getSampleMethodID(tt.method)
			if result != tt.expected {
				t.Errorf("getSampleMethodID(%s) = %d, want %d", tt.method, result, tt.expected)
			}
		})
	}
}

func TestGetScheduleID(t *testing.T) {
	tests := []struct {
		schedule string
		expected int
	}{
		{"default", int(ScheduleDefault)},
		{"karras", int(ScheduleKarras)},
		{"exponential", int(ScheduleExponential)},
		{"ddim", int(ScheduleDDIM)},
		{"unknown", int(ScheduleDefault)},
	}

	for _, tt := range tests {
		t.Run(tt.schedule, func(t *testing.T) {
			result := getScheduleID(tt.schedule)
			if result != tt.expected {
				t.Errorf("getScheduleID(%s) = %d, want %d", tt.schedule, result, tt.expected)
			}
		})
	}
}

func TestGoString(t *testing.T) {
	tests := []struct {
		name     string
		ptr      uintptr
		expected string
	}{
		{"nil pointer", 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GoString(tt.ptr)
			if result != tt.expected {
				t.Errorf("GoString() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestCChar(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"test"},
		{"hello world"},
		{""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			c := NewCChar(tt.input)
			if c.Ptr() == 0 && tt.input != "" {
				t.Error("CChar pointer should not be zero for non-empty string")
			}
			c.Free()
		})
	}
}

func TestModelParamsValidation(t *testing.T) {
	lib := &SDLibrary{}

	_, err := lib.LoadModel(ModelParams{
		ModelPath: "",
	})
	if err == nil {
		t.Error("LoadModel should fail with empty model path")
	}
}
