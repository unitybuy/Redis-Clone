package main

import (
	"bufio"
	"net"
	"time"
	"log"
	"io"
	"context"
	"fmt"
)

type Client struct {
	Conn       net.Conn
	selectedDb int
	close      bool
	*Engine
}

func NewClient(conn net.Conn, engine *Engine) Client {
	return Client{Conn: conn, selectedDb: 0, Engine: engine}
}

func (C *Client) handleConnection(ctx context.Context, clients <-chan struct{}) {
	defer func() {
		C.Conn.Close()
		_ = S.connectedClients.Add(-1)
		<-clients
	}()

	reader := bufio.NewReader(C.Conn) //reader = *bufio.Reader
	w := RESPWriter{writer: bufio.NewWriter(C.Conn)}
	for {
	select {
		case <- ctx.Done():
			_ = Writer(&w, Data{Kind: KindError, Err: fmt.Errorf("Err server closed")})
			_ = w.Flush()
			return
		default:
			if C.close {
				return
			}

			if err := C.Conn.SetReadDeadline(time.Now().Add(idleTimeOut)); err != nil {
				log.Printf("Failed to set read deadline: %v", err)
				return
			}

			data, err := parser(reader)
			if err != nil {
				if err != io.EOF {
					log.Printf("Failed to parse request: %v", err)
				}
				return
			}

			result := Dispatcher(C, &data)

			if err := Writer(&w, result); err != nil {
				log.Printf("Failed to write response: %v", err)
				return
			}

			if err := w.Flush(); err != nil {
				log.Printf("Failed to flush response: %v", err)
				return
			}
	}
}
}
