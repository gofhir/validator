round 1/6
round 2/6
round 3/6
round 4/6
round 5/6
round 6/6
# Benchmark comparison

- Date: 2026-12-25 15:49 -03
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
                                             │    base.txt    │               head.txt               │
                                             │     sec/op     │     sec/op      vs base              │
ValidatePatientWithData                         121.7µ ± 345%    122.0µ ±  22%       ~ (p=1.000 n=6)
ValidateObservation                            103.97µ ±  46%    97.58µ ± 162%       ~ (p=0.937 n=6)
ValidatorCreation                               731.3m ±  42%    723.7m ±  65%       ~ (p=0.937 n=6)
ValidateRotating                                456.4µ ±  19%    447.0µ ±   6%       ~ (p=0.310 n=6)
ValidatorLiveHeap                               726.8m ±  29%    723.2m ±   7%       ~ (p=1.000 n=6)
ValidateProfiled/patient                        455.2µ ±   9%    436.4µ ±  20%       ~ (p=0.485 n=6)
ValidateProfiled/blood-pressure                 341.4µ ± 103%    335.4µ ±   3%       ~ (p=0.093 n=6)
ValidateProfiled/extension-values               2.009m ±  96%    1.908m ±   4%  -5.02% (p=0.041 n=6)
ValidateParallel                                35.32µ ± 272%    35.16µ ±  14%       ~ (p=0.485 n=6)
ValidateParallel-4                              11.86µ ± 191%    10.96µ ±  47%       ~ (p=0.310 n=6)
ValidateParallel-8                              8.350µ ± 128%    9.455µ ±  70%       ~ (p=0.818 n=6)
ValidateProfiled/patient-parallel               440.2µ ±   7%    448.2µ ±   9%       ~ (p=0.394 n=6)
ValidateProfiled/patient-parallel-4             141.5µ ±  22%    140.4µ ±  21%       ~ (p=0.937 n=6)
ValidateProfiled/patient-parallel-8             99.09µ ±  29%   102.48µ ±  19%       ~ (p=0.699 n=6)
ValidateProfiled/blood-pressure-parallel        334.4µ ±  12%    350.2µ ±  11%       ~ (p=0.394 n=6)
ValidateProfiled/blood-pressure-parallel-4      100.8µ ±  25%    101.9µ ±  16%       ~ (p=0.818 n=6)
ValidateProfiled/blood-pressure-parallel-8      72.59µ ±  49%    81.51µ ±  25%       ~ (p=0.394 n=6)
ValidateProfiled/extension-values-parallel      1.881m ±   7%    1.924m ±  16%       ~ (p=0.240 n=6)
ValidateProfiled/extension-values-parallel-4    603.1µ ±  55%    610.2µ ± 351%       ~ (p=0.937 n=6)
ValidateProfiled/extension-values-parallel-8    554.2µ ±  36%    440.8µ ±  83%       ~ (p=0.394 n=6)
geomean                                         421.8µ           418.8µ         -0.72%

                                             │   base.txt   │               head.txt               │
                                             │     B/op     │     B/op      vs base                │
