package cli

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
)

// A fresh login must refresh the active account's stored credentials
// (shell and serve logins share this path with the CLI login), and drop the
// quota cache measured under the old credentials.
func TestWriteThroughLoginToAccount(t *testing.T) {
	isolateConfigHome(t)
	stale := 0
	if err := config.SaveAccounts(config.AccountStore{
		Active: "one",
		Accounts: []config.Account{{
			Name: "one", Cookies: map[string]string{"session": "stale"},
			Domain: zlib.DefaultEAPIDomain, Mode: string(zlib.ClientModeEAPI),
			Remaining: &stale, CheckedAt: "2026-01-01T00:00:00Z",
		}},
	}); err != nil {
		t.Fatal(err)
	}
	name, updated, werr := writeThroughLoginToAccount(config.Session{
		Cookies: map[string]string{"session": "fresh"},
		Domain:  zlib.DefaultEAPIDomain, Mode: string(zlib.ClientModeEAPI),
	})
	if werr != nil || !updated || name != "one" {
		t.Fatalf("writeThroughLoginToAccount() = %q, %v, %v; want one, true, nil", name, updated, werr)
	}
	store, _, err := config.LoadAccountsOptional()
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Accounts[0].Cookies["session"]; got != "fresh" {
		t.Fatalf("active account kept stale cookies: %q", got)
	}
	if store.Accounts[0].Remaining != nil {
		t.Fatal("quota cache survived the credential refresh")
	}
}

func TestWriteThroughLoginToAccountWithoutStore(t *testing.T) {
	isolateConfigHome(t)
	if name, updated, werr := writeThroughLoginToAccount(config.Session{Cookies: map[string]string{"session": "fresh"}}); updated || name != "" || werr != nil {
		t.Fatalf("writeThroughLoginToAccount() without a store = %q, %v, %v; want no-op", name, updated, werr)
	}
	if _, exists, _ := config.LoadAccountsOptional(); exists {
		t.Fatal("write-through created an accounts store")
	}
}

// A failed persist must surface as an error, not masquerade as a no-op.
// The save is stubbed rather than a directory made read-only: os.Chmod on a
// directory is a no-op on Windows, so that injection never fails there.
func TestWriteThroughLoginToAccountReportsSaveFailure(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveAccounts(config.AccountStore{
		Active:   "one",
		Accounts: []config.Account{{Name: "one", Cookies: map[string]string{"session": "stale"}}},
	}); err != nil {
		t.Fatal(err)
	}
	previous := saveAccounts
	saved := false
	saveAccounts = func(config.AccountStore) error {
		saved = true
		return errors.New("disk full")
	}
	t.Cleanup(func() { saveAccounts = previous })

	name, updated, werr := writeThroughLoginToAccount(config.Session{
		Cookies: map[string]string{"session": "fresh"},
	})
	if !saved {
		t.Fatal("write-through never attempted to persist the refreshed account")
	}
	if updated || werr == nil || name != "one" {
		t.Fatalf("write-through with a failing save = %q, %v, %v; want one, false, error", name, updated, werr)
	}
}

func TestResolveLoginDomain(t *testing.T) {
	tests := []struct {
		name       string
		flagDomain string
		domainEnv  string
		want       string
		wantErr    string
	}{
		{name: "explicit domain", flagDomain: "https://z-lib.gl/", domainEnv: "https://z-lib.sk", want: "https://z-lib.gl"},
		{name: "environment domain", domainEnv: "https://z-lib.gd", want: "https://z-lib.gd"},
		{name: "missing domain", wantErr: zlib.EnvDomain},
		{name: "invalid domain", domainEnv: "https://untrusted.example", wantErr: "EAPI requires"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(zlib.EnvDomain, tt.domainEnv)
			got, err := resolveLoginDomain(tt.flagDomain)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("resolveLoginDomain() error = %v, want mention of %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveLoginDomain() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("resolveLoginDomain() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRememberLoginEmailPreservesOtherPreferences(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveConfig(config.Config{Theme: "dracula"}); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	if err := rememberLoginEmail("reader@example.com"); err != nil {
		t.Fatalf("rememberLoginEmail() error = %v", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.LastLoginEmail != "reader@example.com" {
		t.Errorf("LastLoginEmail = %q, want %q", cfg.LastLoginEmail, "reader@example.com")
	}
	if cfg.Theme != "dracula" {
		t.Errorf("Theme = %q, want %q", cfg.Theme, "dracula")
	}
	if got := rememberedLoginEmail(); got != "reader@example.com" {
		t.Errorf("rememberedLoginEmail() = %q, want %q", got, "reader@example.com")
	}

	data, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.Contains(strings.ToLower(string(data)), "password") {
		t.Fatalf("config must not persist a password: %s", data)
	}
}

func TestRememberLoginEmailIgnoresBlankEmail(t *testing.T) {
	isolateConfigHome(t)
	if err := config.SaveConfig(config.Config{LastLoginEmail: "reader@example.com"}); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	if err := rememberLoginEmail("  "); err != nil {
		t.Fatalf("rememberLoginEmail() error = %v", err)
	}
	if got := rememberedLoginEmail(); got != "reader@example.com" {
		t.Errorf("rememberedLoginEmail() = %q, want existing email", got)
	}
}

func TestResolveEAPIDomainKeepsDirectOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != eapiProbePath {
			t.Errorf("probed %q, want %q", r.URL.Path, eapiProbePath)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":1,"domains":[]}`))
	}))
	defer server.Close()

	got, err := resolveEAPIDomain(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("resolveEAPIDomain() error = %v", err)
	}
	if got != server.URL {
		t.Errorf("resolveEAPIDomain() = %q, want %q", got, server.URL)
	}
}

func TestResolveEAPIDomainRejectsRedirectOffAllowlist(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":1,"domains":[]}`))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusFound)
	}))
	defer redirector.Close()

	_, err := resolveEAPIDomain(context.Background(), redirector.URL)
	if err == nil {
		t.Fatal("resolveEAPIDomain() accepted a redirect to a host outside the allowlist")
	}
	if !strings.Contains(err.Error(), "not an allowed Z-Library domain") {
		t.Errorf("resolveEAPIDomain() error = %v, want an allowlist rejection", err)
	}
}

func TestResolveEAPIDomainRejectsUnhealthyOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer server.Close()

	_, err := resolveEAPIDomain(context.Background(), server.URL)
	if err == nil {
		t.Fatal("resolveEAPIDomain() accepted an origin that does not serve the EAPI")
	}
	if !strings.Contains(err.Error(), "not usable for EAPI") {
		t.Errorf("resolveEAPIDomain() error = %v, want an EAPI usability rejection", err)
	}
}
