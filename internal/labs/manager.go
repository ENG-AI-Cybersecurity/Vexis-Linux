// Package labs manages the lifecycle of VEXIS labs
package labs

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"vexis-linux/internal/engine"
	"vexis-linux/internal/security"
)

// Manager handles lab lifecycle operations
type Manager struct {
	mu           sync.RWMutex
	engine       engine.Engine
	packsDir     string
	labsDir      string
	labs         map[string]*Lab
	registry     *Registry
	licenseVerifier *security.LicenseVerifier
}

// Lab represents a running or configured lab instance
type Lab struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	PackID      string            `json:"pack_id"`
	Status      engine.LabStatus  `json:"status"`
	Config      engine.LabConfig  `json:"config"`
	CreatedAt   time.Time         `json:"created_at"`
	LastStarted time.Time         `json:"last_started,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// NewManager creates a new labs manager
func NewManager(eng engine.Engine, dataDir string) (*Manager, error) {
	packsDir := filepath.Join(dataDir, "packs")
	labsDir := filepath.Join(dataDir, "labs")
	
	// Create directories
	for _, dir := range []string{packsDir, labsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	
	// Initialize license verifier (optional)
	licenseVerifier, _ := security.NewLicenseVerifier(
		"https://api.vexis.io", // Default license server
		dataDir,
	)
	
	m := &Manager{
		engine:          eng,
		packsDir:        packsDir,
		labsDir:         labsDir,
		labs:            make(map[string]*Lab),
		registry:        NewRegistry(filepath.Join(dataDir, "registry.json")),
		licenseVerifier: licenseVerifier,
	}
	
	// Load existing labs
	if err := m.loadLabs(); err != nil {
		fmt.Printf("Warning: could not load labs: %v\n", err)
	}
	
	return m, nil
}

// CreateLab creates a new lab from a pack
func (m *Manager) CreateLab(ctx context.Context, name, packID string, isolation security.IsolationConfig) (*Lab, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Get pack info from registry
	pack, err := m.registry.Get(packID)
	if err != nil {
		return nil, fmt.Errorf("pack not found: %w", err)
	}
	
	// Verify license if pack is not free
	if pack.Price > 0 && m.licenseVerifier != nil {
		// In a real implementation, we'd get the user token from a login flow
		if err := m.licenseVerifier.VerifyLicense(packID, ""); err != nil {
			return nil, fmt.Errorf("license verification failed: %w", err)
		}
	}
	
	// Generate lab ID
	labID := fmt.Sprintf("%s-%d", name, time.Now().UnixNano())
	
	// Build engine config
	engineConfig := engine.LabConfig{
		ID:          labID,
		Name:        name,
		Image:       pack.RootFS,
		Memory:      int64(pack.Requirements.MinRAM) * 1024 * 1024,
		CPUs:        1,
		NetworkMode: "bridge",
		Environment: pack.Environment,
		Isolation:   mapIsolationLevel(isolation),
	}
	
	// Create in engine
	info, err := m.engine.Create(ctx, engineConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create lab in engine: %w", err)
	}
	
	lab := &Lab{
		ID:        labID,
		Name:      name,
		PackID:    packID,
		Status:    info.Status,
		Config:    engineConfig,
		CreatedAt: time.Now(),
		Metadata:  info.Metadata,
	}
	
	m.labs[labID] = lab
	m.saveLabs()
	
	return lab, nil
}

// StartLab starts a lab
func (m *Manager) StartLab(ctx context.Context, labID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	lab, ok := m.labs[labID]
	if !ok {
		return errors.New("lab not found")
	}
	
	if err := m.engine.Start(ctx, labID); err != nil {
		return err
	}
	
	lab.Status = engine.StatusRunning
	lab.LastStarted = time.Now()
	m.saveLabs()
	
	return nil
}

// StopLab stops a lab
func (m *Manager) StopLab(ctx context.Context, labID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	lab, ok := m.labs[labID]
	if !ok {
		return errors.New("lab not found")
	}
	
	if err := m.engine.Stop(ctx, labID); err != nil {
		return err
	}
	
	lab.Status = engine.StatusStopped
	m.saveLabs()
	
	return nil
}

// DeleteLab deletes a lab
func (m *Manager) DeleteLab(ctx context.Context, labID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.labs[labID]; !ok {
		return errors.New("lab not found")
	}
	
	if err := m.engine.Delete(ctx, labID); err != nil {
		return err
	}
	
	delete(m.labs, labID)
	m.saveLabs()
	
	return nil
}

// GetLab returns a lab by ID
func (m *Manager) GetLab(labID string) (*Lab, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	lab, ok := m.labs[labID]
	if !ok {
		return nil, errors.New("lab not found")
	}
	
	return lab, nil
}

// ListLabs returns all labs
func (m *Manager) ListLabs() []*Lab {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	labs := make([]*Lab, 0, len(m.labs))
	for _, lab := range m.labs {
		labs = append(labs, lab)
	}
	
	return labs
}

// ExecInLab executes a command in a lab
func (m *Manager) ExecInLab(ctx context.Context, labID string, cmd []string) (int, string, string, error) {
	return m.engine.Exec(ctx, labID, cmd)
}

// AttachToLab attaches to a lab's terminal
func (m *Manager) AttachToLab(ctx context.Context, labID string) (io.WriteCloser, io.ReadCloser, io.ReadCloser, error) {
	return m.engine.Attach(ctx, labID)
}

// InstallPack installs a mission pack from a .vx file
func (m *Manager) InstallPack(ctx context.Context, packPath string) (*PackInfo, error) {
	// Open the pack file
	f, err := os.Open(packPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open pack: %w", err)
	}
	defer f.Close()
	
	// Create gzip reader
	gzr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("pack is not a valid gzip file: %w", err)
	}
	defer gzr.Close()
	
	// Create tar reader
	tr := tar.NewReader(gzr)
	
	var manifest *PackManifest
	packDir := ""
	
	// Extract files
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading pack: %w", err)
		}
		
		// Read manifest first
		if header.Name == "manifest.yaml" || header.Name == "manifest.json" {
			data, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("failed to read manifest: %w", err)
			}
			
			manifest, err = ParseManifest(data)
			if err != nil {
				return nil, fmt.Errorf("failed to parse manifest: %w", err)
			}
			
			// Create pack directory
			packDir = filepath.Join(m.packsDir, manifest.ID)
			if err := os.MkdirAll(packDir, 0755); err != nil {
				return nil, fmt.Errorf("failed to create pack directory: %w", err)
			}
		}
		
		if packDir == "" {
			continue // Skip until we have the manifest
		}
		
		// Extract file
		target := filepath.Join(packDir, header.Name)
		
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return nil, err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return nil, err
			}
			outFile, err := os.Create(target)
			if err != nil {
				return nil, err
			}
			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return nil, err
			}
			outFile.Close()
		}
	}
	
	if manifest == nil {
		return nil, errors.New("pack does not contain a manifest")
	}
	
	// Register the pack
	packInfo := &PackInfo{
		ID:           manifest.ID,
		Name:         manifest.Name,
		Version:      manifest.Version,
		Description:  manifest.Description,
		Author:       manifest.Author,
		Price:        manifest.Price,
		RootFS:       filepath.Join(packDir, manifest.RootFS),
		Requirements: manifest.Requirements,
		Tools:        manifest.Tools,
		Scenarios:    manifest.Scenarios,
		Environment:  manifest.Environment,
		InstalledAt:  time.Now(),
		PackDir:      packDir,
	}
	
	if err := m.registry.Add(packInfo); err != nil {
		return nil, fmt.Errorf("failed to register pack: %w", err)
	}
	
	return packInfo, nil
}

// UninstallPack removes a mission pack
func (m *Manager) UninstallPack(packID string) error {
	pack, err := m.registry.Get(packID)
	if err != nil {
		return err
	}
	
	// Remove pack directory
	if err := os.RemoveAll(pack.PackDir); err != nil {
		return fmt.Errorf("failed to remove pack files: %w", err)
	}
	
	// Remove from registry
	return m.registry.Remove(packID)
}

// ListPacks returns all installed packs
func (m *Manager) ListPacks() []*PackInfo {
	return m.registry.List()
}

// Helper functions

func (m *Manager) loadLabs() error {
	labsFile := filepath.Join(m.labsDir, "labs.json")
	data, err := os.ReadFile(labsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	
	var labs []*Lab
	if err := json.Unmarshal(data, &labs); err != nil {
		return err
	}
	
	for _, lab := range labs {
		m.labs[lab.ID] = lab
	}
	
	return nil
}

func (m *Manager) saveLabs() error {
	labs := make([]*Lab, 0, len(m.labs))
	for _, lab := range m.labs {
		labs = append(labs, lab)
	}
	
	data, err := json.MarshalIndent(labs, "", "  ")
	if err != nil {
		return err
	}
	
	labsFile := filepath.Join(m.labsDir, "labs.json")
	return os.WriteFile(labsFile, data, 0644)
}

func mapIsolationLevel(config security.IsolationConfig) engine.IsolationLevel {
	if config.Seccomp && config.ReadOnlyRoot && config.NetworkPolicy.DenyAll {
		return engine.IsolationParanoid
	}
	if config.Seccomp && config.ReadOnlyRoot {
		return engine.IsolationStrict
	}
	if config.Seccomp {
		return engine.IsolationStandard
	}
	return engine.IsolationMinimal
}
