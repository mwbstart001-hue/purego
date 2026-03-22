//go:build darwin

package sd

// Platform-specific settings for macOS

import (
	"os"
	"path/filepath"
)

func init() {
	// Add additional macOS-specific library paths
	libPaths["darwin"] = append(libPaths["darwin"],
		filepath.Join(os.Getenv("HOME"), ".local/lib/libstable-diffusion.dylib"),
		"/opt/local/lib/libstable-diffusion.dylib",
	)
}
