// Package tablets keeps the record of the tablets this computer has met.
package tablets

import (
	"encoding/json"
	"fmt"

	"inkfoundry/internal/application"
	"inkfoundry/internal/infrastructure/files"
)

// Store is the record's file.
type Store struct{ Path string }

// kept is one tablet as the file states it.
type kept struct {
	Identity    string `json:"identity"`
	Address     string `json:"address,omitempty"`
	PreparedFor string `json:"preparedFor,omitempty"`
}

// Load reads the record; no file means no tablets.
func (s Store) Load() ([]application.Known, error) {
	data, found, err := files.Read(s.Path)
	if err != nil || !found {
		return nil, err
	}
	var all []kept
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("the record of tablets, %s, cannot be read; delete it and connect the cable to start afresh: %w", s.Path, err)
	}
	known := make([]application.Known, len(all))
	for i, k := range all {
		known[i] = application.Known(k)
	}
	return known, nil
}

// Save replaces the record.
func (s Store) Save(known []application.Known) error {
	all := make([]kept, len(known))
	for i, k := range known {
		all[i] = kept(k)
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("write the record of tablets: %w", err)
	}
	return files.Write(s.Path, data)
}
