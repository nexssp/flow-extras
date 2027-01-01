// Package unidiff renders bounded unified diffs between two text values.
package unidiff

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultContextLines = 3
	defaultMaxLines     = 200
	defaultMaxCells     = 4_000_000
)

// UnifiedRequest supplies the old and new text for a unified diff.
type UnifiedRequest struct {
	Path         string `json:"path"`
	Old          string `json:"old"`
	New          string `json:"new"`
	Missing      bool   `json:"missing,omitempty"`
	ContextLines int    `json:"context_lines,omitempty"`
	MaxLines     int    `json:"max_lines,omitempty"`
	MaxCells     int    `json:"max_cells,omitempty"`
}

// UnifiedResponse contains the rendered patch and whether output was bounded.
type UnifiedResponse struct {
	Patch     string `json:"patch"`
	Truncated bool   `json:"truncated"`
}

type limits struct {
	context  int
	maxLines int
	maxCells int
}

type diffLine struct {
	kind byte
	text string
}

// Unified renders a bounded unified diff between old and new text.
func Unified(ctx context.Context, request UnifiedRequest) (UnifiedResponse, error) {
	if err := ctx.Err(); err != nil {
		return UnifiedResponse{}, err
	}
	if request.ContextLines <= 0 {
		request.ContextLines = defaultContextLines
	}
	if request.MaxLines <= 0 {
		request.MaxLines = defaultMaxLines
	}
	if request.MaxCells <= 0 {
		request.MaxCells = defaultMaxCells
	}
	patch, truncated := unifiedDiff(request.Path, request.Old, request.New, request.Missing, limits{
		context: request.ContextLines, maxLines: request.MaxLines, maxCells: request.MaxCells,
	})
	return UnifiedResponse{Patch: patch, Truncated: truncated}, nil
}

func unifiedDiff(path, oldText, newText string, missing bool, bounds limits) (string, bool) {
	oldLines := splitDiffLines(oldText)
	newLines := splitDiffLines(newText)
	if oldText == newText && !missing {
		return "", false
	}
	ops := diffLines(oldLines, newLines, bounds.maxCells)
	hasChange := false
	for _, op := range ops {
		if op.kind != ' ' {
			hasChange = true
			break
		}
	}
	if !hasChange {
		return "", false
	}
	from := "a/" + filepath.ToSlash(path)
	if missing {
		from = "/dev/null"
	}
	to := "b/" + filepath.ToSlash(path)
	var out strings.Builder
	out.WriteString("--- " + from + "\n")
	out.WriteString("+++ " + to + "\n")
	oldPos := make([]int, len(ops)+1)
	newPos := make([]int, len(ops)+1)
	oldPos[0], newPos[0] = 1, 1
	for i, op := range ops {
		oldPos[i+1] = oldPos[i]
		newPos[i+1] = newPos[i]
		if op.kind != '+' {
			oldPos[i+1]++
		}
		if op.kind != '-' {
			newPos[i+1]++
		}
	}
	type hunkRange struct{ start, end int }
	var hunks []hunkRange
	for i, op := range ops {
		if op.kind == ' ' {
			continue
		}
		start := max(0, i-bounds.context)
		end := min(len(ops), i+bounds.context+1)
		if len(hunks) > 0 && start <= hunks[len(hunks)-1].end {
			if end > hunks[len(hunks)-1].end {
				hunks[len(hunks)-1].end = end
			}
			continue
		}
		hunks = append(hunks, hunkRange{start: start, end: end})
	}
	lines := []string{}
	truncated := false
	for _, hunk := range hunks {
		oldCount, newCount := 0, 0
		for _, op := range ops[hunk.start:hunk.end] {
			if op.kind != '+' {
				oldCount++
			}
			if op.kind != '-' {
				newCount++
			}
		}
		oldStart := oldPos[hunk.start]
		if oldCount == 0 {
			oldStart--
		}
		newStart := newPos[hunk.start]
		if newCount == 0 {
			newStart--
		}
		header := "@@ -" + strconv.Itoa(oldStart) + "," + strconv.Itoa(oldCount) + " +" + strconv.Itoa(newStart) + "," + strconv.Itoa(newCount) + " @@"
		if len(lines) >= bounds.maxLines {
			truncated = true
			break
		}
		lines = append(lines, header)
		for _, op := range ops[hunk.start:hunk.end] {
			if len(lines) >= bounds.maxLines {
				truncated = true
				break
			}
			lines = append(lines, string(op.kind)+op.text)
		}
		if truncated {
			break
		}
	}
	out.WriteString(strings.Join(lines, "\n"))
	out.WriteString("\n")
	if truncated {
		out.WriteString("… (diff truncated)\n")
	}
	return out.String(), truncated
}

func splitDiffLines(text string) []string {
	if text == "" {
		return nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func diffLines(oldLines, newLines []string, maxCells int) []diffLine {
	prefix := 0
	for prefix < len(oldLines) && prefix < len(newLines) && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(oldLines)-prefix && suffix < len(newLines)-prefix &&
		oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	midOld := oldLines[prefix : len(oldLines)-suffix]
	midNew := newLines[prefix : len(newLines)-suffix]
	ops := make([]diffLine, 0, len(oldLines)+len(newLines))
	for _, line := range oldLines[:prefix] {
		ops = append(ops, diffLine{kind: ' ', text: line})
	}
	if len(midOld)*len(midNew) <= maxCells {
		ops = append(ops, lcsDiff(midOld, midNew)...)
	} else {
		for _, line := range midOld {
			ops = append(ops, diffLine{kind: '-', text: line})
		}
		for _, line := range midNew {
			ops = append(ops, diffLine{kind: '+', text: line})
		}
	}
	for _, line := range oldLines[len(oldLines)-suffix:] {
		ops = append(ops, diffLine{kind: ' ', text: line})
	}
	return ops
}

func lcsDiff(oldLines, newLines []string) []diffLine {
	n, m := len(oldLines), len(newLines)
	if n == 0 {
		ops := make([]diffLine, 0, m)
		for _, line := range newLines {
			ops = append(ops, diffLine{kind: '+', text: line})
		}
		return ops
	}
	if m == 0 {
		ops := make([]diffLine, 0, n)
		for _, line := range oldLines {
			ops = append(ops, diffLine{kind: '-', text: line})
		}
		return ops
	}
	dp := make([][]int32, n+1)
	for i := range dp {
		dp[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	ops := make([]diffLine, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case oldLines[i] == newLines[j]:
			ops = append(ops, diffLine{kind: ' ', text: oldLines[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			ops = append(ops, diffLine{kind: '-', text: oldLines[i]})
			i++
		default:
			ops = append(ops, diffLine{kind: '+', text: newLines[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffLine{kind: '-', text: oldLines[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, diffLine{kind: '+', text: newLines[j]})
	}
	return ops
}
