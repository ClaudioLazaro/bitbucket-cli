// Package cmdutil wires configuration, credentials, and the API client for
// command implementations.
package cmdutil

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/auth"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/browser"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/git"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
)

// Factory builds the runtime application for a command.
type Factory struct {
	IO  *iostreams.IOStreams
	Now func() time.Time
	// HostOverride is set by the root --hostname flag and takes precedence
	// over BK_HOST and the active host from the config file.
	HostOverride string
	// Browser opens a URL in a browser. Tests may override it.
	Browser func(string) error
	// Context is the command context used for background work such as OAuth
	// token refresh.
	Context context.Context
}

// NewFactory returns a factory bound to the given streams.
func NewFactory(io *iostreams.IOStreams) *Factory {
	return &Factory{IO: io, Now: time.Now}
}

// App is the resolved runtime context for one command invocation.
type App struct {
	IO               *iostreams.IOStreams
	Config           *config.Config
	ConfigDir        string
	Settings         config.Settings
	Client           *bitbucket.Client
	Credentials      auth.Credential
	CredentialSource string
	Store            *auth.Store
	Now              func() time.Time
	Browser          func(string) error
}

// App loads configuration and credentials and builds the API client.
func (f *Factory) App() (*App, error) {
	return f.setup(true)
}

// AppNoAuth loads configuration and resolves the host without requiring a
// stored credential. Commands that only build URLs or inspect local state use
// it so they still work without login and offline.
func (f *Factory) AppNoAuth() (*App, error) {
	return f.setup(false)
}

func (f *Factory) setup(requireAuth bool) (*App, error) {
	cfg, dir, err := config.Load()
	if err != nil {
		return nil, err
	}
	settings, err := config.ResolveWithOverride(cfg, dir, f.HostOverride)
	if err != nil {
		return nil, err
	}

	store := auth.NewStore(dir)
	cred := auth.Credential{Token: settings.Token, Username: settings.Username, Method: settings.AuthMethod}
	source := settings.TokenSource
	if cred.Token == "" {
		stored, storedSource, err := store.Get(settings.Hostname)
		if err != nil {
			return nil, err
		}
		if stored.Token != "" {
			cred = stored
			source = storedSource
			if cred.Username != "" {
				settings.Username = cred.Username
			}
			if cred.Method != "" {
				settings.AuthMethod = cred.Method
			}
		}
	}
	now := f.Now
	if now == nil {
		now = time.Now
	}
	if cred.Token != "" && source != "env" && auth.NeedsRefresh(cred, now()) {
		ctx := f.Context
		if ctx == nil {
			ctx = context.Background()
		}
		refreshed, refreshErr := auth.RefreshCredential(ctx, &http.Client{Timeout: 30 * time.Second}, cred)
		if refreshErr != nil {
			if auth.Expired(cred, now()) {
				return nil, fmt.Errorf("OAuth token expired and could not be refreshed: %w; run `bk auth login --web` again", refreshErr)
			}
			if f.IO != nil && f.IO.ErrOut != nil {
				fmt.Fprintf(f.IO.ErrOut, "Warning: could not refresh OAuth token: %v\n", refreshErr)
			}
		} else {
			cred = refreshed
			if _, setErr := store.Set(settings.Hostname, cred); setErr != nil && f.IO != nil && f.IO.ErrOut != nil {
				fmt.Fprintf(f.IO.ErrOut, "Warning: could not persist refreshed OAuth token: %v\n", setErr)
			}
		}
	}
	if cred.Token == "" && requireAuth {
		return nil, fmt.Errorf("not logged in to %s: run `bk auth login --hostname %s`", settings.Hostname, settings.Hostname)
	}
	if cred.Method == "" {
		cred.Method = settings.AuthMethod
	}
	settings.AuthMethod = cred.Method
	if cred.Method == config.AuthBasic && settings.Username == "" && cred.Token != "" {
		if requireAuth {
			return nil, fmt.Errorf("basic authentication requires a username: run `bk auth login` again or set BK_USERNAME")
		}
		// Without a username the client cannot be built; commands using
		// AppNoAuth only need the resolved host settings.
		cred.Token = ""
	}

	settings.Token = cred.Token
	settings.TokenSource = source
	var client *bitbucket.Client
	if cred.Token != "" {
		client, err = bitbucket.NewClient(settings)
		if err != nil {
			return nil, err
		}
	}
	return &App{
		IO:               f.IO,
		Config:           cfg,
		ConfigDir:        dir,
		Settings:         settings,
		Client:           client,
		Credentials:      cred,
		CredentialSource: source,
		Store:            store,
		Now:              now,
		Browser:          f.Browser,
	}, nil
}

// LaunchBrowser opens rawURL with the configured browser hook or the system
// browser when one is available.
func (f *Factory) LaunchBrowser(rawURL string) error {
	if f.Browser != nil {
		return f.Browser(rawURL)
	}
	if !browser.Available() {
		return fmt.Errorf("no browser available")
	}
	return browser.Open(rawURL)
}

