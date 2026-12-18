// Package release generates package manager manifests for bk releases.
package release

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// DefaultRepo is the GitHub repository that publishes bk releases.
const DefaultRepo = "ClaudioLazaro/bitbucket-cli"

// Checksums maps a release asset name to its lowercase SHA256.
type Checksums map[string]string

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ParseChecksums parses sha256sum output lines ("<hex>  <file>").
func ParseChecksums(data []byte) (Checksums, error) {
	out := Checksums{}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		if !sha256Pattern.MatchString(sum) {
			return nil, fmt.Errorf("invalid SHA256 %q", fields[0])
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		out[name] = sum
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("checksums file has no entries")
	}
	return out, nil
}

func releaseURL(repo, version, asset string) string {
	repo = strings.TrimPrefix(strings.TrimSpace(repo), "/")
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", repo, version, asset)
}

func requireAsset(sums Checksums, asset string) (string, error) {
	sum, ok := sums[asset]
	if !ok || sum == "" {
		return "", fmt.Errorf("checksums are missing %s", asset)
	}
	return sum, nil
}

// HomebrewFormula renders a Homebrew formula for bk.
func HomebrewFormula(version, repo string, sums Checksums) (string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	repo = strings.TrimPrefix(strings.TrimSpace(repo), "/")
	if version == "" || repo == "" {
		return "", fmt.Errorf("version and repo are required")
	}
	assets := []string{
		"bk_darwin_amd64.tar.gz",
		"bk_darwin_arm64.tar.gz",
		"bk_linux_amd64.tar.gz",
		"bk_linux_arm64.tar.gz",
	}
	sumsByAsset := map[string]string{}
	for _, asset := range assets {
		sum, err := requireAsset(sums, asset)
		if err != nil {
			return "", err
		}
		sumsByAsset[asset] = sum
	}
	var b strings.Builder
	fmt.Fprintf(&b, "class Bk < Formula\n")
	fmt.Fprintf(&b, "  desc \"Bitbucket CLI inspired by the GitHub CLI\"\n")
	fmt.Fprintf(&b, "  homepage \"https://github.com/%s\"\n", repo)
	fmt.Fprintf(&b, "  version %q\n", version)
	fmt.Fprintf(&b, "  license \"MIT\"\n\n")
	for _, platform := range []struct {
		name  string
		block string
		arms  [2]string
	}{
		{"on_macos", "Hardware::CPU.intel?", [2]string{"darwin_amd64", "darwin_arm64"}},
		{"on_linux", "Hardware::CPU.intel?", [2]string{"linux_amd64", "linux_arm64"}},
	} {
		fmt.Fprintf(&b, "  %s do\n", platform.name)
		fmt.Fprintf(&b, "    if %s\n", platform.block)
		for i, arch := range platform.arms {
			asset := fmt.Sprintf("bk_%s.tar.gz", arch)
			indent := "      "
			if i == 1 {
				fmt.Fprintf(&b, "    else\n")
			}
			fmt.Fprintf(&b, "%surl %q\n", indent, releaseURL(repo, version, asset))
			fmt.Fprintf(&b, "%ssha256 %q\n", indent, sumsByAsset[asset])
		}
		fmt.Fprintf(&b, "    end\n")
		fmt.Fprintf(&b, "  end\n\n")
	}
	fmt.Fprintf(&b, "  def install\n")
	fmt.Fprintf(&b, "    bin.install \"bk\"\n")
	fmt.Fprintf(&b, "  end\n\n")
	fmt.Fprintf(&b, "  test do\n")
	fmt.Fprintf(&b, "    system \"#{bin}/bk\", \"version\"\n")
	fmt.Fprintf(&b, "  end\n")
	fmt.Fprintf(&b, "end\n")
	return b.String(), nil
}

// ScoopManifest renders a Scoop manifest JSON for Windows amd64.
func ScoopManifest(version, repo string, sums Checksums) (string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	repo = strings.TrimPrefix(strings.TrimSpace(repo), "/")
	if version == "" || repo == "" {
		return "", fmt.Errorf("version and repo are required")
	}
	asset := "bk_windows_amd64.zip"
	sum, err := requireAsset(sums, asset)
	if err != nil {
		return "", err
	}
	manifest := map[string]any{
		"version":     version,
		"description": "Bitbucket CLI inspired by the GitHub CLI",
		"homepage":    "https://github.com/" + repo,
		"license":     "MIT",
		"architecture": map[string]any{
			"64bit": map[string]any{
				"url":  releaseURL(repo, version, asset),
				"hash": sum,
			},
		},
		"bin": "bk.exe",
		"checkver": map[string]any{
			"github": "https://github.com/" + repo,
		},
		"autoupdate": map[string]any{
			"architecture": map[string]any{
				"64bit": map[string]any{
					"url": "https://github.com/" + repo + "/releases/download/v$version/" + asset,
				},
			},
		},
	}
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", err
	}
	return string(encoded) + "\n", nil
}

// WingetManifest renders a Winget singleton manifest YAML for Windows amd64.
func WingetManifest(version, repo string, sums Checksums) (string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	repo = strings.TrimPrefix(strings.TrimSpace(repo), "/")
	if version == "" || repo == "" {
		return "", fmt.Errorf("version and repo are required")
	}
	asset := "bk_windows_amd64.zip"
	sum, err := requireAsset(sums, asset)
	if err != nil {
		return "", err
	}
	owner := repo
	if i := strings.Index(repo, "/"); i > 0 {
		owner = repo[:i]
	}
	publisher := sanitizeIdentifier(owner)
	if publisher == "" {
		publisher = "bk"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "PackageIdentifier: %s.bk\n", publisher)
	fmt.Fprintf(&b, "PackageVersion: %q\n", version)
	fmt.Fprintf(&b, "PackageLocale: en-US\n")
	fmt.Fprintf(&b, "Publisher: %q\n", owner)
	fmt.Fprintf(&b, "PackageName: bk\n")
	fmt.Fprintf(&b, "License: MIT\n")
	fmt.Fprintf(&b, "ShortDescription: Bitbucket CLI inspired by the GitHub CLI\n")
	fmt.Fprintf(&b, "Installers:\n")
	fmt.Fprintf(&b, "  - Architecture: x64\n")
	fmt.Fprintf(&b, "    InstallerType: zip\n")
	fmt.Fprintf(&b, "    NestedInstallerType: portable\n")
	fmt.Fprintf(&b, "    NestedInstallerFiles:\n")
	fmt.Fprintf(&b, "      - RelativeFilePath: bk.exe\n")
	fmt.Fprintf(&b, "        PortableCommandAlias: bk\n")
	fmt.Fprintf(&b, "    InstallerUrl: %q\n", releaseURL(repo, version, asset))
	fmt.Fprintf(&b, "    InstallerSha256: %s\n", strings.ToUpper(sum))
	fmt.Fprintf(&b, "ManifestType: singleton\n")
	fmt.Fprintf(&b, "ManifestVersion: 1.4.0\n")
	return b.String(), nil
}

var nonIdentifier = regexp.MustCompile(`[^A-Za-z0-9]`)

func sanitizeIdentifier(value string) string {
	return nonIdentifier.ReplaceAllString(value, "")
}
