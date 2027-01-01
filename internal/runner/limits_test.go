// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package runner

import (
	"testing"

	"github.com/zyvorai/kavira/internal/bundle"
)

// The runners are exported, so they hold their own limits even for a condition that skipped validation.
func TestRunnersRefuseUnvalidatedSizes(t *testing.T) {
	huge := int(^uint(0) >> 1)
	for name, r := range map[string]Result{
		"oom":     RunOOM(bundle.Workload{Requests: huge, BytesPerRequest: 1}, 1, false),
		"network": RunNetwork(bundle.NetworkCondition{Attempts: 1, TimeoutMs: 1, ResponseBytes: huge}),
		"dns":     RunDNS(bundle.DNSCondition{Lookups: huge}),
		"pool":    RunPool(bundle.PoolCondition{PoolSize: huge, Clients: 1, RequestsPerClient: 1}),
		"retry":   RunRetry(bundle.RetryCondition{Clients: huge}),
	} {
		if r.Passed || r.Failures == 0 {
			t.Fatalf("%s ran an oversized condition: %+v", name, r)
		}
	}
}
