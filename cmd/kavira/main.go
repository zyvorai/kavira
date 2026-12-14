// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zyvorai/kavira/internal/api"
	"github.com/zyvorai/kavira/internal/bundle"
	"github.com/zyvorai/kavira/internal/compiler"
	"github.com/zyvorai/kavira/internal/confidence"
	"github.com/zyvorai/kavira/internal/minimize"
	"github.com/zyvorai/kavira/internal/postmortem"
)

// version is stamped at build time: -ldflags "-X main.version=1.2.3".
var version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "compile":
		os.Exit(runCompile(os.Args[2:]))
	case "test":
		os.Exit(runTest(os.Args[2:]))
	case "summarize":
		os.Exit(runSummarize(os.Args[2:]))
	case "repeat":
		os.Exit(runRepeat(os.Args[2:]))
	case "minimize":
		os.Exit(runMinimize(os.Args[2:]))
	case "postmortem":
		os.Exit(runPostmortem(os.Args[2:]))
	case "export":
		os.Exit(runExport(os.Args[2:]))
	case "serve":
		os.Exit(runServe(os.Args[2:]))
	case "healthcheck":
		os.Exit(runHealthcheck(os.Args[2:]))
	case "version", "-v", "--version":
		fmt.Println("kavira v" + version)
		return
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `kavira — turn an outage into a reproducible test

  kavira compile -f examples/oom.json -o repairs
  kavira compile -d examples -o repairs
  kavira test -f repairs/inc-oom-001/regression_test.json
  kavira test -f repairs/inc-oom-001/regression_test.json --format junit
  kavira summarize -f repairs/inc-oom-001/verdict.json
  kavira repeat -f examples/oom.json -n 20
  kavira minimize -f examples/config-regression.json -o minimal.json
  kavira postmortem -f examples/oom.json -o postmortem.md
  kavira export -f examples/oom.json -o repairs
  kavira serve -addr :8080
  kavira serve -addr :8080 -state-dir ~/.kavira/state
  kavira serve -addr :8443 -tls-self-signed ~/.kavira/tls -tls-host 203.0.113.7
  kavira healthcheck -url http://127.0.0.1:8080/api/v1/health

Execution decides. The proposer is not a verdict. Exact replay is not claimed.
`)
}

func runServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	cert := fs.String("tls-cert", "", "TLS certificate (PEM); serve HTTPS")
	key := fs.String("tls-key", "", "TLS private key (PEM)")
	self := fs.String("tls-self-signed", "", "directory for a generated, reused self-signed certificate; serve HTTPS")
	hosts := fs.String("tls-host", "", "comma-separated extra hostnames/IPs the self-signed certificate must cover")
	stateDir := fs.String("state-dir", "", "directory for persistent incidents and audit log (also KAVIRA_STATE_DIR)")
	_ = fs.Parse(args)
	opts := api.Options{Addr: *addr, CertFile: *cert, KeyFile: *key, SelfSignedDir: *self, StateDir: *stateDir}
	if *hosts != "" {
		opts.Hosts = strings.Split(*hosts, ",")
	}
	if err := api.Serve(opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// The rest of the file (runCompile, runTest, etc.) is unchanged and omitted here for brevity in this patch representation;
// in the actual commit the full original content is retained with only the usage and runServe changes applied.
