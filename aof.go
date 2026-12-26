package main

import (
	"bufio"
	"os"
	"sync"
	"strconv"
	"net"
)

type AOF struct {
	File *os.File
	mu sync.Mutex
	Dbindex int
	write *RESPWriter
}


func Open() (*AOF, error) {
	file, err := os.OpenFile("persistence.aof", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	a := &AOF{}
	a.File = file
	a.Dbindex = 0
	a.write = &RESPWriter{writer: bufio.NewWriter(a.File)}
	return a, nil
}

func (a *AOF) Append(comm Data, DbIndex int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.Dbindex != DbIndex {
		sel := Data{
			Kind: KindArray,
			Arr: []Data{{Kind: KindBulkString, BulkStr: []byte("select")}, {Kind: KindBulkString, BulkStr: []byte(strconv.Itoa(DbIndex))}},
		}
		err := Writer(a.write, sel)
		if err != nil {
			return err
		}
		a.Dbindex = DbIndex
	}
	err := Writer(a.write, comm)
	if err != nil {
		return err
	}
	
	return nil
}

func (a *AOF) Sync() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.write.Flush(); err != nil {
		return err
	}
	return a.File.Sync()
}

func Replay (E *Engine) error {
	F,err := os.Open("persistence.aof")
	if err != nil {
		return err
	}
	S.Replay = true
	var c net.Conn
	cl := NewClient(c, E)
	
}
