package agent

import "context"

// addArgs — параметры инструмента, теги задают JSON-схему для модели.
type addArgs struct {
	A int `json:"a" jsonschema:"required" jsonschema_description:"первое слагаемое"`
	B int `json:"b" jsonschema:"required" jsonschema_description:"второе слагаемое"`
}

func add(_ context.Context, in addArgs) (int, error) {
	return in.A + in.B, nil
}
