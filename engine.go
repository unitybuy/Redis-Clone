package main

import (
	"time"
)

type Entry struct {
	Value     Data
	ExpiresAt time.Time
}

type Database struct {
	Db map[string]*Entry
}

type Engine struct {
	Databases [16]*Database
}

func NewEngine() *Engine {
	engine := Engine{}
	for i := range engine.Databases {
		engine.Databases[i] = &Database{Db: make(map[string]*Entry)}
	}
	return &engine
}

func (e *Engine) KeyCount(selectedDb int) int {
	return len(e.Databases[selectedDb].Db)
}

func (e *Engine) Eget(selectedDb int, Key string) (Data, bool) {
	db := e.Databases[selectedDb].Db
	value, ok := db[string(Key)]
	if !ok {
		return Data{}, ok
	}
	// Need Mutex implementation
	if !value.ExpiresAt.IsZero() && time.Now().After(value.ExpiresAt) {
		delete(db, Key)
		return Data{}, false
	}
	return value.Value, ok
}

func (e *Engine) Eset(selectedDb int, Key string, Value Data, Options setOptions) int {
	db := e.Databases[selectedDb].Db
	value, ok := db[string(Key)]
	if ok {
		if !value.ExpiresAt.IsZero() && time.Now().After(value.ExpiresAt) {
			ok = false
		}
	}
	if Options.NX && ok {
		return -1
	}
	if Options.XX && !ok {
		return -1
	}
	if Options.Expiry > 0 {
		db[string(Key)] = &Entry{Value: Value, ExpiresAt: time.Now().Add(Options.Expiry)}
		return 0
	}
	db[string(Key)] = &Entry{Value: Value}
	return 0

}

func (e *Engine) EDel(selectedDb int, Key Data) int {
	db := e.Databases[selectedDb].Db
	value, ok := db[string(Key.BulkStr)]
	if ok &&  value.ExpiresAt.IsZero() {
		delete(db, string(Key.BulkStr))
		return 1
	}
	if ok && time.Now().After(value.ExpiresAt) {
		delete(db, string(Key.BulkStr))
	}
	return 0

}

func (e *Engine) EExists(selectedDb int, Key string) int {
	db := e.Databases[selectedDb].Db
	value, ok := db[Key]
	if ok && (value.ExpiresAt.IsZero() || !time.Now().After(value.ExpiresAt)) {
		return 1
	}
	return 0
}
