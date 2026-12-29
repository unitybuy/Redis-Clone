// corebench is a small RESP2 benchmark client for the Redis clone.
// It deliberately uses one request/response per operation (pipeline depth 1).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type response struct {
	kind    byte
	line    string
	bulk    []byte
	integer int64
	array   []response
}
type client struct {
	conn net.Conn
	r    *bufio.Reader
	w    *bufio.Writer
}

func dial(addr string, timeout time.Duration) (*client, error) {
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	return &client{conn: c, r: bufio.NewReader(c), w: bufio.NewWriter(c)}, nil
}
func (c *client) close() { _ = c.conn.Close() }
func (c *client) command(args ...string) (response, error) {
	if _, err := fmt.Fprintf(c.w, "*%d\r\n", len(args)); err != nil {
		return response{}, err
	}
	for _, a := range args {
		if _, err := fmt.Fprintf(c.w, "$%d\r\n", len(a)); err != nil {
			return response{}, err
		}
		if _, err := c.w.WriteString(a); err != nil {
			return response{}, err
		}
		if _, err := c.w.WriteString("\r\n"); err != nil {
			return response{}, err
		}
	}
	if err := c.w.Flush(); err != nil {
		return response{}, err
	}
	return readResponse(c.r)
}
func readLine(r *bufio.Reader) (string, error) {
	b, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(b) < 2 || b[len(b)-2:] != "\r\n" {
		return "", fmt.Errorf("malformed RESP line %q", b)
	}
	return b[:len(b)-2], nil
}
func readResponse(r *bufio.Reader) (response, error) {
	p, err := r.ReadByte()
	if err != nil {
		return response{}, err
	}
	s, err := readLine(r)
	if err != nil {
		return response{}, err
	}
	x := response{kind: p, line: s}
	switch p {
	case '+':
		return x, nil
	case '-':
		return x, fmt.Errorf("server error: %s", s)
	case ':':
		x.integer, err = strconv.ParseInt(s, 10, 64)
		return x, err
	case '$':
		n, e := strconv.Atoi(s)
		if e != nil {
			return x, e
		}
		if n == -1 {
			return x, nil
		}
		if n < 0 {
			return x, fmt.Errorf("invalid bulk length %d", n)
		}
		x.bulk = make([]byte, n+2)
		if _, err = io.ReadFull(r, x.bulk); err != nil {
			return x, err
		}
		if string(x.bulk[n:]) != "\r\n" {
			return x, fmt.Errorf("invalid bulk terminator")
		}
		x.bulk = x.bulk[:n]
		return x, nil
	case '*':
		n, e := strconv.Atoi(s)
		if e != nil {
			return x, e
		}
		if n == -1 {
			return x, nil
		}
		if n < 0 {
			return x, fmt.Errorf("invalid array length %d", n)
		}
		x.array = make([]response, n)
		for i := range x.array {
			x.array[i], err = readResponse(r)
			if err != nil {
				return x, err
			}
		}
		return x, nil
	default:
		return x, fmt.Errorf("unknown RESP prefix %q", p)
	}
}

type scenario struct {
	name  string
	setup func(*client, string, int) error
	run   func(*client, string, int) error
}

