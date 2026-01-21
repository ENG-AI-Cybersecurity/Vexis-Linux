package engine

import "errors"

// Common errors for the engine package
var (
	ErrEngineNotFound    = errors.New("engine not found in registry")
	ErrNoEngineAvailable = errors.New("no suitable engine available on this platform")
	ErrLabNotFound       = errors.New("lab not found")
	ErrLabAlreadyExists  = errors.New("lab already exists")
	ErrLabNotRunning     = errors.New("lab is not running")
	ErrLabAlreadyRunning = errors.New("lab is already running")
	ErrWSL2NotAvailable  = errors.New("WSL2 is not available on this system")
	ErrKVMNotAvailable   = errors.New("KVM is not available on this system")
	ErrVFNotAvailable    = errors.New("Virtualization.framework is not available")
	ErrStreamNotStarted  = errors.New("stream has not been started")
	ErrInvalidConfig     = errors.New("invalid configuration")
	ErrSnapshotNotFound  = errors.New("snapshot not found")
	ErrOperationTimeout  = errors.New("operation timed out")
)
