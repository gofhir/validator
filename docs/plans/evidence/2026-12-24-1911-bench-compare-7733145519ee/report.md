# Benchmark comparison

- Date: 2026-12-24 19:30 -03
- Base: `130aabf6cf99` · Head: `7733145519ee`
- `go version`: go version go1.27.2 darwin/arm64
- Machine: Apple M4 Pro, 8P+4E
- Interleaved rounds: 10 · serial benchmarks: 1 CPU · parallel: 1,4,8 · benchtime: 1s
- Command: `BASE=130aabf6 COUNT=10 CPUS=1,4,8 BENCHTIME=1s scripts/bench-compare.sh`

```
goos: darwin
goarch: arm64
pkg: github.com/gofhir/validator/v2/pkg/validator
cpu: Apple M4 Pro
                                             │   base.txt    │               head.txt               │
                                             │    sec/op     │    sec/op      vs base               │
ValidatePatientWithData                        117.7µ ±  21%   118.4µ ±   7%       ~ (p=0.971 n=10)
ValidateObservation                            95.55µ ±  33%   96.01µ ±  11%       ~ (p=0.971 n=10)
ValidatorCreation                              710.0m ± 100%   720.4m ±   9%       ~ (p=0.912 n=10)
ValidateRotating                               432.0µ ±  60%   435.7µ ±  10%       ~ (p=0.631 n=10)
ValidatorLiveHeap                              711.4m ±  85%   709.1m ±  46%       ~ (p=0.912 n=10)
ValidateProfiled/patient                       427.3µ ±  31%   430.4µ ± 110%       ~ (p=0.739 n=10)
ValidateProfiled/blood-pressure                320.7µ ±   8%   328.8µ ±  32%       ~ (p=0.739 n=10)
ValidateProfiled/extension-values              1.813m ±  20%   1.856m ±   8%       ~ (p=0.353 n=10)
ValidateParallel                               34.22µ ±  84%   34.76µ ±  12%       ~ (p=0.631 n=10)
ValidateParallel-4                             10.34µ ±  14%   10.64µ ±  67%       ~ (p=0.739 n=10)
ValidateParallel-8                             6.440µ ± 212%   8.514µ ± 119%       ~ (p=0.481 n=10)
ValidateProfiled/patient-parallel              427.5µ ±  36%   424.8µ ±  85%       ~ (p=1.000 n=10)
ValidateProfiled/patient-parallel-4            128.2µ ±  83%   127.8µ ± 240%       ~ (p=1.000 n=10)
ValidateProfiled/patient-parallel-8            90.23µ ±  86%   89.37µ ± 364%       ~ (p=0.853 n=10)
ValidateProfiled/blood-pressure-parallel       329.5µ ±  38%   321.8µ ± 241%       ~ (p=0.579 n=10)
ValidateProfiled/blood-pressure-parallel-4     95.27µ ±  71%   94.84µ ± 456%       ~ (p=0.912 n=10)
ValidateProfiled/blood-pressure-parallel-8     65.27µ ±  80%   60.74µ ± 458%       ~ (p=0.684 n=10)
ValidateProfiled/extension-values-parallel     1.866m ±  61%   1.849m ± 496%       ~ (p=0.739 n=10)
ValidateProfiled/extension-values-parallel-4   559.0µ ± 106%   563.8µ ± 502%       ~ (p=0.971 n=10)
ValidateProfiled/extension-values-parallel-8   355.8µ ± 206%   369.0µ ± 300%       ~ (p=0.853 n=10)
geomean                                        385.4µ          391.7µ         +1.64%

                                             │   base.txt   │              head.txt               │
                                             │     B/op     │     B/op      vs base               │
ValidatePatientWithData                        86.47Ki ± 0%   86.49Ki ± 0%  +0.03% (p=0.035 n=10)
ValidateObservation                            73.30Ki ± 0%   73.32Ki ± 0%  +0.02% (p=0.017 n=10)
ValidatorCreation                              263.3Mi ± 0%   263.3Mi ± 0%       ~ (p=0.955 n=10)
ValidateRotating                               309.5Ki ± 0%   309.6Ki ± 0%  +0.01% (p=0.000 n=10)
ValidatorLiveHeap                              263.4Mi ± 0%   263.4Mi ± 0%       ~ (p=0.955 n=10)
ValidateProfiled/patient                       358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/blood-pressure                254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/extension-values              1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.001 n=10)
ValidateParallel                               26.13Ki ± 0%   26.15Ki ± 0%  +0.07% (p=0.001 n=10)
ValidateParallel-4                             26.09Ki ± 0%   26.11Ki ± 0%  +0.06% (p=0.002 n=10)
ValidateParallel-8                             26.09Ki ± 0%   26.11Ki ± 0%  +0.06% (p=0.001 n=10)
ValidateProfiled/patient-parallel              358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/patient-parallel-4            358.9Ki ± 0%   358.9Ki ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/patient-parallel-8            358.9Ki ± 0%   358.9Ki ± 0%       ~ (p=0.077 n=10)
ValidateProfiled/blood-pressure-parallel       254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-4     254.2Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.000 n=10)
ValidateProfiled/blood-pressure-parallel-8     254.3Ki ± 0%   254.3Ki ± 0%  +0.01% (p=0.018 n=10)
ValidateProfiled/extension-values-parallel     1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-4   1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.001 n=10)
ValidateProfiled/extension-values-parallel-8   1.546Mi ± 0%   1.546Mi ± 0%  +0.00% (p=0.049 n=10)
geomean                                        503.7Ki        503.8Ki       +0.02%

                                             │  base.txt   │              head.txt              │
                                             │  allocs/op  │  allocs/op   vs base               │
ValidatePatientWithData                        1.741k ± 0%   1.740k ± 0%  -0.06% (p=0.001 n=10)
ValidateObservation                            1.342k ± 0%   1.341k ± 0%  -0.07% (p=0.000 n=10)
ValidatorCreation                              989.8k ± 0%   989.8k ± 0%       ~ (p=0.926 n=10)
ValidateRotating                               5.473k ± 0%   5.472k ± 0%  -0.02% (p=0.000 n=10)
ValidatorLiveHeap                              989.8k ± 0%   989.8k ± 0%       ~ (p=1.000 n=10)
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
ValidateProfiled/extension-values-parallel     26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.001 n=10)
ValidateProfiled/extension-values-parallel-4   26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
ValidateProfiled/extension-values-parallel-8   26.49k ± 0%   26.49k ± 0%  -0.00% (p=0.000 n=10)
geomean                                        7.408k        7.404k       -0.05%

                 │   base.txt    │            head.txt             │
                 │ first-pass-ms │ first-pass-ms  vs base          │
ValidateRotating    2.197k ± 68%     2.212k ± 5%  ~ (p=0.928 n=10)

                 │  base.txt   │            head.txt             │
                 │  resources  │  resources   vs base            │
ValidateRotating   4.778k ± 0%   4.778k ± 0%  ~ (p=1.000 n=10) ¹
¹ all samples are equal

                  │   base.txt   │            head.txt            │
                  │    live-B    │    live-B     vs base          │
ValidatorLiveHeap   92.95Mi ± 0%   92.97Mi ± 0%  ~ (p=0.078 n=10)
```
