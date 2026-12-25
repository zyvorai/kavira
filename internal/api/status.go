// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"net/http"
)

// statusHandler reports which optional features are enabled on this server.
// Useful for the console or operators. Never claims a verdict.
func (s *Server) statusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"product":          "kavira",
		"exact_replay":     false,
		"persistent_state": s.stateDir != "",
		"webhook":          s.webhookURL != "",
		"ingest":           true,
		"classes":          true,
		"demo_gate":        s.demoGate,
	})
}
