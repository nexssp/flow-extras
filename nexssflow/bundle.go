// Package nexssflow exposes Nexss Flow Extras helpers as an opt-in Flow bundle.
package nexssflow

import (
	"context"
	"slices"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"

	"github.com/nexssp/flow-extras/contracts"
	extrafs "github.com/nexssp/flow-extras/fs"
)

const ID = "extra"

func init() { compiler.Register(ID, Bundle) }

type FileEntry struct {
	RelPath   string `json:"rel_path"`
	Size      int64  `json:"size"`
	FuncCount int    `json:"func_count"`
}

type SummaryRequest struct {
	Files    []FileEntry `json:"files"`
	MaxDepth int         `json:"max_depth,omitempty"`
}

type PoolNamesRequest struct {
	Pool string `json:"pool"`
}

// Bundle exposes the extra helpers to Flow through @require.
func Bundle(_ map[string]string) compiler.Bundle {
	actions := []action.AnyAction{
		action.New("extra.summary", summary).
			Description("Render a token-distribution summary from filesystem stat entries").
			Tag("extra", "stats").
			Build(),
		action.New("extra.pool.names", poolNames).
			Description("Read pool names from the host-injected contracts pool context").
			Tag("extra", "pool").
			Build(),
	}
	return compiler.Bundle{
		ID:        ID,
		Libraries: []action.Library{{Name: ID, Actions: actions}},
		ArgSchemas: map[string][]compiler.ArgFieldSpec{
			"extra.summary":    {{Name: "max_depth", Kind: compiler.ArgInt}},
			"extra.pool.names": {{Name: "pool", Kind: compiler.ArgString}},
		},
	}
}

func summary(_ context.Context, req SummaryRequest) (string, error) {
	entries := make([]extrafs.StatEntry, len(req.Files))
	for index, file := range req.Files {
		entries[index] = extrafs.StatEntry{
			RelPath: file.RelPath, Size: file.Size, FuncCount: file.FuncCount,
		}
	}
	return extrafs.GenerateStatsSummary(entries, req.MaxDepth), nil
}

func poolNames(ctx context.Context, req PoolNamesRequest) ([]string, error) {
	return slices.Clone(contracts.PoolsFromContext(ctx)[req.Pool]), nil
}
