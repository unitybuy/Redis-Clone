package main

import (
	"errors"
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
		handler, ok := commands[strings.ToLower(string(command.BulkStr))]
		if ok == true {
			if !validateArity(handler.Arity, actual) {
				return Command{}, errors.New("Invalid number of Arguments")
			}
			return handler, nil
		}
		return Command{}, errors.New("Command Does not Exist")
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
