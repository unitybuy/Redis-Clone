# Redis Clone in Go

A Redis-inspired in-memory key-value database built from scratch using Go. Implements a TCP server, RESP2 protocol, multiple data structures, key expiration, concurrent client handling, and Append-Only File (AOF) persistence.

The goal of this project was to understand how an in-memory database works internally, from handling raw TCP connections to managing data, persistence, and concurrent requests.

## Features

- **TCP Server:** Accepts multiple client connections concurrently using goroutines.
- **RESP2 Protocol:** Parses and serializes Redis Serialization Protocol data.
- **Command Dispatcher:** Centralized command registration, dispatching, and argument validation.
- **Multiple Databases:** Supports 16 logical databases and database selection using `SELECT`.
- **Data Structures:** Strings, hashes, and lists.
- **Lazy Expiration:** Expired keys are checked during access and removed when found expired. No background expiration cycle or active key scanning is performed.
- **AOF Persistence:** Appends write commands to an append-only file and restores database state through replay.
- **Configurable Synchronization:** Supports different AOF synchronization strategies.
- **Graceful Shutdown:** Handles shutdown signals, active client connections, and final persistence synchronization.

## Supported Commands

| Category | Commands |
|---|---|
| Connection | `PING`, `ECHO`, `QUIT`, `INFO`, `SELECT` |
| Generic | `DEL`, `EXISTS`, `TYPE`, `RENAME`, `RENAMENX`, `DBSIZE`, `FLUSHDB`, `FLUSHALL` |
| Strings | `SET`, `GET`, `MSET`, `MGET`, `INCR`, `DECR`, `INCRBY`, `DECRBY` |
| Expiration | `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `PERSIST` |
| Lists | `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LRANGE`, `LINDEX`, `LLEN`, `LSET` |
| Hashes | `HSET`, `HGET`, `HDEL`, `HEXISTS`, `HLEN`, `HGETALL`, `HKEYS`, `HVALS` |

## Architecture

```text
             Redis Client
                  |
                  | TCP Connection
                  v
              TCP Server
                  |
                  v
             RESP2 Parser
                  |
                  v
          Command Dispatcher
                  |
                  v
            Command Handler
                  |
                  v
            Database Engine
                  |
          +-------+--------+
          |                |
          v                v
      Data Store      Lazy Expiration
          |            Check on Access
          |                |
          +-------+--------+
                  |
             Write Operations
                  |
                  v
               AOF Writer
                  |
                  v
          Append-Only File
```

Each client connection is handled independently, allowing multiple clients to interact with the server concurrently.

The database engine manages the in-memory data structures and checks key expiration during access. Expired keys are removed when encountered rather than through a background expiration process.

Write operations are recorded in the AOF file. During startup, the server replays persisted commands to reconstruct the database state.

## Persistence

The project implements Append-Only File persistence.

Instead of periodically storing the entire database, write commands are appended to a file and replayed during startup.

Two synchronization strategies were implemented and compared:

- **Always Sync:** Synchronizes persistence data on every write operation.
- **Periodic Sync:** Synchronizes persistence data periodically, reducing the overhead of frequent disk synchronization.

### AOF Synchronization Benchmark

| Synchronization Policy | SET Throughput |
|---|---:|
| Always Sync | ~650 ops/sec |
| 1-second Periodic Sync | ~80,500 ops/sec |

Periodic synchronization achieved substantially higher client-observed throughput by amortizing disk synchronization overhead.

This comes with a durability trade-off: with periodic synchronization, recently acknowledged writes may be lost if the process or system fails before the next successful sync.

## Benchmarking

This project includes a custom Go benchmark client for measuring
command throughput and latency over TCP.

The benchmark client supports configurable concurrency, operation
counts, command selection, and CSV result export.

For setup instructions, configuration options, and usage examples,
see the [Benchmark Documentation](benchmark/README.md).

Benchmark results are client-side measurements and include network
communication and response handling overhead.

### Benchmark Configuration

| Parameter | Value |
|---|---|
| Operations per command | 100,000 |
| Concurrent clients | 10 |
| Pipeline depth | 1 |
| Protocol | RESP2 |
| Measurement | Client-side throughput and latency |

### Throughput Results

| Command | Throughput (ops/sec) |
|---|---:|
| LLEN | 131,006 |
| HGET | 126,354 |
| HLEN | 120,073 |
| LPOP | 116,047 |
| RPOP | 113,275 |
| HSET | 96,568 |
| RPUSH | 90,355 |
| HDEL | 89,361 |
| LPUSH | 68,087 |

![Command throughput benchmark](docs/redis-benchmark-throughput.png)

### Latency Results

- **p50:** Median latency.
- **p95:** 95% of measured operations completed within this latency.
- **p99:** 99% of measured operations completed within this latency.

![Command latency benchmark](docs/redis-benchmark-latency.png)

### Measurement Disclaimer

**All benchmark results presented here are client-side measurements.**

Throughput and latency are measured by the custom benchmark client, including the effects of TCP communication, request transmission, server processing, and response handling.

These measurements should not be interpreted as isolated server-side execution performance. Actual server-side processing throughput and latency may vary depending on internal execution time, scheduling, network overhead, hardware, operating system, and system load.

The results are specific to the tested environment and configuration. They are not universal performance guarantees.

## Running the Server

### Prerequisites

- Go installed
- Git

### Clone the repository

```bash
git clone https://github.com/unitybuy/Redis-Clone.git
cd Redis-Clone
```

### Run

```bash
go run .
```

The server listens on the configured TCP address.

### Connect using redis-cli

If the server is listening on `127.0.0.1:8080`:

```bash
redis-cli -h 127.0.0.1 -p 8080
```

## Example

```text
127.0.0.1:8080> PING
PONG

127.0.0.1:8080> SET name "Siddharth"
OK

127.0.0.1:8080> GET name
"Siddharth"

127.0.0.1:8080> HSET user name Siddharth age 21
(integer) 2

127.0.0.1:8080> HGET user name
"Siddharth"

127.0.0.1:8080> LPUSH tasks learn-go build-server
(integer) 2

127.0.0.1:8080> LRANGE tasks 0 -1
1) "build-server"
2) "learn-go"
```

## Tech Stack

- **Language:** Go
- **Networking:** TCP
- **Protocol:** RESP2
- **Concurrency:** Goroutines, synchronization primitives, and atomic operations
- **Persistence:** Append-Only File
- **Testing:** Go testing and a custom benchmark client

## What I Learned

- TCP connection handling and network programming.
- Designing and implementing a wire protocol.
- Concurrent request handling and synchronization.
- Implementing in-memory data structures.
- Lazy expiration and time-based operations.
- File I/O, persistence, and recovery.
- Benchmarking and understanding the performance trade-offs of disk synchronization.

## Limitations

This is an educational Redis-inspired implementation, not a production replacement for Redis.

It implements a subset of Redis commands and RESP2 functionality. It does not aim for complete Redis compatibility.

## License

This project is licensed under the MIT License.
See the [LICENSE](LICENSE) file for details.

