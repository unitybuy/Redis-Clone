package main

import ("errors"
"strings")

type Command struct {
	Handler func(e *Engine, args []Data) Data
	Arity int
}
var commands =  map[string]Command{
		"PING":{
			Handler: HandlePing,
			Arity: -2,
		},
		"ECHO": Command{
			Handler: HandleEcho,
			Arity: 2,
		},
		"QUIT": Command{
			Handler: HandleQuit,
			Arity: 1,
		},
		"SELECT": {
			Handler: HandleSelect,
			Arity: 2,
		},
		"INFO": {
			Handler: HandleInfo,
			Arity: -1,
		},
		"SET": {
			Handler: HandleSet,
			Arity: -5,
		},
	}

func Dispatcher(request *Data) (Data ,error){
	if request.Kind == KindArray && len(request.Arr) > 0 {
		Args := request.Arr
		handler, err := validateCommand(Args)
		if err != nil {
			return Data{},err
		}
		e := NewEngine()
		Response := handler.Handler(e, Args)
		return Response, nil
	}
	return Data{}, errors.New("")
}

func validateCommand(Args []Data) (Command, error) {
	command := Args[0]
	actual := len(Args)
	switch command.Kind {
	case KindBulkString:
		handler, ok  := commands[strings.ToLower(string(command.BulkStr))]
		if  ok == true {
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

func validateArity(expected int, actual int ) bool{
	if expected > 0 {
		return actual == expected
	}else {
		return actual <= -expected
	}
}


