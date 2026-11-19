package  main

type Database struct {
	Db map[string]Data
}

type Engine struct {
	Databases [16]*Database
}

func NewEngine() *Engine {
	engine := Engine{}
	for i := range engine.Databases{
		engine.Databases[i] = &Database{Db: make(map[string]Data)}
	}
	return &engine
}

func (e *Engine) Eget (selectedDb int, Key Data, Value Data) ([]byte, bool){
	value, ok :=  e.Databases[selectedDb].Db[string(Key.BulkStr)]
	if !ok {
		return nil, ok
	}
	return value.BulkStr, ok
}


