// implementation of tcp_server logic for the redis-clone project
package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

const (
	idleTimeOut    = 15 * time.Minute
	maxClientLimit = 10
)

type Server struct {
	UpTime           time.Time
	connectedClients int
	Replay	bool
}

var S = Server{UpTime: time.Now(), connectedClients: 0}
var aof *AOF

func main() {
	engine := NewEngine()
	
	aof, err := Open()
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}
	err = aof.Replay(engine)
	if err != nil {
		fmt.Printf("Error while RePlaying: %v", err)
	}
	listen, err := net.Listen("tcp", ":8080") //listening socket
	if err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
	defer listen.Close()
	clients := make(chan struct{}, maxClientLimit) //limits the number of clients connected concurrently
	for {
		conn, err := listen.Accept() //connection socket
		if err != nil {
			fmt.Printf("Error accepting : %v", err)
			continue
		}
		clients <- struct{}{}
		S.connectedClients++
		Client := NewClient(conn, engine)
		go Client.handleConnection(clients) // goroutine to handle each incoming connection simultaneosly
	}
}
