### Benchmark Client

The project includes a custom Go-based benchmark client located in the `benchmark/` directory.

`corebench.go` connects to the server over TCP using RESP2 and executes a collection of benchmark scenarios against supported commands.

The benchmark client supports:
- Configurable number of operations.
- Configurable number of concurrent TCP clients.
- Individual command selection or execution of all available scenarios.
- Per-operation latency measurement.
- Throughput calculation.
- CSV export of benchmark results.

#### Running the Benchmark

Make sure the Redis clone server is running before starting the benchmark.

From the project root:

```bash
go run benchmark/corebench.go
```

This runs all available benchmark scenarios using the default configuration.

#### Configuration Flags

| Flag | Description | Default |
|---|---|---|
| `-addr` | Server TCP address | `127.0.0.1:8080` |
| `-n` | Number of operations per command | `10000` |
| `-c` | Number of concurrent clients | `1` |
| `-timeout` | Connection timeout | `5s` |
| `-commands` | Comma-separated list of commands to benchmark | All scenarios |
| `-csv` | Output CSV file path | `core-benchmark.csv` |

#### Examples

Run all benchmark scenarios with 100,000 operations and 10 concurrent clients:

```bash
go run benchmark/corebench.go -n 100000 -c 10
```

Benchmark only string and hash operations:

```bash
go run benchmark/corebench.go \
    -n 100000 \
    -c 10 \
    -commands HSET,HGET,HDEL,HLEN
```

Benchmark list operations:

```bash
go run benchmark/corebench.go \
    -n 100000 \
    -c 10 \
    -commands LPUSH,RPUSH,LPOP,RPOP,LLEN,LRANGE
```

Specify the CSV output location:

```bash
go run benchmark/corebench.go \
    -n 100000 \
    -c 10 \
    -csv benchmark/core-benchmark.csv
```

#### Benchmark Output

The benchmark client exports the collected results to a CSV file.

The CSV contains command-level performance measurements, including:
- Requests per second.
- Average latency.
- p50 latency.
- p95 latency.
- p99 latency.

The generated CSV can be used for further analysis, visualization, and comparison between benchmark runs.

**Note:** Benchmark results represent client-side measurements. They include network communication and response handling overhead and should not be interpreted as isolated server-side execution performance. Actual server-side measurements may vary.

The benchmark client is intended for evaluating performance under controlled workloads, not for claiming direct equivalence with Redis benchmarks.