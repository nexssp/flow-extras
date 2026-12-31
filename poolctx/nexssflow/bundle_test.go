package nexssflow

import (
	"context"
	"testing"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"

	"github.com/nexssp/flow-extras/poolctx"
)

func TestPoolNamesActionReadsHostContext(t *testing.T) {
	ctx := poolctx.WithPools(context.Background(), map[string][]string{"workers": {"a", "b"}})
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

func TestBundleRegistersTypedArgumentContract(t *testing.T) {
	bundle := Bundle(nil)
	if bundle.ID != ID {
		t.Fatalf("bundle ID = %q", bundle.ID)
	}
	schemas, err := compiler.BundleArgumentSchemas(bundle)
	if err != nil {
		t.Fatal(err)
	}
	if len(schemas["extra.pool.names"]) != 1 || schemas["extra.pool.names"][0].Name != "pool" {
		t.Fatalf("extra.pool.names schemas = %#v", schemas["extra.pool.names"])
	}
}
