package main

import (
	"fmt"
	"strconv"
	"time"
)

type Entry struct {
	Type      string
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
	value, ok := db[Key]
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
		db[string(Key)] = &Entry{Type: "string", Value: Value, ExpiresAt: time.Now().Add(Options.Expiry)}
		return 0
	}
	db[string(Key)] = &Entry{Type: "string", Value: Value}
	return 0

}

func (e *Engine) EDel(selectedDb int, Key string) int {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return 0
	}
	delete(db, Key)
	return 1

}

func (e *Engine) EExists(selectedDb int, Key string) int {
	db := e.Databases[selectedDb].Db
	value, ok := db[Key]
	if !ok {
		return 0
	}
	if value.ExpiresAt.IsZero() || !time.Now().After(value.ExpiresAt) {
		return 1
	}
	delete(db, Key)
	return 0
}

func atoi(Value string) (int, error) {
	val, err := strconv.Atoi(Value)
	if err != nil {
		return 0, fmt.Errorf("%v is not an integer or out of range", Value)
	}
	return val, nil
}

func (e *Engine) EIncr(selectedDb int, Key string, add []byte) (int, error) {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte("1")}}
		return 1, nil
	}
	V, err := atoi(string(db[Key].Value.BulkStr))
	if err != nil {
		return 0, err
	}
	a, err := atoi(string(add))
	if err != nil {
		return 0, err
	}
	V += a
	db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte(string(V))}}
	return V, nil

}

func (e *Engine) EDecr(selectedDb int, Key string, diff []byte) (int, error) {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte("-1")}}
	}
	V, err := atoi(string(db[Key].Value.BulkStr))
	if err != nil {
		return 0, err
	}
	d, err := atoi(string(diff))
	if err != nil {
		return 0, err
	}
	V -= d
	db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte(string(V))}}
	return V, nil
}

func (e *Engine) EType(selectedDb int, Key string) string {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return "none"
	}
	return db[Key].Type
}

func (e *Engine) ERename(selectedDb int, Key string, NewKey string) {
	db := e.Databases[selectedDb].Db
	db[NewKey] = db[Key]
	delete(db, Key)
	return
}

func (e *Engine) EDbSize(selectedDb int) int {
	db := e.Databases[selectedDb].Db
	count := 0
	for i := range db {
		if e.EExists(selectedDb, i) == 1 {
			count++
		}
	}
	return count
}
func (e *Engine) EFlushDb(selectedDb int) {
	db := e.Databases[selectedDb].Db
	for i := range db {
		delete(db, i)
	}
	return
}

func (e *Engine) ESetExpiry(selectedDb int, Key string, seconds int) int {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return 0
	}
	db[Key].ExpiresAt = time.Now().Add(time.Duration(seconds) * time.Millisecond)
	return 1
}

func (e *Engine) ETtl(selectedDb int, Key string) int64 {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return -2
	}
	if db[Key].ExpiresAt.IsZero() {
		return -1
	}
	return int64(db[Key].ExpiresAt.Sub(time.Now()).Seconds())
}

func (e *Engine) EPttl(selectedDb int, Key string) int64 {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return -2
	}
	if db[Key].ExpiresAt.IsZero() {
		return -1
	}
	return int64(db[Key].ExpiresAt.Sub(time.Now()).Milliseconds())
}

func (e *Engine) EPersist(selectedDb int, Key string) int {
	db := e.Databases[selectedDb].Db
	if e.EExists(selectedDb, Key) == 0 {
		return 0
	}
	if db[Key].ExpiresAt.IsZero() {
		return 0
	}
	db[Key].ExpiresAt = time.Time{}
	return 1
}

func (e *Engine) ELpush(selectedDb int, Key string, Values Data) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		db[Key] = &Entry{Type: "list", Value: Data{Kind: KindArray, Arr: []Data{}}}
	}
	if db[Key].Type != "list" {
		return -1
	}
	db[Key].Value.Arr = append([]Data{Values}, db[Key].Value.Arr...)
	return len(db[Key].Value.Arr)
}

func (e *Engine) ERpush(selectedDb int, Key string, Values []Data) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		db[Key] = &Entry{Type: "list", Value: Data{Kind: KindArray, Arr: []Data{}}}
	}
	if db[Key].Type != "list" {
		return -1
	}
	db[Key].Value.Arr = append(db[Key].Value.Arr, Values...)
	return len(db[Key].Value.Arr)
}
