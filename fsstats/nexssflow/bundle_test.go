package nexssflow

import (
	"context"
	"strings"
	"testing"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/flow/extensions/require"
	"github.com/nexssp/kernel/action"
)

func TestSummaryAction(t *testing.T) {
	act := action.New("extra.summary", summary).Build()
	got, err := act.DoAny(context.Background(), SummaryRequest{
		Files:    []FileEntry{{RelPath: "src/main.go", Size: 1024, FuncCount: 1}},
		MaxDepth: 2,
	})
	text, ok := got.(string)
	if err != nil || !ok || !strings.Contains(text, "TOTAL") {
		t.Fatalf("summary = %#v, %v", got, err)
	}
}

func TestBundleRegistersTypedArgumentContract(t *testing.T) {
	bundle := Bundle(nil)
	if bundle.ID != ID {
		t.Fatalf("bundle ID = %q", bundle.ID)
	}
	schemas, err := compiler.BundleArgumentSchemas(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemas["extra.summary"]) != 1 || schemas["extra.summary"][0].Name != "max_depth" {
		t.Fatalf("extra.summary schemas = %#v", schemas["extra.summary"])
	}
}

func TestRequirementResolvesToPackageAdapterWithoutWritingNexssflow(t *testing.T) {
	got := require.BundleImportPath(require.Requirement{
		Import:  "github.com/nexssp/flow-extras/fsstats",
		Version: "v0.1.0",
	})
	if got != "github.com/nexssp/flow-extras/fsstats/nexssflow" {
		t.Fatalf("resolved import = %q, want package-local nexssflow adapter", got)
	}
}
