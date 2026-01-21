// Package security - DRM and Account Binding for Mission Packs
package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// License represents a user's license for a pack
type License struct {
	PackID          string    `json:"pack_id"`
	UserID          string    `json:"user_id"`
	Email           string    `json:"email"`
	PurchasedAt     time.Time `json:"purchased_at"`
	ExpiresAt       time.Time `json:"expires_at,omitempty"` // Zero = lifetime
	HardwareID      string    `json:"hardware_id"`
	MaxActivations  int       `json:"max_activations"`
	CurrentActivations int    `json:"current_activations"`
	OfflineGraceDays int      `json:"offline_grace_days"`
	LastVerified    time.Time `json:"last_verified"`
	Signature       string    `json:"signature"` // HMAC of license data
}

// LicenseVerifier handles pack license verification
type LicenseVerifier struct {
	licenseServer   string
	offlineGrace    time.Duration
	cachedLicenses  map[string]*License
	cacheFile       string
	hardwareID      string
}

// NewLicenseVerifier creates a new license verifier
func NewLicenseVerifier(licenseServer, cacheDir string) (*LicenseVerifier, error) {
	hwID, err := getHardwareID()
	if err != nil {
		return nil, fmt.Errorf("failed to get hardware ID: %w", err)
	}
	
	lv := &LicenseVerifier{
		licenseServer:  licenseServer,
		offlineGrace:   7 * 24 * time.Hour, // 7 days default
		cachedLicenses: make(map[string]*License),
		cacheFile:      cacheDir + "/licenses.json",
		hardwareID:     hwID,
	}
	
	// Load cached licenses
	lv.loadCache()
	
	return lv, nil
}

// VerifyLicense checks if a pack is licensed for this user/machine
func (lv *LicenseVerifier) VerifyLicense(packID, userToken string) error {
	// Check cache first
	if license, ok := lv.cachedLicenses[packID]; ok {
		// Check if still within offline grace period
		if time.Since(license.LastVerified) < lv.offlineGrace {
			// Verify hardware binding
			if license.HardwareID != lv.hardwareID {
				return errors.New("license is bound to a different device")
			}
			
			// Check expiration
			if !license.ExpiresAt.IsZero() && time.Now().After(license.ExpiresAt) {
				return errors.New("license has expired")
			}
			
			return nil
		}
	}
	
	// Try online verification
	license, err := lv.verifyOnline(packID, userToken)
	if err != nil {
		// If offline and within grace period, use cached license
		if cached, ok := lv.cachedLicenses[packID]; ok {
			if time.Since(cached.LastVerified) < time.Duration(cached.OfflineGraceDays)*24*time.Hour {
				return nil
			}
		}
		return fmt.Errorf("license verification failed: %w", err)
	}
	
	// Update cache
	license.LastVerified = time.Now()
	lv.cachedLicenses[packID] = license
	lv.saveCache()
	
	return nil
}

// verifyOnline contacts the license server to verify a pack
func (lv *LicenseVerifier) verifyOnline(packID, userToken string) (*License, error) {
	if lv.licenseServer == "" {
		return nil, errors.New("no license server configured")
	}
	
	// Build request
	reqBody := struct {
		PackID     string `json:"pack_id"`
		UserToken  string `json:"user_token"`
		HardwareID string `json:"hardware_id"`
	}{
		PackID:     packID,
		UserToken:  userToken,
		HardwareID: lv.hardwareID,
	}
	
	body, _ := json.Marshal(reqBody)
	
	// Make request
	resp, err := http.Post(
		lv.licenseServer+"/verify",
		"application/json",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("license server returned status %d", resp.StatusCode)
	}
	
	// Parse response
	var license License
	if err := json.NewDecoder(resp.Body).Decode(&license); err != nil {
		return nil, err
	}
	
	// Verify hardware binding
	if license.HardwareID != "" && license.HardwareID != lv.hardwareID {
		return nil, errors.New("license is bound to a different device")
	}
	
	return &license, nil
}

