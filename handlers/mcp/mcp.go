// Package mcp serves the operations catalogue as a Model Context Protocol server
// (Streamable HTTP transport, JSON responses) at /api/mcp, authenticated with the user's API token.
package mcp

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"app/models"
	"app/operations"
)

const (
	latestProtocol  = "2025-06-18"
	maxMCPBodyBytes = 6 << 20
)

var supportedProtocols = []string{"2025-11-25", latestProtocol, "2025-03-26", "2024-11-05"}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// Store answers one JSON-RPC message.
func Store(r *web.Request) *web.Response {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxMCPBodyBytes+1))
	if err != nil {
		return reply(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "Parse error"}})
	}
	if len(raw) > maxMCPBodyBytes {
		return reply(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32600, "Request too large"}})
	}

	var req request
	if err := json.Unmarshal(raw, &req); err != nil {
		return reply(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "Parse error"}})
	}

	if len(req.ID) == 0 {
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	result, failure := dispatch(r, req)

	return reply(response{JSONRPC: "2.0", ID: req.ID, Result: result, Error: failure})
}

// Show tells clients that this server doesn't open server-sent event streams.
func Show(*web.Request) *web.Response {
	return web.Abort(http.StatusMethodNotAllowed)
}

func dispatch(r *web.Request, req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)

		version := latestProtocol
		if slices.Contains(supportedProtocols, params.ProtocolVersion) {
			version = params.ProtocolVersion
		}

		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "maileguak", "title": "Maileguak", "version": laravel.Version},
			"instructions": "Maileguak unibertsitateko ikus-entzunezko materialaren maileguak eta gelen erreserbak kudeatzen ditu. " +
				"Datak RFC 3339 formatuan doaz, ordu-eremuarekin. Begiratu erabilgarritasuna erreserbatu aurretik. " +
				"72 ordu baino gehiagoko erreserbak eta baimena behar duten espazioenak onartzeke geratzen dira.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools(models.CurrentUser(r))}, nil
	case "tools/call":
		return call(r, req.Params)
	default:
		return nil, &rpcError{-32601, "Method not found: " + req.Method}
	}
}

func tools(user *models.User) []map[string]any {
	var out []map[string]any

	for _, op := range operations.All() {
		if len(op.Roles) > 0 && !user.HasRole(op.Roles...) {
			continue
		}

		properties := map[string]any{}
		required := []string{}
		for _, param := range op.Params {
			schema := param.Schema
			if schema == nil {
				schema = map[string]any{"type": param.Type, "description": param.Description}
				if len(param.Enum) > 0 {
					schema["enum"] = param.Enum
				}
			}
			properties[param.Name] = schema
			if param.Required {
				required = append(required, param.Name)
			}
		}

		out = append(out, map[string]any{
			"name":        toolName(op.Name),
			"description": op.Summary,
			"inputSchema": map[string]any{"type": "object", "properties": properties, "required": required},
			"annotations": map[string]any{"readOnlyHint": op.ReadOnly, "destructiveHint": op.Destructive},
		})
	}

	return out
}

func call(r *web.Request, raw json.RawMessage) (any, *rpcError) {
	var params struct {
		Name      string          `json:"name"`
		Arguments operations.Args `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{-32602, "Invalid params"}
	}

	op, ok := findByTool(params.Name)
	if !ok {
		return nil, &rpcError{-32602, "Unknown tool: " + params.Name}
	}

	result, err := operations.Call(r, op, models.CurrentUser(r), params.Arguments)
	if err != nil {
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": operations.Message(err)}},
			"isError": true,
		}, nil
	}

	text, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, &rpcError{-32603, "Internal error"}
	}

	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(text)}},
		"isError": false,
	}, nil
}

func findByTool(name string) (operations.Operation, bool) {
	for _, op := range operations.All() {
		if op.Name == name || toolName(op.Name) == name {
			return op, true
		}
	}

	return operations.Operation{}, false
}

func toolName(operation string) string {
	return strings.ReplaceAll(operation, ".", "_")
}

func reply(res response) *web.Response {
	return web.JSON(res)
}
