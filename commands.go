package main

import (
	"errors"
	"math"
	"strings"
)

type Command struct {
	Handler func(*Client, []Data) Data
	Arity   int
}

var commands map[string]Command

func init() {
	commands = map[string]Command{
		"PING": {
			Handler: (*Client).HandlePing,
			Arity:   -2,
		},
		"ECHO": Command{
			Handler: (*Client).HandleEcho,
			Arity:   2,
		},
		"QUIT": Command{
			Handler: (*Client).HandleQuit,
			Arity:   1,
		},
		"SELECT": {
			Handler: (*Client).HandleSelect,
			Arity:   2,
		},
		"INFO": {
			Handler: (*Client).HandleInfo,
			Arity:   -1,
		},
		"SET": {
			Handler: (*Client).HandleSet,
			Arity:   -5,
		},
		"DEL": {
			Handler: (*Client).HandleDel,
			Arity:   math.MinInt,
		},
		"EXISTS": {
			Handler: (*Client).HandleExists,
			Arity:   math.MinInt,
		},
		"MSET": {
			Handler: (*Client).HandleMset,
			Arity:   math.MinInt,
		},
		"INCR": {
			Handler: (*Client).HandleIncr,
			Arity:   2,
		},
		"DECR": {
			Handler: (*Client).HandleDecr,
			Arity:   2,
		},
		"INCRBY": {
			Handler: (*Client).HandleIncr,
			Arity:   3,
		},
		"DECRBY": {
			Handler: (*Client).HandleDecr,
			Arity:   3,
		},
		"TYPE": {
			Handler: (*Client).HandleType,
			Arity:   2,
		},
		"RENAME": {
			Handler: (*Client).HandleRename,
			Arity:   3,
		},
		"RENAMENX": {
			Handler: (*Client).HandleRenameNx,
			Arity:   3,
		},
		"DBSIZE": {
			Handler: (*Client).HandleDbSize,
			Arity:   1,
		},
		"EXPIRE": {
			Handler: (*Client).HandleExpire,
			Arity:   3,
		},
		"PEXPIRE": {
			Handler: (*Client).HandlePexpire,
			Arity:   3,
		},
		"TTL": {
			Handler: (*Client).HandleTtl,
			Arity:   2,
		},
		"PTTL": {
			Handler: (*Client).HandlePttl,
			Arity:   2,
		},
		"PERSIST": {
			Handler: (*Client).HandlePersist,
			Arity:   2,
		},
		"FLUSHDB": {
			Handler: (*Client).HandleFlushDb,
			Arity:   1,
		},
		"FLUSHALL": {
			Handler: (*Client).HandleFlushAll,
			Arity:   1,
		},
		"LPUSH": {
			Handler: (*Client).HandleLpush,
			Arity:   math.MinInt,
		},
		"RPUSH": {
			Handler: (*Client).HandleRpush,
			Arity:   math.MinInt,
		},
		"LPOP": {
			Handler: (*Client).HandleLpop,
			Arity:   -3,
		},
		"RPOP": {
			Handler: (*Client).HandleRpop,
			Arity:   -3,
		},
		"LRANGE": {
			Handler: (*Client).HandleLrange,
			Arity:   4,
		},
		"LINDEX": {
			Handler: (*Client).HandleLindex,
			Arity:   3,
		},
		"LLEN": {
			Handler: (*Client).HandleLlen,
			Arity:   2,
		},
		"LSET": {
			Handler: (*Client).HandleLset,
			Arity:   4,
		},
		"HSET": {
			Handler: (*Client).HandleHset,
			Arity:   math.MinInt,
		},
		"HGET": {
			Handler: (*Client).HandleHget,
			Arity:   3,
		},
		"HDEL": {
			Handler: (*Client).HandleHdel,
			Arity:   math.MinInt,
		},
		"HEXISTS": {
			Handler: (*Client).HandleHexists,
			Arity:   3,
		},
		"HLEN": {
			Handler: (*Client).HandleHlen,
			Arity:   2,
		},
		"HGETALL": {
			Handler: (*Client).HandleHgetall,
			Arity:   2,
		},
		"HKEYS": {
			Handler: (*Client).HandleHkeys,
			Arity:   2,
		},
		"HVALS": {
			Handler: (*Client).HandleHvals,
			Arity:   2,
		},
	}
}

func Dispatcher(client *Client, request *Data) (Data, error) {
	if request.Kind == KindArray && len(request.Arr) > 0 {
		Args := request.Arr
		handler, err := validateCommand(Args)
		if err != nil {
			return Data{}, err
		}
		Response := handler.Handler(client, Args)
		return Response, nil
	}
	return Data{}, errors.New("")
}

func validateCommand(Args []Data) (Command, error) {
	command := Args[0]
	actual := len(Args)
	switch command.Kind {
	case KindBulkString:
		handler, ok := commands[strings.ToUpper(string(command.BulkStr))]
		if !ok {
			return Command{}, errors.New("Command Does not Exist")
		}
		if !validateArity(handler.Arity, actual) {
			return Command{}, errors.New("Invalid number of Arguments")
		}
		if strings.ToUpper(string(command.BulkStr)) != "MSET" {
			return handler, nil
		}
		err := validateArgCount(actual - 1)
		if err != nil {
			return Command{}, err
		}
		return handler, nil

	default:
		return Command{}, errors.New("Invalid Command")
	}
}

func validateArity(expected int, actual int) bool {
	if expected > 0 {
		return actual == expected
	} else {
		return actual <= -expected
	}
}

func validateArgCount(length int) error {
	if length%2 == 0 {
		return nil
	}
	return errors.New("Invalid Argument Count")
}
