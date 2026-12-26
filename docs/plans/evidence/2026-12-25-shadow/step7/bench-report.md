# Benchmark comparison

- Date: 2026-12-25 15:23 -03
- Base: `4d933b04a104` · Head: `4d933b04a104` (uncommitted changes)
- `go version`: go version go1.27.2 darwin/arm64
- Machine: Apple M4 Pro, 8P+4E
- Interleaved rounds: 6 · serial benchmarks: 1 CPU · parallel: 1,4,8 · benchtime: 1s
- Command: `BASE=4d933b04a104b47e264185d68f47a0a4a9acdac8 COUNT=6 CPUS=1,4,8 BENCHTIME=1s scripts/bench-compare.sh`

```
goos: darwin
goarch: arm64
pkg: github.com/gofhir/validator/v2/pkg/validator
cpu: Apple M4 Pro
                                             │   base.txt   │              head.txt              │
                                             │    sec/op    │    sec/op     vs base              │
ValidatePatientWithData                        117.7µ ±  4%   118.5µ ±  1%       ~ (p=0.310 n=6)
ValidateObservation                            96.53µ ±  4%   95.97µ ±  2%       ~ (p=0.485 n=6)
ValidatorCreation                              714.1m ±  2%   709.2m ±  3%       ~ (p=0.699 n=6)
ValidateRotating                               424.7µ ±  3%   427.6µ ±  3%       ~ (p=0.485 n=6)
ValidatorLiveHeap                              708.4m ±  2%   696.8m ± 37%       ~ (p=0.310 n=6)
ValidateProfiled/patient                       418.2µ ±  3%   423.9µ ±  4%       ~ (p=0.065 n=6)
ValidateProfiled/blood-pressure                323.3µ ±  3%   318.3µ ±  8%       ~ (p=0.818 n=6)
ValidateProfiled/extension-values              1.809m ±  3%   1.824m ±  4%       ~ (p=0.310 n=6)
ValidateParallel                               34.51µ ±  2%   34.74µ ±  2%       ~ (p=0.394 n=6)
ValidateParallel-4                             10.19µ ±  8%   10.36µ ±  3%       ~ (p=0.240 n=6)
ValidateParallel-8                             6.671µ ± 20%   6.753µ ± 21%       ~ (p=0.485 n=6)
ValidateProfiled/patient-parallel              414.5µ ±  4%   425.5µ ±  3%       ~ (p=0.093 n=6)
ValidateProfiled/patient-parallel-4            127.9µ ±  2%   127.7µ ±  5%       ~ (p=0.818 n=6)
ValidateProfiled/patient-parallel-8            84.03µ ± 21%   83.50µ ± 10%       ~ (p=0.937 n=6)
ValidateProfiled/blood-pressure-parallel       317.8µ ±  4%   321.4µ ±  3%       ~ (p=0.240 n=6)
ValidateProfiled/blood-pressure-parallel-4     95.02µ ±  6%   93.85µ ±  6%       ~ (p=0.394 n=6)
ValidateProfiled/blood-pressure-parallel-8     60.86µ ±  8%   60.90µ ±  8%       ~ (p=1.000 n=6)
ValidateProfiled/extension-values-parallel     1.816m ±  6%   1.834m ±  2%       ~ (p=0.310 n=6)
ValidateProfiled/extension-values-parallel-4   550.7µ ±  4%   554.7µ ±  7%       ~ (p=0.589 n=6)
ValidateProfiled/extension-values-parallel-8   366.8µ ± 17%   370.5µ ± 90%       ~ (p=0.394 n=6)
geomean                                        381.2µ         382.6µ        +0.35%

                                             │   base.txt   │              head.txt              │
                                             │     B/op     │     B/op      vs base              │
ValidatePatientWithData                        86.47Ki ± 0%   87.74Ki ± 0%  +1.47% (p=0.002 n=6)
ValidateObservation                            73.30Ki ± 0%   74.57Ki ± 0%  +1.73% (p=0.002 n=6)
ValidatorCreation                              263.4Mi ± 0%   264.2Mi ± 0%  +0.31% (p=0.002 n=6)
ValidateRotating                               309.5Ki ± 0%   314.5Ki ± 0%  +1.61% (p=0.002 n=6)
ValidatorLiveHeap                              263.4Mi ± 0%   264.1Mi ± 0%  +0.29% (p=0.002 n=6)
ValidateProfiled/patient                       358.9Ki ± 0%   364.8Ki ± 0%  +1.67% (p=0.002 n=6)
ValidateProfiled/blood-pressure                254.2Ki ± 0%   255.5Ki ± 0%  +0.50% (p=0.002 n=6)
ValidateProfiled/extension-values              1.546Mi ± 0%   1.586Mi ± 0%  +2.62% (p=0.002 n=6)
ValidateParallel                               26.13Ki ± 0%   26.13Ki ± 0%       ~ (p=1.000 n=6)
ValidateParallel-4                             26.09Ki ± 0%   26.09Ki ± 0%       ~ (p=0.864 n=6)
ValidateParallel-8                             26.09Ki ± 0%   26.09Ki ± 0%       ~ (p=0.242 n=6)
ValidateProfiled/patient-parallel              358.9Ki ± 0%   364.8Ki ± 0%  +1.67% (p=0.002 n=6)
ValidateProfiled/patient-parallel-4            358.9Ki ± 0%   364.8Ki ± 0%  +1.67% (p=0.002 n=6)
ValidateProfiled/patient-parallel-8            358.9Ki ± 0%   364.9Ki ± 0%  +1.67% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel       254.2Ki ± 0%   255.5Ki ± 0%  +0.50% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel-4     254.2Ki ± 0%   255.5Ki ± 0%  +0.50% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel-8     254.3Ki ± 0%   255.5Ki ± 0%  +0.50% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel     1.546Mi ± 0%   1.586Mi ± 0%  +2.62% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-4   1.546Mi ± 0%   1.586Mi ± 0%  +2.62% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-8   1.546Mi ± 0%   1.587Mi ± 0%  +2.62% (p=0.002 n=6)
geomean                                        503.7Ki        509.8Ki       +1.22%

                                             │  base.txt   │              head.txt               │
                                             │  allocs/op  │  allocs/op   vs base                │
ValidatePatientWithData                        1.741k ± 0%   1.761k ± 0%  +1.15% (p=0.002 n=6)
ValidateObservation                            1.342k ± 0%   1.362k ± 0%  +1.49% (p=0.002 n=6)
ValidatorCreation                              989.8k ± 0%   993.5k ± 0%  +0.37% (p=0.002 n=6)
ValidateRotating                               5.473k ± 0%   5.547k ± 0%  +1.35% (p=0.002 n=6)
ValidatorLiveHeap                              989.8k ± 0%   993.5k ± 0%  +0.37% (p=0.002 n=6)
ValidateProfiled/patient                       6.301k ± 0%   6.388k ± 0%  +1.38% (p=0.002 n=6)
ValidateProfiled/blood-pressure                4.434k ± 0%   4.454k ± 0%  +0.45% (p=0.002 n=6)
ValidateProfiled/extension-values              26.49k ± 0%   27.09k ± 0%  +2.24% (p=0.002 n=6)
ValidateParallel                                404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateParallel-4                              404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateParallel-8                              404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/patient-parallel              6.301k ± 0%   6.388k ± 0%  +1.38% (p=0.002 n=6)
ValidateProfiled/patient-parallel-4            6.301k ± 0%   6.388k ± 0%  +1.38% (p=0.002 n=6)
ValidateProfiled/patient-parallel-8            6.301k ± 0%   6.388k ± 0%  +1.38% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel       4.434k ± 0%   4.454k ± 0%  +0.45% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel-4     4.434k ± 0%   4.454k ± 0%  +0.45% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel-8     4.434k ± 0%   4.454k ± 0%  +0.45% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel     26.49k ± 0%   27.09k ± 0%  +2.24% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-4   26.49k ± 0%   27.09k ± 0%  +2.24% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-8   26.49k ± 0%   27.09k ± 0%  +2.24% (p=0.002 n=6)
geomean                                        7.408k        7.486k       +1.05%
¹ all samples are equal

                 │   base.txt    │            head.txt            │
                 │ first-pass-ms │ first-pass-ms  vs base         │
ValidateRotating     2.139k ± 3%     2.170k ± 3%  ~ (p=0.180 n=6)

                 │  base.txt   │            head.txt            │
                 │  resources  │  resources   vs base           │
ValidateRotating   4.778k ± 0%   4.778k ± 0%  ~ (p=1.000 n=6) ¹
¹ all samples are equal

                  │   base.txt   │              head.txt              │
                  │    live-B    │    live-B     vs base              │
ValidatorLiveHeap   92.95Mi ± 0%   93.71Mi ± 0%  +0.81% (p=0.002 n=6)
```
