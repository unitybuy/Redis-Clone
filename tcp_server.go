// implementation of tcp_server logic for the redis-clone project
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

const (
	idleTimeOut    = 15 * time.Minute
	maxClientLimit = 10
)

func main() {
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

		go handleConnection(conn, clients) // goroutine to handle each incoming connection simultaneosly
	}
}

func handleConnection(conn net.Conn, clients <-chan struct{}) {
	defer func() {
		conn.Close()
		<-clients
	}()
	
	reader := bufio.NewReader(conn) //reader = *bufio.Reader
	w := RESPWriter{writer: bufio.NewWriter(conn)}
	for {
		conn.SetReadDeadline(time.Now().Add(idleTimeOut))

		data, err := parser(reader) //func parser(r *bufio.Reader) struct, err
		if err != nil {
			//do something for err
		}
		result := engine(&data)       //executes command
		err = Writer(&w, result) //write response to client
		if err != nil {
			// dp spmething for err
		}
		err = w.Flush()
		if err != nil {
			//do something
		}
	}
}
