package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

type Data struct {
	Kind      string
	Number    int
	Err       error
	SimpleStr string
	Arr       []Data
	BulkStr   []byte
}

const maxBulkLength = 53870912

func parser(r *bufio.Reader) (Data, error) {
	data := Data{}
	Kind, err := r.ReadByte()
	if err != nil {
		return Data{}, err
	}
	switch Kind {
	case '+':
		err = parseSimpleString(r, &data)
	case '-':
		err = parseErr(r, &data)
	case ':':
		err = parseInt(r, &data)
	case '$':
		err = parseBulkString(r, &data)
	case '*':
		err = parseArray(r, &data)
	default:
		return Data{}, errors.New("Unknown RESP type")
	}
	if err != nil {
		return Data{}, err
	}
	return data, nil
}
func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", errors.New("invalid line ending: expected CRLF")
	}
	return line[:len(line)-2], nil
}

func parseInt(r *bufio.Reader, data *Data) error {
	data.Kind = ":"
	str, err := readLine(r)
	if err != nil {
		return err
	}
	s, err := strconv.Atoi(str)
	if err != nil {
		return err
	}
	data.Number = s
	return nil
}

func parseSimpleString(r *bufio.Reader, data *Data) error {
	data.Kind = "+"
	n, err := readLine(r)
	if err != nil {
		return err
	}
	data.SimpleStr = n
	return nil
}

func parseBulkString(r *bufio.Reader, data *Data) error {
	data.Kind = "$"
	n, err := readLine(r)
	if err != nil {
		return err
	}
	length, err := strconv.Atoi(n)
	if err != nil {
		return err
	}
	if length < -1 {
		return errors.New("Invalid String Length")
	}
	if length == 0 {
		if err := readCRLF(r); err != nil {
			return err
		}
		data.BulkStr = []byte{}
		return nil
	} else if length == -1 {
		data.BulkStr = nil
		return nil
	} else if length > maxBulkLength {
		return errors.New("Bulk String limit : 512 MegaBytes")
	}
	bytes := make([]byte, length)
	_, err = io.ReadFull(r, bytes)
	if err != nil {
		return err
	}
	if err := readCRLF(r); err != nil {
		return err
	}
	data.BulkStr = bytes
	return nil
}

func parseErr(r *bufio.Reader, data *Data) error {
	data.Kind = "-"
	n, err := readLine(r)
	if err != nil {
		return err
	}
	data.Err = errors.New(n)
	return nil
}

func parseArray(r *bufio.Reader, data *Data) error {
	data.Kind = "*"
	n, err := readLine(r)
	if err != nil {
		return err
	}
	arrayLength, err := strconv.Atoi(n)
	if err != nil {
		return err
	}
	if arrayLength < -1 {
		return errors.New("Invalid Array length")
	} else if arrayLength == 0 {
		data.Arr = []Data{}
		return nil
	} else if arrayLength == -1 {
		return nil
	}
	data.Arr = make([]Data, 0, arrayLength)
	for i := 0; i < arrayLength; i++ {
		arr, err := parser(r)
		if err != nil {
			return err
		}
		data.Arr = append(data.Arr, arr)
	}
	return nil
}

func readCRLF(r *bufio.Reader) error {
	cr, err := r.ReadByte()
	if err != nil {
		return err
	}

	lf, err := r.ReadByte()
	if err != nil {
		return err
	}

	if cr != '\r' || lf != '\n' {
		return errors.New("invalid CRLF")
	}

	return nil
}
