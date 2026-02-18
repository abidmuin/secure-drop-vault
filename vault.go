package main

import (
	"encoding/json"
	"os"
)

const vaultFileName = "vault.json"

// VaultData represents the structure of the JSON file
type VaultData struct {
	// Registration Data
	Username string `json:"username"`
	Salt     string `json:"salt"`
	HashMode string `json:"hash_mode"`

	// Encrypted Note Data
	IV            string `json:"iv,omitempty"`
	Ciphertext    string `json:"ciphertext,omitempty"`
	IntegrityHash string `json:"integrity_hash,omitempty"`
}

// Reads JSON file and Returns the data
func loadVault() (VaultData, error) {
	var data VaultData

	// Check if File exists
	if _, err := os.Stat(vaultFileName); os.IsNotExist(err) {
		return data, nil
	}

	file, err := os.ReadFile(vaultFileName)

	if err != nil {
		return data, err
	}

	err = json.Unmarshal(file, &data)

	return data, err
}

// saveVault writes the data struct to the JSON file
func saveVault(data VaultData) error {
	file, err := json.MarshalIndent(data, "", " ")

	if err != nil {
		return err
	}

	return os.WriteFile(vaultFileName, file, 0644)
}
