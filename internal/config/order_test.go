package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestDependencyOrder(t *testing.T) {
	deps := map[string][]string{
		"a": {"b"},
		"b": {"c"},
		"c": nil,
		"d": nil,
	}
	got, err := dependencyOrder([]string{"d", "a", "c", "b"}, deps, "repo")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"c", "b", "a", "d"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDependencyOrderErrors(t *testing.T) {
	if _, err := dependencyOrder([]string{"a"}, map[string][]string{"a": {"missing"}}, "build"); err == nil {
		t.Fatal("expected unknown dependency error")
	}
	_, err := dependencyOrder([]string{"a", "b"}, map[string][]string{
		"a": {"b"},
		"b": {"a"},
	}, "repo")
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}
