package main

import (
	"fmt"
	"strconv"
	"time"
	"sync"
)

type Entry struct {
	mu sync.RWMutex
	Type      string
	Value     Data
	Hash      map[string]string
	ExpiresAt time.Time
}

type Database struct {
	mu sync.RWMutex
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

func cloneData(d Data) Data {
    cloned := d
    cloned.BulkStr = append([]byte(nil), d.BulkStr...)
    if d.Arr != nil {
        cloned.Arr = make([]Data, len(d.Arr))
        for i, item := range d.Arr {
            cloned.Arr[i] = cloneData(item)
        }
    }
    return cloned
}

func (e *Engine) Eget(selectedDb int, Key string) (Data, bool) {
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	value, ok := db.Db[Key]
	if !ok {
		return Data{}, ok
	}
	
	if value.Type != "string" {
		return Data{}, false
	}
	if !value.ExpiresAt.IsZero() && time.Now().After(value.ExpiresAt) {
		delete(db.Db, Key)
		return Data{}, false
	}
	clone := cloneData(value.Value)
	return clone, ok
}

func (e *Engine) Eset(selectedDb int, Key string, Value Data, Options setOptions) int {
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	value, ok := db.Db[Key]
	if ok {
		if !value.ExpiresAt.IsZero() && time.Now().After(value.ExpiresAt) {
			delete(db.Db, Key)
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
		db.Db[Key] = &Entry{Type: "string", Value: Value, ExpiresAt: time.Now().Add(Options.Expiry)}
		return 0
	}
	db.Db[Key] = &Entry{Type: "string", Value: Value}
	return 0

}

func (e *Engine) EDel(selectedDb int, Key string) int {
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if e.EExists(selectedDb, Key) == 0 {
		return 0
	}
	delete(db.Db, Key)
	return 1

}

func (e *Engine) EExists(selectedDb int, Key string) int {
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	value, ok := db.Db[Key]
	if !ok {
		return 0
	}
	if value.ExpiresAt.IsZero() || !time.Now().After(value.ExpiresAt) {
		return 1
	}
	delete(db.Db, Key)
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
	db := e.Databases[selectedDb]
	if e.EExists(selectedDb, Key) == 0 {
		db.mu.Lock()
		defer db.mu.Unlock()
		db.Db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte("1")}}
		return 1, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.Db[Key].Type != "string" {
		return 0, fmt.Errorf("ERR value is not an integer or out of range")
	}
	V, err := atoi(string(db.Db[Key].Value.BulkStr))
	if err != nil {
		return 0, err
	}
	a, err := atoi(string(add))
	if err != nil {
		return 0, err
	}
	V += a
	db.Db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte(string(V))}}
	return V, nil

}

func (e *Engine) EDecr(selectedDb int, Key string, diff []byte) (int, error) {
	db := e.Databases[selectedDb]
	if e.EExists(selectedDb, Key) == 0 {
		db.Db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte("-1")}}
	}
	if db.Db[Key].Type != "string" {
		return 0, fmt.Errorf("ERR value is not an integer or out of range")
	}
	V, err := atoi(string(db.Db[Key].Value.BulkStr))
	if err != nil {
		return 0, err
	}
	d, err := atoi(string(diff))
	if err != nil {
		return 0, err
	}
	V -= d
	db.Db[Key] = &Entry{Type: "string", Value: Data{Kind: KindBulkString, BulkStr: []byte(string(V))}}
	return V, nil
}

func (e *Engine) EType(selectedDb int, Key string) string {
	db := e.Databases[selectedDb]
	if e.EExists(selectedDb, Key) == 0 {
		return "none"
	}
	return db.Db[Key].Type
}
/**************************************************************************************************/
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

