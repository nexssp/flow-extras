# Nexss Flow Extras

Small, retired-but-useful helper code extracted from Flow during cleanup.

These packages are intentionally separate from the Flow module and are not
linked into Flow binaries unless an application imports them explicitly.

## Packages

- `fs` — filesystem statistics summary helpers (`StatEntry`,
  `GenerateStatsSummary`);
- `contracts` — pool context helpers (`WithPools`, `PoolsFromContext`).

The code was removed from Flow in commit `28ad7b3` after an ecosystem-wide
reference check found no users. It is preserved here so it can be reintroduced
as an optional module without keeping dead code in Flow's core extension.
