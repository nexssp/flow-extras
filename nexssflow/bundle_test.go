package nexssflow

import (
	"context"
	"strings"
	"testing"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"

	"github.com/nexssp/flow-extras/contracts"
)

func TestSummaryAction(t *testing.T) {
	act := action.New("extra.summary", summary).Build()
	got, err := act.DoAny(context.Background(), SummaryRequest{
		Files:    []FileEntry{{RelPath: "src/main.go", Size: 1024, FuncCount: 1}},
		MaxDepth: 2,
	})
	summary, ok := got.(string)
	if err != nil || !ok || !strings.Contains(summary, "TOTAL") {
		t.Fatalf("summary = %#v, %v", got, err)
	}
}

func TestBundleRegistersTypedArgumentContracts(t *testing.T) {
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
	if len(schemas["extra.pool.names"]) != 1 || schemas["extra.pool.names"][0].Name != "pool" {
		t.Fatalf("extra.pool.names schemas = %#v", schemas["extra.pool.names"])
	}
}

func TestPoolNamesActionReadsHostContext(t *testing.T) {
	ctx := contracts.WithPools(context.Background(), map[string][]string{"workers": {"a", "b"}})
	act := action.New("extra.pool.names", poolNames).Build()
	got, err := act.DoAny(ctx, PoolNamesRequest{Pool: "workers"})
	if err != nil {
		t.Fatal(err)
	}
	names, ok := got.([]string)
	if !ok || len(names) != 2 || names[0] != "a" || names[1] != "b" {
		t.Fatalf("pool names = %#v", got)
	}
}
