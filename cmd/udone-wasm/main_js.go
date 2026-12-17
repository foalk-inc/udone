//go:build js && wasm

// Command udone-wasm exposes udone's playground compiler to a browser Web Worker.
package main

import (
	"context"
	"encoding/json"
	"syscall/js"

	"github.com/foalk-inc/udone/internal/play"
)

func main() {
	var builder play.Builder
	api := js.Global().Get("Object").New()
	api.Set("build", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return marshalError("missing request")
		}
		var req play.Request
		if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
			return marshalError("invalid request: " + err.Error())
		}
		resp := builder.Build(context.Background(), req)
		out, err := json.Marshal(resp)
		if err != nil {
			return marshalError(err.Error())
		}
		return string(out)
	}))
	js.Global().Set("__udone", api)
	if ready := js.Global().Get("__udoneReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}

func marshalError(msg string) string {
	out, _ := json.Marshal(play.Response{OK: false, Error: msg})
	return string(out)
}
