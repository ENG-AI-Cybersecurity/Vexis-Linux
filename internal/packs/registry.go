package packs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// PackInfo represents installed pack metadata
type PackInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Tools       []string `json:"tools"`
	RootFS      string   `json:"rootfs"`
	InstalledAt string   `json:"installed_at"`
}

// Registry manages installed packs
type Registry struct {
	mu       sync.RWMutex
	packs    map[string]*PackInfo
	dataPath string
}

// NewRegistry creates a new pack registry
func NewRegistry(dataPath string) (*Registry, error) {
	r := &Registry{
		packs:    make(map[string]*PackInfo),
		dataPath: dataPath,
	}

	// Load existing registry
	if err := r.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return r, nil
}

func (r *Registry) load() error {
	data, err := os.ReadFile(filepath.Join(r.dataPath, "registry.json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &r.packs)
}

func (r *Registry) save() error {
	data, err := json.MarshalIndent(r.packs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(r.dataPath, "registry.json"), data, 0644)
}

// Register adds a pack to the registry
func (r *Registry) Register(pack *PackInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.packs[pack.ID] = pack
	return r.save()
}

// Get returns a pack by ID
func (r *Registry) Get(id string) (*PackInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pack, ok := r.packs[id]
	return pack, ok
}

// List returns all packs
func (r *Registry) List() []*PackInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	packs := make([]*PackInfo, 0, len(r.packs))
	for _, p := range r.packs {
		packs = append(packs, p)
	}
	return packs
}

// Remove removes a pack from the registry
func (r *Registry) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.packs, id)
	return r.save()
}
