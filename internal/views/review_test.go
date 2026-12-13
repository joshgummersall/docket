package views

import (
	"reflect"
	"testing"
)

func TestFileRefs(t *testing.T) {
	body := "See `~/Tax/2025 W-2.pdf` and /Users/me/scan.png.\n" +
		"[vet](/Users/me/vet.pdf), https://example.com/a/b, and/or `not a path`, `/`.\n" +
		"/Users/me/scan.png again"
	want := []string{"~/Tax/2025 W-2.pdf", "/Users/me/scan.png", "/Users/me/vet.pdf"}
	if got := FileRefs(body); !reflect.DeepEqual(got, want) {
		t.Errorf("FileRefs = %q, want %q", got, want)
	}
}
