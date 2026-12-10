package main

import (
	//"bufio"
	"net"
	//"time"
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

func (C *Client) handleConnection(clients <-chan struct{}) {
	defer func() {
		C.Conn.Close()
		<-clients
	}()

	/*reader := bufio.NewReader(C.Conn) //reader = *bufio.Reader
	w := RESPWriter{writer: bufio.NewWriter(C.Conn)}
	for {
		if C.close {
			return
		}
		C.Conn.SetReadDeadline(time.Now().Add(idleTimeOut))

		data, err := parser(reader) //func parser(r *bufio.Reader) struct, err
		if err != nil {
			//do something for err
		}
		result := engine(&data)  //executes command
		err = Writer(&w, result) //write response to client
		if err != nil {
			// dp spmething for err
		}
		err = w.Flush()
		if err != nil {
			//do something
		}
	}*/
}