ValidatePatientWithData                        86.48Ki ± 0%   86.47Ki ± 0%       ~ (p=0.699 n=6)
ValidateObservation                            73.31Ki ± 0%   73.31Ki ± 0%       ~ (p=0.810 n=6)
ValidatorCreation                              263.4Mi ± 0%   264.1Mi ± 0%  +0.28% (p=0.002 n=6)
ValidateRotating                               309.5Ki ± 0%   309.7Ki ± 2%  +0.05% (p=0.013 n=6)
ValidatorLiveHeap                              263.4Mi ± 0%   264.2Mi ± 0%  +0.29% (p=0.002 n=6)
ValidateProfiled/patient                       358.9Ki ± 0%   359.4Ki ± 0%  +0.15% (p=0.002 n=6)
ValidateProfiled/blood-pressure                254.2Ki ± 0%   254.2Ki ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/extension-values              1.546Mi ± 0%   1.550Mi ± 0%  +0.27% (p=0.002 n=6)
ValidateParallel                               26.14Ki ± 1%   26.13Ki ± 0%       ~ (p=0.418 n=6)
ValidateParallel-4                             26.09Ki ± 0%   26.09Ki ± 0%       ~ (p=0.861 n=6)
ValidateParallel-8                             26.09Ki ± 0%   26.09Ki ± 0%       ~ (p=1.000 n=6)
ValidateProfiled/patient-parallel              358.9Ki ± 0%   359.4Ki ± 0%  +0.15% (p=0.002 n=6)
ValidateProfiled/patient-parallel-4            358.9Ki ± 0%   359.4Ki ± 0%  +0.15% (p=0.002 n=6)
ValidateProfiled/patient-parallel-8            358.9Ki ± 0%   359.4Ki ± 0%  +0.15% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel       254.2Ki ± 0%   254.2Ki ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/blood-pressure-parallel-4     254.2Ki ± 0%   254.2Ki ± 0%       ~ (p=0.563 n=6)
ValidateProfiled/blood-pressure-parallel-8     254.3Ki ± 0%   254.3Ki ± 0%       ~ (p=0.444 n=6)
ValidateProfiled/extension-values-parallel     1.546Mi ± 0%   1.550Mi ± 0%  +0.27% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-4   1.546Mi ± 0%   1.550Mi ± 0%  +0.27% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-8   1.546Mi ± 0%   1.550Mi ± 0%  +0.27% (p=0.002 n=6)
geomean                                        503.7Ki        504.3Ki       +0.12%
¹ all samples are equal

                                             │  base.txt   │              head.txt               │
                                             │  allocs/op  │  allocs/op   vs base                │
ValidatePatientWithData                        1.741k ± 0%   1.741k ± 0%       ~ (p=1.000 n=6)
ValidateObservation                            1.342k ± 0%   1.342k ± 0%       ~ (p=1.000 n=6)
ValidatorCreation                              989.8k ± 0%   993.5k ± 0%  +0.37% (p=0.002 n=6)
ValidateRotating                               5.473k ± 0%   5.475k ± 2%  +0.04% (p=0.013 n=6)
ValidatorLiveHeap                              989.8k ± 0%   993.5k ± 0%  +0.37% (p=0.002 n=6)
ValidateProfiled/patient                       6.301k ± 0%   6.308k ± 0%  +0.11% (p=0.002 n=6)
ValidateProfiled/blood-pressure                4.434k ± 0%   4.434k ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/extension-values              26.49k ± 0%   26.55k ± 0%  +0.20% (p=0.002 n=6)
ValidateParallel                                404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateParallel-4                              404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateParallel-8                              404.0 ± 0%    404.0 ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/patient-parallel              6.301k ± 0%   6.308k ± 0%  +0.11% (p=0.002 n=6)
ValidateProfiled/patient-parallel-4            6.301k ± 0%   6.308k ± 0%  +0.11% (p=0.002 n=6)
ValidateProfiled/patient-parallel-8            6.301k ± 0%   6.308k ± 0%  +0.11% (p=0.002 n=6)
ValidateProfiled/blood-pressure-parallel       4.434k ± 0%   4.434k ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/blood-pressure-parallel-4     4.434k ± 0%   4.434k ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/blood-pressure-parallel-8     4.434k ± 0%   4.434k ± 0%       ~ (p=1.000 n=6) ¹
ValidateProfiled/extension-values-parallel     26.49k ± 0%   26.55k ± 0%  +0.20% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-4   26.49k ± 0%   26.55k ± 0%  +0.20% (p=0.002 n=6)
ValidateProfiled/extension-values-parallel-8   26.49k ± 0%   26.55k ± 0%  +0.20% (p=0.002 n=6)
geomean                                        7.408k        7.416k       +0.10%
¹ all samples are equal

                 │   base.txt    │            head.txt            │
                 │ first-pass-ms │ first-pass-ms  vs base         │
ValidateRotating     2.276k ± 9%     2.309k ± 5%  ~ (p=0.900 n=6)

                 │  base.txt   │            head.txt            │
                 │  resources  │  resources   vs base           │
ValidateRotating   4.778k ± 0%   4.778k ± 0%  ~ (p=1.000 n=6) ¹
¹ all samples are equal

                  │   base.txt   │              head.txt              │
                  │    live-B    │    live-B     vs base              │
ValidatorLiveHeap   92.95Mi ± 0%   93.71Mi ± 0%  +0.81% (p=0.002 n=6)
```
done
