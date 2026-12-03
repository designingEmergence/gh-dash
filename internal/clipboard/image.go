// Package clipboard reads images from the system clipboard.
package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// ErrNoImage means the clipboard holds no image.
var ErrNoImage = errors.New("no image on the clipboard: copy a screenshot first")

// PasteDir is where pasted images are saved until a comment attaches them.
func PasteDir() string {
	return filepath.Join(os.TempDir(), "gh-dash-paste")
}

// SaveImage writes the clipboard image as a PNG file in PasteDir and returns
// its path.
func SaveImage() (string, error) {
	dir := PasteDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("image-%s.png", time.Now().Format("20060102-150405.000")))

	var err error
	switch runtime.GOOS {
	case "darwin":
		err = saveDarwin(path)
	case "linux":
		err = saveLinux(path)
	default:
		err = fmt.Errorf("pasting images is not supported on %s", runtime.GOOS)
	}
	if err != nil {
		_ = os.Remove(path)
		return "", err
	}
	if info, statErr := os.Stat(path); statErr != nil || info.Size() == 0 {
		_ = os.Remove(path)
		return "", ErrNoImage
	}
	return path, nil
}

func saveDarwin(path string) error {
	script := []string{
		fmt.Sprintf("set f to open for access POSIX file %q with write permission", path),
		"try",
		"write (the clipboard as «class PNGf») to f",
		"on error e",
		"close access f",
		"error e",
		"end try",
		"close access f",
	}
	args := make([]string, 0, 2*len(script))
	for _, line := range script {
		args = append(args, "-e", line)
	}
	if err := exec.Command("osascript", args...).Run(); err != nil {
		return ErrNoImage
	}
	return nil
}

func saveLinux(path string) error {
	var cmd *exec.Cmd
	if _, err := exec.LookPath("wl-paste"); err == nil && os.Getenv("WAYLAND_DISPLAY") != "" {
		cmd = exec.Command("wl-paste", "--no-newline", "--type", "image/png")
	} else if _, err := exec.LookPath("xclip"); err == nil {
		cmd = exec.Command("xclip", "-selection", "clipboard", "-target", "image/png", "-out")
	} else {
		return errors.New("pasting images needs wl-paste or xclip")
	}
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return ErrNoImage
	}
	return os.WriteFile(path, out, 0o600)
}

// Markdown returns the reference a comment uses for a pasted image.
func Markdown(path string) string {
	return fmt.Sprintf("![%s](%s)", strings.TrimSuffix(filepath.Base(path), ".png"), path)
}

var imageRef = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)`)

// Attachments returns the pasted images a comment body references, in order,
// once each, leaving out any whose file no longer exists.
func Attachments(body string) []string {
	dir := PasteDir() + string(filepath.Separator)
	seen := map[string]bool{}
	var paths []string
	for _, match := range imageRef.FindAllStringSubmatch(body, -1) {
		path := match[1]
		if seen[path] || !strings.HasPrefix(path, dir) {
			continue
		}
		if _, err := os.Stat(path); err != nil {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	return paths
}
