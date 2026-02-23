package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"boos-helper/backend-go/internal/models"
	"boos-helper/backend-go/internal/service"
)

type Server struct {
	jobs *service.JobService
}

func NewServer(jobs *service.JobService) *Server {
	return &Server{jobs: jobs}
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResp struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func (s *Server) Run(ctx context.Context, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(rpcResp{JSONRPC: "2.0", Error: map[string]any{"code": -32700, "message": err.Error()}})
			continue
		}
		resp := s.handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *Server) handle(ctx context.Context, req rpcReq) rpcResp {
	res := rpcResp{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		res.Result = map[string]any{"name": "boos-helper-mcp", "version": "0.1.0"}
	case "tools/list":
		res.Result = map[string]any{"tools": []map[string]any{
			{"name": "query_jobs", "description": "Query jobs by keyword/city/brand"},
			{"name": "similar_jobs", "description": "Vector similarity over job embeddings"},
		}}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			res.Error = map[string]any{"code": -32602, "message": err.Error()}
			return res
		}
		out, err := s.call(ctx, p.Name, p.Arguments)
		if err != nil {
			res.Error = map[string]any{"code": -32000, "message": err.Error()}
			return res
		}
		res.Result = out
	default:
		res.Error = map[string]any{"code": -32601, "message": fmt.Sprintf("method %s not found", req.Method)}
	}
	return res
}

func (s *Server) call(ctx context.Context, name string, args json.RawMessage) (any, error) {
	switch name {
	case "query_jobs":
		var f models.QueryFilter
		if len(args) > 0 {
			if err := json.Unmarshal(args, &f); err != nil {
				return nil, err
			}
		}
		items, err := s.jobs.QueryJobs(ctx, f)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	case "similar_jobs":
		var req models.SimilarRequest
		if err := json.Unmarshal(args, &req); err != nil {
			return nil, err
		}
		items, err := s.jobs.SimilarJobs(ctx, req)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}