// ActivatePack activates a pack on this device
func (lv *LicenseVerifier) ActivatePack(packID, activationCode string) error {
	if lv.licenseServer == "" {
		return errors.New("no license server configured")
	}
	
	reqBody := struct {
		PackID         string `json:"pack_id"`
		ActivationCode string `json:"activation_code"`
		HardwareID     string `json:"hardware_id"`
		DeviceName     string `json:"device_name"`
	}{
		PackID:         packID,
		ActivationCode: activationCode,
		HardwareID:     lv.hardwareID,
		DeviceName:     getDeviceName(),
	}
	
	body, _ := json.Marshal(reqBody)
	
	resp, err := http.Post(
		lv.licenseServer+"/activate",
		"application/json",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("activation failed with status %d", resp.StatusCode)
	}
	
	// Parse and cache the license
	var license License
	if err := json.NewDecoder(resp.Body).Decode(&license); err != nil {
		return err
	}
	
	license.LastVerified = time.Now()
	lv.cachedLicenses[packID] = &license
	lv.saveCache()
	
	return nil
}

// DeactivatePack deactivates a pack on this device
func (lv *LicenseVerifier) DeactivatePack(packID, userToken string) error {
	if lv.licenseServer == "" {
		return errors.New("no license server configured")
	}
	
	reqBody := struct {
		PackID     string `json:"pack_id"`
		UserToken  string `json:"user_token"`
		HardwareID string `json:"hardware_id"`
	}{
		PackID:     packID,
		UserToken:  userToken,
		HardwareID: lv.hardwareID,
	}
	
	body, _ := json.Marshal(reqBody)
	
	resp, err := http.Post(
		lv.licenseServer+"/deactivate",
		"application/json",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("deactivation failed with status %d", resp.StatusCode)
	}
	
	// Remove from cache
	delete(lv.cachedLicenses, packID)
	lv.saveCache()
	
	return nil
}

// loadCache loads cached licenses from disk
func (lv *LicenseVerifier) loadCache() error {
	data, err := os.ReadFile(lv.cacheFile)
	if err != nil {
		return err
	}
	
	return json.Unmarshal(data, &lv.cachedLicenses)
}

// saveCache saves cached licenses to disk
func (lv *LicenseVerifier) saveCache() error {
	data, err := json.MarshalIndent(lv.cachedLicenses, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(lv.cacheFile, data, 0600)
}

// getHardwareID generates a unique hardware fingerprint
func getHardwareID() (string, error) {
	var components []string
	
	switch runtime.GOOS {
	case "windows":
		// Get Windows machine GUID
		out, err := exec.Command("wmic", "csproduct", "get", "UUID").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			if len(lines) > 1 {
				components = append(components, strings.TrimSpace(lines[1]))
			}
		}
		
		// Get CPU ID
		out, err = exec.Command("wmic", "cpu", "get", "processorid").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			if len(lines) > 1 {
				components = append(components, strings.TrimSpace(lines[1]))
			}
		}
		
	case "linux":
		// Get machine-id
		if data, err := os.ReadFile("/etc/machine-id"); err == nil {
			components = append(components, strings.TrimSpace(string(data)))
		}
		
		// Get DMI product UUID
		if data, err := os.ReadFile("/sys/class/dmi/id/product_uuid"); err == nil {
			components = append(components, strings.TrimSpace(string(data)))
		}
		
	case "darwin":
		// Get hardware UUID
		out, err := exec.Command("system_profiler", "SPHardwareDataType").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.Contains(line, "Hardware UUID") {
					parts := strings.Split(line, ":")
					if len(parts) > 1 {
						components = append(components, strings.TrimSpace(parts[1]))
					}
				}
			}
		}
	}
	
	if len(components) == 0 {
		return "", errors.New("could not determine hardware ID")
	}
	
	// Combine components and hash
	combined := strings.Join(components, "|")
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:16]), nil // First 16 bytes = 32 hex chars
}

// getDeviceName returns a human-readable device name
func getDeviceName() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "Unknown Device"
	}
	return hostname
}

// GenerateLicenseSignature creates an HMAC signature for a license
func GenerateLicenseSignature(license *License, secret []byte) string {
	data := fmt.Sprintf("%s|%s|%s|%d|%s",
		license.PackID,
		license.UserID,
		license.HardwareID,
		license.PurchasedAt.Unix(),
		license.ExpiresAt.Format(time.RFC3339),
	)
	
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyLicenseSignature verifies a license signature
func VerifyLicenseSignature(license *License, secret []byte) bool {
	expected := GenerateLicenseSignature(license, secret)
	return hmac.Equal([]byte(expected), []byte(license.Signature))
}
