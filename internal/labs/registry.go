// Package labs - Registry for installed packs
package labs

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

// Registry manages installed packs
type Registry struct {
	mu       sync.RWMutex
	path     string
	packs    map[string]*PackInfo
}

// PackInfo contains information about an installed pack
type PackInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description"`
	Author       string            `json:"author"`
	Price        float64           `json:"price"`
	RootFS       string            `json:"rootfs"`
	Requirements Requirements      `json:"requirements"`
	Tools        []string          `json:"tools"`
	Scenarios    []Scenario        `json:"scenarios"`
	Environment  map[string]string `json:"environment"`
	InstalledAt  time.Time         `json:"installed_at"`
	PackDir      string            `json:"pack_dir"`
	Signature    string            `json:"signature,omitempty"`
}

// NewRegistry creates a new pack registry
func NewRegistry(path string) *Registry {
	r := &Registry{
		path:  path,
		packs: make(map[string]*PackInfo),
	}
	
	// Load existing registry
	r.load()
	
	return r
}

// Add adds a pack to the registry
func (r *Registry) Add(pack *PackInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.packs[pack.ID]; exists {
		return errors.New("pack already installed")
	}
	
	r.packs[pack.ID] = pack
	return r.save()
}

// Remove removes a pack from the registry
func (r *Registry) Remove(packID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.packs[packID]; !exists {
		return errors.New("pack not found")
	}
	
	delete(r.packs, packID)
	return r.save()
}

// Get returns a pack by ID
func (r *Registry) Get(packID string) (*PackInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	pack, exists := r.packs[packID]
	if !exists {
		return nil, errors.New("pack not found")
	}
	
	return pack, nil
}

// List returns all installed packs
func (r *Registry) List() []*PackInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	packs := make([]*PackInfo, 0, len(r.packs))
	for _, pack := range r.packs {
		packs = append(packs, pack)
	}
	
	return packs
}

// Update updates a pack in the registry
func (r *Registry) Update(pack *PackInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.packs[pack.ID]; !exists {
		return errors.New("pack not found")
	}
	
	r.packs[pack.ID] = pack
	return r.save()
}

// Search searches for packs by name or description
func (r *Registry) Search(query string) []*PackInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var results []*PackInfo
	for _, pack := range r.packs {
		// Simple case-insensitive search
		if containsIgnoreCase(pack.Name, query) || 
		   containsIgnoreCase(pack.Description, query) {
			results = append(results, pack)
		}
	}
	
	return results
}

// load loads the registry from disk
func (r *Registry) load() error {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	
	var packs []*PackInfo
	if err := json.Unmarshal(data, &packs); err != nil {
		return err
	}
	
	for _, pack := range packs {
		r.packs[pack.ID] = pack
	}
	
	return nil
}

// save saves the registry to disk
func (r *Registry) save() error {
	packs := make([]*PackInfo, 0, len(r.packs))
	for _, pack := range r.packs {
		packs = append(packs, pack)
	}
	
	data, err := json.MarshalIndent(packs, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(r.path, data, 0644)
}

// containsIgnoreCase checks if s contains substr (case-insensitive)
func containsIgnoreCase(s, substr string) bool {
	// Simple implementation - could use strings.ToLower
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			sc := s[i+j]
			qc := substr[j]
			// Simple ASCII case conversion
			if sc >= 'A' && sc <= 'Z' {
				sc += 32
			}
			if qc >= 'A' && qc <= 'Z' {
				qc += 32
			}
			if sc != qc {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
