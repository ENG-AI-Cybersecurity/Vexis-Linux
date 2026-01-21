//go:build windows
// +build windows

// Package engine - WSL2 Direct API Integration for Windows
// This engine uses the Windows Subsystem for Linux 2 backend for near-native performance
// Benefits: Shared kernel, dynamic memory, direct syscalls, low overhead
package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func init() {
	Register("wsl2", NewWSL2Engine)
}

// WSL2Engine implements the Engine interface using WSL2 backend
type WSL2Engine struct {
	mu           sync.RWMutex
	initialized  bool
	distros      map[string]*wsl2Distro
	defaultImage string
	dataDir      string
}

type wsl2Distro struct {
	info       *LabInfo
	config     LabConfig
	process    *os.Process
	stdin      io.WriteCloser
	stdout     io.ReadCloser
	stderr     io.ReadCloser
	startTime  time.Time
	streamStop chan struct{}
}

// NewWSL2Engine creates a new WSL2-based engine
func NewWSL2Engine() (Engine, error) {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".vexis", "wsl2")

	return &WSL2Engine{
		distros:      make(map[string]*wsl2Distro),
		defaultImage: "Ubuntu",
		dataDir:      dataDir,
	}, nil
}

// Name returns the engine name
func (e *WSL2Engine) Name() string {
	return "wsl2"
}

// Version returns the WSL2 version
func (e *WSL2Engine) Version() string {
	out, err := exec.Command("wsl", "--version").Output()
	if err != nil {
		return "unknown"
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0])
	}
	return "unknown"
}

// IsAvailable checks if WSL2 is available on this system
func (e *WSL2Engine) IsAvailable() bool {
	// Check if wsl.exe exists and WSL2 is enabled
	cmd := exec.Command("wsl", "--status")
	err := cmd.Run()
	if err != nil {
		return false
	}

	// Check for WSL2 specifically (not WSL1)
	out, err := exec.Command("wsl", "--list", "--verbose").Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(out), "2")
}

// Init initializes the WSL2 engine
func (e *WSL2Engine) Init(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.initialized {
		return nil
	}

	// Create data directory
	if err := os.MkdirAll(e.dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Check WSL2 availability
	if !e.IsAvailable() {
		return ErrWSL2NotAvailable
	}

	// Load existing labs from state file
	if err := e.loadState(); err != nil {
		// Not fatal, just log
		fmt.Printf("Warning: could not load state: %v\n", err)
	}

	e.initialized = true
	return nil
}

// Shutdown gracefully shuts down the engine
func (e *WSL2Engine) Shutdown(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Stop all running labs
	for id, distro := range e.distros {
		if distro.info.Status == StatusRunning {
			e.stopDistro(ctx, id)
		}
	}

	// Save state
	if err := e.saveState(); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	e.initialized = false
	return nil
}

// Create creates a new lab instance
func (e *WSL2Engine) Create(ctx context.Context, config LabConfig) (*LabInfo, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check if lab already exists
	if _, exists := e.distros[config.ID]; exists {
		return nil, ErrLabAlreadyExists
	}

	// Create lab directory
	labDir := filepath.Join(e.dataDir, config.ID)
	if err := os.MkdirAll(labDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create lab directory: %w", err)
	}

	info := &LabInfo{
		ID:     config.ID,
		Name:   config.Name,
		Status: StatusStopped,
		Metadata: map[string]string{
			"image":   config.Image,
			"created": time.Now().Format(time.RFC3339),
			"engine":  "wsl2",
		},
	}

	e.distros[config.ID] = &wsl2Distro{
		info:   info,
		config: config,
	}

	// Save state
	e.saveState()

	return info, nil
}

// Start starts a lab instance
func (e *WSL2Engine) Start(ctx context.Context, labID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}

	if distro.info.Status == StatusRunning {
		return ErrLabAlreadyRunning
	}

	// Determine the distribution to use
	distroName := distro.config.Image
	if distroName == "" {
		distroName = e.defaultImage
	}

	// Start WSL2 distribution with isolation
	args := []string{"-d", distroName}

	// Apply isolation settings based on config
	if distro.config.Isolation >= IsolationStandard {
		args = append(args, "--", "/bin/bash", "-c",
			"unshare --pid --fork --mount-proc /bin/bash")
	}

	cmd := exec.CommandContext(ctx, "wsl", args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start WSL2: %w", err)
	}

	distro.process = cmd.Process
	distro.stdin = stdin
	distro.stdout = stdout
	distro.stderr = stderr
	distro.startTime = time.Now()
	distro.info.Status = StatusRunning
	distro.info.PID = cmd.Process.Pid

	// Get IP address
	go e.updateLabIP(labID, distroName)

	return nil
}

