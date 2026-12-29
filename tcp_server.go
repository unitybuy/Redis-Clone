
package main

import (
	"context"
	
	"log"
	"net"
	"os/signal"
	"sync"
	"sync/atomic"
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
	Replay           bool
}

var S = Server{UpTime: time.Now()}
var aof *AOF

func main() {
	ctx, stop := signal.NotifyContext(context.Background(),syscall.SIGINT,syscall.SIGTERM,)
	defer stop()

	engine := NewEngine()

	var err error
	aof, err = Open()
	if err != nil {
		log.Printf("Error opening AOF: %v", err)
		return
	}
	defer aof.File.Close()

	// Replay AOF before accepting connections.
	if err := aof.Replay(engine); err != nil {
		log.Printf("Error while replaying AOF: %v", err)
		return
	}

	// Start periodic AOF syncing.
	syncDone := make(chan struct{})

	go func() {
		defer close(syncDone)

		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				if err := aof.Sync(); err != nil {
					log.Printf("AOF sync error: %v", err)
				}
			}
		}
	}()

	// Start TCP listener.
	listen, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Printf("Error starting server: %v", err)
		stop()
		<-syncDone
		return
	}

	log.Println("Server listening on :8080")

	// Close listener when shutdown is requested.
	go func() {
		<-ctx.Done()
		_ = listen.Close()
	}()

	clients := make(chan struct{}, maxClientLimit)

	var clientWG sync.WaitGroup

	// Accept incoming connections.
	for {
		conn, err := listen.Accept()

		if err != nil {
			if ctx.Err() != nil {
				break
			}

			log.Printf("Error accepting connection: %v", err)
			break
		}

		// Acquire a client slot without blocking shutdown.
		select {
			case clients <- struct{}{}:

			case <-ctx.Done():
				_ = conn.Close()
				break
		}

		if ctx.Err() != nil {
			_ = conn.Close()
			break
		}
		S.connectedClients.Add(1)
		Client := NewClient(conn, engine)
		clientWG.Add(1)
		go func() {
			defer clientWG.Done()
			Client.handleConnection(ctx, clients)
		}()
	}

	log.Println("Closing server...")

	// Wait for existing clients to finish.
	clientWG.Wait()

	// Wait for periodic sync goroutine to exit.
	stop()
	<-syncDone

	// Final AOF sync after all clients have finished.
	if err := aof.Sync(); err != nil {
		log.Printf("Final AOF sync failed: %v", err)
	}

	log.Println("Server shutdown complete")
}
