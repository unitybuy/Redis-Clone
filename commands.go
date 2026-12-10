package main

import (
	"errors"
	"strings"
)

type Command struct {
	Handler func(*Client, []Data) Data
	MinArity   int
	MaxArity	int
}

var commands map[string]Command

func init() {
	commands = map[string]Command{
		"PING": {
			Handler: (*Client).HandlePing,
			MinArity:   1,
			MaxArity: 2,
		},
		"ECHO": {
			Handler: (*Client).HandleEcho,
			MinArity:   2,
			MaxArity: 2,
		},
		"QUIT": {
			Handler: (*Client).HandleQuit,
			MinArity:   1,
			MaxArity: 1,
		},
		"SELECT": {
			Handler: (*Client).HandleSelect,
			MinArity:   2,
			MaxArity: 2,
		},
		"INFO": {
			Handler: (*Client).HandleInfo,
			MinArity:   1,
			MaxArity: 1,
		},
		"SET": {
			Handler: (*Client).HandleSet,
			MinArity:   3,
			MaxArity: 5,
		},
		"DEL": {
			Handler: (*Client).HandleDel,
			MinArity:   2,
			MaxArity: -1,
		},
		"EXISTS": {
			Handler: (*Client).HandleExists,
			MinArity:   2,
			MaxArity: -1,
		},
		"MSET": {
			Handler: (*Client).HandleMset,
			MinArity:   3,
			MaxArity: -1,
		},
		"INCR": {
			Handler: (*Client).HandleIncr,
			MinArity:   2,
			MaxArity: 2,
		},
		"DECR": {
			Handler: (*Client).HandleDecr,
			MinArity:   2,
			MaxArity: 2,
		},
		"INCRBY": {
			Handler: (*Client).HandleIncr,
			MinArity:   3,
			MaxArity: 3,
		},
		"DECRBY": {
			Handler: (*Client).HandleDecr,
			MinArity:   3,
			MaxArity: 3,
		},
		"TYPE": {
			Handler: (*Client).HandleType,
			MinArity:   2,
			MaxArity: 2,
		},
		"RENAME": {
			Handler: (*Client).HandleRename,
			MinArity:   3,
			MaxArity: 3,
		},
		"RENAMENX": {
			Handler: (*Client).HandleRenameNx,
			MinArity:   3,
			MaxArity: 3,
		},
		"DBSIZE": {
			Handler: (*Client).HandleDbSize,
			MinArity:   1,
			MaxArity: 1,
		},
		"EXPIRE": {
			Handler: (*Client).HandleExpire,
			MinArity:   3,
			MaxArity: 3,
		},
		"PEXPIRE": {
			Handler: (*Client).HandlePexpire,
			MinArity:   3,
			MaxArity: 3,
		},
		"TTL": {
			Handler: (*Client).HandleTtl,
			MinArity:   2,
			MaxArity: 2,
		},
		"PTTL": {
			Handler: (*Client).HandlePttl,
			MinArity:   2,
			MaxArity: 2,
		},
		"PERSIST": {
			Handler: (*Client).HandlePersist,
			MinArity:   2,
			MaxArity: 2,
		},
		"FLUSHDB": {
			Handler: (*Client).HandleFlushDb,
			MinArity:   1,
			MaxArity: 1,
		},
		"FLUSHALL": {
			Handler: (*Client).HandleFlushAll,
			MinArity:   1,
			MaxArity: 1,
		},
		"LPUSH": {
			Handler: (*Client).HandleLpush,
			MinArity:   3,
			MaxArity: -1,
		},
		"RPUSH": {
			Handler: (*Client).HandleRpush,
			MinArity:   3,
			MaxArity: -1,
		},
		"LPOP": {
			Handler: (*Client).HandleLpop,
			MinArity:   2,
			MaxArity: 3,
		},
		"RPOP": {
			Handler: (*Client).HandleRpop,
			MinArity:   2,
			MaxArity: 3,
		},
		"LRANGE": {
			Handler: (*Client).HandleLrange,
			MinArity:   4,
			MaxArity: 4,
		},
		"LINDEX": {
			Handler: (*Client).HandleLindex,
			MinArity:   3,
			MaxArity: 3,
		},
		"LLEN": {
			Handler: (*Client).HandleLlen,
			MinArity:   2,
			MaxArity: 2,
		},
		"LSET": {
			Handler: (*Client).HandleLset,
			MinArity:   4,
			MaxArity: 4,
		},
		"HSET": {
			Handler: (*Client).HandleHset,
			MinArity:   4,
			MaxArity: -1,
		},
		"HGET": {
			Handler: (*Client).HandleHget,
			MinArity:   3,
			MaxArity: 3,
		},
		"HDEL": {
			Handler: (*Client).HandleHdel,
			MinArity:   3,
			MaxArity: -1,
		},
		"HEXISTS": {
			Handler: (*Client).HandleHexists,
			MinArity:   3,
			MaxArity: 3,
		},
		"HLEN": {
			Handler: (*Client).HandleHlen,
			MinArity:   2,
			MaxArity: 2,
		},
		"HGETALL": {
			Handler: (*Client).HandleHgetall,
			MinArity:   2,
			MaxArity: 2,
		},
		"HKEYS": {
			Handler: (*Client).HandleHkeys,
			MinArity:   2,
			MaxArity: 2,
		},
		"HVALS": {
			Handler: (*Client).HandleHvals,
			MinArity:   2,
			MaxArity: 2,
		},
	}
}

func Dispatcher(client *Client, request *Data) (Data, error) {
	if request == nil {
		return Data{}, errors.New("Empty request")
	}
	if request.Kind == KindArray && len(request.Arr) > 0 {
		Args := request.Arr
		handler, err := validateCommand(Args)
		if err != nil {
			return Data{}, err
		}
		Response := handler.Handler(client, Args)
		return Response, nil
	}
	return Data{}, errors.New("Invalid request Format")
}

func validateCommand(Args []Data) (Command, error) {
	if len(Args) == 0 {
		return Command{}, errors.New("Empty command")
	}
	command := Args[0]
	actual := len(Args)
	switch command.Kind {
	case KindBulkString:
		handler, ok := commands[strings.ToUpper(string(command.BulkStr))]
		if !ok {
			return Command{}, errors.New("Command Does not Exist")
		}
		if !validateArity(handler.MinArity, handler.MaxArity, actual) {
			return Command{}, errors.New("Invalid number of Arguments")
		}
		switch strings.ToUpper(string(command.BulkStr)) {
		case "MSET", "HSET":
			return handler, validateArgCount(actual-1)
		default:
			return handler, nil
		}
		

	default:
		return Command{}, errors.New("Invalid Command")
	}
}

func validateArity(min int,max int, actual int) bool {
	if actual < min {
		return false
	}
	if max != -1 && actual > max {
		return false
	}
	return true
}

func validateArgCount(length int) error {
	if length%2 == 0 {
		return nil
	}
	return errors.New("Invalid Argument Count")
}
