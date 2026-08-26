package android

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/iampierrot/androidctl/internal/config"
)

// ProgressCallback provides download progress updates
type ProgressCallback func(downloaded int64, total int64, percent float64, speedStr string)

// DownloadAndroidCLI downloads the official android CLI binary for the platform
func DownloadAndroidCLI(ctx context.Context, sdkPath string, cb ProgressCallback) (string, error) {
	osInfo := DetectOS()
	binName := osInfo.BinaryName
	binDir := filepath.Join(sdkPath, "bin")

	if err := os.MkdirAll(binDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create bin directory: %w", err)
	}

	targetPath := filepath.Join(binDir, binName)
	tmpPath := filepath.Join(binDir, binName+".tmp")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, osInfo.DownloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("User-Agent", "androidctl/1.0 ("+runtime.GOOS+"; "+runtime.GOARCH+")")

	client := &http.Client{
		Timeout: config.TimeoutHTTPDownload,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download from %s: %w", osInfo.DownloadURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with HTTP status %d: %s", resp.StatusCode, resp.Status)
	}

	totalBytes := resp.ContentLength

	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file %s: %w", tmpPath, err)
	}

	buf := make([]byte, 32*1024)
	var downloaded int64
	startTime := time.Now()
	lastUpdate := time.Now()

	for {
		select {
		case <-ctx.Done():
			_ = out.Close()
			_ = os.Remove(tmpPath)
			return "", ctx.Err()
		default:
		}

		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			_, writeErr := out.Write(buf[:n])
			if writeErr != nil {
				_ = out.Close()
				_ = os.Remove(tmpPath)
				return "", fmt.Errorf("write error: %w", writeErr)
			}
			downloaded += int64(n)

			if cb != nil && (time.Since(lastUpdate) > 100*time.Millisecond || readErr != nil) {
				var pct float64
				if totalBytes > 0 {
					pct = float64(downloaded) / float64(totalBytes) * 100.0
				}
				elapsedSec := time.Since(startTime).Seconds()
				var speedStr string
				if elapsedSec > 0 {
					bytesPerSec := float64(downloaded) / elapsedSec
					speedStr = formatSpeed(bytesPerSec)
				}
				cb(downloaded, totalBytes, pct, speedStr)
				lastUpdate = time.Now()
			}
		}

		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			_ = out.Close()
			_ = os.Remove(tmpPath)
			return "", fmt.Errorf("read error during download: %w", readErr)
		}
	}

	_ = out.Close()

	// Rename temp to target
	_ = os.Remove(targetPath)
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return "", fmt.Errorf("failed to finalize binary: %w", err)
	}

	// Ensure executable permission on Unix
	if runtime.GOOS != "windows" {
		_ = os.Chmod(targetPath, 0755)
	}

	// Also install to standard User AppData or ~/.local/bin as backup
	installStandardFallback(targetPath, binName)

	return targetPath, nil
}

func installStandardFallback(sourcePath, binName string) {
	var destDir string
	if runtime.GOOS == "windows" {
		if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
			destDir = filepath.Join(localApp, "AndroidCLI")
		} else if userProf := os.Getenv("USERPROFILE"); userProf != "" {
			destDir = filepath.Join(userProf, "AppData", "Local", "AndroidCLI")
		}
	} else {
		if home := os.Getenv("HOME"); home != "" {
			destDir = filepath.Join(home, ".local", "bin")
		}
	}

	if destDir == "" {
		return
	}

	_ = os.MkdirAll(destDir, 0755)
	destPath := filepath.Join(destDir, binName)

	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return
	}
	defer srcFile.Close()

	destFile, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return
	}
	defer destFile.Close()

	_, _ = io.Copy(destFile, srcFile)
}

func formatSpeed(bytesPerSec float64) string {
	if bytesPerSec >= 1024*1024 {
		return fmt.Sprintf("%.2f MB/s", bytesPerSec/(1024*1024))
	}
	if bytesPerSec >= 1024 {
		return fmt.Sprintf("%.1f KB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.0f B/s", bytesPerSec)
}

// VerifyCLI checks if the downloaded binary runs properly
func VerifyCLI(cliPath string) (string, error) {
	if cliPath == "" {
		return "", fmt.Errorf("android CLI path is empty")
	}

	cmd := exec.Command(cliPath, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		// try "android info" or "android" without args
		cmd2 := exec.Command(cliPath, "info")
		out2, err2 := cmd2.CombinedOutput()
		if err2 == nil {
			return string(out2), nil
		}
		return string(out), err
	}
	return string(out), nil
}
