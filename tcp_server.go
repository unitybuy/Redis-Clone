// implementation of tcp_server logic for the redis-clone project
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"sync/atomic"
	"os/signal"
	"syscall"
	"time"
)

const (
	idleTimeOut    = 15 * time.Minute
	maxClientLimit = 10
)

type Server struct {
	UpTime           time.Time
	connectedClients atomic.Int64
	Replay	bool
}

var S = Server{UpTime: time.Now()}
var aof *AOF

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	engine := NewEngine()
	var err error
	aof, err = Open()
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}
	defer aof.File.Close()
	err = aof.Replay(engine)
	if err != nil {
		fmt.Printf("Error while RePlaying: %v", err)
	}
	go func(ctx context.Context) {
		for {
			select{
			case <-ctx.Done():
				return
			default:
				time.Sleep(1 * time.Second)
				err  := aof.Sync()
				if err != nil {
					return 
				}
			}
		}
	}(ctx)
	listen, err := net.Listen("tcp", ":8080") //listening socket
	if err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
	defer listen.Close()
	clients := make(chan struct{}, maxClientLimit) //limits the number of clients connected concurrently
	for {
		select{
		case <-ctx.Done():
			fmt.Println("Closing...")
			_ = aof.Sync()
			return
		default:
			conn, err := listen.Accept() //connection socket
			if err != nil {
				fmt.Printf("Error accepting : %v", err)
				continue
			}
			clients <- struct{}{}
			_ = S.connectedClients.Add(1)
			Client := NewClient(conn, engine)
			go Client.handleConnection(ctx, clients) // goroutine to handle each incoming connection simultaneosly
		}
	}
}
