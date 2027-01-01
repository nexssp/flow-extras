package nexssflow

import (
	"context"
	"testing"

	"github.com/nexssp/flow-extras/unidiff"
)

func TestBundleExposesUnifiedDiff(t *testing.T) {
	bundle := Bundle(nil)
	if bundle.ID != ID || len(bundle.Libraries) != 1 || len(bundle.Libraries[0].Actions) != 1 {
		t.Fatalf("unidiff bundle = %#v", bundle)
	}
	action := bundle.Libraries[0].Actions[0]
	if got := action.Describe().Name; got != "unidiff.unified" {
		t.Fatalf("action name = %q, want unidiff.unified", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := action.DoAny(ctx, unidiff.UnifiedRequest{Path: "x", Old: "a\n", New: "b\n"}); err == nil {
		t.Fatal("canceled unidiff action unexpectedly succeeded")
	}
}