// Stop stops a lab instance
func (e *WSL2Engine) Stop(ctx context.Context, labID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	return e.stopDistro(ctx, labID)
}

func (e *WSL2Engine) stopDistro(ctx context.Context, labID string) error {
	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}

	if distro.info.Status != StatusRunning {
		return ErrLabNotRunning
	}

	// Send exit command
	if distro.stdin != nil {
		distro.stdin.Write([]byte("exit\n"))
		distro.stdin.Close()
	}

	// Wait for process to exit
	if distro.process != nil {
		done := make(chan error, 1)
		go func() {
			_, err := distro.process.Wait()
			done <- err
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			distro.process.Kill()
		case <-ctx.Done():
			distro.process.Kill()
		}
	}

	distro.info.Status = StatusStopped
	distro.info.PID = 0
	distro.process = nil

	return nil
}

// Pause pauses a lab instance
func (e *WSL2Engine) Pause(ctx context.Context, labID string) error {
	// WSL2 doesn't support true pause, we can only terminate and restart
	// This is a known limitation
	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}
	distro.info.Status = StatusPaused
	return nil
}

// Resume resumes a paused lab instance
func (e *WSL2Engine) Resume(ctx context.Context, labID string) error {
	return e.Start(ctx, labID)
}

// Delete deletes a lab instance
func (e *WSL2Engine) Delete(ctx context.Context, labID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}

	// Stop if running
	if distro.info.Status == StatusRunning {
		e.stopDistro(ctx, labID)
	}

	// Remove lab directory
	labDir := filepath.Join(e.dataDir, labID)
	os.RemoveAll(labDir)

	// Remove from registry
	delete(e.distros, labID)

	// Save state
	e.saveState()

	return nil
}

// Get returns info about a specific lab
func (e *WSL2Engine) Get(ctx context.Context, labID string) (*LabInfo, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	distro, exists := e.distros[labID]
	if !exists {
		return nil, ErrLabNotFound
	}

	// Update runtime stats
	if distro.info.Status == StatusRunning {
		distro.info.Uptime = int64(time.Since(distro.startTime).Seconds())
	}

	return distro.info, nil
}

// List returns all labs
func (e *WSL2Engine) List(ctx context.Context) ([]*LabInfo, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	labs := make([]*LabInfo, 0, len(e.distros))
	for _, distro := range e.distros {
		if distro.info.Status == StatusRunning {
			distro.info.Uptime = int64(time.Since(distro.startTime).Seconds())
		}
		labs = append(labs, distro.info)
	}

	return labs, nil
}

// Exec executes a command in a lab
func (e *WSL2Engine) Exec(ctx context.Context, labID string, cmd []string) (int, string, string, error) {
	e.mu.RLock()
	distro, exists := e.distros[labID]
	e.mu.RUnlock()

	if !exists {
		return -1, "", "", ErrLabNotFound
	}

	if distro.info.Status != StatusRunning {
		return -1, "", "", ErrLabNotRunning
	}

	// Build WSL command
	distroName := distro.config.Image
	if distroName == "" {
		distroName = e.defaultImage
	}

	args := []string{"-d", distroName, "--"}
	args = append(args, cmd...)

	execCmd := exec.CommandContext(ctx, "wsl", args...)

	stdout, err := execCmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), string(stdout), string(exitErr.Stderr), nil
		}
		return -1, "", "", err
	}

	return 0, string(stdout), "", nil
}

// Attach attaches to a running lab
func (e *WSL2Engine) Attach(ctx context.Context, labID string) (io.WriteCloser, io.ReadCloser, io.ReadCloser, error) {
	e.mu.RLock()
	distro, exists := e.distros[labID]
	e.mu.RUnlock()

	if !exists {
		return nil, nil, nil, ErrLabNotFound
	}

	if distro.info.Status != StatusRunning {
		return nil, nil, nil, ErrLabNotRunning
	}

	return distro.stdin, distro.stdout, distro.stderr, nil
}

// StartStream starts a display stream (placeholder - needs WebCodecs implementation)
func (e *WSL2Engine) StartStream(ctx context.Context, labID string, config StreamConfig) (io.ReadCloser, error) {
	// This will be implemented with WebCodecs/MJPEG/HLS fallback
	// For CLI mode, we'll use the terminal directly
	return nil, fmt.Errorf("streaming not yet implemented for CLI mode")
}

// StopStream stops a display stream
func (e *WSL2Engine) StopStream(ctx context.Context, labID string) error {
	e.mu.RLock()
	distro, exists := e.distros[labID]
	e.mu.RUnlock()

	if !exists {
		return ErrLabNotFound
	}

	if distro.streamStop != nil {
		close(distro.streamStop)
		distro.streamStop = nil
	}

	return nil
}

