package main

import (
	"errors"
	"strings"
)

type Command struct {
	Handler  func(*Client, []Data) Data
	MinArity int
	MaxArity int
	IsWrite bool
}

var commands map[string]Command

func init() {
	commands = map[string]Command{
		"PING": {
			Handler:  (*Client).HandlePing,
			MinArity: 1,
			MaxArity: 2,
			IsWrite: false,
		},
		"ECHO": {
			Handler:  (*Client).HandleEcho,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"QUIT": {
			Handler:  (*Client).HandleQuit,
			MinArity: 1,
			MaxArity: 1,
			IsWrite: false,
		},
		"SELECT": {
			Handler:  (*Client).HandleSelect,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"INFO": {
			Handler:  (*Client).HandleInfo,
			MinArity: 1,
			MaxArity: 1,
			IsWrite: false,
		},
		"SET": {
			Handler:  (*Client).HandleSet,
			MinArity: 3,
			MaxArity: 5,
			IsWrite: true,
		},
		"GET": {
			Handler: (*Client).HandleGet,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"DEL": {
			Handler:  (*Client).HandleDel,
			MinArity: 2,
			MaxArity: -1,
			IsWrite: true,
		},
		"EXISTS": {
			Handler:  (*Client).HandleExists,
			MinArity: 2,
			MaxArity: -1,
			IsWrite: false,
		},
		"MSET": {
			Handler:  (*Client).HandleMset,
			MinArity: 3,
			MaxArity: -1,
			IsWrite: true,
		},
		"MGET": {
			Handler: (*Client).HandleMget,
			MinArity: 2,
			MaxArity: -1,
		},
		"INCR": {
			Handler:  (*Client).HandleIncr,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: true,
		},
		"DECR": {
			Handler:  (*Client).HandleDecr,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: true,
		},
		"INCRBY": {
			Handler:  (*Client).HandleIncr,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"DECRBY": {
			Handler:  (*Client).HandleDecr,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"TYPE": {
			Handler:  (*Client).HandleType,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"RENAME": {
			Handler:  (*Client).HandleRename,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"RENAMENX": {
			Handler:  (*Client).HandleRenameNx,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"DBSIZE": {
			Handler:  (*Client).HandleDbSize,
			MinArity: 1,
			MaxArity: 1,
			IsWrite: false,
		},
		"EXPIRE": {
			Handler:  (*Client).HandleExpire,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"PEXPIRE": {
			Handler:  (*Client).HandlePexpire,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: true,
		},
		"TTL": {
			Handler:  (*Client).HandleTtl,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"PTTL": {
			Handler:  (*Client).HandlePttl,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"PERSIST": {
			Handler:  (*Client).HandlePersist,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: true,
		},
		"FLUSHDB": {
			Handler:  (*Client).HandleFlushDb,
			MinArity: 1,
			MaxArity: 1,
			IsWrite: true,
		},
		"FLUSHALL": {
			Handler:  (*Client).HandleFlushAll,
			MinArity: 1,
			MaxArity: 1,
			IsWrite: true,
		},
		"LPUSH": {
			Handler:  (*Client).HandleLpush,
			MinArity: 3,
			MaxArity: -1,
			IsWrite: true,
		},
		"RPUSH": {
			Handler:  (*Client).HandleRpush,
			MinArity: 3,
			MaxArity: -1,
			IsWrite: true,
		},
		"LPOP": {
			Handler:  (*Client).HandleLpop,
			MinArity: 2,
			MaxArity: 3,
			IsWrite: true,
		},
		"RPOP": {
			Handler:  (*Client).HandleRpop,
			MinArity: 2,
			MaxArity: 3,
			IsWrite: true,
		},
		"LRANGE": {
			Handler:  (*Client).HandleLrange,
			MinArity: 4,
			MaxArity: 4,
			IsWrite: false,
		},
		"LINDEX": {
			Handler:  (*Client).HandleLindex,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: false,
		},
		"LLEN": {
			Handler:  (*Client).HandleLlen,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"LSET": {
			Handler:  (*Client).HandleLset,
			MinArity: 4,
			MaxArity: 4,
			IsWrite: true,
		},
		"HSET": {
			Handler:  (*Client).HandleHset,
			MinArity: 4,
			MaxArity: -1,
			IsWrite: true,
		},
		"HGET": {
			Handler:  (*Client).HandleHget,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: false,
		},
		"HDEL": {
			Handler:  (*Client).HandleHdel,
			MinArity: 3,
			MaxArity: -1,
			IsWrite: true,
		},
		"HEXISTS": {
			Handler:  (*Client).HandleHexists,
			MinArity: 3,
			MaxArity: 3,
			IsWrite: false,
		},
		"HLEN": {
			Handler:  (*Client).HandleHlen,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"HGETALL": {
			Handler:  (*Client).HandleHgetall,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"HKEYS": {
			Handler:  (*Client).HandleHkeys,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
		"HVALS": {
			Handler:  (*Client).HandleHvals,
			MinArity: 2,
			MaxArity: 2,
			IsWrite: false,
		},
	}
}

func Dispatcher(client *Client, request *Data) Data {
	if request == nil {
		return Data{Kind:KindError, Err: errors.New("Empty request")}
	}
	if request.Kind == KindArray && len(request.Arr) > 0 {
		Args := request.Arr
		handler, err := validateCommand(Args)
		if err != nil {
			return Data{Kind: KindError, Err: err}
		}
		Response := handler.Handler(client, Args)
		if S.Replay {
			return Response
		}
		if !handler.IsWrite {
			return Response
		}
		if Response.Kind != KindError {
			req := cloneData(*request)
			err = aof.Append(req, client.selectedDb)
			if err != nil {
				return Data{Kind: KindError, Err: err}
			}
		}
		return Response
	}
	return Data{Kind: KindError, Err: errors.New("Invalid request Format")}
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
		case "MSET":
			return handler, validateArgCount(actual - 1)
		case "HSET":
			return handler, validateArgCount(actual - 2)
		default:
			return handler, nil
		}

	default:
		return Command{}, errors.New("Invalid Command")
	}
}

func validateArity(min int, max int, actual int) bool {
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
