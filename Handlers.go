package main


func HandlePing(Args []Data) Data {
	if len(Args) == 2 {
		return Data{Kind: KindBulkString,
	BulkStr: Args[1].BulkStr,
	}
	}else {
		return Data{Kind:KindSimpleString,
		SimpleStr: "PONG",}
	}
}

func HandleEcho(Args []Data) Data {
	return Data{}
}

func HandleSelect(Args []Data) Data {
	return Data{}
}

func HandleQuit(Args []Data) Data {
	return Data{}
}

func HandleInfo(Args []Data) Data {
	return Data{}
}