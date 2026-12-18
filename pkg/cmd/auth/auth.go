// Package auth implements bk auth commands.
package auth

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	authstore "github.com/ClaudioLazaro/bitbucket-cli/internal/auth"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/bitbucket"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/tableprinter"
)

// NewCmdAuth returns the auth command group.
func NewCmdAuth(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Authenticate with a Bitbucket host",
		Long:  "Log in, log out, switch hosts, and inspect the credentials bk uses for each Bitbucket host.",
	}
	cmd.AddCommand(
		newCmdLogin(f),
		newCmdLogout(f),
		newCmdStatus(f),
		newCmdToken(f),
		newCmdRefresh(f),
		newCmdSwitch(f),
		newCmdSetupGit(f),
		newCmdGitCredential(f),
	)
	return cmd
}

type loginOptions struct {
	Username        string
	WithToken       bool
	AccessToken     bool
	AuthMethod      string
	NoVerify        bool
	Workspace       string
	Project         string
	InsecureStorage bool
	Web             bool
	Scopes          string
	ClientID        string
	ClientSecret    string
	CallbackPort    int
}

func newCmdLogin(f *cmdutil.Factory) *cobra.Command {
	opts := &loginOptions{}
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to Bitbucket",
		Long: `Store a credential for a Bitbucket host.

Bitbucket Cloud removed app passwords in July 2026. Use an Atlassian API token
created with Bitbucket scopes: the username is your Atlassian account email and
the password is the token. Repository, project, and workspace access tokens use
Bearer authentication and need no username.

Data Center personal access tokens use Bearer authentication by default.

With --web, bk runs the Bitbucket Cloud OAuth 2.0 authorization code flow with
a loopback callback, stores the refresh token, and refreshes expired access
tokens automatically. Register an OAuth consumer and provide its key and
secret with --client-id/--client-secret or BK_CLIENT_ID/BK_CLIENT_SECRET.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLogin(cmd.Context(), f, opts)
		},
	}
	cmd.Flags().StringVarP(&opts.Username, "username", "u", "", "Atlassian account email for API tokens")
	cmd.Flags().BoolVar(&opts.WithToken, "with-token", false, "Read the token from standard input")
	cmd.Flags().BoolVar(&opts.AccessToken, "access-token", false, "Treat the token as a Bearer access token")
	cmd.Flags().StringVar(&opts.AuthMethod, "auth-method", "", "Authentication method: basic or bearer")
	cmd.Flags().BoolVar(&opts.NoVerify, "no-verify", false, "Do not validate the credential against the host")
	cmd.Flags().StringVarP(&opts.Workspace, "workspace", "w", "", "Default Cloud workspace")
	cmd.Flags().StringVarP(&opts.Project, "project", "p", "", "Default Data Center project key")
	cmd.Flags().BoolVar(&opts.InsecureStorage, "insecure-storage", false, "Store the token in the plain-text credentials file instead of the keyring")
	cmd.Flags().BoolVar(&opts.Web, "web", false, "Log in with browser-based OAuth 2.0 (Bitbucket Cloud)")
	cmd.Flags().StringVar(&opts.Scopes, "scopes", "", "Comma or space separated OAuth scopes (default: common read/write scopes)")
	cmd.Flags().StringVar(&opts.ClientID, "client-id", "", "OAuth consumer key (or BK_CLIENT_ID)")
	cmd.Flags().StringVar(&opts.ClientSecret, "client-secret", "", "OAuth consumer secret (or BK_CLIENT_SECRET)")
	cmd.Flags().IntVar(&opts.CallbackPort, "callback-port", 0, "Loopback port for the OAuth callback (0 picks a free port)")
	return cmd
}

func runLogin(ctx context.Context, f *cmdutil.Factory, opts *loginOptions) error {
	hostInput := f.HostOverride
	if hostInput == "" {
		hostInput = os.Getenv("BK_HOST")
	}
	if hostInput == "" {
		hostInput = config.DefaultHost
	}
	hostname, kind, apiURL, err := config.NormalizeHost(hostInput)
	if err != nil {
		return err
	}

	cfg, dir, err := config.Load()
	if err != nil {
		return err
	}
	hostCfg := cfg.HostFor(hostname)
	if hostCfg.Kind == "" {
		hostCfg.Kind = kind
	}
	if hostCfg.APIURL != "" {
		apiURL = hostCfg.APIURL
	} else {
		hostCfg.APIURL = apiURL
	}
	if override := os.Getenv("BK_API_URL"); override != "" {
		apiURL = strings.TrimRight(override, "/")
	}
	kind = hostCfg.Kind
	warnInsecureHTTP(f, hostInput, apiURL)
	if opts.Web && opts.WithToken {
		return fmt.Errorf("--web and --with-token cannot be used together")
	}
	if opts.Web && kind != config.KindCloud {
		return fmt.Errorf("--web OAuth login is only supported for Bitbucket Cloud hosts")
	}

	store := authstore.NewStore(dir)
	store.ForceFile = opts.InsecureStorage

	method := strings.ToLower(strings.TrimSpace(opts.AuthMethod))
	if method == "" {
		switch {
		case opts.Web, opts.AccessToken:
			method = config.AuthBearer
		case kind == config.KindDataCenter && opts.Username != "":
			method = config.AuthBasic
		case kind == config.KindDataCenter:
			method = config.AuthBearer
		default:
			method = config.AuthBasic
		}
	}
	if method != config.AuthBasic && method != config.AuthBearer {
		return fmt.Errorf("invalid --auth-method %q: use basic or bearer", method)
	}

	username := opts.Username
	if username == "" {
		username = os.Getenv("BK_USERNAME")
	}
	if username == "" {
		username = hostCfg.User
	}
	if method == config.AuthBasic && username == "" {
		if !f.IO.IsStdinTTY() {
			return fmt.Errorf("basic authentication requires --username (your Atlassian account email)")
		}
		username, err = f.IO.ReadLine("Atlassian account email: ")
		if err != nil {
			return err
		}
		username = strings.TrimSpace(username)
		if username == "" {
			return fmt.Errorf("username is required for basic authentication")
		}
	}
	if method == config.AuthBearer {
		username = ""
	}

	var cred authstore.Credential
	if opts.Web {
		if method != config.AuthBearer {
			return fmt.Errorf("--web requires bearer authentication")
		}
		username = ""
		existing, _, _ := store.Get(hostname)
		clientID, clientSecret := authstore.OAuthConsumer(existing, opts.ClientID, opts.ClientSecret)
		if clientID == "" {
			return fmt.Errorf("OAuth consumer key is required: pass --client-id or set BK_CLIENT_ID")
		}
		if f.Browser == nil && !f.IO.IsStdinTTY() {
			return fmt.Errorf("no browser available for --web login: run in a terminal or use --with-token")
		}
		scopesText := opts.Scopes
		if strings.TrimSpace(scopesText) == "" {
			scopesText = authstore.DefaultOAuthScopes
		}
		scopes := strings.Fields(strings.ReplaceAll(scopesText, ",", " "))
		authorizeURL, tokenURL := authstore.OAuthEnv()
		token, err := authstore.Authorize(ctx, authstore.OAuthConfig{
			AuthorizeURL: authorizeURL,
			TokenURL:     tokenURL,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			Scopes:       scopes,
			CallbackAddr: fmt.Sprintf("127.0.0.1:%d", opts.CallbackPort),
		}, f.LaunchBrowser, f.IO.ErrOut)
		if err != nil {
			return err
		}
		cred = token.Credential(clientID, clientSecret, time.Now())
		cred.Username = ""
		method = cred.Method
	} else {
		var token string
		if opts.WithToken {
			data, err := io.ReadAll(io.LimitReader(f.IO.In, 1<<20))
			if err != nil {
				return err
			}
			token = strings.TrimSpace(string(data))
		} else {
			if !f.IO.IsStdinTTY() {
				return fmt.Errorf("no terminal available: pass --with-token and pipe the token on standard input")
			}
			token, err = f.IO.ReadPassword("Paste your token: ")
			if err != nil {
				return err
			}
			token = strings.TrimSpace(token)
		}
		if token == "" {
			return fmt.Errorf("empty token")
		}
		cred = authstore.Credential{Token: token, Username: username, Method: method}
	}

	settings := config.Settings{
		Hostname:   hostname,
		Kind:       kind,
		APIURL:     apiURL,
		Username:   cred.Username,
		Token:      cred.Token,
		AuthMethod: cred.Method,
	}
	client, err := bitbucket.NewClient(settings)
	if err != nil {
		return err
	}
	if opts.NoVerify {
		fmt.Fprintln(f.IO.ErrOut, "Warning: credential was not verified (--no-verify).")
	} else {
		result, err := verifyCredential(ctx, client)
		if err != nil {
			return fmt.Errorf("credential verification failed: %w", err)
		}
		if result != "" {
			fmt.Fprintf(f.IO.ErrOut, "Authenticated: %s\n", result)
		}
	}

	backend, err := store.Set(hostname, cred)
	if err != nil {
		return err
	}

	hostCfg.User = cred.Username
	hostCfg.AuthMethod = cred.Method
	hostCfg.Kind = kind
	if opts.Workspace != "" {
		hostCfg.Workspace = opts.Workspace
	}
	if opts.Project != "" {
		hostCfg.Project = opts.Project
	}
	cfg.ActiveHost = hostname
	if err := cfg.Save(dir); err != nil {
		return err
	}

	identity := cred.Username
	if identity == "" {
		if opts.Web {
			identity = "OAuth"
		} else {
			identity = "access token"
		}
	}
	fmt.Fprintf(f.IO.Out, "Logged in to %s as %s (credential stored in %s)\n", hostname, identity, backend)
	if backend == "file" {
		if opts.InsecureStorage {
			fmt.Fprintf(f.IO.ErrOut, "Warning: token stored in %s with mode 0600 (--insecure-storage).\n", store.FilePath())
		} else {
			fmt.Fprintf(f.IO.ErrOut, "Warning: no OS keyring available; token stored in %s with mode 0600.\n", store.FilePath())
		}
	}
	return nil
}

func warnInsecureHTTP(f *cmdutil.Factory, hostInput, apiURL string) {
	insecureHost := strings.HasPrefix(strings.ToLower(strings.TrimSpace(hostInput)), "http://")
	insecureAPI := strings.HasPrefix(strings.ToLower(apiURL), "http://")
	if !insecureHost && !insecureAPI {
		return
	}
	for _, raw := range []string{hostInput, apiURL} {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		if strings.EqualFold(u.Scheme, "http") && !isLoopbackHost(u.Hostname()) {
			fmt.Fprintln(f.IO.ErrOut, "Warning: using plain HTTP sends credentials unencrypted; prefer https.")
			return
		}
	}
}

func isLoopbackHost(host string) bool {
	host = strings.ToLower(host)
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost")
}

func verifyCredential(ctx context.Context, client *bitbucket.Client) (string, error) {
	if client.IsCloud() {
		user, err := client.GetCurrentUser(ctx)
		if err == nil {
			return "ok (" + user.Label() + ")", nil
		}
		if bitbucket.IsForbidden(err) && client.AuthMethod == config.AuthBearer {
			return "ok (identity not exposed by this token)", nil
		}
		return "", err
	}
	if _, err := client.ListRepositories(ctx, "", nil, 1); err != nil {
		return "", err
	}
	return "ok", nil
}

func newCmdLogout(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove the stored credential for a host",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			host := f.HostOverride
			if host == "" {
				host = activeHost(cfg)
			}
			if host == "" {
				return fmt.Errorf("no host selected: pass --hostname")
			}
			normalized, _, _, err := config.NormalizeHost(host)
			if err != nil {
				return err
			}
			store := authstore.NewStore(dir)
			if err := store.Delete(normalized); err != nil {
				return err
			}
			if hc := cfg.Hosts[normalized]; hc != nil {
				hc.User = ""
				hc.AuthMethod = ""
			}
			if err := cfg.Save(dir); err != nil {
				return err
			}
			fmt.Fprintf(f.IO.Out, "Logged out of %s\n", normalized)
			if os.Getenv("BK_TOKEN") != "" {
				fmt.Fprintln(f.IO.ErrOut, "Warning: BK_TOKEN is set and will keep authenticating requests.")
			}
			return nil
		},
	}
	return cmd
}

type statusEntry struct {
	Host        string `json:"host"`
	Kind        string `json:"kind"`
	User        string `json:"user,omitempty"`
	Auth        string `json:"auth,omitempty"`
	TokenSource string `json:"token_source,omitempty"`
	Active      bool   `json:"active"`
	Status      string `json:"status"`
}

func newCmdStatus(f *cmdutil.Factory) *cobra.Command {
	var skipVerify bool
	var out *cmdutil.OutputFlags
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show authentication status for configured hosts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			hosts, err := hostsToCheck(cfg, "", f.HostOverride)
			if err != nil {
				return err
			}
			if len(hosts) == 0 {
				fmt.Fprintln(f.IO.Out, "No Bitbucket hosts configured. Run `bk auth login`.")
				return nil
			}
			store := authstore.NewStore(dir)
			active := activeHostFor(cfg, f.HostOverride)
			entries := make([]statusEntry, 0, len(hosts))
			for _, host := range hosts {
				entries = append(entries, checkHost(ctx, store, cfg, host, active, !skipVerify))
			}
			if out.IsJSON() {
				return out.Print(f.IO.Out, entries)
			}
			t := tableprinter.New(f.IO).Header("HOST", "KIND", "USER", "AUTH", "TOKEN", "ACTIVE", "STATUS")
			for _, entry := range entries {
				mark := ""
				if entry.Active {
					mark = "*"
				}
				t.AddRow(entry.Host, entry.Kind, entry.User, entry.Auth, entry.TokenSource, mark, entry.Status)
			}
			return t.Render()
		},
	}
	out = cmdutil.AddOutputFlags(cmd, cmdutil.JSONFields(statusEntry{})...)
	cmd.Flags().BoolVar(&skipVerify, "skip-verify", false, "Do not validate credentials against the host")
	return cmd
}

func checkHost(ctx context.Context, store *authstore.Store, cfg *config.Config, hostname, active string, verify bool) statusEntry {
	entry := statusEntry{Host: hostname, Active: hostname == active}
	hostCfg := cfg.Hosts[hostname]
	_, kind, apiURL, err := config.NormalizeHost(hostname)
	if err != nil {
		entry.Status = err.Error()
		return entry
	}
	settings := config.Settings{Hostname: hostname, Kind: kind, APIURL: apiURL}
	if hostCfg != nil {
		if hostCfg.Kind != "" {
			settings.Kind = hostCfg.Kind
		}
		if hostCfg.APIURL != "" {
			settings.APIURL = hostCfg.APIURL
		}
		settings.Username = hostCfg.User
		settings.AuthMethod = hostCfg.AuthMethod
	}
	if hostname == active {
		if v := os.Getenv("BK_USERNAME"); v != "" {
			settings.Username = v
		}
		if v := os.Getenv("BK_AUTH_METHOD"); v != "" {
			settings.AuthMethod = v
		}
		if v := os.Getenv("BK_API_URL"); v != "" {
			settings.APIURL = v
		}
		if v := os.Getenv("BK_TOKEN"); v != "" {
			settings.Token = v
			settings.TokenSource = "env"
		}
	}
	entry.Kind = settings.Kind
	entry.Auth = settings.AuthMethod

	if settings.Token == "" {
		cred, source, err := store.Get(hostname)
		if err != nil {
			entry.Status = err.Error()
			return entry
		}
		if cred.Token != "" {
			if authstore.NeedsRefresh(cred, time.Now()) {
				refreshed, refreshErr := authstore.RefreshCredential(ctx, &http.Client{Timeout: 30 * time.Second}, cred)
				if refreshErr != nil {
					if authstore.Expired(cred, time.Now()) {
						entry.Status = "OAuth token expired and refresh failed: " + refreshErr.Error()
						entry.TokenSource = source
						entry.User = cred.Username
						entry.Auth = cred.Method
						return entry
					}
				} else {
					cred = refreshed
					if _, setErr := store.Set(hostname, cred); setErr == nil {
						source = source + " (refreshed)"
					}
				}
			}
			settings.Token = cred.Token
			settings.TokenSource = source
			settings.Username = cred.Username
			settings.AuthMethod = cred.Method
		}
	}
	entry.User = settings.Username
	entry.Auth = settings.AuthMethod
	entry.TokenSource = settings.TokenSource
	if settings.Token == "" {
		entry.Status = "not logged in"
		return entry
	}
	if !verify {
		entry.Status = "logged in"
		return entry
	}
	client, err := bitbucket.NewClient(settings)
	if err != nil {
		entry.Status = err.Error()
		return entry
	}
	result, err := verifyCredential(ctx, client)
	if err != nil {
		entry.Status = err.Error()
		return entry
	}
	entry.Status = result
	return entry
}

func newCmdToken(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Print the stored token for a host",
		Long:  "Print the token exactly as stored so scripts can reuse it. Treat the output as a secret.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			host := f.HostOverride
			if host == "" {
				host = activeHost(cfg)
			}
			if host == "" {
				return fmt.Errorf("no host selected: pass --hostname")
			}
			normalized, _, _, err := config.NormalizeHost(host)
			if err != nil {
				return err
			}
			// BK_TOKEN belongs to the configured active host; an explicit
			// different --hostname returns that host's stored token.
			if normalized == activeHost(cfg) {
				if token := os.Getenv("BK_TOKEN"); token != "" {
					fmt.Fprintln(f.IO.Out, token)
					return nil
				}
			}
			store := authstore.NewStore(dir)
			cred, _, err := store.Get(normalized)
			if err != nil {
				return err
			}
			if cred.Token == "" {
				return fmt.Errorf("no stored token for %s", normalized)
			}
			if authstore.NeedsRefresh(cred, time.Now()) {
				refreshed, refreshErr := authstore.RefreshCredential(cmd.Context(), &http.Client{Timeout: 30 * time.Second}, cred)
				if refreshErr != nil {
					if authstore.Expired(cred, time.Now()) {
						return fmt.Errorf("OAuth token expired and could not be refreshed: %w", refreshErr)
					}
					fmt.Fprintf(f.IO.ErrOut, "Warning: could not refresh OAuth token: %v\n", refreshErr)
				} else {
					cred = refreshed
					if _, setErr := store.Set(normalized, cred); setErr != nil {
						fmt.Fprintf(f.IO.ErrOut, "Warning: could not persist refreshed token: %v\n", setErr)
					}
				}
			}
			fmt.Fprintln(f.IO.Out, cred.Token)
			return nil
		},
	}
	return cmd
}

func newCmdRefresh(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "Refresh an OAuth access token",
		Long:  "Use the stored refresh token to obtain a new OAuth access token and persist it.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			host := f.HostOverride
			if host == "" {
				host = activeHost(cfg)
			}
			if host == "" {
				return fmt.Errorf("no host selected: pass --hostname")
			}
			normalized, _, _, err := config.NormalizeHost(host)
			if err != nil {
				return err
			}
			store := authstore.NewStore(dir)
			cred, _, err := store.Get(normalized)
			if err != nil {
				return err
			}
			if cred.RefreshToken == "" {
				return fmt.Errorf("no stored OAuth refresh token for %s; run `bk auth login --web`", normalized)
			}
			refreshed, err := authstore.RefreshCredential(cmd.Context(), &http.Client{Timeout: 30 * time.Second}, cred)
			if err != nil {
				return fmt.Errorf("refresh token: %w", err)
			}
			backend, err := store.Set(normalized, refreshed)
			if err != nil {
				return err
			}
			expiry := "no expiry advertised"
			if refreshed.ExpiresAt != nil {
				expiry = "expires " + refreshed.ExpiresAt.Format(time.RFC3339)
			}
			fmt.Fprintf(f.IO.Out, "Refreshed credential for %s (%s, stored in %s)\n", normalized, expiry, backend)
			return nil
		},
	}
}

func newCmdSwitch(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "switch [HOST]",
		Short: "Switch the active Bitbucket host",
		Long:  "Set the host bk uses when neither --hostname nor BK_HOST is given.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			host := ""
			if len(args) == 1 {
				host = args[0]
			} else if f.HostOverride != "" {
				host = f.HostOverride
			}
			if host == "" {
				if !f.IO.IsStdinTTY() {
					return fmt.Errorf("host is required: pass HOST or use --hostname")
				}
				configured := sortedHosts(cfg)
				if len(configured) == 0 {
					return fmt.Errorf("no hosts configured: run `bk auth login`")
				}
				fmt.Fprintf(f.IO.ErrOut, "Configured hosts: %s\n", strings.Join(configured, ", "))
				host, err = f.IO.ReadLine("Host: ")
				if err != nil {
					return err
				}
			}
			normalized, _, _, err := config.NormalizeHost(host)
			if err != nil {
				return err
			}
			if _, ok := cfg.Hosts[normalized]; !ok {
				return fmt.Errorf("host %s is not configured: run `bk auth login --hostname %s`", normalized, normalized)
			}
			cfg.ActiveHost = normalized
			if err := cfg.Save(dir); err != nil {
				return err
			}
			fmt.Fprintf(f.IO.Out, "Active host is now %s\n", normalized)
			return nil
		},
	}
	return cmd
}

func newCmdSetupGit(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "setup-git",
		Short: "Configure git to use bk as a credential helper",
		Long:  "Configure git's credential helper to read tokens stored by bk for the selected host.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := config.Load()
			if err != nil {
				return err
			}
			host := f.HostOverride
			if host == "" {
				host = activeHost(cfg)
			}
			if host == "" {
				return fmt.Errorf("no host selected: pass --hostname")
			}
			normalized, _, apiURL, err := config.NormalizeHost(host)
			if err != nil {
				return err
			}
			scheme := "https"
			if parsed, err := url.Parse(apiURL); err == nil && parsed.Scheme != "" {
				scheme = parsed.Scheme
			}
			baseURL := scheme + "://" + normalized
			exe, err := os.Executable()
			if err != nil || exe == "" {
				exe = "bk"
			}
			helper := "!" + shellQuote(exe) + " auth git-credential"
			key := "credential." + baseURL + ".helper"
			gitCmd := exec.CommandContext(cmd.Context(), "git", "config", "--global", "--replace-all", key, helper)
			if output, err := gitCmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git config failed: %v: %s", err, strings.TrimSpace(string(output)))
			}
			fmt.Fprintf(f.IO.Out, "Configured git credential helper for %s\n", baseURL)
			return nil
		},
	}
	return cmd
}

func newCmdGitCredential(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:    "git-credential <get|store|erase>",
		Short:  "Git credential helper implementation",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			action := args[0]
			data, err := io.ReadAll(io.LimitReader(f.IO.In, 1<<16))
			if err != nil {
				return err
			}
			switch action {
			case "get":
			case "store", "erase":
				return nil
			default:
				return fmt.Errorf("unsupported git-credential action %q", action)
			}
			fields := parseCredentialInput(string(data))
			host := fields["host"]
			if host == "" {
				return nil
			}
			normalized, _, _, err := config.NormalizeHost(host)
			if err != nil {
				normalized = host
			}
			cfg, dir, err := config.Load()
			if err != nil {
				return err
			}
			token := os.Getenv("BK_TOKEN")
			username := os.Getenv("BK_USERNAME")
			method := os.Getenv("BK_AUTH_METHOD")
			if hostCfg := cfg.Hosts[normalized]; hostCfg != nil {
				if username == "" {
					username = hostCfg.User
				}
				if method == "" {
					method = hostCfg.AuthMethod
				}
			}
			if token == "" {
				cred, _, err := authstore.NewStore(dir).Get(normalized)
				if err != nil {
					return err
				}
				if cred.Token != "" {
					token = cred.Token
					if cred.Username != "" {
						username = cred.Username
					}
					if cred.Method != "" {
						method = cred.Method
					}
				}
			}
			if token == "" {
				return nil
			}
			if username == "" {
				username = "x-token-auth"
			}
			_ = method
			fmt.Fprintf(f.IO.Out, "username=%s\npassword=%s\n", sanitizeCredentialValue(username), sanitizeCredentialValue(token))
			return nil
		},
	}
}

func parseCredentialInput(input string) map[string]string {
	fields := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n") {
		if line == "" {
			break
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		fields[strings.ToLower(strings.TrimSpace(key))] = value
	}
	return fields
}

func sanitizeCredentialValue(value string) string {
	value = strings.ReplaceAll(value, "\n", "")
	return strings.ReplaceAll(value, "\r", "")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func sortedHosts(cfg *config.Config) []string {
	hosts := make([]string, 0, len(cfg.Hosts))
	for host := range cfg.Hosts {
		hosts = append(hosts, host)
	}
	sort.Strings(hosts)
	return hosts
}

func hostsToCheck(cfg *config.Config, override, globalOverride string) ([]string, error) {
	for _, candidate := range []string{override, globalOverride} {
		if candidate == "" {
			continue
		}
		host, _, _, err := config.NormalizeHost(candidate)
		if err != nil {
			return nil, err
		}
		return []string{host}, nil
	}
	if raw := os.Getenv("BK_HOST"); raw != "" {
		host, _, _, err := config.NormalizeHost(raw)
		if err != nil {
			return nil, err
		}
		return []string{host}, nil
	}
	if cfg.ActiveHost != "" {
		return []string{cfg.ActiveHost}, nil
	}
	hosts := sortedHosts(cfg)
	return hosts, nil
}

func activeHostFor(cfg *config.Config, globalOverride string) string {
	if globalOverride != "" {
		if host, _, _, err := config.NormalizeHost(globalOverride); err == nil {
			return host
		}
	}
	return activeHost(cfg)
}

func activeHost(cfg *config.Config) string {
	if raw := os.Getenv("BK_HOST"); raw != "" {
		if host, _, _, err := config.NormalizeHost(raw); err == nil {
			return host
		}
	}
	if cfg.ActiveHost != "" {
		return cfg.ActiveHost
	}
	if len(cfg.Hosts) == 1 {
		for host := range cfg.Hosts {
			return host
		}
	}
	return ""
}
