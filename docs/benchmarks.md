# Benchmarks

## Command

```bash
go test -bench=. -benchmem ./internal/top ./internal/httpapi
```

## What Is Measured

- `BenchmarkWindowStoreAdd`: ingestion-side write into the sliding window.
- `BenchmarkWindowStoreSnapshot`: building an effective-count snapshot from the in-memory window.
- `BenchmarkRankerTop`: selecting top-1000 from a large query-count snapshot.
- `BenchmarkTopCacheGet`: hot cached read path used by HTTP.
- `BenchmarkStopListContainsNormalized`: stop-list lookup for an already normalized query.
- `BenchmarkStopListFilterSnapshot`: filtering a snapshot before ranking.
- `BenchmarkHTTPTopSearches`: `GET /v1/top-searches` through `httptest`.

## Local Result

Machine:

```text
goos: darwin
goarch: arm64
cpu: Apple M4
```

Result:

```text
BenchmarkWindowStoreAdd-10                 2455572       489.7 ns/op     268 B/op       6 allocs/op
BenchmarkWindowStoreSnapshot-10               5851      181529 ns/op  215365 B/op     429 allocs/op
BenchmarkRankerTop-10                         1810      653322 ns/op  813445 B/op    1081 allocs/op
BenchmarkTopCacheGet-10                   30985066        39.01 ns/op    240 B/op       1 allocs/op
BenchmarkStopListContainsNormalized-10   162530536         7.779 ns/op     0 B/op       0 allocs/op
BenchmarkStopListFilterSnapshot-10            3481      380411 ns/op  437110 B/op      39 allocs/op
BenchmarkHTTPTopSearches-10                1000000      1032 ns/op     1552 B/op      14 allocs/op
```

## Optional HTTP Load Test

Start the service and run:

```bash
hey -z 30s -c 50 "http://localhost:8080/v1/top-searches?limit=10"
```

`hey` is optional. The Go benchmarks above are the reproducible baseline because they require no external load-testing tool.
