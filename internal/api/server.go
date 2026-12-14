// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/zyvorai/kavira/internal/bundle"
	"github.com/zyvorai/kavira/internal/compiler"
	"github.com/zyvorai/kavira/internal/confidence"
	"github.com/zyvorai/kavira/internal/minimize"
	"github.com/zyvorai/kavira/internal/postmortem"
)

//go:embed fixtures/*.json
var fixtureFS embed.FS

type Server struct {
	mu         sync.Mutex
	reports    map[string]compiler.Report
	bundles    map[string]bundle.Bundle
	audit      []Audit
	key        []byte
	password   string
	// demoGate is true while the documented default password is in use.
	demoGate     bool
	defaultKey   bool
	secureCookie bool
	stateDir     string // empty = in-memory only
	webhookURL   string // empty = no webhook
	// heavy admits one repeat/minimize run at a time; they really execute workloads.
	heavy chan struct{}
}

const (
	defaultPassword = "Admin@321"
	defaultKey      = "kavira-dev-session"
	sessionTTL      = 12 * time.Hour
	cookieName      = "kavira_session"
)

type Audit struct {
	At      string `json:"at"`
	Action  string `json:"action"`
	ID      string `json:"id"`
	Verdict string `json:"verdict"`
	Prev    string `json:"prev"`
	Hash    string `json:"hash"`
}

func New() *Server {
	return newWithDir(persistDir())
}

func newWithDir(dir string) *Server {
	key := os.Getenv("KAVIRA_SESSION_KEY")
	usingDefaultKey := key == ""
	if usingDefaultKey {
		key = defaultKey
	}
	password := os.Getenv("KAVIRA_ADMIN_PASSWORD")
	if password == "" {
		password = defaultPassword
	}
	webhook := os.Getenv("KAVIRA_WEBHOOK_URL")
	s := &Server{
		reports:      map[string]compiler.Report{},
		bundles:      map[string]bundle.Bundle{},
		key:          []byte(key),
		password:     password,
		demoGate:     password == defaultPassword,
		defaultKey:   usingDefaultKey,
		secureCookie: os.Getenv("KAVIRA_COOKIE_SECURE") == "1",
		stateDir:     dir,
		webhookURL:   webhook,
		heavy:        make(chan struct{}, 1),
	}
	if dir != "" {
		if st, err := loadState(dir); err == nil {
			s.reports = st.Reports
			s.bundles = st.Bundles
			s.audit = st.Audit
		} else {
			fmt.Fprintf(os.Stderr, "warning: could not load state from %s: %v (starting empty)\n", dir, err)
		}
	}
	s.seed()
	return s
}

func (s *Server) seed() {
	entries, err := fs.ReadDir(fixtureFS, "fixtures")
	if err != nil {
		return
	}
	for _, e := range entries {
		raw, err := fixtureFS.ReadFile("fixtures/" + e.Name())
		if err != nil {
			continue
		}
		b, err := bundle.Parse(raw)
		if err != nil {
			continue
		}
		// Do not overwrite an incident that was already persisted.
		if _, exists := s.reports[b.ID]; exists {
			continue
		}
		s.store(b, compiler.Compile(b), "seed")
	}
}

func (s *Server) store(b bundle.Bundle, rep compiler.Report, action string) {
	s.bundles[rep.ID] = b
	s.reports[rep.ID] = rep
	prev := ""
	if n := len(s.audit); n > 0 {
		prev = s.audit[n-1].Hash
	}
	body := prev + "|" + action + "|" + rep.ID + "|" + rep.Verdict
	sum := sha256.Sum256([]byte(body))
	s.audit = append(s.audit, Audit{
		At: time.Now().UTC().Format(time.RFC3339), Action: action, ID: rep.ID,
		Verdict: rep.Verdict, Prev: prev, Hash: hex.EncodeToString(sum[:]),
	})
	if s.stateDir != "" {
		if err := saveState(s.stateDir, s.reports, s.bundles, s.audit); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not save state to %s: %v\n", s.stateDir, err)
		}
	}
	// Best-effort webhook; never blocks the request path.
	go fireWebhook(s.webhookURL, b, rep)
}

// Listen serves plain HTTP until SIGINT or SIGTERM, then shuts down gracefully.
func Listen(addr string) error { return Serve(Options{Addr: addr}) }

// Serve runs the console, over HTTPS when opts carries a certificate (or asks for a self-signed one).
func Serve(opts Options) error {
	useTLS, err := opts.resolveTLS()
	if err != nil {
		return err
	}
	dir := opts.StateDir
	if dir == "" {
		dir = persistDir()
	}
	s := newWithDir(dir)
	if opts.WebhookURL != "" {
		s.webhookURL = opts.WebhookURL
	}
	if useTLS {
		s.secureCookie = true // never send the session cookie over plain HTTP when we terminate TLS
	}
	scheme, addr := "http", opts.Addr
	if useTLS {
		scheme = "https"
	}
	if s.demoGate {
		fmt.Fprintf(os.Stderr, "kavira console on %s://%s  admin / %s (demo gate; set KAVIRA_ADMIN_PASSWORD)\n", scheme, addr, s.password)
	} else {
		fmt.Fprintf(os.Stderr, "kavira console on %s://%s\n", scheme, addr)
	}
	if strings.HasPrefix(addr, ":") {
		fmt.Fprintf(os.Stderr, "open %s://127.0.0.1%s\n", scheme, addr)
	}
	if s.stateDir != "" {
		fmt.Fprintf(os.Stderr, "state: incidents and audit log persist in %s\n", s.stateDir)
	}
	if s.webhookURL != "" {
		fmt.Fprintf(os.Stderr, "webhook: will POST repair_held events to %s\n", s.webhookURL)
	}
	if useTLS && opts.SelfSignedDir != "" {
		fmt.Fprintf(os.Stderr, "tls: self-signed certificate in %s (browsers will ask you to accept it once)\n", opts.SelfSignedDir)
	}
	if !loopback(addr) && (s.demoGate || s.defaultKey) {
		fmt.Fprintln(os.Stderr, "warning: listening beyond loopback with the default password or session key; set KAVIRA_ADMIN_PASSWORD and KAVIRA_SESSION_KEY")
	}
	if !loopback(addr) && !useTLS {
		fmt.Fprintln(os.Stderr, "warning: serving plain HTTP beyond loopback; use -tls-cert/-tls-key, -tls-self-signed, or a TLS proxy")
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if useTLS {
		srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	errc := make(chan error, 1)
	go func() {
		if useTLS {
			errc <- srv.ListenAndServeTLS(opts.CertFile, opts.KeyFile)
		} else {
			errc <- srv.ListenAndServe()
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errc:
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return err
		}
		if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

// The remainder of server.go (loopback, Handler, secure, staticHeaders, health, session, logout,
// isJSON, auth, sign, valid, incidents, incident, fixtures, compile, auditLog, writeJSON, writeError,
// chainOK, action, safeName) is identical to the previous version on this branch and is preserved.
