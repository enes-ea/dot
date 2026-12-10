package system

import "testing"

func TestDistroFromOSRelease(t *testing.T) {
	tests := []struct {
		name string
		body string
		want Distro
		ok   bool
	}{
		{"arch", "ID=arch\n", Arch, true},
		{"arch like", "ID=cachyos\nID_LIKE=arch\n", Arch, true},
		{"ubuntu", "ID=ubuntu\nID_LIKE=debian\n", Ubuntu, true},
		{"debian", "ID=debian\n", Ubuntu, true},
		{"quoted", `ID="ubuntu"` + "\n", Ubuntu, true},
		{"unknown", "ID=fedora\n", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DistroFromOSRelease([]byte(tt.body))
			if (err == nil) != tt.ok {
				t.Fatalf("ok = %v, err = %v", tt.ok, err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseDistro(t *testing.T) {
	for _, s := range []string{"arch", "Arch", "archlinux", "ubuntu", "Ubuntu"} {
		if _, err := ParseDistro(s); err != nil {
			t.Fatalf("ParseDistro(%q): %v", s, err)
		}
	}
	if _, err := ParseDistro("fedora"); err == nil {
		t.Fatal("expected unsupported distro error")
	}
}

func TestParseEdition(t *testing.T) {
	for s, want := range map[string]string{
		"": "", "auto": "", "desktop": EditionDesktop, "gui": EditionDesktop,
		"server": EditionServer, "headless": EditionServer,
	} {
		got, err := ParseEdition(s)
		if err != nil {
			t.Fatalf("ParseEdition(%q): %v", s, err)
		}
		if got != want {
			t.Fatalf("ParseEdition(%q) = %q, want %q", s, got, want)
		}
	}
	if _, err := ParseEdition("laptop"); err == nil {
		t.Fatal("expected unsupported edition error")
	}
}
