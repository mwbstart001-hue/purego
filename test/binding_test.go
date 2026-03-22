package test

import (
	"runtime"
	"testing"

	"github.com/stable-diffusion/go-binding/binding"
)

func TestNewSDBinding(t *testing.T) {
	// 测试库不存在的情况
	t.Run("LibraryNotExist", func(t *testing.T) {
		_, err := binding.NewSDBinding("/non/existent/path/lib.so")
		if err == nil {
			t.Error("Expected error for non-existent library")
		}
	})

	// 测试空路径
	t.Run("EmptyPath", func(t *testing.T) {
		_, err := binding.NewSDBinding("")
		if err == nil {
			t.Error("Expected error for empty path")
		}
	})
}

func TestSDContext(t *testing.T) {
	// 测试参数创建
	t.Run("CreateContextWithParams", func(t *testing.T) {
		params := binding.SDParams{
			NumThreads:            4,
			Verbose:               false,
			VaeDecodeOnly:         false,
			VaeTiling:             false,
			FreeParamsImmediately: true,
		}

		if params.NumThreads != 4 {
			t.Errorf("Expected NumThreads 4, got %d", params.NumThreads)
		}
		if params.Verbose != false {
			t.Error("Expected Verbose to be false")
		}
	})
}

func TestErrorConstants(t *testing.T) {
	if binding.ErrLibraryNotLoaded == nil {
		t.Error("ErrLibraryNotLoaded should not be nil")
	}
	if binding.ErrLoadLibrary == nil {
		t.Error("ErrLoadLibrary should not be nil")
	}
	if binding.ErrLoadFunction == nil {
		t.Error("ErrLoadFunction should not be nil")
	}

	expectedErrMsg := "stable-diffusion library not loaded"
	if binding.ErrLibraryNotLoaded.Error() != expectedErrMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedErrMsg, binding.ErrLibraryNotLoaded.Error())
	}
}

func TestBindingClose(t *testing.T) {
	// 测试关闭未初始化的binding
	t.Run("CloseUninitialized", func(t *testing.T) {
		b := &binding.SDBinding{}
		// 不应该panic
		b.Close()
	})
}

func TestContextFree(t *testing.T) {
	// 测试释放未初始化的context
	t.Run("FreeUninitialized", func(t *testing.T) {
		ctx := &binding.SDContext{}
		// 不应该panic
		ctx.Free()
	})
}

func TestBindingInterface(t *testing.T) {
	t.Run("InterfaceImplementation", func(t *testing.T) {
		// 验证 SDBinding 实现了 SDBindingInterface
		var _ binding.SDBindingInterface = (*binding.SDBinding)(nil)
	})

	t.Run("ContextInterfaceImplementation", func(t *testing.T) {
		// 验证 SDContext 实现了 SDContextInterface
		var _ binding.SDContextInterface = (*binding.SDContext)(nil)
	})
}

func TestSDParamsDefaults(t *testing.T) {
	t.Run("DefaultParameterValues", func(t *testing.T) {
		params := binding.SDParams{}
		
		// 验证零值
		if params.NumThreads != 0 {
			t.Errorf("Expected default NumThreads 0, got %d", params.NumThreads)
		}
		if params.Verbose != false {
			t.Error("Expected default Verbose to be false")
		}
		if params.VaeDecodeOnly != false {
			t.Error("Expected default VaeDecodeOnly to be false")
		}
	})
}

// 辅助函数
func getTestLibPath() string {
	switch runtime.GOOS {
	case "darwin":
		return "/usr/local/lib/libstable-diffusion.dylib"
	case "linux":
		return "/usr/local/lib/libstable-diffusion.so"
	case "windows":
		return "C:/Windows/System32/stable-diffusion.dll"
	default:
		return "/usr/local/lib/libstable-diffusion.so"
	}
}
