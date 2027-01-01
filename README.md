# Nexss Flow Extras

Bounded, opt-in extras for [Nexss Flow](https://github.com/nexssp/flow).

These packages are intentionally separate from the Flow module and are not
linked into Flow binaries unless an application imports them explicitly.

## Packages

- `fsstats` — filesystem statistics summary helpers (`StatEntry`,
  `GenerateStatsSummary`);
- `poolctx` — pool context helpers (`WithPools`, `PoolsFromContext`).
- `clipboard` — host clipboard writer (`Write`, `WriteRequest`, `WriteResponse`);
- `yamldoc` — comment-preserving YAML document edit and encode helpers;
- `unidiff` — bounded unified-diff rendering (`UnifiedRequest`, `UnifiedResponse`);
- `fsstats/nexssflow` — Flow bundle exposing `extra.summary`;
- `poolctx/nexssflow` — Flow bundle exposing `extra.pool.names`.
- `clipboard/nexssflow` — FlowGen-generated bundle exposing `clipboard.write`.
- `unidiff/nexssflow` — FlowGen-generated bundle exposing `unidiff.unified`.

`yamldoc` is a Go library for editing existing YAML node trees without
discarding comments or ordering. It is intentionally narrower than Flow's
config loading: loading returns a decoded map, while `yamldoc` keeps a
document for in-place edits and re-encoding. A typed NFlow adapter can wrap a
future text-in/text-out patch operation once that contract is defined.

The code was removed from Flow in commit `28ad7b3` after an ecosystem-wide
reference check found no users. It is preserved here so it can be reintroduced
as an optional module without keeping dead code in Flow's core extension.

## Flow usage

Remote:

```nflow
@require github.com/nexssp/flow-extras/fsstats@v0.1.0

{
  files: [{ rel_path: "src/main.go", size: 1024, func_count: 1 }],
  max_depth: 2
} -> extra.summary
```

Local checkout: run the example from this repository:

```nflow
@require ../fsstats
```

See [`examples/file_stats.nflow`](examples/file_stats.nflow).

The clipboard bundle is generated with FlowGen from an explicit function
allowlist:

```nflow
@require github.com/nexssp/flow-extras/clipboard@v0.1.3

{ text: "hello from NFlow" } -> clipboard.write
```

See [`examples/clipboard.nflow`](examples/clipboard.nflow) and
[`clipboard/nflowgen.yaml`](clipboard/nflowgen.yaml). The adapter lives in
`clipboard/nexssflow/genlib_generated.go` and should be regenerated with
FlowGen when the library contract changes.

The optional bundles publish typed contracts for `max_depth` and `pool`. Each
package has its own `nexssflow` adapter, so the requirement names the capability
package (`.../fsstats`, `.../poolctx`) without spelling `/nexssflow`. The adapter
stays on Flow v0.139.24-compatible public APIs so it can be tagged independently.

## Development

```sh
task test:dev
task test:race
task lint
task fmt
task ci
```

The CI workflow runs module tidy, build, golangci-lint, race tests, and
`govulncheck` on every push and pull request.
