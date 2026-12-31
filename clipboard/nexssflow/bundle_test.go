package nexssflow

import (
	"context"
	"testing"

	hostclipboard "github.com/nexssp/flow-extras/clipboard"
)

func TestBundleExposesClipboardWrite(t *testing.T) {
	bundle := Bundle(nil)
	if bundle.ID != ID {
		t.Fatalf("bundle ID = %q, want %q", bundle.ID, ID)
	}
	if len(bundle.Libraries) != 1 || len(bundle.Libraries[0].Actions) != 1 {
		t.Fatalf("clipboard bundle libraries = %#v", bundle.Libraries)
	}
	act := bundle.Libraries[0].Actions[0]
	if got := act.Describe().Name; got != "clipboard.write" {
		t.Fatalf("action name = %q, want clipboard.write", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := act.DoAny(ctx, hostclipboard.WriteRequest{Text: "hello"}); err == nil {
		t.Fatal("canceled clipboard write unexpectedly succeeded")
	}
}
