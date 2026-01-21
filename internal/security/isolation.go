// Package security provides isolation and protection mechanisms for VEXIS labs
package security

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

// IsolationConfig defines the security isolation parameters for a lab
type IsolationConfig struct {
	// Seccomp enables syscall filtering
	Seccomp bool `json:"seccomp"`
	
	// SeccompProfile is the path to a custom seccomp profile (JSON)
	SeccompProfile string `json:"seccomp_profile,omitempty"`
	
	// Capabilities is the list of Linux capabilities to grant
	// Example: CAP_NET_ADMIN, CAP_SYS_PTRACE
	Capabilities []string `json:"capabilities"`
	
	// DropCapabilities is the list of capabilities to explicitly drop
	DropCapabilities []string `json:"drop_capabilities"`
	
	// Namespaces defines which namespaces to use for isolation
	Namespaces NamespaceConfig `json:"namespaces"`
	
	// ReadOnlyRoot makes the root filesystem read-only
	ReadOnlyRoot bool `json:"readonly_root"`
	
	// NoNewPrivileges prevents privilege escalation
	NoNewPrivileges bool `json:"no_new_privileges"`
	
	// NetworkPolicy defines network access rules
	NetworkPolicy NetworkPolicy `json:"network_policy"`
	
	// ResourceLimits defines CPU/memory limits
	ResourceLimits ResourceLimits `json:"resource_limits"`
}

// NamespaceConfig defines which Linux namespaces to use
type NamespaceConfig struct {
	PID     bool `json:"pid"`     // Process isolation
	Network bool `json:"network"` // Network isolation
	Mount   bool `json:"mount"`   // Filesystem isolation
	User    bool `json:"user"`    // User/group isolation
	IPC     bool `json:"ipc"`     // Inter-process communication isolation
	UTS     bool `json:"uts"`     // Hostname isolation
	Cgroup  bool `json:"cgroup"`  // Resource control isolation
}

// NetworkPolicy defines network access rules
type NetworkPolicy struct {
	// Mode: "none", "host", "bridge", "nat"
	Mode string `json:"mode"`
	
	// AllowedPorts for outbound connections
	AllowedPorts []int `json:"allowed_ports,omitempty"`
	
	// AllowedHosts for outbound connections
	AllowedHosts []string `json:"allowed_hosts,omitempty"`
	
	// DenyAll blocks all network access
	DenyAll bool `json:"deny_all"`
}

// ResourceLimits defines resource constraints
type ResourceLimits struct {
	// MaxMemoryMB is the maximum memory in megabytes (0 = unlimited)
	MaxMemoryMB int64 `json:"max_memory_mb"`
	
	// MaxCPUPercent is the maximum CPU percentage (0-100, 0 = unlimited)
	MaxCPUPercent int `json:"max_cpu_percent"`
	
	// MaxProcesses is the maximum number of processes
	MaxProcesses int `json:"max_processes"`
	
	// MaxOpenFiles is the maximum number of open file descriptors
	MaxOpenFiles int `json:"max_open_files"`
}

// Presets for common isolation levels
var (
	// IsolationMinimalConfig provides basic isolation (shared kernel, basic namespaces)
	IsolationMinimalConfig = IsolationConfig{
		Seccomp: false,
		Namespaces: NamespaceConfig{
			PID:   true,
			Mount: true,
		},
		ReadOnlyRoot:    false,
		NoNewPrivileges: false,
		NetworkPolicy: NetworkPolicy{
			Mode: "bridge",
		},
	}
	
	// IsolationStandardConfig provides standard isolation (+ seccomp, capabilities)
	IsolationStandardConfig = IsolationConfig{
		Seccomp: true,
		Capabilities: []string{
			"CAP_NET_BIND_SERVICE",
			"CAP_NET_RAW",
		},
		DropCapabilities: []string{
			"CAP_SYS_ADMIN",
			"CAP_SYS_PTRACE",
			"CAP_SYS_MODULE",
		},
		Namespaces: NamespaceConfig{
			PID:     true,
			Network: true,
			Mount:   true,
			User:    true,
			IPC:     true,
		},
		ReadOnlyRoot:    false,
		NoNewPrivileges: true,
		NetworkPolicy: NetworkPolicy{
			Mode: "nat",
		},
		ResourceLimits: ResourceLimits{
			MaxMemoryMB:   512,
			MaxCPUPercent: 50,
			MaxProcesses:  100,
		},
	}
	
	// IsolationStrictConfig provides strict isolation (+ read-only root, network policy)
	IsolationStrictConfig = IsolationConfig{
		Seccomp: true,
		Capabilities: []string{
			"CAP_NET_BIND_SERVICE",
		},
		DropCapabilities: []string{
			"CAP_SYS_ADMIN",
			"CAP_SYS_PTRACE",
			"CAP_SYS_MODULE",
			"CAP_NET_ADMIN",
			"CAP_MKNOD",
		},
		Namespaces: NamespaceConfig{
			PID:     true,
			Network: true,
			Mount:   true,
			User:    true,
			IPC:     true,
			UTS:     true,
			Cgroup:  true,
		},
		ReadOnlyRoot:    true,
		NoNewPrivileges: true,
		NetworkPolicy: NetworkPolicy{
			Mode:         "nat",
			AllowedPorts: []int{80, 443, 53},
		},
		ResourceLimits: ResourceLimits{
			MaxMemoryMB:   256,
			MaxCPUPercent: 25,
			MaxProcesses:  50,
			MaxOpenFiles:  1024,
		},
	}
	
	// IsolationParanoidConfig provides maximum isolation (full VM-like)
	IsolationParanoidConfig = IsolationConfig{
		Seccomp:          true,
		Capabilities:     []string{}, // No capabilities
		DropCapabilities: []string{"ALL"},
		Namespaces: NamespaceConfig{
			PID:     true,
			Network: true,
			Mount:   true,
			User:    true,
			IPC:     true,
			UTS:     true,
			Cgroup:  true,
		},
		ReadOnlyRoot:    true,
		NoNewPrivileges: true,
		NetworkPolicy: NetworkPolicy{
			Mode:    "none",
			DenyAll: true,
		},
		ResourceLimits: ResourceLimits{
			MaxMemoryMB:   128,
			MaxCPUPercent: 10,
			MaxProcesses:  20,
			MaxOpenFiles:  256,
		},
	}
)

