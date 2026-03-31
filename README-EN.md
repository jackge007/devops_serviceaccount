# DevOps ServiceAccount

    go version go1.24.9
        # make mod
        # make run

# Assumptions

- `SA.ExpirationDate` uses UTC `YYYYMMDD` format.
- Remaining days are truncated to full days:
  - Expires in 24-48 hours -> `1`
  - Expires in 0-24 hours -> `0`
  - Expired for less than 24 hours -> `-1`
- Error strategy:
  - `calculate.go` / `filter.go`: fail-fast
  - `stream.go`: continue on single bad record and mark `RemainingDays` as `-1`
- Empty input handling:
  - Input `nil` -> Output `{"data":[]}`, `nil`
  - Input `[]byte{}` -> Output `{"data":[]}`, `nil`
  - Input `{"data":[]}` -> Output `{"data":[]}`, `nil`

# Module Notes

## calculate.go
- Based on the Go standard library `encoding/json`.
- Simple and dependency-light, suitable for CLI and small payloads.

## filter.go
- Uses `jsoniter` and `sync.Pool` to reduce GC pressure.
- Current strategy is fail-fast; strategy configuration can be added later.

## stream.go
- Uses decoder/encoder streaming for large payloads.
- More memory-stable for high-throughput scenarios; currently only processes top-level `data`.

## serviceaccount.go
- Uses `io.Reader` / `io.Writer` abstraction and functional options.
- Routes traffic across calculate/filter/stream based on payload size.

# Benchmark

## Test Env
goos: darwin  
goarch: amd64  
pkg: devops.ai/serviceaccount  
cpu: Intel(R) Core(TM) i7-7567U CPU @ 3.50GHz  

## Test Result
| Name         | operation  | nanoseconds     | bytes allocated | number of heap allocations|
|---------------------------|----------:|----------------:|-----------------:|-----------------:|
| CalcRemainingDays_ManyJSON-4 | 264438    | 4470 ns/op      | 808 B/op         | 19 allocs/op      |
| CalcRemainingDays_LargeJSON-4 | 48      | 22966737 ns/op  | 7591025 B/op     | 50046 allocs/op   |
| FilterList_ManyJSON-4        | 636192    | 1910 ns/op      | 312 B/op         | 16 allocs/op      |
| FilterList_LargeJSON-4       | 136       | 8325580 ns/op   | 2850615 B/op     | 90009 allocs/op   |
| FilterListStream_ManyJSON-4  | 574532    | 1877 ns/op      | 1057 B/op        | 15 allocs/op      |
| FilterListStream_LargeJSON-4 | 138       | 8788811 ns/op   | 3134899 B/op     | 62501 allocs/op   | 