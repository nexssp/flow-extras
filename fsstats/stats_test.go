package fsstats

import (
	"strings"
	"testing"
)

func TestGenerateStatsSummary(t *testing.T) {
	if got := GenerateStatsSummary(nil, 1); got != "" {
		t.Fatalf("empty summary = %q, want empty", got)
	}
	got := GenerateStatsSummary([]StatEntry{
		{RelPath: "src/main.go", Size: 1024, FuncCount: 1},
	}, 2)
	if !strings.Contains(got, "TOTAL") || !strings.Contains(got, "src/") {
		t.Fatalf("summary missing expected content:\n%s", got)
	}
}