// GetPreset returns an isolation config preset by name
func GetIsolationPreset(name string) (IsolationConfig, error) {
	switch name {
	case "minimal":
		return IsolationMinimalConfig, nil
	case "standard":
		return IsolationStandardConfig, nil
	case "strict":
		return IsolationStrictConfig, nil
	case "paranoid":
		return IsolationParanoidConfig, nil
	default:
		return IsolationConfig{}, fmt.Errorf("unknown isolation preset: %s", name)
	}
}

// Signature verification for Mission Packs

// PackSignature represents a signed mission pack
type PackSignature struct {
	PackID      string `json:"pack_id"`
	Version     string `json:"version"`
	Hash        []byte `json:"hash"`       // SHA-256 of pack contents
	Signature   []byte `json:"signature"`  // RSA signature of hash
	SignedAt    int64  `json:"signed_at"`  // Unix timestamp
	SignerKeyID string `json:"signer_key_id"`
}

// SignPack signs a mission pack with an RSA private key
func SignPack(packPath string, privateKey *rsa.PrivateKey, keyID string) (*PackSignature, error) {
	// Read pack contents
	data, err := os.ReadFile(packPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read pack: %w", err)
	}
	
	// Calculate SHA-256 hash
	hash := sha256.Sum256(data)
	
	// Sign the hash
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return nil, fmt.Errorf("failed to sign pack: %w", err)
	}
	
	return &PackSignature{
		Hash:        hash[:],
		Signature:   signature,
		SignerKeyID: keyID,
	}, nil
}

// VerifyPackSignature verifies a pack's signature
func VerifyPackSignature(packPath string, sig *PackSignature, publicKey *rsa.PublicKey) error {
	// Read pack contents
	data, err := os.ReadFile(packPath)
	if err != nil {
		return fmt.Errorf("failed to read pack: %w", err)
	}
	
	// Calculate SHA-256 hash
	hash := sha256.Sum256(data)
	
	// Verify hash matches
	if string(hash[:]) != string(sig.Hash) {
		return errors.New("pack hash mismatch - file may have been tampered with")
	}
	
	// Verify signature
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], sig.Signature)
	if err != nil {
		return errors.New("invalid signature - pack is not authentic")
	}
	
	return nil
}

// GenerateKeyPair generates a new RSA-2048 key pair for pack signing
func GenerateKeyPair() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	return privateKey, &privateKey.PublicKey, nil
}

// SavePrivateKey saves an RSA private key to a PEM file
func SavePrivateKey(key *rsa.PrivateKey, path string) error {
	keyBytes := x509.MarshalPKCS1PrivateKey(key)
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: keyBytes,
	}
	return os.WriteFile(path, pem.EncodeToMemory(block), 0600)
}

// LoadPrivateKey loads an RSA private key from a PEM file
func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "RSA PRIVATE KEY" {
		return nil, errors.New("invalid private key file")
	}
	
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// SavePublicKey saves an RSA public key to a PEM file
func SavePublicKey(key *rsa.PublicKey, path string) error {
	keyBytes, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return err
	}
	block := &pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: keyBytes,
	}
	return os.WriteFile(path, pem.EncodeToMemory(block), 0644)
}

// LoadPublicKey loads an RSA public key from a PEM file
func LoadPublicKey(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "RSA PUBLIC KEY" {
		return nil, errors.New("invalid public key file")
	}
	
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}
	
	return rsaPub, nil
}
