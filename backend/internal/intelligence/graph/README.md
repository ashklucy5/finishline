
# FINISHLINE Graph Engine

The Graph Engine provides deterministic dependency validation, readiness analysis,
critical-path calculations and duration-impact analysis. It is a local, in-process
intelligence component and does not persist or mutate canonical Project or Task data.

## Dependency graph

An edge `A -> B` means Task B depends on Task A.

Supported dependency types:

- `finish_to_start`
- `start_to_start`
- `finish_to_finish`
- `start_to_finish`

Dependencies include a nonnegative lag in minutes. Graph construction validates
node identities, node states, dependency endpoints, duplicate edges and cycles.
Cycle errors expose the actual closed cycle path.

## Graph analysis

- Deterministic topological ordering.
- Topological layers.
- Dependency start and finish gates.
- Readiness evaluation.
- AND/OR requirement integration.
- External fact and condition states.
- Stable result ordering.

Topological layers represent dependency ordering, not calendar schedule slots or a
guarantee that every Task in a layer can execute simultaneously.

## Critical Path and Impact Analysis

The CPM engine calculates:

- Earliest Start (ES).
- Earliest Finish (EF).
- Latest Start (LS).
- Latest Finish (LF).
- Total Float.
- Free Float.
- Critical Tasks.
- Multiple critical paths.

### Duration input

Every graph Task must have an explicit, nonnegative estimated duration in minutes.
Unknown or missing duration estimates are rejected. The engine does not invent
estimates.

### Dependency calculations

For a dependency from predecessor A to successor B:

| Type | Constraint on successor start |
|---|---|
| finish_to_start | ES(B) >= ES(A) + duration(A) + lag |
| start_to_start | ES(B) >= ES(A) + lag |
| finish_to_finish | ES(B) >= ES(A) + duration(A) - duration(B) + lag |
| start_to_finish | ES(B) >= ES(A) - duration(B) + lag |

These generalized precedence constraints preserve all four dependency types.

### Float

Total Float = LS - ES.

Free Float measures how much a Task can move without delaying any immediate
successor's earliest start, or the overall project completion for a terminal Task.

### Critical path

A Task is critical when Total Float equals zero.

Multiple critical paths are supported. Results are deterministic. Enumeration is
capped at 256 paths to protect against exponential output; the result reports
whether the path list was truncated.

### Impact analysis

Duration increases are recalculated through the graph. The engine reports:

- Directly affected Tasks.
- Downstream Tasks with shifted start or finish times.
- Project duration change.
- Changes in critical Task membership.
- Baseline and adjusted critical path results.

## Property and fuzz tests

`graph_property_test.go` generates deterministic DAGs using multiple seeds and
checks graph invariants independently of fixed hand-authored fixtures.

The generated properties verify:

- Every node appears exactly once in the topological order and layers.
- Every dependency predecessor appears before its successor.
- Every dependency crosses to a later topological layer.
- Reordering graph inputs does not change analysis or CPM results.
- Generated cycles are rejected and the reported cycle path consists of real edges.
- CPM earliest and latest times agree with an independent test calculation.
- Total Float, Free Float and critical Task membership satisfy their definitions.
- Returned critical paths contain only critical Tasks and tight dependency edges.
- All four dependency types and nonnegative lags are exercised.

The Go fuzz target is `FuzzGraphGeneratedDAGInvariants`.

Run the normal property tests:

```powershell
go test -tags sqlite_fts5 -mod=vendor ./internal/intelligence/graph -run '^TestGraphProperties'
```

Run the fuzz target for 30 seconds:

```powershell
go test -tags sqlite_fts5 -mod=vendor ./internal/intelligence/graph -run '^$' -fuzz '^FuzzGraphGeneratedDAGInvariants$' -fuzztime=30s
```

## Synthetic graph benchmarks

`graph_benchmark_test.go` measures graph construction/cycle validation, graph
readiness analysis, Critical Path analysis and duration-impact analysis.

The deterministic synthetic workloads include:

| Workload | Nodes | Edges | Shape |
|---|---:|---:|---|
| Dense DAG | 1,000 | 5,000 | Dense forward-only dependency graph |
| Long chain | 10,000 | 9,999 | Maximum-depth dependency chain |
| Wide parallel | 10,000 | 5,000 | 5,000 independent two-Task branches |

The suite reports `ns/op`, `B/op` and `allocs/op`, with node and edge counts
reported for each workload.

Run all graph benchmarks:

```powershell
go test -tags sqlite_fts5 -mod=vendor ./internal/intelligence/graph -run '^$' -bench '^(BenchmarkGraphBuild|BenchmarkGraphAnalyze|BenchmarkGraphCriticalPath|BenchmarkGraphImpact)$' -benchmem -benchtime=1s
```

The engineering plan's initial hypothesis is graph build/analysis below 100 ms
for 1,000 nodes and 5,000 edges. This is a measurement target, not a guarantee.

Record results from the actual Windows development machine and revise the target
only after measurement. Benchmark results from another machine are not a substitute.

For a CPU and heap profile of graph analysis:

```powershell
go test -tags sqlite_fts5 -mod=vendor ./internal/intelligence/graph -run '^$' -bench '^BenchmarkGraphAnalyze/dense_1000_nodes_5000_edges$' -benchmem -cpuprofile graph_cpu.prof -memprofile graph_heap.prof
```

### Graph read-model cache benchmarks

`internal/intelligence/graph/readmodel/cache_benchmark_test.go` measures the
revision-keyed read-model cache separately from graph construction and analysis:

- Warm cache hit, including defensive snapshot cloning.
- Cold cache lookup miss.
- Cold miss followed by cache population and snapshot cloning.

Each cache workload uses a 1,000-node / 5,000-edge synthetic graph snapshot.

Run the cache benchmarks from the backend directory:

```powershell
go test -tags sqlite_fts5 -mod=vendor ./internal/intelligence/graph/readmodel -run '^$' -bench '^BenchmarkGraphReadModelCache' -benchmem -benchtime=1s
```

## Boundaries

This package does not calculate:

- Calendar dates.
- Working-day calendars.
- Holidays.
- Resource availability.
- Resource leveling.
- Capacity constraints.
- Actual scheduling commitments.

Those belong to Phase 6.
