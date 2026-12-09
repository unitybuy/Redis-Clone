package main

import (
	"fmt"
	"strconv"
	"sync"
	"time"
	"slices"
)
const (
    maxInt64 = int64(1<<63 - 1)
    minInt64 = -1 << 63
)
type Entry struct {
	Type      string
	Value     Data
	Hash      map[string]string
	ExpiresAt time.Time
}

type Database struct {
	mu sync.Mutex
	Db map[string]*Entry
}

type Engine struct {
	mu        sync.RWMutex
	Databases [16]*Database
}

func NewEngine() *Engine {
	engine := Engine{}
	for i := range engine.Databases {
		engine.Databases[i] = &Database{Db: make(map[string]*Entry)}
	}
	return &engine
}


func checkedAdd(a, b int64) (int64, bool) {
    if b > 0 && a > maxInt64-b {
        return 0, false
    }

    if b < 0 && a < minInt64-b {
        return 0, false
    }

    return a + b, true
}

func checkedSub(a, b int64) (int64, bool) {
    if b > 0 && a < minInt64+b {
        return 0, false
    }

    if b < 0 && a > maxInt64+b {
        return 0, false
    }

    return a - b, true
}

func (e *Engine) KeyCount(selectedDb int) int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	var len int64
	for key := range db.Db {
		if n := existsLocked(db ,key); n == 1{
			len++
		}
	}
	return len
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
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return Data{}, false
	}
	value, ok := db.Db[Key]
	if value.Type != "string" {
		return Data{Kind: KindError, Err: fmt.Errorf("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}, true
	}
	clone := cloneData(value.Value)
	return clone, ok
}

func (e *Engine) EMget(selectedDb int, Keys []string) Data {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	arr := make([]Data, len(Keys))
	for i, key := range Keys {
		if existsLocked(db, key) == 0 || db.Db[key].Type != "string" {
			arr[i] = Data{Kind: KindBulkString, isNull: true}
			continue
		}
		arr[i] = cloneData(db.Db[key].Value)
	}
	return Data{Kind: KindArray, Arr: arr}
}

func (e *Engine) Eset(selectedDb int, Key string, Value Data, Options setOptions) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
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
		db.Db[Key] = &Entry{Type: "string", Value: cloneData(Value), ExpiresAt: time.Now().Add(Options.Expiry)}
		return 0
	}
	db.Db[Key] = &Entry{Type: "string", Value: cloneData(Value)}
	return 0

}

func (e *Engine) EMset(selectedDb int, Keys []string, Values []Data) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	for i := range Keys {
		db.Db[Keys[i]] = &Entry{Type: "string", Value: cloneData(Values[i])}
	}
	return
}

func (e *Engine) EDel(selectedDb int, Keys []string) int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	var count int64
	for _, Key := range Keys {
		if existsLocked(db, Key) == 0 {
			count += 0
			continue
		}
		delete(db.Db, Key)
		count += 1
	}
	return count

}

func existsLocked(db *Database, key string) int {
	value, ok := db.Db[key]
	if !ok {
		return 0
	}

	if !value.ExpiresAt.IsZero() &&
		time.Now().After(value.ExpiresAt) {
		delete(db.Db, key)
		return 0
	}

	return 1
}

func (e *Engine) EExists(selectedDb int, Keys []string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	count := 0
	for i := range Keys {
		count += existsLocked(db, Keys[i])
	}
	return count
}

func atoi(Value string) (int64, error) {
	val, err := strconv.ParseInt(Value, 10, 64)
    if err != nil {
        return 0, fmt.Errorf("ERR value is not an integer or out of range")
    }
    return val, nil
}

func (e *Engine) EIncr(selectedDb int, Key string, add []byte) (int64, error) {
    e.mu.RLock()
    defer e.mu.RUnlock()

    db := e.Databases[selectedDb]
    db.mu.Lock()
    defer db.mu.Unlock()

    a, err := atoi(string(add))
    if err != nil {
        return 0, err
    }

    if existsLocked(db, Key) == 0 {
        db.Db[Key] = &Entry{
            Type: "string",
            Value: Data{
                Kind:    KindBulkString,
                BulkStr: []byte(strconv.FormatInt(a, 10)),
            },
        }
        return a, nil
    }

    entry := db.Db[Key]

    if entry.Type != "string" {
        return 0, fmt.Errorf("Err WRONGTYPE  Operation against a key holding the wrong kind of value")
    }

    v, err := atoi(string(entry.Value.BulkStr))
    if err != nil {
        return 0, err
    }

    result, ok := checkedAdd(v, a)
    if !ok {
        return 0, fmt.Errorf("ERR increment would overflow")
    }

    db.Db[Key] = &Entry{
        Type: "string",
        Value: Data{
            Kind:    KindBulkString,
            BulkStr: []byte(strconv.FormatInt(result, 10)),
        },
        ExpiresAt: entry.ExpiresAt,
    }

    return result, nil
}

