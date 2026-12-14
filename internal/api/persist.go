// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zyvorai/kavira/internal/bundle"
	"github.com/zyvorai/kavira/internal/compiler"
)

// maxPersistedIncidents bounds the on-disk store so a long-running process
// or hostile compile loop cannot fill the disk. Oldest are dropped first.
const maxPersistedIncidents = 500

// state holds the serializable parts of a Server.
type state struct {
	Reports map[string]compiler.Report `json:"reports"`
	Bundles map[string]bundle.Bundle   `json:"bundles"`
	Audit   []Audit                     `json:"audit"`
}

// persistDir returns the directory used for persistence, or "" when disabled.
func persistDir() string {
	if d := os.Getenv("KAVIRA_STATE_DIR"); d != "" {
		return d
	}
	return ""
}

// loadState reads a previously written state directory. Missing directory or
// empty store is not an error; a corrupt file is returned so the caller can
// decide.
func loadState(dir string) (state, error) {
	var st state
	st.Reports = map[string]compiler.Report{}
	st.Bundles = map[string]bundle.Bundle{}
	if dir == "" {
		return st, nil
	}
	path := filepath.Join(dir, "state.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return st, err
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return st, fmt.Errorf("state.json: %w", err)
	}
	if st.Reports == nil {
		st.Reports = map[string]compiler.Report{}
	}
	if st.Bundles == nil {
		st.Bundles = map[string]bundle.Bundle{}
	}
	return st, nil
}

// saveState writes the current reports, bundles and audit log atomically
// (write temp + rename). It drops the oldest incidents when the count exceeds
// maxPersistedIncidents.
func saveState(dir string, reports map[string]compiler.Report, bundles map[string]bundle.Bundle, audit []Audit) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Bound the store. Prefer keeping the most recently audited incidents.
	if len(reports) > maxPersistedIncidents {
		keep := map[string]bool{}
		// Walk audit newest-first and keep the first max IDs that still exist.
		for i := len(audit) - 1; i >= 0 && len(keep) < maxPersistedIncidents; i-- {
			id := audit[i].ID
			if _, ok := reports[id]; ok {
				keep[id] = true
			}
		}
		// If audit is short, fill with any remaining IDs (stable order).
		if len(keep) < maxPersistedIncidents {
			ids := make([]string, 0, len(reports))
			for id := range reports {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				if len(keep) >= maxPersistedIncidents {
					break
				}
				keep[id] = true
			}
		}
		filteredR := map[string]compiler.Report{}
		filteredB := map[string]bundle.Bundle{}
		for id := range keep {
			filteredR[id] = reports[id]
			if b, ok := bundles[id]; ok {
				filteredB[id] = b
			}
		}
		reports = filteredR
		bundles = filteredB
	}
	st := state{Reports: reports, Bundles: bundles, Audit: audit}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp := filepath.Join(dir, "state.json.tmp")
	dest := filepath.Join(dir, "state.json")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

// cleanID keeps only characters safe for a filename / map key already used
// by the rest of the server.
func cleanID(id string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, id)
}
