package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/mozaru/mede-cli/internal/shared"
)

type Server struct {
	version     string
	projectRoot string
	writeMu     sync.Mutex
}

func NewServer(version, projectRoot string) *Server {
	return &Server{
		version:     version,
		projectRoot: projectRoot,
	}
}

func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.writeResponse(out, Response{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &RPCError{Code: ErrParseError, Message: fmt.Sprintf("invalid JSON: %v", err)},
			})
			continue
		}

		if req.JSONRPC != "2.0" || req.Method == "" {
			id := req.ID
			if len(id) == 0 {
				id = json.RawMessage("null")
			}
			s.writeResponse(out, Response{
				JSONRPC: "2.0",
				ID:      id,
				Error:   &RPCError{Code: ErrInvalidRequest, Message: "invalid JSON-RPC 2.0 request"},
			})
			continue
		}

		// Notifications have no ID and expect no response
		if len(req.ID) == 0 || string(req.ID) == "null" {
			if req.Method == "notifications/initialized" {
				shared.LogInformation("MCP client initialized")
			}
			continue
		}

		resp := s.handleRequest(ctx, req)
		s.writeResponse(out, resp)
	}

	return scanner.Err()
}

func (s *Server) writeResponse(out io.Writer, resp Response) {
	b, err := json.Marshal(resp)
	if err != nil {
		shared.LogErr("MCP marshal error: %v", err)
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, _ = out.Write(append(b, '\n'))
}

func (s *Server) handleRequest(ctx context.Context, req Request) Response {
	switch req.Method {
	case "initialize":
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]any{
					"tools":     map[string]any{},
					"prompts":   map[string]any{},
					"resources": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "mede-cli",
					"version": s.version,
				},
				"instructions": "Servidor MCP do MEDE-CLI (Metodologia de Evolução Documental Estruturada). Use mede_cycle_start para iniciar um ciclo, execute cada fase isoladamente conforme o prompt retornado e submeta o resultado via mede_submit_proposal. Nunca edite arquivos de docs/ diretamente; o mede-cli valida, calcula diffs e mantém os arquivos.",
			},
		}
	case "ping":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": listTools()}}
	case "tools/call":
		var p ToolCallParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: ErrInvalidParams, Message: err.Error()}}
		}
		res := s.callTool(ctx, p)
		return Response{JSONRPC: "2.0", ID: req.ID, Result: res}
	case "resources/list":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"resources": listResources()}}
	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: ErrInvalidParams, Message: err.Error()}}
		}
		res, err := s.readResource(p.URI)
		if err != nil {
			return Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: ErrInvalidParams, Message: err.Error()}}
		}
		return Response{JSONRPC: "2.0", ID: req.ID, Result: res}
	case "prompts/list":
		return Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"prompts": listPrompts()}}
	case "prompts/get":
		var p struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: ErrInvalidParams, Message: err.Error()}}
		}
		res, err := s.getPrompt(p.Name, p.Arguments)
		if err != nil {
			return Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: ErrInvalidParams, Message: err.Error()}}
		}
		return Response{JSONRPC: "2.0", ID: req.ID, Result: res}
	default:
		return Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: ErrMethodNotFound, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}
