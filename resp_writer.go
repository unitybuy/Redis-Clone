package main

import (
	"bufio"
	"errors"
)

type RESPWriter struct {
    writer *bufio.Writer
    err    error
}
func(w *RESPWriter) WriteByte(b byte) {
	if w.err != nil {
		return
	}
	w.err = w.writer.WriteByte(b)
}
func(w *RESPWriter) WriteString(s string) {
	if w.err != nil {
		return
	}
	_,w.err = w.writer.WriteString(s)
}
func(w *RESPWriter) Flush() error {
	if w.err != nil {
		return w.err
	}
	return w.writer.Flush()
}

func Writer(w *RESPWriter,  result Data ) error {
	switch result.Kind{
	case KindSimpleString:
		writeSimpleString(w , result.SimpleStr)
	case KindBulkString:
		writeBulkString(w, result.BulkStr)
	case KindInteger:
		writeInteger(w, result.Number)
	case KindError:
		writeError(w, result.Err)
	case KindArray:
		writeArray(w, result.Arr)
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

func writeBulkString(w *RESPWriter, bulkString []byte) {
	w.WriteByte('$')
	for _, b := range bulkString {
		w.WriteByte(b)
	}
}

func writeInteger(w *RESPWriter, Number int64) {
	w.WriteByte(':')
	w.WriteByte(byte(Number))
	w.WriteString("\r\n")
}

func writeError(w *RESPWriter, Err error) {
	w.WriteByte('-')
	w.WriteString(Err.Error())
	w.WriteString("\r\n")
}

func writeArray(w *RESPWriter, Arr []Data){
	for _, data := range Arr {
		if w.err != nil {
			break
		}
		w.err = Writer(w, data)
	}
}