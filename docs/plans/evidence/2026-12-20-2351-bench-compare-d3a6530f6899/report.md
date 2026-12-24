# Benchmark comparison

- Date: 2026-12-21 00:07 -03
- Base: `d3a6530f6899` · Head: `d3a6530f6899` (uncommitted changes)
- `go version`: go version go1.27.2 darwin/arm64
- Machine: Apple M4 Pro, 8P+4E
- Interleaved rounds: 10 · serial benchmarks: 1 CPU · parallel: 1,4,8 · benchtime: 1s
- Command: `BASE=main COUNT=10 CPUS=1,4,8 BENCHTIME=1s scripts/bench-compare.sh`

```
goos: darwin
goarch: arm64
pkg: github.com/gofhir/validator/v2/pkg/validator
cpu: Apple M4 Pro
                                             │   base.txt    │               head.txt               │
                                             │    sec/op     │    sec/op      vs base               │
ValidatePatientWithData                         118.7µ ± 10%    122.3µ ±  5%       ~ (p=0.529 n=10)
ValidateObservation                             98.03µ ±  4%   100.65µ ±  5%       ~ (p=0.436 n=10)
ValidatorCreation                               730.4m ±  4%    732.6m ±  4%       ~ (p=0.739 n=10)
ValidateRotating                                440.8µ ±  3%    436.1µ ±  8%       ~ (p=0.529 n=10)
ValidatorLiveHeap                               722.2m ±  4%    720.1m ±  7%       ~ (p=0.631 n=10)
ValidateProfiled/patient                        436.9µ ±  6%    425.9µ ± 13%       ~ (p=0.280 n=10)
ValidateProfiled/blood-pressure                 330.5µ ±  5%    330.1µ ±  7%       ~ (p=0.579 n=10)
ValidateProfiled/extension-values               1.866m ±  9%    1.864m ± 10%       ~ (p=0.579 n=10)
ValidateParallel                                34.39µ ±  5%    35.23µ ±  4%       ~ (p=0.971 n=10)
ValidateParallel-4                              10.63µ ±  9%    10.71µ ± 18%       ~ (p=0.469 n=10)
ValidateParallel-8                              6.809µ ± 19%    7.237µ ± 17%       ~ (p=0.105 n=10)
ValidateProfiled/patient-parallel               440.0µ ±  6%    434.7µ ±  6%       ~ (p=0.579 n=10)
ValidateProfiled/patient-parallel-4             136.9µ ±  7%    128.1µ ±  6%       ~ (p=0.089 n=10)
ValidateProfiled/patient-parallel-8            101.16µ ± 16%    90.25µ ± 12%       ~ (p=0.353 n=10)
ValidateProfiled/blood-pressure-parallel        337.0µ ±  4%    329.9µ ±  6%       ~ (p=0.247 n=10)
ValidateProfiled/blood-pressure-parallel-4      103.4µ ±  8%    102.4µ ± 12%       ~ (p=0.631 n=10)
ValidateProfiled/blood-pressure-parallel-8      67.57µ ± 14%    64.54µ ± 13%       ~ (p=0.315 n=10)
ValidateProfiled/extension-values-parallel      1.894m ±  5%    1.876m ±  9%       ~ (p=0.853 n=10)
ValidateProfiled/extension-values-parallel-4    594.4µ ± 10%    570.4µ ±  7%       ~ (p=0.218 n=10)
ValidateProfiled/extension-values-parallel-8    366.9µ ±  9%    388.5µ ± 30%       ~ (p=0.247 n=10)
geomean                                         399.5µ          396.5µ        -0.75%

                                             │   base.txt   │              head.txt               │
                                             │     B/op     │     B/op      vs base               │
ValidatePatientWithData                        87.17Ki ± 0%   86.47Ki ± 0%  -0.81% (p=0.000 n=10)
ValidateObservation                            73.88Ki ± 0%   73.30Ki ± 0%  -0.79% (p=0.000 n=10)
ValidatorCreation                              263.3Mi ± 0%   263.4Mi ± 0%       ~ (p=0.671 n=10)
ValidateRotating                               311.6Ki ± 0%   309.5Ki ± 0%  -0.67% (p=0.000 n=10)
ValidatorLiveHeap                              263.4Mi ± 0%   263.3Mi ± 0%       ~ (p=0.127 n=10)
ValidateProfiled/patient                       360.5Ki ± 0%   358.9Ki ± 0%  -0.45% (p=0.000 n=10)
ValidateProfiled/blood-pressure                255.6Ki ± 0%   254.2Ki ± 0%  -0.53% (p=0.000 n=10)
ValidateProfiled/extension-values              1.552Mi ± 0%   1.546Mi ± 0%  -0.41% (p=0.000 n=10)
ValidateParallel                               26.18Ki ± 0%   26.13Ki ± 0%  -0.18% (p=0.000 n=10)
ValidateParallel-4                             26.14Ki ± 0%   26.09Ki ± 0%  -0.18% (p=0.000 n=10)
ValidateParallel-8                             26.14Ki ± 0%   26.09Ki ± 0%  -0.18% (p=0.000 n=10)
ValidateProfiled/patient-parallel              360.5Ki ± 0%   358.9Ki ± 0%  -0.45% (p=0.000 n=10)
ValidateProfiled/patient-parallel-4            360.5Ki ± 0%   358.9Ki ± 0%  -0.45% (p=0.000 n=10)
ValidateProfiled/patient-parallel-8            360.5Ki ± 0%   358.9Ki ± 0%  -0.45% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel       255.6Ki ± 0%   254.2Ki ± 0%  -0.53% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     255.6Ki ± 0%   254.2Ki ± 0%  -0.53% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-8     255.6Ki ± 0%   254.3Ki ± 0%  -0.53% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel     1.552Mi ± 0%   1.546Mi ± 0%  -0.41% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-4   1.552Mi ± 0%   1.546Mi ± 0%  -0.41% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-8   1.552Mi ± 0%   1.546Mi ± 0%  -0.41% (p=0.000 n=10)
geomean                                        505.8Ki        503.7Ki       -0.42%

                                             │  base.txt   │              head.txt              │
                                             │  allocs/op  │  allocs/op   vs base               │
ValidatePatientWithData                        1.779k ± 0%   1.741k ± 0%  -2.14% (p=0.000 n=10)
ValidateObservation                            1.372k ± 0%   1.342k ± 0%  -2.19% (p=0.000 n=10)
ValidatorCreation                              989.8k ± 0%   989.8k ± 0%       ~ (p=0.339 n=10)
ValidateRotating                               5.563k ± 0%   5.473k ± 0%  -1.62% (p=0.000 n=10)
ValidatorLiveHeap                              989.8k ± 0%   989.8k ± 0%       ~ (p=0.111 n=10)
ValidateProfiled/patient                       6.389k ± 0%   6.301k ± 0%  -1.38% (p=0.000 n=10)
ValidateProfiled/blood-pressure                4.506k ± 0%   4.434k ± 0%  -1.60% (p=0.000 n=10)
ValidateProfiled/extension-values              26.83k ± 0%   26.49k ± 0%  -1.26% (p=0.000 n=10)
ValidateParallel                                408.0 ± 0%    404.0 ± 0%  -0.98% (p=0.000 n=10)
ValidateParallel-4                              408.0 ± 0%    404.0 ± 0%  -0.98% (p=0.000 n=10)
ValidateParallel-8                              408.0 ± 0%    404.0 ± 0%  -0.98% (p=0.000 n=10)
ValidateProfiled/patient-parallel              6.389k ± 0%   6.301k ± 0%  -1.38% (p=0.000 n=10)
ValidateProfiled/patient-parallel-4            6.389k ± 0%   6.301k ± 0%  -1.38% (p=0.000 n=10)
ValidateProfiled/patient-parallel-8            6.389k ± 0%   6.301k ± 0%  -1.38% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel       4.506k ± 0%   4.434k ± 0%  -1.60% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     4.506k ± 0%   4.434k ± 0%  -1.60% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-8     4.506k ± 0%   4.434k ± 0%  -1.60% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel     26.83k ± 0%   26.49k ± 0%  -1.26% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-4   26.83k ± 0%   26.49k ± 0%  -1.26% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-8   26.83k ± 0%   26.49k ± 0%  -1.26% (p=0.000 n=10)
geomean                                        7.505k        7.408k       -1.29%

                 │   base.txt    │            head.txt             │
                 │ first-pass-ms │ first-pass-ms  vs base          │
ValidateRotating     2.216k ± 4%     2.225k ± 5%  ~ (p=0.971 n=10)

                 │  base.txt   │            head.txt             │
                 │  resources  │  resources   vs base            │
ValidateRotating   4.778k ± 0%   4.778k ± 0%  ~ (p=1.000 n=10) ¹
¹ all samples are equal

                  │   base.txt   │            head.txt            │
                  │    live-B    │    live-B     vs base          │
ValidatorLiveHeap   92.95Mi ± 0%   92.95Mi ± 0%  ~ (p=0.544 n=10)
```
