
# Performance Tests

Place component benchmarks beside the package they measure.

Use this directory for cross-module workloads and representative synthetic datasets.

## Benchmark conventions

- Call b.ReportAllocs().
- Exclude fixture construction from the timed region.
- Use deterministic synthetic data.
- Record workload size and platform.
- Measure before optimizing.
- Do not treat an initial benchmark target as a guaranteed result.

Performance decisions must be based on actual measurements.
