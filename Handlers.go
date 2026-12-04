package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var Select int = 0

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
	if Args[1].Kind != KindInteger {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	if Args[1].Number < 16 && Args[1].Number > 0 {
		c.selectedDb = int(Args[1].Number) - 1
	} else {
		return Data{Kind: KindError, Err: errors.New("Err DB index out of range")}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleQuit(Args []Data) Data {
	return Data{Kind: KindSimpleString,
		SimpleStr: "OK",
		Close:     true}
}

func (c *Client) HandleInfo(_ []Data) Data {
	BulkStr := fmt.Sprintf("UpTime : %v\nConnectedClients : %v\nNo.Of.Keys : %v\nCommandCount : %v\n", time.Since(S.UpTime), S.connectedClients, c.KeyCount(c.selectedDb), len(commands))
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
			Opts.NX = true
		case "XX":
			if Opts.NX {
				return Opts, fmt.Errorf("Invalid Syntax. Cannot set XX and NX")
			}
			Opts.XX = true
		case "EX", "PX":
			if Opts.Expiry != 0 {
				return Opts, fmt.Errorf("Invalid Syntax")
			}
			Time, err := strconv.Atoi(Options[i])
			if err != nil || Time <= 0 {
				return Opts, fmt.Errorf("Invalid Syntax. %v is not a valid duration\n", Time)
			}
			if Options[i] == "EX" {
				Opts.Expiry = time.Duration(Time) * (1000 * time.Millisecond)
			} else {
				Opts.Expiry = time.Duration(Time) * time.Millisecond
			}

			i++

		default:
			if _, err := strconv.Atoi(Options[i]); err != nil {
				continue
			}
			return Opts, fmt.Errorf("syntax error")
		}
	}
	return Opts, nil

}

func (c *Client) HandleGet(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Value, ok := c.Eget(c.selectedDb, Key)
	return Data{Kind: KindBulkString, BulkStr: Value.BulkStr, isNull: ok}

}

func (c *Client) HandleDel(Args []Data) Data {
	count := 0
	for i := range Args[1:] {
		count += c.EDel(c.selectedDb, string(Args[i].BulkStr))
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleExists(Args []Data) Data {
	count := 0
	for i := range Args[1:] {
		count += c.EExists(c.selectedDb, string(Args[i].BulkStr))
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleMset(Args []Data) Data {
	i := 1
	j := 2
	for {
		if j >= len(Args)-1 {
			break
		}
		_ = c.Eset(c.selectedDb, string(Args[i].BulkStr), Args[j], setOptions{})
		i += 2
		j += 2
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleMget(Args []Data) Data {
	ArrData := Data{Kind: KindArray, Arr: make([]Data, 0, len(Args)-1)}
	for i := range Args[1:] {
		Value, ok := c.Eget(c.selectedDb, string(Args[i].BulkStr))
		ArrData.Arr = append(ArrData.Arr, Data{Kind: KindBulkString, BulkStr: Value.BulkStr, isNull: ok})
	}
	return ArrData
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
	return Data{Kind: KindInteger, Number: int64(val)}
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
	return Data{Kind: KindInteger, Number: int64(val)}
}

func (c *Client) HandleType(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	return Data{Kind: KindBulkString, BulkStr: []byte(c.EType(c.selectedDb, Key))}
}

func (c *Client) HandleRename(Args []Data) Data {
	OldKey := string(Args[1].BulkStr)
	NewKey := string(Args[2].BulkStr)
	if c.EExists(c.selectedDb, OldKey) == 0 {
		return Data{Kind: KindError, Err: errors.New("Err no such key")}
	}
	c.ERename(c.selectedDb, OldKey, NewKey)
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleRenameNx(Args []Data) Data {
	OldKey := string(Args[1].BulkStr)
	NewKey := string(Args[2].BulkStr)
	if c.EExists(c.selectedDb, OldKey) == 0 {
		return Data{Kind: KindError, Err: errors.New("Err no such key")}
	}
	if c.EExists(c.selectedDb, NewKey) == 1 {
		return Data{Kind: KindInteger, Number: 0}
	}
	c.ERename(c.selectedDb, OldKey, NewKey)
	return Data{Kind: KindInteger, Number: 1}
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
	for i := 0; i < 16; i++ {
		c.EFlushDb(i)
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleExpire(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Expiry, err := strconv.Atoi(string(Args[2].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	result := c.ESetExpiry(c.selectedDb, Key, Expiry*1000)
	return Data{Kind: KindInteger, Number: int64(result)}
}

func (c *Client) HandlePexpire(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Expiry, err := strconv.Atoi(string(Args[2].BulkStr))
	if err != nil {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	result := c.ESetExpiry(c.selectedDb, Key, Expiry)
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
	Values := Args[2:]
	var count int
	for i := range Values {
		count = c.ELpush(c.selectedDb, Key, Values[i])
	}
	if count < 0 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}

func (c *Client) HandleRpush(Args []Data) Data {
	Key := string(Args[1].BulkStr)
	Values := Args[2:]
	var count int
	count = c.ERpush(c.selectedDb, Key, Values)
	if count < 1 {
		return Data{Kind: KindError, Err: errors.New("Err WRONGTYPE  Operation against a key holding the wrong kind of value")}
	}
	return Data{Kind: KindInteger, Number: int64(count)}
}
