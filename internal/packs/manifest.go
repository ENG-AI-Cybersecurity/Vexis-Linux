package packs

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Manifest represents a pack manifest file
type Manifest struct {
	ID           string       `yaml:"id"`
	Name         string       `yaml:"name"`
	Version      string       `yaml:"version"`
	Author       string       `yaml:"author"`
	Description  string       `yaml:"description"`
	Price        float64      `yaml:"price"`
	Requirements Requirements `yaml:"requirements"`
	RootFS       string       `yaml:"rootfs"`
	Tools        []string     `yaml:"tools"`
	Scenarios    []Scenario   `yaml:"scenarios"`
}

// Requirements defines minimum system requirements
type Requirements struct {
	MinRAM  int `yaml:"min_ram"`
	MinDisk int `yaml:"min_disk"`
}

// Scenario defines a training scenario
type Scenario struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Difficulty  string `yaml:"difficulty"`
	Flag        string `yaml:"flag,omitempty"`
}

// LoadManifest reads a manifest from file
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	return &m, nil
}

// Validate checks if the manifest is valid
func (m *Manifest) Validate() error {
	if m.ID == "" {
		return &ManifestError{"id is required"}
	}
	if m.Name == "" {
		return &ManifestError{"name is required"}
	}
	if m.RootFS == "" {
		return &ManifestError{"rootfs is required"}
	}
	return nil
}

// ManifestError represents a manifest validation error
type ManifestError struct {
	Message string
}

func (e *ManifestError) Error() string {
	return "manifest error: " + e.Message
}
