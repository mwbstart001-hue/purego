package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Platform string

const (
	PlatformDarwin  Platform = "darwin"
	PlatformLinux   Platform = "linux"
	PlatformWindows Platform = "windows"
)

type Arch string

const (
	ArchAMD64 Arch = "amd64"
	ArchARM64 Arch = "arm64"
	ArchX86   Arch = "386"
)

type PlatformInfo struct {
	OS       Platform
	Arch     Arch
	LibName  string
	LibPaths []string
}

func GetPlatformInfo() *PlatformInfo {
	info := &PlatformInfo{
		OS:   Platform(runtime.GOOS),
		Arch: Arch(runtime.GOARCH),
	}

	switch info.OS {
	case PlatformDarwin:
		info.LibName = "libstable-diffusion.dylib"
		info.LibPaths = []string{
			"/usr/local/lib",
			"/opt/homebrew/lib",
			"/usr/lib",
			"./lib",
		}
	case PlatformLinux:
		info.LibName = "libstable-diffusion.so"
		info.LibPaths = []string{
			"/usr/local/lib",
			"/usr/lib",
			"/usr/lib/x86_64-linux-gnu",
			"./lib",
		}
	case PlatformWindows:
		info.LibName = "stable-diffusion.dll"
		info.LibPaths = []string{
			"C:\\Windows\\System32",
			".\\lib",
		}
	}

	return info
}

func (p *PlatformInfo) FindLibrary() (string, error) {
	for _, path := range p.LibPaths {
		libPath := filepath.Join(path, p.LibName)
		if _, err := os.Stat(libPath); err == nil {
			return libPath, nil
		}
	}

	customPath := os.Getenv("SD_LIBRARY_PATH")
	if customPath != "" {
		if _, err := os.Stat(customPath); err == nil {
			return customPath, nil
		}
	}

	return "", fmt.Errorf("library %s not found in any of the search paths", p.LibName)
}

func (p *PlatformInfo) GetDefaultThreads() int {
	return runtime.NumCPU()
}

func (p *PlatformInfo) IsSupported() bool {
	switch p.OS {
	case PlatformDarwin, PlatformLinux, PlatformWindows:
		return true
	default:
		return false
	}
}

func (p *PlatformInfo) String() string {
	return fmt.Sprintf("%s/%s", p.OS, p.Arch)
}

type LibraryDownloader struct {
	info       *PlatformInfo
	version    string
	downloadURL string
}

func NewLibraryDownloader(version string) *LibraryDownloader {
	return &LibraryDownloader{
		info:    GetPlatformInfo(),
		version: version,
	}
}

func (d *LibraryDownloader) GetDownloadURL() string {
	if d.downloadURL != "" {
		return d.downloadURL
	}

	baseURL := "https://github.com/ggerganov/stable-diffusion.cpp/releases/download"
	
	var archSuffix string
	switch d.info.Arch {
	case ArchARM64:
		if d.info.OS == PlatformDarwin {
			archSuffix = "arm64"
		} else {
			archSuffix = "aarch64"
		}
	case ArchAMD64:
		if d.info.OS == PlatformWindows {
			archSuffix = "x64"
		} else {
			archSuffix = "x64"
		}
	default:
		archSuffix = string(d.info.Arch)
	}

	var osName string
	switch d.info.OS {
	case PlatformDarwin:
		osName = "macos"
	case PlatformLinux:
		osName = "linux"
	case PlatformWindows:
		osName = "win"
	}

	d.downloadURL = fmt.Sprintf("%s/%s/sd-%s-%s.zip", baseURL, d.version, osName, archSuffix)
	return d.downloadURL
}

func (d *LibraryDownloader) Download(destDir string) error {
	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	url := d.GetDownloadURL()
	zipFile := filepath.Join(destDir, "library.zip")

	var cmd *exec.Cmd
	switch d.info.OS {
	case PlatformDarwin, PlatformLinux:
		cmd = exec.Command("curl", "-L", "-o", zipFile, url)
	case PlatformWindows:
		cmd = exec.Command("powershell", "-Command", 
			fmt.Sprintf("Invoke-WebRequest -Uri '%s' -OutFile '%s'", url, zipFile))
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to download library: %w", err)
	}

	var unzipCmd *exec.Cmd
	switch d.info.OS {
	case PlatformDarwin:
		unzipCmd = exec.Command("unzip", "-o", zipFile, "-d", destDir)
	case PlatformLinux:
		unzipCmd = exec.Command("unzip", "-o", zipFile, "-d", destDir)
	case PlatformWindows:
		unzipCmd = exec.Command("powershell", "-Command",
			fmt.Sprintf("Expand-Archive -Path '%s' -DestinationPath '%s' -Force", zipFile, destDir))
	}

	if err := unzipCmd.Run(); err != nil {
		return fmt.Errorf("failed to extract library: %w", err)
	}

	os.Remove(zipFile)
	return nil
}

func SetLibraryPath(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	return os.Setenv("SD_LIBRARY_PATH", absPath)
}

func GetLibraryPath() string {
	return os.Getenv("SD_LIBRARY_PATH")
}

func ValidateLibrary(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("library file not found: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a library file")
	}

	ext := strings.ToLower(filepath.Ext(path))
	platformInfo := GetPlatformInfo()

	expectedExt := filepath.Ext(platformInfo.LibName)
	if ext != expectedExt {
		return fmt.Errorf("unexpected library extension: %s (expected %s)", ext, expectedExt)
	}

	return nil
}

func GetPlatformCapabilities() map[string]bool {
	info := GetPlatformInfo()
	caps := make(map[string]bool)

	caps["core_generation"] = true
	caps["img2img"] = true
	caps["inpainting"] = true
	caps["controlnet"] = true
	caps["lora"] = true
	caps["textual_inversion"] = true

	switch info.OS {
	case PlatformDarwin:
		caps["metal_acceleration"] = info.Arch == ArchARM64
		caps["core_ml"] = true
	case PlatformLinux:
		caps["cuda"] = true
		caps["rocm"] = true
		caps["opencl"] = true
	case PlatformWindows:
		caps["cuda"] = true
		caps["directml"] = true
		caps["opencl"] = true
	}

	return caps
}
