package main

import (
	"bufio"
	"errors"
	"strconv"
)

type RESPWriter struct {
	writer *bufio.Writer
	err    error
}

func (w *RESPWriter) WriteByte(b byte) {
	if w.err != nil {
		return
	}
	w.err = w.writer.WriteByte(b)
}
func (w *RESPWriter) WriteString(s string) {
	if w.err != nil {
		return
	}
	_, w.err = w.writer.WriteString(s)
}

func (w *RESPWriter) WriteBytes(b []byte) {
	if w.err != nil {
		return
	}
	_, w.err = w.writer.Write(b)
}
func (w *RESPWriter) Flush() error {
	if w.err != nil {
		return w.err
	}
	return w.writer.Flush()
}

func Writer(w *RESPWriter, result Data) error {
	switch result.Kind {
	case KindSimpleString:
		writeSimpleString(w, result.SimpleStr)
	case KindBulkString:
		writeBulkString(w, result.BulkStr, result.isNull)
	case KindInteger:
		writeInteger(w, result.Number)
	case KindError:
		writeError(w, result.Err)
	case KindArray:
		writeArray(w, result.Arr, result.isNull)
	default:
		return errors.New("Invalid respType")
	}
	if w.err != nil {
		return w.err
	}
	return nil
}

func writeSimpleString(writer *RESPWriter, simpleString string) {
	writer.WriteByte('+')
	writer.WriteString(simpleString)
	writer.WriteString("\r\n")
}

func writeBulkString(w *RESPWriter, bulkString []byte, isNull bool) {
	w.WriteByte('$')
	if !isNull {
		w.WriteString(strconv.Itoa(len(bulkString)))
		w.WriteString("\r\n")
		w.WriteString(string(bulkString))
		w.WriteString("\r\n")
	} else {
		w.WriteString("-1\r\n")
	}
}

func writeInteger(w *RESPWriter, Number int64) {
	w.WriteByte(':')
	w.WriteString(strconv.FormatInt(Number, 10))
	w.WriteString("\r\n")
}

func writeError(w *RESPWriter, Err error) {
	if Err == nil {
		w.err = errors.New("nil RESP error")
		return
	}
	w.WriteByte('-')
	w.WriteString(Err.Error())
	w.WriteString("\r\n")
}

func writeArray(w *RESPWriter, arr []Data, isNull bool) {
    w.WriteByte('*')

    if isNull {
        w.WriteString("-1\r\n")
        return
    }

    w.WriteString(strconv.Itoa(len(arr)))
    w.WriteString("\r\n")

    for _, data := range arr {
        if w.err != nil {
            return
        }

        w.err = Writer(w, data)
    }
}