func (e *Engine) EDecr(selectedDb int, Key string, diff []byte) (int64, error) {
    e.mu.RLock()
    defer e.mu.RUnlock()

    db := e.Databases[selectedDb]
    db.mu.Lock()
    defer db.mu.Unlock()

    d, err := atoi(string(diff))
    if err != nil {
        return 0, err
    }

    if existsLocked(db, Key) == 0 {
        result, ok := checkedSub(0, d)
        if !ok {
            return 0, fmt.Errorf("ERR decrement would overflow")
        }

        db.Db[Key] = &Entry{
            Type: "string",
            Value: Data{
                Kind:    KindBulkString,
                BulkStr: []byte(strconv.FormatInt(result, 10)),
            },
        }

        return result, nil
    }

    entry := db.Db[Key]

    if entry.Type != "string" {
        return 0, fmt.Errorf("Err WRONGTYPE  Operation against a key holding the wrong kind of value")
    }

    v, err := atoi(string(entry.Value.BulkStr))
    if err != nil {
        return 0, err
    }

    result, ok := checkedSub(v, d)
    if !ok {
        return 0, fmt.Errorf("ERR decrement would overflow")
    }

    db.Db[Key] = &Entry{
        Type: "string",
        Value: Data{
            Kind:    KindBulkString,
            BulkStr: []byte(strconv.FormatInt(result, 10)),
        },
        ExpiresAt: entry.ExpiresAt,
    }

    return result, nil
}

func (e *Engine) EType(selectedDb int, Key string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return "none"
	}
	return db.Db[Key].Type
}

/**************************************************************************************************/
func (e *Engine) ERename(selectedDb int, Key string, NewKey string) error {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return fmt.Errorf("ERR no such key")
	}
	if Key == NewKey {
		return nil
	}
	db.Db[NewKey] = db.Db[Key]
	delete(db.Db, Key)
	return nil
}

func (e *Engine) ERenameNx(selectedDb int, Key string, NewKey string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return -1
	}
	if Key == NewKey {
		return 0
	}
	if existsLocked(db, NewKey) == 0 {
		db.Db[NewKey] = db.Db[Key]
		delete(db.Db, Key)
		return 1
	}
	return 0
}

func (e *Engine) EDbSize(selectedDb int) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	count := 0
	for i := range db.Db {
		if existsLocked(db, i) == 1 {
			count++
		}
	}
	return count
}
func (e *Engine) EFlushDb(selectedDb int) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	db.Db = make(map[string]*Entry)
	return
}

func (e *Engine) EFlushAll() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := 0; i < 16; i++ {
		e.Databases[i].Db = make(map[string]*Entry)
	}
	return
}

func (e *Engine) ESetExpiry(selectedDb int, Key string, Milliseconds int) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0
	}
	db.Db[Key].ExpiresAt = time.Now().Add(time.Duration(Milliseconds) * time.Millisecond)
	return 1
}

func (e *Engine) ETtl(selectedDb int, Key string) int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return -2
	}
	if db.Db[Key].ExpiresAt.IsZero() {
		return -1
	}
	return int64(db.Db[Key].ExpiresAt.Sub(time.Now()).Seconds())
}

func (e *Engine) EPttl(selectedDb int, Key string) int64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return -2
	}
	if db.Db[Key].ExpiresAt.IsZero() {
		return -1
	}
	return int64(db.Db[Key].ExpiresAt.Sub(time.Now()).Milliseconds())
}

func (e *Engine) EPersist(selectedDb int, Key string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0
	}
	if db.Db[Key].ExpiresAt.IsZero() {
		return 0
	}
	db.Db[Key].ExpiresAt = time.Time{}
	return 1
}

func (e *Engine) ELpush(selectedDb int, Key string, Values []Data) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		db.Db[Key] = &Entry{Type: "list", Value: Data{Kind: KindArray, Arr: []Data{}}}
	}
	if db.Db[Key].Type != "list" {
		return -1
	}
	copy := make([]Data, len(Values))
	for i := range Values {
		copy[i] = cloneData(Values[i])
	}
	db.Db[Key].Value.Arr = append(copy, db.Db[Key].Value.Arr...)
	return len(db.Db[Key].Value.Arr)
}

func (e *Engine) ERpush(selectedDb int, Key string, Values []Data) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		db.Db[Key] = &Entry{Type: "list", Value: Data{Kind: KindArray, Arr: []Data{}}}
	}
	if db.Db[Key].Type != "list" {
		return -1
	}
	for i := range Values {
		db.Db[Key].Value.Arr = append(db.Db[Key].Value.Arr, cloneData(Values[i]))
	}

	return len(db.Db[Key].Value.Arr)
}

