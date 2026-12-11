package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"expense-tracker/internal/models"
)

// Server exposes the embedded MCP Streamable HTTP JSON-RPC 2.0 endpoint at /mcp.
type Server struct {
	auth  *Authenticator
	ops   *OpsService
	tools map[string]toolEntry
}

// NewServer constructs an embedded MCP Server with all registered tools.
func NewServer(auth *Authenticator, ops *OpsService) *Server {
	s := &Server{
		auth: auth,
		ops:  ops,
	}
	s.tools = s.buildToolRegistry()
	return s
}

// Ops returns the underlying OpsService so HTTP handlers can reuse the same logic.
func (s *Server) Ops() *OpsService {
	return s.ops
}

// ServeHTTP handles Streamable HTTP MCP requests (POST /mcp).
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	actor, err := s.auth.Authenticate(r)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(RPCResponse{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: -32001, Message: err.Error()},
		})
		return
	}

	var req RPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPC(w, http.StatusBadRequest, RPCResponse{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: ErrCodeParseError, Message: "invalid JSON payload: " + err.Error()},
		})
		return
	}

	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		writeRPC(w, http.StatusBadRequest, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeInvalidRequest, Message: "jsonrpc must be 2.0"},
		})
		return
	}

	// JSON-RPC notifications (no ID) return 202 Accepted per MCP Streamable HTTP spec
	if len(req.ID) == 0 || req.Method == "notifications/initialized" {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		writeRPC(w, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{"listChanged": false},
				},
				"serverInfo": map[string]interface{}{
					"name":    "income-expense-mcp",
					"version": "1.0.0",
				},
				"actor": map[string]interface{}{
					"userId":    actor.UserID,
					"username":  actor.Username,
					"groupId":   actor.GroupID,
					"groupName": actor.GroupName,
					"groupRole": actor.GroupRole,
				},
			},
		})

	case "ping":
		writeRPC(w, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		})

	case "tools/list":
		list := make([]ToolDefinition, 0, len(s.tools))
		for _, entry := range s.tools {
			list = append(list, entry.def)
		}
		sort.Slice(list, func(i, j int) bool {
			return list[i].Name < list[j].Name
		})
		writeRPC(w, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": list,
			},
		})

	case "tools/call":
		var params CallToolParams
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			writeRPC(w, http.StatusBadRequest, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInvalidParams, Message: "invalid tools/call params"},
			})
			return
		}

		entry, ok := s.tools[params.Name]
		if !ok {
			writeRPC(w, http.StatusOK, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeMethodNotFound, Message: fmt.Sprintf("unknown tool %q", params.Name)},
			})
			return
		}

		if !hasMinGroupRole(actor, entry.minRole) {
			writeRPC(w, http.StatusOK, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: CallToolResult{
					IsError: true,
					Content: []TextContent{{Type: "text", Text: fmt.Sprintf("forbidden: role %s required for %s (current: %s)", entry.minRole, params.Name, actor.GroupRole)}},
				},
			})
			return
		}
		if entry.minRole != models.RoleViewer && !hasPATWriteScope(actor) {
			writeRPC(w, http.StatusOK, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: CallToolResult{
					IsError: true,
					Content: []TextContent{{Type: "text", Text: "forbidden: write scope required for this PAT"}},
				},
			})
			return
		}

		result, callErr := entry.handler(r.Context(), actor, params.Arguments)
		if callErr != nil {
			writeRPC(w, http.StatusOK, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: CallToolResult{
					IsError: true,
					Content: []TextContent{{Type: "text", Text: callErr.Error()}},
				},
			})
			return
		}

		jsonBytes, err := json.Marshal(result)
		if err != nil {
			writeRPC(w, http.StatusInternalServerError, RPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: ErrCodeInternalError, Message: "failed to encode tool result"},
			})
			return
		}

		writeRPC(w, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: CallToolResult{
				Content:           []TextContent{{Type: "text", Text: string(jsonBytes)}},
				StructuredContent: result,
				IsError:           false,
			},
		})

	default:
		writeRPC(w, http.StatusOK, RPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrCodeMethodNotFound, Message: fmt.Sprintf("method %q not supported", req.Method)},
		})
	}
}

func writeRPC(w http.ResponseWriter, status int, payload RPCResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
