package vault

import (
	"encoding/json"
	"fmt"
	"os"
)

// Entry represents a single credential entry.
type Entry struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

// Vault represents the collection of entries.
type Vault struct {
	Entries []Entry `json:"entries"`
}

// NewVault creates a new empty vault.
func NewVault() *Vault {
	return &Vault{
		Entries: []Entry{},
	}
}

// Serialize converts the vault to JSON bytes.
func (v *Vault) Serialize() ([]byte, error) {
	return json.Marshal(v)
}

// Deserialize populates the vault from JSON bytes.
func (v *Vault) Deserialize(data []byte) error {
	return json.Unmarshal(data, v)
}

// Save writes the binary data to a file with 0600 permissions.
func Save(path string, data []byte) error {
	return os.WriteFile(path, data, 0600)
}

// Load reads the binary data from a file.
func Load(path string) ([]byte, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("vault file does not exist. Run 'init' first")
	}
	return os.ReadFile(path)
}
