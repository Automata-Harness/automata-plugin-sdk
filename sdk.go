// Package sdk is the reusable Go protocol surface for Automata UI plugins.
package sdk

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Request is one JSON-RPC line from the Rust plugin host.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// Response is one JSON-RPC line back to the Rust plugin host.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is a protocol error returned to the host.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Handler answers one plugin method.
type Handler func(method string, params json.RawMessage) (any, error)

// Serve runs the line-delimited plugin loop until shutdown or EOF.
func Serve(handler Handler) error {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		result, err := handler(req.Method, req.Params)
		resp := Response{JSONRPC: "2.0", ID: req.ID}
		if err != nil {
			resp.Error = &Error{Code: -32602, Message: err.Error()}
		} else {
			resp.Result = result
		}
		payload, _ := json.Marshal(resp)
		_, _ = writer.Write(payload)
		_ = writer.WriteByte('\n')
		_ = writer.Flush()
		if req.Method == "plugin.shutdown" {
			return nil
		}
	}
}

// ErrUnknownMethod is returned for an unsupported plugin method.
var ErrUnknownMethod = errors.New("unknown plugin method")
