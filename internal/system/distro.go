// Package system detects the Linux distribution and desktop/server edition.
package system

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Distro is a supported distribution family.
type Distro string

const (
	Arch    Distro = "arch"
	Ubuntu  Distro = "ubuntu"
	Windows Distro = "windows"
)

// Edition is the installed variant of a distribution.
const (
	EditionDesktop = "desktop"
	EditionServer  = "server"
)

// ParseDistro accepts a user-supplied distro name.
func ParseDistro(s string) (Distro, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "arch", "archlinux":
		return Arch, nil
	case "ubuntu":
		return Ubuntu, nil
	case "windows", "win":
		return Windows, nil
	default:
		return "", fmt.Errorf("unsupported distro %q (supported: arch, ubuntu, windows)", s)
	}
}

// ParseEdition accepts a user-supplied edition name.
func ParseEdition(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return "", nil
	case EditionDesktop, "gui":
		return EditionDesktop, nil
	case EditionServer, "headless":
		return EditionServer, nil
	default:
		return "", fmt.Errorf("unsupported edition %q (supported: desktop, server)", s)
	}
}

// DetectDistro reads /etc/os-release on Linux, or returns Windows on Windows.
func DetectDistro() (Distro, error) {
	if IsWindows() {
		return Windows, nil
	}
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "", fmt.Errorf("read /etc/os-release: %w", err)
	}
	return DistroFromOSRelease(data)
}

// DistroFromOSRelease parses os-release content.
func DistroFromOSRelease(data []byte) (Distro, error) {
	values := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	id := strings.ToLower(values["ID"])
	like := strings.ToLower(values["ID_LIKE"])
	switch {
	case id == string(Arch) || containsField(like, string(Arch)):
		return Arch, nil
	case id == string(Ubuntu) || containsField(like, string(Ubuntu)):
		return Ubuntu, nil
	case id == "debian" || containsField(like, "debian"):
		// Debian is apt-based but not an official target; still useful.
		return Ubuntu, nil
	default:
		return "", fmt.Errorf("unsupported distro ID %q (supported: arch, ubuntu)", id)
	}
}

// DetectEdition guesses desktop versus server. Empty means unknown.
func DetectEdition() string {
	if IsWindows() {
		return EditionDesktop
	}
	if out, err := exec.Command("systemctl", "get-default").Output(); err == nil {
		switch strings.TrimSpace(string(out)) {
		case "graphical.target":
			return EditionDesktop
		case "multi-user.target":
			return EditionServer
		}
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("DISPLAY") != "" {
		return EditionDesktop
	}
	if _, err := exec.LookPath("dpkg-query"); err == nil {
		for _, pkg := range []string{"ubuntu-desktop", "ubuntu-desktop-minimal"} {
			if exec.Command("dpkg-query", "-W", pkg).Run() == nil {
				return EditionDesktop
			}
		}
		for _, pkg := range []string{"ubuntu-server", "ubuntu-server-minimal"} {
			if exec.Command("dpkg-query", "-W", pkg).Run() == nil {
				return EditionServer
			}
		}
	}
	return ""
}

func containsField(list, want string) bool {
	for _, f := range strings.Fields(list) {
		if f == want {
			return true
		}
	}
	return false
}
