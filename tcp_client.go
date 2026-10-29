package main

import (
	"fmt"
	"bufio"
	"net"
	"time"
)



func tcpClient(){
	dialer := net.Dialer{}
	dialer.KeepAlive = 15 * time.Second
	conn, err := dialer.Dial("tcp", "google.com:80")
	if err != nil {
		return
	}

	
}

func writeToserver (conn net.Conn) {
	
}