package protosetter

import (
	"strings"
	"testing"

	"github.com/gobwas/glob"
	"golang.org/x/tools/go/analysis"
)

func TestSkipFilesByGlob(t *testing.T) {
	pattern, err := glob.Compile("*.pb.go")
	if err != nil {
		t.Fatal(err)
	}
	pathPattern, err := glob.Compile("src/generated/*")
	if err != nil {
		t.Fatal(err)
	}
	patterns := []*glob.Pattern{pattern, pathPattern}
	for _, tc := range []struct {
		filename string
		want     bool
	}{
		{"src/message.pb.go", true},
		{"src/generated/message.go", true},
		{"src/message.go", false},
	} {
		if got := skipFilesByGlob(tc.filename, patterns); got != tc.want {
			t.Errorf("skipFilesByGlob(%q) = %v, want %v", tc.filename, got, tc.want)
		}
	}
}

func TestRunRejectsInvalidGlob(t *testing.T) {
	err := Run(&analysis.Pass{}, &Config{SkipFiles: []string{"["}})
	if err == nil || !strings.Contains(err.Error(), "invalid glob pattern") {
		t.Fatalf("Run() error = %v, want invalid glob pattern error", err)
	}
}
