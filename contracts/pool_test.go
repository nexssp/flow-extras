package contracts

import (
	"context"
	"reflect"
	"testing"
)

func TestPoolsContextRoundTrip(t *testing.T) {
	ctx := context.Background()
	if got := WithPools(ctx, nil); got != ctx {
		t.Fatal("empty pool map changed the context")
	}
	want := map[string][]string{"default": {"one", "two"}}
	if got := PoolsFromContext(WithPools(ctx, want)); !reflect.DeepEqual(got, want) {
		t.Fatalf("pools = %#v, want %#v", got, want)
	}
}
