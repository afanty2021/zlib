package cli

import (
	"charm.land/lipgloss/v2"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/heartleo/zlib/internal/config"
	"github.com/heartleo/zlib/internal/zlib"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in with a password or cookie file",
	Long:  `Log in with email and password, or import a Netscape cookie file. The session is saved locally.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		password, _ := cmd.Flags().GetString("password")
		cookieFile, _ := cmd.Flags().GetString("cookies")
		domain, _ := cmd.Flags().GetString("domain")
		domain, cancelled, err := resolveLoginDomainInteractive(cmd, domain)
		if cancelled {
			return nil // backed out of the domain picker
		}
		if err != nil {
			return err
		}
		session, imported, err := runLoginFlow(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), loginFlowOptions{
			Email:      email,
			Password:   password,
			CookieFile: cookieFile,
			Domain:     domain,
		})
		if errors.Is(err, errLoginCancelled) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := config.SaveSession(session); err != nil {
			return fmt.Errorf("failed to save session: %w", err)
		}
		if name, updated, werr := writeThroughLoginToAccount(session); werr != nil {
			// The session is saved; only the account refresh failed.
			lipgloss.Fprintf(cmd.ErrOrStderr(), "Logged in, but could not refresh the stored credentials of active account %s: %v\n", name, werr)
		} else if updated {
			fmt.Fprintf(cmd.OutOrStdout(), "%s Updated the stored credentials of active account %s.\n", colorCyan(symbolInfo), name)
		}

		if imported > 0 {
			lipgloss.Fprintf(os.Stdout, "%s Imported %d cookies.\n", colorGreen(symbolSuccess), imported)
		} else {
			lipgloss.Fprintf(os.Stdout, "%s Logged in successfully.\n", colorGreen(symbolSuccess))
		}
		reportPersistedDomain(cmd.OutOrStdout(), cmd.ErrOrStderr(), session.Domain)
		return nil
	},
}

// errLoginCancelled reports the user closing the login form without
// submitting; callers treat it as a silent no-op.
var errLoginCancelled = errors.New("login cancelled")

// loginFlowOptions carries the credential inputs shared by `zlib login` and
// `zlib accounts add`.
type loginFlowOptions struct {
	Email      string
	Password   string
	CookieFile string
	Domain     string
}

// runLoginFlow resolves the login domain, follows EAPI redirectors, and runs
// either the cookie import or the credential login. It returns the session
// the login produced plus the number of imported cookies (0 for a credential
// login); persisting that session is the caller's job — plain `zlib login`
// writes session.json, `zlib accounts add` files it under a named account.
func runLoginFlow(ctx context.Context, stdout, stderr io.Writer, opts loginFlowOptions) (config.Session, int, error) {
	domain, err := resolveLoginDomain(opts.Domain)
	if err != nil {
		return config.Session{}, 0, err
	}
	mode := string(zlib.ClientModeEAPI)
	if opts.CookieFile != "" {
		if opts.Email != "" || opts.Password != "" {
			return config.Session{}, 0, fmt.Errorf("--cookies cannot be combined with --email or --password")
		}
		resolved, err := resolveEAPIDomain(ctx, domain)
		if err != nil {
			return config.Session{}, 0, err
		}
		if resolved != domain {
			lipgloss.Fprintf(stdout, "%s %s redirects to %s; logging in there.\n", colorCyan(symbolInfo), domain, resolved)
			domain = resolved
		}
		cookies, cookieDomain, err := parseCookieSession(opts.CookieFile, domain, time.Now())
		if err != nil {
			return config.Session{}, 0, fmt.Errorf("failed to import cookies: %w", err)
		}
		// Persisting is deliberately the caller's job: `zlib login` saves the
		// returned session, and `accounts add` files it into the store first,
		// so a crash between the two writes can never leave session.json
		// naming an account the store does not know.
		return config.Session{Cookies: cookies, Domain: cookieDomain, Mode: mode}, len(cookies), nil
	}
	// Decide whether to prompt from the flags, before the remembered email
	// is filled in. Letting the prefill satisfy the check would make
	// `zlib login --password X` log into whatever account was remembered,
	// without ever showing the user which one.
	email, password := opts.Email, opts.Password
	promptNeeded := email == "" || password == ""
	if email == "" {
		email = rememberedLoginEmail()
	}

	if promptNeeded {
		fields, accepted, err := runInlineForm(newInlineForm("Log in", "Log in", []formField{
			{label: "Email", value: email, hint: "Your Z-Library email address", validate: requiredField("email")},
			{label: "Password", value: password, secret: true, hint: "Password is not saved", validate: requiredField("password")},
		}))
		if err != nil {
			return config.Session{}, 0, err
		}
		if !accepted {
			return config.Session{}, 0, errLoginCancelled
		}
		email, password = fields[0].value, fields[1].value
	}

	resolved, err := resolveEAPIDomain(ctx, domain)
	if err != nil {
		return config.Session{}, 0, err
	}
	if resolved != domain {
		lipgloss.Fprintf(stdout, "%s %s redirects to %s; logging in there.\n", colorCyan(symbolInfo), domain, resolved)
		domain = resolved
	}
	c := zlib.NewClient()
	c.SetDomain(domain)
	if err := c.LoginEAPI(email, password); err != nil {
		return config.Session{}, 0, fmt.Errorf("login failed: %w", err)
	}

	if err := rememberLoginEmail(email); err != nil {
		lipgloss.Fprintf(stderr, "Could not remember login email: %v\n", err)
	}

	return config.Session{
		Cookies: c.Cookies(),
		Domain:  c.Domain(),
		Mode:    mode,
	}, 0, nil
}

// saveAccounts persists the account store. A variable so a test can say the
// persist fails: a read-only config directory does not fail a save on
// Windows, where os.Chmod on a directory is a no-op.
var saveAccounts = config.SaveAccounts

// writeThroughLoginToAccount files a freshly saved session into the active
// account entry in accounts.json. Without this, a re-login after session
// expiry would fix session.json while rotation keeps replaying the stale
// cookies stored for the account — and the next account switch would
// overwrite the new session with the old credentials. The returned error is
// only a failure to persist the refreshed entry: the session itself is
// already saved, so callers warn rather than fail the login.
func writeThroughLoginToAccount(session config.Session) (string, bool, error) {
	store, exists, err := config.LoadAccountsOptional()
	if err != nil || !exists || store.Active == "" {
		return "", false, nil
	}
	account := store.Find(store.Active)
	if account == nil {
		return "", false, nil
	}
	// A quota cache measured under the old credentials may not hold for the
	// new login; drop it so rotation re-measures.
	*account = config.AccountFromSession(store.Active, session)
	if err := saveAccounts(store); err != nil {
		return store.Active, false, err
	}
	return store.Active, true, nil
}

// reportPersistedDomain records the domain a login just used as ZLIB_DOMAIN in
// the config-dir .env and says so. A failure here is reported but not fatal:
// the login itself succeeded and the session already carries the domain.
func reportPersistedDomain(stdout, stderr io.Writer, domain string) {
	path, changed, err := persistDotEnvDomain(domain)
	if err != nil {
		lipgloss.Fprintf(stderr, "Could not record %s: %v\n", zlib.EnvDomain, err)
		return
	}
	if changed {
		lipgloss.Fprintf(stdout, "%s Wrote %s=%s to %s\n", colorCyan(symbolInfo), zlib.EnvDomain, domain, path)
	}
}

// eapiProbePath is the unauthenticated endpoint resolveEAPIDomain uses to
// decide whether an origin speaks the EAPI at all.
const eapiProbePath = "/eapi/info/domains"

// resolveEAPIDomain checks that domain answers the EAPI and follows a pure
// redirector to the origin that actually serves it.
//
// Adopting the final origin is not cosmetic. net/http turns a 302 POST into a
// GET and drops the body, so posting the login form at a redirector (zliba.ru
// 302s to zlib.bz) arrives at the target as a bare GET and comes back 404 --
// the failure reported in issue #18. Resolving up front is also what keeps the
// saved session domain on a host the allowlist accepts later.
func resolveEAPIDomain(ctx context.Context, domain string) (string, error) {
	check := zlib.ProbeDomainWithOptions(ctx, domain, zlib.DomainProbeOptions{Path: eapiProbePath})
	if check.Status != zlib.DomainStatusHealthy {
		return "", fmt.Errorf("%s is not usable for EAPI (%s): set %s to a domain reported healthy by `zlib doctor`, or pass --domain", domain, check.Status, zlib.EnvDomain)
	}

	requested, err := url.Parse(domain)
	if err != nil {
		return domain, nil
	}
	finalURL, err := url.Parse(check.FinalURL)
	if err != nil || finalURL.Host == "" || strings.EqualFold(finalURL.Host, requested.Host) {
		return domain, nil
	}
	// The probe left the requested host, so the adopted origin has to clear the
	// allowlist on its own. resolveLoginDomain only vetted what the user typed.
	resolved, err := zlib.ParseAllowedDomain(finalURL.Scheme + "://" + finalURL.Host)
	if err != nil {
		return "", fmt.Errorf("%s redirects to %s, which is not an allowed Z-Library domain: %w", domain, finalURL.Host, err)
	}
	return resolved, nil
}

func resolveLoginDomain(flagDomain string) (string, error) {
	if domain := strings.TrimSpace(flagDomain); domain != "" {
		allowed, err := zlib.ParseAllowedDomain(domain)
		if err != nil {
			return "", fmt.Errorf("EAPI requires an allowed Z-Library domain: %w", err)
		}
		return allowed, err
	}

	if domain := strings.TrimSpace(os.Getenv(zlib.EnvDomain)); domain != "" {
		allowed, err := zlib.ParseAllowedDomain(domain)
		if err != nil {
			return "", fmt.Errorf("EAPI requires an allowed Z-Library domain in %s: %w", zlib.EnvDomain, err)
		}
		return allowed, err
	}

	example := zlib.DefaultEAPIDomain
	return "", fmt.Errorf("%w: pass --domain %s or set %s=%s (for example in ~/.config/zlib/.env)", errLoginDomainMissing, example, zlib.EnvDomain, example)
}

// resolveLoginDomainInteractive resolves the login domain, offering the
// domain picker on an interactive terminal when neither --domain nor
// ZLIB_DOMAIN names one, so a first run picks a domain instead of failing
// on the missing setting. cancelled reports the user backing out of the
// picker, which callers treat as a quiet abort, as from the login form.
func resolveLoginDomainInteractive(cmd *cobra.Command, flagDomain string) (domain string, cancelled bool, err error) {
	domain, err = resolveLoginDomain(flagDomain)
	if !errors.Is(err, errLoginDomainMissing) || !isInteractive() {
		return domain, false, err
	}
	store, serr := newSettingsStore()
	if serr != nil {
		return "", false, serr
	}
	picker, serr := newSettingsModel(cmd.Context(), store, "domain")
	if serr != nil {
		return "", false, serr
	}
	picker.loginGuide = true
	if serr := runSettingsTUI(picker, ""); serr != nil {
		return "", false, serr
	}
	if loginDomainMissing() {
		return "", true, nil
	}
	domain, err = resolveLoginDomain("")
	return domain, false, err
}

// errLoginDomainMissing means neither --domain nor ZLIB_DOMAIN names a domain.
// The terminal pages catch it and open the domain picker instead of showing it.
var errLoginDomainMissing = errors.New("domain is not configured")

// loginDomainMissing reports whether a login would stop for want of a domain.
func loginDomainMissing() bool {
	_, err := resolveLoginDomain("")
	return errors.Is(err, errLoginDomainMissing)
}

// rememberedLoginEmail returns the most recently successful login email. It
// is a convenience for the TUI only; passwords are never persisted.
func rememberedLoginEmail() string {
	cfg, err := config.LoadConfig()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cfg.LastLoginEmail)
}

func rememberLoginEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil
	}

	cfg, err := config.LoadConfig()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	cfg.LastLoginEmail = email
	return config.SaveConfig(cfg)
}

func init() {
	loginCmd.Flags().String("email", "", "Account email")
	loginCmd.Flags().String("password", "", "Account password")
	loginCmd.Flags().String("cookies", "", "Import a Netscape cookie file")
	loginCmd.Flags().String("domain", "", "Login domain (falls back to $ZLIB_DOMAIN)")
	loginCmd.Flags().Bool("eapi", false, "Use EAPI (now the only mode)")
	loginCmd.Flags().MarkHidden("eapi")
}