func (e *Engine) ELpop(selectedDb int, Key string, count int) ([]Data, bool) {
	db := e.Databases[selectedDb].Db
	result := []Data{}
	if _, ok := db[Key]; !ok {
		return nil, false
	}
	if db[Key].Type != "list" {
		return nil, false
	}
	if count > len(db[Key].Value.Arr) {
		result = db[Key].Value.Arr
		delete(db, Key)
		return result, true
	}
	result = db[Key].Value.Arr[:count]
	db[Key].Value.Arr = db[Key].Value.Arr[count:]
	if len(db[Key].Value.Arr) == 0 {
		delete(db, Key)
	}
	return result, true
}
func (e *Engine) ERpop(selectedDb int, Key string, count int) ([]Data, bool) {
	db := e.Databases[selectedDb].Db
	result := []Data{}
	if _, ok := db[Key]; !ok {
		return nil, false
	}
	if db[Key].Type != "list" {
		return nil, false
	}
	if count > len(db[Key].Value.Arr) {
		result = db[Key].Value.Arr
		delete(db, Key)
		return result, true
	}
	result = db[Key].Value.Arr[len(db[Key].Value.Arr)-count:]
	db[Key].Value.Arr = db[Key].Value.Arr[:len(db[Key].Value.Arr)-count]
	if len(db[Key].Value.Arr) == 0 {
		delete(db, Key)
	}
	return result, true
}

func (e *Engine) ELrange(selectedDb int, Key string, start int, stop int) ([]Data, bool) {
	db := e.Databases[selectedDb].Db
	result := []Data{}
	if _, ok := db[Key]; !ok {
		return []Data{}, false
	}
	if db[Key].Type != "list" {
		return nil, false
	}
	length := len(db[Key].Value.Arr)
	if start < 0 {
		start = length + start
	}
	if stop < 0 {
		stop = length + stop
	}
	if start < 0 {
		start = 0
	}
	if stop >= length {
		stop = length - 1
	}
	if start > stop || start >= length {
		return []Data{}, true
	}
	result = db[Key].Value.Arr[start : stop+1]
	return result, true
}

func (e *Engine) ELlen(selectedDb int, Key string) (int, bool) {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return 0, false
	}
	if db[Key].Type != "list" {
		return -1, false
	}
	return len(db[Key].Value.Arr), true
}

func (e *Engine) ELindex(selectedDb int, Key string, index int) (Data, bool) {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	if db[Key].Type != "list" {
		return Data{}, false
	}
	length := len(db[Key].Value.Arr)
	if index < 0 {
		index = length + index
	}
	if index < 0 || index >= length {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	return db[Key].Value.Arr[index], true
}
func (e *Engine) ELset(selectedDb int, Key string, index int, value Data) (Data, bool) {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	if db[Key].Type != "list" {
		return Data{isNull: false}, false
	}
	length := len(db[Key].Value.Arr)
	if index < 0 {
		index = length + index
	}
	if index < 0 || index >= length {
		return Data{isNull: true}, true
	}
	db[Key].Value.Arr[index] = value
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}, true
}

func (e *Engine) EHset(selectedDb int, Key string, field string, value string) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		db[Key] = &Entry{Type: "hash", Hash: make(map[string]string)}
	}
	if db[Key].Type != "hash" {
		return -1
	}
	if _, ok := db[Key].Hash[field]; !ok {
		db[Key].Hash[field] = value
		return 1
	}
	db[Key].Hash[field] = value
	return 0
}

func (e *Engine) EHget(selectedDb int, Key string, field string) (string, bool) {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return "", false
	}
	if db[Key].Type != "hash" {
		return "Err WRONGTYPE  Operation against a key holding the wrong kind of value", false
	}
	value, ok := db[Key].Hash[field]
	if !ok {
		return "", false
	}
	return value, true
}

func (e *Engine) EHdel(selectedDb int, Key string, field string) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return 0
	}
	if db[Key].Type != "hash" {
		return -1
	}
	if _, ok := db[Key].Hash[field]; !ok {
		return 0
	}
	delete(db[Key].Hash, field)
	if len(db[Key].Hash) == 0 {
		delete(db, Key)
	}
	return 1
}

func (e *Engine) EHexists(selectedDb int, Key string, field string) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return 0
	}
	if db[Key].Type != "hash" {
		return -1
	}
	if _, ok := db[Key].Hash[field]; !ok {
		return 0
	}
	return 1
}

func (e *Engine) EHlen(selectedDb int, Key string) int {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return 0
	}
	if db[Key].Type != "hash" {
		return -1
	}
	return len(db[Key].Hash)
}
func (e *Engine) EHgetall(selectedDb int, Key string) (map[string]string, bool) {
	db := e.Databases[selectedDb].Db
	if _, ok := db[Key]; !ok {
		return map[string]string{}, false
	}
	if db[Key].Type != "hash" {
		return nil, false
	}
	return db[Key].Hash, true
}
