// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package ingest contains small, stdlib-only helpers that turn common raw
// artifacts (log lines, kubectl snippets, simple metrics) into a draft
// EvidenceBundle. The result is always a proposal: the caller must still
// validate and compile it. Execution remains the only source of a verdict.
package ingest

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zyvorai/kavira/internal/bundle"
)

// Draft is a partially filled Bundle ready for review or further editing.
// Fields that could not be inferred are left zero.
type Draft struct {
	Bundle bundle.Bundle `json:"bundle"`
	Notes  []string      `json:"notes"` // what was inferred and what is still missing
}

// FromText examines raw text (logs, describe output, metrics) and returns the
// best draft it can build. It never claims a root cause.
func FromText(raw string) Draft {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Draft{Notes: []string{"empty input"}}
	}
	lower := strings.ToLower(raw)

	switch {
	case strings.Contains(lower, "oomkilled") || strings.Contains(lower, "out of memory") || strings.Contains(lower, "memory limit"):
		return draftOOM(raw)
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "connection timed out") || strings.Contains(lower, "i/o timeout"):
		return draftNetwork(raw)
	case strings.Contains(lower, "disk") && (strings.Contains(lower, "full") || strings.Contains(lower, "quota") || strings.Contains(lower, "no space")):
		return draftDisk(raw)
	default:
		return Draft{
			Bundle: bundle.Bundle{
				ID:      "draft-" + strconv.FormatInt(time.Now().Unix(), 10),
				Class:   "unsupported",
				Symptom: "unrecognized artifact",
				Evidence: bundle.Evidence{
					Notes: []string{firstLines(raw, 5)},
				},
			},
			Notes: []string{"could not match a known class; review and set class/evidence manually"},
		}
	}
}

func draftOOM(raw string) Draft {
	b := bundle.Bundle{
		ID:      "draft-oom-" + strconv.FormatInt(time.Now().Unix(), 10),
		Class:   bundle.ClassOOM,
		Service: extractService(raw),
		Symptom: "container OOMKilled or memory limit exceeded",
		Workload: bundle.Workload{
			Name:            "inferred",
			Requests:        1,
			BytesPerRequest: 1 << 20,
			Hold:            true,
		},
		Evidence: bundle.Evidence{
			Notes: []string{"inferred from log text; set memory_limit_bytes and observed_peak_bytes from metrics"},
		},
	}
	if m := regexp.MustCompile(`(?i)(?:limit|memory)[\s:=]+(\d+)([kmg]?)`).FindStringSubmatch(raw); len(m) > 1 {
		if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			switch strings.ToLower(m[2]) {
			case "k":
				n *= 1 << 10
			case "m":
				n *= 1 << 20
			case "g":
				n *= 1 << 30
			}
			b.Evidence.MemoryLimitBytes = n
		}
	}
	return Draft{
		Bundle: b,
		Notes:  []string{"class set to container_oom; fill workload and exact limits before compile"},
	}
}

func draftNetwork(raw string) Draft {
	b := bundle.Bundle{
		ID:      "draft-net-" + strconv.FormatInt(time.Now().Unix(), 10),
		Class:   bundle.ClassNetwork,
		Service: extractService(raw),
		Symptom: "network timeout or connection failure",
		Network: &bundle.NetworkCondition{
			TimeoutMs: 1000,
			Attempts:  3,
		},
		Evidence: bundle.Evidence{
			Notes: []string{"inferred from timeout language; set delay_ms / loss_percent from measurements"},
		},
	}
	if m := regexp.MustCompile(`(?i)(\d+)\s*ms`).FindStringSubmatch(raw); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n < 60_000 {
			b.Network.TimeoutMs = n
			b.Evidence.P99Ms = n
		}
	}
	return Draft{
		Bundle: b,
		Notes:  []string{"class set to network_timeout; confirm conditions before compile"},
	}
}

func draftDisk(raw string) Draft {
	b := bundle.Bundle{
		ID:      "draft-disk-" + strconv.FormatInt(time.Now().Unix(), 10),
		Class:   bundle.ClassDisk,
		Service: extractService(raw),
		Symptom: "disk full, quota exceeded or no space left",
		Workload: bundle.Workload{
			Name:            "inferred",
			Requests:        1,
			BytesPerRequest: 1 << 20,
		},
		Evidence: bundle.Evidence{
			Notes: []string{"inferred from disk language; set disk_limit_bytes and observed_used_bytes"},
		},
	}
	return Draft{
		Bundle: b,
		Notes:  []string{"class set to disk_pressure; fill exact limits before compile"},
	}
}

func extractService(raw string) string {
	// very light: first word that looks like a name after "service" or "pod"
	re := regexp.MustCompile(`(?i)(?:service|pod|container)[\s:]+([a-z0-9][a-z0-9-]{1,40})`)
	if m := re.FindStringSubmatch(raw); len(m) > 1 {
		return m[1]
	}
	return "unknown"
}

func firstLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}

// ToJSON returns a pretty draft for the CLI or API.
func (d Draft) ToJSON() ([]byte, error) {
	return json.MarshalIndent(d, "", "  ")
}

// String is a short human summary.
func (d Draft) String() string {
	return fmt.Sprintf("draft %s class=%s service=%s notes=%d",
		d.Bundle.ID, d.Bundle.Class, d.Bundle.Service, len(d.Notes))
}
