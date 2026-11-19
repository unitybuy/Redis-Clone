package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

type ValueKind byte

const (
	KindSimpleString ValueKind = '+'
	KindError        ValueKind = '-'
	KindInteger      ValueKind = ':'
	KindBulkString   ValueKind = '$'
	KindArray        ValueKind = '*'
	maxBulkLength    int64     = 536870912
	maxLineLength    int64     = 64 * 1024
)

type Data struct {
	Kind      ValueKind
	Number    int64
	Err       error
	SimpleStr string
	Arr       []Data
	BulkStr   []byte
	isNull    bool
	Close     bool
}

func parser(r *bufio.Reader) (Data, error) {
	data := Data{}
	Kind, err := r.ReadByte()
	if err != nil {
		return Data{}, err
	}
	data.Kind = ValueKind(Kind)
	switch data.Kind {

	case KindSimpleString:
		data.SimpleStr, err = parseSimpleString(r)

	case KindError:
		data.Err, err = parseErr(r)

	case KindInteger:
		data.Number, err = parseInt(r)

	case KindBulkString:
		data.BulkStr, data.isNull, err = parseBulkString(r)
		if err != nil {
			return Data{}, err
		}

	case KindArray:
		data.Arr, data.isNull, err = parseArray(r)
		if parseErr != nil {
			return Data{}, err
		}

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
	if int64(len(line)) > maxLineLength {
		return "", errors.New("Line too long")
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", errors.New("invalid line ending: expected CRLF")
	}
	return line[:len(line)-2], nil
}

func parseInt(r *bufio.Reader) (int64, error) {
	str, err := readLine(r)
	if err != nil {
		return 0, err
	}

	num, err := strconv.Atoi(str)

	if err != nil {
		return 0, err
	}
	num64 := int64(num)
	return num64, nil
}

func parseSimpleString(r *bufio.Reader) (string, error) {
	n, err := readLine(r)
	if err != nil {
		return "", err
	}
	return n, nil
}

func parseBulkString(r *bufio.Reader) ([]byte, bool, error) {
	n, err := readLine(r)
	if err != nil {
		return []byte{}, false, err
	}
	length, err := strconv.Atoi(n)
	if err != nil {
		return []byte{}, false, err
	}
	if length < -1 {
		return []byte{}, false, errors.New("Invalid String Length")
	}
	if length == 0 {
		if err := readCRLF(r); err != nil {
			return []byte{}, false, err
		}
		return []byte{}, false, nil
	} else if length == -1 {
		return nil, true, nil
	} else if int64(length) > maxBulkLength {
		return []byte{}, false, errors.New("Bulk String limit : 512 MegaBytes")
	}
	Bytes := make([]byte, length)
	_, err = io.ReadFull(r, Bytes)
	if err != nil {
		return []byte{}, false, err
	}
	if err := readCRLF(r); err != nil {
		return []byte{}, false, err
	}

	return Bytes, false, nil
}

func parseErr(r *bufio.Reader) (error, error) {
	n, err := readLine(r)
	if err != nil {
		return nil, err
	}
	return errors.New(n), nil
}

func parseArray(r *bufio.Reader) ([]Data, bool, error) {
	n, err := readLine(r)
	if err != nil {
		return []Data{}, false, err
	}
	arrayLength, err := strconv.Atoi(n)

	if err != nil {
		return []Data{}, false, err
	}
	if arrayLength < -1 {
		return []Data{}, false, errors.New("Invalid Array length")
	} else if arrayLength == 0 {
		return []Data{}, false, nil
	} else if arrayLength == -1 {
		return nil, true, nil
	}
	if arrayLength > 1024 {
		return []Data{}, false, errors.New("Maximum array length allowed is 1024")
	}
	array := make([]Data, 0, arrayLength)
	for i := 0; i < arrayLength; i++ {
		arr, err := parser(r)
		if err != nil {
			return []Data{}, false, err
		}
		array = append(array, arr)
	}
	return array, false, nil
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
