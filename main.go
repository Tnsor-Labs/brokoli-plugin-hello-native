package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
)

func emit(v any) { b, _ := json.Marshal(v); fmt.Println(string(b)) }

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[len(os.Args)-1]
	}
	switch cmd {
	case "spec":
		emit(map[string]any{
			"protocol_version": 1, "name": "example-hello-native", "version": "0.1.0",
			"description": "A native hello-world source",
			"node_types": []map[string]any{{"type": "source_hello_native", "kind": "source", "display_name": "Hello Native Source"}},
		})
	case "check":
		emit(map[string]any{"type": "status", "status": "ok"})
	case "discover":
		emit(map[string]any{"type": "stream", "stream": map[string]any{"name": "greetings", "mode": "full"}})
	case "read":
		emit(map[string]any{"type": "record", "data": map[string]any{"id": 0, "message": fmt.Sprintf("hello from %s/%s", runtime.GOOS, runtime.GOARCH)}})
		emit(map[string]any{"type": "state", "value": map[string]any{"cursor": 1}})
	default:
		emit(map[string]any{"type": "error", "message": "unknown command " + cmd})
		os.Exit(1)
	}
}
