package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type setOptions struct {
	NX     bool
	XX     bool
	Expiry time.Duration
}

func (c *Client) HandlePing(Args []Data) Data {
	if len(Args) == 2 {
		return Data{Kind: KindBulkString,
			BulkStr: Args[1].BulkStr,
		}
	} else {
		return Data{Kind: KindSimpleString,
			SimpleStr: "PONG"}
	}
}

func (c *Client) HandleEcho(Args []Data) Data {
	return Data{Kind: KindBulkString,
		BulkStr: Args[1].BulkStr}
}

func (c *Client) HandleSelect(Args []Data) Data {
	Select, err := strconv.Atoi(string(Args[1].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not an integer")}
	}
	if Select < 16 && Select >= 0 {
		c.selectedDb = Select
	} else {
		return Data{Kind: KindError, Err: errors.New("Err DB index out of range")}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleQuit(Args []Data) Data {
	c.close = true
	return Data{Kind: KindSimpleString,
		SimpleStr: "OK",
	}
}

func (c *Client) HandleInfo(_ []Data) Data {
	BulkStr := fmt.Sprintf("UpTime : %v\nConnectedClients : %v\nNo.Of.Keys : %v\nCommandCount : %v\n", time.Since(S.UpTime), S.connectedClients.Load(), c.KeyCount(c.selectedDb), len(commands))
	return Data{Kind: KindBulkString, BulkStr: []byte(BulkStr)}
}

func (c *Client) HandleSet(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Value := Args[2]
	var Option []string
	if len(Args) > 3 {
		Option = make([]string, len(Args)-3)
		for i, value := range Args[3:] {
			Option[i] = string(value.BulkStr)
		}
	}
	Opts, err := handleOptions(Option)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	ok := c.Eset(c.selectedDb, Key, Value, Opts)
	if ok < 0 {
		return Data{Kind: KindBulkString, isNull: true}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func handleOptions(Options []string) (setOptions, error) {
	Opts := setOptions{}
	for i := 0; i < len(Options); i++ {
		switch strings.ToUpper(Options[i]) {
		case "NX":
			if Opts.XX {
				return Opts, fmt.Errorf("Invalid Syntax. Cannot set XX and NX")
			}
			if Opts.NX {
				return Opts, fmt.Errorf("syntax error")
			}
			Opts.NX = true
		case "XX":
			if Opts.NX {
				return Opts, fmt.Errorf("Invalid Syntax. Cannot set XX and NX")
			}
			if Opts.XX {
				return Opts, fmt.Errorf("syntax error")
			}
			Opts.XX = true
		case "EX", "PX":
			if Opts.Expiry != 0 || i+1 >= len(Options) {
				return Opts, fmt.Errorf("Invalid Syntax")
			}
			var unit time.Duration
			if strings.ToUpper(Options[i]) == "EX" {
				unit = time.Second
			} else {
				unit = time.Millisecond

			}
			duration, err := parseDuration(Options[i+1], unit)
			if err != nil {
				return Opts, err
			}
			Opts.Expiry = duration
			i++
		default:
			return Opts, fmt.Errorf("syntax error")
		}
	}
	return Opts, nil

}

func (c *Client) HandleGet(args []Data) Data {
    Key := string(args[1].BulkStr)

    Value, ok := c.Eget(c.selectedDb, Key)

    if !ok {
        return Data{
            Kind:   KindBulkString,
            isNull: true,
        }
    }

    return Value
}

func (c *Client) HandleDel(Args []Data) Data {
	keys := make([]string, len(Args[1:]))
	for i := 1; i < len(Args); i++ {
		keys[i-1] = string(Args[i].BulkStr)
	}
	count := c.EDel(c.selectedDb, keys)
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleExists(Args []Data) Data {
	Keys := make([]string, len(Args[1:]))
	for i := 1; i < len(Args); i++ {
		Keys[i-1] = string(Args[i].BulkStr)
	}
	count := c.EExists(c.selectedDb, Keys)
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleMset(Args []Data) Data {
	if len(Args)%2 == 0 {
		return Data{
			Kind: KindError,
			Err:  errors.New("Err wrong number of arguments for 'mset' command"),
		}
	}
	Keys := make([]string, len(Args[1:])/2)
	Values := make([]Data, len(Args[1:])/2)
	for i, j := 1, 0; i+1 < len(Args); i, j = i+2, j+1 {
		Keys[j] = string(Args[i].BulkStr)
		Values[j] = cloneData(Args[i+1])
	}
	c.EMset(c.selectedDb, Keys, Values)
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleMget(Args []Data) Data {
	keys := make([]string, len(Args)-1)
	for i := 1; i < len(Args); i++ {
		keys[i-1] = string(Args[i].BulkStr)
	}
	result := c.EMget(c.selectedDb, keys)
	return result
}

func (c *Client) HandleIncr(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	add := []byte("1")
	if len(Args) > 2 {
		add = Args[2].BulkStr
	}
	val, err := c.EIncr(c.selectedDb, Key, add)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	return Data{Kind: KindInteger, Number: val}
}

func (c *Client) HandleDecr(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	diff := []byte("1")
	var err error
	if len(Args) > 2 {
		diff = Args[2].BulkStr
	}
	val, err := c.EDecr(c.selectedDb, Key, diff)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	return Data{Kind: KindInteger, Number: val}
}

func (c *Client) HandleType(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	return Data{Kind: KindSimpleString, SimpleStr: c.EType(c.selectedDb, Key)}
}

func (c *Client) HandleRename(Args []Data) Data {
	OldKey := string(Args[1].BulkStr)
	NewKey := string(Args[2].BulkStr)

	err := c.ERename(c.selectedDb, OldKey, NewKey)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleRenameNx(Args []Data) Data {
	OldKey := string(Args[1].BulkStr)
	NewKey := string(Args[2].BulkStr)
	n := c.ERenameNx(c.selectedDb, OldKey, NewKey)
	if n == -1 {
		return Data{Kind: KindError, Err: errors.New("ERR no such key")}
	}
	return Data{Kind: KindInteger, Number: int64(n)}
}

func (c *Client) HandleDbSize(Args []Data) Data {
	count := c.EDbSize(c.selectedDb)
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleFlushDb(Args []Data) Data {
	c.EFlushDb(c.selectedDb)
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleFlushAll(Args []Data) Data {
	c.EFlushAll()
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleExpire(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	seconds, err := strconv.ParseInt(string(Args[2].BulkStr), 10, 64)
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	if seconds <= 0 {
		result := c.EDel(c.selectedDb, []string{Key})
		return Data{Kind: KindInteger, Number: result}
	}
	expiry, err := parseDuration(strconv.FormatInt(seconds, 10), time.Second)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	result := c.ESetExpiry(c.selectedDb, Key, expiry)
	return Data{Kind: KindInteger, Number: int64(result)}
}

func (c *Client) HandlePexpire(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	milliSeconds, err := strconv.ParseInt(string(Args[2].BulkStr), 10, 64)
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	if milliSeconds <= 0 {
		result := c.EDel(c.selectedDb, []string{Key})
		return Data{Kind: KindInteger, Number: result}
	}
	expiry, err := parseDuration(strconv.FormatInt(milliSeconds, 10), time.Millisecond)
	if err != nil {
		return Data{Kind: KindError, Err: err}
	}
	result := c.ESetExpiry(c.selectedDb, Key, expiry)
	return Data{Kind: KindInteger, Number: int64(result)}
}

func (c *Client) HandleTtl(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	time := c.ETtl(c.selectedDb, Key)
	return Data{Kind: KindInteger, Number: time}
}

func (c *Client) HandlePttl(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	time := c.EPttl(c.selectedDb, Key)
	return Data{Kind: KindInteger, Number: time}
}

func (c *Client) HandlePersist(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	result := c.EPersist(c.selectedDb, Key)
	return Data{Kind: KindInteger, Number: int64(result)}
}

func (c *Client) HandleLpush(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Values := slices.Clone(Args[2:])
	slices.Reverse(Values)
	var count int
	count = c.ELpush(c.selectedDb, Key, Values)
	if count < 0 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleRpush(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Values := make([]Data, len(Args)-2)
	for i := 2; i < len(Args); i++ {
		Values[i-2] = cloneData(Args[i])
	}
	var count int
	count = c.ERpush(c.selectedDb, Key, Values)
	if count < 1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}
func (c *Client) HandleLpop(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	count := 1
	if len(Args) > 2 {
		n, err := strconv.Atoi(string(Args[2].BulkStr))
		if err != nil {
			return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
		}
		count = n
	}
	if count < 0 {
		return Data{Kind: KindError, Err: errors.New("Err value is out of range, must be positive")}
	}
	Value, ok := c.ELpop(c.selectedDb, Key, count)
	if !ok {
		if Value == nil {
			return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
		}
		if len(Args) <= 2 {
			return Data{Kind: KindBulkString, isNull: true}
		}
		return Data{Kind: KindArray, isNull: true}
	}
	if len(Args) <= 2 {
		return Data{Kind: KindBulkString, BulkStr: Value[0].BulkStr}
	}
	return Data{Kind: KindArray, Arr: Value}
}

func (c *Client) HandleRpop(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	count := 1
	if len(Args) > 2 {
		n, err := strconv.Atoi(string(Args[2].BulkStr))
		if err != nil {
			return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
		}
		count = n
	}
	if count < 0 {
		return Data{Kind: KindError, Err: errors.New("Err value is out of range, must be positive")}
	}
	Value, ok := c.ERpop(c.selectedDb, Key, count)
	if !ok {
		if Value == nil {
			return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
		}
		if len(Args) <= 2 {
			return Data{Kind: KindBulkString, isNull: true}
		}
		return Data{Kind: KindArray, isNull: true}
	}
	if len(Args) <= 2 {
		return Data{Kind: KindBulkString, BulkStr: Value[0].BulkStr}
	}
	return Data{Kind: KindArray, Arr: Value}
}
func (c *Client) HandleLrange(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Start, err := strconv.Atoi(string(Args[2].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
	}
	End, err := strconv.Atoi(string(Args[3].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
	}
	Value, ok := c.ELrange(c.selectedDb, Key, Start, End)
	if !ok {
		if Value != nil {
			return Data{Kind: KindArray, Arr: []Data{}}
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value OR key does not exist")}
	}
	return Data{Kind: KindArray, Arr: Value}
}
func (c *Client) HandleLlen(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Value, ok := c.ELlen(c.selectedDb, Key)
	if !ok {
		if Value == -1 {
			return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
		}
		return Data{Kind: KindInteger, Number: 0}
	}
	return Data{Kind: KindInteger, Number: int64(Value)}
}

func (c *Client) HandleLindex(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Index, err := strconv.Atoi(string(Args[2].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
	}
	Value, ok := c.ELindex(c.selectedDb, Key, Index)
	if !ok {
		if Value.isNull {
			return Value
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value OR index out of range")}
	}
	return Value
}
func (c *Client) HandleLset(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Index, err := strconv.Atoi(string(Args[2].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not an integer or out of range")}
	}
	Value := Args[3]
	Result, ok := c.ELset(c.selectedDb, Key, Index, Value)
	if !ok {
		if Result.isNull {
			return Data{Kind: KindError, Err: errors.New("Err no such key")}
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value OR index out of range")}
	}
	if Result.isNull {
		return Data{Kind: KindError, Err: errors.New("Err index out of range")}
	}
	return Result
}

func (c *Client) HandleHset(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	if len(Args)%2 != 0 {
		return Data{Kind: KindError, Err: errors.New("ERR wrong number of arguments for 'hset' command")}
	}
	count := 0
	Fields := make([]string, (len(Args)/2)-1)
	Values := make([]string, (len(Args)/2)-1)
	for i, j := 2, 0; i < len(Args); i, j = i+2, j+1 {
		Fields[j] = string(Args[i].BulkStr)
		Values[j] = string(Args[i+1].BulkStr)
	}
	count = c.EHset(c.selectedDb, Key, Fields, Values)
	if count == -1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleHget(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Field := string(Args[2].BulkStr)
	Value, ok, err := c.EHget(c.selectedDb, Key, Field)
	if !ok {
		if err != nil {
			return Data{Kind: KindError, Err: err}
		}
		return Data{Kind: KindBulkString, isNull: !ok}
	}
	return Data{Kind: KindBulkString, BulkStr: []byte(Value)}
}

func (c *Client) HandleHdel(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Fields := make([]string, len(Args)-2)
	for i := 2; i < len(Args); i++ {
		Fields[i-2] = string(Args[i].BulkStr)
	}
	n := c.EHdel(c.selectedDb, Key, Fields)
	if n == -1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(n)}
}

func (c *Client) HandleHexists(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Field := string(Args[2].BulkStr)
	count := c.EHexists(c.selectedDb, Key, Field)
	if count == -1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleHlen(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	count := c.EHlen(c.selectedDb, Key)
	if count == -1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleHgetall(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	hash, ok := c.EHgetall(c.selectedDb, Key)
	if !ok {
		if hash != nil {
			return Data{Kind: KindArray, Arr: []Data{}}
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	ArrData := Data{Kind: KindArray, Arr: make([]Data, 0, len(hash)*2)}
	for field, value := range hash {
		ArrData.Arr = append(ArrData.Arr, Data{Kind: KindBulkString, BulkStr: []byte(field)})
		ArrData.Arr = append(ArrData.Arr, Data{Kind: KindBulkString, BulkStr: []byte(value)})
	}
	return ArrData
}

func (c *Client) HandleHkeys(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	hash, ok := c.EHgetall(c.selectedDb, Key)
	if !ok {
		if hash != nil {
			return Data{Kind: KindArray, Arr: []Data{}}
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	ArrData := Data{Kind: KindArray, Arr: make([]Data, 0, len(hash))}
	for field := range hash {
		ArrData.Arr = append(ArrData.Arr, Data{Kind: KindBulkString, BulkStr: []byte(field)})
	}
	return ArrData
}

func (c *Client) HandleHvals(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	hash, ok := c.EHgetall(c.selectedDb, Key)
	if !ok {
		if hash != nil {
			return Data{Kind: KindArray, Arr: []Data{}}
		}
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	ArrData := Data{Kind: KindArray, Arr: make([]Data, 0, len(hash))}
	for _, value := range hash {
		ArrData.Arr = append(ArrData.Arr, Data{Kind: KindBulkString, BulkStr: []byte(value)})
	}
	return ArrData
}
