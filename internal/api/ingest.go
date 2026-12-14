// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/zyvorai/kavira/internal/ingest"
)

// ingestHandler accepts raw text and returns a draft EvidenceBundle.
// The draft is a proposal only; it must still be reviewed and compiled.
// Never claims a root cause or a verdict.
func (s *Server) ingestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(raw) > 1<<20 {
		writeError(w, http.StatusRequestEntityTooLarge, "input exceeds 1 MiB")
		return
	}
	d := ingest.FromText(string(raw))
	writeJSON(w, http.StatusOK, map[string]any{
		"draft": d.Bundle,
		"notes": d.Notes,
	})
}
