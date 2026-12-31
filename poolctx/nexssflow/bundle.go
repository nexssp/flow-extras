// Package nexssflow exposes Nexss Flow Extras pool context helpers as an opt-in Flow bundle.
package nexssflow

import (
	"context"
	"slices"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"

	"github.com/nexssp/flow-extras/poolctx"
)

const ID = "extras_contracts"

func init() { compiler.Register(ID, Bundle) }

type PoolNamesRequest struct {
	Pool string `json:"pool"`
}

// Bundle exposes the extra pool context helper to Flow through @require.
func Bundle(_ map[string]string) compiler.Bundle {
	actions := []action.AnyAction{
		action.New("extra.pool.names", poolNames).
			Description("Read pool names from the host-injected contracts pool context").
			Tag("extra", "pool").
			Build(),
	}
	return compiler.Bundle{
		ID:         ID,
		Libraries:  []action.Library{{Name: ID, Actions: actions}},
		ArgSchemas: map[string][]compiler.ArgFieldSpec{"extra.pool.names": {{Name: "pool", Kind: compiler.ArgString}}},
	}
}

func poolNames(ctx context.Context, req PoolNamesRequest) ([]string, error) {
	return slices.Clone(poolctx.PoolsFromContext(ctx)[req.Pool]), nil
}
