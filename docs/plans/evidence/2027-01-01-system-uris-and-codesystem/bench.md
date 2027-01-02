# Increment A: cost

`Validate` in R4, `-benchtime 5x -count 3`, before (`fa530592`) and after, on a shared machine. The first run of the
Patient includes what is built once. Of the other runs:

| Resource | ns/op before | ns/op after | B/op before / after | allocs/op before / after |
|---|---|---|---|---|
| Patient | 80k–94k | 66k–94k | 28.1k–29.0k / 28.3k–29.2k | 432–436 / 435–439 |
| ValueSet, 10000 includes | 132M–138M | 133M–169M | 118.2M / 118.2M | 1997k / 1997k |
| CodeSystem, 50000 concepts with a property | 7.7G–8.8G | 7.5G–8.6G | 1391.6M / 1391.6M | 25248k / 25248k |
| Bundle, 16000 entries with UUIDs | 739M–913M | 784M–1118M | 552.4M / 552.4M | 9536k / 9536k |

On the four inputs above, whose systems and urls are absolute, the rules add about three allocations and 250 B to a
validation where the difference shows (the Patient), and no difference that the large ones show: they walk with the
path stack the other rules use, and build a path only for a value they report. The differences in time are within the
spread of the runs.