func expect(c *client, args ...string) error { _, err := c.command(args...); return err }
func key(prefix string, i int) string        { return prefix + ":" + strconv.Itoa(i) }
func makeScenarios() []scenario {
	return []scenario{

		{name: "PING", run: func(c *client, p string, i int) error { return expect(c, "PING") }},
		{name: "ECHO", run: func(c *client, p string, i int) error { return expect(c, "ECHO", "benchmark-payload") }},
		{name: "SET", run: func(c *client, p string, i int) error { return expect(c, "SET", key(p, i), "value-1234567890") }},
		{name: "GET", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "value-1234567890"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "GET", key(p, i)) }},
		{name: "DEL", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "v"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "DEL", key(p, i)) }},
		{name: "EXISTS", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "v"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "EXISTS", key(p, i)) }},
		{name: "MSET", run: func(c *client, p string, i int) error {
			return expect(c, "MSET", key(p, i), "a", key(p, i)+":b", "b", key(p, i)+":c", "c")
		}},
		{name: "MGET",setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if err := expect(c,"MSET",key(p, i), "value1",key(p, i)+":b", "value2",key(p, i)+":c", "value3",); err != nil {
					return err
				}
			}
			return nil
		},run: func(c *client, p string, i int) error {
			return expect(c,"MGET",key(p, i),key(p, i)+":b",key(p, i)+":c",)
		},
		},
		{name: "INCR", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "0") }, run: func(c *client, p string, i int) error { return expect(c, "INCR", key(p, 0)) }},
		{name: "DECR", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "0") }, run: func(c *client, p string, i int) error { return expect(c, "DECR", key(p, 0)) }},
		{name: "INCRBY", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "0") }, run: func(c *client, p string, i int) error { return expect(c, "INCRBY", key(p, 0), "5") }},
		{name: "DECRBY", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "0") }, run: func(c *client, p string, i int) error { return expect(c, "DECRBY", key(p, 0), "5") }},
		{name: "TYPE", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "v") }, run: func(c *client, p string, i int) error { return expect(c, "TYPE", key(p, 0)) }},
		{name: "RENAME", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "v"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "RENAME", key(p, i), key(p, i)+":renamed") }},
		{name: "RENAMENX", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "v"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "RENAMENX", key(p, i), key(p, i)+":renamed") }},
		{name: "DBSIZE", run: func(c *client, p string, i int) error { return expect(c, "DBSIZE") }},
		{name: "EXPIRE", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "v") }, run: func(c *client, p string, i int) error { return expect(c, "EXPIRE", key(p, 0), "3600") }},
		{name: "PEXPIRE", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "v") }, run: func(c *client, p string, i int) error { return expect(c, "PEXPIRE", key(p, 0), "3600000") }},
		{name: "TTL", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "v", "EX", "3600") }, run: func(c *client, p string, i int) error { return expect(c, "TTL", key(p, 0)) }},
		{name: "PTTL", setup: func(c *client, p string, n int) error { return expect(c, "SET", key(p, 0), "v", "PX", "3600000") }, run: func(c *client, p string, i int) error { return expect(c, "PTTL", key(p, 0)) }},
		{name: "PERSIST", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "SET", key(p, i), "v", "EX", "3600"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "PERSIST", key(p, i)) }},
		{name: "LPUSH", run: func(c *client, p string, i int) error { return expect(c, "LPUSH", key(p, i), "one", "two", "three") }},
		{name: "RPUSH", run: func(c *client, p string, i int) error { return expect(c, "RPUSH", key(p, i), "one", "two", "three") }},
		{name: "LLEN", setup: func(c *client, p string, n int) error { return expect(c, "RPUSH", key(p, 0), "a", "b", "c") }, run: func(c *client, p string, i int) error { return expect(c, "LLEN", key(p, 0)) }},
		{name: "LRANGE", setup: func(c *client, p string, n int) error { return expect(c, "RPUSH", key(p, 0), "a", "b", "c", "d", "e") }, run: func(c *client, p string, i int) error { return expect(c, "LRANGE", key(p, 0), "0", "-1") }},
		{name: "LINDEX", setup: func(c *client, p string, n int) error { return expect(c, "RPUSH", key(p, 0), "a", "b", "c") }, run: func(c *client, p string, i int) error { return expect(c, "LINDEX", key(p, 0), "1") }},
		{name: "LPOP", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "RPUSH", key(p, i), "x"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "LPOP", key(p, i)) }},
		{name: "RPOP", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "RPUSH", key(p, i), "x"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "RPOP", key(p, i)) }},
		{name: "LSET", setup: func(c *client, p string, n int) error { return expect(c, "RPUSH", key(p, 0), "a", "b", "c") }, run: func(c *client, p string, i int) error { return expect(c, "LSET", key(p, 0), "1", "changed") }},
		{name: "HSET", run: func(c *client, p string, i int) error {
			return expect(c, "HSET", key(p, i), "field", "value", "field2", "value2")
		}},
		{name: "HGET", setup: func(c *client, p string, n int) error { return expect(c, "HSET", key(p, 0), "field", "value") }, run: func(c *client, p string, i int) error { return expect(c, "HGET", key(p, 0), "field") }},
		{name: "HDEL", setup: func(c *client, p string, n int) error {
			for i := 0; i < n; i++ {
				if e := expect(c, "HSET", key(p, i), "field", "value"); e != nil {
					return e
				}
			}
			return nil
		}, run: func(c *client, p string, i int) error { return expect(c, "HDEL", key(p, i), "field") }},
		{name: "HEXISTS", setup: func(c *client, p string, n int) error { return expect(c, "HSET", key(p, 0), "field", "value") }, run: func(c *client, p string, i int) error { return expect(c, "HEXISTS", key(p, 0), "field") }},
		{name: "HLEN", setup: func(c *client, p string, n int) error { return expect(c, "HSET", key(p, 0), "f1", "v1", "f2", "v2") }, run: func(c *client, p string, i int) error { return expect(c, "HLEN", key(p, 0)) }},
		{name: "HGETALL", setup: func(c *client, p string, n int) error {
			return expect(c, "HSET", key(p, 0), "f1", "v1", "f2", "v2", "f3", "v3")
		}, run: func(c *client, p string, i int) error { return expect(c, "HGETALL", key(p, 0)) }},
		{name: "HKEYS", setup: func(c *client, p string, n int) error {
			return expect(c, "HSET", key(p, 0), "f1", "v1", "f2", "v2", "f3", "v3")
		}, run: func(c *client, p string, i int) error { return expect(c, "HKEYS", key(p, 0)) }},
		{name: "HVALS", setup: func(c *client, p string, n int) error {
			return expect(c, "HSET", key(p, 0), "f1", "v1", "f2", "v2", "f3", "v3")
		}, run: func(c *client, p string, i int) error { return expect(c, "HVALS", key(p, 0)) }},
	}
}

