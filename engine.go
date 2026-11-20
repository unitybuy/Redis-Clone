package main

import (
	"time"
)

type Entry struct {
	Value     Data
	ExpiresAt time.Time
}

type Database struct {
	Db map[string]Entry
}

type Engine struct {
	Databases [16]*Database
}

func NewEngine() *Engine {
	engine := Engine{}
	for i := range engine.Databases {
		engine.Databases[i] = &Database{Db: make(map[string]Entry)}
	}
	return &engine
}

func (e *Engine) KeyCount(selectedDb int) int {
	return len(e.Databases[selectedDb].Db)
}

func (e *Engine) Eget(selectedDb int, Key Data) ([]byte, bool) {
	db := e.Databases[selectedDb].Db
	value, ok := db[string(Key.BulkStr)]
	if !ok {
		return nil, ok
	}
	// Need Mutex implementation
	if !value.ExpiresAt.IsZero() && time.Now().After(value.ExpiresAt) {
		delete(db, string(Key.BulkStr))
		return nil, false
	}
	return value.Value.BulkStr, ok
}

func (e *Engine) Eset(selectedDb int, Key Data, Value Data, Options setOptions) int {
	db := e.Databases[selectedDb].Db
	_, ok := db[string(Key.BulkStr)]
	if Options.NX && ok {
		return -1
	}
	if Options.XX && !ok {
		return -1
	}
	if Options.Expiry > 0 {
		db[string(Key.BulkStr)] = Entry{Value: Value, ExpiresAt: time.Now().Add(Options.Expiry)}
		return 0
	}
	db[string(Key.BulkStr)] = Entry{Value: Value}
	return 0

}
