package client

import (
	"encoding/json"
	"net"
)

// Client handles IPC communication with vexisd
type Client struct {
	conn net.Conn
}

// NewClient connects to the daemon
func NewClient(socketPath string) (*Client, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

// Call sends a JSON-RPC request to the daemon
func (c *Client) Call(method string, params interface{}) (json.RawMessage, error) {
	req := map[string]interface{}{
		"method": method,
		"params": params,
	}
	if err := json.NewEncoder(c.conn).Encode(req); err != nil {
		return nil, err
	}

	var resp struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error,omitempty"`
	}
	if err := json.NewDecoder(c.conn).Decode(&resp); err != nil {
		return nil, err
	}
	return resp.Result, nil
}

// Close closes the connection
func (c *Client) Close() error {
	return c.conn.Close()
}
