# Performance reference

## benchstat
Install pinned: it is not a repo dependency. Use `go run golang.org/x/perf/cmd/benchstat@latest old.txt new.txt` or a globally installed `benchstat`. `make bench-compare` handles the call.

## pprof quick map
- `-top -cum`: where time accumulates, including callees.
- `-top`: where time is spent in the function itself.
- `-list FuncName`: line-level cost.
- `-sample_index=alloc_space` on a mem profile: who allocates the most bytes.
- `-http=:0`: browser graph and flame view.

## Benchmark hygiene
- `b.ResetTimer()` after setup; `b.ReportAllocs()`; avoid shared global state between iterations.
- Table benchmarks use `b.Run(name, ...)` with sizes (for example 100 and 1000 tickets) so scaling is visible.
- A benchmark that needs tmux must skip when tmux is absent, like the e2e tests.
