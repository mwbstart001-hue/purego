//go:build linux

package sd

// Platform-specific settings for Linux

import (
	"os"
	"path/filepath"
)

func init() {
	// Add additional Linux-specific library paths
	libPaths["linux"] = append(libPaths["linux"],
		filepath.Join(os.Getenv("HOME"), ".local/lib/libstable-diffusion.so"),
		"/opt/lib/libstable-diffusion.so",
		"/usr/lib/x86_64-linux-gnu/libstable-diffusion.so",
		"/usr/lib/aarch64-linux-gnu/libstable-diffusion.so",
	)
}
