package shell

import (
	"reflect"
	"testing"
)

func TestCommand(t *testing.T) {
	sh, err := Parse("sh")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sh.Command("echo hi"), []string{"sh", "-c", "echo hi"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sh = %v", got)
	}
	ps, err := Parse("powershell")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ps.Command("Get-ChildItem"), []string{"powershell", "-NoProfile", "-NonInteractive", "-Command", "Get-ChildItem"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("powershell = %v", got)
	}
	cmd, err := Parse("cmd")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cmd.Command("dir"), []string{"cmd", "/C", "dir"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cmd = %v", got)
	}
	if _, err := Parse("nope"); err == nil {
		t.Fatal("expected unsupported shell error")
	}
}
