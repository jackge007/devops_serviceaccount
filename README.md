# 业务假设
  SA.ExpirationDate 统一时间格式 YYYYMMDD UTC 时区  
  剩余天数向下取整 举例 24-48 小时内过期 剩余天数为 1  
  0值处理 0-24 小时内过期 剩余天数为 0  
  负值处理 已过期不到 24 小时 剩余天数为 -1  
  错误处理: fail-fast后由调用方决定  
  空值零值处理:    
    - 输入:nil   输出: nil , error  //反序列化失败  
    - 输入:[]byte{} 输出: nil,error //反序列化失败  
    - 输入: []byte{data:[]} 输出 []byte{data:[]},nil  

# calculate.go
    思路:   基于 GOLang 标准库 json 实现, 数据反序列化时依赖标准反射实现.  
    好处:   实现简单,容易验证维护,无第三方依赖,适合CLI和小payload等场景.  
    风险:   对超大(比如1MB)数据输入,有栈溢出风险.  

# filter.go
    思路:   使用 jsoniter 与 sync.Pool 降低 GC 压力,实现接收器方便调用和扩展.  
    好处:   可维护性和高性能的均衡实现，结果确定性强.  
    未来:   fail-fast 和 Log exception and continue 两种策略可配置化.  

# stream.go
    思路:   JSON decoder/encoder 流式处理, 大输入数据下“边读边写”，错误处理改为“单条坏数据继续”.  
    好处:   内存友好，超大payload场景,吞度量更稳定.  
    风险:   不适合高频次小输入数据，logger未注入,只考虑data单一顶层字段，其他字段未透传.  

# serviceaccount.go
    思路:   通过标准 io.Reader io.Writer 倒置依赖，finctional options 保留扩展空间，根据payload大小做策略分流.  
    优点:   工程化分层和解耦，契约清晰简单，可包内替换具体实现利于长期维护.  
    风险:   因抽象层增加了理解成本,需优化文档写清楚接口契约，更激进的GoJson库未必值得.  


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