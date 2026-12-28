package main

import (
	"bufio"
	"os"
	"sync"
	"strconv"
	"io"
)
type FsyncPolicy int

const (
    FsyncAlways FsyncPolicy = iota
    FsyncEverySecond
    FsyncNo
)
type AOF struct {
	File *os.File
	mu sync.Mutex
	Dbindex int
	write *RESPWriter
	policy FsyncPolicy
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
	err = a.Sync()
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

func(a *AOF) Replay (E *Engine) error {
	F,err := os.Open("persistence.aof")
	if err != nil {
		return err
	}
	defer F.Close()
	S.Replay = true
	defer func() {S.Replay = false}()
	client := &Client{Engine: E}
	sc := bufio.NewReader(F)
	    for {
        data, err := parser(sc)

        if err == io.EOF {
            break
        }

        if err != nil {
            return err
        }

        if err := a.ReplayCommand(client, data); err != nil {
            return err
        }
    }
	return nil
	
}

func(a *AOF) ReplayCommand(client *Client, data Data) error {
	response:= Dispatcher(client, &data)
	if response.Kind == KindError {
		return response.Err
	}
	return nil
}