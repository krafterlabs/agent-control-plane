---
name: acp-perf
description: Measures and compares ACP performance with Go benchmarks, benchstat and pprof against the benchmark baseline. Use when asked about speed, latency, regressions, profiling, or before and after a change that may affect rendering, the scheduler or the store.
allowed-tools: Bash(make bench*), Bash(go test *), Bash(go tool pprof *), Bash(go tool benchstat *), Bash(benchstat *)
---

# ACP performance

Budgets are the stored baseline (`make bench-baseline`); this skill is the procedure.

## Rules for honest numbers

- No `-race` for numbers (it slows code 5-20x). `make test` uses `-race` for correctness only.
- At least `-count=6`; quiet machine (no other test runs in parallel; stop your own background jobs first).
- Compare before and after on the same machine, same session, same Go version.
- Report a change only if it is over 10% and benchstat shows a small p-value (`p<0.05`). "~" means no difference.
- Never delete or loosen a benchmark or a budget to pass.

## Commands

- Run all benchmarks: `make bench` (prints results; writes `bin/bench/new.txt`).
- Save a baseline from the current commit: `make bench-baseline` (writes `bin/bench/baseline.txt`).
- Compare: `make bench-compare` (benchstat of `bin/bench/baseline.txt` vs `bin/bench/new.txt`).
- One benchmark with a profile:
  `go test -run '^$' -bench BenchmarkRender -benchmem -count=6 -cpuprofile cpu.out -memprofile mem.out ./internal/tui`
  then `go tool pprof -top -cum cpu.out` (or `-http=:0` for the graph).
- Latency percentiles (p50/p95) are asserted by tests such as `TestLatencyPercentiles` in `internal/tui`; they run in `make test`.

## Workflow for a change

1. On the unchanged tree: `make bench-baseline`.
2. Make the change.
3. `make bench` then `make bench-compare`.
4. Read the output: `old time/op`, `new time/op`, `delta`, `p=`, `n=`. Look at `B/op` and `allocs/op` too; allocation growth is an early warning.
5. A regression over the budget: profile (`pprof -top -cum`), fix the hot spot, repeat. Record the result in the pull request.

## Reading benchstat

`~` no significant change. `-12.3% (p=0.002 n=6)` a real improvement. A wide `±` means noise: rerun with more `-count` or a quieter machine. Different `n` between sides means a benchmark was added or renamed.

## What not to do

- Optimize without a profile. Compare runs from different machines or loads. Cache results to make a benchmark look faster. Benchmark with the fake terminal and claim tmux latency; label what was measured.

Not covered by `go test -bench`: real tmux launch latency and dashboard feel in a real terminal. Measure those with the PTY tests (`cmd/acp`) and note the method used.

Test procedure: `acp-test`. Full reference for pprof flags: `reference.md`.
