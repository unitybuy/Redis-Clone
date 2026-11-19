package main

import "errors"

var Select int = 0

func HandlePing(e *Engine, Args []Data) Data {
	if len(Args) == 2 {
		return Data{Kind: KindBulkString,
			BulkStr: Args[1].BulkStr,
		}
	} else {
		return Data{Kind: KindSimpleString,
			SimpleStr: "PONG"}
	}
}

func HandleEcho(e *Engine, Args []Data) Data {
	return Data{Kind: KindBulkString,
		BulkStr: Args[1].BulkStr}
}

func HandleSelect(e *Engine, Args []Data) Data {
	if Args[1].Kind != KindInteger {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	if Args[1].Number < 16 && Args[1].Number > 0{
	Select = int(Args[1].Number) - 1
	}else {
		return Data{Kind: KindError, Err: errors.New("Err DB index out of range")}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func HandleQuit(e *Engine, Args []Data) Data {
	return Data{Kind: KindSimpleString,
		SimpleStr: "OK",
		Close:     true}
}

func HandleInfo(e *Engine, Args []Data) Data {
	return Data{}
}

func HandleSet(e *Engine, Args []Data) Data {
	/*Key := Args[1]
	Value := Args[2]
	Option := []Data{}
	if len(Args) > 3{
		Option = Args[3:]
	}*/
	//e.Eset(Key, Value, Option)
	return Data{}
}

func HandleGet(e *Engine, Args []Data) Data {
	Key := Args[1]
	Bulk, Isnull := e.Eget(Select, Key)
	return Data{Kind: KindBulkString,
	BulkStr: Bulk,
	isNull: Isnull,}
}