// IsCloud reports whether the active host is Bitbucket Cloud.
func (a *App) IsCloud() bool { return a.Settings.IsCloud() }

// RequireCloud returns a descriptive error for Cloud-only operations on Data
// Center hosts.
func (a *App) RequireCloud(operation string) error {
	if a.IsCloud() {
		return nil
	}
	return &bitbucket.UnsupportedError{Operation: operation, Kind: "Data Center"}
}

// ResolveRepo resolves the target repository from an explicit override, the
// BK_REPO environment variable, or the git remotes.
func (a *App) ResolveRepo(ctx context.Context, override string) (bitbucket.RepoRef, error) {
	override = strings.TrimSpace(override)
	if override == "" {
		override = a.Settings.Repo
	}
	if override != "" {
		owner, slug, host, err := bitbucket.RepositoryFromInput(override, a.Settings.Hostname)
		if err != nil {
			return bitbucket.RepoRef{}, err
		}
		return bitbucket.RepoRef{Host: host, Owner: owner, Slug: slug}, nil
	}
	return git.RepoFromRemotes(ctx, a.Settings.Hostname)
}

// ResolveWorkspace resolves a Cloud workspace or Data Center project from an
// explicit value, defaults, or the current repository owner.
func (a *App) ResolveWorkspace(ctx context.Context, explicit string) (string, error) {
	if value := strings.TrimSpace(explicit); value != "" {
		return value, nil
	}
	if a.Settings.Workspace != "" {
		return a.Settings.Workspace, nil
	}
	if !a.IsCloud() && a.Settings.Project != "" {
		return a.Settings.Project, nil
	}
	if ref, err := a.ResolveRepo(ctx, ""); err == nil && ref.Owner != "" {
		return ref.Owner, nil
	}
	if a.IsCloud() {
		return "", fmt.Errorf("workspace is required: pass WORKSPACE or use --workspace")
	}
	return "", fmt.Errorf("project is required: pass PROJECT or use --workspace")
}

// RepoHTMLURL returns the browser URL for a repository.
func (a *App) RepoHTMLURL(ref bitbucket.RepoRef) string {
	if a.IsCloud() {
		return fmt.Sprintf("https://bitbucket.org/%s/%s", escapeSegment(ref.Owner), escapeSegment(ref.Slug))
	}
	base := strings.TrimSuffix(strings.TrimRight(a.Settings.APIURL, "/"), "/rest/api/1.0")
	return fmt.Sprintf("%s/projects/%s/repos/%s", base, escapeSegment(ref.Owner), escapeSegment(ref.Slug))
}

// PullRequestHTMLURL returns the browser URL for a pull request.
func (a *App) PullRequestHTMLURL(ref bitbucket.RepoRef, id int) string {
	if a.IsCloud() {
		return fmt.Sprintf("%s/pull-requests/%d", a.RepoHTMLURL(ref), id)
	}
	return fmt.Sprintf("%s/pull-requests/%d/overview", a.RepoHTMLURL(ref), id)
}

// SourceHTMLURL returns the browser URL for a file or directory on a branch.
func (a *App) SourceHTMLURL(ref bitbucket.RepoRef, branch, path string) string {
	view := "src"
	if !a.IsCloud() {
		view = "browse"
	}
	base := fmt.Sprintf("%s/%s/%s", a.RepoHTMLURL(ref), view, escapePath(branch))
	if path != "" {
		base += "/" + escapePath(path)
	}
	return base
}

// PipelineHTMLURL returns the browser URL for a pipeline build number.
func (a *App) PipelineHTMLURL(ref bitbucket.RepoRef, buildNumber int) string {
	if a.IsCloud() {
		return fmt.Sprintf("%s/addon/pipelines/home#!/results/%d", a.RepoHTMLURL(ref), buildNumber)
	}
	return a.RepoHTMLURL(ref)
}

func escapeSegment(value string) string {
	return url.PathEscape(value)
}

func escapePath(path string) string {
	trimmed := strings.TrimPrefix(path, "/")
	parts := strings.Split(trimmed, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

// OpenBrowser opens rawURL, printing it when no browser is available.
func (a *App) OpenBrowser(rawURL string) error {
	if a.Browser != nil {
		if err := a.Browser(rawURL); err != nil {
			fmt.Fprintln(a.IO.Out, rawURL)
			return fmt.Errorf("could not open browser: %w", err)
		}
		return nil
	}
	if !a.IO.IsStdoutTTY() || !browser.Available() {
		fmt.Fprintln(a.IO.Out, rawURL)
		return nil
	}
	if err := browser.Open(rawURL); err != nil {
		fmt.Fprintln(a.IO.Out, rawURL)
		return fmt.Errorf("could not open browser: %w", err)
	}
	return nil
}