type result struct {
	name    string
	ops     int
	elapsed time.Duration
	lat     []time.Duration
	err     error
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1)*p + 0.999999)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
func runScenario(addr string, timeout time.Duration, s scenario, total, concurrency int, prefix string) result {
	res := result{name: s.name, ops: total}
	if concurrency > total {
		concurrency = total
	}
	if concurrency < 1 {
		concurrency = 1
	}
	var wg sync.WaitGroup
	ready := make(chan error, concurrency)
	start := make(chan struct{})
	all := make(chan []time.Duration, concurrency)
	base := total / concurrency
	rem := total % concurrency
	for worker := 0; worker < concurrency; worker++ {
		count := base
		if worker < rem {
			count++
		}
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, e := dial(addr, timeout)
			if e != nil {
				ready <- e
				return
			}
			defer c.close()
			if _, e = c.command("SELECT", "15"); e != nil {
				ready <- fmt.Errorf("SELECT 15: %w", e)
				return
			}
			wp := fmt.Sprintf("%s:%d", prefix, worker)
			if s.setup != nil {
				if e = s.setup(c, wp, count); e != nil {
					ready <- fmt.Errorf("setup %s worker %d: %w", s.name, worker, e)
					return
				}
			}
			ready <- nil
			<-start
			lats := make([]time.Duration, 0, count)
			for i := 0; i < count; i++ {
				t := time.Now()
				e = s.run(c, wp, i)
				d := time.Since(t)
				if e != nil {
					all <- nil
					return
				}
				lats = append(lats, d)
			}
			all <- lats
		}()
	}
	var setupErr error
	for i := 0; i < concurrency; i++ {
		if e := <-ready; e != nil && setupErr == nil {
			setupErr = e
		}
	}
	if setupErr != nil {
		close(start)
		wg.Wait()
		res.err = setupErr
		return res
	}
	t0 := time.Now()
	close(start)
	wg.Wait()
	res.elapsed = time.Since(t0)
	for i := 0; i < concurrency; i++ {
		ls := <-all
		if ls == nil {
			res.err = fmt.Errorf("%s: worker failed (see server output)", s.name)
		} else {
			res.lat = append(res.lat, ls...)
		}
	}
	if res.err == nil && len(res.lat) != total {
		res.err = fmt.Errorf("%s: collected %d/%d operations", s.name, len(res.lat), total)
	}
	return res
}
func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "server address")
	n := flag.Int("n", 10000, "operations per command")
	c := flag.Int("c", 1, "parallel TCP clients")
	timeout := flag.Duration("timeout", 5*time.Second, "connection timeout")
	filter := flag.String("commands", "", "comma-separated command names; empty runs all scenarios")
	csvPath := flag.String("csv", "core-benchmark.csv", "CSV output path; empty disables CSV")
	flag.Parse()
	if *n < 1 || *c < 1 {
		fmt.Fprintln(os.Stderr, "-n and -c must be positive")
		os.Exit(2)
	}
	selected := map[string]bool{}
	if strings.TrimSpace(*filter) != "" {
		for _, v := range strings.Split(*filter, ",") {
			selected[strings.ToUpper(strings.TrimSpace(v))] = true
		}
	}
	scenarios := makeScenarios()
	var results []result
	fmt.Printf("Core benchmark: %s | operations/command=%d | clients=%d | pipeline=1\n", *addr, *n, *c)
	for _, s := range scenarios {
		if len(selected) > 0 && !selected[s.name] {
			continue
		}
		prefix := fmt.Sprintf("cb_%d_%s", time.Now().UnixNano(), strings.ToLower(s.name))
		r := runScenario(*addr, *timeout, s, *n, *c, prefix)
		results = append(results, r)
		if r.err != nil {
			fmt.Printf("%-10s ERROR: %v\n", r.name, r.err)
			continue
		}
		sort.Slice(r.lat, func(i, j int) bool { return r.lat[i] < r.lat[j] })
		secs := r.elapsed.Seconds()
		rps := float64(r.ops) / secs
		fmt.Printf("%-10s %10.0f ops/s | avg %8.3f ms | p50 %8.3f ms | p95 %8.3f ms | p99 %8.3f ms | max %8.3f ms\n", r.name, rps, avg(r.lat).Seconds()*1000, percentile(r.lat, .50).Seconds()*1000, percentile(r.lat, .95).Seconds()*1000, percentile(r.lat, .99).Seconds()*1000, r.lat[len(r.lat)-1].Seconds()*1000)
	}
	if *csvPath != "" {
		f, e := os.Create(*csvPath)
		if e != nil {
			fmt.Fprintf(os.Stderr, "CSV: %v\n", e)
			os.Exit(1)
		}
		defer f.Close()
		w := bufio.NewWriter(f)
		fmt.Fprintln(w, "command,operations,clients,elapsed_seconds,requests_per_second,avg_ms,p50_ms,p95_ms,p99_ms,max_ms,error")
		for _, r := range results {
			if r.err != nil {
				fmt.Fprintf(w, "%s,%d,%d,0,0,0,0,0,0,0,%q\n", r.name, r.ops, *c, r.err.Error())
				continue
			}
			sort.Slice(r.lat, func(i, j int) bool { return r.lat[i] < r.lat[j] })
			fmt.Fprintf(w, "%s,%d,%d,%.6f,%.2f,%.6f,%.6f,%.6f,%.6f,%.6f,\n", r.name, r.ops, *c, r.elapsed.Seconds(), float64(r.ops)/r.elapsed.Seconds(), avg(r.lat).Seconds()*1000, percentile(r.lat, .50).Seconds()*1000, percentile(r.lat, .95).Seconds()*1000, percentile(r.lat, .99).Seconds()*1000, r.lat[len(r.lat)-1].Seconds()*1000)
		}
		_ = w.Flush()
		fmt.Printf("\nCSV written to %s\n", *csvPath)
	}
}
func avg(v []time.Duration) time.Duration {
	var sum time.Duration
	for _, x := range v {
		sum += x
	}
	if len(v) == 0 {
		return 0
	}
	return sum / time.Duration(len(v))
}