func (e *Engine) ELpop(selectedDb int, Key string, count int) ([]Data, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if count < 0 {
    	return nil, false
	}
	if existsLocked(db, Key) == 0 {
		return []Data{}, false
	}
	if db.Db[Key].Type != "list" {
		return nil, false
	}
	result := cloneData(db.Db[Key].Value)
	if count > len(db.Db[Key].Value.Arr) {
		delete(db.Db, Key)
		return result.Arr, true
	}
	db.Db[Key].Value.Arr = db.Db[Key].Value.Arr[count:]
	if len(db.Db[Key].Value.Arr) == 0 {
		delete(db.Db, Key)
	}
	return result.Arr[:count], true
}
func (e *Engine) ERpop(selectedDb int, Key string, count int) ([]Data, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if count < 0 {
    	return nil, false
	}
	if existsLocked(db, Key) == 0 {
		return []Data{}, false
	}
	if db.Db[Key].Type != "list" {
		return nil, false
	}
	result := cloneData(db.Db[Key].Value)
	slices.Reverse(result.Arr)
	if count > len(db.Db[Key].Value.Arr) {
		delete(db.Db, Key)
		return result.Arr, true
	}
	db.Db[Key].Value.Arr = db.Db[Key].Value.Arr[:len(db.Db[Key].Value.Arr)-count]
	if len(db.Db[Key].Value.Arr) == 0 {
		delete(db.Db, Key)
	}
	
	return result.Arr[:count], true
}

func (e *Engine) ELrange(selectedDb int, Key string, start int, stop int) ([]Data, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return []Data{}, false
	}
	if db.Db[Key].Type != "list" {
		return nil, false
	}
	result := cloneData(db.Db[Key].Value)
	length := len(db.Db[Key].Value.Arr)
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
	return result.Arr[start : stop+1], true
}

func (e *Engine) ELlen(selectedDb int, Key string) (int, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0, false
	}
	if db.Db[Key].Type != "list" {
		return -1, false
	}
	return len(db.Db[Key].Value.Arr), true
}

func (e *Engine) ELindex(selectedDb int, Key string, index int) (Data, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	if db.Db[Key].Type != "list" {
		return Data{}, false
	}
	length := len(db.Db[Key].Value.Arr)
	if index < 0 {
		index = length + index
	}
	if index < 0 || index >= length {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	return cloneData(db.Db[Key].Value.Arr[index]), true
}
func (e *Engine) ELset(selectedDb int, Key string, index int, value Data) (Data, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return Data{Kind: KindBulkString, isNull: true}, false
	}
	if db.Db[Key].Type != "list" {
		return Data{isNull: false}, false
	}
	length := len(db.Db[Key].Value.Arr)
	if index < 0 {
		index = length + index
	}
	if index < 0 || index >= length {
		return Data{isNull: true}, true
	}
	db.Db[Key].Value.Arr[index] = cloneData(value)
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}, true
}

func (e *Engine) EHset(selectedDb int, Key string, field []string, value []string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		db.Db[Key] = &Entry{Type: "hash", Hash: make(map[string]string)}
	}
	if db.Db[Key].Type != "hash" {
		return -1
	}
	count := 0
	for i, f := range field {
		if _, ok := db.Db[Key].Hash[f]; !ok {
			db.Db[Key].Hash[f] = value[i]
			count++
		} else {
			db.Db[Key].Hash[f] = value[i]
		}
	}
	return count
}

func (e *Engine) EHget(selectedDb int, Key string, field string) (string, bool, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return "", false, nil
	}
	if db.Db[Key].Type != "hash" {
		return "", false, fmt.Errorf("Err WRONGTYPE  Operation against a key holding the wrong kind of value")
	}
	value, ok := db.Db[Key].Hash[field]
	if !ok {
		return "", false, nil
	}
	return value, true, nil
}

func (e *Engine) EHdel(selectedDb int, Key string, field []string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0
	}
	if db.Db[Key].Type != "hash" {
		return -1
	}
	count := 0
	for _, f := range field {
		if _, ok := db.Db[Key].Hash[f]; !ok {
			count += 0
			continue
		}
		delete(db.Db[Key].Hash, f)
		count++
	}
	if len(db.Db[Key].Hash) == 0 {
		delete(db.Db, Key)
	}
	return count
}

func (e *Engine) EHexists(selectedDb int, Key string, field string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0
	}
	if db.Db[Key].Type != "hash" {
		return -1
	}
	if _, ok := db.Db[Key].Hash[field]; !ok {
		return 0
	}
	return 1
}

func (e *Engine) EHlen(selectedDb int, Key string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return 0
	}
	if db.Db[Key].Type != "hash" {
		return -1
	}
	return len(db.Db[Key].Hash)
}
func (e *Engine) EHgetall(selectedDb int, Key string) (map[string]string, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	db := e.Databases[selectedDb]
	db.mu.Lock()
	defer db.mu.Unlock()
	if existsLocked(db, Key) == 0 {
		return map[string]string{}, false
	}
	if db.Db[Key].Type != "hash" {
		return nil, false
	}
	result := make(map[string]string, len(db.Db[Key].Hash))
	for k, v := range db.Db[Key].Hash {
		result[k] = v
	}
	return result, true
}
