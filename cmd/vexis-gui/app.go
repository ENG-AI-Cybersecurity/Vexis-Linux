package main

import (
	"context"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// TODO: Connect to daemon when ready
}

// ListLabs returns all labs from the daemon
func (a *App) ListLabs() []map[string]string {
	// TODO: Call daemon via IPC
	return []map[string]string{
		{"id": "kali-1", "name": "Kali Linux", "status": "stopped"},
		{"id": "ubuntu-1", "name": "Ubuntu", "status": "running"},
	}
}

// StartLab starts a lab
func (a *App) StartLab(id string) error {
	// TODO: Call daemon to start lab
	return nil
}

// StopLab stops a lab
func (a *App) StopLab(id string) error {
	// TODO: Call daemon to stop lab
	return nil
}

// ListDistros returns available WSL distributions
func (a *App) ListDistros() []string {
	// TODO: Call daemon
	return []string{"kali-linux", "Ubuntu"}
}
