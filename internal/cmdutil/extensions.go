package cmdutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
)

// Extension is an installed or PATH-provided bk extension.
type Extension struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  string `json:"dir,omitempty"`
	URL  string `json:"url,omitempty"`
}

// ExtensionsDir returns the directory where bk stores cloned extensions.
func ExtensionsDir() (string, error) {
	dir, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "extensions"), nil
}

func extensionExecutableName(name string) string {
	binary := "bk-" + name
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	return binary
}

func validateExtensionName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || strings.ContainsAny(name, " \t\r\n") {
		return fmt.Errorf("invalid extension name %q", name)
	}
	return nil
}

func findExtensionExecutable(dir, name string) (string, bool) {
	candidate := filepath.Join(dir, extensionExecutableName(name))
	info, err := os.Stat(candidate)
	if err != nil || info.IsDir() {
		return "", false
	}
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		return "", false
	}
	return candidate, true
}

func gitOutput(ctx context.Context, dir string, args ...string) string {
	gitArgs := append([]string{"-C", dir}, args...)
	cmd := exec.CommandContext(ctx, "git", gitArgs...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ListExtensions lists extensions cloned under the bk extensions directory.
func ListExtensions(ctx context.Context) ([]Extension, error) {
	dir, err := ExtensionsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var extensions []Extension
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "bk-") {
			continue
		}
		extDir := filepath.Join(dir, entry.Name())
		info, err := os.Stat(extDir)
		if err != nil || !info.IsDir() {
			continue
		}
		name := strings.TrimPrefix(entry.Name(), "bk-")
		if validateExtensionName(name) != nil {
			continue
		}
		executable, _ := findExtensionExecutable(extDir, name)
		extensions = append(extensions, Extension{
			Name: name,
			Path: executable,
			Dir:  extDir,
			URL:  gitOutput(ctx, extDir, "remote", "get-url", "origin"),
		})
	}
	sort.Slice(extensions, func(i, j int) bool { return extensions[i].Name < extensions[j].Name })
	return extensions, nil
}

// LookupExtension finds an extension executable in the bk extensions directory
// or on PATH as bk-<name>.
func LookupExtension(name string) (Extension, bool) {
	if validateExtensionName(name) != nil {
		return Extension{}, false
	}
	if dir, err := ExtensionsDir(); err == nil {
		extDir := filepath.Join(dir, "bk-"+name)
		if executable, ok := findExtensionExecutable(extDir, name); ok {
			return Extension{Name: name, Path: executable, Dir: extDir}, true
		}
	}
	if path, err := exec.LookPath(extensionExecutableName(name)); err == nil {
		return Extension{Name: name, Path: path, Dir: filepath.Dir(path)}, true
	}
	return Extension{}, false
}

// RunExtension executes an extension with the supplied arguments and returns
// its exit code. Standard streams are wired to the bk streams.
func RunExtension(ctx context.Context, ext Extension, args []string, io *iostreams.IOStreams) (int, error) {
	cmd := exec.CommandContext(ctx, ext.Path, args...)
	cmd.Stdin = io.In
	cmd.Stdout = io.Out
	cmd.Stderr = io.ErrOut
	env := append(os.Environ(), "BK_EXTENSION_NAME="+ext.Name)
	if ext.Dir != "" {
		env = append(env, "BK_EXTENSION_DIR="+ext.Dir)
	}
	cmd.Env = env
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 1, err
}

// DispatchExtension runs args[0] as an extension when it is not a builtin
// command and an extension with that name exists.
func DispatchExtension(ctx context.Context, args []string, io *iostreams.IOStreams) (bool, int, error) {
	if len(args) == 0 || IsBuiltinCommand(args[0]) {
		return false, 0, nil
	}
	ext, ok := LookupExtension(args[0])
	if !ok {
		return false, 0, nil
	}
	code, err := RunExtension(ctx, ext, args[1:], io)
	return true, code, err
}

