// Package engine defines the contract for platform-specific virtualization engines.
// VEXIS supports multiple backends: WSL2 (Windows), KVM (Linux), Virtualization.framework (macOS)
package engine

import (
	"context"
	"io"
)

// LabConfig defines the configuration for a lab instance
type LabConfig struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Image       string            `json:"image"`        // rootfs image path or name
	Memory      int64             `json:"memory"`       // in bytes, dynamic allocation
	CPUs        int               `json:"cpus"`         // number of vCPUs
	NetworkMode string            `json:"network_mode"` // bridge, nat, none
	Mounts      []MountConfig     `json:"mounts"`
	Environment map[string]string `json:"environment"`
	Isolation   IsolationLevel    `json:"isolation"`
}

// MountConfig defines a volume mount
type MountConfig struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"readonly"`
}

// IsolationLevel defines the security isolation level
type IsolationLevel int

const (
	IsolationMinimal  IsolationLevel = iota // Shared kernel, basic namespaces
	IsolationStandard                       // + seccomp, capabilities
	IsolationStrict                         // + read-only root, network policy
	IsolationParanoid                       // Full VM isolation (slower but safest)
)

// LabStatus represents the current state of a lab
type LabStatus string

const (
	StatusCreating LabStatus = "creating"
	StatusRunning  LabStatus = "running"
	StatusPaused   LabStatus = "paused"
	StatusStopped  LabStatus = "stopped"
	StatusError    LabStatus = "error"
)

// LabInfo contains runtime information about a lab
type LabInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Status      LabStatus         `json:"status"`
	PID         int               `json:"pid,omitempty"`
	IPAddress   string            `json:"ip_address,omitempty"`
	MemoryUsage int64             `json:"memory_usage"` // current usage in bytes
	CPUPercent  float64           `json:"cpu_percent"`
	Uptime      int64             `json:"uptime"` // seconds
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// StreamConfig defines streaming parameters
type StreamConfig struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	FPS        int    `json:"fps"`
	Codec      string `json:"codec"`   // webcodecs, mjpeg, hls, vnc
	Quality    int    `json:"quality"` // 1-100
	LowLatency bool   `json:"low_latency"`
}

// Engine is the main interface that all platform-specific engines must implement
// This allows VEXIS to work seamlessly across Windows, Linux, and macOS
type Engine interface {
	// Lifecycle
	Init(ctx context.Context) error
	Shutdown(ctx context.Context) error

	// Platform info
	Name() string // "wsl2", "kvm", "virtualization.framework"
	Version() string
	IsAvailable() bool // Check if the backend is available on this system

	// Lab management
	Create(ctx context.Context, config LabConfig) (*LabInfo, error)
	Start(ctx context.Context, labID string) error
	Stop(ctx context.Context, labID string) error
	Pause(ctx context.Context, labID string) error
	Resume(ctx context.Context, labID string) error
	Delete(ctx context.Context, labID string) error

	// Lab info
	Get(ctx context.Context, labID string) (*LabInfo, error)
	List(ctx context.Context) ([]*LabInfo, error)

	// Interaction
	Exec(ctx context.Context, labID string, cmd []string) (exitCode int, stdout, stderr string, err error)
	Attach(ctx context.Context, labID string) (stdin io.WriteCloser, stdout, stderr io.ReadCloser, err error)

	// Streaming (for GUI display)
	StartStream(ctx context.Context, labID string, config StreamConfig) (io.ReadCloser, error)
	StopStream(ctx context.Context, labID string) error

	// Snapshots
	CreateSnapshot(ctx context.Context, labID, name string) error
	RestoreSnapshot(ctx context.Context, labID, name string) error
	ListSnapshots(ctx context.Context, labID string) ([]string, error)

	// System capability
	ListDistros(ctx context.Context) ([]string, error)
}

// EngineFactory creates the appropriate engine for the current platform
type EngineFactory func() (Engine, error)

// Registry holds all available engines
var registry = make(map[string]EngineFactory)

// Register adds an engine factory to the registry
func Register(name string, factory EngineFactory) {
	registry[name] = factory
}

// Get retrieves an engine by name
func Get(name string) (Engine, error) {
	factory, ok := registry[name]
	if !ok {
		return nil, ErrEngineNotFound
	}
	return factory()
}

// Available returns all registered engine names
func Available() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}

// DetectBest returns the best available engine for the current platform
func DetectBest() (Engine, error) {
	// Try engines in order of preference
	order := []string{"wsl2", "kvm", "virtualization.framework", "docker"}

	for _, name := range order {
		if factory, ok := registry[name]; ok {
			engine, err := factory()
			if err == nil && engine.IsAvailable() {
				return engine, nil
			}
		}
	}

	return nil, ErrNoEngineAvailable
}
