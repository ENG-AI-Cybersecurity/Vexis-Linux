package daemon

import (
	"context"
	"encoding/json"
	"fmt"
)

// Handler processes incoming IPC requests
type Handler struct {
	// TODO: Add engine, labs manager references
}

// NewHandler creates a new request handler
func NewHandler() *Handler {
	return &Handler{}
}

// HandleRequest processes a JSON-RPC request
func (h *Handler) HandleRequest(ctx context.Context, method string, params json.RawMessage) (interface{}, error) {
	switch method {
	case "lab.list":
		return h.handleLabList(ctx)
	case "lab.start":
		return h.handleLabStart(ctx, params)
	case "lab.stop":
		return h.handleLabStop(ctx, params)
	case "distros.list":
		return h.handleDistrosList(ctx)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

func (h *Handler) handleLabList(ctx context.Context) (interface{}, error) {
	// TODO: Return actual labs from manager
	return []interface{}{}, nil
}

func (h *Handler) handleLabStart(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	// TODO: Start lab via engine
	return map[string]string{"status": "starting", "id": p.ID}, nil
}

func (h *Handler) handleLabStop(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	// TODO: Stop lab via engine
	return map[string]string{"status": "stopped", "id": p.ID}, nil
}

func (h *Handler) handleDistrosList(ctx context.Context) (interface{}, error) {
	// TODO: List distros via engine
	return []string{}, nil
}
