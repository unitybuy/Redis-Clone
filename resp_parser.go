package main

import (
	"bufio"
	"errors"
	"strconv"
	"strings"
	"io"
)

type Data struct {
	Kind string
	Number int
	Err error
	SimpleStr string
	Arr []Data
	BulkStr []byte
}
func parser(r *bufio.Reader) (Data, error) {
	data := Data{}
	Kind, err := r.ReadByte()
	if err != nil {
		return Data{}, errors.New("Parsing Error")
	}
	data.Kind = string(Kind)
	if data.Kind == "+"{
		parseSimpleString(r, &data)
	}else if data.Kind == "-" {
		parseErr(r, &data)
	}else if data.Kind == ":" {
		parseInt(r, &data)
	}else if data.Kind == "$" {
		parseBulkString(r, &data)
	}else if data.Kind == "*" {
		parseArray(r, &data)
	}else {
		return Data{}, errors.New("Unknown RESP type")
	}
	return data, nil
}

func parseInt(r *bufio.Reader, data *Data) {
	str, _ := r.ReadString( '\n' )
	s, err := strconv.Atoi((strings.TrimSpace(str)))
	if err != nil {
		return 
	}
	data.Number = s
	return
}

func parseSimpleString(r *bufio.Reader, data *Data) {
	n, _ := r.ReadString('\n')
	s := strings.TrimSpace(n)
	data.SimpleStr = s
	return
}

func parseBulkString(r *bufio.Reader, data *Data) {
	n, _ := r.ReadString('\n')
	length, err := strconv.Atoi(n)
	if err != nil {
		return
	}
	if length == -1 {
		return
	}
	bytes := make([]byte, length)
	_, err = io.ReadFull(r, bytes)
	data.BulkStr = bytes
}

func parseErr(r *bufio.Reader, data *Data) {
	n, _ := r.ReadString('\n')
	n = strings.TrimSpace(n)
	data.Err = errors.New(n)
}

func parseArray(r *bufio.Reader, data *Data) {
	n, _ := r.ReadString('\n')
	arrayLength,err := strconv.Atoi(strings.TrimSpace(n))
	if err != nil {
		return
	}
	for i:=0; i<arrayLength; i++ {
		data.Arr, err = parser(r)
	}
}
