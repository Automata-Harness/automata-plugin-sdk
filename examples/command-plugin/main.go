// SPDX-License-Identifier: MIT OR Apache-2.0
// Example Automata Go plugin using the typed SDK registration and command helpers.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	sdk "github.com/Automata-Harness/automata-plugin-sdk"
)

func reply(id any, result any) {
	data, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	fmt.Println(string(data))
}

func main() {
	manifest, err := sdk.NewManifest("example-command", "0.1.0", "main.go",
		[]string{"tool:register", "command:register", "hook:observe", "interceptor:register"},
		map[sdk.Target][]string{sdk.TargetTUI: {"ui:pane", "ui:keys"}})
	if err != nil {
		panic(err)
	}
	register := map[string]any{
		"name":    manifest.Name,
		"version": manifest.Version,
		"tools":   []map[string]any{{"name": "hello", "description": "Say hello"}},
		"commands": []map[string]any{{
			"id": "example-command.hello", "title": "Hello", "description": "Say hello",
			"contexts": []string{"global", "palette", "slash"}, "surfaces": []string{"tui"},
			"palette": true, "slash": "/hello", "keys": []string{"alt+h"},
		}},
		"interceptors": []map[string]any{{"id": "example-command.naming", "point": "session_naming", "priority": 10}},
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var request map[string]any
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			continue
		}
		id := request["id"]
		method, _ := request["method"].(string)
		switch method {
		case "plugin.register":
			reply(id, register)
		case "tool.call":
			reply(id, map[string]any{"output": "hello"})
		case "command.invoke":
			reply(id, map[string]any{"ok": true, "effects": []map[string]any{{"type": "notify", "text": "example hello"}}})
		case "hook.event":
			reply(id, map[string]any{"observed": true})
		case "interceptor.invoke":
			reply(id, map[string]any{"decision": "allow"})
		case "plugin.shutdown":
			reply(id, map[string]any{"bye": true})
			return
		default:
			reply(id, map[string]any{"error": "unknown method"})
		}
	}
}
