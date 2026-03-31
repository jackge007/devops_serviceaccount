# Assumpution
    SA.ExpirationDate: Unified date format in YYYYMMDD and UTC timezone.  
    Remaining Days (Floor): For example, if it expires within 24–48 hours, the remaining days is 1.  
    Zero-Value Handling: If it expires within 0–24 hours, the remaining days is 0.  
    Negative-Value Handling: If it has been expired for less than 24 hours, the remaining days is -1.  
    Error Handling: Follows a fail-fast approach; the caller decides the subsequent action.  
    nil/Zero Input Handling:  
      - Input: nil $\rightarrow$ Output: nil, error (Deserialization failure)
      - Input: []byte{} $\rightarrow$ Output: nil, error (Deserialization failure)
      - Input: []byte{data:[]} $\rightarrow$ Output: []byte{data:[]}, nil
      
# calculate.go
    Design:   Based on the Go standard library encoding/json; Relies on standard reflection for deserialization.  
    Pros:     Simple implementation, easy to maintain, no third-party dependencies. Fit for CLI and small payloads.  
    TODO:     Potential risk of stack overflow for extremely large data inputs (e.g., >1MB).  
  
# filter.go
    Design:   Use jsoniter and sync.Pool to reduce GC pressure. Receiver is easy to be invoked and extended  
    Pros:     A balanced implementation of maintainability and high performance with deterministic results.
    TODO:     Make the "fail-fast" and "log exception and continue" strategies configurable.  

# stream.go
    Design:   Uses JSON decoder/encoder for streaming; implements "read-while-write" for large data inputs.     
              Error handling is changed to "continue on single bad record."  
    Pros:     Memory-friendly; provides more stable throughput in ultra-large payload scenarios.  
    TODO:     Not suitable for high-frequency small data inputs. Logger is not injected.
              Currently only considers the data top-level field; other fields are not passed through.  

# serviceaccount.go
    Design:   Achieves dependency inversion via standard io.Reader and io.Writer.    
              Uses functional options to allow for future expansion and routes traffic based on payload size.
    Pros:     Professional engineering with clear layering and decoupling. Simple contract.   
              Facilitates long-term maintenance by allowing internal implementation swaps.  
    TODO:     The abstraction layer increases cognitive overhead;   
              Documentation needs optimization to clarify interface contracts. 
              Transitioning to more aggressive libraries like GoJson may not be worth the trade-off.  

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