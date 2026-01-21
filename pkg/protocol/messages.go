package protocol

// Request represents a JSON-RPC request
type Request struct {
	Method string      `json:"method"`
	Params interface{} `json:"params,omitempty"`
	ID     int         `json:"id,omitempty"`
}

// Response represents a JSON-RPC response
type Response struct {
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
	ID     int         `json:"id,omitempty"`
}

// Lab status constants
const (
	LabStatusStopped  = "stopped"
	LabStatusRunning  = "running"
	LabStatusStarting = "starting"
	LabStatusError    = "error"
)

// LabInfo represents lab information
type LabInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Distro string `json:"distro"`
}
