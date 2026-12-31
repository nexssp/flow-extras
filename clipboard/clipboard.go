// Package clipboard copies text to the host system clipboard.
package clipboard

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/nexssp/kernel/xerr"
)

// WriteRequest is the text to place on the system clipboard.
type WriteRequest struct {
	Text string `json:"text"`
}

// WriteResponse reports the copied byte count and the native command used.
type WriteResponse struct {
	Bytes   int    `json:"bytes"`
	Command string `json:"command,omitempty"`
}

type commandSpec struct {
	name string
	args []string
}

type lookupFunc func(string) (string, error)

type runFunc func(context.Context, commandSpec, string) error

// Write copies request.Text to the host clipboard through a native command.
func Write(ctx context.Context, request WriteRequest) (WriteResponse, error) {
	return writeWith(ctx, request, runtime.GOOS, exec.LookPath, runCommand)
}

func writeWith(ctx context.Context, request WriteRequest, goos string, lookup lookupFunc, run runFunc) (WriteResponse, error) {
	if err := ctx.Err(); err != nil {
		return WriteResponse{}, xerr.Canceled("clipboard: write canceled", err)
	}
	spec, err := commandForOS(goos, lookup)
	if err != nil {
		return WriteResponse{}, err
	}
	if err := run(ctx, spec, request.Text); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return WriteResponse{}, xerr.Canceled("clipboard: write canceled", ctxErr)
		}
		return WriteResponse{}, err
	}
	return WriteResponse{Bytes: len(request.Text), Command: spec.name}, nil
}

func commandForOS(goos string, lookup lookupFunc) (commandSpec, error) {
	switch goos {
	case "windows":
		return commandSpec{name: "clip.exe"}, nil
	case "darwin":
		return commandSpec{name: "pbcopy"}, nil
	default:
		candidates := []commandSpec{
			{name: "wl-copy"},
			{name: "xclip", args: []string{"-selection", "clipboard"}},
			{name: "xsel", args: []string{"--clipboard", "--input"}},
		}
		for _, candidate := range candidates {
			if _, err := lookup(candidate.name); err == nil {
				return candidate, nil
			}
		}
		return commandSpec{}, xerr.Unavailable("clipboard: no clipboard command found (install wl-copy, xclip, or xsel)")
	}
}

func runCommand(ctx context.Context, spec commandSpec, text string) error {
	command := exec.CommandContext(ctx, spec.name, spec.args...)
	command.Stdin = strings.NewReader(text)
	output, err := command.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail != "" {
			return xerr.Internal(fmt.Sprintf("clipboard: %s: %s", spec.name, detail), err)
		}
		return xerr.Internal(fmt.Sprintf("clipboard: %s failed", spec.name), err)
	}
	return nil
}
