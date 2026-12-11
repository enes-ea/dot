//go:build windows

package link

import (
	"fmt"
	"os"
	"os/exec"
)

// autoLink uses a directory junction or a file hard link, both of which work
// without Developer Mode or elevation. Copy is the final fallback.
func autoLink(target, linkPath string) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if info.IsDir() {
		out, err := exec.Command("cmd", "/C", "mklink", "/J", linkPath, target).CombinedOutput()
		if err != nil {
			return fmt.Errorf("mklink /J: %w: %s", err, out)
		}
		return nil
	}
	if err := os.Link(target, linkPath); err == nil {
		return nil
	}
	return copyPath(target, linkPath)
}
