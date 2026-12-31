// Package nexssflow exposes Nexss Flow Extras fs statistics as an opt-in Flow bundle.
package nexssflow

import (
	"context"

	"github.com/nexssp/flow/compiler"
	"github.com/nexssp/kernel/action"

	extrafs "github.com/nexssp/flow-extras/fsstats"
)

const ID = "extras_fs"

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

// Bundle exposes the extra filesystem statistics helper to Flow through @require.
func Bundle(_ map[string]string) compiler.Bundle {
	actions := []action.AnyAction{
		action.New("extra.summary", summary).
			Description("Render a token-distribution summary from filesystem stat entries").
			Tag("extra", "stats").
			Build(),
	}
	return compiler.Bundle{
		ID:         ID,
		Libraries:  []action.Library{{Name: ID, Actions: actions}},
		ArgSchemas: map[string][]compiler.ArgFieldSpec{"extra.summary": {{Name: "max_depth", Kind: compiler.ArgInt}}},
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
