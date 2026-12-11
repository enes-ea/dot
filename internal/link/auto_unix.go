//go:build !windows

package link

import "os"

func autoLink(target, linkPath string) error {
	return os.Symlink(target, linkPath)
}
