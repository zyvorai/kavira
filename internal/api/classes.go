// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"net/http"

	"github.com/zyvorai/kavira/internal/bundle"
)

// classesHandler returns the list of supported incident classes in display order.
// Useful for the console when building a new bundle or filtering.
func (s *Server) classesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"classes": bundle.Classes,
	})
}
