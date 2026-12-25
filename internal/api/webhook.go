// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/zyvorai/kavira/internal/bundle"
	"github.com/zyvorai/kavira/internal/compiler"
)

// fireWebhook posts a small JSON payload when a repair is confirmed.
// It is best-effort and non-blocking: a failure is logged and never fails the request.
// The payload never claims a root cause; it only reports what execution showed.
func fireWebhook(url string, b bundle.Bundle, rep compiler.Report) {
	if url == "" || rep.Verdict != "repair_held" {
		return
	}
	payload := map[string]any{
		"event":        "repair_held",
		"id":           rep.ID,
		"class":        b.Class,
		"service":      b.Service,
		"verdict":      rep.Verdict,
		"at":           time.Now().UTC().Format(time.RFC3339),
		"exact_replay": false,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "kavira-webhook")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "webhook: %v\n", err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "webhook: %s\n", res.Status)
	}
}