// CreateSnapshot creates a snapshot of a lab
func (e *WSL2Engine) CreateSnapshot(ctx context.Context, labID, name string) error {
	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}

	distroName := distro.config.Image
	if distroName == "" {
		distroName = e.defaultImage
	}

	// Export the distribution
	snapshotDir := filepath.Join(e.dataDir, labID, "snapshots")
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return err
	}

	snapshotPath := filepath.Join(snapshotDir, name+".tar")
	cmd := exec.CommandContext(ctx, "wsl", "--export", distroName, snapshotPath)

	return cmd.Run()
}

// RestoreSnapshot restores a lab from a snapshot
func (e *WSL2Engine) RestoreSnapshot(ctx context.Context, labID, name string) error {
	distro, exists := e.distros[labID]
	if !exists {
		return ErrLabNotFound
	}

	snapshotPath := filepath.Join(e.dataDir, labID, "snapshots", name+".tar")
	if _, err := os.Stat(snapshotPath); os.IsNotExist(err) {
		return ErrSnapshotNotFound
	}

	distroName := distro.config.Image
	if distroName == "" {
		distroName = e.defaultImage
	}

	// Import the distribution
	cmd := exec.CommandContext(ctx, "wsl", "--import", distroName,
		filepath.Join(e.dataDir, labID), snapshotPath, "--version", "2")

	return cmd.Run()
}

// ListSnapshots lists all snapshots for a lab
func (e *WSL2Engine) ListSnapshots(ctx context.Context, labID string) ([]string, error) {
	snapshotDir := filepath.Join(e.dataDir, labID, "snapshots")

	entries, err := os.ReadDir(snapshotDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	snapshots := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".tar") {
			name := strings.TrimSuffix(entry.Name(), ".tar")
			snapshots = append(snapshots, name)
		}
	}

	return snapshots, nil
}

// Helper methods

func (e *WSL2Engine) updateLabIP(labID, distroName string) {
	cmd := exec.Command("wsl", "-d", distroName, "--", "hostname", "-I")
	out, err := cmd.Output()
	if err != nil {
		return
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if distro, exists := e.distros[labID]; exists {
		ips := strings.Fields(string(out))
		if len(ips) > 0 {
			distro.info.IPAddress = strings.TrimSpace(ips[0])
		}
	}
}

func (e *WSL2Engine) loadState() error {
	statePath := filepath.Join(e.dataDir, "state.json")
	data, err := os.ReadFile(statePath)
	if err != nil {
		return err
	}

	var state struct {
		Labs []*struct {
			Info   *LabInfo  `json:"info"`
			Config LabConfig `json:"config"`
		} `json:"labs"`
	}

	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}

	for _, lab := range state.Labs {
		lab.Info.Status = StatusStopped // Reset status on load
		e.distros[lab.Info.ID] = &wsl2Distro{
			info:   lab.Info,
			config: lab.Config,
		}
	}

	return nil
}

func (e *WSL2Engine) saveState() error {
	state := struct {
		Labs []*struct {
			Info   *LabInfo  `json:"info"`
			Config LabConfig `json:"config"`
		} `json:"labs"`
	}{}

	for _, distro := range e.distros {
		state.Labs = append(state.Labs, &struct {
			Info   *LabInfo  `json:"info"`
			Config LabConfig `json:"config"`
		}{
			Info:   distro.info,
			Config: distro.config,
		})
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	statePath := filepath.Join(e.dataDir, "state.json")
	return os.WriteFile(statePath, data, 0644)
}

// ListDistros returns a list of available WSL distributions on the host
func (e *WSL2Engine) ListDistros(ctx context.Context) ([]string, error) {
	// wsl --list returns UTF-16LE text
	cmd := exec.CommandContext(ctx, "wsl", "--list")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list distros: %w", err)
	}

	// Simple UTF-16LE to UTF-8 cleanup (stripping null bytes)
	// This works reliably for distro names which are ASCII
	var cleanOut []byte
	for _, b := range out {
		if b != 0 {
			cleanOut = append(cleanOut, b)
		}
	}

	text := string(cleanOut)
	lines := strings.Split(text, "\n")

	var distros []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip header lines like "Windows Subsystem for Linux Distributions:"
		if line == "" || strings.Contains(line, "Windows Subsystem") || strings.Contains(line, "NAME") || strings.HasPrefix(line, "The default") {
			continue
		}

		// Handle "Ubuntu (Default)" case
		if strings.Contains(line, "(Default)") {
			parts := strings.Fields(line)
			if len(parts) > 0 {
				distros = append(distros, parts[0])
			}
			continue
		}

		distros = append(distros, line)
	}

	return distros, nil
}
