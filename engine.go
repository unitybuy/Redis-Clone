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

func (e *Engine) Eget(i int, Key Data) ([]byte, bool) {
	value, ok :=  e.Databases[i].Db[string(Key.BulkStr)]
	if !ok {
		return nil, ok
	}
	return value.BulkStr, ok
}