// ResolveExtensionURL expands a repository shorthand into a clone URL.
func ResolveExtensionURL(target string) (string, string, error) {
	raw := strings.TrimSpace(target)
	if raw == "" {
		return "", "", fmt.Errorf("extension repository is required")
	}
	if strings.HasPrefix(raw, "-") {
		return "", "", fmt.Errorf("invalid extension repository %q", target)
	}
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "git@") || strings.HasPrefix(raw, "ssh://") {
		return raw, extensionNameFromURL(raw), nil
	}
	parts := strings.Split(strings.Trim(raw, "/"), "/")
	switch len(parts) {
	case 2:
		name := strings.TrimSuffix(parts[1], ".git")
		return fmt.Sprintf("https://bitbucket.org/%s/%s.git", parts[0], name), name, nil
	case 3:
		name := strings.TrimSuffix(parts[2], ".git")
		return fmt.Sprintf("https://%s/%s/%s.git", parts[0], parts[1], name), name, nil
	default:
		return "", "", fmt.Errorf("invalid extension repository %q: use a git URL or OWNER/REPO", target)
	}
}

func extensionNameFromURL(raw string) string {
	trimmed := strings.TrimSuffix(strings.TrimRight(raw, "/"), ".git")
	if i := strings.LastIndexAny(trimmed, "/:"); i >= 0 {
		trimmed = trimmed[i+1:]
	}
	return trimmed
}

// InstallExtension clones a repository into the extensions directory and
// verifies it contains an executable named bk-<name>.
func InstallExtension(ctx context.Context, target, name string, force bool, stdout, stderr io.Writer) (Extension, error) {
	cloneURL, derivedName, err := ResolveExtensionURL(target)
	if err != nil {
		return Extension{}, err
	}
	if strings.TrimSpace(name) == "" {
		name = derivedName
	}
	if err := validateExtensionName(name); err != nil {
		return Extension{}, err
	}
	dir, err := ExtensionsDir()
	if err != nil {
		return Extension{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Extension{}, err
	}
	extDir := filepath.Join(dir, "bk-"+name)
	if _, err := os.Stat(extDir); err == nil {
		if !force {
			return Extension{}, fmt.Errorf("extension %s is already installed; use --force to reinstall", name)
		}
		if err := os.RemoveAll(extDir); err != nil {
			return Extension{}, err
		}
	}
	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", cloneURL, extDir)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(extDir)
		return Extension{}, fmt.Errorf("clone extension: %w", err)
	}
	executable, ok := findExtensionExecutable(extDir, name)
	if !ok {
		candidate := filepath.Join(extDir, extensionExecutableName(name))
		info, statErr := os.Stat(candidate)
		if statErr == nil && !info.IsDir() && runtime.GOOS != "windows" {
			_ = os.Chmod(candidate, 0o755)
			executable, ok = candidate, true
		}
	}
	if !ok {
		_ = os.RemoveAll(extDir)
		return Extension{}, fmt.Errorf("extension repository must contain an executable named %s at its root", extensionExecutableName(name))
	}
	return Extension{Name: name, Path: executable, Dir: extDir, URL: cloneURL}, nil
}

// RemoveExtension deletes an installed extension directory.
func RemoveExtension(name string) error {
	if err := validateExtensionName(name); err != nil {
		return err
	}
	dir, err := ExtensionsDir()
	if err != nil {
		return err
	}
	extDir := filepath.Join(dir, "bk-"+name)
	if _, err := os.Stat(extDir); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("extension %s is not installed", name)
		}
		return err
	}
	return os.RemoveAll(extDir)
}

// UpgradeExtension runs git pull --ff-only in each installed extension.
func UpgradeExtension(ctx context.Context, name string, stdout, stderr io.Writer) error {
	dir, err := ExtensionsDir()
	if err != nil {
		return err
	}
	var targets []string
	if name != "" {
		if err := validateExtensionName(name); err != nil {
			return err
		}
		targets = []string{name}
	} else {
		entries, err := ListExtensions(ctx)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			targets = append(targets, entry.Name)
		}
	}
	if len(targets) == 0 {
		return fmt.Errorf("no extensions installed")
	}
	for _, target := range targets {
		extDir := filepath.Join(dir, "bk-"+target)
		if _, err := os.Stat(extDir); err != nil {
			return fmt.Errorf("extension %s is not installed", target)
		}
		cmd := exec.CommandContext(ctx, "git", "-C", extDir, "pull", "--ff-only")
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("upgrade extension %s: %w", target, err)
		}
		fmt.Fprintf(stdout, "Upgraded extension bk-%s\n", target)
	}
	return nil
}
