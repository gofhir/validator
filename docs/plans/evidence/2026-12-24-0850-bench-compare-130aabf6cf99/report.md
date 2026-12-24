# Benchmark comparison

- Date: 2026-12-24 09:07 -03
- Base: `130aabf6cf99` · Head: `130aabf6cf99` (uncommitted changes)
- `go version`: go version go1.27.2 darwin/arm64
- Machine: Apple M4 Pro, 8P+4E
- Interleaved rounds: 10 · serial benchmarks: 1 CPU · parallel: 1,4,8 · benchtime: 1s
- Command: `BASE=130aabf6 COUNT=10 CPUS=1,4,8 BENCHTIME=1s scripts/bench-compare.sh`

```
goos: darwin
goarch: arm64
pkg: github.com/gofhir/validator/v2/pkg/validator
cpu: Apple M4 Pro
                                             │   base.txt   │              head.txt               │
                                             │    sec/op    │    sec/op     vs base               │
ValidatePatientWithData                        121.5µ ±  4%   118.8µ ±  9%       ~ (p=0.796 n=10)
ValidateObservation                            97.56µ ±  6%   97.84µ ±  4%       ~ (p=0.631 n=10)
ValidatorCreation                              720.1m ±  6%   726.9m ±  6%       ~ (p=0.529 n=10)
ValidateRotating                               439.7µ ± 15%   441.6µ ±  5%       ~ (p=1.000 n=10)
ValidatorLiveHeap                              733.9m ± 42%   745.6m ±  5%       ~ (p=1.000 n=10)
ValidateProfiled/patient                       447.1µ ± 13%   484.9µ ± 33%       ~ (p=0.218 n=10)
ValidateProfiled/blood-pressure                341.4µ ±  8%   359.4µ ± 11%       ~ (p=0.529 n=10)
ValidateProfiled/extension-values              1.913m ± 20%   1.998m ± 16%       ~ (p=0.739 n=10)
ValidateParallel                               34.90µ ±  8%   37.37µ ± 19%       ~ (p=0.123 n=10)
ValidateParallel-4                             10.43µ ± 25%   13.61µ ± 25%       ~ (p=0.165 n=10)
ValidateParallel-8                             7.828µ ± 33%   9.107µ ± 53%       ~ (p=0.481 n=10)
ValidateProfiled/patient-parallel              432.6µ ±  6%   474.8µ ± 10%       ~ (p=0.063 n=10)
ValidateProfiled/patient-parallel-4            127.5µ ± 43%   152.4µ ± 26%       ~ (p=0.052 n=10)
ValidateProfiled/patient-parallel-8            102.1µ ± 18%   116.5µ ± 43%       ~ (p=0.579 n=10)
ValidateProfiled/blood-pressure-parallel       329.9µ ±  6%   331.0µ ± 36%       ~ (p=1.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     101.1µ ±  9%   107.2µ ± 56%       ~ (p=0.436 n=10)
ValidateProfiled/blood-pressure-parallel-8     75.93µ ± 35%   76.89µ ± 52%       ~ (p=0.481 n=10)
ValidateProfiled/extension-values-parallel     1.896m ±  8%   1.955m ± 19%       ~ (p=0.393 n=10)
ValidateProfiled/extension-values-parallel-4   570.0µ ± 18%   614.8µ ± 12%       ~ (p=0.631 n=10)
ValidateProfiled/extension-values-parallel-8   419.6µ ± 29%   419.7µ ± 37%       ~ (p=0.912 n=10)
geomean                                        406.0µ         432.3µ        +6.48%

                                             │   base.txt   │              head.txt               │
                                             │     B/op     │     B/op      vs base               │
ValidatePatientWithData                        86.48Ki ± 0%   86.48Ki ± 0%       ~ (p=0.403 n=10)
ValidateObservation                            73.31Ki ± 0%   73.32Ki ± 0%  +0.03% (p=0.006 n=10)
ValidatorCreation                              263.4Mi ± 0%   263.3Mi ± 0%       ~ (p=0.402 n=10)
ValidateRotating                               309.5Ki ± 0%   309.6Ki ± 0%  +0.01% (p=0.001 n=10)
ValidatorLiveHeap                              263.4Mi ± 0%   263.4Mi ± 0%       ~ (p=0.897 n=10)
ValidateProfiled/patient                       358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/blood-pressure                254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/extension-values              1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.000 n=10)
ValidateParallel                               26.13Ki ± 0%   26.15Ki ± 0%  +0.07% (p=0.000 n=10)
ValidateParallel-4                             26.09Ki ± 0%   26.11Ki ± 0%  +0.07% (p=0.000 n=10)
ValidateParallel-8                             26.09Ki ± 0%   26.11Ki ± 0%  +0.06% (p=0.000 n=10)
ValidateProfiled/patient-parallel              358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/patient-parallel-4            358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/patient-parallel-8            358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.017 n=10)
ValidateProfiled/blood-pressure-parallel       254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-8     254.3Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.001 n=10)
ValidateProfiled/extension-values-parallel     1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-4   1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-8   1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.000 n=10)
geomean                                        503.7Ki        503.8Ki       +0.01%

                                             │  base.txt   │              head.txt              │
                                             │  allocs/op  │  allocs/op   vs base               │
ValidatePatientWithData                        1.741k ± 0%   1.740k ± 0%  -0.06% (p=0.000 n=10)
ValidateObservation                            1.342k ± 0%   1.341k ± 0%  -0.07% (p=0.002 n=10)
ValidatorCreation                              989.8k ± 0%   989.8k ± 0%       ~ (p=0.614 n=10)
ValidateRotating                               5.473k ± 0%   5.472k ± 0%  -0.02% (p=0.000 n=10)
ValidatorLiveHeap                              989.8k ± 0%   989.8k ± 0%       ~ (p=0.748 n=10)
ValidateProfiled/patient                       6.301k ± 0%   6.300k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/blood-pressure                4.434k ± 0%   4.433k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/extension-values              26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
ValidateParallel                                404.0 ± 0%    403.0 ± 0%  -0.25% (p=0.000 n=10)
ValidateParallel-4                              404.0 ± 0%    403.0 ± 0%  -0.25% (p=0.000 n=10)
ValidateParallel-8                              404.0 ± 0%    403.0 ± 0%  -0.25% (p=0.000 n=10)
ValidateProfiled/patient-parallel              6.301k ± 0%   6.300k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/patient-parallel-4            6.301k ± 0%   6.300k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/patient-parallel-8            6.301k ± 0%   6.300k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel       4.434k ± 0%   4.433k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     4.434k ± 0%   4.433k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-8     4.434k ± 0%   4.433k ± 0%  -0.02% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel     26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-4   26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-8   26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
geomean                                        7.408k        7.404k       -0.05%

                 │   base.txt    │            head.txt             │
                 │ first-pass-ms │ first-pass-ms  vs base          │
ValidateRotating    2.201k ± 25%     2.213k ± 8%  ~ (p=0.912 n=10)

                 │  base.txt   │            head.txt             │
                 │  resources  │  resources   vs base            │
ValidateRotating   4.778k ± 0%   4.778k ± 0%  ~ (p=1.000 n=10) ¹
¹ all samples are equal

                  │   base.txt   │            head.txt            │
                  │    live-B    │    live-B     vs base          │
ValidatorLiveHeap   92.95Mi ± 0%   92.95Mi ± 0%  ~ (p=0.500 n=10)
```
