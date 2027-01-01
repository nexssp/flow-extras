package unidiff

import (
	"context"
	"strings"
	"testing"
)

func TestUnifiedTruncatesLargeChange(t *testing.T) {
	var newText strings.Builder
	newText.WriteString("base\n")
	for i := 0; i < defaultMaxLines+20; i++ {
		newText.WriteString("added line\n")
	}
	result, err := Unified(context.Background(), UnifiedRequest{
		Path: "context.md", Old: "base\n", New: newText.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Patch, "--- a/context.md\n+++ b/context.md\n") {
		t.Fatalf("diff header = %q", result.Patch)
	}
	if !result.Truncated || !strings.Contains(result.Patch, "diff truncated") {
		t.Fatalf("large diff was not truncated: %#v", result)
	}
	if strings.Count(result.Patch, "\n") > defaultMaxLines+4 {
		t.Fatalf("diff exceeded bound: %d lines", strings.Count(result.Patch, "\n"))
	}
}

func TestUnifiedNormalizesCRLF(t *testing.T) {
	result, err := Unified(context.Background(), UnifiedRequest{
		Path: "context.md", Old: "same\r\nold\r\n", New: "same\nnew\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result.Patch, "\r") {
		t.Fatalf("diff contains carriage returns: %q", result.Patch)
	}
	if !strings.Contains(result.Patch, "-old\n+new\n") {
		t.Fatalf("diff = %q", result.Patch)
	}
}

func TestUnifiedMissingAndIdentical(t *testing.T) {
	result, err := Unified(context.Background(), UnifiedRequest{Path: "new.txt", New: "one\ntwo\n", Missing: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Patch, "--- /dev/null\n+++ b/new.txt\n") || !strings.Contains(result.Patch, "+one\n+two\n") {
		t.Fatalf("missing diff = %q", result.Patch)
	}
	result, err = Unified(context.Background(), UnifiedRequest{Path: "same.txt", Old: "same\n", New: "same\n"})
	if err != nil || result.Patch != "" || result.Truncated {
		t.Fatalf("identical result = %#v, err=%v", result, err)
	}
}

func TestUnifiedHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Unified(ctx, UnifiedRequest{Path: "same.txt", Old: "same\n", New: "same\n"}); err == nil {
		t.Fatal("canceled context was accepted")
	}
}
