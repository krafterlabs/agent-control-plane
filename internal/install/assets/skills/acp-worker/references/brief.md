# Brief format

A brief states the goal, the role/kind, the write scope (`--paths`, a final `/**` allowed; omitted means unbounded, `--read-only` means none), prerequisite tickets (`--after`), the checks to run, and four scoring inputs, each with a reason:

| Input | Range |
|---|---|
| scope | 0-3 |
| uncertainty | 0-3 |
| impact | 0-3 |
| coordination | 0-2 |

Pass them as `--score scope=2:touches two packages`. ACP validates and computes the band; you only propose inputs.
