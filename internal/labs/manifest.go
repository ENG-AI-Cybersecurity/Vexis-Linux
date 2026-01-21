// Package labs - Pack manifest parsing and validation
package labs

import (
	"encoding/json"
	"errors"
)

// PackManifest represents the manifest.yaml/json inside a .vx pack
type PackManifest struct {
	// Basic info
	ID          string `json:"id" yaml:"id"`
	Name        string `json:"name" yaml:"name"`
	Version     string `json:"version" yaml:"version"`
	Description string `json:"description" yaml:"description"`
	Author      string `json:"author" yaml:"author"`
	
	// Pricing
	Price float64 `json:"price" yaml:"price"` // 0 = free
	
	// Security
	Signature string `json:"signature" yaml:"signature"` // RSA-2048 signature
	
	// Requirements
	Requirements Requirements `json:"requirements" yaml:"requirements"`
	
	// Contents
	RootFS    string            `json:"rootfs" yaml:"rootfs"`       // Path to rootfs image
	Tools     []string          `json:"tools" yaml:"tools"`         // Pre-installed tools
	Scenarios []Scenario        `json:"scenarios" yaml:"scenarios"` // Training scenarios
	
	// Runtime
	Environment map[string]string `json:"environment" yaml:"environment"`
}

// Requirements defines system requirements
type Requirements struct {
	MinRAM   int    `json:"min_ram" yaml:"min_ram"`     // MB
	MinDisk  int    `json:"min_disk" yaml:"min_disk"`   // MB
	MinCPU   int    `json:"min_cpu" yaml:"min_cpu"`     // Cores
	Platform string `json:"platform" yaml:"platform"`   // "all", "windows", "linux", "macos"
}

// Scenario defines a training scenario
type Scenario struct {
	ID          string   `json:"id" yaml:"id"`
	Name        string   `json:"name" yaml:"name"`
	Description string   `json:"description" yaml:"description"`
	Difficulty  string   `json:"difficulty" yaml:"difficulty"` // "beginner", "intermediate", "advanced", "expert"
	Steps       []Step   `json:"steps" yaml:"steps"`
	Flags       []string `json:"flags" yaml:"flags"` // CTF-style flags
}

// Step defines a step in a scenario
type Step struct {
	ID          string `json:"id" yaml:"id"`
	Title       string `json:"title" yaml:"title"`
	Description string `json:"description" yaml:"description"`
	Hint        string `json:"hint" yaml:"hint"`
	Validation  string `json:"validation" yaml:"validation"` // Command to validate completion
}

// ParseManifest parses a manifest file
func ParseManifest(data []byte) (*PackManifest, error) {
	var manifest PackManifest
	
	// Try JSON first
	if err := json.Unmarshal(data, &manifest); err != nil {
		// Could add YAML parsing here with gopkg.in/yaml.v3
		return nil, errors.New("failed to parse manifest: invalid JSON/YAML")
	}
	
	// Validate required fields
	if manifest.ID == "" {
		return nil, errors.New("manifest missing required field: id")
	}
	if manifest.Name == "" {
		return nil, errors.New("manifest missing required field: name")
	}
	if manifest.Version == "" {
		return nil, errors.New("manifest missing required field: version")
	}
	if manifest.RootFS == "" {
		return nil, errors.New("manifest missing required field: rootfs")
	}
	
	return &manifest, nil
}

// ValidateManifest validates a manifest for completeness and security
func ValidateManifest(m *PackManifest) []string {
	var warnings []string
	
	// Check for recommended fields
	if m.Description == "" {
		warnings = append(warnings, "pack has no description")
	}
	if m.Author == "" {
		warnings = append(warnings, "pack has no author")
	}
	
	// Check requirements
	if m.Requirements.MinRAM == 0 {
		warnings = append(warnings, "pack has no minimum RAM requirement")
	}
	if m.Requirements.MinDisk == 0 {
		warnings = append(warnings, "pack has no minimum disk requirement")
	}
	
	// Check for signature on paid packs
	if m.Price > 0 && m.Signature == "" {
		warnings = append(warnings, "paid pack has no signature (vulnerable to tampering)")
	}
	
	// Check scenarios
	for i, scenario := range m.Scenarios {
		if scenario.Name == "" {
			warnings = append(warnings, 
				"scenario "+string(rune(i+1))+" has no name")
		}
		if len(scenario.Steps) == 0 {
			warnings = append(warnings, 
				"scenario '"+scenario.Name+"' has no steps")
		}
	}
	
	return warnings
}
