package main

import "errors"

var Select int = 0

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

func (c *Client) HandleEcho( Args []Data) Data {
	return Data{Kind: KindBulkString,
		BulkStr: Args[1].BulkStr}
}

func (c *Client) HandleSelect( Args []Data) Data {
	if Args[1].Kind != KindInteger {
		return Data{Kind: KindError, Err: errors.New("Err value is not integer")}
	}
	if Args[1].Number < 16 && Args[1].Number > 0{
	c.selectedDb = int(Args[1].Number) - 1
	}else {
		return Data{Kind: KindError, Err: errors.New("Err DB index out of range")}
	}
	return Data{Kind: KindSimpleString, SimpleStr: "OK"}
}

func (c *Client) HandleQuit( Args []Data) Data {
	return Data{Kind: KindSimpleString,
		SimpleStr: "OK",
		Close:     true}
}

func (c *Client)  HandleInfo(Args []Data) Data {
	return Data{}
}

func (c *Client)  HandleSet( Args []Data) Data {
	/*Key := Args[1]
	Value := Args[2]
	Option := []Data{}
	if len(Args) > 3{
		Option = Args[3:]
	}*/
	//e.Eset(Key, Value, Option)
	return Data{}
}

func (c *Client) HandleGet(Args []Data) Data {
	Key := Args[1]
	Value := Args[2]
	bulkStr, ok := c.Eget(c.selectedDb, Key, Value)
	return Data{Kind: KindBulkString, BulkStr: bulkStr, isNull: ok}

}


