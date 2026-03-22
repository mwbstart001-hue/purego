//go:build windows

package sd

// Platform-specific settings for Windows

import (
	"os"
	"path/filepath"
)

func init() {
	// Add additional Windows-specific library paths
	programFiles := os.Getenv("ProgramFiles")
	localAppData := os.Getenv("LOCALAPPDATA")

	if programFiles != "" {
		libPaths["windows"] = append(libPaths["windows"],
			filepath.Join(programFiles, "stable-diffusion", "stable-diffusion.dll"),
		)
	}

	if localAppData != "" {
		libPaths["windows"] = append(libPaths["windows"],
			filepath.Join(localAppData, "stable-diffusion", "stable-diffusion.dll"),
		)
	}
}
