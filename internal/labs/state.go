package labs

import (
	"database/sql"
	"time"
)

// State represents the persistent state of a lab
type State struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Distro    string    `json:"distro"`
	Status    string    `json:"status"`
	PackID    string    `json:"pack_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// StateStore manages lab state persistence
type StateStore struct {
	db *sql.DB
}

// NewStateStore creates a new state store
func NewStateStore(dbPath string) (*StateStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Create tables
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS labs (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			distro TEXT NOT NULL,
			status TEXT NOT NULL,
			pack_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	return &StateStore{db: db}, nil
}

// Save saves a lab state
func (s *StateStore) Save(state *State) error {
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO labs (id, name, distro, status, pack_id, updated_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, state.ID, state.Name, state.Distro, state.Status, state.PackID)
	return err
}

// Get retrieves a lab state by ID
func (s *StateStore) Get(id string) (*State, error) {
	var state State
	err := s.db.QueryRow(`
		SELECT id, name, distro, status, pack_id, created_at, updated_at FROM labs WHERE id = ?
	`, id).Scan(&state.ID, &state.Name, &state.Distro, &state.Status, &state.PackID, &state.CreatedAt, &state.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &state, nil
}

// List returns all lab states
func (s *StateStore) List() ([]*State, error) {
	rows, err := s.db.Query(`
		SELECT id, name, distro, status, pack_id, created_at, updated_at FROM labs
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*State
	for rows.Next() {
		var state State
		if err := rows.Scan(&state.ID, &state.Name, &state.Distro, &state.Status, &state.PackID, &state.CreatedAt, &state.UpdatedAt); err != nil {
			return nil, err
		}
		states = append(states, &state)
	}
	return states, nil
}

// Delete removes a lab state
func (s *StateStore) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM labs WHERE id = ?`, id)
	return err
}
