# Nexss Flow Extras

Bounded, opt-in extras for [Nexss Flow](https://github.com/nexssp/flow).

These packages are intentionally separate from the Flow module and are not
linked into Flow binaries unless an application imports them explicitly.

## Packages

- `fs` — filesystem statistics summary helpers (`StatEntry`,
  `GenerateStatsSummary`);
- `contracts` — pool context helpers (`WithPools`, `PoolsFromContext`).
- `nexssflow` — Flow bundle exposing `extra.summary` and `extra.pool.names`.

The code was removed from Flow in commit `28ad7b3` after an ecosystem-wide
reference check found no users. It is preserved here so it can be reintroduced
as an optional module without keeping dead code in Flow's core extension.

## Flow usage

Remote:

```nflow
@require github.com/nexssp/flow-extras@v0.1.0

{
  files: [{ rel_path: "src/main.go", size: 1024, func_count: 1 }],
  max_depth: 2
} -> extra.summary
```

Local checkout: run the example from this repository:

```nflow
@require ../nexssflow
```

See [`examples/file_stats.nflow`](examples/file_stats.nflow).

The optional bundle publishes typed contracts for `max_depth` and `pool`, and
uses Flow v0.139.24-compatible public APIs so it can be tagged independently.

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
