# DevOps ServiceAccount

    go version go1.24.9
        # make mod
        # make run

# 业务假设

- `SA.ExpirationDate` 使用 UTC 时区 `YYYYMMDD` 格式。
- 剩余天数按整天向下取整：
  - 24-48 小时内过期 -> `1`
  - 0-24 小时内过期 -> `0`
  - 已过期不足 24 小时 -> `-1`
- 错误策略：
  - `calculate.go` / `filter.go` 采用 fail-fast。
  - `stream.go` 对单条坏数据采用 continue，并将 `RemainingDays` 标记为 `-1`。
- 空输入处理：
  - 输入 `nil` -> 输出 `{"data":[]}`, `nil`
  - 输入 `[]byte{}` -> 输出 `{"data":[]}`, `nil`
  - 输入 `{"data":[]}` -> 输出 `{"data":[]}`, `nil`

# 模块说明

## calculate.go
- 基于 Go 标准库 `encoding/json`。
- 实现简单、依赖少，适合 CLI 和小 payload。

## filter.go
- 使用 `jsoniter` + `sync.Pool`，在性能与可维护性之间平衡。
- 当前策略为 fail-fast，未来可扩展为策略可配置。

## stream.go
- 使用 decoder/encoder 进行流式处理，适配大输入场景。
- 在高吞吐量场景下内存更稳定；当前仅处理顶层 `data` 字段。

## serviceaccount.go
- 基于 `io.Reader` / `io.Writer` 与 functional options 做分层。
- 按 payload 大小在 calculate/filter/stream 三条路径间分流。

# 性能测试 Benchmark

## 测试环境
goos: darwin  
goarch: amd64  
pkg: devops.ai/serviceaccount  
cpu: Intel(R) Core(TM) i7-7567U CPU @ 3.50GHz  

## 测试结果
| 名称                      | 执行次数  | 每次操作耗时    | 每次操作内存分配 | 每次操作分配次数 |
|---------------------------|----------:|----------------:|-----------------:|-----------------:|
| CalcRemainingDays_ManyJSON-4 | 264438    | 4470 ns/op      | 808 B/op         | 19 allocs/op      |
| CalcRemainingDays_LargeJSON-4 | 48      | 22966737 ns/op  | 7591025 B/op     | 50046 allocs/op   |
| FilterList_ManyJSON-4        | 636192    | 1910 ns/op      | 312 B/op         | 16 allocs/op      |
| FilterList_LargeJSON-4       | 136       | 8325580 ns/op   | 2850615 B/op     | 90009 allocs/op   |
| FilterListStream_ManyJSON-4  | 574532    | 1877 ns/op      | 1057 B/op        | 15 allocs/op      |
| FilterListStream_LargeJSON-4 | 138       | 8788811 ns/op   | 3134899 B/op     | 62501 allocs/op   | 